package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

// สมุดค่าใช้จ่าย AI: spend.jsonl หนึ่งบรรทัดต่อหนึ่งยอด เขียนต่อท้ายอย่างเดียว
// หน้าต่างโปรแกรมกับงานจาก MCP จึงเขียนพร้อมกันได้ และลบโปรเจ็คแล้วยอดไม่หาย
// ยอดติดลบใน guess คือยอดประมาณที่เปลี่ยนเป็นยอดจริงแล้ว
type spendLine struct {
	At    int64   `json:"t"` // มิลลิวินาที
	Brand string  `json:"b,omitempty"`
	Name  string  `json:"n,omitempty"`
	Chat  float64 `json:"chat,omitempty"`
	Draw  float64 `json:"draw,omitempty"`
	Voice float64 `json:"voice,omitempty"`
	Talk  float64 `json:"talk,omitempty"`
	Guess float64 `json:"guess,omitempty"`
}

// spendRow คือยอดรวมของหนึ่งแบรนด์ในหนึ่งเดือน เป็นดอลลาร์
type spendRow struct {
	Month string  `json:"m"`
	Brand string  `json:"b"`
	Name  string  `json:"n"`
	Chat  float64 `json:"chat"`
	Draw  float64 `json:"draw"`
	Voice float64 `json:"voice"`
	Talk  float64 `json:"talk"`
	Guess float64 `json:"guess"`
}

var spendMu sync.Mutex

func (a *App) spendRoute(r *http.Request) (any, error) {
	spendMu.Lock()
	defer spendMu.Unlock()
	if err := a.seedSpend(); err != nil {
		return nil, err
	}
	if r.Method != http.MethodPost {
		return obj{"list": a.spendRows()}, nil
	}
	var l spendLine
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<12)).Decode(&l); err != nil {
		return nil, bad("บันทึกไม่ได้")
	}
	if l.At <= 0 {
		l.At = time.Now().UnixMilli()
	}
	if l.Brand != "" && !assetID.MatchString(l.Brand) {
		l.Brand = ""
	}
	l.Name = clipText(l.Name, 40)
	for _, v := range []float64{l.Chat, l.Draw, l.Voice, l.Talk, l.Guess} {
		if math.Abs(v) > 1000 {
			return nil, bad("บันทึกไม่ได้")
		}
	}
	b, _ := json.Marshal(l)
	f, err := os.OpenFile(a.dir("spend.jsonl"), os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, err
	}
	_, err = f.Write(append(b, '\n'))
	if e := f.Close(); err == nil {
		err = e
	}
	return obj{}, err
}

// seedSpend เริ่มสมุดจากยอดของโปรเจ็คที่มีอยู่ ครั้งเดียวตอนยังไม่มีไฟล์
// เดือนมาจากเวลาที่แก้โปรเจ็คล่าสุด เพราะก่อนรุ่น 0.8.0 ไม่ได้จดว่าจ่ายเมื่อไร
func (a *App) seedSpend() error {
	if exists(a.dir("spend.jsonl")) {
		return nil
	}
	var brands struct{ List []struct{ ID, Name string } }
	if b, err := os.ReadFile(a.dir("brands.json")); err == nil {
		json.Unmarshal(b, &brands)
	}
	var out bytes.Buffer
	l, _ := filepath.Glob(a.dir("projects", "*.json"))
	for _, p := range l {
		var d struct {
			S struct {
				Cost  float64
				At    float64
				Brand string
				Bill  *struct{ Chat, Draw, Voice, Talk, Guess float64 }
			}
		}
		b, err := os.ReadFile(p)
		if err != nil || json.Unmarshal(b, &d) != nil || d.S.Cost <= 0 {
			continue
		}
		x := spendLine{At: int64(d.S.At), Brand: d.S.Brand, Guess: d.S.Cost}
		if s := d.S.Bill; s != nil {
			x.Chat, x.Draw, x.Voice, x.Talk, x.Guess = s.Chat, s.Draw, s.Voice, s.Talk, s.Guess
		}
		if st, err := os.Stat(p); x.At <= 0 && err == nil {
			x.At = st.ModTime().UnixMilli()
		}
		for _, v := range brands.List {
			if v.ID == x.Brand {
				x.Name = v.Name
			}
		}
		j, _ := json.Marshal(x)
		out.Write(append(j, '\n'))
	}
	// อีกโปรเซสอาจเริ่มสมุดไปก่อนแล้ว ใช้ของโปรเซสนั้น ยอดจึงไม่ถูกนับสองรอบ
	f, err := os.OpenFile(a.dir("spend.jsonl"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if os.IsExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	_, err = f.Write(out.Bytes())
	if e := f.Close(); err == nil {
		err = e
	}
	return err
}

// spendRows รวมยอดตามเดือนของเครื่องนี้และแบรนด์ เดือนล่าสุดอยู่หน้า บรรทัดที่อ่านไม่ได้ถูกข้าม
func (a *App) spendRows() []spendRow {
	out := []spendRow{}
	f, err := os.Open(a.dir("spend.jsonl"))
	if err != nil {
		return out
	}
	defer f.Close()
	at := map[string]int{}
	s := bufio.NewScanner(f)
	for s.Scan() {
		var l spendLine
		if json.Unmarshal(s.Bytes(), &l) != nil || l.At <= 0 {
			continue
		}
		m := time.UnixMilli(l.At).Format("2006-01")
		i, ok := at[m+l.Brand]
		if !ok {
			i = len(out)
			at[m+l.Brand] = i
			out = append(out, spendRow{Month: m, Brand: l.Brand})
		}
		r := &out[i]
		if l.Name != "" {
			r.Name = l.Name
		}
		r.Chat += l.Chat
		r.Draw += l.Draw
		r.Voice += l.Voice
		r.Talk += l.Talk
		r.Guess += l.Guess
	}
	slices.SortStableFunc(out, func(a, b spendRow) int { return strings.Compare(b.Month, a.Month) })
	return out
}
