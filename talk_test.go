package main

import (
	"encoding/json"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// ผู้ให้บริการปลอม: ตอบ 202 แล้วทำงานต่อแม้เราเลิกรอ กุญแจเดิมได้งานเดิม
type talkFake struct {
	mu    sync.Mutex
	state string
	keys  []string
	sent  []byte
	part  bool // วิดีโอมาไม่ครบในครั้งแรก
}

func (f *talkFake) set(s string) { f.mu.Lock(); f.state = s; f.mu.Unlock() }

func (f *talkFake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if r.Header.Get("Authorization") != "Bearer k" {
		w.WriteHeader(401)
		return
	}
	switch {
	case r.Method == "POST" && r.URL.Path == "/videos":
		if f.state == "busy" {
			w.WriteHeader(402)
			io.WriteString(w, `{"error":{"message":"Your in-flight budget is exhausted"}}`)
			return
		}
		f.keys = append(f.keys, r.Header.Get("Idempotency-Key"))
		f.sent, _ = io.ReadAll(r.Body)
		w.WriteHeader(202)
		io.WriteString(w, `{"id":"gen-vid-1","status":"pending"}`)
	case r.URL.Path == "/videos/gen-vid-1":
		switch f.state {
		case "done":
			io.WriteString(w, `{"status":"completed","usage":{"cost":0.11}}`)
		case "fail":
			io.WriteString(w, `{"status":"failed","error":{"message":"face not found"}}`)
		default:
			io.WriteString(w, `{"status":"in_progress"}`)
		}
	case r.URL.Path == "/videos/gen-vid-1/content":
		if f.part {
			f.part = false
			io.WriteString(w, "<html>")
			return
		}
		io.WriteString(w, "\x00\x00\x00\x18ftypmp42"+strings.Repeat("x", 2000))
	default:
		w.WriteHeader(404)
	}
}

func TestTalk(t *testing.T) {
	t.Setenv("OPENROUTER_API_KEY", "k")
	a := testApp(t)
	f := &talkFake{state: "run"}
	s := httptest.NewServer(f)
	defer s.Close()
	a.ai.base = s.URL
	p := talkPoll
	talkPoll = 20 * time.Millisecond
	defer func() { talkPoll = p }()
	type res struct {
		ID, Bad    string
		Cost, Was  float64
		Lost, Same bool
	}
	ask := func(prompt string, sec float64) (int, res, string) {
		b, _ := json.Marshal(obj{"Image": []byte("\xff\xd8\xff\xe0 ภาพ"), "Sound": wav(make([]byte, int(sec*48000)), 24000, 1), "Prompt": prompt})
		code, out := call(a, "POST", "ai/talk", b)
		var r res
		json.Unmarshal(out, &r)
		return code, r, string(out)
	}
	near := func(x, y float64) bool { return math.Abs(x-y) < 1e-9 }

	// เสียงยาวเกินไม่ถูกส่ง และเงินที่ถูกกันไว้ไม่ใช่เงินหมด
	if code, _, m := ask("a", 31); code != 400 || len(f.keys) != 0 {
		t.Fatal(code, m)
	}
	f.set("busy")
	if code, _, m := ask("a", 2); code != 400 || !strings.Contains(m, "กันเงินไว้") {
		t.Fatal(code, m)
	}

	// ยกเลิกระหว่างรอ นับยอดประมาณครั้งเดียว แล้วรับงานเดิมต่อโดยไม่ส่งใหม่
	f.set("run")
	for i, want := range []float64{.1, 0} {
		time.AfterFunc(150*time.Millisecond, func() { call(a, "POST", "ai/stop", nil) })
		if code, r, m := ask("a", 2); code != 200 || !r.Lost || r.Bad != "stop" || !near(r.Cost, want) {
			t.Fatal(i, code, m)
		}
	}
	f.mu.Lock()
	f.part = true
	f.mu.Unlock()
	f.set("done")
	code, r, m := ask("a", 2)
	if code != 200 || r.Lost || !near(r.Cost, .11) || !near(r.Was, .1) || !talkFile.MatchString(r.ID+".mp4") || len(f.keys) != 1 {
		t.Fatal(code, m, f.keys)
	}
	if code, b := call(a, "GET", "asset/"+r.ID+".mp4", nil); code != 200 || string(b[4:8]) != "ftyp" {
		t.Fatal(code)
	}
	var q struct {
		Refs []struct {
			Type  string
			Image struct{ URL string } `json:"image_url"`
			Audio struct{ URL string } `json:"audio_url"`
		} `json:"input_references"`
	}
	if json.Unmarshal(f.sent, &q) != nil || len(q.Refs) != 2 || !strings.HasPrefix(q.Refs[0].Image.URL, "data:image/jpeg;base64,") || !strings.HasPrefix(q.Refs[1].Audio.URL, "data:audio/") {
		t.Fatal(string(f.sent[:200]))
	}
	if exists(a.dir("assets", r.ID+".job")) {
		t.Error("ใบจดงานที่เสร็จแล้วยังอยู่")
	}
	// ขอซ้ำได้ไฟล์เดิม ไม่เสียเงิน
	if _, r, m := ask("a", 2); !r.Same || r.Cost != 0 || len(f.keys) != 1 {
		t.Fatal(m)
	}

	// งานที่ล้มไม่คิดเงิน บอกเหตุผล และครั้งหน้าใช้กุญแจใหม่
	f.set("fail")
	if code, r, m := ask("b", 2); code != 200 || r.Cost != 0 || !strings.Contains(r.Bad, "face not found") {
		t.Fatal(code, m)
	}
	f.set("done")
	if _, r, m := ask("b", 2); r.ID == "" || len(f.keys) != 3 || f.keys[1] == f.keys[2] {
		t.Fatal(m, f.keys)
	}

	// เขียนทับไฟล์คลิปจากหน้าจอไม่ได้
	if code, _ := call(a, "POST", "asset/"+r.ID+".mp4", []byte("x")); code != 400 {
		t.Error("เขียนทับไฟล์คลิปได้")
	}
}

// ภาพคนพูดต้องไม่ถูกลบ และติดไปกับไฟล์สำรอง ยอดคนพูดอยู่ในสมุด
func TestFacesKept(t *testing.T) {
	a := testApp(t)
	if code, b := call(a, "POST", "faces", []byte(`{"list":[{"asset":"face1","name":"ก"}],"assets":{"face1":{"K":"image"}}}`)); code != 200 {
		t.Fatal(string(b))
	}
	keep := map[string]bool{}
	if !a.kept(keep) || !keep["face1.img"] {
		t.Error("ภาพคนพูดไม่ถูกเก็บไว้", keep)
	}
	out, err := mergeList("faces.json", []byte(`{"list":[{"asset":"face1","name":"ก"}]}`), []byte(`{"list":[{"asset":"face1","name":"ข"},{"asset":"face2","name":"ค"}],"assets":{"face2":{"K":"image"}}}`), new(int), new(int))
	if err != nil || strings.Count(string(out), `"asset"`) != 2 || strings.Contains(string(out), "ข") {
		t.Error(string(out), err)
	}
	call(a, "POST", "spend", []byte(`{"talk":0.2}`))
	if l := a.spendRows(); len(l) != 1 || l[0].Talk != .2 {
		t.Error(l)
	}
}

// อินโทรและปิดท้ายที่เก็บไว้: สื่อของมันไม่ถูกกวาดทิ้ง รวมตามรหัสตอนกู้สำรอง และเปลี่ยนชื่อสื่อได้ทั้งในคลังและในงาน
func TestBumps(t *testing.T) {
	a := testApp(t)
	in := []byte(`{"list":[{"id":"intro1","k":"i","art":"art1","snd":"snd1","logo":"logo1"}],"assets":{"art1":{"K":"image","svg":true},"snd1":{"K":"sound"},"logo1":{"K":"image"}}}`)
	if code, b := call(a, "POST", "bumps", in); code != 200 {
		t.Fatal(code, string(b))
	}
	keep := map[string]bool{}
	if !a.kept(keep) || !keep["art1.img"] || !keep["snd1.snd"] || !keep["logo1.img"] {
		t.Fatal(keep)
	}
	out, err := mergeList("bumps.json", in, []byte(`{"list":[{"id":"intro1","k":"i","n":"x"},{"id":"end001","k":"o"}]}`), new(int), new(int))
	if err != nil || strings.Count(string(out), `"id"`) != 2 || strings.Contains(string(out), `"n":"x"`) {
		t.Fatal(string(out), err)
	}
	to := map[string]string{"art1": "artN", "snd1": "sndN", "logo1": "logoN"}
	for _, doc := range []string{string(in), `{"S":{"bump":{"i":{"art":"art1"},"o":{"snd":"snd1","logo":"logo1"}}}}`} {
		b, err := renameAssets([]byte(doc), to)
		if err != nil || strings.Contains(string(b), "art1") || strings.Contains(string(b), "snd1") || strings.Contains(string(b), "logo1") {
			t.Fatal(string(b), err)
		}
	}
}

// แม่แบบของผู้ใช้: สื่อในฉากที่เก็บไว้ไม่ถูกกวาดทิ้ง รวมตามรหัสตอนกู้สำรอง และเปลี่ยนชื่อสื่อครบทุกช่อง
func TestTemplates(t *testing.T) {
	a := testApp(t)
	in := []byte(`{"list":[{"id":"tplone","n":"pic001","S":{"music":"snd001","blur":{"pic001":[]},"mas":{"own":{"id":"own001"}},"bump":{"i":{"art":"art001"}},"scenes":[{"asset":"pic001","asset2":"pic002","title":"pic001"}]}}],"assets":{"pic001":{"K":"image"},"pic002":{"K":"image"},"snd001":{"K":"sound"},"own001":{"K":"image"},"art001":{"K":"image"}}}`)
	if code, b := call(a, "POST", "tpls", in); code != 200 {
		t.Fatal(code, string(b))
	}
	keep := map[string]bool{}
	if !a.kept(keep) || !keep["pic001.img"] || !keep["snd001.snd"] {
		t.Fatal(keep)
	}
	out, err := mergeList("tpls.json", in, []byte(`{"list":[{"id":"tplone","n":"x"},{"id":"tpltwo"}]}`), new(int), new(int))
	if err != nil || strings.Count(string(out), `"id":"tpl`) != 2 || strings.Contains(string(out), `"n":"x"`) {
		t.Fatal(string(out), err)
	}
	b, err := renameAssets(in, map[string]string{"pic001": "newpic", "pic002": "newtwo", "snd001": "newsnd", "own001": "newown", "art001": "newart"})
	if err != nil || strings.Count(string(b), "pic001") != 2 { // เหลือเฉพาะชื่อแม่แบบและข้อความของผู้ใช้
		t.Fatal(string(b), err)
	}
	for _, k := range []string{"pic002", "snd001", "own001", "art001"} {
		if strings.Contains(string(b), k) {
			t.Error(k, string(b))
		}
	}
}
