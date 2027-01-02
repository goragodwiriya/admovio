package main

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// คลังโปรเจ็ค: ทุกงานเก็บเองที่ projects/<รหัส>.json ส่วนภาพและเสียงอยู่ใน assets ร่วมกับงานอื่น
// card ในไฟล์คือข้อมูลย่อที่หน้าจอทำไว้ให้หน้าโปรเจ็ค เช่น ชื่อ ภาพย่อ และค่า AI
// ลบแล้วไฟล์ย้ายไป trash เวลาของไฟล์คือเวลาที่ลบ เก็บไว้ trashDays วัน ชื่อไฟล์ในนั้นอาจไม่ตรงกับรหัสโปรเจ็ค
const trashDays = 30

func (a *App) projectFile(id string) (string, error) {
	if !assetID.MatchString(id) {
		return "", bad("รหัสโปรเจ็คไม่ถูกต้อง")
	}
	return a.dir("projects", id+".json"), nil
}

func (a *App) projectRoute(p string, r *http.Request) (any, error) {
	if p == "projects" {
		return obj{"list": a.cards("projects")}, nil
	}
	if p == "projects/trash" {
		return obj{"list": a.cards("trash"), "days": trashDays}, nil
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
		return obj{}, a.trash(f)
	case "projects/restore":
		id, err := a.restore(r.URL.Query().Get("id"))
		return obj{"id": id}, err
	case "projects/purge":
		// ภาพและเสียงที่ไม่มีงานไหนใช้แล้ว tidy ลบให้ภายหลัง
		if err := os.Remove(a.dir("trash", filepath.Base(f))); err != nil && !os.IsNotExist(err) {
			return nil, err
		}
		return obj{}, nil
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

func newID() string {
	b := make([]byte, 8)
	rand.Read(b)
	return "r" + hex.EncodeToString(b)
}

// trash ย้ายโปรเจ็คไปถังขยะ ถ้าเคยลบโปรเจ็ครหัสนี้ไว้แล้ว ของเดิมในถังยังอยู่
func (a *App) trash(f string) error {
	if !exists(f) {
		return nil
	}
	if err := os.MkdirAll(a.dir("trash"), 0o700); err != nil {
		return err
	}
	to := a.dir("trash", filepath.Base(f))
	if exists(to) {
		to = a.dir("trash", newID()+".json")
	}
	if err := os.Rename(f, to); err != nil {
		return err
	}
	now := time.Now()
	return os.Chtimes(to, now, now)
}

// restore คืนโปรเจ็คจากถังขยะ ถ้ารหัสเดิมถูกใช้ไปแล้ว เช่น เปิดจากไฟล์งาน จะได้รหัสใหม่ ไม่ทับของที่มีอยู่
func (a *App) restore(id string) (string, error) {
	f := a.dir("trash", id+".json")
	b, err := os.ReadFile(f)
	var d map[string]any
	if err != nil || json.Unmarshal(b, &d) != nil {
		return "", bad("ไม่พบโปรเจ็คนี้ อาจถูกลบไปแล้ว")
	}
	s, _ := d["S"].(map[string]any)
	pid, _ := s["pid"].(string)
	if s == nil {
		return "", bad("ไม่พบโปรเจ็คนี้ อาจถูกลบไปแล้ว")
	}
	if !assetID.MatchString(pid) || exists(a.dir("projects", pid+".json")) {
		pid = newID()
		s["pid"] = pid
		if b, err = json.Marshal(d); err != nil {
			return "", err
		}
	}
	if err := a.keepProject(a.dir("projects", pid+".json"), b); err != nil {
		return "", err
	}
	return pid, os.Remove(f)
}

func (a *App) emptyOldTrash() {
	l, _ := filepath.Glob(a.dir("trash", "*.json"))
	for _, f := range l {
		if i, err := os.Stat(f); err == nil && time.Since(i.ModTime()) > trashDays*24*time.Hour {
			os.Remove(f)
		}
	}
}

// cards คืนข้อมูลย่อของทุกโปรเจ็คในโฟลเดอร์ id มาจากชื่อไฟล์เสมอ ไฟล์ที่อ่านไม่ได้ถูกข้าม
func (a *App) cards(dir string) []obj {
	out := []obj{}
	es, _ := os.ReadDir(a.dir(dir))
	for _, e := range es {
		id, ok := strings.CutSuffix(e.Name(), ".json")
		if !ok || !assetID.MatchString(id) {
			continue
		}
		b, err := os.ReadFile(a.dir(dir, e.Name()))
		var d struct {
			Card obj
			S    struct{ Brand string }
		}
		if err != nil || json.Unmarshal(b, &d) != nil {
			continue
		}
		if d.Card == nil {
			d.Card = obj{}
		}
		d.Card["id"], d.Card["brand"] = id, d.S.Brand
		if i, err := e.Info(); err == nil {
			d.Card["saved"] = i.ModTime().UnixMilli()
		}
		out = append(out, d.Card)
	}
	return out
}

// kept รวมชื่อสื่อที่ทุกโปรเจ็คในคลังและในถังขยะใช้ ถ้าอ่านไฟล์ใดไม่ได้คืน false เพื่อไม่ให้ลบอะไร
func (a *App) kept(keep map[string]bool) bool {
	l, err := filepath.Glob(a.dir("projects", "*.json"))
	if err != nil {
		return false
	}
	t, _ := filepath.Glob(a.dir("trash", "*.json"))
	l = append(l, t...)
	for _, n := range []string{"brands.json", "pieces.json", "faces.json", "bumps.json", "tpls.json", "longs.json", "series.json"} { // โลโก้และฟอนต์ของชุดแบรนด์ ภาพในคลังภาพ ภาพคนพูด และสื่อของอินโทร
		if f := a.dir(n); exists(f) {
			l = append(l, f)
		}
	}
	if f := a.dir("qjobs.json"); exists(f) { // งานในคิวส่งออกที่รอทำต่อ
		l = append(l, f)
	}
	for _, f := range l {
		b, err := os.ReadFile(f)
		if err != nil {
			return false
		}
		read := assetFiles
		if filepath.Base(f) == "qjobs.json" {
			read = jobFiles
		}
		files, err := read(b)
		if err != nil {
			return false
		}
		for _, n := range files {
			keep[n] = true
		}
	}
	return true
}
