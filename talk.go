package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// คลิปคนพูด: ภาพคนหนึ่งภาพกับเสียงพากย์ ได้วิดีโอที่ปากขยับตามเสียง ผ่าน /videos ของ OpenRouter
// งานเดินต่อที่ผู้ให้บริการแม้เรายกเลิก และคิดเงินเต็ม จึงจดเลขงานไว้ใน <รหัส>.job ก่อนรอ
// รหัสมาจากภาพ เสียง และคำสั่ง ขอซ้ำด้วยของเดิมจึงรับงานเดิมต่อ หรือได้ไฟล์เดิม โดยไม่จ่ายซ้ำ
const (
	talkRate = .05 // ดอลลาร์ต่อวินาทีที่ 1080p ราคา 1 ม.ค. 2027
	talkMax  = 30  // วินาที เท่ากับช่วงของคลิปที่ฉากหนึ่งใช้ได้
)

var (
	talkWait = 12 * time.Minute // สั้นกว่าเวลาที่งานจาก MCP ได้ (15 นาที)
	talkPoll = 5 * time.Second
	talkFile = regexp.MustCompile(`^t[0-9a-f]{24}\.mp4$`)
)

type talkJob struct {
	ID  string  `json:"id,omitempty"`  // เลขงานที่ผู้ให้บริการ
	Try int     `json:"try,omitempty"` // ครั้งที่ล้มไปแล้ว งานใหม่ต้องใช้กุญแจใหม่ ไม่อย่างนั้นได้งานที่ล้มกลับมา
	Est float64 `json:"est,omitempty"` // ยอดประมาณที่หน้าจอนับไปแล้วตอนเลิกรอ
	At  int64   `json:"at,omitempty"`  // เวลาที่ส่งงาน มิลลิวินาที
}

func (a *App) talk(body io.Reader) (any, error) {
	var in struct {
		Image, Sound []byte
		Prompt       string
	}
	if err := json.NewDecoder(io.LimitReader(body, 48<<20)).Decode(&in); err != nil {
		return nil, err
	}
	dur := wavDur(in.Sound)
	if dur < .3 || dur > talkMax {
		return nil, bad("เสียงที่ให้คนพูดต้องยาวไม่เกิน %d วินาที", talkMax)
	}
	pic := http.DetectContentType(in.Image)
	if pic != "image/jpeg" && pic != "image/png" {
		return nil, bad("ไม่พบไฟล์ภาพ")
	}
	model := a.load().Talk
	h := sha256.New()
	for _, b := range [][]byte{[]byte(model), []byte(in.Prompt), in.Image, in.Sound} {
		h.Write([]byte(strconv.Itoa(len(b)) + "\x00"))
		h.Write(b)
	}
	id := "t" + hex.EncodeToString(h.Sum(nil)[:12])
	film, note := a.dir("assets", id+".mp4"), a.dir("assets", id+".job") // ไม่มีงานไหนอ้างถึง tidy จึงลบเมื่อเกิน 7 วัน
	if exists(film) {
		return obj{"id": id, "cost": 0, "same": true}, nil
	}
	var j talkJob
	if b, err := os.ReadFile(note); err == nil {
		json.Unmarshal(b, &j)
	}
	keep := func() error {
		b, _ := json.Marshal(j)
		return writeFrom(note, bytes.NewReader(b))
	}
	est := dur * talkRate
	// เลิกรอ: นับยอดประมาณครั้งเดียว ครั้งต่อไปที่รับงานเดิมต่อไม่นับซ้ำ
	quit := func(ctx context.Context, err error) (any, error) {
		r := lost(ctx, err, "")
		r["cost"] = 0.
		if j.Est == 0 {
			j.Est = est
			r["cost"] = est
		}
		return r, keep()
	}
	ctx, done := a.begin(talkWait)
	defer done()
	if j.ID == "" {
		// ส่งงานด้วย ctx ของตัวเอง กดยกเลิกระหว่างส่งจะได้ไม่เสียเลขงานของงานที่เริ่มคิดเงินแล้ว
		sub, end := context.WithTimeout(context.Background(), time.Minute)
		defer end()
		url := func(mime string, b []byte) obj {
			return obj{"url": "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(b)}
		}
		kind, snd := talkSound(in.Sound)
		r, err := a.send(sub, "/videos", obj{"model": model, "resolution": "1080p", "prompt": in.Prompt, "input_references": []obj{
			{"type": "image_url", "image_url": url(pic, in.Image)}, {"type": "audio_url", "audio_url": url(kind, snd)}}},
			http.Header{"Idempotency-Key": {"admovio-" + id + "-" + strconv.Itoa(j.Try)}})
		if err == errSlow {
			return quit(sub, err) // อาจถึงผู้ให้บริการแล้ว กุญแจเดิมทำให้ส่งซ้ำได้งานเดิม
		}
		if err != nil {
			return nil, err
		}
		err = json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&j)
		r.Body.Close()
		if err != nil || !genID.MatchString(j.ID) {
			j.ID = ""
			return quit(sub, bad("คำตอบจาก AI ไม่สมบูรณ์ ลองอีกครั้ง"))
		}
		j.At = time.Now().UnixMilli()
		if err := keep(); err != nil {
			return nil, err
		}
	}
	for miss := 0; ; {
		var s struct {
			Status string
			Error  any
			Usage  struct{ Cost *float64 }
		}
		r, err := a.call(ctx, "/videos/"+j.ID, nil)
		if err == nil {
			err = json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&s)
			r.Body.Close()
		}
		if ctx.Err() != nil {
			return quit(ctx, errStop)
		}
		if err != nil {
			if miss++; miss > 8 { // เน็ตหลุดชั่วคราวไม่เป็นไร งานยังเดินอยู่
				if time.Since(time.UnixMilli(j.At)) > 24*time.Hour { // ผู้ให้บริการลบงานเก่าไปแล้ว ครั้งหน้าเริ่มใหม่
					j = talkJob{Try: j.Try + 1}
					keep()
					return nil, err
				}
				return quit(ctx, err)
			}
		} else {
			miss = 0
		}
		cost, exact := est, false
		if s.Usage.Cost != nil {
			cost, exact = *s.Usage.Cost, true
		}
		switch s.Status {
		case "completed":
			b, err := a.film(ctx, j.ID)
			if err != nil {
				return quit(ctx, err)
			}
			if err := writeFrom(film, bytes.NewReader(b)); err != nil {
				return nil, err
			}
			os.Remove(note)
			return obj{"id": id, "cost": cost, "exact": exact, "was": j.Est}, nil
		case "failed", "cancelled", "expired":
			if !exact {
				cost = 0 // งานที่ล้มปกติไม่คิดเงิน
			}
			was := j.Est
			j = talkJob{Try: j.Try + 1}
			return obj{"cost": cost, "exact": true, "was": was, "bad": strings.TrimSpace(tr("ทำคลิปคนพูดไม่สำเร็จ %s", clipText(talkWhy(s.Error), 160)))}, keep()
		}
		select {
		case <-ctx.Done():
			return quit(ctx, errStop)
		case <-time.After(talkPoll):
		}
	}
}

var genID = regexp.MustCompile(`^[\w.-]{1,120}$`)

// talkWhy อ่านเหตุผลที่งานล้ม ซึ่งเป็นข้อความหรือก้อนที่มี message
func talkWhy(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case map[string]any:
		s, _ := x["message"].(string)
		return s
	}
	return ""
}

// film โหลดวิดีโอที่เสร็จแล้ว
func (a *App) film(ctx context.Context, id string) ([]byte, error) {
	for n := 0; ; n++ {
		r, err := a.call(ctx, "/videos/"+id+"/content?index=0", nil)
		if err == nil {
			var b []byte
			b, err = io.ReadAll(io.LimitReader(r.Body, 256<<20))
			r.Body.Close()
			if err == nil && len(b) > 1000 && bytes.Equal(b[4:8], []byte("ftyp")) {
				return b, nil
			}
			err = bad("รับไฟล์คลิปมาไม่ครบ ลองอีกครั้ง")
		}
		if n == 3 || ctx.Err() != nil {
			return nil, err
		}
		select {
		case <-ctx.Done():
		case <-time.After(talkPoll):
		}
	}
}

// talkSound ย่อเสียงเป็น MP3 เมื่อมี ffmpeg เพราะเป็นแบบที่ลองกับผู้ให้บริการแล้ว ไม่มีก็ส่ง WAV
func talkSound(b []byte) (string, []byte) {
	c := exec.Command("ffmpeg", "-v", "error", "-nostdin", "-i", "-", "-c:a", "libmp3lame", "-b:a", "128k", "-f", "mp3", "-")
	c.Stdin = bytes.NewReader(b)
	quiet(c)
	if o, err := c.Output(); err == nil && len(o) > 500 {
		return "audio/mpeg", o
	}
	return "audio/wav", b
}

// talkGet ส่งไฟล์คลิปคนพูดให้หน้าจอ
func (a *App) talkGet(w http.ResponseWriter, name string) (any, error) {
	b, err := os.ReadFile(a.dir("assets", name))
	if err != nil {
		return nil, bad("รับไฟล์คลิปมาไม่ครบ ลองอีกครั้ง")
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Write(b)
	return nil, nil
}
