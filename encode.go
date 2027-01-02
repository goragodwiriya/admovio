package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// ชุดเข้ารหัส H.264 เรียงจากการ์ดจอไปซีพียู ตัวแรกที่ใช้ได้จริงในเครื่องคือตัวที่ใช้
type codec struct {
	name     string
	pre, out []string
	vf       string
}

var codecs = []codec{
	{"h264_nvenc", nil, []string{"-preset", "p4", "-rc", "vbr", "-cq", "21", "-b:v", "0"}, "null"},
	{"h264_vaapi", []string{"-vaapi_device", "/dev/dri/renderD128"}, []string{"-qp", "21"}, "format=nv12,hwupload"},
	{"libx264", nil, []string{"-preset", "veryfast", "-crf", "18"}, "null"},
	{"libopenh264", nil, []string{"-b:v", "10M"}, "null"},
}

var probe struct {
	sync.Mutex
	hw, sw *codec
}

func works(c codec) bool {
	a := append([]string{"-v", "error", "-nostdin"}, c.pre...)
	a = append(a, "-f", "lavfi", "-i", "color=c=red:s=320x240:r=30:d=0.2,format=yuv420p", "-vf", c.vf, "-c:v", c.name)
	a = append(append(a, c.out...), "-f", "null", "-")
	ctx, done := context.WithTimeout(context.Background(), 15*time.Second) // ไดรเวอร์การ์ดจอบางเครื่องค้างตอนลอง
	defer done()
	p := exec.CommandContext(ctx, "ffmpeg", a...)
	quiet(p)
	return p.Run() == nil
}

func pick(soft bool) (codec, error) {
	probe.Lock()
	defer probe.Unlock()
	slot, list := &probe.hw, codecs
	if soft {
		slot, list = &probe.sw, codecs[2:]
	}
	if *slot == nil {
		for _, c := range list {
			if works(c) {
				*slot = &c
				break
			}
		}
	}
	if *slot == nil {
		return codec{}, bad("ไม่พบตัวเข้ารหัส H.264 ให้ติดตั้ง ffmpeg ก่อน")
	}
	return **slot, nil
}

type encoder struct {
	mu        sync.Mutex
	run       atomic.Pointer[os.Process] // ให้ cancel หยุด ffmpeg ได้ แม้ frame ถือ mu ค้างอยู่ระหว่างเขียน
	cmd       *exec.Cmd
	in        io.WriteCloser
	errs      bytes.Buffer
	out, part string
	mix       string
	buf, yuv  []byte
	w, h      int
	frames    int
}

func partOf(path string) string {
	return filepath.Join(filepath.Dir(path), "."+filepath.Base(path)+".part.mp4")
}

// place ย้ายไฟล์ที่ทำเสร็จไปที่ปลายทาง ถ้าทับไม่ได้ เช่น คลิปเดิมเปิดค้างอยู่ จะใช้ชื่อข้าง ๆ แทน งานที่เรนเดอร์แล้วจึงไม่หาย
func place(part, out string) (string, error) {
	err := os.Rename(part, out)
	if err == nil {
		return out, nil
	}
	ext := filepath.Ext(out)
	for i := 2; i < 100; i++ {
		alt := fmt.Sprintf("%s (%d)%s", strings.TrimSuffix(out, ext), i, ext)
		if exists(alt) {
			continue
		}
		if os.Rename(part, alt) == nil {
			return alt, nil
		}
		break
	}
	os.Remove(part)
	return "", err
}

func checkOut(path string) error {
	if !filepath.IsAbs(path) && os.Getenv("ADMOVIO_DEV") == "" {
		if p, err := filepath.Abs(path); err != nil || p == "" {
			return bad("ที่เก็บไฟล์ไม่ถูกต้อง")
		}
	}
	if filepath.Ext(path) != ".mp4" && filepath.Ext(path) != ".MP4" {
		return bad("ชื่อไฟล์ต้องลงท้ายด้วย .mp4")
	}
	return nil
}

func (e *encoder) start(path string, w, h, fps int, soft bool, mix string) (any, error) {
	e.cancel()
	e.mu.Lock()
	defer e.mu.Unlock()
	if err := checkOut(path); err != nil {
		return nil, err
	}
	if w < 16 || h < 16 || w > 4096 || h > 4096 || w%2+h%2 != 0 || fps < 1 || fps > 60 {
		return nil, bad("ขนาดวิดีโอไม่ถูกต้อง")
	}
	c, err := pick(soft)
	if err != nil {
		return nil, err
	}
	a := append([]string{"-v", "error", "-nostdin", "-y"}, c.pre...)
	a = append(a, "-f", "rawvideo", "-pix_fmt", "yuv420p", "-color_range", "tv", "-colorspace", "bt709", "-s", fmt.Sprintf("%dx%d", w, h), "-r", strconv.Itoa(fps), "-i", "pipe:0")
	if mix != "" {
		a = append(a, "-f", "s16le", "-ar", "48000", "-ac", "2", "-i", mix, "-map", "0:v", "-map", "1:a")
	}
	a = append(a, "-vf", c.vf, "-c:v", c.name)
	a = append(append(a, c.out...), "-g", strconv.Itoa(fps*2), "-colorspace", "bt709", "-color_primaries", "bt709", "-color_trc", "bt709", "-color_range", "tv")
	if mix != "" {
		a = append(a, "-c:a", "aac", "-b:a", "160k", "-shortest")
	} else {
		a = append(a, "-bf", "0") // ไม่มีเฟรมที่อ้างอนาคต เวลาของแต่ละชิ้นจึงต่อกันพอดีโดยไม่เข้ารหัสใหม่
	}
	a = append(a, "-movflags", "+faststart", partOf(path))
	e.errs.Reset()
	e.cmd = exec.Command("ffmpeg", a...)
	quiet(e.cmd)
	e.cmd.Stderr, e.cmd.WaitDelay = &e.errs, 2*time.Second
	if e.in, err = e.cmd.StdinPipe(); err == nil {
		err = e.cmd.Start()
	}
	if err != nil {
		e.cmd = nil
		return nil, err
	}
	e.run.Store(e.cmd.Process)
	e.out, e.part, e.mix, e.frames, e.w, e.h = path, partOf(path), mix, 0, w, h
	if len(e.buf) != w*h*4 {
		e.buf, e.yuv = make([]byte, w*h*4), make([]byte, w*h*3/2)
	}
	return obj{"codec": c.name}, nil
}

// frame รับภาพหนึ่งครั้งแล้วเขียนซ้ำ n ครั้ง ช่วงที่ภาพนิ่งจึงไม่ต้องวาดหรือส่งใหม่
func (e *encoder) frame(r io.Reader, n int) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.cmd == nil {
		return bad("ยังไม่ได้เริ่มส่งออก")
	}
	if n < 1 || n > 20000 {
		return bad("จำนวนภาพไม่ถูกต้อง")
	}
	if _, err := io.ReadFull(r, e.buf); err != nil {
		return bad("ได้ภาพมาไม่ครบ")
	}
	toI420(e.yuv, e.buf, e.w, e.h)
	for range n {
		if _, err := e.in.Write(e.yuv); err != nil {
			e.drop() // ffmpeg ต้องจบก่อน จึงอ่านข้อความผิดพลาดได้ครบ
			return bad("ตัวเข้ารหัสหยุดกลางทาง %s", tail(e.errs.Bytes()))
		}
		e.frames++
	}
	return nil
}

func (e *encoder) end() (any, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.cmd == nil {
		return nil, bad("ยังไม่ได้เริ่มส่งออก")
	}
	e.in.Close()
	err := e.cmd.Wait()
	e.cmd = nil
	e.run.Store(nil)
	os.Remove(e.mix)
	if err != nil {
		os.Remove(e.part)
		return nil, bad("เข้ารหัสไม่สำเร็จ %s", tail(e.errs.Bytes()))
	}
	out, err := place(e.part, e.out)
	if err != nil {
		return nil, err
	}
	st, err := os.Stat(out)
	if err != nil {
		return nil, err
	}
	return obj{"frames": e.frames, "bytes": st.Size(), "path": out}, nil
}

func (e *encoder) cancel() {
	if p := e.run.Load(); p != nil {
		p.Kill() // frame ที่เขียนค้างอยู่จะหลุดออกมาและคืน mu
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.cmd != nil {
		e.drop()
	}
}

// drop ปิด ffmpeg และลบไฟล์ที่ทำค้าง ผู้เรียกถือ mu อยู่
func (e *encoder) drop() {
	e.cmd.Process.Kill()
	e.in.Close()
	e.cmd.Wait()
	e.cmd = nil
	e.run.Store(nil)
	time.Sleep(20 * time.Millisecond)
	os.Remove(e.part)
	os.Remove(e.mix)
}

// chunk รับ MP4 ที่หน้าจอเข้ารหัสเองแล้ว (ทางของ Windows) ก้อนสุดท้ายคืนชื่อไฟล์ที่บันทึกจริง
// keep คือเขียนทับบางช่วงของไฟล์เดิม ใช้ตอนต่อคลิปยาวที่ต้องกลับไปแก้หัวไฟล์
func (e *encoder) chunk(path string, off int64, r io.Reader, last, keep bool) (string, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if err := checkOut(path); err != nil {
		return "", err
	}
	flag := os.O_WRONLY | os.O_CREATE
	if off == 0 && !keep {
		flag |= os.O_TRUNC
	}
	f, err := os.OpenFile(partOf(path), flag, 0o644)
	if err != nil {
		return "", err
	}
	if _, err = f.Seek(off, io.SeekStart); err == nil {
		_, err = io.Copy(f, r)
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		os.Remove(partOf(path))
		return "", err
	}
	if last {
		return place(partOf(path), path)
	}
	return path, nil
}
