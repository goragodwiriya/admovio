package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v2/pkg/options"
	wr "github.com/wailsapp/wails/v2/pkg/runtime"
)

const (
	maxBody    = 2 << 30
	maxProject = 1 << 30
	clipFPS    = 15
	clipMax    = 30 // วินาที
)

type job struct {
	In, Out, Dir string
	Plan         json.RawMessage `json:",omitempty"` // งานจาก MCP
	Files        []string        `json:"-"`
	Names        []string        `json:",omitempty"`
	Save, Sheet  string          `json:",omitempty"`
}

type App struct {
	ctx     context.Context
	root    string
	initial string
	job     *job
	enc     encoder
	rec     recorder
	ai      ai
	kb      kbClient
	queue   atomic.Int32 // ไฟล์ที่ยังเหลือในคิวส่งออกของหน้าจอ
	back    string       // ไฟล์สำรองที่ผู้ใช้เลือกไว้ รอยืนยันก่อนกู้
	exit    int
	result  string
}

func newApp() (*App, error) {
	d := os.Getenv("ADMOVIO_HOME")
	if d == "" {
		c, err := os.UserConfigDir()
		if err != nil {
			return nil, err
		}
		d = filepath.Join(c, "admovio")
		// ก่อนรุ่น 0.5.0 โปรแกรมชื่อ Chakdee ใช้โฟลเดอร์เดิมต่อ คีย์ การตั้งค่า และงานล่าสุดจึงไม่หาย
		if old := filepath.Join(c, "chakdee"); !exists(d) && exists(old) {
			d = old
		}
	}
	a := &App{root: d}
	a.ai.base = "https://openrouter.ai/api/v1"
	if v := os.Getenv("ADMOVIO_AI"); v != "" {
		a.ai.base = v
	}
	english.Store(a.load().Lang == "en")
	return a, os.MkdirAll(a.dir("assets"), 0o700)
}

func exists(p string) bool { _, err := os.Stat(p); return err == nil }

// isProject รับไฟล์งานนามสกุลเดิม .chak ด้วย
func isProject(p string) bool {
	e := strings.ToLower(filepath.Ext(p))
	return e == ".admovio" || e == ".chak"
}

func (a *App) dir(p ...string) string { return filepath.Join(append([]string{a.root}, p...)...) }

// mix คือเสียงรวมของการส่งออก แยกตามโปรเซส งานจาก MCP จึงไม่ทับเสียงของหน้าต่างที่เปิดอยู่
func (a *App) mix() string { return a.dir(fmt.Sprintf("mix-%d.pcm", os.Getpid())) }

// ชื่อไฟล์ที่ยอมรับ ไม่มี / หรือ .. จึงออกนอกโฟลเดอร์ไม่ได้
var assetName = regexp.MustCompile(`^[a-z0-9]{1,40}(-\d{4})?\.(img|jpg|snd|svg|fnt)$`)
var assetID = regexp.MustCompile(`^[a-z0-9]{1,40}$`)

func (a *App) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	p := strings.TrimPrefix(r.URL.Path, "/api/")
	w.Header().Set("Cache-Control", "no-store")
	v, err := a.route(w, r, p)
	if err != nil {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(400)
		io.WriteString(w, err.Error())
		return
	}
	if v != nil {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(v)
	}
}

type obj = map[string]any

func (a *App) route(w http.ResponseWriter, r *http.Request, p string) (any, error) {
	q := r.URL.Query()
	if name, ok := strings.CutPrefix(p, "asset/"); ok {
		if r.Method == http.MethodGet && talkFile.MatchString(name) {
			return a.talkGet(w, name)
		}
		if !assetName.MatchString(name) {
			return nil, bad("ชื่อไฟล์ไม่ถูกต้อง")
		}
		f := a.dir("assets", name)
		if r.Method == http.MethodPost {
			return obj{"ok": true}, writeFrom(f, r.Body)
		}
		b, err := os.ReadFile(f)
		if err != nil {
			return nil, bad("ไม่พบไฟล์ภาพ")
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Write(b)
		return nil, nil
	}
	if id, ok := strings.CutPrefix(p, "video/"); ok {
		return a.videoRoute(w, r, id)
	}
	if p == "ai" || strings.HasPrefix(p, "ai/") {
		return a.aiRoute(p, r)
	}
	if p == "projects" || strings.HasPrefix(p, "projects/") {
		return a.projectRoute(p, r)
	}
	if strings.HasPrefix(p, "kb/") {
		return a.kbRoute(p, r)
	}
	if strings.HasPrefix(p, "backup/") {
		return a.backupRoute(p, q)
	}
	switch p {
	case "rec/start":
		return obj{}, a.rec.start(a.dir("rec.wav"))
	case "rec/stop":
		b, err := a.rec.stop(a.dir("rec.wav"))
		if err == nil {
			w.Header().Set("Content-Type", "audio/wav")
			w.Write(b)
		}
		return nil, err
	case "job/file":
		i, err := strconv.Atoi(q.Get("i"))
		if err != nil || a.job == nil || i < 0 || i >= len(a.job.Files) {
			return nil, bad("ไม่พบไฟล์ของงาน")
		}
		b, err := os.ReadFile(a.job.Files[i])
		if err != nil {
			return nil, bad("เปิดไฟล์ไม่ได้ %s", filepath.Base(a.job.Files[i]))
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Write(b)
		return nil, nil
	case "job/open": // ไฟล์งานที่ MCP สั่งให้ต่อกัน
		i, err := strconv.Atoi(q.Get("i"))
		if err != nil || a.job == nil || i < 0 || i >= len(a.job.Files) || !isProject(a.job.Files[i]) {
			return nil, bad("ไม่พบไฟล์ของงาน")
		}
		return a.openProject(a.job.Files[i])
	case "x/cal", "x/srt", "x/pdf":
		f := q.Get("path")
		if ext := map[string]string{"x/cal": ".ics", "x/srt": ".srt", "x/pdf": ".pdf"}[p]; strings.ToLower(filepath.Ext(f)) != ext {
			return nil, bad("ชื่อไฟล์ต้องลงท้ายด้วย %s", ext)
		}
		return obj{}, writeUser(f, r.Body)
	case "have":
		// วิดีโอที่ส่งออกไว้ไฟล์ไหนยังอยู่ ผู้ใช้อาจย้ายหรือลบไปแล้ว
		var in, out []string
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&in); err != nil {
			return nil, err
		}
		for _, f := range in {
			if st, err := os.Stat(f); err == nil && st.Mode().IsRegular() && filepath.IsAbs(f) {
				out = append(out, f)
			}
		}
		return obj{"list": out}, nil
	case "x/image":
		f := q.Get("path")
		if e := strings.ToLower(filepath.Ext(f)); e != ".jpg" && e != ".png" && e != ".svg" {
			return nil, bad("ชื่อไฟล์ภาพไม่ถูกต้อง")
		}
		return obj{}, writeUser(f, r.Body)
	case "info":
		_, ff := exec.LookPath("ffmpeg")
		exe, _ := os.Executable()
		return obj{"exe": exe, "os": runtime.GOOS, "version": version, "ffmpeg": ff == nil, "job": a.job, "cores": runtime.NumCPU()}, nil
	case "auto":
		if r.Method == http.MethodPost {
			b, err := io.ReadAll(r.Body)
			if err != nil {
				return nil, err
			}
			if id := q.Get("id"); id != "" {
				f, err := a.projectFile(id)
				if err == nil {
					err = a.keepProject(f, b)
				}
				if err != nil {
					return nil, err
				}
			}
			return obj{"ok": true}, writeFrom(a.dir("auto.json"), bytes.NewReader(b))
		}
		if a.job != nil {
			return a.openProject(a.job.In)
		}
		// open บอกหน้าจอว่ามีไฟล์รอเปิด หน้าจอถามเรื่องงานที่ยังไม่บันทึกก่อนแล้วค่อยขอ initial
		open := a.initial != ""
		b, err := os.ReadFile(a.dir("auto.json"))
		if err != nil || !json.Valid(b) {
			return obj{"open": open}, nil
		}
		a.tidy(b)
		return obj{"doc": json.RawMessage(b), "open": open}, nil
	case "initial":
		f := a.initial
		if a.initial = ""; f == "" {
			return obj{}, nil
		}
		return a.openProject(f)
	case "spend":
		return a.spendRoute(r)
	case "queue":
		n, _ := strconv.Atoi(q.Get("n"))
		a.queue.Store(int32(n))
		return obj{}, nil
	case "qjobs":
		// งานในคิวส่งออกที่ยังไม่เสร็จ พร้อมเอกสารของคลิปตอนที่สั่ง เปิดโปรแกรมครั้งหน้าจะทำต่อ
		f := a.dir("qjobs.json")
		if r.Method == http.MethodPost {
			b, err := io.ReadAll(io.LimitReader(r.Body, qjobsMax+1))
			if err == nil && len(b) <= qjobsMax {
				_, err = jobFiles(b)
			}
			if err != nil || len(b) > qjobsMax {
				return nil, bad("บันทึกไม่ได้")
			}
			return obj{}, writeFrom(f, bytes.NewReader(b))
		}
		b, err := os.ReadFile(f)
		if err != nil || !json.Valid(b) {
			return obj{}, nil
		}
		return json.RawMessage(b), nil
	case "memory", "brands", "plans", "pieces", "faces", "series", "pace", "bumps", "tpls", "longs":
		// ความจำของ AI ชุดแบรนด์ แผนโพสต์ คลังภาพ คนพูด ชุดคลิปหลายตอน และอินโทร/ปิดท้าย หน้าจอเป็นผู้อ่านและเขียนทั้งก้อน
		f := a.dir(p + ".json")
		if r.Method == http.MethodPost {
			b, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
			if err == nil {
				_, err = assetFiles(b)
			}
			if err != nil {
				return nil, bad("บันทึกไม่ได้")
			}
			return obj{}, writeFrom(f, bytes.NewReader(b))
		}
		b, err := os.ReadFile(f)
		if err != nil || !json.Valid(b) {
			return obj{}, nil
		}
		return json.RawMessage(b), nil
	case "doc":
		b, err := io.ReadAll(io.LimitReader(r.Body, docMax+1))
		if err != nil {
			return nil, err
		}
		if len(b) > docMax {
			return nil, bad("เอกสารใหญ่เกิน 80 MB")
		}
		return readDoc(b)
	case "table":
		b, err := io.ReadAll(io.LimitReader(r.Body, 20<<20))
		if err != nil {
			return nil, err
		}
		t, err := readTable(b)
		return obj{"rows": t}, err
	case "update", "update/get":
		return a.updateRoute(p, q)
	case "web":
		ctx, done := a.begin(webWait)
		defer done()
		return a.web(ctx, q.Get("url"))
	case "recent":
		return obj{"list": a.recent()}, nil
	case "recent/open":
		// อ้างด้วยชื่อไฟล์ เพราะลำดับเลื่อนได้เมื่อมีไฟล์ถูกลบ และเปิดได้เฉพาะไฟล์ในรายการ
		f := q.Get("path")
		if !slices.Contains(a.recent(), f) {
			return nil, bad("ไม่พบไฟล์งานนี้ อาจถูกย้ายหรือลบไปแล้ว")
		}
		return a.openProject(f)
	case "open":
		f, err := a.ask("open", "", "")
		if err != nil || f == "" {
			return obj{}, err
		}
		return a.openProject(f)
	case "save":
		b, err := io.ReadAll(r.Body)
		if err != nil {
			return nil, err
		}
		f := q.Get("path")
		if f == "" {
			if f, err = a.ask("save", q.Get("name")+".admovio", ".admovio"); err != nil || f == "" {
				return obj{}, err
			}
		}
		missing, err := a.saveProject(f, b)
		if err == nil {
			a.remember(f)
		}
		return obj{"path": f, "missing": missing}, err
	case "where":
		if q.Get("k") == "cover" {
			f, err := a.ask("cover", q.Get("name")+".jpg", ".jpg")
			return obj{"path": f}, err
		}
		if q.Get("k") == "cal" {
			f, err := a.ask("cal", q.Get("name")+".ics", ".ics")
			return obj{"path": f}, err
		}
		if q.Get("k") == "srt" {
			f, err := a.ask("srt", q.Get("name")+".srt", ".srt")
			return obj{"path": f}, err
		}
		if q.Get("k") == "pdf" {
			f, err := a.ask("pdf", q.Get("name")+".pdf", ".pdf")
			return obj{"path": f}, err
		}
		if q.Get("k") == "svg" {
			f, err := a.ask("svg", q.Get("name")+".svg", ".svg")
			return obj{"path": f}, err
		}
		if q.Get("k") == "folder" {
			f, err := a.ask("folder", "", "")
			return obj{"path": f}, err
		}
		f, err := a.ask("video", q.Get("name")+".mp4", ".mp4")
		return obj{"path": f}, err
	case "outname":
		f, err := freeName(q.Get("dir"), q.Get("name"), ".mp4")
		return obj{"path": f}, err
	case "reveal":
		reveal(q.Get("path"))
		return obj{}, nil
	case "pcm":
		return nil, a.pcm(w, r.Body)
	case "x/start":
		n := func(k string) int { v, _ := strconv.Atoi(q.Get(k)); return v }
		f, err := a.target(q)
		if err != nil {
			return nil, err
		}
		mix := a.mix()
		if q.Get("part") != "" {
			mix = "" // ชิ้นของคลิปยาวไม่มีเสียง
		}
		return a.enc.start(f, n("w"), n("h"), n("fps"), q.Get("soft") == "1", mix)
	case "x/audio":
		return obj{}, writeFrom(a.mix(), r.Body)
	case "x/frame":
		n, _ := strconv.Atoi(q.Get("n"))
		return obj{}, a.enc.frame(r.Body, n)
	case "x/end":
		return a.enc.end()
	case "x/file":
		off, _ := strconv.ParseInt(q.Get("off"), 10, 64)
		f, err := a.target(q)
		if err == nil {
			f, err = a.enc.chunk(f, off, r.Body, q.Get("last") == "1", q.Get("keep") == "1")
		}
		return obj{"path": f}, err
	case "long/codec", "long/has", "long/part", "long/pcm", "long/join", "long/end", "long/sweep":
		return a.longRoute(w, r, p)
	case "x/cancel":
		a.enc.cancel()
		return obj{}, nil
	case "job/done":
		b, _ := io.ReadAll(r.Body)
		if a.result != "" {
			os.WriteFile(a.result, b, 0o600)
		}
		fmt.Println(string(b))
		if q.Get("ok") != "1" {
			a.exit = 1
		}
		if a.ctx != nil {
			go func() { time.Sleep(100 * time.Millisecond); wr.Quit(a.ctx) }()
		}
		return obj{}, nil
	}
	return nil, bad("ไม่รู้จักคำสั่ง %s", p)
}

// second รับงานจากการเปิดโปรแกรมซ้ำ แล้วใช้หน้าต่างเดิม
func (a *App) second(d options.SecondInstanceData) {
	wr.WindowUnminimise(a.ctx)
	wr.Show(a.ctx)
	for _, f := range d.Args {
		if isProject(f) {
			if !filepath.IsAbs(f) {
				f = filepath.Join(d.WorkingDirectory, f)
			}
			a.initial = f
			wr.EventsEmit(a.ctx, "open")
			return
		}
	}
}

func (a *App) ask(kind, name, ext string) (string, error) {
	if a.ctx == nil {
		return os.Getenv("ADMOVIO_" + strings.ToUpper(kind)), nil
	}
	proj := wr.FileFilter{DisplayName: tr("งานวิดีโอ (*.admovio)"), Pattern: "*.admovio;*.chak"}
	if kind == "open" {
		return wr.OpenFileDialog(a.ctx, wr.OpenDialogOptions{Title: tr("เปิดงาน"), Filters: []wr.FileFilter{proj}})
	}
	zips := wr.FileFilter{DisplayName: tr("ไฟล์สำรอง (*.zip)"), Pattern: "*.zip"}
	if kind == "restore" {
		return wr.OpenFileDialog(a.ctx, wr.OpenDialogOptions{Title: tr("เลือกไฟล์สำรอง"), Filters: []wr.FileFilter{zips}})
	}
	if kind == "folder" {
		return wr.OpenDirectoryDialog(a.ctx, wr.OpenDialogOptions{Title: tr("เลือกโฟลเดอร์เก็บวิดีโอ"), CanCreateDirectories: true})
	}
	name = badName.ReplaceAllString(name, "-")
	if kind == "video" {
		proj = wr.FileFilter{DisplayName: tr("วิดีโอ MP4 (*.mp4)"), Pattern: "*.mp4"}
	}
	if kind == "backup" {
		proj = zips
	}
	if kind == "cal" {
		proj = wr.FileFilter{DisplayName: tr("ปฏิทิน (*.ics)"), Pattern: "*.ics"}
	}
	if kind == "srt" {
		proj = wr.FileFilter{DisplayName: tr("ไฟล์ซับ (*.srt)"), Pattern: "*.srt"}
	}
	if kind == "pdf" {
		proj = wr.FileFilter{DisplayName: tr("เอกสาร PDF (*.pdf)"), Pattern: "*.pdf"}
	}
	if kind == "svg" {
		proj = wr.FileFilter{DisplayName: tr("ภาพ SVG (*.svg)"), Pattern: "*.svg"}
	}
	if kind == "cover" {
		proj = wr.FileFilter{DisplayName: tr("ภาพ JPEG (*.jpg)"), Pattern: "*.jpg"}
	}
	f, err := wr.SaveFileDialog(a.ctx, wr.SaveDialogOptions{Title: tr("บันทึก"), DefaultFilename: name, Filters: []wr.FileFilter{proj}, CanCreateDirectories: true})
	if err == nil && f != "" && !strings.EqualFold(filepath.Ext(f), ext) {
		f += ext
	}
	return f, err
}

var badName = regexp.MustCompile(`[\\/:*?"<>|\x00-\x1f]`)

// freeName ตั้งชื่อไฟล์ในโฟลเดอร์ที่ผู้ใช้เลือก โดยไม่ซ้ำกับไฟล์ที่มีอยู่
func freeName(dir, name, ext string) (string, error) {
	if st, err := os.Stat(dir); err != nil || !st.IsDir() || !filepath.IsAbs(dir) {
		return "", bad("ไม่พบโฟลเดอร์ที่เลือก")
	}
	name = strings.Trim(badName.ReplaceAllString(clipText(name, 80), "-"), " .")
	if name == "" {
		name = "video"
	}
	for i := 1; i < 1000; i++ {
		f := filepath.Join(dir, name+ext)
		if i > 1 {
			f = filepath.Join(dir, fmt.Sprintf("%s (%d)%s", name, i, ext))
		}
		if !exists(f) {
			return f, nil
		}
	}
	return "", bad("ไม่พบโฟลเดอร์ที่เลือก")
}

// เขียนลงไฟล์ชั่วคราวก่อน ไฟล์เดิมจึงไม่เสียถ้าดับกลางทาง
func writeFrom(path string, r io.Reader) error {
	t, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	_, err = io.Copy(t, r)
	if e := t.Close(); err == nil {
		err = e
	}
	if err == nil {
		err = os.Rename(t.Name(), path)
	}
	if err != nil {
		os.Remove(t.Name())
	}
	return err
}

// writeUser เขียนไฟล์ที่ผู้ใช้ขอ ให้สิทธิ์เหมือนไฟล์ทั่วไป ไม่ใช่ 0600 แบบไฟล์ภายใน
func writeUser(path string, r io.Reader) error {
	if err := writeFrom(path, r); err != nil {
		return err
	}
	return os.Chmod(path, 0o644)
}

type docAssets struct {
	Assets map[string]struct {
		N   int
		K   string
		Svg bool
		Au  bool // คลิปที่เก็บเสียงเดิมไว้
	} `json:"assets"`
}

const qjobsMax = 32 << 20

// jobFiles คืนชื่อสื่อที่งานในคิวส่งออกใช้
func jobFiles(b []byte) ([]string, error) {
	var d struct{ Docs map[string]json.RawMessage }
	if err := json.Unmarshal(b, &d); err != nil {
		return nil, err
	}
	var out []string
	for _, v := range d.Docs {
		l, err := assetFiles(v)
		if err != nil {
			return nil, err
		}
		out = append(out, l...)
	}
	return out, nil
}

func assetFiles(doc []byte) ([]string, error) {
	var d docAssets
	if err := json.Unmarshal(doc, &d); err != nil {
		return nil, err
	}
	var out []string
	for id, v := range d.Assets {
		if !assetID.MatchString(id) || v.N > clipFPS*clipMax+1 {
			return nil, bad("ข้อมูลภาพในงานไม่ถูกต้อง")
		}
		switch v.K {
		case "video":
			for i := 1; i <= v.N; i++ {
				out = append(out, fmt.Sprintf("%s-%04d.jpg", id, i))
			}
			if v.Au {
				out = append(out, id+".snd")
			}
		case "sound":
			out = append(out, id+".snd")
		case "font":
			out = append(out, id+".fnt")
		default:
			out = append(out, id+".img")
			if v.Svg {
				out = append(out, id+".svg")
			}
		}
	}
	return out, nil
}

// tidy ลบภาพและเสียงในที่พักของโปรแกรมที่ไม่มีโปรเจ็ค แบรนด์ หรือคลังภาพใช้แล้วเกิน 7 วัน
func (a *App) tidy(doc []byte) {
	files, err := assetFiles(doc)
	if err != nil {
		return
	}
	keep := map[string]bool{}
	for _, f := range files {
		keep[f] = true
	}
	if !a.kept(keep) {
		return
	}
	es, _ := os.ReadDir(a.dir("assets"))
	for _, e := range es {
		if i, err := e.Info(); err == nil && !keep[e.Name()] && time.Since(i.ModTime()) > 7*24*time.Hour {
			os.Remove(a.dir("assets", e.Name()))
		}
	}
	a.emptyOldTrash()
	a.sweepParts()
	// ไฟล์พักที่ค้างจากครั้งที่โปรแกรมดับกลางทาง
	for _, p := range []string{"in-*", "mix-*.pcm", "mix.pcm"} {
		l, _ := filepath.Glob(a.dir(p))
		for _, f := range l {
			if i, err := os.Stat(f); err == nil && time.Since(i.ModTime()) > 24*time.Hour {
				os.Remove(f)
			}
		}
	}
}

// saveProject คืนรหัสของสื่อที่ไฟล์หายไป งานส่วนที่เหลือยังบันทึกได้ตามปกติ
func (a *App) saveProject(path string, doc []byte) ([]string, error) {
	all, err := assetFiles(doc)
	if err != nil {
		return nil, err
	}
	var files, missing []string
	for _, n := range all {
		if exists(a.dir("assets", n)) {
			files = append(files, n)
			continue
		}
		id := n[:strings.IndexAny(n, "-.")]
		if !slices.Contains(missing, id) {
			missing = append(missing, id)
		}
	}
	pr, pw := io.Pipe()
	defer pr.Close() // เขียนปลายทางไม่ได้ ตัวบีบอัดต้องหยุดด้วย
	go func() {
		z := zip.NewWriter(pw)
		w, err := z.Create("project.json")
		if err == nil {
			_, err = w.Write(doc)
		}
		for _, n := range files {
			if err != nil {
				break
			}
			var b []byte
			if b, err = os.ReadFile(a.dir("assets", n)); err != nil {
				break
			}
			var w io.Writer
			if w, err = z.CreateHeader(&zip.FileHeader{Name: "assets/" + n, Method: zip.Store}); err == nil {
				_, err = w.Write(b)
			}
		}
		if e := z.Close(); err == nil {
			err = e
		}
		pw.CloseWithError(err)
	}()
	return missing, writeUser(path, pr)
}

// projectDoc อ่านเฉพาะแผนฉากในไฟล์งาน
func projectDoc(path string) ([]byte, error) {
	z, err := zip.OpenReader(path)
	if err != nil {
		return nil, errors.New("cannot open this project")
	}
	defer z.Close()
	f, err := z.Open("project.json")
	if err != nil {
		return nil, errors.New("cannot open this project")
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, 8<<20))
}

// openProject ตรวจแผนงานก่อนแตะไฟล์ในเครื่อง และไม่เขียนทับสื่อที่มีอยู่
// รหัสสื่อที่ซ้ำกับของเดิมแต่เนื้อหาต่างกันจะได้รหัสใหม่ในงานที่เปิด
func (a *App) openProject(path string) (any, error) {
	z, err := zip.OpenReader(path)
	if err != nil {
		return nil, bad("เปิดไฟล์นี้ไม่ได้ ไม่ใช่งานของ Admovio หรือไฟล์เสีย")
	}
	defer z.Close()
	var left int64 = maxProject
	read := func(f *zip.File) ([]byte, error) {
		r, err := f.Open()
		if err != nil {
			return nil, errBroken
		}
		defer r.Close()
		b, err := io.ReadAll(io.LimitReader(r, left+1))
		if left -= int64(len(b)); err != nil || left < 0 {
			return nil, errBroken
		}
		return b, nil
	}
	var doc []byte
	media := map[string]*zip.File{}
	for _, f := range z.File {
		if n, ok := strings.CutPrefix(f.Name, "assets/"); ok {
			media[n] = f
		} else if f.Name == "project.json" {
			if doc, err = read(f); err != nil {
				return nil, err
			}
		}
	}
	if !json.Valid(doc) {
		return nil, bad("ไฟล์งานไม่มีข้อมูลโปรเจ็กต์")
	}
	if doc, err = a.takeAssets(doc, media, read); err != nil {
		return nil, err
	}
	a.remember(path)
	return obj{"doc": json.RawMessage(doc), "path": path}, nil
}

var errBroken = bad("ไฟล์งานเสียหรือใหญ่เกินไป")

// takeAssets เก็บสื่อที่ doc ใช้จากไฟล์ zip ลงเครื่อง ไม่เขียนทับสื่อที่มีอยู่ คืน doc ซึ่งรหัสสื่อที่ชนกับของเดิมถูกเปลี่ยนแล้ว
func (a *App) takeAssets(doc []byte, media map[string]*zip.File, read func(*zip.File) ([]byte, error)) ([]byte, error) {
	names, err := assetFiles(doc) // รับเฉพาะไฟล์ที่แผนงานใช้
	if err != nil {
		return nil, err
	}
	slices.Sort(names)
	clash, sums := map[string]string{}, map[string]string{}
	for _, n := range names {
		if f := media[n]; f != nil {
			id := n[:strings.IndexAny(n, "-.")]
			sums[id] += fmt.Sprintf("%s %d %08x\n", n, f.UncompressedSize64, f.CRC32)
			if p := a.dir("assets", n); exists(p) && !sameFile(p, f) {
				clash[id] = ""
			}
		}
	}
	for id := range clash {
		h := sha256.Sum256([]byte(sums[id])) // เปิดงานเดิมซ้ำได้รหัสเดิม
		clash[id] = "r" + hex.EncodeToString(h[:12])
	}
	if len(clash) > 0 {
		if doc, err = renameAssets(doc, clash); err != nil {
			return nil, err
		}
	}
	for _, n := range names {
		f := media[n]
		if f == nil {
			continue
		}
		if id := n[:strings.IndexAny(n, "-.")]; clash[id] != "" {
			n = clash[id] + n[len(id):]
		}
		p := a.dir("assets", n)
		if exists(p) {
			if !sameFile(p, f) {
				return nil, errBroken
			}
			now := time.Now()
			os.Chtimes(p, now, now)
			continue
		}
		b, err := read(f)
		if err == nil {
			err = writeFrom(p, bytes.NewReader(b))
		}
		if err != nil {
			return nil, err
		}
	}
	return doc, nil
}

// sameFile เทียบไฟล์ในเครื่องกับไฟล์ในงานด้วยขนาดและ CRC
func sameFile(p string, f *zip.File) bool {
	b, err := os.ReadFile(p)
	return err == nil && uint64(len(b)) == f.UncompressedSize64 && crc32.ChecksumIEEE(b) == f.CRC32
}

// renameAssets เปลี่ยนรหัสสื่อในแผนงาน เฉพาะช่องที่อ้างถึงสื่อ ข้อความของผู้ใช้ไม่ถูกแตะ
func renameAssets(doc []byte, to map[string]string) ([]byte, error) {
	var d map[string]any
	if err := json.Unmarshal(doc, &d); err != nil {
		return nil, err
	}
	keys := func(v any) {
		m, _ := v.(map[string]any)
		for id, n := range to {
			if x, ok := m[id]; ok {
				delete(m, id)
				m[n] = x
			}
		}
	}
	name := func(v any) any {
		if s, ok := v.(string); ok && to[s] != "" {
			return to[s]
		}
		return v
	}
	set := func(m map[string]any, ks ...string) {
		for _, k := range ks {
			if v, ok := m[k]; ok {
				m[k] = name(v)
			}
		}
	}
	own := func(m map[string]any) { // ตัวละครของผู้ใช้เอง
		mas, _ := m["mas"].(map[string]any)
		o, _ := mas["own"].(map[string]any)
		set(o, "id")
	}
	work := func(s map[string]any) {
		keys(s["blur"])
		keys(s["said"])
		set(s, "logo", "music", "font")
		bump, _ := s["bump"].(map[string]any) // อินโทรและปิดท้ายที่ใช้ในงานนี้
		for _, k := range []string{"i", "o"} {
			m, _ := bump[k].(map[string]any)
			set(m, "logo", "art", "snd")
		}
		pics, _ := s["pics"].([]any)
		for i := range pics {
			pics[i] = name(pics[i])
		}
		for _, k := range []string{"scenes", "opens"} { // opens คือฉากเปิดแบบอื่น
			scenes, _ := s[k].([]any)
			for _, x := range scenes {
				m, _ := x.(map[string]any)
				set(m, "asset", "asset2", "snd")
				cut, _ := m["cut"].(map[string]any) // จุดตัดประโยคของเสียงนั้น
				set(cut, "id")
				cam, _ := m["cam"].(map[string]any) // คนพูดในกรอบเล็กกับเสียงที่ใช้ทำ
				set(cam, "a", "snd")
			}
		}
		board, _ := s["board"].(map[string]any) // ชิ้นส่วนของแผนภาพในคลิปสอน
		parts, _ := board["parts"].([]any)
		for _, x := range parts {
			m, _ := x.(map[string]any)
			set(m, "asset")
		}
		cover, _ := s["cover"].(map[string]any)
		set(cover, "img", "pic")
		own(s)
	}
	keys(d["assets"])
	list, _ := d["list"].([]any) // ชุดแบรนด์ใน brands.json คลังภาพใน pieces.json คนพูดใน faces.json และอินโทร/ปิดท้ายใน bumps.json
	for _, x := range list {
		m, _ := x.(map[string]any)
		set(m, "logo", "font", "asset", "art", "snd")
		own(m)
		if s, ok := m["S"].(map[string]any); ok { // แม่แบบของผู้ใช้ใน tpls.json
			work(s)
		}
	}
	s, _ := d["S"].(map[string]any)
	work(s)
	return json.Marshal(d)
}

// recent คืนงานที่เปิดหรือบันทึกล่าสุดซึ่งไฟล์ยังอยู่
func (a *App) recent() []string {
	var l, out []string
	b, _ := os.ReadFile(a.dir("recent.json"))
	json.Unmarshal(b, &l)
	for _, f := range l {
		if _, err := os.Stat(f); err == nil {
			out = append(out, f)
		}
	}
	return out
}

func (a *App) remember(f string) {
	if a.job != nil {
		return
	}
	if p, err := filepath.Abs(f); err == nil {
		f = p
	}
	l := []string{f}
	for _, x := range a.recent() {
		if x != f && len(l) < 12 {
			l = append(l, x)
		}
	}
	b, _ := json.Marshal(l)
	writeFrom(a.dir("recent.json"), bytes.NewReader(b))
}

// pcm แปลงไฟล์เสียงเป็น s16le 48 kHz สเตอริโอ
func (a *App) pcm(w http.ResponseWriter, body io.Reader) error {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		return errors.New("no-ffmpeg")
	}
	// ชื่อไม่ซ้ำ คำขอที่มาพร้อมกันจึงไม่ได้เสียงของกันและกัน
	f, err := os.CreateTemp(a.dir(), "in-pcm-*")
	if err != nil {
		return err
	}
	t := f.Name()
	defer os.Remove(t)
	_, err = io.Copy(f, body)
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	c := exec.Command("ffmpeg", "-v", "error", "-nostdin", "-i", t, "-t", "900", "-vn", "-af", twoCh, "-f", "s16le", "-ar", "48000", "-ac", "2", "-")
	quiet(c)
	o, err := c.Output()
	if err != nil || len(o) == 0 {
		return bad("อ่านไฟล์เสียงนี้ไม่ได้")
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Write(o)
	return nil
}

func tail(b []byte) string {
	s := strings.TrimSpace(string(b))
	if len(s) > 300 {
		s = s[len(s)-300:]
	}
	return strings.ToValidUTF8(s, "")
}

// keepOpen ถามก่อนปิดโปรแกรมระหว่างที่คิวส่งออกยังทำไม่เสร็จ คืน true เมื่อผู้ใช้ไม่ปิด
func (a *App) keepOpen(ctx context.Context) bool {
	n := a.queue.Load()
	if n < 1 || a.job != nil {
		return false
	}
	r, err := wr.MessageDialog(ctx, wr.MessageDialogOptions{Type: wr.QuestionDialog, Title: tr("คิวส่งออกยังไม่เสร็จ"), Message: fmt.Sprintf(tr("เหลืออีก %d ไฟล์ ปิดแล้วจะทำต่อเมื่อเปิดโปรแกรมครั้งหน้า ปิดเลยไหม"), n), DefaultButton: "No"})
	return err == nil && r != "Yes"
}
