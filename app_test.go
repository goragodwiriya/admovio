package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func testApp(t *testing.T) *App {
	t.Helper()
	t.Setenv("ADMOVIO_HOME", t.TempDir())
	a, err := newApp()
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func call(a *App, method, p string, body []byte) (int, []byte) {
	w := httptest.NewRecorder()
	a.ServeHTTP(w, httptest.NewRequest(method, "/api/"+p, bytes.NewReader(body)))
	return w.Code, w.Body.Bytes()
}

func tone(hz float64, sec int) []byte {
	p := make([]byte, 0, 96000*sec)
	for i := range 48000 * sec {
		v := int16(9000 * math.Sin(2*math.Pi*hz*float64(i)/48000))
		p = append(p, byte(v), byte(v>>8))
	}
	return wav(p, 48000, 1)
}

// แปลงเสียงหลายไฟล์พร้อมกัน แต่ละคำขอต้องได้เสียงของตัวเอง
func TestPcmParallel(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ไม่มี ffmpeg")
	}
	a := testApp(t)
	in := [][]byte{tone(300, 8), tone(900, 8)}
	var want [2][]byte
	for i := range in {
		_, want[i] = call(a, "POST", "pcm", in[i])
	}
	var wg sync.WaitGroup
	for n := range 12 {
		wg.Go(func() {
			if code, got := call(a, "POST", "pcm", in[n%2]); code != 200 || !bytes.Equal(got, want[n%2]) {
				t.Errorf("คำขอที่ %d ได้เสียงผิดไฟล์ (%d)", n, code)
			}
		})
	}
	wg.Wait()
	if l, _ := filepath.Glob(a.dir("in-*")); len(l) > 0 {
		t.Errorf("ไฟล์พักค้าง %v", l)
	}
}

// สื่อหายบางไฟล์ งานส่วนที่เหลือต้องบันทึกได้ และบอกว่าไฟล์ไหนหาย
func TestSaveMissingAsset(t *testing.T) {
	a := testApp(t)
	os.WriteFile(a.dir("assets", "here.img"), []byte("PIC"), 0o600)
	os.WriteFile(a.dir("assets", "clip-0001.jpg"), []byte("F1"), 0o600)
	f := filepath.Join(t.TempDir(), "งาน.admovio")
	code, b := call(a, "POST", "save?path="+strings.ReplaceAll(f, " ", "%20"), []byte(`{"S":{},"assets":{"here":{"K":"image"},"gone":{"K":"image","svg":true},"clip":{"K":"video","n":3}}}`))
	var r struct {
		Path    string
		Missing []string
	}
	json.Unmarshal(b, &r)
	slices.Sort(r.Missing)
	if code != 200 || r.Path != f || !slices.Equal(r.Missing, []string{"clip", "gone"}) {
		t.Fatalf("%d %s", code, b)
	}
	z, err := zip.OpenReader(f)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	var names []string
	for _, x := range z.File {
		names = append(names, x.Name)
	}
	slices.Sort(names)
	if !slices.Equal(names, []string{"assets/clip-0001.jpg", "assets/here.img", "project.json"}) {
		t.Fatalf("ในไฟล์งานมี %v", names)
	}
}

// บันทึกลงที่ที่เขียนไม่ได้ ต้องไม่ทิ้ง goroutine ค้าง
func TestSaveFailNoLeak(t *testing.T) {
	a := testApp(t)
	n := runtime.NumGoroutine()
	for range 20 {
		if _, err := a.saveProject(filepath.Join(a.dir(), "ไม่มีโฟลเดอร์นี้", "x.admovio"), []byte(`{"assets":{}}`)); err == nil {
			t.Fatal("ต้องบันทึกไม่ได้")
		}
	}
	for range 50 {
		if runtime.NumGoroutine() <= n+2 {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("goroutine เพิ่มจาก %d เป็น %d", n, runtime.NumGoroutine())
}

// ทับไฟล์เดิมไม่ได้ ผลเรนเดอร์ต้องอยู่ในชื่อข้าง ๆ โฟลเดอร์ที่มีของอยู่ใช้แทนไฟล์ที่ถูกล็อก
func TestRenderKeptWhenLocked(t *testing.T) {
	a := testApp(t)
	d := t.TempDir()
	out := filepath.Join(d, "คลิป.mp4")
	os.MkdirAll(filepath.Join(out, "x"), 0o755)
	os.WriteFile(filepath.Join(d, "คลิป (2).mp4"), []byte("OLD"), 0o600)
	got, err := a.enc.chunk(out, 0, strings.NewReader("DATA"), true)
	if err != nil || got != filepath.Join(d, "คลิป (3).mp4") {
		t.Fatal(got, err)
	}
	if b, _ := os.ReadFile(got); string(b) != "DATA" {
		t.Fatalf("%q", b)
	}
	if exists(partOf(out)) {
		t.Fatal("ไฟล์ชั่วคราวค้าง")
	}
}

// เปิดโปรแกรมพร้อมไฟล์ งานที่ค้างไว้ต้องยังอยู่ให้หน้าจอถามก่อน
func TestAutoKeepsWorkWhenOpeningFile(t *testing.T) {
	a := testApp(t)
	f := filepath.Join(t.TempDir(), "b.admovio")
	if _, err := a.saveProject(f, []byte(`{"S":{"name":"B"},"assets":{}}`)); err != nil {
		t.Fatal(err)
	}
	call(a, "POST", "auto", []byte(`{"S":{"name":"A"},"assets":{},"dirty":true}`))
	a.initial = f
	if _, b := call(a, "GET", "auto", nil); !bytes.Contains(b, []byte(`"name":"A"`)) || !bytes.Contains(b, []byte(`"open":true`)) {
		t.Fatalf("%s", b)
	}
	if _, b := call(a, "GET", "initial", nil); !bytes.Contains(b, []byte(`"name":"B"`)) {
		t.Fatalf("%s", b)
	}
	if _, b := call(a, "GET", "auto", nil); !bytes.Contains(b, []byte(`"open":false`)) {
		t.Fatalf("%s", b)
	}
}

// ชื่อแม่แบบและสไตล์ที่บอกผู้ช่วย AI ต้องตรงกับที่โปรแกรมมี
func TestMCPNames(t *testing.T) {
	src, err := os.ReadFile("ui/themes.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ block, prop string }{{"THEMES", "style"}, {"TEMPLATES", "template"}} {
		_, s, ok := strings.Cut(strings.ReplaceAll(string(src), "\r", ""), "const "+c.block+"={\n")
		s, _, ok2 := strings.Cut(s, "\n};")
		if !ok || !ok2 {
			t.Fatal("ไม่พบ " + c.block)
		}
		var have []string
		for _, m := range regexp.MustCompile(`(?m)^([a-z]+):\{`).FindAllStringSubmatch(s, -1) {
			have = append(have, m[1])
		}
		var p map[string]struct{ Enum []string }
		if err := json.Unmarshal([]byte("{"+videoProps+"}"), &p); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(have, p[c.prop].Enum) {
			t.Errorf("%s ในโปรแกรม %v\nใน mcp.go %v", c.prop, have, p[c.prop].Enum)
		}
	}
}

// ffmpeg ค้างไม่รับภาพ ปุ่มยกเลิกและการปิดโปรแกรมต้องไม่ค้างตาม
func TestCancelStuckEncoder(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("ใช้สคริปต์ sh แทน ffmpeg")
	}
	a := testApp(t)
	d := t.TempDir()
	os.WriteFile(filepath.Join(d, "ffmpeg"), []byte("#!/bin/sh\ncase \"$*\" in *lavfi*) exit 0;; esac\nexec sleep 30\n"), 0o755)
	t.Setenv("PATH", d+string(os.PathListSeparator)+os.Getenv("PATH"))
	os.WriteFile(a.mix(), []byte("PCM"), 0o600)
	if _, err := a.enc.start(filepath.Join(d, "o.mp4"), 1920, 1080, 30, true, a.mix()); err != nil {
		t.Fatal(err)
	}
	frame, cancel := make(chan error, 1), make(chan struct{})
	go func() { frame <- a.enc.frame(bytes.NewReader(make([]byte, 1920*1080*4)), 30) }()
	time.Sleep(300 * time.Millisecond)
	go func() { a.enc.cancel(); close(cancel) }()
	select {
	case <-cancel:
	case <-time.After(5 * time.Second):
		t.Fatal("ยกเลิกแล้วค้าง")
	}
	if err := <-frame; err == nil {
		t.Fatal("ภาพที่เขียนค้างต้องได้ข้อผิดพลาด")
	}
	if exists(a.mix()) {
		t.Fatal("ไฟล์เสียงพักค้าง")
	}
}

// ไฟล์ในรายการถูกลบ รายการอื่นต้องยังเปิดถูกงาน และเปิดไฟล์นอกรายการไม่ได้
func TestRecentByPath(t *testing.T) {
	a := testApp(t)
	d := t.TempDir()
	for _, n := range []string{"C", "B", "A", "นอกรายการ"} {
		p := filepath.Join(d, n+".admovio")
		if _, err := a.saveProject(p, []byte(`{"S":{"name":"`+n+`"},"assets":{}}`)); err != nil {
			t.Fatal(err)
		}
		if n != "นอกรายการ" {
			a.remember(p)
		}
	}
	os.Remove(filepath.Join(d, "A.admovio"))
	get := func(n string) (int, []byte) {
		return call(a, "GET", "recent/open?path="+url.QueryEscape(filepath.Join(d, n+".admovio")), nil)
	}
	if code, b := get("B"); code != 200 || !bytes.Contains(b, []byte(`"name":"B"`)) {
		t.Fatalf("%d %s", code, b)
	}
	for _, n := range []string{"A", "นอกรายการ"} {
		if code, b := get(n); code != 400 {
			t.Fatalf("%s ต้องเปิดไม่ได้ %s", n, b)
		}
	}
}

// คำขอที่ขาดกลางทางถูกคิดเงินแล้ว ต้องบอกหน้าจอให้นับ และแยกหมดเวลาออกจากผู้ใช้กดหยุด
func TestAILost(t *testing.T) {
	a := testApp(t)
	t.Setenv("OPENROUTER_API_KEY", "x")
	var early atomic.Bool // ส่งหัวและคำตอบบางส่วนก่อนเงียบ
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if early.Load() {
			w.Write([]byte(`{"choices":[`))
			w.(http.Flusher).Flush()
		}
		select {
		case <-r.Context().Done():
		case <-time.After(5 * time.Second):
		}
	}))
	defer s.Close()
	a.ai.base = s.URL
	cw, vw := chatWait, voiceWait
	defer func() { chatWait, voiceWait = cw, vw }()
	for _, e := range []bool{false, true} {
		for _, c := range []struct {
			path, body, bad string
			stop            bool
		}{
			{"ai/chat", `{"Kind":"edit"}`, errSlow.Error(), false}, {"ai/chat", `{"Kind":"edit"}`, "stop", true},
			{"ai/voice", `{"Text":"สวัสดี"}`, errSlow.Error(), false}, {"ai/voice", `{"Text":"สวัสดี"}`, "stop", true},
		} {
			early.Store(e)
			chatWait, voiceWait = 300*time.Millisecond, 300*time.Millisecond
			if c.stop {
				chatWait, voiceWait = 4*time.Second, 4*time.Second
				time.AfterFunc(200*time.Millisecond, func() { call(a, "POST", "ai/stop", nil) })
			}
			code, b := call(a, "POST", c.path, []byte(c.body))
			var r struct {
				Lost bool
				Bad  string
			}
			json.Unmarshal(b, &r)
			if code != 200 || !r.Lost || r.Bad != c.bad {
				t.Errorf("%s หยุดเอง=%v ตอบบางส่วน=%v: %d %s", c.path, c.stop, e, code, b)
			}
		}
	}
}
