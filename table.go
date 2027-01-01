package main

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"encoding/xml"
	"io"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding/charmap"
)

// ตารางสินค้าสำหรับทำคลิปเป็นชุด รับ .xlsx, .csv และข้อความที่คัดลอกจากตาราง
const (
	tableRows = 101 // หัวตารางกับ 100 แถว
	tableCols = 30
	cellMax   = 600
)

func readTable(b []byte) ([][]string, error) {
	var rows [][]string
	var err error
	if bytes.HasPrefix(b, []byte("PK\x03\x04")) {
		rows, err = readXLSX(b)
	} else {
		rows, err = readCSV(b)
	}
	if err != nil {
		return nil, bad("อ่านตารางนี้ไม่ได้ ใช้ไฟล์ .xlsx หรือ .csv")
	}
	out, wide := [][]string{}, 0
	for _, r := range rows {
		if len(r) > tableCols {
			r = r[:tableCols]
		}
		last := -1
		for i := range r {
			if r[i] = clipText(strings.TrimSpace(r[i]), cellMax); r[i] != "" {
				last = i
			}
		}
		if last >= 0 && len(out) < tableRows {
			out, wide = append(out, r), max(wide, last+1)
		}
	}
	if len(out) < 2 {
		return nil, bad("ตารางต้องมีหัวตารางหนึ่งแถว และสินค้าอย่างน้อยหนึ่งแถว")
	}
	for i, r := range out {
		for len(r) < wide {
			r = append(r, "")
		}
		out[i] = r[:wide]
	}
	return out, nil
}

// readCSV เดาตัวคั่นจากแถวแรก Excel ภาษาไทยบันทึก .csv เป็น Windows-874 จึงแปลงให้เมื่อไม่ใช่ UTF-8
func readCSV(b []byte) ([][]string, error) {
	b = bytes.TrimPrefix(b, []byte("\xef\xbb\xbf"))
	if !utf8.Valid(b) {
		var err error
		if b, err = charmap.Windows874.NewDecoder().Bytes(b); err != nil {
			return nil, err
		}
	}
	if bytes.IndexByte(b, 0) >= 0 {
		return nil, io.ErrUnexpectedEOF // ไฟล์ชนิดอื่น
	}
	head, _, _ := bytes.Cut(bytes.TrimLeft(b, "\r\n"), []byte("\n"))
	r := csv.NewReader(bytes.NewReader(b))
	r.Comma = ','
	for _, c := range []rune{'\t', ';'} {
		if bytes.Count(head, []byte(string(c))) > bytes.Count(head, []byte(string(r.Comma))) {
			r.Comma = c
		}
	}
	r.FieldsPerRecord, r.LazyQuotes = -1, true
	return r.ReadAll()
}

var cellRef = regexp.MustCompile(`^([A-Z]{1,3})(\d+)$`)

type xlText struct {
	T string `xml:"t"`
	R []struct {
		T string `xml:"t"`
	} `xml:"r"`
}

func (x xlText) text() string {
	s := x.T
	for _, r := range x.R {
		s += r.T
	}
	return s
}

// readXLSX อ่านแผ่นแรกของไฟล์ เอาเฉพาะค่าที่แสดง ไม่คำนวณสูตร
func readXLSX(b []byte) ([][]string, error) {
	z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		return nil, err
	}
	load := func(name string, v any) error {
		f, err := z.Open(name)
		if err != nil {
			return err
		}
		defer f.Close()
		return xml.NewDecoder(io.LimitReader(f, 64<<20)).Decode(v)
	}
	var book struct {
		Sheets []struct {
			ID string `xml:"http://schemas.openxmlformats.org/officeDocument/2006/relationships id,attr"`
		} `xml:"sheets>sheet"`
	}
	var rels struct {
		Rel []struct {
			ID     string `xml:"Id,attr"`
			Target string `xml:"Target,attr"`
		} `xml:"Relationship"`
	}
	sheet := "xl/worksheets/sheet1.xml"
	if load("xl/workbook.xml", &book) == nil && load("xl/_rels/workbook.xml.rels", &rels) == nil && len(book.Sheets) > 0 {
		for _, r := range rels.Rel {
			if r.ID == book.Sheets[0].ID {
				if sheet = strings.TrimPrefix(r.Target, "/"); !strings.HasPrefix(sheet, "xl/") {
					sheet = "xl/" + sheet
				}
			}
		}
	}
	var shared struct {
		SI []xlText `xml:"si"`
	}
	load("xl/sharedStrings.xml", &shared) // ตารางที่มีแต่ตัวเลขไม่มีไฟล์นี้
	var data struct {
		Rows []struct {
			C []struct {
				R  string `xml:"r,attr"`
				T  string `xml:"t,attr"`
				V  string `xml:"v"`
				Is xlText `xml:"is"`
			} `xml:"c"`
		} `xml:"sheetData>row"`
	}
	if err := load(sheet, &data); err != nil {
		return nil, err
	}
	var out [][]string
	for _, r := range data.Rows {
		var row []string
		for i, c := range r.C {
			col := i
			if m := cellRef.FindStringSubmatch(c.R); m != nil {
				col = 0
				for _, l := range m[1] {
					col = col*26 + int(l-'A') + 1
				}
				col--
			}
			if col >= tableCols {
				continue
			}
			for len(row) <= col {
				row = append(row, "")
			}
			v := c.V
			switch c.T {
			case "s":
				if n, err := strconv.Atoi(v); err == nil && n >= 0 && n < len(shared.SI) {
					v = shared.SI[n].text()
				}
			case "inlineStr":
				v = c.Is.text()
			case "", "n":
				// 0.1+0.2 ในไฟล์เก็บเป็น 0.30000000000000004
				if f, err := strconv.ParseFloat(v, 64); err == nil {
					v = strconv.FormatFloat(f, 'f', -1, 64)
					if len(v) > 15 {
						v = strings.TrimRight(strings.TrimRight(strconv.FormatFloat(f, 'f', 6, 64), "0"), ".")
					}
				}
			}
			row[col] = v
		}
		if out = append(out, row); len(out) > tableRows*3 {
			break
		}
	}
	return out, nil
}
