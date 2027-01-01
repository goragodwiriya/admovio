package main

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func pngOf(w, h int) string {
	var b bytes.Buffer
	png.Encode(&b, image.NewGray(image.Rect(0, 0, w, h)))
	return b.String()
}

func readDocT(t *testing.T, a *App, b []byte) (d document) {
	t.Helper()
	code, o := call(a, "POST", "doc", b)
	if code != 200 {
		t.Fatalf("%d %s", code, o)
	}
	if err := json.Unmarshal(o, &d); err != nil {
		t.Fatal(err)
	}
	return d
}

const ooxmlRels = `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">`

func TestDocWord(t *testing.T) {
	a := testApp(t)
	d := readDocT(t, a, xlsx(t, map[string]string{
		"word/document.xml": `<w:document xmlns:w="w" xmlns:a="a" xmlns:r="r" xmlns:mc="mc"><w:body>
<w:p><w:pPr><w:pStyle w:val="Heading1"/></w:pPr><w:r><w:t>คู่มือ</w:t></w:r><w:r><w:t xml:space="preserve"> ร้านกาแฟ</w:t></w:r></w:p>
<w:p><w:r><w:t>เปิด 8 โมง</w:t><w:br/><w:t>ปิด 6 โมง</w:t></w:r><w:r><w:delText>ลบแล้ว</w:delText><w:instrText>HYPERLINK "https://evil.example"</w:instrText></w:r></w:p>
<w:tbl><w:tr><w:tc><w:p><w:r><w:t>ลาเต้</w:t></w:r></w:p></w:tc><w:tc><w:p><w:r><w:t>60</w:t></w:r></w:p></w:tc></w:tr></w:tbl>
<mc:AlternateContent><mc:Choice><w:p><w:r><w:t>กล่องเดียว</w:t></w:r></w:p></mc:Choice><mc:Fallback><w:p><w:r><w:t>กล่องเดียว</w:t></w:r></w:p></mc:Fallback></mc:AlternateContent>
<w:p><w:r><w:lastRenderedPageBreak/><w:t>หน้าสอง</w:t><a:blip r:embed="p1"/><a:blip r:embed="p2"/><a:blip r:embed="out"/></w:r></w:p>
<w:p><w:r><w:br w:type="page"/><w:t>หน้าสาม &amp; จบ</w:t></w:r></w:p></w:body></w:document>`,
		"word/_rels/document.xml.rels": ooxmlRels + `<Relationship Id="p1" Type="x/image" Target="media/a.png"/><Relationship Id="p2" Type="x/image" Target="media/dot.png"/><Relationship Id="out" Type="x/image" Target="https://evil.example/x.png" TargetMode="External"/></Relationships>`,
		"word/media/a.png":             pngOf(400, 300),
		"word/media/dot.png":           pngOf(20, 20),
	}))
	if d.Kind != "docx" || len(d.Pages) != 3 || d.Pages[0] != "# คู่มือ ร้านกาแฟ\nเปิด 8 โมง\nปิด 6 โมง\nลาเต้ | 60 | \nกล่องเดียว" || d.Pages[1] != "หน้าสอง" || d.Pages[2] != "หน้าสาม & จบ" {
		t.Errorf("%q", d.Pages)
	}
	if len(d.Pics) != 1 || d.Pics[0].Page != 2 || d.Pics[0].Mime != "image/png" || string(d.Pics[0].Data) != pngOf(400, 300) {
		t.Errorf("ภาพ %d", len(d.Pics))
	}
}

func TestDocSlides(t *testing.T) {
	a := testApp(t)
	slide := func(show, body string) string {
		return `<p:sld xmlns:p="p" xmlns:a="a" xmlns:r="r"` + show + `><p:cSld><p:spTree>` + body + `</p:spTree></p:cSld></p:sld>`
	}
	box := func(kind, text string) string {
		return `<p:sp><p:nvSpPr><p:nvPr><p:ph type="` + kind + `"/></p:nvPr></p:nvSpPr><p:txBody><a:p><a:r><a:t>` + text + `</a:t></a:r></a:p></p:txBody></p:sp>`
	}
	d := readDocT(t, a, xlsx(t, map[string]string{
		"ppt/presentation.xml":             `<p:presentation xmlns:p="p" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><p:sldIdLst><p:sldId id="1" r:id="b"/><p:sldId id="2" r:id="h"/><p:sldId id="3" r:id="a"/></p:sldIdLst></p:presentation>`,
		"ppt/_rels/presentation.xml.rels":  ooxmlRels + `<Relationship Id="a" Type="x/slide" Target="slides/slide1.xml"/><Relationship Id="b" Type="x/slide" Target="/ppt/slides/slide2.xml"/><Relationship Id="h" Type="x/slide" Target="slides/slide3.xml"/></Relationships>`,
		"ppt/slides/slide1.xml":            slide("", box("title", "ปิดท้าย")+`<p:pic><a:blip r:embed="i"/></p:pic>`),
		"ppt/slides/_rels/slide1.xml.rels": ooxmlRels + `<Relationship Id="i" Type="x/image" Target="../media/a.png"/></Relationships>`,
		"ppt/slides/slide2.xml":            slide("", box("title", "เปิดเรื่อง")+box("sldNum", "1")+box("body", "ข้อแรก")),
		"ppt/slides/_rels/slide2.xml.rels": ooxmlRels + `<Relationship Id="n" Type="x/notesSlide" Target="../notesSlides/n.xml"/></Relationships>`,
		"ppt/slides/slide3.xml":            slide(` show="0"`, box("title", "ซ่อนอยู่")),
		"ppt/notesSlides/n.xml":            slide("", box("sldNum", "9")+box("body", "พูดช้า ๆ")),
		"ppt/media/a.png":                  pngOf(300, 200),
	}))
	if d.Kind != "pptx" || len(d.Pages) != 2 || d.Pages[0] != "เปิดเรื่อง\nข้อแรก\n\nโน้ตผู้บรรยาย: พูดช้า ๆ" || d.Pages[1] != "ปิดท้าย" {
		t.Errorf("%q", d.Pages)
	}
	if len(d.Pics) != 1 || d.Pics[0].Page != 2 {
		t.Errorf("ภาพ %+v", len(d.Pics))
	}
}

func TestDocText(t *testing.T) {
	a := testApp(t)
	if d := readDocT(t, a, []byte("\xef\xbb\xbfหัวข้อ\r\nเนื้อหา")); d.Kind != "text" || len(d.Pages) != 1 || d.Pages[0] != "หัวข้อ\nเนื้อหา" {
		t.Errorf("%+v", d)
	}
	if d := readDocT(t, a, []byte{0xa1, 0xd2, 0xe1, 0xbf}); d.Pages[0] != "กาแฟ" { // Windows-874
		t.Errorf("%q", d.Pages)
	}
	if d := readDocT(t, a, []byte(strings.Repeat("ย่อหน้าหนึ่งที่ยาวพอสมควร\n", 600))); len(d.Pages) < 4 || d.Cut {
		t.Errorf("แบ่งหน้าได้ %d", len(d.Pages))
	}
	if d := readDocT(t, a, []byte(strings.Repeat("ก", docText+10))); !d.Cut {
		t.Error("ยาวเกินแล้วไม่บอก")
	}
	var huge bytes.Buffer // ไฟล์เล็กที่แตกออกมาใหญ่มาก
	z := zip.NewWriter(&huge)
	w, _ := z.Create("word/document.xml")
	io.Copy(w, io.LimitReader(zero{}, 65<<20))
	z.Close()
	for n, b := range map[string][]byte{"แบบเก่า": []byte("\xd0\xcf\x11\xe0xxxx"), "ว่าง": []byte(" \n"), "ไฟล์อื่น": []byte("\x7fELF\x00\x00"), "zip อื่น": xlsx(t, map[string]string{"xl/workbook.xml": "<a/>"}), "zip เสีย": []byte("PK\x03\x04เสีย"), "ระเบิด": huge.Bytes()} {
		if code, o := call(a, "POST", "doc", b); code == 200 {
			t.Errorf("%s เปิดได้ %.80s", n, o)
		}
	}
}

type zero struct{}

func (zero) Read(b []byte) (int, error) {
	for i := range b {
		b[i] = ' '
	}
	return len(b), nil
}

func TestImage(t *testing.T) {
	a := testApp(t)
	t.Setenv("OPENROUTER_API_KEY", "k")
	reply, sent := "", map[string]any{}
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/images" {
			http.NotFound(w, r)
			return
		}
		json.NewDecoder(r.Body).Decode(&sent)
		io.WriteString(w, reply)
	}))
	defer s.Close()
	a.ai.base = s.URL
	pic := pngOf(8, 8)
	reply = `{"data":[{"b64_json":"` + base64.StdEncoding.EncodeToString([]byte(pic)) + `","media_type":"image/png"}],"usage":{"cost":0.034}}`
	code, o := call(a, "POST", "ai/image", []byte(`{"Prompt":"ร้านกาแฟตอนเช้า","Ratio":"16:9"}`))
	var d struct {
		ID, Bad string
		Cost    float64
		Exact   bool
	}
	json.Unmarshal(o, &d)
	if code != 200 || d.Cost != .034 || !d.Exact || !assetID.MatchString(d.ID) || sent["model"] != defaults().Image || sent["aspect_ratio"] != "16:9" {
		t.Fatalf("%d %s %v", code, o, sent)
	}
	if _, b := call(a, "GET", "asset/"+d.ID+".img", nil); string(b) != pic {
		t.Error("ไฟล์ภาพไม่ตรง")
	}
	// จ่ายแล้วแต่ไม่ใช่ภาพ ต้องนับเงินและบอกผู้ใช้
	reply = `{"data":[{"b64_json":"` + base64.StdEncoding.EncodeToString([]byte("<svg onload=x>")) + `"}],"usage":{"cost":0.02}}`
	code, o = call(a, "POST", "ai/image", []byte(`{"Prompt":"x","Ratio":"1:1"}`))
	if d.Bad, d.ID = "", ""; json.Unmarshal(o, &d) != nil || code != 200 || d.Bad == "" || d.ID != "" || d.Cost != .02 {
		t.Errorf("%d %s", code, o)
	}
	for _, q := range []string{`{"Prompt":"","Ratio":"1:1"}`, `{"Prompt":"x","Ratio":"2:1"}`} {
		if code, _ := call(a, "POST", "ai/image", []byte(q)); code == 200 {
			t.Errorf("%s ผ่าน", q)
		}
	}
}

// รหัสภาพชนกันตอนเปิดไฟล์งาน ภาพปกต้องเปลี่ยนตาม แต่ข้อความบนปกไม่ถูกแตะ
func TestRenameCover(t *testing.T) {
	b, err := renameAssets([]byte(`{"S":{"cover":{"t":"aaaaaa","img":"aaaaaa","pic":"aaaaaa"},"scenes":[]},"assets":{"aaaaaa":{"K":"image"}}}`), map[string]string{"aaaaaa": "bbbbbb"})
	if s := string(b); err != nil || !strings.Contains(s, `"img":"bbbbbb"`) || !strings.Contains(s, `"pic":"bbbbbb"`) || !strings.Contains(s, `"t":"aaaaaa"`) {
		t.Errorf("ได้ %s %v", s, err)
	}
	if _, err := renameAssets([]byte(`{"S":{"cover":null}}`), map[string]string{"aaaaaa": "bbbbbb"}); err != nil {
		t.Error(err)
	}
}

// รหัสเสียงชนกับของในเครื่อง จุดตัดประโยคต้องตามเสียงไปด้วย
func TestRenameCut(t *testing.T) {
	b, err := renameAssets([]byte(`{"S":{"scenes":[{"snd":"aaaaaa","cut":{"id":"aaaaaa","v":"aaaaaa"}},{"snd":"cccccc"}]}}`), map[string]string{"aaaaaa": "bbbbbb"})
	if err != nil || !strings.Contains(string(b), `"cut":{"id":"bbbbbb","v":"aaaaaa"}`) || !strings.Contains(string(b), `"snd":"bbbbbb"`) {
		t.Fatal(string(b), err)
	}
}
