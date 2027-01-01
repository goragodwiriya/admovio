package main

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// ทุกโปรเจ็คเปิดกลับมาได้ และสื่อของโปรเจ็คเก่าต้องไม่ถูกเก็บกวาดทิ้ง
func TestProjects(t *testing.T) {
	a := testApp(t)
	doc := func(name, asset string) []byte {
		return []byte(`{"S":{"name":"` + name + `"},"assets":{"` + asset + `":{"K":"image"}},"card":{"title":"` + name + `"}}`)
	}
	old := time.Now().Add(-30 * 24 * time.Hour)
	for _, n := range []string{"p1", "p2", "unused"} {
		f := a.dir("assets", n+".img")
		os.WriteFile(f, []byte(n), 0o600)
		os.Chtimes(f, old, old)
	}
	for _, c := range [][2]string{{"one", "p1"}, {"two", "p2"}} {
		if code, b := call(a, "POST", "auto?id="+c[0], doc(c[0], c[1])); code != 200 {
			t.Fatalf("%s", b)
		}
	}
	if _, b := call(a, "GET", "auto", nil); !bytes.Contains(b, []byte(`"name":"two"`)) {
		t.Fatalf("งานล่าสุดไม่ตรง %s", b)
	}
	for n, want := range map[string]bool{"p1": true, "p2": true, "unused": false} {
		if exists(a.dir("assets", n+".img")) != want {
			t.Errorf("%s ควรยังอยู่=%v", n, want)
		}
	}
	var l struct{ List []struct{ ID, Title string } }
	_, b := call(a, "GET", "projects", nil)
	json.Unmarshal(b, &l)
	if len(l.List) != 2 || l.List[0].ID != "one" || l.List[1].Title != "two" {
		t.Fatalf("%s", b)
	}
	if _, b := call(a, "GET", "projects/open?id=one", nil); !bytes.Contains(b, []byte(`"name":"one"`)) {
		t.Fatalf("%s", b)
	}
	call(a, "POST", "projects/drop?id=one", nil)
	if code, _ := call(a, "GET", "projects/open?id=one", nil); code != 400 {
		t.Fatal("ลบแล้วต้องเปิดไม่ได้")
	}
	for _, id := range []string{"../auto", "a/b", "", "A"} {
		if code, _ := call(a, "POST", "projects/save?id="+id, doc("x", "p1")); code != 400 {
			t.Errorf("รหัส %q ต้องไม่ผ่าน", id)
		}
	}
	// ไฟล์โปรเจ็คที่อ่านไม่ออกต้องไม่ทำให้สื่อถูกลบ
	os.WriteFile(a.dir("projects", "bad.json"), []byte("{"), 0o600)
	os.WriteFile(a.dir("assets", "p3.img"), nil, 0o600)
	os.Chtimes(a.dir("assets", "p3.img"), old, old)
	call(a, "GET", "auto", nil)
	if !exists(a.dir("assets", "p3.img")) {
		t.Error("ลบสื่อทั้งที่อ่านโปรเจ็คไม่ครบ")
	}
}

// เซิร์ฟเวอร์ kb ปลอม รันตัวเทสต์เองเป็นโปรเซสลูก
func TestMain(m *testing.M) {
	if f := os.Getenv("FAKE_KB"); f != "" {
		fakeKB(f)
		return
	}
	os.Exit(m.Run())
}

func fakeKB(log string) {
	in := bufio.NewScanner(os.Stdin)
	for in.Scan() {
		var m struct {
			ID     *int
			Method string
			Params struct {
				Name      string
				Arguments json.RawMessage
			}
		}
		json.Unmarshal(in.Bytes(), &m)
		if m.ID == nil {
			continue
		}
		res := `{}`
		switch m.Method {
		case "tools/list":
			res = `{"tools":[{"name":"knowledge_add"},{"name":"knowledge_search"},{"name":"knowledge_update"}]}`
			if os.Getenv("FAKE_NO_TOOLS") != "" {
				res = `{"tools":[{"name":"other"}]}`
			}
		case "tools/call":
			f, _ := os.OpenFile(log, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
			fmt.Fprintln(f, m.Params.Name, string(m.Params.Arguments))
			f.Close()
			if os.Getenv("FAKE_DIE") != "" {
				return
			}
			text := "✅ เพิ่มความรู้ 'x' สำเร็จ (ID: 77, project:Admovio Clips)"
			if m.Params.Name == "knowledge_search" {
				text = "🔍 พบ 1 รายการ:\n\n═════\n📄 [77] ชอบสีเขียว\n🧭 project: Admovio Clips\n📌 reference | draft | active\n🏷️  admovio\n\nใช้ #0f766e\n\n"
			}
			b, _ := json.Marshal(text)
			res = `{"content":[{"type":"text","text":` + string(b) + `}]}`
		}
		fmt.Println(`{"jsonrpc":"2.0","method":"notifications/message"}`)
		fmt.Printf(`{"jsonrpc":"2.0","id":%d,"result":%s}`+"\n", *m.ID, res)
	}
}

func TestKB(t *testing.T) {
	a := testApp(t)
	defer a.kb.close()
	log := filepath.Join(t.TempDir(), "log")
	exe, _ := os.Executable()
	conf := func(env string) string {
		c, _ := json.Marshal(obj{"mcpServers": obj{"kb": obj{"command": exe, "args": []string{"-x"}, "env": obj{"FAKE_KB": log, "SECRET": "s3cret", env: "1"}}}})
		return string(c)
	}
	post := func(p string, v obj) (int, string) {
		code, b := call(a, "POST", p, mustJSON(v))
		return code, string(b)
	}
	if code, _ := post("kb/add", obj{"Title": "x"}); code != 400 {
		t.Fatal("ยังไม่เชื่อมต้องใช้ไม่ได้")
	}
	for _, c := range []string{"{", `{"mcpServers":{"a":{},"b":{}}}`, `{"url":"https://x"}`, "/no/such/program", conf("FAKE_NO_TOOLS")} {
		if code, b := post("kb/set", obj{"Conf": c}); code != 400 {
			t.Fatalf("%s ต้องไม่ผ่าน %s", c, b)
		}
	}
	code, b := post("kb/set", obj{"Conf": conf("X")})
	if code != 200 || strings.Contains(b, "s3cret") || !strings.Contains(b, `"kb":"`) {
		t.Fatalf("%d %s", code, b)
	}
	if code, b := post("ai", obj{"cap": 3}); code != 200 || strings.Contains(b, "s3cret") || !strings.Contains(b, filepath.Base(exe)) {
		t.Fatalf("บันทึกค่าอื่นแล้ว kb ต้องยังเชื่อมอยู่ และไม่บอกค่าลับ %s", b)
	}
	if code, b := post("kb/add", obj{"Title": "ชอบสีเขียว", "Text": "ใช้ #0f766e"}); code != 200 || !strings.Contains(b, `"id":77`) {
		t.Fatalf("%d %s", code, b)
	}
	post("kb/add", obj{"Title": "ใหม่", "Text": "แก้", "ID": 77})
	if _, b := post("kb/find", obj{"Find": []string{"สี +เขียว*", "", "สี"}}); b != `{"list":["ชอบสีเขียว\n\nใช้ #0f766e"]}`+"\n" {
		t.Fatalf("%s", b)
	}
	got, _ := os.ReadFile(log)
	l := strings.Split(strings.TrimSpace(string(got)), "\n")
	if len(l) != 4 || !strings.HasPrefix(l[0], "knowledge_add") || !strings.Contains(l[0], `"scope_name":"Admovio Clips"`) || !strings.HasPrefix(l[1], "knowledge_update") || strings.Contains(l[1], "scope") || !strings.Contains(l[2], `"query":"สี เขียว"`) || !strings.Contains(l[2], `"scope_name":"Admovio Clips"`) {
		t.Fatalf("%s", got)
	}
	// เซิร์ฟเวอร์ตายกลางทางต้องได้ข้อผิดพลาดทันที และเชื่อมใหม่ได้
	post("kb/set", obj{"Conf": conf("FAKE_DIE")})
	at := time.Now()
	if code, _ := post("kb/find", obj{"Find": []string{"x"}}); code != 400 || time.Since(at) > 5*time.Second {
		t.Fatal("ต้องล้มทันที")
	}
	post("kb/set", obj{"Conf": conf("X")})
	if code, _ := post("kb/find", obj{"Find": []string{"x"}}); code != 200 {
		t.Fatal("ต้องกลับมาใช้ได้")
	}
	if _, b := post("kb/set", obj{"Conf": ""}); !strings.Contains(b, `"kb":""`) {
		t.Fatalf("เลิกเชื่อมไม่ได้ %s", b)
	}
}

func TestKBNotes(t *testing.T) {
	got := kbNotes("🔍 พบ 2 รายการ:\n\n═══\n📄 [1] ชอบสีเขียว\n🧭 project: x\n📌 reference\n\nชอบสีเขียว\n\n═══\n📄 [2] คลิป ก\n\nบรรทัดหนึ่ง\nบรรทัดสอง\n\n")
	if !slices.Equal(got, []string{"ชอบสีเขียว", "คลิป ก\n\nบรรทัดหนึ่ง\nบรรทัดสอง"}) {
		t.Fatalf("%q", got)
	}
}

func testSite(t *testing.T) *httptest.Server {
	pic := image.NewRGBA(image.Rect(0, 0, 800, 500))
	for i := range pic.Pix {
		pic.Pix[i] = byte(i*7) | 0x0f
	}
	var b bytes.Buffer
	png.Encode(&b, pic)
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/p.png":
			w.Header().Set("Content-Type", "image/png")
			w.Write(b.Bytes())
		case "/slow":
			select {
			case <-r.Context().Done():
			case <-time.After(20 * time.Second):
			}
		case "/":
			w.Header().Set("Content-Type", "text/html")
			w.Write([]byte(`<!DOCTYPE html><meta charset="utf-8"><meta name="viewport" content="width=device-width"><title>ร้านทดสอบ</title><meta name="description" content="คำอธิบายร้าน"><meta name="theme-color" content="#FF0000">
<style>body{margin:0;background:#00f}@media(max-width:600px){body{background:#0f0}}section{height:1000px}#cookie-bar{position:fixed;inset:0;background:#000}</style>
<nav>เมนู</nav><main><section><h1>กาแฟดี</h1><p id="t"></p></section><section><h2>เมนู</h2><img src="/p.png" width="800"></section><section><h2>ติดต่อ</h2><p>` + strings.Repeat("รายละเอียดของร้าน ", 30) + `</p></section></main><div id="cookie-bar">ยอมรับคุกกี้</div><script>document.getElementById('t').textContent='ราคา 99 บาท'</script>`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(s.Close)
	return s
}

// อ่านหน้าเว็บจริงด้วยเบราว์เซอร์ในเครื่อง: ได้ข้อความที่สคริปต์เขียน ภาพช่วงต่าง ๆ จอมือถือ และภาพในหน้า
func TestWebPage(t *testing.T) {
	if _, err := browser(); err != nil {
		t.Skip("เครื่องนี้ไม่มีเบราว์เซอร์")
	}
	a, s := testApp(t), testSite(t)
	code, b := call(a, "POST", "web?url="+s.URL+"/", nil)
	var p webPage
	if json.Unmarshal(b, &p); code != 200 || !p.Shot {
		t.Fatalf("%d %.300s", code, b)
	}
	if p.Title != "ร้านทดสอบ" || p.Desc != "คำอธิบายร้าน" || p.Color != "#ff0000" || !strings.Contains(p.Text, "ราคา 99 บาท") {
		t.Errorf("%q %q %q %q", p.Title, p.Desc, p.Color, p.Text)
	}
	var kinds []string
	for _, x := range p.Pics {
		kinds = append(kinds, x.Kind)
		d, _ := base64.StdEncoding.DecodeString(x.Data)
		if x.Kind == "pic" {
			continue
		}
		im, err := jpeg.Decode(bytes.NewReader(d))
		if err != nil {
			t.Fatal(err)
		}
		size, want := im.Bounds().Size(), color.RGBA{0, 0, 255, 255}
		if x.Kind == "phone" {
			want = color.RGBA{0, 255, 0, 255}
			if size != image.Pt(975, 2110) {
				t.Errorf("จอมือถือขนาด %v", size)
			}
		} else if size != image.Pt(2160, 1350) {
			t.Errorf("%s ขนาด %v", x.Kind, size)
		}
		// มุมขวาล่างเป็นสีพื้นของหน้า แถบคุกกี้ต้องไม่บัง
		r, g, bl, _ := im.At(size.X-20, size.Y-20).RGBA()
		near := func(v uint32, w uint8) bool { d := int(v>>8) - int(w); return d > -40 && d < 40 }
		if !near(r, want.R) || !near(g, want.G) || !near(bl, want.B) {
			t.Errorf("%s สีพื้น %d %d %d", x.Kind, r>>8, g>>8, bl>>8)
		}
	}
	if !slices.Equal(kinds, []string{"top", "part", "part", "pic", "phone"}) {
		t.Errorf("%v", kinds)
	}
	if code, b := call(a, "POST", "web?url="+s.URL+"/none", nil); code != 400 || !strings.Contains(string(b), "404") {
		t.Errorf("%d %s", code, b)
	}
	at := time.Now()
	time.AfterFunc(2*time.Second, func() { call(a, "POST", "ai/stop", nil) })
	if _, b := call(a, "POST", "web?url="+s.URL+"/slow", nil); string(b) != "stop" || time.Since(at) > 8*time.Second {
		t.Errorf("กดหยุดแล้วต้องหยุด %s %v", b, time.Since(at))
	}
}

// ไม่มีเบราว์เซอร์ก็ยังอ่านข้อความได้ และลิงก์ที่ไม่ใช่เว็บเปิดไม่ได้
func TestWebText(t *testing.T) {
	a, s := testApp(t), testSite(t)
	t.Setenv("ADMOVIO_BROWSER", "none")
	_, b := call(a, "POST", "web?url="+s.URL+"/", nil)
	var p webPage
	json.Unmarshal(b, &p)
	if p.Shot || p.Title != "ร้านทดสอบ" || p.Desc != "คำอธิบายร้าน" || p.Color != "#ff0000" || !strings.Contains(p.Text, "กาแฟดี") || strings.Contains(p.Text, "getElementById") {
		t.Errorf("%s", b)
	}
	for _, u := range []string{"file:///etc/passwd", "javascript:alert(1)", "", "https://", s.URL + "/none", s.URL + "/p.png"} {
		if code, b := call(a, "POST", "web?url="+strings.ReplaceAll(u, "&", "%26"), nil); code != 400 {
			t.Errorf("%s ต้องไม่ผ่าน %.100s", u, b)
		}
	}
	if u, err := webURL(" example.com/a "); err != nil || u.String() != "https://example.com/a" {
		t.Error(u, err)
	}
}

// งานในคิวส่งออกอยู่ต่อหลังปิดโปรแกรม และสื่อที่งานนั้นใช้ไม่ถูกเก็บกวาด แม้โปรเจ็คถูกลบไปแล้ว
func TestQueueKept(t *testing.T) {
	a := testApp(t)
	old := time.Now().Add(-30 * 24 * time.Hour)
	for _, n := range []string{"q1", "unused"} {
		f := a.dir("assets", n+".img")
		os.WriteFile(f, []byte(n), 0o600)
		os.Chtimes(f, old, old)
	}
	if _, b := call(a, "GET", "qjobs", nil); strings.TrimSpace(string(b)) != "{}" {
		t.Fatalf("%s", b)
	}
	jobs := []byte(`{"jobs":[{"id":"a"}],"docs":{"k":{"S":{},"assets":{"q1":{"K":"image"}}}}}`)
	if code, b := call(a, "POST", "qjobs", jobs); code != 200 {
		t.Fatalf("%s", b)
	}
	if code, _ := call(a, "POST", "qjobs", []byte(`{"docs":{"k":{"assets":{"../x":{"K":"image"}}}}}`)); code != 400 {
		t.Fatal("รหัสสื่อที่ผิดต้องไม่ผ่าน")
	}
	a.tidy([]byte(`{}`))
	if !exists(a.dir("assets", "q1.img")) || exists(a.dir("assets", "unused.img")) {
		t.Fatal("ต้องเหลือเฉพาะสื่อของงานในคิว")
	}
	if _, b := call(a, "GET", "qjobs", nil); !bytes.Contains(b, []byte(`"id":"a"`)) {
		t.Fatalf("%s", b)
	}
	call(a, "POST", "qjobs", []byte(`{}`))
	a.tidy([]byte(`{}`))
	if exists(a.dir("assets", "q1.img")) {
		t.Fatal("คิวว่างแล้วต้องเก็บกวาดได้")
	}
}
