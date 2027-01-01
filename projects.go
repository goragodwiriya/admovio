package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// คลังโปรเจ็ค: ทุกงานเก็บเองที่ projects/<รหัส>.json ส่วนภาพและเสียงอยู่ใน assets ร่วมกับงานอื่น
// card ในไฟล์คือข้อมูลย่อที่หน้าจอทำไว้ให้หน้าโปรเจ็ค เช่น ชื่อ ภาพย่อ และค่า AI
func (a *App) projectFile(id string) (string, error) {
	if !assetID.MatchString(id) {
		return "", bad("รหัสโปรเจ็คไม่ถูกต้อง")
	}
	return a.dir("projects", id+".json"), nil
}

func (a *App) projectRoute(p string, r *http.Request) (any, error) {
	if p == "projects" {
		return obj{"list": a.cards()}, nil
	}
	f, err := a.projectFile(r.URL.Query().Get("id"))
	if err != nil {
		return nil, err
	}
	switch p {
	case "projects/open":
		b, err := os.ReadFile(f)
		if err != nil || !json.Valid(b) {
			return nil, bad("ไม่พบโปรเจ็คนี้ อาจถูกลบไปแล้ว")
		}
		return obj{"doc": json.RawMessage(b)}, nil
	case "projects/save":
		b, err := io.ReadAll(r.Body)
		if err != nil {
			return nil, err
		}
		return obj{}, a.keepProject(f, b)
	case "projects/drop":
		if err := os.Remove(f); err != nil && !os.IsNotExist(err) {
			return nil, err
		}
		return obj{}, nil // ภาพและเสียงที่ไม่มีงานไหนใช้แล้ว tidy ลบให้ภายหลัง
	}
	return nil, bad("ไม่รู้จักคำสั่ง %s", p)
}

func (a *App) keepProject(f string, doc []byte) error {
	if _, err := assetFiles(doc); err != nil {
		return err
	}
	if err := os.MkdirAll(a.dir("projects"), 0o700); err != nil {
		return err
	}
	return writeFrom(f, bytes.NewReader(doc))
}

// cards คืนข้อมูลย่อของทุกโปรเจ็ค id มาจากชื่อไฟล์เสมอ ไฟล์ที่อ่านไม่ได้ถูกข้าม
func (a *App) cards() []obj {
	out := []obj{}
	es, _ := os.ReadDir(a.dir("projects"))
	for _, e := range es {
		id, ok := strings.CutSuffix(e.Name(), ".json")
		if !ok || !assetID.MatchString(id) {
			continue
		}
		b, err := os.ReadFile(a.dir("projects", e.Name()))
		var d struct{ Card obj }
		if err != nil || json.Unmarshal(b, &d) != nil {
			continue
		}
		if d.Card == nil {
			d.Card = obj{}
		}
		d.Card["id"] = id
		out = append(out, d.Card)
	}
	return out
}

// kept รวมชื่อสื่อที่ทุกโปรเจ็คในคลังใช้ ถ้าอ่านไฟล์ใดไม่ได้คืน false เพื่อไม่ให้ลบอะไร
func (a *App) kept(keep map[string]bool) bool {
	l, err := filepath.Glob(a.dir("projects", "*.json"))
	if err != nil {
		return false
	}
	if f := a.dir("brands.json"); exists(f) { // โลโก้และฟอนต์ของชุดแบรนด์
		l = append(l, f)
	}
	for _, f := range l {
		b, err := os.ReadFile(f)
		if err != nil {
			return false
		}
		files, err := assetFiles(b)
		if err != nil {
			return false
		}
		for _, n := range files {
			keep[n] = true
		}
	}
	return true
}
