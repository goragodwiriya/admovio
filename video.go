package main

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"sync"
)

// คลิปที่ผู้ใช้นำเข้า: ส่งไฟล์มาเป็นท่อน (off) ดูความยาวกับภาพทั้งไฟล์ (look) ดูภาพที่เวลาใดก็ได้ (at)
// ฟังเสียงของช่วงหนึ่ง (hear) แล้วแตกช่วงที่เลือกเป็นภาพนิ่งกับเสียง (cut คือรหัสสื่อใหม่) จบแล้วลบไฟล์ที่ส่งมา (drop)
// ไฟล์ที่ส่งมาอยู่ใน in-<รหัส> ซึ่ง tidy ลบให้ถ้าค้าง
const maxVideo = 8 << 30

func (a *App) videoRoute(w http.ResponseWriter, r *http.Request, id string) (any, error) {
	if !assetID.MatchString(id) {
		return nil, bad("ชื่อไฟล์ไม่ถูกต้อง")
	}
	q, src := r.URL.Query(), a.dir("in-"+id)
	sec := func(k string) float64 {
		v, err := strconv.ParseFloat(q.Get(k), 64)
		if err != nil || math.IsNaN(v) || v < 0 || v > 1e6 {
			return 0
		}
		return v
	}
	switch {
	case q.Has("off"):
		off, err := strconv.ParseInt(q.Get("off"), 10, 64)
		if err != nil || off < 0 {
			return nil, bad("ชื่อไฟล์ไม่ถูกต้อง")
		}
		return obj{}, putChunk(src, off, r.Body)
	case q.Has("look"):
		n, _ := strconv.Atoi(q.Get("look"))
		return look(src, min(max(n, 0), 40))
	case q.Has("at"):
		b, err := still(src, sec("at"), 640)
		if err != nil {
			return nil, err
		}
		w.Header().Set("Content-Type", "image/jpeg")
		w.Write(b)
		return nil, nil
	case q.Has("hear"):
		b := clipPCM(src, sec("hear"), min(sec("len"), clipMax))
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Write(b)
		return nil, nil
	case q.Has("cut"):
		if !assetID.MatchString(q.Get("cut")) {
			return nil, bad("ชื่อไฟล์ไม่ถูกต้อง")
		}
		return a.cut(src, q.Get("cut"), sec("from"), sec("len"))
	case q.Has("drop"):
		if err := os.Remove(src); err != nil && !os.IsNotExist(err) {
			return nil, err
		}
		return obj{}, nil
	}
	return nil, bad("ไม่รู้จักคำสั่ง %s", "video")
}

// putChunk ต่อท่อนถัดไป ท่อนแรกเริ่มไฟล์ใหม่ ไฟล์ใหญ่จึงไม่ต้องอยู่ในหน่วยความจำทั้งก้อน
func putChunk(path string, off int64, r io.Reader) error {
	if off == 0 {
		os.Remove(path)
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	if st, err := f.Stat(); err != nil || st.Size() != off {
		return bad("รับไฟล์คลิปมาไม่ครบ ลองอีกครั้ง")
	}
	if _, err = f.Seek(off, io.SeekStart); err != nil {
		return err
	}
	n, err := io.Copy(f, r)
	if err == nil && off+n > maxVideo {
		err = bad("ไฟล์คลิปใหญ่เกิน 8 GB")
	}
	if err != nil {
		f.Close()
		os.Remove(path)
	}
	return err
}

var (
	durLine  = regexp.MustCompile(`Duration: (\d+):(\d+):(\d+(?:\.\d+)?)`)
	sndLine  = regexp.MustCompile(`Stream #\d+:\d+.*: Audio: `)
	timeLine = regexp.MustCompile(`time=(\d+):(\d+):(\d+(?:\.\d+)?)`)
)

func clock(m [][]byte) float64 {
	h, _ := strconv.Atoi(string(m[1]))
	n, _ := strconv.Atoi(string(m[2]))
	s, _ := strconv.ParseFloat(string(m[3]), 64)
	return float64(h*3600+n*60) + s
}

// videoInfo อ่านความยาวและดูว่ามีเสียงไหมจากหัวไฟล์ ไฟล์ที่ไม่ได้บอกความยาวไว้ เช่น คลิปที่อัดจากเบราว์เซอร์ ต้องไล่อ่านจนจบ
func videoInfo(src string) (dur float64, sound bool) {
	c := exec.Command("ffmpeg", "-nostdin", "-hide_banner", "-i", src)
	quiet(c)
	b, _ := c.CombinedOutput() // ไม่มีปลายทาง ffmpeg จึงจบด้วยข้อผิดพลาดเสมอ
	sound = sndLine.Match(b)
	if m := durLine.FindSubmatch(b); m != nil {
		return clock(m), sound
	}
	c = exec.Command("ffmpeg", "-nostdin", "-hide_banner", "-i", src, "-map", "0:v:0", "-c", "copy", "-f", "null", "-")
	quiet(c)
	b, _ = c.CombinedOutput()
	if m := timeLine.FindAllSubmatch(b, -1); len(m) > 0 {
		return clock(m[len(m)-1]), sound
	}
	return 0, sound
}

// look คืนความยาว มีเสียงไหม และภาพย่อ n ภาพเว้นช่วงเท่ากันทั้งไฟล์ (data URL) ภาพที่อ่านไม่ได้เป็นค่าว่าง
func look(src string, n int) (any, error) {
	d, snd := videoInfo(src)
	if d <= 0 {
		return nil, bad("ไฟล์คลิปเสียหรือไม่รองรับ")
	}
	pics, slots := make([]string, n), make(chan struct{}, 4)
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			if b, err := still(src, (float64(i)+.5)*d/float64(n), 192); err == nil {
				pics[i] = "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(b)
			}
		})
	}
	wg.Wait()
	return obj{"dur": d, "au": snd, "pics": pics}, nil
}

func still(src string, at float64, w int) ([]byte, error) {
	c := exec.Command("ffmpeg", "-v", "error", "-nostdin", "-ss", fmt.Sprintf("%.3f", at), "-i", src, "-frames:v", "1", "-an",
		"-vf", fmt.Sprintf("scale='min(%d,iw)':-2", w), "-c:v", "mjpeg", "-q:v", "4", "-f", "image2pipe", "-")
	quiet(c)
	var o bytes.Buffer
	c.Stdout = &o
	if err := c.Run(); err != nil || o.Len() == 0 {
		return nil, bad("ไม่พบภาพในคลิปนี้")
	}
	return o.Bytes(), nil
}

// twoCh แปลงเป็นสเตอริโอโดยเสียงโมโนดังเท่าเดิม ถ้าให้ ffmpeg แปลงเองเสียงโมโนจะเบาลง 3 dB
const twoCh = "aformat=channel_layouts=mono|stereo,pan=stereo|FL=FL+FC|FR=FR+FC"

// clipPCM คืนเสียงของช่วงหนึ่งในคลิปเป็น s16le 48 kHz สเตอริโอ เริ่มตรงกับภาพแรกของช่วง ไม่มีเสียงคืนค่าว่าง
func clipPCM(src string, from, sec float64) []byte {
	c := exec.Command("ffmpeg", "-v", "error", "-nostdin", "-ss", fmt.Sprintf("%.3f", from), "-i", src, "-t", fmt.Sprintf("%.3f", sec),
		"-map", "0:a:0", "-vn", "-af", "aresample=async=1:first_pts=0,"+twoCh, "-ar", "48000", "-ac", "2", "-f", "s16le", "-")
	quiet(c)
	b, err := c.Output()
	if err != nil {
		return nil
	}
	return b
}

// audible บอกว่ามีเสียงให้ได้ยินจริง บางกล้องใส่ช่องเสียงที่เงียบสนิทมาด้วย
func audible(pcm []byte) bool {
	for i := 0; i+1 < len(pcm); i += 2 {
		if v := int16(binary.LittleEndian.Uint16(pcm[i:])); v > 60 || v < -60 {
			return true
		}
	}
	return false
}

// cut แตกช่วงที่เลือกเป็นภาพนิ่ง 15 ภาพต่อวินาที ตัวอย่างและไฟล์จริงจึงใช้ภาพชุดเดียวกัน
// เสียงของช่วงเดียวกันเก็บที่ <รหัส>.snd au บอกว่ามีเสียง
func (a *App) cut(src, id string, from, sec float64) (any, error) {
	if sec <= 0 || sec > clipMax {
		sec = clipMax
	}
	c := exec.Command("ffmpeg", "-v", "error", "-nostdin", "-y", "-ss", fmt.Sprintf("%.3f", from), "-i", src, "-t", fmt.Sprintf("%.3f", sec), "-an",
		"-vf", fmt.Sprintf("fps=%d,scale='min(1280,iw)':'min(1280,ih)':force_original_aspect_ratio=decrease:force_divisible_by=2", clipFPS), "-q:v", "3", a.dir("assets", id+"-%04d.jpg"))
	quiet(c)
	if err := c.Run(); err != nil {
		return nil, bad("ไฟล์คลิปเสียหรือไม่รองรับ")
	}
	m, _ := filepath.Glob(a.dir("assets", id+"-*.jpg"))
	if len(m) == 0 {
		return nil, bad("ไม่พบภาพในคลิปนี้")
	}
	pcm := clipPCM(src, from, float64(len(m))/clipFPS)
	if !audible(pcm) {
		return obj{"n": len(m), "au": false}, nil
	}
	return obj{"n": len(m), "au": true}, writeFrom(a.dir("assets", id+".snd"), bytes.NewReader(wav(pcm, 48000, 2)))
}
