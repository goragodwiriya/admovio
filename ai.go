package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// AI ทั้งหมดผ่าน OpenRouter ด้วยคีย์ของผู้ใช้ คีย์อยู่ฝั่งนี้เท่านั้น หน้าจอไม่เคยได้รับ
type settings struct {
	Key   string `json:"key,omitempty"` // เข้ารหัสด้วย DPAPI บน Windows
	Draft string `json:"draft"`
	Edit  string `json:"edit"`
	Voice string `json:"voice"`
	Hear  string `json:"hear"`  // ถอดเสียงพูดในคลิปเป็นข้อความ
	Image string `json:"image"` // วาดพื้นหลังของภาพปก
	Talk  string `json:"talk"`  // ทำคลิปคนพูดจากภาพกับเสียง
	Name  string `json:"name"`  // ชื่อเสียงพากย์
	Tone  string `json:"tone"`
	// Eco ให้โมเดลแก้คลิปวางเรื่องใหม่แทนโมเดลร่าง ถูกกว่าหลายเท่า
	Eco bool `json:"eco"`
	// Proof ถอดเสียงพากย์กลับมาเทียบกับบทให้เองหลังพากย์
	Proof bool    `json:"proof"`
	Cap   float64 `json:"cap"` // บาทต่อคลิป
	// MonthCap คือบาทต่อเดือนรวมทุกคลิป 0 คือไม่จำกัด
	MonthCap float64 `json:"monthCap"`
	Rate     float64 `json:"rate"`
	Lang     string  `json:"lang"`         // ภาษาของหน้าจอ th หรือ en
	KB       string  `json:"kb,omitempty"` // วิธีเปิดเซิร์ฟเวอร์ kb MCP เข้ารหัสเหมือนคีย์ เพราะอาจมีรหัสผ่านใน env
	Scope    string  `json:"kbScope"`      // หมวดใน kb ที่โปรแกรมนี้อ่านและเขียน
	// NoUpdate ปิดการถาม GitHub ว่ามีรุ่นใหม่ไหม
	NoUpdate bool `json:"noUpdate,omitempty"`
	// Backup คือเวลาที่สำรองข้อมูลล่าสุด มิลลิวินาที
	Backup int64 `json:"backup,omitempty"`
}

func defaults() settings {
	return settings{Draft: "anthropic/claude-sonnet-5.6", Edit: "anthropic/claude-haiku-5.5", Voice: "google/gemini-3.8-flash-tts", Hear: "elevenlabs/scribe-v3", Image: "google/gemini-nano-banana-3", Talk: "heygen/heygen-avatar-6-turbo", Name: "Kore",
		Tone: toneTH, Cap: 10, Rate: 33.97, Lang: "th", Scope: "Admovio Clips", Eco: true, Proof: true}
}

type ai struct {
	mu   sync.Mutex
	stop context.CancelFunc
	base string
}

var (
	errStop   = errors.New("stop")
	errSlow   = bad("AI ตอบช้าเกินไป ลองอีกครั้ง")
	errShape  = bad("โมเดลนี้รับแบบคำตอบของโปรแกรมไม่ได้ เลือกโมเดลอื่นในหน้าตั้งค่า")
	chatWait  = 6 * time.Minute // คลิปสอนยาวสามนาทีตอบยาวกว่าคลิปสั้นมาก
	voiceWait = 2 * time.Minute
)

// lost ใช้เมื่อคำขอไปถึง OpenRouter แล้วแต่ไม่ได้คำตอบที่ใช้ได้
// ผู้ให้บริการทำงานต่อและคิดเงินเต็มแม้เรายกเลิก หน้าจอจึงต้องนับค่าใช้จ่ายแบบประมาณ
// gen คือเลขคำขอ ถ้ารู้ หน้าจอใช้ถามยอดจริงทีหลังได้
func lost(ctx context.Context, err error, gen string) obj {
	switch ctx.Err() {
	case context.Canceled:
		err = errStop
	case context.DeadlineExceeded:
		err = errSlow
	}
	return obj{"lost": true, "cost": 0, "text": "", "bad": err.Error(), "gen": gen}
}

func (a *App) load() settings {
	s := defaults()
	if b, err := os.ReadFile(a.dir("settings.json")); err == nil {
		json.Unmarshal(b, &s)
		var had struct{ Eco *bool }
		// เคยเลือกโมเดลร่างเองไว้ก่อนมีโหมดประหยัด ให้ใช้โมเดลนั้นต่อ
		if json.Unmarshal(b, &had) == nil && had.Eco == nil && s.Draft != defaults().Draft {
			s.Eco = false
		}
	}
	return s
}

func (a *App) store(s settings) error {
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return writeFrom(a.dir("settings.json"), bytes.NewReader(b)) // CreateTemp ให้สิทธิ์ 0600
}

func (a *App) key() string {
	if k := unseal(a.load().Key); k != "" {
		return k
	}
	return os.Getenv("OPENROUTER_API_KEY")
}

// seal และ unseal ใช้กับค่าลับในไฟล์ตั้งค่า
func seal(s string) (string, error) {
	if s = strings.TrimSpace(s); s == "" {
		return "", nil
	}
	b, err := protect([]byte(s))
	return base64.StdEncoding.EncodeToString(b), err
}

func unseal(s string) string {
	if b, err := base64.StdEncoding.DecodeString(s); err == nil && len(b) > 0 {
		if p, err := unprotect(b); err == nil {
			return string(p)
		}
	}
	return ""
}

func (a *App) aiRoute(p string, r *http.Request) (any, error) {
	switch p {
	case "ai":
		s := a.load()
		if r.Method == http.MethodPost {
			var in struct {
				settings
				NewKey *string `json:"newKey"`
			}
			in.settings = s
			if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&in); err != nil {
				return nil, err
			}
			k, kb, at := s.Key, s.KB, s.Backup
			s, d := in.settings, defaults()
			s.Key, s.KB, s.Backup = k, kb, at
			for _, v := range []struct{ to, or *string }{{&s.Draft, &d.Draft}, {&s.Edit, &d.Edit}, {&s.Voice, &d.Voice}, {&s.Hear, &d.Hear}, {&s.Image, &d.Image}, {&s.Talk, &d.Talk}, {&s.Name, &d.Name}, {&s.Scope, &d.Scope}} {
				if *v.to = strings.TrimSpace(*v.to); *v.to == "" {
					*v.to = *v.or
				}
			}
			s.Cap, s.Rate = min(max(s.Cap, 0), 100000), min(max(s.Rate, 1), 1000)
			s.MonthCap = min(max(s.MonthCap, 0), 1e6)
			if s.Lang != "en" {
				s.Lang = "th"
			}
			if in.NewKey != nil {
				var err error
				if s.Key, err = seal(*in.NewKey); err != nil {
					return nil, err
				}
			}
			if err := a.store(s); err != nil {
				return nil, err
			}
			english.Store(s.Lang == "en")
		}
		return a.aiInfo(), nil
	case "ai/spent":
		ctx, done := context.WithTimeout(context.Background(), 20*time.Second)
		defer done()
		cost, exact := a.spent(ctx, r.URL.Query().Get("id"))
		return obj{"cost": cost, "exact": exact}, nil
	case "ai/stop":
		a.ai.mu.Lock()
		defer a.ai.mu.Unlock()
		if a.ai.stop != nil {
			a.ai.stop()
		}
		return obj{}, nil
	case "ai/chat":
		return a.chat(r.Body)
	case "ai/voice":
		return a.voice(r.Body)
	case "ai/image":
		return a.image(r.Body)
	case "ai/talk":
		return a.talk(r.Body)
	case "ai/hear":
		return a.hear(r.Body, r.URL.Query().Get("lang"))
	}
	return nil, bad("ไม่รู้จักคำสั่ง %s", p)
}

// aiInfo คือค่าตั้งที่หน้าจอเห็นได้ คีย์และรหัสใน kb ไม่อยู่ในนี้
func (a *App) aiInfo() obj {
	s := a.load()
	kb := ""
	if c, err := parseKB(unseal(s.KB)); err == nil {
		kb = c.String()
	}
	s.Key, s.KB = "", ""
	return obj{"has": a.key() != "", "set": s, "kb": kb}
}

func (a *App) call(ctx context.Context, path string, body any) (*http.Response, error) {
	return a.send(ctx, path, body, nil)
}

func (a *App) send(ctx context.Context, path string, body any, head http.Header) (*http.Response, error) {
	k := a.key()
	if k == "" {
		return nil, bad("ยังไม่ได้ใส่คีย์ AI")
	}
	var rd io.Reader
	method := http.MethodGet
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		rd, method = bytes.NewReader(b), http.MethodPost
	}
	q, err := http.NewRequestWithContext(ctx, method, a.ai.base+path, rd)
	if err != nil {
		return nil, err
	}
	q.Header.Set("Authorization", "Bearer "+k)
	q.Header.Set("Content-Type", "application/json")
	q.Header.Set("X-Title", "Admovio")
	for k, v := range head {
		q.Header[k] = v
	}
	r, err := http.DefaultClient.Do(q)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return nil, errStop
		}
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, errSlow
		}
		return nil, bad("ต่อกับ OpenRouter ไม่ได้ ตรวจอินเทอร์เน็ตแล้วลองอีกครั้ง")
	}
	if r.StatusCode/100 == 2 { // งานวิดีโอตอบ 202
		return r, nil
	}
	defer r.Body.Close()
	var e struct {
		Error struct {
			Message  string
			Metadata struct{ Raw any }
		}
	}
	json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&e)
	if raw := fmt.Sprint(e.Error.Message, e.Error.Metadata.Raw); r.StatusCode == 400 && (strings.Contains(raw, "grammar") || strings.Contains(raw, "schema")) {
		return nil, errShape
	}
	return nil, httpErr(r.StatusCode, e.Error.Message)
}

func httpErr(code int, msg string) error {
	switch code {
	case 401:
		return bad("คีย์ AI ใช้ไม่ได้ ตรวจในหน้าตั้งค่า")
	case 402:
		if l := strings.ToLower(msg); strings.Contains(l, "in-flight") || strings.Contains(l, "in flight") {
			return bad("OpenRouter กันเงินไว้ให้งานที่ยังทำอยู่ รอให้งานนั้นเสร็จแล้วลองอีกครั้ง")
		}
		return bad("เงินใน OpenRouter ไม่พอ เติมเงินก่อน")
	case 429:
		return bad("เรียก AI ถี่เกินไป รอสักครู่แล้วลองอีกครั้ง")
	}
	if len([]rune(msg)) > 160 {
		msg = string([]rune(msg)[:160])
	}
	return bad("AI ตอบว่าทำไม่ได้ (%d) %s", code, msg)
}

// begin เริ่มงาน AI ใหม่ และจำวิธียกเลิกไว้ให้ปุ่มยกเลิก
func (a *App) begin(d time.Duration) (context.Context, context.CancelFunc) {
	ctx, c := context.WithTimeout(context.Background(), d)
	a.ai.mu.Lock()
	a.ai.stop = c
	a.ai.mu.Unlock()
	return ctx, c
}

func (a *App) chat(body io.Reader) (any, error) {
	var in struct {
		Kind   string
		System string
		User   any
		Schema any
		Max    int
		Exact  bool // ใช้โมเดลที่ตั้งไว้เท่านั้น ไม่ให้โมเดลอื่นทำแทน ใช้ตอนทดสอบโมเดล
	}
	if err := json.NewDecoder(io.LimitReader(body, 32<<20)).Decode(&in); err != nil {
		return nil, err
	}
	s := a.load()
	model, limit := s.Edit, min(max(in.Max, 500), 16000)
	if in.Kind == "draft" || in.Kind == "draw" {
		model = s.Draft
	} else {
		// โมเดลแก้คิดก่อนตอบ และโทเค็นที่ใช้คิดนับรวมในเพดาน งานสั้นยังใช้คิดได้หลายพัน
		limit += 8000
	}
	ctx, done := a.begin(chatWait)
	defer done()
	req := obj{
		"model": model, "max_tokens": limit,
		"messages":        []obj{{"role": "system", "content": in.System}, {"role": "user", "content": in.User}},
		"response_format": obj{"type": "json_schema", "json_schema": obj{"name": "plan", "strict": true, "schema": in.Schema}},
		"provider":        obj{"require_parameters": true},
		"usage":           obj{"include": true},
	}
	r, err := a.call(ctx, "/chat/completions", req)
	if err == errShape && model != s.Draft && !in.Exact {
		// โมเดลแก้รับแบบคำตอบนี้ไม่ได้ ให้โมเดลร่างทำแทน ดีกว่าให้ผู้ใช้แก้คลิปไม่ได้
		model = s.Draft
		req["model"] = model
		r, err = a.call(ctx, "/chat/completions", req)
	}
	if err == errStop || err == errSlow {
		return lost(ctx, err, ""), nil
	}
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()
	var out struct {
		Choices []struct {
			FinishReason string `json:"finish_reason"`
			Message      struct{ Content string }
			Error        *struct{ Message string }
		}
		Usage struct{ Cost float64 }
		Error *struct {
			Code    int
			Message string
		}
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 8<<20)).Decode(&out); err != nil {
		return lost(ctx, bad("คำตอบจาก AI ไม่สมบูรณ์ ลองอีกครั้ง"), r.Header.Get("X-Generation-Id")), nil
	}
	if out.Error != nil {
		return nil, httpErr(out.Error.Code, out.Error.Message)
	}
	// มีค่าใช้จ่ายแล้ว ส่งกลับไปให้นับแม้คำตอบใช้ไม่ได้
	res := obj{"cost": out.Usage.Cost, "model": model, "text": ""}
	if len(out.Choices) == 0 {
		res["bad"] = tr("AI ไม่ได้ตอบอะไรกลับมา ลองอีกครั้ง")
		return res, nil
	}
	c := out.Choices[0]
	switch {
	case c.Error != nil:
		res["bad"] = httpErr(0, c.Error.Message).Error()
	case c.FinishReason == "length":
		res["bad"] = tr("คำตอบยาวเกินไป ลองลดรายละเอียดแล้วสั่งใหม่")
	case c.FinishReason == "content_filter":
		res["bad"] = tr("AI ปฏิเสธคำขอนี้ ลองเปลี่ยนคำ")
	default:
		res["text"] = c.Message.Content
	}
	return res, nil
}

// voice สร้างเสียงพากย์หนึ่งฉาก บทกับเสียงเดิมใช้ไฟล์เดิม ไม่เสียเงินซ้ำ
func (a *App) voice(body io.Reader) (any, error) {
	// Name คือเสียงประจำแบรนด์ ว่างไว้ใช้เสียงในตั้งค่า Take คือครั้งที่พากย์ซ้ำ ได้เสียงใหม่แม้บทเดิม
	var in struct {
		Text, Lang, Name string
		Take             int
	}
	if err := json.NewDecoder(io.LimitReader(body, 1<<16)).Decode(&in); err != nil {
		return nil, err
	}
	in.Text = strings.TrimSpace(in.Text)
	if in.Text == "" || len([]rune(in.Text)) > 2000 { // คำอ่านที่ผู้ใช้ตั้งไว้ทำให้ยาวกว่าบทบนจอได้
		return nil, bad("บทพากย์ว่างหรือยาวเกินไป")
	}
	s := a.load()
	if s.Tone == toneTH && in.Lang == "en" {
		s.Tone = toneEN
	}
	if in.Name = clipText(strings.TrimSpace(in.Name), 60); in.Name != "" {
		s.Name = in.Name
	}
	key := []string{s.Voice, s.Name, s.Tone, in.Text}
	if in.Take > 0 {
		key = append(key, strconv.Itoa(in.Take))
	}
	h := sha256.Sum256([]byte(strings.Join(key, "\x00")))
	id := "v" + hex.EncodeToString(h[:12])
	f := a.dir("assets", id+".snd")
	if b, err := os.ReadFile(f); err == nil && len(b) > 44 {
		// ก่อนหน้านี้ MP3 ถูกเก็บไว้ใต้หัว WAV เล่นแล้วเป็นเสียงซ่า เอาหัวออกแล้วใช้ต่อได้ ไม่ต้องจ่ายซ้ำ
		if bytes.HasPrefix(b, []byte("RIFF")) && packed("", b[44:]) {
			b = b[44:]
			if err := writeFrom(f, bytes.NewReader(b)); err != nil {
				return nil, err
			}
		}
		now := time.Now()
		os.Chtimes(f, now, now)
		return obj{"id": id, "dur": wavDur(b), "cost": 0, "same": true}, nil
	}
	ctx, done := a.begin(voiceWait)
	defer done()
	r, err := a.call(ctx, "/audio/speech", obj{"model": s.Voice, "input": in.Text, "voice": s.Name, "instructions": s.Tone, "response_format": "pcm"})
	if err == errStop || err == errSlow {
		return lost(ctx, err, ""), nil
	}
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()
	ct, par, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	pcm, err := io.ReadAll(io.LimitReader(r.Body, 64<<20))
	if err != nil {
		return lost(ctx, bad("รับเสียงมาไม่ครบ ลองอีกครั้ง"), r.Header.Get("X-Generation-Id")), nil
	}
	if strings.Contains(ct, "json") || len(pcm) < 2000 {
		return lost(ctx, bad("AI ไม่ได้ส่งเสียงกลับมา ลองอีกครั้ง"), r.Header.Get("X-Generation-Id")), nil
	}
	rate, ch := 24000, 1 // ค่าของ Gemini TTS
	if v, err := strconv.Atoi(par["rate"]); err == nil && v >= 8000 && v <= 192000 {
		rate = v
	}
	if v, err := strconv.Atoi(par["channels"]); err == nil && (v == 1 || v == 2) {
		ch = v
	}
	if !bytes.HasPrefix(pcm, []byte("RIFF")) && !packed(ct, pcm) {
		pcm = wav(pcm, rate, ch)
	}
	if err := writeFrom(f, bytes.NewReader(pcm)); err != nil {
		return nil, err
	}
	dur := wavDur(pcm)
	cost, exact := a.spent(ctx, r.Header.Get("X-Generation-Id"))
	if !exact {
		sec := dur
		if sec == 0 {
			sec = float64(len([]rune(in.Text))) / 13 // ยังไม่รู้ความยาว ประมาณจากบท
		}
		cost = sec * 25 * 18e-6 // 25 โทเค็นต่อวินาที ราคาปี 2027
	}
	return obj{"id": id, "dur": dur, "cost": cost, "exact": exact, "gen": r.Header.Get("X-Generation-Id")}, nil
}

const (
	imageWait = 3 * time.Minute
	imageCost = .045 // ใช้เมื่อไม่รู้ยอดจริง ภาพ 1K หนึ่งภาพ ราคา 1 ม.ค. 2027
)

// image วาดภาพหนึ่งภาพ เก็บเป็นไฟล์ภาพของงาน ผู้ให้บริการไม่คิดเงินเมื่อวาดไม่เสร็จ จึงไม่ต้องนับคำขอที่ยกเลิก
func (a *App) image(body io.Reader) (any, error) {
	var in struct{ Prompt, Ratio string }
	if err := json.NewDecoder(io.LimitReader(body, 1<<16)).Decode(&in); err != nil {
		return nil, err
	}
	if in.Prompt = strings.TrimSpace(in.Prompt); in.Prompt == "" || !slices.Contains([]string{"16:9", "9:16", "4:5", "1:1"}, in.Ratio) {
		return nil, bad("บอกก่อนว่าอยากได้ภาพอะไร")
	}
	ctx, done := a.begin(imageWait)
	defer done()
	r, err := a.call(ctx, "/images", obj{"model": a.load().Image, "prompt": in.Prompt, "aspect_ratio": in.Ratio})
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()
	var out struct {
		Data []struct {
			B64 []byte `json:"b64_json"`
		}
		Usage struct{ Cost float64 }
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 64<<20)).Decode(&out); err != nil {
		return nil, bad("AI ไม่ได้ส่งภาพกลับมา ลองอีกครั้ง")
	}
	gen := r.Header.Get("X-Generation-Id")
	cost, exact := out.Usage.Cost, out.Usage.Cost > 0
	if !exact {
		if cost, exact = a.spent(ctx, gen); !exact {
			cost = imageCost
		}
	}
	res := obj{"cost": cost, "exact": exact, "gen": gen}
	if len(out.Data) == 0 || !slices.Contains([]string{"image/png", "image/jpeg", "image/webp"}, http.DetectContentType(out.Data[0].B64)) {
		res["bad"] = tr("AI ไม่ได้ส่งภาพกลับมา ลองอีกครั้ง")
		return res, nil
	}
	h := sha256.Sum256(out.Data[0].B64)
	id := "g" + hex.EncodeToString(h[:12])
	res["id"] = id
	return res, writeFrom(a.dir("assets", id+".img"), bytes.NewReader(out.Data[0].B64))
}

const maxHear = 4 << 20 // WAV 16 kHz ช่องเดียว 30 วินาทีไม่ถึง 1 MB

// heard คือผลถอดเสียง Words เป็นชิ้นข้อความเรียงตามเวลา ภาษาไทยได้มาเป็นกลุ่มตัวอักษร ไม่ใช่คำ หน้าจอตัดคำเอง
type heard struct {
	Text  string  `json:"text"`
	Words []piece `json:"words"`
}

type piece struct {
	T string  `json:"t"`
	A float64 `json:"a"`
	B float64 `json:"b"`
}

// hear ถอดเสียงพูดในคลิปเป็นข้อความพร้อมเวลา เสียงเดิมที่เคยถอดแล้วใช้ผลเดิม ไม่เสียเงินซ้ำ
func (a *App) hear(body io.Reader, lang string) (any, error) {
	b, err := io.ReadAll(io.LimitReader(body, maxHear+1))
	if err != nil {
		return nil, err
	}
	dur := wavDur(b)
	if dur <= 0 || len(b) > maxHear {
		return nil, bad("อ่านไฟล์เสียงนี้ไม่ได้")
	}
	if lang != "en" {
		lang = "th"
	}
	model := a.load().Hear
	h := sha256.Sum256(append([]byte(model+"\x00"+lang+"\x00"), b...))
	f := a.dir("assets", "h"+hex.EncodeToString(h[:12])+".json") // ไม่มีงานไหนอ้างถึง tidy จึงลบเมื่อเกิน 7 วัน
	var old heard
	if b, err := os.ReadFile(f); err == nil && json.Unmarshal(b, &old) == nil {
		return obj{"text": old.Text, "words": old.Words, "cost": 0, "same": true}, nil
	}
	ctx, done := a.begin(voiceWait)
	defer done()
	r, err := a.call(ctx, "/audio/transcriptions", obj{
		"model": model, "language": lang, "response_format": "verbose_json", "timestamp_granularities": []string{"word"},
		"input_audio": obj{"data": base64.StdEncoding.EncodeToString(b), "format": "wav"},
	})
	if err == errStop || err == errSlow {
		return lost(ctx, err, ""), nil
	}
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()
	gen := r.Header.Get("X-Generation-Id")
	type part struct {
		Word, Text string
		Start, End float64
	}
	var out struct {
		Text            string
		Words, Segments []part
		Usage           struct{ Cost *float64 }
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 8<<20)).Decode(&out); err != nil {
		return lost(ctx, bad("คำตอบจาก AI ไม่สมบูรณ์ ลองอีกครั้ง"), gen), nil
	}
	res := heard{Text: strings.TrimSpace(out.Text), Words: []piece{}}
	if len(out.Words) == 0 {
		out.Words = out.Segments // บางโมเดลบอกเวลาเป็นประโยค
	}
	if len(out.Words) == 0 && res.Text != "" {
		out.Words = []part{{Text: res.Text, End: dur}}
	}
	for _, w := range out.Words {
		t := w.Word
		if t == "" {
			t = w.Text
		}
		if strings.TrimSpace(t) == "" || w.Start >= dur || w.End < w.Start {
			continue
		}
		res.Words = append(res.Words, piece{t, max(0, w.Start), min(w.End, dur)})
	}
	if j, err := json.Marshal(res); err == nil {
		writeFrom(f, bytes.NewReader(j))
	}
	cost, exact := 0.0, out.Usage.Cost != nil
	if exact {
		cost = *out.Usage.Cost
	} else if cost, exact = a.spent(ctx, gen); !exact {
		cost = dur / 18000 // 0.2 ดอลลาร์ต่อชั่วโมง ราคาปี 2027
	}
	return obj{"text": res.Text, "words": res.Words, "cost": cost, "exact": exact, "gen": gen}, nil
}

// spent ถามค่าใช้จ่ายจริงของเสียง เพราะคำตอบเป็นเสียงล้วน ไม่มีราคามาด้วย
func (a *App) spent(ctx context.Context, id string) (float64, bool) {
	if id == "" {
		return 0, false
	}
	for range 3 {
		select {
		case <-ctx.Done():
			return 0, false
		case <-time.After(400 * time.Millisecond):
		}
		r, err := a.call(ctx, "/generation?id="+url.QueryEscape(id), nil)
		if err != nil {
			continue
		}
		var o struct {
			Data struct {
				Cost *float64 `json:"total_cost"`
			}
		}
		err = json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&o)
		r.Body.Close()
		if err == nil && o.Data.Cost != nil {
			return *o.Data.Cost, true
		}
	}
	return 0, false
}

// packed บอกว่าเป็นไฟล์เสียงที่มีรูปแบบของตัวเอง เช่น MP3 บางโมเดลส่งมาแม้ขอ pcm
func packed(ct string, b []byte) bool {
	switch ct {
	case "audio/mpeg", "audio/mp3", "audio/ogg", "audio/opus", "audio/aac", "audio/flac", "audio/mp4", "audio/webm":
		return true
	}
	switch http.DetectContentType(b) {
	case "audio/mpeg", "application/ogg", "video/mp4", "video/webm":
		return true
	}
	return bytes.HasPrefix(b, []byte("fLaC"))
}

// wavDur คืนความยาวเป็นวินาที ไฟล์ชนิดอื่นคืน 0 ให้หน้าจอถอดรหัสแล้ววัดเอง
func wavDur(b []byte) float64 {
	if len(b) <= 44 || !bytes.HasPrefix(b, []byte("RIFF")) {
		return 0
	}
	return float64(len(b)-44) / float64(max(1, binary.LittleEndian.Uint32(b[28:])))
}

func wav(pcm []byte, rate, ch int) []byte {
	b := make([]byte, 44, 44+len(pcm))
	copy(b, "RIFF")
	binary.LittleEndian.PutUint32(b[4:], uint32(36+len(pcm)))
	copy(b[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(b[16:], 16)
	binary.LittleEndian.PutUint16(b[20:], 1)
	binary.LittleEndian.PutUint16(b[22:], uint16(ch))
	binary.LittleEndian.PutUint32(b[24:], uint32(rate))
	binary.LittleEndian.PutUint32(b[28:], uint32(rate*ch*2))
	binary.LittleEndian.PutUint16(b[32:], uint16(ch*2))
	binary.LittleEndian.PutUint16(b[34:], 16)
	copy(b[36:], "data")
	binary.LittleEndian.PutUint32(b[40:], uint32(len(pcm)))
	return append(b, pcm...)
}
