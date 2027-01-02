package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// คลิปยาวทำจากหลายคลิปที่วาดแยกกัน ภาพของแต่ละคลิปเก็บเป็นไฟล์ไม่มีเสียงใน parts ใช้ซ้ำได้จนกว่าคลิปนั้นจะถูกแก้
// เสียงของทั้งเรื่องเป็นไฟล์ PCM เดียว เพลงจึงต่อเนื่องข้ามรอยต่อ
// ชื่อไฟล์คือ <รหัสคลิปยาว>-<สัดส่วน>-<ลายนิ้วมือของเนื้องาน>
var partName = regexp.MustCompile(`^[a-z0-9]{1,40}-[hvps]-[a-z0-9]{8,64}$`)

const partKeep = 30 * 24 * time.Hour

func (a *App) part(key string) string { return a.dir("parts", key+".mp4") }
func (a *App) longPCM() string        { return a.dir(fmt.Sprintf("mix-%d-long.pcm", os.Getpid())) }

// target คือที่เก็บไฟล์ที่กำลังเข้ารหัส: ที่ที่ผู้ใช้เลือก หรือที่เก็บชิ้นส่วนเมื่อส่ง part มา
func (a *App) target(q url.Values) (string, error) {
	k := q.Get("part")
	if k == "" {
		return q.Get("path"), nil
	}
	if !partName.MatchString(k) {
		return "", bad("ที่เก็บไฟล์ไม่ถูกต้อง")
	}
	return a.part(k), os.MkdirAll(a.dir("parts"), 0o700)
}

func (a *App) longRoute(w http.ResponseWriter, r *http.Request, p string) (any, error) {
	q := r.URL.Query()
	switch p {
	case "long/codec": // ชิ้นที่ต่อกันต้องมาจากตัวเข้ารหัสเดียวกัน ชื่อนี้จึงอยู่ในลายนิ้วมือของชิ้น
		c, err := pick(q.Get("soft") == "1")
		return obj{"codec": c.name}, err
	case "long/has": // ชิ้นที่ทำไว้แล้ว แตะเวลาไว้ด้วยเพื่อไม่ให้ถูกเก็บกวาด
		k := q.Get("key")
		if !partName.MatchString(k) {
			return nil, bad("ที่เก็บไฟล์ไม่ถูกต้อง")
		}
		st, err := os.Stat(a.part(k))
		if err != nil || st.Size() == 0 {
			return obj{"ok": false}, nil
		}
		now := time.Now()
		os.Chtimes(a.part(k), now, now)
		return obj{"ok": true, "bytes": st.Size()}, nil
	case "long/part":
		k := q.Get("key")
		if !partName.MatchString(k) {
			return nil, bad("ที่เก็บไฟล์ไม่ถูกต้อง")
		}
		f, err := os.Open(a.part(k))
		if err != nil {
			return nil, err
		}
		defer f.Close()
		w.Header().Set("Content-Type", "application/octet-stream")
		_, err = io.Copy(w, f)
		return nil, err
	case "long/pcm": // เสียงของทั้งเรื่อง เขียนต่อท้ายทีละคลิป หรืออ่านเป็นช่วง
		off, _ := strconv.ParseInt(q.Get("off"), 10, 64)
		if off < 0 {
			return nil, bad("ข้อมูลเสียงไม่ถูกต้อง")
		}
		if r.Method == http.MethodPost {
			return obj{}, putPCM(a.longPCM(), off, r.Body)
		}
		n, _ := strconv.ParseInt(q.Get("n"), 10, 64)
		f, err := os.Open(a.longPCM())
		if err != nil {
			return nil, err
		}
		defer f.Close()
		w.Header().Set("Content-Type", "application/octet-stream")
		_, err = io.Copy(w, io.NewSectionReader(f, off, max(0, n)))
		return nil, err
	case "long/join":
		keys := strings.Split(q.Get("keys"), ",")
		for _, k := range keys {
			if !partName.MatchString(k) || !exists(a.part(k)) {
				return nil, bad("ชิ้นส่วนของคลิปยาวหายไป ลองส่งออกอีกครั้ง")
			}
		}
		return a.enc.join(a.dir("parts"), keys, a.longPCM(), q.Get("path"))
	case "long/end":
		os.Remove(a.longPCM())
		return obj{}, nil
	case "long/sweep": // ลบชิ้นของคลิปยาวนี้ที่ไม่ได้ใช้แล้ว เหลือไว้เฉพาะที่อยู่ใน keep
		id := q.Get("id")
		if !regexp.MustCompile(`^[a-z0-9]{1,40}(-[hvps])?$`).MatchString(id) {
			return nil, bad("ที่เก็บไฟล์ไม่ถูกต้อง")
		}
		keep := map[string]bool{}
		for _, k := range strings.Split(q.Get("keep"), ",") {
			keep[k] = true
		}
		es, _ := os.ReadDir(a.dir("parts"))
		for _, e := range es {
			k := strings.TrimSuffix(e.Name(), ".mp4")
			if partName.MatchString(k) && strings.HasPrefix(k, id+"-") && !keep[k] {
				os.Remove(a.part(k))
			}
		}
		return obj{}, nil
	}
	return nil, bad("ไม่รู้จักคำสั่ง %s", p)
}

// sweepParts ลบชิ้นที่ไม่ได้ใช้นานเกินกำหนด และไฟล์ที่ทำค้างไว้
func (a *App) sweepParts() {
	es, _ := os.ReadDir(a.dir("parts"))
	for _, e := range es {
		i, err := e.Info()
		if err != nil || i.IsDir() {
			continue
		}
		old := time.Since(i.ModTime())
		if old > partKeep || strings.HasPrefix(e.Name(), ".") && old > 24*time.Hour {
			os.Remove(a.dir("parts", e.Name()))
		}
	}
}

func putPCM(path string, off int64, r io.Reader) error {
	flag := os.O_WRONLY | os.O_CREATE
	if off == 0 {
		flag |= os.O_TRUNC
	}
	f, err := os.OpenFile(path, flag, 0o600)
	if err != nil {
		return err
	}
	if _, err = f.Seek(off, io.SeekStart); err == nil {
		_, err = io.Copy(f, r)
	}
	if e := f.Close(); err == nil {
		err = e
	}
	return err
}

// join ต่อภาพของทุกชิ้นโดยไม่เข้ารหัสใหม่ แล้วใส่เสียงที่ผสมไว้ทั้งเรื่อง
func (e *encoder) join(dir string, keys []string, pcm, path string) (any, error) {
	e.cancel()
	e.mu.Lock()
	defer e.mu.Unlock()
	if err := checkOut(path); err != nil {
		return nil, err
	}
	list := filepath.Join(dir, fmt.Sprintf(".join-%d.txt", os.Getpid()))
	t := "ffconcat version 1.0\n"
	for _, k := range keys {
		t += "file '" + k + ".mp4'\n"
	}
	if err := os.WriteFile(list, []byte(t), 0o600); err != nil {
		return nil, err
	}
	defer os.Remove(list)
	e.errs.Reset()
	c := exec.Command("ffmpeg", "-v", "error", "-nostdin", "-y", "-f", "concat", "-safe", "0", "-i", list,
		"-f", "s16le", "-ar", "48000", "-ac", "2", "-i", pcm, "-map", "0:v", "-map", "1:a", "-c:v", "copy",
		"-c:a", "aac", "-b:a", "160k", "-movflags", "+faststart", partOf(path))
	quiet(c)
	c.Stderr = &e.errs
	if err := c.Start(); err != nil {
		return nil, err
	}
	e.run.Store(c.Process)
	err := c.Wait()
	e.run.Store(nil)
	if err != nil {
		os.Remove(partOf(path))
		return nil, bad("ต่อคลิปไม่สำเร็จ %s", tail(e.errs.Bytes()))
	}
	out, err := place(partOf(path), path)
	if err != nil {
		return nil, err
	}
	st, err := os.Stat(out)
	if err != nil {
		return nil, err
	}
	return obj{"bytes": st.Size(), "path": out}, nil
}
