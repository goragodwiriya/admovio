package main

import (
	"bytes"
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// ข้อความไทยทุกข้อความในโค้ด Go ต้องมีคำอังกฤษ และคำที่เลิกใช้แล้วต้องไม่ค้างอยู่
func TestGoTextHasEnglish(t *testing.T) {
	thai, verb := regexp.MustCompile(`[\x{0E00}-\x{0E7F}]`), regexp.MustCompile(`%[a-z]`)
	files, _ := filepath.Glob("*.go") // รวมไฟล์ของ Windows ด้วย ไม่ว่าเทสต์รันที่ไหน
	used := map[string]bool{}
	for _, f := range files {
		if f == "lang.go" || strings.HasSuffix(f, "_test.go") {
			continue
		}
		set := token.NewFileSet()
		p, err := parser.ParseFile(set, f, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(p, func(n ast.Node) bool {
			if l, ok := n.(*ast.BasicLit); ok && l.Kind == token.STRING {
				if s, _ := strconv.Unquote(l.Value); thai.MatchString(s) {
					if used[s] = true; en[s] == "" {
						t.Errorf("%s ไม่มีคำอังกฤษใน lang.go: %s", set.Position(l.Pos()), s)
					}
				}
			}
			return true
		})
	}
	for k, v := range en {
		if !used[k] {
			t.Errorf("ไม่มีที่ใช้แล้ว: %s", k)
		}
		if thai.MatchString(v) || !slices.Equal(verb.FindAllString(k, -1), verb.FindAllString(v, -1)) {
			t.Errorf("คำอังกฤษของ %q ไม่ถูกต้อง: %q", k, v)
		}
	}
	// หน้าตั้งค่าแสดงน้ำเสียงตั้งต้นจาก lang.js ต้องตรงกับที่ส่งให้ AI
	if b, err := os.ReadFile("ui/lang.js"); err != nil || !bytes.Contains(b, []byte("'"+toneTH+"':'"+toneEN+"'")) {
		t.Error("น้ำเสียงตั้งต้นใน ui/lang.js ไม่ตรงกับ lang.go", err)
	}
}

// เปลี่ยนภาษาแล้วข้อผิดพลาดเปลี่ยนตาม จำไว้ถึงครั้งหน้า และไม่หายเมื่อบันทึกการตั้งค่าอื่น
func TestLanguageSetting(t *testing.T) {
	t.Cleanup(func() { english.Store(false) })
	a := testApp(t)
	lang := func(body string) string {
		code, b := call(a, "POST", "ai", []byte(body))
		var r struct{ Set settings }
		if err := json.Unmarshal(b, &r); code != 200 || err != nil {
			t.Fatalf("%d %s", code, b)
		}
		return r.Set.Lang
	}
	missing := func() string { _, b := call(a, "GET", "asset/none.img", nil); return string(b) }
	if missing() != "ไม่พบไฟล์ภาพ" || a.load().Lang != "th" {
		t.Fatal("ค่าเริ่มต้นต้องเป็นไทย", missing())
	}
	if lang(`{"lang":"en"}`) != "en" || missing() != "The picture file was not found" || errSlow.Error() != "AI took too long to answer. Try again" {
		t.Fatal("ต้องเป็นอังกฤษ", missing(), errSlow)
	}
	if _, b := call(a, "GET", "x/none", nil); string(b) != "Unknown command x/none" {
		t.Fatalf("%s", b)
	}
	if lang(`{"cap":5}`) != "en" {
		t.Fatal("บันทึกการตั้งค่าอื่นแล้วภาษาหาย")
	}
	english.Store(false)
	if _, err := newApp(); err != nil || missing() != "The picture file was not found" {
		t.Fatal("เปิดโปรแกรมใหม่แล้วภาษาไม่ตรง", err, missing())
	}
	if lang(`{"lang":"xx"}`) != "th" || missing() != "ไม่พบไฟล์ภาพ" {
		t.Fatal("ภาษาที่ไม่รู้จักต้องกลับเป็นไทย")
	}
}

// น้ำเสียงตั้งต้นเลือกตามภาษาในคลิป แต่น้ำเสียงที่ผู้ใช้เขียนเองต้องไม่ถูกแทน
func TestVoiceTone(t *testing.T) {
	a := testApp(t)
	t.Setenv("OPENROUTER_API_KEY", "x")
	var got string
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Instructions string }
		if r.Method == http.MethodPost {
			json.NewDecoder(r.Body).Decode(&in)
			got = in.Instructions
		}
		w.Write(make([]byte, 48000))
	}))
	defer s.Close()
	a.ai.base = s.URL
	for i, c := range []struct{ lang, tone, want string }{{"th", toneTH, toneTH}, {"", toneTH, toneTH}, {"en", toneTH, toneEN}, {"en", "กระซิบ", "กระซิบ"}} {
		v := a.load()
		v.Tone = c.tone
		if err := a.store(v); err != nil {
			t.Fatal(err)
		}
		if code, b := call(a, "POST", "ai/voice", []byte(`{"Text":"ทดสอบ `+strconv.Itoa(i)+`","Lang":"`+c.lang+`"}`)); code != 200 || got != c.want {
			t.Errorf("คลิป %q น้ำเสียง %q ส่งไปเป็น %q: %d %s", c.lang, c.tone, got, code, b)
		}
	}
}
