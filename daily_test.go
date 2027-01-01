package main

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// firstSound คืนวินาทีแรกที่ได้ยินเสียงใน PCM 48 kHz สเตอริโอ
func firstSound(pcm []byte) float64 {
	for i := 0; i+1 < len(pcm); i += 2 {
		if v := int16(binary.LittleEndian.Uint16(pcm[i:])); v > 2000 || v < -2000 {
			return float64(i/4) / 48000
		}
	}
	return -1
}

// loudest คืนระดับเสียงสูงสุด 0–1
func loudest(pcm []byte) (top float64) {
	for i := 0; i+1 < len(pcm); i += 2 {
		top = max(top, math.Abs(float64(int16(binary.LittleEndian.Uint16(pcm[i:])))/32768))
	}
	return top
}

// เสียงที่เก็บไปกับคลิปต้องเริ่มตรงกับภาพแรกของช่วงที่เลือก คลิปที่ไม่มีเสียงหรือเงียบสนิทต้องบอกว่าไม่มี
func TestClipSound(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ไม่มี ffmpeg")
	}
	a := testApp(t)
	mk := func(args ...string) []byte {
		f := filepath.Join(t.TempDir(), "x.mp4")
		if b, err := exec.Command("ffmpeg", append(append([]string{"-v", "error", "-f", "lavfi", "-i", "color=red:s=320x180:r=10:d=12"}, args...), "-pix_fmt", "yuv420p", "-t", "12", f)...).CombinedOutput(); err != nil {
			t.Fatalf("%s", b)
		}
		b, _ := os.ReadFile(f)
		return b
	}
	// เงียบ 5 วินาทีแล้วมีเสียง
	beep := []string{"-f", "lavfi", "-i", "aevalsrc='if(gte(t,5),0.5*sin(2*PI*440*t),0)':s=44100:d=12"}
	for _, c := range []struct {
		name string
		b    []byte
		at   float64 // วินาทีที่ได้ยินในช่วงที่ตัดตั้งแต่วินาทีที่ 3 ติดลบคือไม่มีเสียง
	}{
		{"voice", mk(append(beep, "-c:a", "aac")...), 2},
		{"late", mk(append([]string{"-itsoffset", "1"}, beep...)...), 3}, // ช่องเสียงเริ่มช้ากว่าภาพ
		{"quiet", mk("-f", "lavfi", "-i", "anullsrc=r=44100:cl=stereo", "-shortest"), -1},
		{"mute", mk(), -1},
	} {
		if code, b := call(a, "POST", "video/"+c.name+"?off=0", c.b); code != 200 {
			t.Fatalf("%s", b)
		}
		var look struct{ Au bool }
		_, b := call(a, "GET", "video/"+c.name+"?look=0", nil)
		if json.Unmarshal(b, &look); look.Au != (c.name != "mute") {
			t.Errorf("%s: look %s", c.name, b)
		}
		_, h := call(a, "GET", "video/"+c.name+"?hear=3&len=6", nil)
		if got := firstSound(h); got < c.at-.03 || got > c.at+.03 {
			t.Errorf("%s: ฟังก่อนใช้ ได้ยินที่ %.3f อยากได้ %.0f", c.name, got, c.at)
		}
		var cut struct {
			N  int
			Au bool
		}
		_, b = call(a, "POST", "video/"+c.name+"?cut=c"+c.name+"&from=3&len=6", nil)
		json.Unmarshal(b, &cut)
		s, err := os.ReadFile(a.dir("assets", "c"+c.name+".snd"))
		if cut.N != 90 || cut.Au != (c.at >= 0) || (err == nil) != cut.Au {
			t.Errorf("%s: cut %s ไฟล์เสียง %v", c.name, b, err)
			continue
		}
		if cut.Au {
			if got := firstSound(s[44:]); got < c.at-.03 || got > c.at+.03 || wavDur(s) < 5.9 || wavDur(s) > 6.1 {
				t.Errorf("%s: ได้ยินที่ %.3f ยาว %.2f", c.name, got, wavDur(s))
			}
		}
	}
	// ช่องเสียงที่เริ่มช้ากว่าภาพ ตัดตั้งแต่ต้นก็ต้องไม่เลื่อนขึ้นมา
	if _, h := call(a, "GET", "video/late?hear=0&len=8", nil); math.Abs(firstSound(h)-6) > .03 {
		t.Errorf("ตัดตั้งแต่ต้น ได้ยินที่ %.3f", firstSound(h))
	}
	// เสียงโมโนดังเท่าต้นฉบับ ทั้งในคลิปและไฟล์เสียง
	if _, h := call(a, "GET", "video/voice?hear=5&len=5", nil); math.Abs(loudest(h)-.5) > .04 {
		t.Errorf("เสียงในคลิปดัง %.2f", loudest(h))
	}
	if _, h := call(a, "POST", "pcm", tone(300, 1)); math.Abs(loudest(h)-9000./32768) > .01 {
		t.Errorf("ไฟล์เสียงดัง %.2f", loudest(h))
	}
	// เสียงไปกับไฟล์งาน และกลับมาเมื่อเปิดในเครื่องอื่น
	f := filepath.Join(t.TempDir(), "a.admovio")
	doc := []byte(`{"S":{"scenes":[{"asset":"cvoice"}]},"assets":{"cvoice":{"K":"video","n":90,"au":true}}}`)
	if miss, err := a.saveProject(f, doc); err != nil || len(miss) > 0 {
		t.Fatal(miss, err)
	}
	b := testApp(t)
	if _, err := b.openProject(f); err != nil || !exists(b.dir("assets", "cvoice.snd")) {
		t.Fatal("เสียงไม่ไปกับไฟล์งาน", err)
	}
}

func TestHear(t *testing.T) {
	var n atomic.Int32
	var mode atomic.Value
	mode.Store("words")
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/generation") {
			io.WriteString(w, `{"data":{"total_cost":0.0007}}`)
			return
		}
		n.Add(1)
		var in struct {
			Model, Language string
			Format          string                        `json:"response_format"`
			Times           []string                      `json:"timestamp_granularities"`
			Audio           struct{ Data, Format string } `json:"input_audio"`
		}
		json.NewDecoder(r.Body).Decode(&in)
		raw, err := base64.StdEncoding.DecodeString(in.Audio.Data)
		if r.URL.Path != "/audio/transcriptions" || r.Header.Get("Authorization") != "Bearer k" || in.Model != "elevenlabs/scribe-v3" || in.Language != "th" || in.Format != "verbose_json" || len(in.Times) != 1 || in.Audio.Format != "wav" || err != nil || !bytes.HasPrefix(raw, []byte("RIFF")) {
			t.Errorf("คำขอไม่ถูกต้อง %s %+v", r.URL.Path, in.Times)
		}
		w.Header().Set("X-Generation-Id", "gen-9")
		switch mode.Load() {
		case "words":
			io.WriteString(w, `{"text":"ให้ AI","usage":{"seconds":2,"cost":0.0001},"words":[{"word":"ใ","start":0.5,"end":0.6},{"word":" ","start":0.6,"end":0.6},{"word":"ห้","start":0.6,"end":0.7},{"word":"AI","start":0.8,"end":9},{"word":"เกิน","start":5,"end":6}]}`)
		case "segments":
			io.WriteString(w, `{"text":"สวัสดี","segments":[{"id":0,"start":0.1,"end":1.5,"text":"สวัสดี"}]}`)
		case "none":
			io.WriteString(w, `{"text":"","usage":{"cost":0.0001},"words":[]}`)
		case "cut":
			io.WriteString(w, `{"text":"ค`)
		}
	}))
	defer s.Close()
	t.Setenv("OPENROUTER_API_KEY", "k")
	a := testApp(t)
	a.ai.base = s.URL
	type res struct {
		Text, Gen  string
		Words      []piece
		Cost       float64
		Same, Lost bool
		Exact      bool
	}
	ask := func(b []byte) (r res) {
		t.Helper()
		code, o := call(a, "POST", "ai/hear?lang=th", b)
		if code != 200 || json.Unmarshal(o, &r) != nil {
			t.Fatalf("%d %s", code, o)
		}
		return r
	}
	x := tone(300, 2)
	if r := ask(x); r.Text != "ให้ AI" || len(r.Words) != 3 || r.Words[2] != (piece{"AI", .8, 2}) || r.Cost != .0001 || !r.Exact {
		t.Errorf("คำ %+v", r)
	}
	if r := ask(x); !r.Same || r.Cost != 0 || len(r.Words) != 3 || n.Load() != 1 {
		t.Errorf("เสียงเดิมต้องไม่เสียเงินซ้ำ %+v เรียก %d", r, n.Load())
	}
	mode.Store("segments")
	if r := ask(tone(310, 2)); len(r.Words) != 1 || r.Words[0] != (piece{"สวัสดี", .1, 1.5}) || r.Cost != .0007 || !r.Exact || r.Gen != "gen-9" {
		t.Errorf("ประโยค %+v", r)
	}
	mode.Store("none")
	if r := ask(tone(320, 2)); r.Text != "" || r.Words == nil || len(r.Words) != 0 {
		t.Errorf("ไม่มีคำพูด %+v", r)
	}
	mode.Store("cut")
	if r := ask(tone(330, 2)); !r.Lost || r.Gen != "gen-9" {
		t.Errorf("ขาดกลางทาง %+v", r)
	}
	was := n.Load()
	if code, _ := call(a, "POST", "ai/hear", []byte("not a sound")); code != 400 || n.Load() != was {
		t.Error("ไฟล์ที่ไม่ใช่เสียงต้องไม่ถูกส่งออกไป")
	}
}

func put(t *testing.T, a *App, p, body string) {
	t.Helper()
	if code, b := call(a, "POST", p, []byte(body)); code != 200 {
		t.Fatalf("%s: %s", p, b)
	}
}

// สำรองจากเครื่องหนึ่ง กู้ในอีกเครื่องที่มีงานอยู่แล้ว ของทั้งสองเครื่องต้องอยู่ครบ
func TestBackup(t *testing.T) {
	a := testApp(t)
	proj := func(id, name, pic, at string) string {
		return `{"S":{"pid":"` + id + `","name":"` + name + `","at":` + at + `,"scenes":[{"asset":"` + pic + `"}],"opens":[{"asset":"` + pic + `"}],"board":{"parts":[{"id":"web","label":"` + pic + `","asset":"` + pic + `"}]},"said":{"` + pic + `":[["ก",0,1]]}},"assets":{"` + pic + `":{"K":"image"}},"card":{"title":"` + name + `"}}`
	}
	put(t, a, "asset/pic1.img", "ภาพหนึ่ง")
	put(t, a, "asset/shared.img", "ภาพของเครื่องแรก")
	put(t, a, "asset/logo1.img", "โลโก้")
	put(t, a, "asset/unused.img", "ไม่มีงานไหนใช้")
	put(t, a, "projects/save?id=one", proj("one", "หนึ่ง", "pic1", "100"))
	put(t, a, "projects/save?id=both", proj("both", "ใหม่กว่า", "shared", "300"))
	put(t, a, "projects/save?id=mine", proj("mine", "เก่ากว่า", "pic1", "100"))
	put(t, a, "projects/save?id=gone", proj("gone", "ลบแล้ว", "pic1", "100"))
	put(t, a, "projects/drop?id=gone", "")
	deleted := time.Now().Add(-10 * 24 * time.Hour).Truncate(time.Second)
	os.Chtimes(a.dir("trash", "gone.json"), deleted, deleted)
	put(t, a, "brands", `{"list":[{"id":"brand1","name":"ร้านหนึ่ง","logo":"logo1"},{"id":"brand2","name":"ชื่อในไฟล์สำรอง"}],"assets":{"logo1":{"K":"image"}}}`)
	put(t, a, "memory", `{"off":false,"list":[{"t":"ชอบสีส้ม","at":50},{"t":"เหมือนกัน","at":40},{"t":"ผลเก่า","at":30,"k":"abcdef:tiktok"}]}`)
	put(t, a, "plans", `{"list":[{"b":"brand1","from":"2027-01-04","list":[{"id":"t1"},{"id":"t2"}]},{"b":"brand2","from":"2027-01-11","list":[{"id":"t3"}]}]}`)
	put(t, a, "spend", `{"t":1767240000000,"b":"brand1","chat":0.5}`)
	put(t, a, "spend", `{"t":1767240000000,"b":"brand1","chat":0.5}`)
	put(t, a, "ai", `{"newKey":"sk-or-SECRETKEY","cap":77}`)
	f := filepath.Join(t.TempDir(), "b.zip")
	t.Setenv("ADMOVIO_BACKUP", f)
	t.Setenv("ADMOVIO_RESTORE", f)
	if code, b := call(a, "POST", "backup/save?name=x", nil); code != 200 || !strings.Contains(string(b), `"projects":3`) {
		t.Fatalf("%d %s", code, b)
	}
	if _, b := call(a, "GET", "ai", nil); !strings.Contains(string(b), `"backup":1`) {
		t.Errorf("ไม่ได้จดเวลาที่สำรอง %s", b)
	}
	z, err := zip.OpenReader(f)
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	key, _ := seal("sk-or-SECRETKEY")
	for _, e := range z.File {
		names[e.Name] = true
		b, _ := readZip(e, 1<<20)
		if bytes.Contains(b, []byte("SECRETKEY")) || bytes.Contains(b, []byte(key)) {
			t.Errorf("คีย์ AI อยู่ใน %s", e.Name)
		}
	}
	z.Close()
	if names["settings.json"] || names["assets/unused.img"] || !names["assets/pic1.img"] || !names["trash/gone.json"] || !names["spend.jsonl"] {
		t.Fatalf("ในไฟล์สำรอง %v", names)
	}

	b := testApp(t)
	put(t, b, "asset/shared.img", "ภาพของเครื่องที่สอง") // รหัสชนกันแต่คนละภาพ
	put(t, b, "projects/save?id=here", proj("here", "ของเครื่องนี้", "shared", "200"))
	put(t, b, "projects/save?id=both", proj("both", "เก่า", "shared", "200"))
	put(t, b, "projects/save?id=mine", proj("mine", "ใหม่", "shared", "200"))
	put(t, b, "brands", `{"list":[{"id":"brand2","name":"ชื่อในเครื่อง"}]}`)
	put(t, b, "memory", `{"off":true,"list":[{"t":"ใหม่สุด","at":60},{"t":"เหมือนกัน","at":41},{"t":"ผลใหม่","at":35,"k":"abcdef:tiktok"}]}`)
	put(t, b, "plans", `{"list":[{"b":"brand1","from":"2027-01-04","list":[{"id":"t2"},{"id":"t9"}]},{"b":"brand2","from":"2027-01-18","list":[{"id":"t8"}]}]}`)
	put(t, b, "spend", `{"t":1767250000000,"b":"brand2","draw":0.1}`)
	put(t, b, "ai", `{"newKey":"sk-or-KEEP","cap":12}`)
	type res struct {
		Added, Same, Brands, Plans, Broken int
		Swapped                            []string
	}
	run := func() (r res) {
		t.Helper()
		if code, o := call(b, "POST", "backup/open", nil); code != 200 || !strings.Contains(string(o), `"trash":1`) {
			t.Fatalf("%d %s", code, o)
		}
		code, o := call(b, "POST", "backup/restore", nil)
		if code != 200 || json.Unmarshal(o, &r) != nil {
			t.Fatalf("%d %s", code, o)
		}
		return r
	}
	if r := run(); r.Added != 1 || r.Same != 1 || r.Brands != 1 || r.Plans != 1 || r.Broken != 0 || len(r.Swapped) != 1 || r.Swapped[0] != "both" {
		t.Errorf("ผลการกู้ %+v", r)
	}
	type doc struct {
		S struct {
			Name          string
			Scenes, Opens []struct{ Asset string }
			Said          map[string]any
			Board         struct {
				Parts []struct{ ID, Label, Asset string }
			}
		}
		Assets map[string]any
	}
	read := func(id string) (d doc) {
		x, _ := os.ReadFile(b.dir("projects", id+".json"))
		json.Unmarshal(x, &d)
		return d
	}
	both := read("both")
	id := both.S.Scenes[0].Asset
	pic, _ := os.ReadFile(b.dir("assets", id+".img"))
	if both.S.Name != "ใหม่กว่า" || id == "shared" || both.S.Opens[0].Asset != id || both.S.Said[id] == nil || both.Assets[id] == nil || string(pic) != "ภาพของเครื่องแรก" {
		t.Errorf("โปรเจ็คที่เปลี่ยน %+v ภาพ %s", both, pic)
	}
	// ชิ้นส่วนของแผนภาพต้องชี้ไปที่ภาพชุดเดียวกับฉาก ส่วนชื่อที่พิมพ์ไว้ไม่ใช่รหัสภาพ
	if p := both.S.Board.Parts; len(p) != 1 || p[0].Asset != id || p[0].Label != "shared" || p[0].ID != "web" {
		t.Errorf("ชิ้นส่วนของแผนภาพ %+v", p)
	}
	if pic, _ = os.ReadFile(b.dir("assets", "shared.img")); string(pic) != "ภาพของเครื่องที่สอง" || read("here").S.Name != "ของเครื่องนี้" || read("mine").S.Name != "ใหม่" || read("one").S.Name != "หนึ่ง" {
		t.Error("ของในเครื่องถูกทับ")
	}
	titles := map[string]int64{}
	for _, c := range cardsAt(t, b, "projects/trash").List {
		titles[c.Title] = c.Saved
	}
	if len(titles) != 3 || titles["เก่า"] == 0 || titles["เก่ากว่า"] == 0 || titles["ลบแล้ว"] != deleted.UnixMilli() {
		t.Errorf("ถังขยะ %v", titles)
	}
	text := func(p string) string { x, _ := os.ReadFile(b.dir(p)); return string(x) }
	if s := text("brands.json"); !strings.Contains(s, "ร้านหนึ่ง") || !strings.Contains(s, "ชื่อในเครื่อง") || strings.Contains(s, "ชื่อในไฟล์สำรอง") || !strings.Contains(s, `"assets":{"logo1"`) || !exists(b.dir("assets", "logo1.img")) {
		t.Errorf("แบรนด์ %s", s)
	}
	var mem struct {
		Off  bool
		List []struct{ T string }
	}
	json.Unmarshal([]byte(text("memory.json")), &mem)
	got := ""
	for _, m := range mem.List {
		got += m.T + "|"
	}
	if got != "ใหม่สุด|ชอบสีส้ม|เหมือนกัน|ผลใหม่|" || !mem.Off {
		t.Errorf("ความจำ %s %v", got, mem.Off)
	}
	if s := text("plans.json"); !strings.Contains(s, "t1") || !strings.Contains(s, "t9") || strings.Count(s, "t2") != 1 || strings.Contains(s, "t3") || !strings.Contains(s, "t8") {
		t.Errorf("แผน %s", s)
	}
	if s := text("spend.jsonl"); strings.Count(s, "\n") != 3 {
		t.Errorf("สมุด %s", s)
	}
	if s := b.load(); unseal(s.Key) != "sk-or-KEEP" || s.Cap != 12 {
		t.Error("การตั้งค่าของเครื่องนี้เปลี่ยน")
	}
	all := func() string {
		s := text("brands.json") + text("memory.json") + text("plans.json") + text("spend.jsonl")
		l, _ := filepath.Glob(b.dir("*", "*"))
		return s + strings.Join(l, "\n")
	}
	was := all()
	if r := run(); r.Added != 0 || len(r.Swapped) != 0 || r.Brands != 0 || all() != was {
		t.Errorf("กู้ซ้ำแล้วมีของเพิ่ม %+v", r)
	}
}

// แผนโพสต์ในเครื่องที่ยังทำไม่เสร็จไม่ถูกแทนที่ ไม่ว่าแผนในไฟล์สำรองจะเก่าหรือใหม่กว่า
func TestBackupPlans(t *testing.T) {
	in := `{"list":[{"b":"x","from":"2027-02-01","list":[{"id":"new"}]}]}`
	for _, c := range []struct {
		old, want string
		plans     int
	}{
		{`{"list":[{"b":"x","from":"2027-01-04","list":[{"id":"old","done":"post"},{"id":"open","done":""}]}]}`, "open", 1},
		{`{"list":[{"b":"x","from":"2027-03-01","list":[{"id":"open"}]}]}`, "open", 1},
		{`{"list":[{"b":"x","from":"2027-01-04","list":[{"id":"old","done":"post"}]}]}`, "new", 0},
		{`{"list":[{"b":"x","from":"2027-03-01","list":[]}]}`, "new", 0},
		{`{"list":[{"b":"y","from":"2027-03-01","list":[{"id":"open"}]}]}`, "new", 0},
		{``, "new", 0},
	} {
		brands, plans := 0, 0
		b, err := mergeList("plans.json", []byte(c.old), []byte(in), &brands, &plans)
		if err != nil || !strings.Contains(string(b), c.want) || plans != c.plans {
			t.Errorf("%s: %s %d %v", c.old, b, plans, err)
		}
	}
}

// ไฟล์สำรองที่คนอื่นส่งมาเขียนออกนอกโฟลเดอร์ของโปรแกรมไม่ได้ และไฟล์ที่เสียไม่ทำให้ของเดิมหาย
func TestBackupHostile(t *testing.T) {
	a := testApp(t)
	put(t, a, "projects/save?id=ok", `{"S":{"at":5},"assets":{}}`)
	put(t, a, "memory", `{"list":[{"t":"เดิม"}]}`)
	f := filepath.Join(t.TempDir(), "x.zip")
	t.Setenv("ADMOVIO_RESTORE", f)
	write := func(m map[string]string) {
		w, _ := os.Create(f)
		z := zip.NewWriter(w)
		for n, s := range m {
			e, _ := z.Create(n)
			io.WriteString(e, s)
		}
		z.Close()
		w.Close()
	}
	head := `{"app":"admovio-backup","v":1,"at":1}`
	write(map[string]string{"backup.json": head, "../evil.json": "{}", "projects/../../evil.json": "{}", "projects/..\\evil.json": "{}", "assets/../../evil.img": "x", "settings.json": `{"cap":9}`, "auto.json": "{}",
		"projects/bad1.json": `{"S":`, "projects/bad2.json": `{"S":{},"assets":{"../x":{"K":"image"}}}`, "projects/good.json": `{"S":{"at":1},"assets":{}}`, "memory.json": "เสีย"})
	call(a, "POST", "backup/open", nil)
	_, b := call(a, "POST", "backup/restore", nil)
	var r struct{ Added, Broken int }
	json.Unmarshal(b, &r)
	if r.Added != 1 || r.Broken != 3 {
		t.Errorf("%s", b)
	}
	var evil []string
	filepath.Walk(filepath.Dir(a.root), func(p string, _ os.FileInfo, _ error) error {
		if strings.Contains(p, "evil") {
			evil = append(evil, p)
		}
		return nil
	})
	mem, _ := os.ReadFile(a.dir("memory.json"))
	if len(evil) > 0 || exists(a.dir("settings.json")) || exists(a.dir("auto.json")) || !strings.Contains(string(mem), "เดิม") {
		t.Errorf("%v %s", evil, mem)
	}
	for _, m := range []map[string]string{{"project.json": "{}"}, {"backup.json": `{"app":"อื่น"}`}, {"backup.json": `{"app":"admovio-backup","v":2}`}} {
		write(m)
		if code, b := call(a, "POST", "backup/open", nil); code != 400 {
			t.Errorf("รับไฟล์ %v: %s", m, b)
		}
	}
	if code, _ := call(a, "POST", "backup/restore", nil); code != 400 {
		t.Error("กู้ได้ทั้งที่ยังไม่ได้เลือกไฟล์")
	}
}
