package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// ภาพในคลังต้องไม่ถูกเก็บกวาดทิ้ง และสำรองไปกู้ในเครื่องที่มีคลังภาพอยู่แล้วได้ครบทั้งสองเครื่อง
func TestPieces(t *testing.T) {
	a := testApp(t)
	put(t, a, "asset/aaaaaa.img", "<svg>ของเครื่องแรก</svg>")
	put(t, a, "asset/bbbbbb.img", "<svg>เหมือนกัน</svg>")
	put(t, a, "asset/cccccc.img", "ไม่มีใครใช้")
	put(t, a, "pieces", `{"list":[{"asset":"aaaaaa","name":"เซิร์ฟเวอร์"},{"asset":"bbbbbb","name":"เว็บ"}],"assets":{"aaaaaa":{"K":"image"},"bbbbbb":{"K":"image"}}}`)
	old := time.Now().Add(-30 * 24 * time.Hour)
	for _, n := range []string{"aaaaaa", "bbbbbb", "cccccc"} {
		os.Chtimes(a.dir("assets", n+".img"), old, old)
	}
	put(t, a, "auto?id=one", `{"S":{"name":"x"},"assets":{},"card":{"title":"x"}}`)
	call(a, "GET", "auto", nil)
	for n, want := range map[string]bool{"aaaaaa": true, "bbbbbb": true, "cccccc": false} {
		if exists(a.dir("assets", n+".img")) != want {
			t.Errorf("%s ควรยังอยู่=%v", n, want)
		}
	}
	f := filepath.Join(t.TempDir(), "b.zip")
	t.Setenv("ADMOVIO_BACKUP", f)
	t.Setenv("ADMOVIO_RESTORE", f)
	if code, o := call(a, "POST", "backup/save?name=x", nil); code != 200 {
		t.Fatalf("%d %s", code, o)
	}

	b := testApp(t)
	put(t, b, "asset/aaaaaa.img", "<svg>ของเครื่องที่สอง</svg>") // รหัสชนกันแต่คนละภาพ
	put(t, b, "asset/bbbbbb.img", "<svg>เหมือนกัน</svg>")
	put(t, b, "pieces", `{"list":[{"asset":"aaaaaa","name":"แอป"},{"asset":"bbbbbb","name":"ชื่อในเครื่อง"}],"assets":{"aaaaaa":{"K":"image"},"bbbbbb":{"K":"image"}}}`)
	for range 2 { // กู้ซ้ำแล้วต้องไม่มีภาพซ้ำ
		if code, o := call(b, "POST", "backup/open", nil); code != 200 {
			t.Fatalf("%d %s", code, o)
		}
		if code, o := call(b, "POST", "backup/restore", nil); code != 200 {
			t.Fatalf("%d %s", code, o)
		}
	}
	var d struct {
		List   []struct{ Asset, Name string }
		Assets map[string]any
	}
	_, o := call(b, "GET", "pieces", nil)
	if err := json.Unmarshal(o, &d); err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, x := range d.List {
		pic, _ := os.ReadFile(b.dir("assets", x.Asset+".img"))
		got[x.Name] = string(pic)
		if d.Assets[x.Asset] == nil {
			t.Errorf("%s ไม่มีข้อมูลของภาพ", x.Name)
		}
	}
	if len(d.List) != 3 || got["แอป"] != "<svg>ของเครื่องที่สอง</svg>" || got["เซิร์ฟเวอร์"] != "<svg>ของเครื่องแรก</svg>" || got["ชื่อในเครื่อง"] == "" {
		t.Errorf("คลังภาพหลังกู้ %s", o)
	}
}

// ซับเขียนได้เฉพาะไฟล์ .srt และปฏิทินเฉพาะ .ics
func TestSubtitleFile(t *testing.T) {
	a := testApp(t)
	d := t.TempDir()
	srt := "1\n00:00:00,000 --> 00:00:01,000\nสวัสดี\n"
	f := filepath.Join(d, "ซับ.srt")
	if code, b := call(a, "POST", "x/srt?path="+url.QueryEscape(f), []byte(srt)); code != 200 {
		t.Fatalf("%d %s", code, b)
	}
	if b, _ := os.ReadFile(f); string(b) != srt {
		t.Errorf("ในไฟล์ %q", b)
	}
	for p, n := range map[string]string{"x/srt": "a.ics", "x/cal": "b.srt", "x/pdf": "c.exe"} {
		g := filepath.Join(d, n)
		if code, _ := call(a, "POST", p+"?path="+url.QueryEscape(g), []byte("x")); code == 200 || exists(g) {
			t.Errorf("%s เขียน %s ได้", p, n)
		}
	}
}

// ผู้ช่วย AI ต้องไม่เขียนทับไฟล์ซับหรือภาพปกเดิมโดยไม่ได้ถามผู้ใช้
func TestMCPExtraFileExists(t *testing.T) {
	a := testApp(t)
	for _, c := range []struct {
		name string
		opt  obj
	}{{"คลิป.srt", obj{"subtitle_file": true}}, {"คลิป.pdf", obj{"handout": true}}, {"คลิป.jpg", obj{"cover": obj{"title": "พาดหัว"}}}} {
		d := t.TempDir()
		f := filepath.Join(d, c.name)
		os.WriteFile(f, []byte("ของเดิม"), 0o600)
		v := obj{"name": "x", "scenes": []obj{}, "output": filepath.Join(d, "คลิป.mp4")}
		for k, x := range c.opt {
			v[k] = x
		}
		args, _ := json.Marshal(v)
		if _, err := a.tool("create_video", args); err == nil || !strings.Contains(err.Error(), c.name+" exists") {
			t.Errorf("%s ได้ %v", c.name, err)
		}
		if b, _ := os.ReadFile(f); string(b) != "ของเดิม" {
			t.Errorf("%s เดิมเปลี่ยน", c.name)
		}
	}
}

// ภาพของชิ้นส่วนในแผนภาพอ่านจากไฟล์ได้ และไฟล์ที่ไม่มีต้องบอกชื่อ
func TestMCPParts(t *testing.T) {
	a := testApp(t)
	d := t.TempDir()
	pic := filepath.Join(d, "web.svg")
	os.WriteFile(pic, []byte("<svg/>"), 0o600)
	job := func(media string) string {
		b, _ := json.Marshal(jobFile{Plan: json.RawMessage(`{"name":"x","parts":[{"id":"web","media":` + quote(media) + `},{"id":"db","svg":"<svg/>"}],"scenes":[{"type":"board"}]}`), Sheet: filepath.Join(d, "s.jpg")})
		f := filepath.Join(d, "job.json")
		os.WriteFile(f, b, 0o600)
		return f
	}
	if err := a.readJob(job(pic)); err != nil {
		t.Fatal(err)
	}
	if _, b := call(a, "GET", "job/file?i=0", nil); !bytes.Equal(b, []byte("<svg/>")) {
		t.Errorf("ไฟล์ของชิ้นส่วน %s", b)
	}
	if err := a.readJob(job(filepath.Join(d, "ไม่มี.svg"))); err == nil {
		t.Error("ไฟล์ที่ไม่มีต้องไม่ผ่าน")
	}
	if b, _ := os.ReadFile(a.result); !strings.Contains(string(b), "ไม่มี.svg") {
		t.Errorf("บอกผู้ช่วยว่า %q", b)
	}
}

// พากย์ประโยคเดิมซ้ำต้องได้ไฟล์ใหม่ ไม่ใช่ไฟล์ที่จำไว้ และไม่ทับของเดิม
func TestVoiceTake(t *testing.T) {
	n := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n++
		w.Header().Set("Content-Type", "audio/pcm")
		w.Write(bytes.Repeat([]byte{byte(n), 1}, 4000))
	}))
	defer srv.Close()
	t.Setenv("ADMOVIO_AI", srv.URL)
	t.Setenv("OPENROUTER_API_KEY", "test")
	a := testApp(t)
	id := func(body string) string {
		t.Helper()
		v, err := a.voice(strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		return v.(obj)["id"].(string)
	}
	first, again := id(`{"Text":"สวัสดี"}`), id(`{"Text":"สวัสดี","Take":0}`)
	one, same, two := id(`{"Text":"สวัสดี","Take":1}`), id(`{"Text":"สวัสดี","Take":1}`), id(`{"Text":"สวัสดี","Take":2}`)
	if first != again || one == first || same != one || two == one || n != 3 {
		t.Fatal(first, again, one, same, two, n)
	}
}

// ตารางที่แผนของ MCP อ้างถึง หน้าจอขอได้ด้วยเลขไฟล์ ไฟล์ที่ไม่มีบอกชื่อกลับไป
func TestJobTables(t *testing.T) {
	d := t.TempDir()
	csv, f := filepath.Join(d, "a.csv"), filepath.Join(d, "job")
	os.WriteFile(csv, []byte("a,b\nx,1\n"), 0o600)
	plan := func(p string) error {
		b, _ := json.Marshal(obj{"Plan": obj{"name": "x", "scenes": []any{}, "tables": []string{p}}})
		os.WriteFile(f, b, 0o600)
		return nil
	}
	a := testApp(t)
	plan(csv)
	if err := a.readJob(f); err != nil || len(a.job.Files) != 1 || a.job.Files[0] != csv || !strings.Contains(string(a.job.Plan), `"tables":[0]`) {
		t.Fatal(err, a.job)
	}
	plan(filepath.Join(d, "no.csv"))
	if err := a.readJob(f); err == nil {
		t.Fatal("ไฟล์ที่ไม่มีต้องไม่ผ่าน")
	}
}

// แบบคำตอบใหญ่เกินที่โมเดลแก้รับได้ โมเดลร่างทำแทน ส่วนคำขอที่ผิดเรื่องอื่นไม่ลองซ้ำ
func TestChatShape(t *testing.T) {
	var got []string
	raw := "The compiled grammar is too large"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Model string }
		json.NewDecoder(r.Body).Decode(&in)
		got = append(got, in.Model)
		if in.Model == "small" {
			w.WriteHeader(400)
			json.NewEncoder(w).Encode(obj{"error": obj{"message": "Provider returned error", "metadata": obj{"raw": raw}}})
			return
		}
		json.NewEncoder(w).Encode(obj{"choices": []obj{{"message": obj{"content": "{}"}, "finish_reason": "stop"}}, "usage": obj{"cost": 0.01}})
	}))
	defer srv.Close()
	t.Setenv("ADMOVIO_AI", srv.URL)
	t.Setenv("OPENROUTER_API_KEY", "test")
	a := testApp(t)
	if code, b := call(a, "POST", "ai", []byte(`{"edit":"small","draft":"big"}`)); code != 200 {
		t.Fatalf("%d %s", code, b)
	}
	r, err := a.chat(strings.NewReader(`{"Kind":"edit"}`))
	if err != nil || r.(obj)["model"] != "big" || strings.Join(got, " ") != "small big" {
		t.Fatal(err, r, got)
	}
	got = nil
	if _, err = a.chat(strings.NewReader(`{"Kind":"edit","Exact":true}`)); err != errShape || len(got) != 1 {
		t.Fatal("ตอนทดสอบโมเดลต้องไม่ให้โมเดลอื่นทำแทน", err, got)
	}
	got, raw = nil, "max_tokens is wrong"
	if _, err = a.chat(strings.NewReader(`{"Kind":"edit"}`)); err == nil || len(got) != 1 {
		t.Fatal(err, got)
	}
}
