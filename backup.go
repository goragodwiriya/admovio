package main

import (
	"archive/zip"
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// สำรองทั้งหมดเป็น zip ไฟล์เดียว: โปรเจ็ค ถังขยะ แบรนด์ คลังภาพ อินโทร ความจำ แผนโพสต์ สมุดค่าใช้จ่าย และสื่อที่งานเหล่านั้นใช้
// ไม่มี settings.json จึงไม่มีคีย์ AI และรหัสของ kb ติดไป กู้คืนเป็นการรวมเข้ากับของในเครื่อง ไม่ลบอะไร
const (
	backupApp  = "admovio-backup"
	maxJSON    = 64 << 20
	maxAsset   = 512 << 20
	backupHead = "backup.json"
)

var backupFiles = []string{"brands.json", "memory.json", "plans.json", "pieces.json", "faces.json", "series.json", "bumps.json", "tpls.json", "longs.json", "spend.jsonl"}

func (a *App) backupRoute(p string, q url.Values) (any, error) {
	switch p {
	case "backup/save":
		f, err := a.ask("backup", q.Get("name")+".zip", ".zip")
		if err != nil || f == "" {
			return obj{}, err
		}
		n, err := a.backup(f)
		if err != nil {
			return nil, err
		}
		st, err := os.Stat(f)
		if err != nil {
			return nil, err
		}
		s := a.load()
		s.Backup = time.Now().UnixMilli()
		return obj{"path": f, "projects": n, "bytes": st.Size(), "at": s.Backup}, a.store(s)
	case "backup/open":
		f, err := a.ask("restore", "", "")
		if err != nil || f == "" {
			return obj{}, err
		}
		b, err := openBackup(f)
		if err != nil {
			return nil, err
		}
		defer b.z.Close()
		a.back = f
		return obj{"name": filepath.Base(f), "at": b.At, "projects": len(b.docs["projects"]), "trash": len(b.docs["trash"])}, nil
	case "backup/restore":
		f := a.back
		if a.back = ""; f == "" {
			return nil, bad("เลือกไฟล์สำรองก่อน")
		}
		return a.restoreAll(f)
	}
	return nil, bad("ไม่รู้จักคำสั่ง %s", p)
}

// backup เขียนไฟล์สำรอง คืนจำนวนโปรเจ็ค
func (a *App) backup(path string) (int, error) {
	keep, all := map[string]bool{}, false
	if !a.kept(keep) {
		all = true // มีโปรเจ็คที่อ่านไม่ได้ เก็บสื่อทุกไฟล์ไว้ก่อน
	}
	docs := func(dir string) []string {
		l, _ := filepath.Glob(a.dir(dir, "*.json"))
		return slices.DeleteFunc(l, func(f string) bool {
			return !assetID.MatchString(strings.TrimSuffix(filepath.Base(f), ".json"))
		})
	}
	projects, trash := docs("projects"), docs("trash")
	pr, pw := io.Pipe()
	defer pr.Close()
	go func() {
		z := zip.NewWriter(pw)
		add := func(name, file string, method uint16) error {
			f, err := os.Open(file)
			if err != nil {
				return err
			}
			defer f.Close()
			st, err := f.Stat()
			if err != nil {
				return err
			}
			w, err := z.CreateHeader(&zip.FileHeader{Name: name, Method: method, Modified: st.ModTime()})
			if err == nil {
				_, err = io.Copy(w, f)
			}
			return err
		}
		w, err := z.Create(backupHead)
		if err == nil {
			err = json.NewEncoder(w).Encode(obj{"app": backupApp, "v": 1, "version": version, "at": time.Now().UnixMilli()})
		}
		for _, n := range backupFiles {
			if err == nil && exists(a.dir(n)) {
				err = add(n, a.dir(n), zip.Deflate)
			}
		}
		for _, f := range append(slices.Clone(projects), trash...) {
			if err == nil {
				err = add(filepath.Base(filepath.Dir(f))+"/"+filepath.Base(f), f, zip.Deflate)
			}
		}
		es, _ := os.ReadDir(a.dir("assets"))
		for _, e := range es {
			if err == nil && (keep[e.Name()] || all && assetName.MatchString(e.Name())) {
				err = add("assets/"+e.Name(), a.dir("assets", e.Name()), zip.Store)
			}
		}
		if e := z.Close(); err == nil {
			err = e
		}
		pw.CloseWithError(err)
	}()
	return len(projects), writeUser(path, pr)
}

// backupFile คือไฟล์สำรองที่เปิดแล้ว รับเฉพาะชื่อที่รู้จัก ชื่ออื่นถูกข้าม จึงเขียนออกนอกโฟลเดอร์ของโปรแกรมไม่ได้
type backupFile struct {
	z     *zip.ReadCloser
	At    int64
	files map[string]*zip.File            // ไฟล์ใน backupFiles
	docs  map[string]map[string]*zip.File // projects และ trash ตามรหัส
	media map[string]*zip.File
}

func openBackup(path string) (*backupFile, error) {
	z, err := zip.OpenReader(path)
	if err != nil {
		return nil, bad("ไฟล์นี้ไม่ใช่ไฟล์สำรองของ Admovio หรือไฟล์เสีย")
	}
	b := &backupFile{z: z, files: map[string]*zip.File{}, media: map[string]*zip.File{}, docs: map[string]map[string]*zip.File{"projects": {}, "trash": {}}}
	var head struct {
		App string
		V   int
		At  int64
	}
	for _, f := range z.File {
		dir, name, _ := strings.Cut(f.Name, "/")
		id, isDoc := strings.CutSuffix(name, ".json")
		switch {
		case f.Name == backupHead:
			if j, err := readZip(f, maxJSON); err == nil {
				json.Unmarshal(j, &head)
			}
		case slices.Contains(backupFiles, f.Name):
			b.files[f.Name] = f
		case b.docs[dir] != nil && isDoc && assetID.MatchString(id):
			b.docs[dir][id] = f
		case dir == "assets" && assetName.MatchString(name):
			b.media[name] = f
		}
	}
	if head.App != backupApp {
		z.Close()
		return nil, bad("ไฟล์นี้ไม่ใช่ไฟล์สำรองของ Admovio หรือไฟล์เสีย")
	}
	if head.V > 1 {
		z.Close()
		return nil, bad("ไฟล์สำรองนี้มาจากรุ่นที่ใหม่กว่า อัปเดตโปรแกรมก่อน")
	}
	b.At = head.At
	return b, nil
}

func readZip(f *zip.File, limit int64) ([]byte, error) {
	r, err := f.Open()
	if err != nil {
		return nil, errBroken
	}
	defer r.Close()
	b, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil || int64(len(b)) > limit {
		return nil, errBroken
	}
	return b, nil
}

// restoreAll รวมไฟล์สำรองเข้ากับของในเครื่อง โปรเจ็คที่ต่างกันเก็บตัวที่แก้ล่าสุด อีกตัวไปถังขยะ
// swapped คือรหัสโปรเจ็คที่เปลี่ยนเป็นของในไฟล์สำรอง หน้าจอต้องเปิดใหม่ถ้ากำลังเปิดอยู่ bad คือจำนวนที่กู้ไม่ได้
func (a *App) restoreAll(path string) (any, error) {
	b, err := openBackup(path)
	if err != nil {
		return nil, err
	}
	defer b.z.Close()
	media := func(f *zip.File) ([]byte, error) { return readZip(f, maxAsset) }
	for _, d := range []string{"projects", "trash"} {
		if err := os.MkdirAll(a.dir(d), 0o700); err != nil {
			return nil, err
		}
	}
	added, same, broken, swapped := 0, 0, 0, []string{}
	put := func(to string, doc []byte, at time.Time) error {
		if err := writeFrom(to, bytes.NewReader(doc)); err != nil {
			return err
		}
		return os.Chtimes(to, at, at)
	}
	// ตัวที่ไม่ได้ใช้เก็บในถังขยะครั้งเดียว กู้ไฟล์เดิมซ้ำจึงไม่มีสำเนาเพิ่ม
	shelve := func(doc []byte) error {
		l, _ := filepath.Glob(a.dir("trash", "*.json"))
		for _, f := range l {
			if t, err := os.ReadFile(f); err == nil && sameDoc(t, doc) {
				return nil
			}
		}
		return put(a.dir("trash", newID()+".json"), doc, time.Now())
	}
	for id, f := range b.docs["projects"] {
		doc, err := readZip(f, maxJSON)
		if err == nil {
			doc, err = a.takeAssets(doc, b.media, media)
		}
		if err != nil {
			broken++ // โปรเจ็คที่เสียหนึ่งไฟล์ไม่ทำให้ที่เหลือกู้ไม่ได้
			continue
		}
		to := a.dir("projects", id+".json")
		old, err := os.ReadFile(to)
		switch {
		case err != nil:
			added++
		case sameDoc(old, doc):
			same++
			continue
		case editedAt(doc) > editedAt(old):
			if err := shelve(old); err != nil {
				return nil, err
			}
			swapped = append(swapped, id)
		default:
			if err := shelve(doc); err != nil {
				return nil, err
			}
			same++
			continue
		}
		if err := put(to, doc, f.Modified); err != nil {
			return nil, err
		}
	}
	for id, f := range b.docs["trash"] {
		doc, err := readZip(f, maxJSON)
		if err == nil {
			doc, err = a.takeAssets(doc, b.media, media)
		}
		if err != nil {
			broken++
			continue
		}
		to := a.dir("trash", id+".json")
		if old, err := os.ReadFile(to); err == nil {
			if sameDoc(old, doc) {
				continue
			}
			to = a.dir("trash", newID()+".json")
		}
		if err := put(to, doc, f.Modified); err != nil { // เวลาที่ลบเดิม จึงลบถาวรตามกำหนดเดิม
			return nil, err
		}
	}
	brands, plans := 0, 0
	for n, f := range b.files {
		in, err := readZip(f, maxJSON)
		if err == nil && (n == "brands.json" || n == "pieces.json" || n == "faces.json" || n == "bumps.json" || n == "tpls.json" || n == "longs.json" || n == "series.json") {
			in, err = a.takeAssets(in, b.media, media)
		}
		if err != nil {
			broken++
			continue
		}
		old, _ := os.ReadFile(a.dir(n))
		var out []byte
		if n == "spend.jsonl" {
			out = mergeLines(old, in)
		} else if out, err = mergeList(n, old, in, &brands, &plans); err != nil {
			broken++
			continue
		}
		if !bytes.Equal(old, out) {
			if err := writeFrom(a.dir(n), bytes.NewReader(out)); err != nil {
				return nil, err
			}
		}
	}
	return obj{"added": added, "same": same, "swapped": swapped, "brands": brands, "plans": plans, "broken": broken}, nil
}

// editedAt คือเวลาที่แก้โปรเจ็คล่าสุด
func editedAt(doc []byte) float64 {
	var d struct{ S struct{ At float64 } }
	json.Unmarshal(doc, &d)
	return d.S.At
}

// sameDoc เทียบเฉพาะเนื้องาน card ที่หน้าจอสรุปไว้ต่างกันได้ เช่น ที่อยู่ของวิดีโอในเครื่องอื่น
func sameDoc(x, y []byte) bool {
	norm := func(b []byte) []byte {
		var d map[string]any
		if json.Unmarshal(b, &d) != nil {
			return b
		}
		delete(d, "card")
		delete(d, "dirty")
		if s, ok := d["S"].(map[string]any); ok {
			delete(s, "file") // ที่เก็บไฟล์งานของแต่ละเครื่อง
		}
		j, _ := json.Marshal(d)
		return j
	}
	return bytes.Equal(x, y) || bytes.Equal(norm(x), norm(y))
}

// mergeLines ต่อบรรทัดที่เครื่องนี้ยังไม่มี บรรทัดเหมือนกันหลายครั้งนับตามจำนวนที่มากกว่า
func mergeLines(old, in []byte) []byte {
	have := map[string]int{}
	s := bufio.NewScanner(bytes.NewReader(old))
	for s.Scan() {
		have[s.Text()]++
	}
	out := slices.Clone(old)
	if len(out) > 0 && out[len(out)-1] != '\n' {
		out = append(out, '\n')
	}
	s = bufio.NewScanner(bytes.NewReader(in))
	for s.Scan() {
		t := s.Text()
		var l spendLine
		if have[t] > 0 {
			have[t]--
		} else if json.Unmarshal([]byte(t), &l) == nil && l.At > 0 {
			out = append(append(out, t...), '\n')
		}
	}
	return out
}

// mergeList รวมรายการ list ของแบรนด์ ความจำ คลังภาพ และแผนโพสต์ ของในเครื่องมาก่อนเสมอ
// แผนของแบรนด์เดียวกันที่เริ่มวันเดียวกันรวมหัวข้อเข้าด้วยกัน ถ้าคนละสัปดาห์ แผนในเครื่องที่ยังมีหัวข้อค้างอยู่ต่อ
// แล้วนับแผนในไฟล์สำรองที่ไม่ได้ใช้ใน plans แผนในเครื่องที่ทำครบแล้วเปลี่ยนเป็นแผนที่ใหม่กว่าได้
func mergeList(name string, old, in []byte, brands, plans *int) ([]byte, error) {
	var x, y map[string]any
	if err := json.Unmarshal(in, &y); err != nil {
		return nil, errBroken
	}
	if json.Unmarshal(old, &x) != nil || x == nil {
		x = map[string]any{}
	}
	lx, _ := x["list"].([]any)
	ly, _ := y["list"].([]any)
	key := map[string]string{"brands.json": "id", "memory.json": "t", "plans.json": "b", "pieces.json": "asset", "faces.json": "asset", "series.json": "id", "bumps.json": "id", "tpls.json": "id", "longs.json": "id"}[name]
	get := func(v any, k string) string { m, _ := v.(map[string]any); s, _ := m[k].(string); return s }
	at := map[string]int{}
	for i, v := range lx {
		at[get(v, key)] = i
	}
	for _, v := range ly {
		k := get(v, key)
		i, ok := at[k]
		if k == "" {
			continue
		}
		if !ok {
			// ผลโพสต์ของคลิปเดียวกันในช่องทางเดียวกันมีได้ข้อเดียว ใช้ของเครื่องนี้
			if r := get(v, "k"); r != "" && slices.ContainsFunc(lx, func(m any) bool { return get(m, "k") == r }) {
				continue
			}
			lx = append(lx, v)
			at[k] = len(lx) - 1
			if name == "brands.json" {
				*brands++
			}
			continue
		}
		if name != "plans.json" {
			continue
		}
		mine, _ := lx[i].(map[string]any)
		tx, _ := mine["list"].([]any)
		ty, _ := v.(map[string]any)["list"].([]any)
		open := slices.ContainsFunc(tx, func(t any) bool { return get(t, "done") == "" })
		switch {
		case len(ty) == 0:
		case len(tx) == 0 || !open && get(v, "from") > get(mine, "from"):
			lx[i] = v
		case get(v, "from") == get(mine, "from"):
			for _, t := range ty {
				if !slices.ContainsFunc(tx, func(o any) bool { return get(o, "id") == get(t, "id") }) {
					tx = append(tx, t)
				}
			}
			mine["list"] = tx
		case open:
			*plans++
		}
	}
	if name == "memory.json" { // ข้อใหม่อยู่หน้า
		num := func(v any) float64 { m, _ := v.(map[string]any); n, _ := m["at"].(float64); return n }
		slices.SortStableFunc(lx, func(a, b any) int { return int(max(-1, min(1, num(b)-num(a)))) })
	}
	if lx == nil {
		lx = []any{}
	}
	x["list"] = lx
	if ay, ok := y["assets"].(map[string]any); ok { // โลโก้และฟอนต์ของแบรนด์ และภาพในคลังภาพ
		ax, _ := x["assets"].(map[string]any)
		if ax == nil {
			ax = map[string]any{}
		}
		for k, v := range ay {
			if _, ok := ax[k]; !ok {
				ax[k] = v
			}
		}
		x["assets"] = ax
	}
	return json.Marshal(x)
}
