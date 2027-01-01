package main

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"path"
	"slices"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding/charmap"
)

// อ่านเอกสารเพื่อทำคลิป: Word, PowerPoint และข้อความล้วน เอาเฉพาะข้อความกับภาพ ส่วน PDF หน้าจออ่านเองด้วย pdf.js
// เนื้อหาเป็นข้อมูลของผู้ใช้ ไม่มีการเปิดลิงก์หรือไฟล์ที่เอกสารอ้างถึง
const (
	docMax     = 80 << 20 // ไฟล์ที่รับ
	docText    = 400000   // ตัวอักษรที่อ่าน
	docPics    = 30
	docPicMax  = 12 << 20
	docPicAll  = 40 << 20
	docPageLen = 3000 // ข้อความล้วนไม่มีหน้า จึงแบ่งเองราวหน้าละเท่านี้
)

type docPic struct {
	Name string `json:"name"`
	Mime string `json:"mime"`
	Data []byte `json:"data"`
	Page int    `json:"page"` // หน้าหรือสไลด์ที่ภาพอยู่ เริ่มที่ 1
}

type document struct {
	Kind  string   `json:"kind"`
	Pages []string `json:"pages"`
	Pics  []docPic `json:"pics"`
	Cut   bool     `json:"cut"` // ยาวเกินที่อ่านได้
}

func readDoc(b []byte) (*document, error) {
	switch {
	case bytes.HasPrefix(b, []byte("\xd0\xcf\x11\xe0")):
		return nil, bad("ไฟล์นี้เป็นแบบเก่าหรือมีรหัสผ่าน เปิดใน Word หรือ PowerPoint แล้วบันทึกเป็น .docx หรือ .pptx ก่อน")
	case bytes.HasPrefix(b, []byte("PK\x03\x04")):
		z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
		if err != nil {
			return nil, bad("เปิดเอกสารนี้ไม่ได้ ไฟล์อาจเสีย")
		}
		d := &docZip{z: z}
		switch {
		case d.has("word/document.xml"):
			d.out.Kind = "docx"
			err = d.word()
		case d.has("ppt/presentation.xml"):
			d.out.Kind = "pptx"
			err = d.slides()
		default:
			return nil, bad("ใช้ไฟล์ .pdf, .docx, .pptx, .txt หรือ .md")
		}
		if err != nil {
			return nil, bad("เปิดเอกสารนี้ไม่ได้ ไฟล์อาจเสีย")
		}
		return d.done()
	case bytes.IndexByte(b, 0) >= 0:
		return nil, bad("ใช้ไฟล์ .pdf, .docx, .pptx, .txt หรือ .md")
	}
	b = bytes.TrimPrefix(b, []byte("\xef\xbb\xbf"))
	if !utf8.Valid(b) {
		b, _ = charmap.Windows874.NewDecoder().Bytes(b)
	}
	d := &docZip{}
	d.out.Kind = "text"
	page := ""
	for _, p := range strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n") {
		if page += p + "\n"; utf8.RuneCountInString(page) > docPageLen {
			d.out.Pages, page = append(d.out.Pages, page), ""
		}
	}
	d.out.Pages = append(d.out.Pages, page)
	return d.done()
}

type docZip struct {
	z     *zip.Reader
	out   document
	bytes int
}

// done เก็บเฉพาะหน้าที่มีข้อความหรือภาพ และไม่เกินที่อ่านได้
func (d *docZip) done() (*document, error) {
	n, any := 0, false
	for i, p := range d.out.Pages {
		p = strings.TrimSpace(p)
		r := utf8.RuneCountInString(p)
		if n+r > docText {
			p, d.out.Cut = clipText(p, max(0, docText-n)), true
		}
		n += r
		any = any || p != ""
		d.out.Pages[i] = p
	}
	if !any && len(d.out.Pics) == 0 {
		return nil, bad("เอกสารนี้ไม่มีข้อความให้อ่าน")
	}
	if d.out.Pics == nil {
		d.out.Pics = []docPic{}
	}
	return &d.out, nil
}

func (d *docZip) has(name string) bool {
	f, err := d.z.Open(name)
	if err == nil {
		f.Close()
	}
	return err == nil
}

func (d *docZip) read(name string, limit int64) ([]byte, error) {
	f, err := d.z.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err == nil && int64(len(b)) > limit {
		err = io.ErrShortBuffer
	}
	return b, err
}

type docRel struct{ kind, to string }

// rels คือไฟล์ที่ส่วนนี้ของเอกสารอ้างถึง เฉพาะที่อยู่ในไฟล์เดียวกัน
func (d *docZip) rels(part string) map[string]docRel {
	out := map[string]docRel{}
	b, err := d.read(path.Join(path.Dir(part), "_rels", path.Base(part)+".rels"), 8<<20)
	if err != nil {
		return out
	}
	var x struct {
		Rel []struct {
			ID     string `xml:"Id,attr"`
			Type   string `xml:"Type,attr"`
			Target string `xml:"Target,attr"`
			Mode   string `xml:"TargetMode,attr"`
		} `xml:"Relationship"`
	}
	xml.Unmarshal(b, &x)
	for _, r := range x.Rel {
		if r.Mode == "External" {
			continue
		}
		to := path.Join(path.Dir(part), r.Target)
		if strings.HasPrefix(r.Target, "/") {
			to = path.Clean(r.Target[1:])
		}
		out[r.ID] = docRel{path.Base(r.Type), to}
	}
	return out
}

func attr(e xml.StartElement, name string) string {
	for _, a := range e.Attr {
		if a.Name.Local == name {
			return a.Value
		}
	}
	return ""
}

// pic เก็บภาพที่เปิดได้และใหญ่พอ ไอคอนและเส้นตกแต่งข้ามไป
func (d *docZip) pic(name string, page int) {
	if len(d.out.Pics) >= docPics {
		return
	}
	for _, p := range d.out.Pics {
		if p.Name == path.Base(name) {
			return
		}
	}
	b, err := d.read(name, docPicMax)
	if err != nil || d.bytes+len(b) > docPicAll {
		return
	}
	c, kind, err := image.DecodeConfig(bytes.NewReader(b))
	if err != nil || c.Width < 160 || c.Height < 120 {
		return
	}
	d.bytes += len(b)
	d.out.Pics = append(d.out.Pics, docPic{path.Base(name), "image/" + kind, b, page})
}

// docWalk ไล่อ่านข้อความของส่วนหนึ่ง ใช้ได้ทั้ง Word และ PowerPoint เพราะชื่อแท็กใช้แบบเดียวกัน
// Word จดไว้ว่าขึ้นหน้าใหม่ตรงไหน จุดนั้นได้ \f กลับไป blip คือภาพที่พบกับเลขหน้า skip คือกล่องที่ไม่เอา เช่น เลขสไลด์
func docWalk(b []byte, blip func(id string, page int), skip ...string) (string, error) {
	x := xml.NewDecoder(bytes.NewReader(b))
	x.Strict = false
	var out, box strings.Builder // box คือข้อความของกล่องที่ยังไม่รู้ว่าจะข้ามไหม
	in, hold, dropBox, drop, cell, page := false, false, false, 0, 0, 1
	w := func(s string) {
		if hold {
			box.WriteString(s)
		} else {
			out.WriteString(s)
		}
	}
	for {
		t, err := x.Token()
		if err == io.EOF {
			return out.String(), nil
		}
		if err != nil {
			return out.String(), err
		}
		switch e := t.(type) {
		case xml.StartElement:
			if drop > 0 || e.Name.Local == "Fallback" { // ของซ้ำสำหรับโปรแกรมเก่า
				drop++
				continue
			}
			switch e.Name.Local {
			case "sp":
				hold, dropBox = true, false
				box.Reset()
			case "ph":
				dropBox = dropBox || slices.Contains(skip, attr(e, "type"))
			case "t":
				in = true
			case "tab":
				if cell == 0 {
					w(" ")
				}
			case "br", "cr", "lastRenderedPageBreak":
				if e.Name.Local == "lastRenderedPageBreak" || attr(e, "type") == "page" {
					page++
					w("\f")
				} else {
					w("\n")
				}
			case "pStyle":
				if v := strings.ToLower(attr(e, "val")); strings.HasPrefix(v, "heading") || v == "title" {
					w("# ")
				}
			case "tc":
				cell++
			case "blip":
				blip(attr(e, "embed"), page)
			}
		case xml.EndElement:
			if drop > 0 {
				drop--
				continue
			}
			switch e.Name.Local {
			case "sp":
				if hold = false; !dropBox {
					w(box.String())
				}
			case "t":
				in = false
			case "p":
				if cell > 0 {
					w(" ")
				} else {
					w("\n")
				}
			case "tc":
				cell--
				w("| ")
			case "tr":
				w("\n")
			}
		case xml.CharData:
			if in && drop == 0 {
				w(string(e))
			}
		}
	}
}

func (d *docZip) word() error {
	const part = "word/document.xml"
	b, err := d.read(part, 64<<20)
	if err != nil {
		return err
	}
	rel := d.rels(part)
	t, err := docWalk(b, func(id string, page int) {
		if r := rel[id]; r.kind == "image" {
			d.pic(r.to, page)
		}
	})
	d.out.Pages = strings.Split(t, "\f")
	return err
}

// slides อ่านตามลำดับที่เห็นใน PowerPoint ข้ามสไลด์ที่ซ่อนไว้ โน้ตผู้บรรยายต่อท้ายสไลด์
func (d *docZip) slides() error {
	const part = "ppt/presentation.xml"
	b, err := d.read(part, 8<<20)
	if err != nil {
		return err
	}
	var x struct {
		ID []struct {
			ID string `xml:"http://schemas.openxmlformats.org/officeDocument/2006/relationships id,attr"`
		} `xml:"sldIdLst>sldId"`
	}
	if err := xml.Unmarshal(b, &x); err != nil {
		return err
	}
	rel := d.rels(part)
	for _, s := range x.ID {
		r := rel[s.ID]
		if r.kind != "slide" {
			continue
		}
		b, err := d.read(r.to, 16<<20)
		if err != nil {
			continue
		}
		var h struct {
			Show string `xml:"show,attr"`
		}
		if xml.Unmarshal(b, &h); h.Show == "0" || h.Show == "false" {
			continue
		}
		in, n := d.rels(r.to), len(d.out.Pages)+1
		t, err := docWalk(b, func(id string, _ int) {
			if p := in[id]; p.kind == "image" {
				d.pic(p.to, n)
			}
		}, "sldNum", "ftr", "dt")
		if err != nil {
			return err
		}
		for _, p := range in {
			if p.kind != "notesSlide" {
				continue
			}
			if b, err := d.read(p.to, 8<<20); err == nil {
				v, _ := docWalk(b, func(string, int) {}, "sldNum", "ftr", "dt", "hdr", "sldImg")
				if v = strings.TrimSpace(v); v != "" {
					t += "\n" + tr("โน้ตผู้บรรยาย") + ": " + v
				}
			}
		}
		d.out.Pages = append(d.out.Pages, t)
	}
	return nil
}
