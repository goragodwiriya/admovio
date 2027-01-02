package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// ชิ้นของคลิปยาว: ชื่อหนีออกนอกโฟลเดอร์ไม่ได้ กวาดเฉพาะของเรื่องเดียวกัน เสียงเขียนและอ่านเป็นช่วงได้ และต่อจริงได้ความยาวครบ
func TestLongParts(t *testing.T) {
	a := testApp(t)
	for _, k := range []string{"", "../x", "abc-h-../../etc", "abc-z-0123456789", "abc-h-short", "ABC-h-0123456789"} {
		for _, p := range []string{"long/has?key=", "long/part?key=", "long/join?path=" + filepath.Join(t.TempDir(), "x.mp4") + "&keys="} {
			if code, b := call(a, "GET", p+k, nil); code == 200 {
				t.Errorf("%s%s ผ่าน: %s", p, k, b)
			}
		}
	}
	if err := os.MkdirAll(a.dir("parts"), 0o700); err != nil {
		t.Fatal(err)
	}
	put := func(k string, old time.Duration) {
		if err := os.WriteFile(a.part(k), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		at := time.Now().Add(-old)
		os.Chtimes(a.part(k), at, at)
	}
	one, two, tall, other := "aaaaaa-h-0000000000000001", "aaaaaa-h-0000000000000002", "aaaaaa-v-0000000000000003", "bbbbbb-h-0000000000000004"
	for _, k := range []string{one, two, tall} {
		put(k, 0)
	}
	put(other, 40*24*time.Hour)
	if code, b := call(a, "POST", "long/sweep?id=aaaaaa-h&keep="+one, nil); code != 200 || !exists(a.part(one)) || exists(a.part(two)) || !exists(a.part(tall)) || !exists(a.part(other)) {
		t.Fatal(code, string(b))
	}
	if code, _ := call(a, "POST", "long/sweep?id=..", nil); code == 200 {
		t.Error("กวาดนอกโฟลเดอร์ได้")
	}
	a.sweepParts()
	if exists(a.part(other)) || !exists(a.part(tall)) {
		t.Error("ชิ้นที่เก่าเกินกำหนดต้องหายไปเอง ชิ้นใหม่ต้องอยู่")
	}
	for _, w := range [][2]string{{"0", "abcdefgh"}, {"8", "ijklmnop"}, {"4", "EFGH"}} {
		if code, b := call(a, "POST", "long/pcm?off="+w[0], []byte(w[1])); code != 200 {
			t.Fatal(code, string(b))
		}
	}
	if _, b := call(a, "GET", "long/pcm?off=2&n=8", nil); string(b) != "cdEFGHij" {
		t.Fatalf("%q", b)
	}
	call(a, "POST", "long/end", nil)
	if exists(a.longPCM()) {
		t.Error("ไฟล์เสียงชั่วคราวยังอยู่")
	}
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ไม่มี ffmpeg")
	}
	for i, k := range []string{one, two} {
		c := exec.Command("ffmpeg", "-v", "error", "-y", "-f", "lavfi", "-i", []string{"color=red", "color=blue"}[i]+":s=320x180:r=30:d=1", "-c:v", "libx264", "-bf", "0", a.part(k))
		if b, err := c.CombinedOutput(); err != nil {
			t.Skip(string(b))
		}
	}
	call(a, "POST", "long/pcm?off=0", bytes.Repeat([]byte{0}, 2*48000*4))
	out := filepath.Join(t.TempDir(), "เรื่อง ยาว.mp4")
	if code, b := call(a, "POST", "long/join?keys="+one+","+two+"&path="+strings.ReplaceAll(out, " ", "%20"), nil); code != 200 || !exists(out) {
		t.Fatal(code, string(b))
	}
	b, err := exec.Command("ffprobe", "-v", "error", "-count_frames", "-show_entries", "stream=codec_type,nb_read_frames,duration", "-of", "csv=p=0", out).Output()
	if err != nil || !strings.Contains(string(b), "video,2.000000,60") || !strings.Contains(string(b), "audio,2.0") {
		t.Fatal(string(b), err)
	}
	if es, _ := filepath.Glob(a.dir("parts", ".join-*")); len(es) > 0 {
		t.Error("รายชื่อชิ้นชั่วคราวยังอยู่", es)
	}
}

// เพลงและภาพของคลิปยาวไม่ถูกกวาดทิ้ง และรวมกับข้อมูลสำรองได้
func TestLongList(t *testing.T) {
	a := testApp(t)
	in := []byte(`{"list":[{"id":"lgaaaa","n":"เรื่อง","list":[{"id":"c1","pid":"bbbbbb","t":"หนึ่ง"}],"S":{"music":"snd001","logo":"pic001","bump":{"i":{"art":"art001"}}}}],"assets":{"snd001":{"K":"sound"},"pic001":{"K":"image"},"art001":{"K":"image"}}}`)
	if code, b := call(a, "POST", "longs", in); code != 200 {
		t.Fatal(code, string(b))
	}
	keep := map[string]bool{}
	if !a.kept(keep) || !keep["snd001.snd"] || !keep["pic001.img"] || !keep["art001.img"] {
		t.Fatal(keep)
	}
	out, err := mergeList("longs.json", in, []byte(`{"list":[{"id":"lgaaaa","n":"x"},{"id":"lgbbbb"}]}`), new(int), new(int))
	if err != nil || strings.Count(string(out), `"id":"lg`) != 2 || strings.Contains(string(out), `"n":"x"`) {
		t.Fatal(string(out), err)
	}
}

// ภาพกลางของชุดหลายตอนที่วาดแล้วไม่ถูกกวาดทิ้ง แม้ยังไม่มีตอนไหนใช้
func TestSeriesArt(t *testing.T) {
	a := testApp(t)
	in := []byte(`{"list":[{"id":"seraaa","name":"ชุด","S":{"board":{"parts":[{"id":"web","asset":"art002"},{"id":"db","asset":null}]}},"list":[{"id":"e1","title":"หนึ่ง","pid":""}]}],"assets":{"art002":{"K":"image","svg":true}}}`)
	if code, b := call(a, "POST", "series", in); code != 200 {
		t.Fatal(code, string(b))
	}
	if keep := map[string]bool{}; !a.kept(keep) || !keep["art002.img"] {
		t.Fatal(keep)
	}
}

// คำสั่งต่อคลิปผ่าน MCP ตรวจก่อนเปิดโปรแกรม
func TestMCPJoin(t *testing.T) {
	a, d := testApp(t), t.TempDir()
	p := filepath.ToSlash(filepath.Join(d, "a.admovio"))
	os.WriteFile(filepath.Join(d, "มีแล้ว.mp4"), []byte("x"), 0o600)
	for _, c := range [][2]string{
		{`{"projects":["` + p + `"],"output":"` + filepath.ToSlash(d) + `/x.mp4"}`, "2 to 30"},
		{`{"projects":["` + p + `","/etc/passwd"],"output":"` + filepath.ToSlash(d) + `/x.mp4"}`, ".admovio"},
		{`{"projects":["` + p + `","` + p + `"],"output":"` + filepath.ToSlash(d) + `/x.avi"}`, ".mp4"},
		{`{"projects":["` + p + `","` + p + `"],"output":"` + filepath.ToSlash(d) + `/มีแล้ว.mp4"}`, "exists"},
	} {
		if _, err := a.tool("join_videos", []byte(c[0])); err == nil || !strings.Contains(err.Error(), c[1]) {
			t.Error(c[0], err)
		}
	}
}
