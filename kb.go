package main

import (
	"bufio"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
)

// ต่อกับ kb ของผู้ใช้ผ่าน MCP แบบ stdio เพื่อเก็บสิ่งที่ AI เรียนรู้ และค้นกลับมาใช้ในคลิปต่อไป
// อ่านและเขียนเฉพาะหมวดที่ตั้งไว้ เพราะสิ่งที่ค้นได้ถูกส่งต่อให้ AI ความรู้ของงานอื่นใน kb จึงไม่หลุดออกไป
type kbConf struct {
	Command string            `json:"command"`
	Args    []string          `json:"args"`
	Env     map[string]string `json:"env"`
}

func (c kbConf) String() string { return strings.Join(append([]string{c.Command}, c.Args...), " ") }

// parseKB รับข้อความตั้งค่า MCP แบบที่โปรแกรมอื่นใช้ หรือคำสั่งบรรทัดเดียว
func parseKB(s string) (kbConf, error) {
	var c kbConf
	wrong := bad("ตั้งค่า kb ไม่ถูกต้อง วางข้อความตั้งค่า MCP หรือคำสั่งที่ใช้เปิดเซิร์ฟเวอร์")
	if s = strings.TrimSpace(s); !strings.HasPrefix(s, "{") {
		f := strings.Fields(s)
		if len(f) == 0 {
			return c, wrong
		}
		return kbConf{Command: f[0], Args: f[1:]}, nil
	}
	raw := json.RawMessage(s)
	for range 3 {
		if json.Unmarshal(raw, &c) == nil && c.Command != "" {
			return c, nil
		}
		// {"mcpServers":{"kb":{...}}} หรือ {"kb":{...}} มีได้ตัวเดียว
		var m map[string]json.RawMessage
		if json.Unmarshal(raw, &m) != nil {
			return c, wrong
		}
		if v, ok := m["mcpServers"]; ok {
			raw = v
			continue
		}
		if len(m) != 1 {
			return c, wrong
		}
		for _, v := range m {
			raw = v
		}
	}
	return c, wrong
}

var kbWait = 15 * time.Second

type kbClient struct {
	mu    sync.Mutex
	conf  string
	cmd   *exec.Cmd
	in    io.WriteCloser
	lines chan []byte
	id    int
	tools []string
}

func (k *kbClient) close() {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.stop()
}

// stop ปิด stdin ให้เซิร์ฟเวอร์จบเอง ไม่จบในสองวินาทีจึงบังคับ
func (k *kbClient) stop() {
	if k.cmd == nil {
		return
	}
	c, lines := k.cmd, k.lines
	k.in.Close()
	t := time.AfterFunc(2*time.Second, func() { c.Process.Kill() })
	go func() {
		for range lines {
		}
		c.Wait()
		t.Stop()
	}()
	k.cmd = nil
}

func (k *kbClient) rpc(method string, params any) (json.RawMessage, error) {
	k.id++
	b, _ := json.Marshal(obj{"jsonrpc": "2.0", "id": k.id, "method": method, "params": params})
	gone := bad("kb ไม่ตอบ ตรวจว่าเซิร์ฟเวอร์เปิดได้")
	if _, err := k.in.Write(append(b, '\n')); err != nil {
		return nil, gone
	}
	t := time.NewTimer(kbWait)
	defer t.Stop()
	for {
		select {
		case <-t.C:
			return nil, gone
		case l, ok := <-k.lines:
			if !ok {
				return nil, gone
			}
			var m struct {
				ID     json.RawMessage
				Method string
				Result json.RawMessage
				Error  *struct{ Message string }
			}
			if json.Unmarshal(l, &m) != nil || m.Method != "" || string(m.ID) != string(mustJSON(k.id)) {
				continue // ข้อความแจ้งเตือน หรือบรรทัดที่ไม่ใช่คำตอบของเรา
			}
			if m.Error != nil {
				return nil, bad("kb ตอบว่าทำไม่ได้ %s", clipText(m.Error.Message, 160))
			}
			return m.Result, nil
		}
	}
}

func mustJSON(v any) []byte { b, _ := json.Marshal(v); return b }

func clipText(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}

func (k *kbClient) start(conf string) error {
	if k.cmd != nil && k.conf == conf {
		return nil
	}
	k.stop()
	c, err := parseKB(conf)
	if err != nil {
		return err
	}
	cmd := exec.Command(c.Command, c.Args...)
	cmd.Env = os.Environ()
	for n, v := range c.Env {
		cmd.Env = append(cmd.Env, n+"="+v)
	}
	quiet(cmd)
	in, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return bad("เปิดเซิร์ฟเวอร์ kb ไม่ได้ %s", clipText(err.Error(), 160))
	}
	lines := make(chan []byte, 16)
	go func() {
		defer close(lines)
		sc := bufio.NewScanner(out)
		sc.Buffer(nil, 16<<20)
		for sc.Scan() {
			lines <- slices.Clone(sc.Bytes())
		}
	}()
	k.cmd, k.in, k.lines, k.conf = cmd, in, lines, conf
	if _, err = k.rpc("initialize", obj{"protocolVersion": "2025-06-18", "capabilities": obj{}, "clientInfo": obj{"name": "admovio", "version": version}}); err == nil {
		k.in.Write([]byte(`{"jsonrpc":"2.0","method":"notifications/initialized"}` + "\n"))
		var r json.RawMessage
		if r, err = k.rpc("tools/list", obj{}); err == nil {
			var l struct{ Tools []struct{ Name string } }
			json.Unmarshal(r, &l)
			k.tools = nil
			for _, t := range l.Tools {
				k.tools = append(k.tools, t.Name)
			}
			if !slices.Contains(k.tools, "knowledge_add") || !slices.Contains(k.tools, "knowledge_search") {
				err = bad("เซิร์ฟเวอร์นี้ไม่มีเครื่องมือ knowledge_add และ knowledge_search")
			}
		}
	}
	if err != nil {
		k.stop()
	}
	return err
}

// call เรียกเครื่องมือหนึ่งครั้ง ข้อผิดพลาดของการเชื่อมต่อทำให้เปิดเซิร์ฟเวอร์ใหม่ในครั้งถัดไป
func (k *kbClient) call(conf, tool string, args obj) (string, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if err := k.start(conf); err != nil {
		return "", err
	}
	r, err := k.rpc("tools/call", obj{"name": tool, "arguments": args})
	if err != nil {
		k.stop()
		return "", err
	}
	var o struct {
		IsError bool
		Content []struct{ Type, Text string }
	}
	json.Unmarshal(r, &o)
	var s []string
	for _, c := range o.Content {
		if c.Type == "text" {
			s = append(s, c.Text)
		}
	}
	t := strings.Join(s, "\n")
	if o.IsError {
		return "", bad("kb ตอบว่าทำไม่ได้ %s", clipText(t, 160))
	}
	return t, nil
}

var kbID = regexp.MustCompile(`ID:?\s*(\d+)`)

func (a *App) kbRoute(p string, r *http.Request) (any, error) {
	s := a.load()
	var in struct {
		Conf, Scope, Title, Text string
		ID                       int
		Find                     []string
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&in); err != nil {
		return nil, err
	}
	if p == "kb/set" {
		if in.Conf = strings.TrimSpace(in.Conf); in.Conf == "" && in.Scope != "" {
			in.Conf = unseal(s.KB) // เปลี่ยนแค่หมวด
		}
		if in.Conf != "" {
			a.kb.mu.Lock()
			err := a.kb.start(in.Conf)
			a.kb.mu.Unlock()
			if err != nil {
				return nil, err
			}
		} else {
			a.kb.close()
		}
		var err error
		if s.KB, err = seal(in.Conf); err != nil {
			return nil, err
		}
		if s.Scope = strings.TrimSpace(in.Scope); s.Scope == "" {
			s.Scope = defaults().Scope
		}
		if err := a.store(s); err != nil {
			return nil, err
		}
		return a.aiInfo(), nil
	}
	conf := unseal(s.KB)
	if conf == "" {
		return nil, bad("ยังไม่ได้เชื่อมต่อ kb")
	}
	switch p {
	case "kb/add":
		args := obj{"title": clipText(in.Title, 180), "content": in.Text}
		tool := "knowledge_update"
		if in.ID == 0 || !a.kb.has(conf, tool) {
			tool = "knowledge_add"
			for k, v := range (obj{"scope_type": "project", "scope_name": s.Scope, "area": "clips", "kind": "reference", "source_type": "user_note", "tags": "admovio"}) {
				args[k] = v
			}
		} else {
			args["id"] = in.ID
		}
		t, err := a.kb.call(conf, tool, args)
		if err != nil {
			return nil, err
		}
		if strings.HasPrefix(t, "❌") {
			if in.ID == 0 {
				return nil, bad("kb ตอบว่าทำไม่ได้ %s", clipText(t, 160))
			}
			return obj{"id": 0}, nil // ความรู้เดิมถูกลบใน kb แล้ว หน้าจอจะเพิ่มใหม่
		}
		id := in.ID
		if m := kbID.FindStringSubmatch(t); m != nil && id == 0 {
			json.Unmarshal([]byte(m[1]), &id)
		}
		return obj{"id": id}, nil
	case "kb/drop":
		// ลืมแล้วต้องค้นไม่เจออีก แต่ยังกู้คืนใน kb ได้
		if in.ID == 0 || !a.kb.has(conf, "knowledge_deprecate") {
			return obj{}, nil
		}
		_, err := a.kb.call(conf, "knowledge_deprecate", obj{"id": in.ID})
		return obj{}, err
	case "kb/find":
		var out []string
		seen, n := map[string]bool{}, 0
		for _, q := range in.Find {
			if q = strings.Join(strings.Fields(kbWord.ReplaceAllString(q, " ")), " "); q == "" {
				continue
			}
			t, err := a.kb.call(conf, "knowledge_search", obj{"query": q, "scope_type": "project", "scope_name": s.Scope, "limit": 4})
			if err != nil {
				return nil, err
			}
			for _, x := range kbNotes(t) {
				if !seen[x] && n < 3000 {
					seen[x] = true
					x = clipText(x, 900)
					out, n = append(out, x), n+len([]rune(x))
				}
			}
		}
		return obj{"list": out}, nil
	}
	return nil, bad("ไม่รู้จักคำสั่ง %s", p)
}

func (k *kbClient) has(conf, tool string) bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.start(conf) == nil && slices.Contains(k.tools, tool)
}

// เครื่องหมายที่มีความหมายพิเศษในการค้นของ kb
var kbWord = regexp.MustCompile(`[+\-<>()~*"@%]+`)

// kbNotes แยกผลค้นเป็นรายการ เหลือหัวข้อกับเนื้อหา ตัดบรรทัดข้อมูลกำกับออก
func kbNotes(t string) []string {
	var out []string
	var cur []string
	add := func() {
		s := strings.TrimSpace(strings.Join(cur, "\n"))
		// ความรู้สั้น ๆ มีหัวข้อกับเนื้อหาเดียวกัน ไม่ต้องส่งซ้ำ
		if t, x, ok := strings.Cut(s, "\n"); ok && strings.TrimSpace(x) == strings.TrimSpace(t) {
			s = t
		}
		if s != "" {
			out = append(out, s)
		}
		cur = nil
	}
	for l := range strings.SplitSeq(t, "\n") {
		switch {
		case strings.HasPrefix(l, "═"):
			add()
		case strings.HasPrefix(l, "📄"):
			if _, x, ok := strings.Cut(l, "] "); ok {
				cur = append(cur, x)
			}
		case strings.HasPrefix(l, "🔍"), strings.HasPrefix(l, "🧭"), strings.HasPrefix(l, "📌"), strings.HasPrefix(l, "🏷"), strings.HasPrefix(l, "🔗"):
		default:
			cur = append(cur, l)
		}
	}
	add()
	return out
}
