package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"golang.org/x/text/encoding/charmap"
)

func xlsx(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for n, s := range files {
		w, err := z.Create(n)
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(s))
	}
	z.Close()
	return b.Bytes()
}

// ตารางจาก Excel, CSV ไทยแบบเก่า และที่คัดลอกมาวาง ต้องได้แถวเดียวกัน
func TestTable(t *testing.T) {
	want := [][]string{{"ชื่อ", "ราคา", "ภาพ"}, {"กาแฟ, ดริป", "85", "a.jpg"}, {"เค้ก", "1290.5", ""}}
	csv := "ชื่อ,ราคา,ภาพ\r\n\"กาแฟ, ดริป\",85,a.jpg\r\n,,\r\nเค้ก,1290.5\r\n"
	old, err := charmap.Windows874.NewEncoder().String(csv)
	if err != nil {
		t.Fatal(err)
	}
	book := map[string]string{
		"xl/workbook.xml":            `<workbook xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="a" r:id="rId7"/><sheet name="b" r:id="rId1"/></sheets></workbook>`,
		"xl/_rels/workbook.xml.rels": `<Relationships><Relationship Id="rId1" Target="worksheets/sheet1.xml"/><Relationship Id="rId7" Target="/xl/worksheets/sheet2.xml"/></Relationships>`,
		"xl/sharedStrings.xml":       `<sst><si><t>ชื่อ</t></si><si><r><t>กาแฟ, </t></r><r><t>ดริป</t></r></si></sst>`,
		"xl/worksheets/sheet1.xml":   `<worksheet><sheetData><row><c><v>1</v></c></row><row><c><v>2</v></c></row></sheetData></worksheet>`,
		"xl/worksheets/sheet2.xml":   `<worksheet><sheetData><row r="1"><c r="A1" t="s"><v>0</v></c><c r="B1" t="inlineStr"><is><t>ราคา</t></is></c><c r="C1" t="str"><v>ภาพ</v></c></row><row r="2"><c r="A2" t="s"><v>1</v></c><c r="B2"><f>80+5</f><v>85.00000000000001</v></c><c r="C2" t="str"><v>a.jpg</v></c></row><row r="4"><c r="A4" t="str"><v>เค้ก</v></c><c r="B4"><v>1290.5</v></c></row></sheetData></worksheet>`,
	}
	a := testApp(t)
	for n, b := range map[string][]byte{"csv": []byte("\xef\xbb\xbf" + csv), "874": []byte(old), "semicolon": []byte("ชื่อ;ราคา;ภาพ\nกาแฟ, ดริป;85;a.jpg\nเค้ก;1290.5;"), "paste": []byte("ชื่อ\tราคา\tภาพ\nกาแฟ, ดริป\t85\ta.jpg\nเค้ก\t1290.5\t"), "xlsx": xlsx(t, book)} {
		var r struct{ Rows [][]string }
		code, out := call(a, "POST", "table", b)
		json.Unmarshal(out, &r)
		if code != 200 || !reflect.DeepEqual(r.Rows, want) {
			t.Errorf("%s: %d %s", n, code, out)
		}
	}
	for n, b := range map[string][]byte{"หัวอย่างเดียว": []byte("a,b\n"), "ว่าง": nil, "ไม่ใช่ตาราง": {0, 1, 2, 3}, "zip อื่น": xlsx(t, map[string]string{"x": "y"})} {
		if code, out := call(a, "POST", "table", b); code != 400 {
			t.Errorf("%s ต้องไม่ผ่าน: %s", n, out)
		}
	}
	if r, err := readTable([]byte("a\n" + strings.Repeat("x\n", 500))); err != nil || len(r) != tableRows {
		t.Errorf("ต้องตัดที่ %d แถว ได้ %d %v", tableRows, len(r), err)
	}
}

// รุ่นใหม่ถูกแจ้ง โหลดได้เฉพาะไฟล์ที่ตรงกับ SHA256SUMS และไม่ถามซ้ำภายในวัน
func TestUpdate(t *testing.T) {
	a := testApp(t)
	t.Setenv("ADMOVIO_DOWNLOADS", t.TempDir())
	name, as := updateFile("v99.0.0")
	if name == "" {
		t.Skip("ไม่มีตัวติดตั้งของเครื่องแบบนี้")
	}
	file, hits, tag := []byte("installer"), 0, "v99.0.0"
	sum := sha256.Sum256(file)
	line := hex.EncodeToString(sum[:]) + "  " + name + "\n"
	var s *httptest.Server
	s = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.Header.Get("User-Agent")+r.URL.String(), version) {
			t.Error("ส่งเลขรุ่นของผู้ใช้ออกไป")
		}
		switch r.URL.Path {
		case "/latest":
			hits++
			fmt.Fprintf(w, `{"tag_name":"%s","body":"notes","assets":[{"name":"SHA256SUMS","browser_download_url":"%s/sums"},{"name":"%s","browser_download_url":"%s/file"}]}`, tag, s.URL, name, s.URL)
		case "/sums":
			w.Write([]byte(line))
		case "/file":
			w.Write(file)
		}
	}))
	defer s.Close()
	t.Setenv("ADMOVIO_UPDATE", s.URL+"/latest")
	check := func(p string) (r struct {
		Version, File string
		Newer         bool
	}) {
		code, b := call(a, "GET", p, nil)
		if json.Unmarshal(b, &r); code != 200 {
			t.Fatalf("%s", b)
		}
		return
	}
	for range 2 {
		if r := check("update"); !r.Newer || r.Version != "99.0.0" || r.File != name {
			t.Fatalf("%+v", r)
		}
	}
	if hits != 1 {
		t.Fatalf("ถาม %d ครั้งในวันเดียว", hits)
	}
	if code, b := call(a, "POST", "update/get", nil); code != 200 {
		t.Fatalf("%s", b)
	}
	f := filepath.Join(downloads(), as)
	if b, _ := os.ReadFile(f); !bytes.Equal(b, file) {
		t.Fatalf("ไฟล์ไม่ตรง %q", b)
	}
	os.Remove(f)
	file = []byte("tampered")
	if code, _ := call(a, "POST", "update/get", nil); code != 400 || exists(f) {
		t.Fatal("ไฟล์ที่ไม่ตรงต้องไม่ถูกเก็บ")
	}
	tag = "v" + version
	if check("update?now=1").Newer || hits != 2 {
		t.Fatal("รุ่นเดียวกันไม่ใช่รุ่นใหม่")
	}
	// ปิดการแจ้งแล้วต้องไม่ถามเอง แต่กดตรวจเองได้
	call(a, "POST", "ai", []byte(`{"noUpdate":true}`))
	os.Remove(a.dir("update.json"))
	if check("update"); hits != 2 {
		t.Fatal("ปิดแล้วยังถาม")
	}
	if check("update?now=1"); hits != 3 {
		t.Fatal("กดตรวจเองต้องถาม")
	}
	for v, want := range map[string]bool{"v0.10.0": true, "v0.9.9": false, "v1.0.0": true, "v0.9.10": true, "v0.9": false, "latest": false, "v1.0.0-rc1": false} {
		if newer(v, "0.9.9") != want {
			t.Errorf("%s ใหม่กว่า 0.9.9 ต้องเป็น %v", v, want)
		}
	}
}

// ส่งออกหลายไฟล์ต้องไม่ทับไฟล์เดิม และชื่อจากตารางต้องไม่พาออกนอกโฟลเดอร์
func TestFreeName(t *testing.T) {
	d := t.TempDir()
	for _, c := range [][2]string{{"คลิป", "คลิป.mp4"}, {"คลิป", "คลิป (2).mp4"}, {"../../x", "-..-x.mp4"}, {`a/b:c*"`, "a-b-c--.mp4"}} {
		f, err := freeName(d, c[0], ".mp4")
		if err != nil || filepath.Dir(f) != d || filepath.Base(f) != c[1] {
			t.Errorf("%q ได้ %q %v", c[0], f, err)
		}
		os.WriteFile(f, nil, 0o600)
	}
	if f, err := freeName(d, " . ", ".mp4"); err != nil || filepath.Dir(f) != d || filepath.Base(f) == ".mp4" {
		t.Errorf("%q %v", f, err)
	}
	for _, x := range []string{filepath.Join(d, "none"), "", "relative"} {
		if _, err := freeName(x, "a", ".mp4"); err == nil {
			t.Errorf("โฟลเดอร์ %q ต้องไม่ผ่าน", x)
		}
	}
}

// โลโก้และฟอนต์ของแบรนด์ไม่ถูกเก็บกวาด แม้ไม่มีคลิปไหนใช้ และฟอนต์เดินทางไปกับไฟล์งาน
func TestBrands(t *testing.T) {
	a := testApp(t)
	old := time.Now().Add(-30 * 24 * time.Hour)
	for _, n := range []string{"logo1.img", "font1.fnt", "loose.img"} {
		os.WriteFile(a.dir("assets", n), []byte(n), 0o600)
		os.Chtimes(a.dir("assets", n), old, old)
	}
	if code, b := call(a, "POST", "brands", []byte(`{"list":[{"id":"aaaaaa","name":"ร้าน"}],"assets":{"logo1":{"K":"image"},"font1":{"K":"font"}}}`)); code != 200 {
		t.Fatalf("%s", b)
	}
	call(a, "POST", "auto?id=one", []byte(`{"S":{"name":"x"},"assets":{}}`))
	call(a, "GET", "auto", nil)
	for n, want := range map[string]bool{"logo1.img": true, "font1.fnt": true, "loose.img": false} {
		if exists(a.dir("assets", n)) != want {
			t.Errorf("%s ควรยังอยู่=%v", n, want)
		}
	}
	if code, _ := call(a, "POST", "brands", []byte(`{"assets":{"../x":{"K":"image"}}}`)); code != 400 {
		t.Error("รหัสสื่อแปลกต้องไม่ผ่าน")
	}
	if _, b := call(a, "GET", "brands", nil); !bytes.Contains(b, []byte("ร้าน")) {
		t.Errorf("%s", b)
	}
	f := filepath.Join(t.TempDir(), "a.admovio")
	if _, err := a.saveProject(f, []byte(`{"S":{"font":"font1"},"assets":{"font1":{"K":"font"}}}`)); err != nil {
		t.Fatal(err)
	}
	b := testApp(t)
	if _, err := b.openProject(f); err != nil {
		t.Fatal(err)
	}
	if l, _ := filepath.Glob(b.dir("assets", "*.fnt")); len(l) != 1 {
		t.Errorf("ฟอนต์ไม่มากับไฟล์งาน %v", l)
	}
}

// เสียงประจำแบรนด์ถูกใช้แทนเสียงในตั้งค่า
func TestBrandVoice(t *testing.T) {
	a := testApp(t)
	t.Setenv("OPENROUTER_API_KEY", "x")
	var got []string
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var b struct{ Voice string }
		json.NewDecoder(r.Body).Decode(&b)
		got = append(got, b.Voice)
		w.Header().Set("Content-Type", "audio/mpeg")
		w.Write(append([]byte("ID3"), make([]byte, 5000)...))
	}))
	defer s.Close()
	a.ai.base = s.URL
	for _, n := range []string{"", "Puck", "", "Puck"} {
		if code, b := call(a, "POST", "ai/voice", []byte(`{"Text":"สวัสดี","Name":"`+n+`"}`)); code != 200 {
			t.Fatalf("%s", b)
		}
	}
	if len(got) != 2 || got[0] == "Puck" || got[1] != "Puck" {
		t.Errorf("เสียงที่ขอ %v", got)
	}
}

// ผู้ช่วย AI ที่ไม่ส่ง DISPLAY มาต้องยังสั่งทำคลิปได้ และเมื่อไม่มีจอจริง ๆ ต้องบอกสาเหตุที่แก้ได้
func TestScreenEnv(t *testing.T) {
	run, x11 := t.TempDir(), t.TempDir()
	none := func([]string) []string { return nil }
	base := []string{"HOME=/h", "XDG_RUNTIME_DIR=" + run}
	if e := screenEnv([]string{"DISPLAY=:5"}, func([]string) []string {
		t.Error("มีจออยู่แล้วไม่ต้องหา")
		return nil
	}, x11); len(e) != 1 {
		t.Errorf("%v", e)
	}
	e := screenEnv(base, func(env []string) []string {
		if getVar(env, "XDG_RUNTIME_DIR") != run {
			t.Error("systemctl ต้องได้ XDG_RUNTIME_DIR")
		}
		return []string{"SECRET=x", "DISPLAY=:0", "XAUTHORITY=/h/.Xauthority"}
	}, x11)
	if getVar(e, "DISPLAY") != ":0" || getVar(e, "XAUTHORITY") != "/h/.Xauthority" || getVar(e, "SECRET") != "" || getVar(e, "HOME") != "/h" {
		t.Errorf("%v", e)
	}
	if e := screenEnv(base, none, x11); hasScreen(e) {
		t.Errorf("ไม่มีจอแต่ได้ %v", e)
	}
	os.WriteFile(filepath.Join(x11, "X3"), nil, 0o600)
	if e := screenEnv(base, none, x11); getVar(e, "DISPLAY") != ":3" {
		t.Errorf("%v", e)
	}
	os.WriteFile(filepath.Join(run, "wayland-0.lock"), nil, 0o600)
	os.WriteFile(filepath.Join(run, "wayland-0"), nil, 0o600)
	if e := screenEnv(base, none, x11); getVar(e, "WAYLAND_DISPLAY") != "wayland-0" {
		t.Errorf("%v", e)
	}
	if e := screenEnv([]string{"HOME=/h"}, none, x11); !strings.HasPrefix(getVar(e, "XDG_RUNTIME_DIR"), "/run/user/") {
		t.Errorf("%v", e)
	}
	if err := runError([]byte("panic: failed to init GTK\n\ngoroutine 1")); !strings.Contains(err.Error(), "no screen") || strings.Contains(err.Error(), "goroutine") {
		t.Error(err)
	}
	if err := runError([]byte("boom")); !strings.Contains(err.Error(), "boom") {
		t.Error(err)
	}
}
