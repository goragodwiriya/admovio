package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image/jpeg"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type cardList struct {
	Days int
	List []struct {
		ID, Title, Brand string
		Saved            int64
	}
}

func cardsAt(t *testing.T, a *App, p string) cardList {
	t.Helper()
	var l cardList
	code, b := call(a, "GET", p, nil)
	if code != 200 || json.Unmarshal(b, &l) != nil {
		t.Fatalf("%s: %d %s", p, code, b)
	}
	return l
}

// ลบแล้วกู้คืนได้ครบทั้งสื่อ รหัสที่ถูกใช้ไปแล้วไม่ถูกทับ และของที่เกินกำหนดหายไปเอง
func TestTrash(t *testing.T) {
	a := testApp(t)
	doc := func(id, name string) []byte {
		return []byte(`{"S":{"pid":"` + id + `","name":"` + name + `","brand":"b1","at":1767240000123},"assets":{"pic":{"K":"image"}},"card":{"title":"` + name + `"}}`)
	}
	media, old := a.dir("assets", "pic.img"), time.Now().Add(-60*24*time.Hour)
	os.WriteFile(media, []byte("x"), 0o600)
	os.Chtimes(media, old, old)
	call(a, "POST", "auto", []byte(`{"S":{}}`)) // โปรแกรมเก็บกวาดเมื่อเปิดงานล่าสุด
	call(a, "POST", "projects/save?id=one", doc("one", "แรก"))
	os.Chtimes(a.dir("projects", "one.json"), old, old)
	if code, b := call(a, "POST", "projects/drop?id=one", nil); code != 200 {
		t.Fatalf("%s", b)
	}
	call(a, "GET", "auto", nil)
	l := cardsAt(t, a, "projects/trash")
	if len(l.List) != 1 || l.Days != 30 || l.List[0].Title != "แรก" || l.List[0].Brand != "b1" || time.Since(time.UnixMilli(l.List[0].Saved)) > time.Minute {
		t.Fatalf("ในถังขยะ %+v", l)
	}
	if !exists(media) {
		t.Fatal("ภาพของโปรเจ็คในถังขยะหายไป")
	}
	if n := len(cardsAt(t, a, "projects").List); n != 0 {
		t.Fatalf("ยังเห็นในคลัง %d", n)
	}
	// รหัสเดิมถูกใช้ไปแล้ว ได้รหัสใหม่ เนื้อหาของทั้งสองงานไม่ปนกัน
	call(a, "POST", "projects/save?id=one", doc("one", "สอง"))
	var r struct{ ID string }
	code, b := call(a, "POST", "projects/restore?id=one", nil)
	json.Unmarshal(b, &r)
	if code != 200 || r.ID == "one" || !assetID.MatchString(r.ID) {
		t.Fatalf("%d %s", code, b)
	}
	if _, b := call(a, "GET", "projects/open?id="+r.ID, nil); !bytes.Contains(b, []byte("แรก")) || !bytes.Contains(b, []byte(`"pid":"`+r.ID+`"`)) || !bytes.Contains(b, []byte("1767240000123")) {
		t.Fatalf("กู้คืนได้ไม่ครบ %s", b)
	}
	if _, b := call(a, "GET", "projects/open?id=one", nil); !bytes.Contains(b, []byte("สอง")) {
		t.Fatalf("งานที่มีอยู่ถูกทับ %s", b)
	}
	if n := len(cardsAt(t, a, "projects/trash").List); n != 0 {
		t.Fatalf("กู้คืนแล้วยังค้างในถัง %d", n)
	}
	// ลบรหัสเดิมซ้ำ ถังขยะเก็บไว้ทั้งสองงาน และกู้คืนได้รหัสเดิมเมื่อว่าง
	call(a, "POST", "projects/drop?id=one", nil)
	call(a, "POST", "projects/save?id=one", doc("one", "สาม"))
	call(a, "POST", "projects/drop?id=one", nil)
	l = cardsAt(t, a, "projects/trash")
	if len(l.List) != 2 {
		t.Fatalf("ในถังขยะ %+v", l)
	}
	third := ""
	for _, c := range l.List {
		if c.Title == "สอง" {
			_, b = call(a, "POST", "projects/restore?id="+c.ID, nil)
		} else {
			third = c.ID
		}
	}
	if !bytes.Contains(b, []byte(`"id":"one"`)) {
		t.Fatalf("รหัสเดิมว่างแล้วต้องได้คืน %s", b)
	}
	for _, id := range []string{"none", "..%2Fauto", ""} {
		if code, _ := call(a, "POST", "projects/restore?id="+id, nil); code != 400 {
			t.Errorf("กู้คืน %q ต้องไม่ผ่าน", id)
		}
	}
	// ครบกำหนดแล้วลบเอง ที่ยังไม่ครบอยู่ต่อ
	call(a, "POST", "projects/drop?id="+r.ID, nil)
	for id, d := range map[string]int{r.ID: 29, third: 31} {
		at := time.Now().Add(-time.Duration(d) * 24 * time.Hour)
		if err := os.Chtimes(a.dir("trash", id+".json"), at, at); err != nil {
			t.Fatal(err)
		}
	}
	call(a, "GET", "auto", nil)
	if l = cardsAt(t, a, "projects/trash"); len(l.List) != 1 || l.List[0].ID != r.ID {
		t.Fatalf("หลังครบกำหนด %+v", l)
	}
	// ลบถาวรแล้วสื่อที่ไม่มีงานไหนใช้ถูกเก็บกวาด
	call(a, "POST", "projects/purge?id="+r.ID, nil)
	call(a, "POST", "projects/drop?id=one", nil)
	call(a, "POST", "projects/purge?id=one", nil)
	call(a, "GET", "auto", nil)
	if n := len(cardsAt(t, a, "projects/trash").List); n != 0 || exists(media) {
		t.Fatalf("ลบถาวรแล้วยังเหลือ %d สื่อ=%v", n, exists(media))
	}
}

func spendOf(t *testing.T, a *App) []spendRow {
	t.Helper()
	var l struct{ List []spendRow }
	if code, b := call(a, "GET", "spend", nil); code != 200 || json.Unmarshal(b, &l) != nil {
		t.Fatalf("%d %s", code, b)
	}
	return l.List
}

// สมุดเริ่มจากยอดของโปรเจ็คที่มีอยู่ครั้งเดียว รวมตามเดือนและแบรนด์ และไม่หายเมื่อลบโปรเจ็ค
func TestSpend(t *testing.T) {
	a := testApp(t)
	at := func(m time.Month) int64 { return time.Date(2026, m, 15, 12, 0, 0, 0, time.Local).UnixMilli() }
	os.WriteFile(a.dir("brands.json"), []byte(`{"list":[{"id":"b1","name":"ร้านกาแฟดอย"}]}`), 0o600)
	call(a, "POST", "projects/save?id=one", fmt.Appendf(nil, `{"S":{"cost":0.35,"at":%d,"brand":"b1","bill":{"chat":0.1,"draw":0.2,"voice":0.05,"guess":0}}}`, at(3)))
	call(a, "POST", "projects/save?id=two", fmt.Appendf(nil, `{"S":{"cost":0.5,"at":%d}}`, at(4))) // ก่อนมี bill
	call(a, "POST", "projects/save?id=three", []byte(`{"S":{"cost":0}}`))
	same := func(x, y float64) bool { return math.Abs(x-y) < 1e-9 }
	l := spendOf(t, a)
	if len(l) != 2 || l[0].Month != "2026-04" || !same(l[0].Guess, .5) || l[1].Month != "2026-03" || l[1].Name != "ร้านกาแฟดอย" || !same(l[1].Chat+l[1].Draw+l[1].Voice, .35) {
		t.Fatalf("%+v", l)
	}
	call(a, "POST", "projects/drop?id=one", nil)
	call(a, "POST", "projects/purge?id=one", nil)
	for _, s := range []string{
		fmt.Sprintf(`{"t":%d,"b":"b1","n":"ร้านกาแฟดอย","guess":0.2}`, at(4)),
		fmt.Sprintf(`{"t":%d,"b":"b1","n":"ดอยคาเฟ่","chat":0.15,"guess":-0.2}`, at(4)), // รู้ยอดจริงแล้ว
	} {
		if code, b := call(a, "POST", "spend", []byte(s)); code != 200 {
			t.Fatalf("%s", b)
		}
	}
	for _, s := range []string{`{`, `{"chat":5000}`, `{"chat":"x"}`} {
		if code, _ := call(a, "POST", "spend", []byte(s)); code != 400 {
			t.Errorf("%s ต้องไม่ถูกจด", s)
		}
	}
	// บรรทัดที่เสียเพราะเครื่องดับกลางทาง ไม่ทำให้ยอดอื่นหาย
	f, _ := os.OpenFile(a.dir("spend.jsonl"), os.O_APPEND|os.O_WRONLY, 0o600)
	f.WriteString("{\"t\":17\n")
	f.Close()
	l = spendOf(t, a)
	if len(l) != 3 || l[2].Month != "2026-03" || !same(l[2].Draw, .2) {
		t.Fatalf("%+v", l)
	}
	for _, r := range l[:2] {
		if r.Month != "2026-04" || r.Brand == "b1" && (r.Name != "ดอยคาเฟ่" || !same(r.Guess, 0) || !same(r.Chat, .15)) || r.Brand == "" && !same(r.Guess, .5) {
			t.Fatalf("%+v", r)
		}
	}
	// เพดานต่อเดือนเก็บในการตั้งค่า ค่าติดลบคือไม่จำกัด
	for in, want := range map[string]string{`{"monthCap":250}`: `"monthCap":250`, `{"monthCap":-5}`: `"monthCap":0`} {
		if _, b := call(a, "POST", "ai", []byte(in)); !bytes.Contains(b, []byte(want)) {
			t.Errorf("%s ได้ %s", in, b)
		}
	}
}

// คลิปยาวส่งเป็นท่อน ดูภาพที่เวลาใดก็ได้ แล้วแตกเฉพาะช่วงที่เลือก
func TestLongVideo(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ไม่มี ffmpeg")
	}
	a, src := testApp(t), filepath.Join(t.TempDir(), "long.webm")
	// แดง 20 วินาที เขียว 20 วินาที น้ำเงิน 5 วินาที
	if b, err := exec.Command("ffmpeg", "-v", "error", "-f", "lavfi", "-i", "color=red:s=320x180:r=10:d=20", "-f", "lavfi", "-i", "color=lime:s=320x180:r=10:d=20", "-f", "lavfi", "-i", "color=blue:s=320x180:r=10:d=5",
		"-filter_complex", "concat=n=3", "-c:v", "libvpx", "-deadline", "realtime", "-cpu-used", "8", "-g", "20", "-live", "1", "-f", "webm", src).CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, b)
	}
	b, _ := os.ReadFile(src)
	half := len(b) / 2
	if code, r := call(a, "POST", fmt.Sprintf("video/abc?off=%d", half), b[half:]); code != 400 {
		t.Fatalf("ท่อนที่ข้ามต้องไม่ผ่าน %s", r)
	}
	os.Remove(a.dir("in-abc"))
	for _, c := range []struct {
		off int
		b   []byte
	}{{0, []byte("ไฟล์เก่า")}, {0, b[:half]}, {half, b[half:]}} {
		if code, r := call(a, "POST", fmt.Sprintf("video/abc?off=%d", c.off), c.b); code != 200 {
			t.Fatalf("%s", r)
		}
	}
	var l struct {
		Dur  float64
		Pics []string
	}
	code, r := call(a, "GET", "video/abc?look=3", nil)
	json.Unmarshal(r, &l)
	if code != 200 || math.Abs(l.Dur-45) > .5 || len(l.Pics) != 3 || !strings.HasPrefix(l.Pics[2], "data:image/jpeg;base64,") {
		t.Fatalf("%d ความยาว %v ภาพ %d", code, l.Dur, len(l.Pics))
	}
	color := func(b []byte) string {
		m, err := jpeg.Decode(bytes.NewReader(b))
		if err != nil {
			t.Fatal(err)
		}
		x, y, z, _ := m.At(m.Bounds().Dx()/2, m.Bounds().Dy()/2).RGBA()
		switch {
		case x > y && x > z:
			return "แดง"
		case y > z:
			return "เขียว"
		}
		return "น้ำเงิน"
	}
	for at, want := range map[string]string{"5": "แดง", "30": "เขียว", "42.5": "น้ำเงิน", "-9": "แดง", "NaN": "แดง"} {
		if code, r := call(a, "GET", "video/abc?at="+at, nil); code != 200 || color(r) != want {
			t.Errorf("ภาพที่ %s ไม่ใช่สี%s", at, want)
		}
	}
	// ช่วง 38 ถึง 42 วินาที เริ่มเขียว จบน้ำเงิน
	if code, r := call(a, "POST", "video/abc?cut=new1&from=38&len=4", nil); code != 200 || !bytes.Contains(r, []byte(`"n":60`)) {
		t.Fatalf("%s", r)
	}
	for n, want := range map[int]string{1: "เขียว", 60: "น้ำเงิน"} {
		if p, _ := os.ReadFile(a.dir("assets", fmt.Sprintf("new1-%04d.jpg", n))); color(p) != want {
			t.Errorf("ภาพที่ %d ไม่ใช่สี%s", n, want)
		}
	}
	if _, r := call(a, "POST", "video/abc?cut=new2&from=0&len=999", nil); !bytes.Contains(r, []byte(`"n":450`)) {
		t.Errorf("ต้องได้ไม่เกิน 30 วินาที %s", r)
	}
	for _, p := range []string{"video/abc?cut=..%2Fx&from=0&len=1", "video/A?look=1", "video/abc", "video/none?look=1"} {
		if code, _ := call(a, "POST", p, nil); code != 400 {
			t.Errorf("%s ต้องไม่ผ่าน", p)
		}
	}
	if code, _ := call(a, "POST", "video/abc?drop=1", nil); code != 200 || exists(a.dir("in-abc")) {
		t.Error("ไฟล์พักไม่ถูกลบ")
	}
}
