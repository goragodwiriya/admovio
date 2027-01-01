package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// แจ้งเมื่อมีรุ่นใหม่: ถาม GitHub วันละครั้งว่ารุ่นล่าสุดคือรุ่นไหน ไม่ส่งข้อมูลของผู้ใช้หรือรุ่นที่ใช้อยู่ ปิดได้ในตั้งค่า
const releasesURL = "https://api.github.com/repos/goragodwiriya/admovio/releases/latest"

type release struct {
	Tag    string `json:"tag_name"`
	Notes  string `json:"body"`
	Assets []struct {
		Name string `json:"name"`
		URL  string `json:"browser_download_url"`
	} `json:"assets"`
	At int64 `json:"at,omitempty"`
}

var tagName = regexp.MustCompile(`^v\d{1,4}\.\d{1,4}\.\d{1,4}$`)

// newer เทียบเลขรุ่นแบบ v1.2.3 รูปแบบอื่นถือว่าไม่ใหม่กว่า
func newer(tag, now string) bool {
	if !tagName.MatchString(tag) || !tagName.MatchString("v"+now) {
		return false
	}
	a, b := strings.Split(tag[1:], "."), strings.Split(now, ".")
	for i := range a {
		x, _ := strconv.Atoi(a[i])
		y, _ := strconv.Atoi(b[i])
		if x != y {
			return x > y
		}
	}
	return false
}

// updateFile คือชื่อไฟล์ในหน้า release และชื่อที่ใช้เก็บในเครื่อง
func updateFile(tag string) (string, string) {
	v := strings.TrimPrefix(tag, "v")
	switch runtime.GOOS + "/" + runtime.GOARCH {
	case "windows/amd64":
		return "Admovio-windows-x64.exe", "Admovio-" + v + "-windows-x64.exe"
	case "linux/amd64":
		return "admovio_amd64.deb", "admovio_" + v + "_amd64.deb"
	}
	return "", ""
}

func updateBase() string {
	if v := os.Getenv("ADMOVIO_UPDATE"); v != "" {
		return v
	}
	return releasesURL
}

func fetchURL(ctx context.Context, u string, limit int64) ([]byte, error) {
	p, err := url.Parse(u)
	if err != nil || p.Scheme != "https" && os.Getenv("ADMOVIO_UPDATE") == "" {
		return nil, errors.New("bad url")
	}
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	r.Header.Set("User-Agent", "Admovio")
	res, err := http.DefaultClient.Do(r)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", res.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if err == nil && int64(len(b)) > limit {
		err = errors.New("too large")
	}
	return b, err
}

// latest คืนรุ่นล่าสุด ใช้คำตอบเดิมภายใน 24 ชั่วโมง เว้นแต่ผู้ใช้กดตรวจเอง
func (a *App) latest(ctx context.Context, force bool) (release, error) {
	f := a.dir("update.json")
	var r release
	if b, err := os.ReadFile(f); err == nil && json.Unmarshal(b, &r) == nil && !force {
		if age := time.Since(time.UnixMilli(r.At)); age >= 0 && age < 24*time.Hour {
			return r, nil
		}
	}
	r = release{}
	b, err := fetchURL(ctx, updateBase(), 1<<20)
	if err == nil {
		err = json.Unmarshal(b, &r)
	}
	if err != nil {
		return release{}, err
	}
	r.At = time.Now().UnixMilli()
	b, _ = json.Marshal(r)
	writeFrom(f, bytes.NewReader(b))
	return r, nil
}

func (a *App) updateRoute(p string, q url.Values) (any, error) {
	if updateBase() == "off" || a.job != nil {
		return obj{}, nil
	}
	switch p {
	case "update":
		force := q.Get("now") == "1"
		if a.load().NoUpdate && !force {
			return obj{}, nil
		}
		ctx, done := context.WithTimeout(context.Background(), 12*time.Second)
		defer done()
		r, err := a.latest(ctx, force)
		if err != nil {
			if force {
				return nil, bad("ตรวจรุ่นใหม่ไม่ได้ ลองอีกครั้งเมื่อต่ออินเทอร์เน็ต")
			}
			return obj{}, nil // ออฟไลน์เป็นเรื่องปกติ ไม่ต้องรบกวน
		}
		name, _ := updateFile(r.Tag)
		return obj{"version": strings.TrimPrefix(r.Tag, "v"), "newer": newer(r.Tag, version), "notes": r.Notes, "file": name}, nil
	case "update/get":
		ctx, done := context.WithTimeout(context.Background(), 10*time.Minute)
		defer done()
		r, err := a.latest(ctx, false)
		if err != nil || !newer(r.Tag, version) {
			return nil, bad("ไม่พบรุ่นที่ใหม่กว่านี้")
		}
		f, err := a.download(ctx, r)
		return obj{"path": f}, err
	}
	return nil, bad("ไม่รู้จักคำสั่ง %s", p)
}

// download โหลดตัวติดตั้งไว้ในโฟลเดอร์ดาวน์โหลด และเก็บเฉพาะเมื่อตรงกับ SHA256SUMS ของรุ่นนั้น
func (a *App) download(ctx context.Context, r release) (string, error) {
	name, as := updateFile(r.Tag)
	get := func(n string, limit int64) ([]byte, error) {
		for _, x := range r.Assets {
			if x.Name == n && n != "" {
				return fetchURL(ctx, x.URL, limit)
			}
		}
		return nil, errors.New("no file")
	}
	sums, err := get("SHA256SUMS", 1<<16)
	if err != nil {
		return "", bad("โหลดรุ่นใหม่ไม่สำเร็จ ลองอีกครั้ง")
	}
	b, err := get(name, 300<<20)
	if err != nil {
		return "", bad("โหลดรุ่นใหม่ไม่สำเร็จ ลองอีกครั้ง")
	}
	h, ok := sha256.Sum256(b), false
	for _, l := range strings.Split(string(sums), "\n") {
		if w := strings.Fields(l); len(w) == 2 && strings.TrimPrefix(w[1], "*") == name {
			ok = strings.EqualFold(w[0], hex.EncodeToString(h[:]))
		}
	}
	if !ok {
		return "", bad("ไฟล์ที่โหลดมาไม่ตรงกับที่ประกาศไว้ จึงไม่ได้เก็บไว้")
	}
	f := filepath.Join(downloads(), as)
	return f, writeUser(f, bytes.NewReader(b))
}

func downloads() string {
	if v := os.Getenv("ADMOVIO_DOWNLOADS"); v != "" {
		return v
	}
	h, _ := os.UserHomeDir()
	if runtime.GOOS == "linux" {
		if b, err := exec.Command("xdg-user-dir", "DOWNLOAD").Output(); err == nil {
			if d := strings.TrimSpace(string(b)); d != "" && exists(d) {
				return d
			}
		}
	}
	if d := filepath.Join(h, "Downloads"); exists(d) {
		return d
	}
	return h
}
