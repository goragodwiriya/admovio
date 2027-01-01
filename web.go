package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/gorilla/websocket"
	"golang.org/x/net/html"
	"golang.org/x/net/html/charset"
)

// อ่านหน้าเว็บที่ผู้ใช้ให้ลิงก์มา ด้วยเบราว์เซอร์ที่มีในเครื่องแบบไม่มีหน้าต่าง ใช้โปรไฟล์ว่างที่ลบทิ้งทุกครั้ง
// จึงเห็นเท่าที่คนไม่ได้ล็อกอินเห็น ไม่มีเบราว์เซอร์ก็ยังอ่านข้อความได้ แต่ไม่มีภาพ
var webWait = 75 * time.Second

const webText = 6000

var errNoBrowser = errors.New("no browser")

func webURL(s string) (*url.URL, error) {
	s = strings.TrimSpace(s)
	if !strings.Contains(s, "://") {
		s = "https://" + s
	}
	u, err := url.Parse(s)
	if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return nil, bad("ลิงก์ไม่ถูกต้อง ใช้ลิงก์ที่ขึ้นต้นด้วย https://")
	}
	return u, nil
}

func (a *App) web(ctx context.Context, link string) (any, error) {
	u, err := webURL(link)
	if err != nil {
		return nil, err
	}
	r, err := browse(ctx, u.String())
	if errors.Is(err, errNoBrowser) {
		r, err = fetchText(ctx, u.String())
	}
	if err != nil {
		switch ctx.Err() {
		case context.Canceled:
			return nil, errStop
		case context.DeadlineExceeded:
			return nil, bad("หน้าเว็บ %s ตอบช้าเกินไป", u.Host)
		}
	}
	return r, err
}

type webPage struct {
	URL   string   `json:"url"`
	Title string   `json:"title"`
	Desc  string   `json:"desc"`
	Text  string   `json:"text"`
	Color string   `json:"color"` // สีของเว็บ ถ้าหน้าบอกไว้
	Shot  bool     `json:"shot"`  // false คือเครื่องนี้ไม่มีเบราว์เซอร์ที่ใช้ถ่ายภาพได้
	Pics  []webPic `json:"pics"`
}

// Kind: top ช่วงบน, part ช่วงถัดไป, phone จอมือถือ, pic ภาพในหน้า
type webPic struct {
	Kind string `json:"kind"`
	Mime string `json:"mime"`
	Data string `json:"data"`
}

func browser() (string, error) {
	if b := os.Getenv("ADMOVIO_BROWSER"); b != "" {
		if b == "none" {
			return "", errNoBrowser
		}
		return b, nil
	}
	if runtime.GOOS == "windows" {
		for _, d := range []string{"ProgramFiles(x86)", "ProgramFiles", "LocalAppData"} {
			for _, p := range []string{`Microsoft\Edge\Application\msedge.exe`, `Google\Chrome\Application\chrome.exe`} {
				if f := filepath.Join(os.Getenv(d), p); os.Getenv(d) != "" && exists(f) {
					return f, nil
				}
			}
		}
		return "", errNoBrowser
	}
	for _, n := range []string{"google-chrome", "google-chrome-stable", "microsoft-edge", "microsoft-edge-stable", "brave-browser", "chromium", "chromium-browser"} {
		if p, err := exec.LookPath(n); err == nil {
			return p, nil
		}
	}
	return "", errNoBrowser
}

// chrome คือเบราว์เซอร์หนึ่งตัวที่สั่งผ่าน DevTools ใช้ทีละคำสั่ง
type chrome struct {
	ws     *websocket.Conn
	sid    string
	id     int
	status int // ผลของหน้าเอกสารหลัก
}

func (c *chrome) do(method string, params obj, out any) error {
	c.id++
	m := obj{"id": c.id, "method": method, "params": params}
	if c.sid != "" {
		m["sessionId"] = c.sid
	}
	if err := c.ws.WriteJSON(m); err != nil {
		return err
	}
	for {
		var r struct {
			ID     int
			Method string
			Params struct {
				Type     string
				Response struct{ Status int }
			}
			Result json.RawMessage
			Error  *struct{ Message string }
		}
		if err := c.ws.ReadJSON(&r); err != nil {
			return err
		}
		if r.Method == "Network.responseReceived" && r.Params.Type == "Document" && c.status == 0 {
			c.status = r.Params.Response.Status
		}
		if r.ID != c.id {
			continue
		}
		if r.Error != nil {
			return errors.New(r.Error.Message)
		}
		if out != nil {
			return json.Unmarshal(r.Result, out)
		}
		return nil
	}
}

func (c *chrome) eval(js string, out any) error {
	var r struct {
		Result struct{ Value json.RawMessage }
	}
	if err := c.do("Runtime.evaluate", obj{"expression": js, "returnByValue": true, "awaitPromise": true}, &r); err != nil || out == nil {
		return err
	}
	return json.Unmarshal(r.Result.Value, out)
}

func (c *chrome) shot() (string, error) {
	var r struct{ Data string }
	err := c.do("Page.captureScreenshot", obj{"format": "jpeg", "quality": 88}, &r)
	return r.Data, err
}

func (c *chrome) size(w, h int, scale float64, mobile bool) error {
	return c.do("Emulation.setDeviceMetricsOverride", obj{"width": w, "height": h, "deviceScaleFactor": scale, "mobile": mobile}, nil)
}

func pause(ctx context.Context, d time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
}

// แถบขอใช้คุกกี้บังภาพหน้าเว็บ ซ่อนไว้เฉพาะในภาพ ไม่ได้กดยอมรับแทนผู้ใช้
const hideBanner = `(()=>{for(const e of document.querySelectorAll('body *')){const p=getComputedStyle(e).position;if((p==='fixed'||p==='sticky')&&/cookie|consent|gdpr|pdpa/i.test(e.id+' '+e.className+' '+(e.getAttribute('aria-label')||'')))e.style.setProperty('display','none','important')}})()`

// ช่วงถัดไปของหน้าเริ่มที่หัวข้อ ไม่ตัดกลางเรื่อง
const findParts = `(()=>{const H=innerHeight,end=document.documentElement.scrollHeight-H,out=[];let last=0;const tops=[...document.querySelectorAll('h2,section')].map(e=>e.getBoundingClientRect().top+scrollY-90).filter(y=>y>0).sort((a,b)=>a-b);while(out.length<2&&last<end-200){const y=tops.find(y=>y>=last+H*.75&&y<=last+H*1.6)??last+H*.9;last=Math.min(y,end);out.push(Math.round(last))}return out})()`

const readPage = `(()=>{const m=n=>document.querySelector('meta[name="'+n+'"],meta[property="'+n+'"]')?.content||'',t=e=>(e?.innerText||'').replace(/[ \t\u00a0]+/g,' ').replace(/\s*\n\s*/g,'\n').trim();let text=t(document.querySelector('main,article,[role=main]'));if(text.length<300)text=t(document.body);
const pics=[...document.images].map(i=>{const r=i.getBoundingClientRect();return{u:i.currentSrc,w:i.naturalWidth,h:i.naturalHeight,a:r.width*r.height}}).filter(p=>p.w>=600&&p.h>=400&&p.a>40000&&/^https?:/.test(p.u)).sort((a,b)=>b.a-a.a).map(p=>p.u);
return{title:m('og:title')||document.title,desc:m('description')||m('og:description'),color:m('theme-color'),text,pics:[...new Set(pics)].slice(0,2)}})()`

var hexColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func browse(ctx context.Context, link string) (*webPage, error) {
	exe, err := browser()
	if err != nil {
		return nil, err
	}
	// Chromium แบบ snap เขียนได้เฉพาะโฟลเดอร์ของตัวเอง
	base := ""
	if real, err := filepath.EvalSymlinks(exe); err == nil && (strings.HasPrefix(exe, "/snap/") || filepath.Base(real) == "snap" || exe == "/usr/bin/chromium-browser") {
		if h, err := os.UserHomeDir(); err == nil && exists(filepath.Join(h, "snap/chromium")) {
			base = filepath.Join(h, "snap/chromium/common")
			os.MkdirAll(base, 0o700)
		}
	}
	dir, err := os.MkdirTemp(base, "admovio-web-")
	if err != nil {
		return nil, err
	}
	defer removeSoon(dir)
	cmd := exec.Command(exe, "--headless=new", "--remote-debugging-port=0", "--user-data-dir="+dir, "--no-first-run", "--no-default-browser-check", "--hide-scrollbars", "--mute-audio", "--disable-extensions", "--window-size=1440,900", "about:blank")
	quiet(cmd)
	if err := cmd.Start(); err != nil {
		return nil, errNoBrowser
	}
	dead := make(chan struct{})
	go func() { cmd.Wait(); close(dead) }()
	defer func() {
		cmd.Process.Kill()
		<-dead
	}()
	addr := ""
	for end := time.Now().Add(20 * time.Second); addr == ""; pause(ctx, 100*time.Millisecond) {
		if b, err := os.ReadFile(filepath.Join(dir, "DevToolsActivePort")); err == nil {
			if port, path, ok := strings.Cut(strings.TrimSpace(string(b)), "\n"); ok {
				addr = "ws://127.0.0.1:" + strings.TrimSpace(port) + strings.TrimSpace(path)
				break
			}
		}
		select {
		case <-dead:
			return nil, errNoBrowser
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}
		if time.Now().After(end) {
			return nil, errNoBrowser
		}
	}
	ws, _, err := websocket.DefaultDialer.DialContext(ctx, addr, nil)
	if err != nil {
		return nil, errNoBrowser
	}
	defer ws.Close()
	defer context.AfterFunc(ctx, func() { ws.Close() })() // กดหยุดหรือหมดเวลา การอ่านที่ค้างอยู่หลุดทันที
	c := &chrome{ws: ws}
	var t struct {
		TargetInfos []struct{ TargetID, Type string }
	}
	if err := c.do("Target.getTargets", obj{}, &t); err != nil {
		return nil, err
	}
	target := ""
	for _, x := range t.TargetInfos {
		if x.Type == "page" {
			target = x.TargetID
		}
	}
	var at struct{ SessionID string }
	if err := c.do("Target.attachToTarget", obj{"targetId": target, "flatten": true}, &at); err != nil {
		return nil, err
	}
	c.do("Browser.setDownloadBehavior", obj{"behavior": "deny"}, nil)
	c.sid = at.SessionID
	c.do("Page.enable", obj{}, nil)
	c.do("Network.enable", obj{}, nil)
	if err := c.size(1440, 900, 1.5, false); err != nil {
		return nil, err
	}
	var nav struct{ ErrorText string }
	host := link
	if u, err := url.Parse(link); err == nil {
		host = u.Host
	}
	if err := c.do("Page.navigate", obj{"url": link}, &nav); err != nil {
		return nil, err
	}
	if nav.ErrorText != "" {
		return nil, bad("เปิดหน้าเว็บ %s ไม่ได้ %s", host, nav.ErrorText)
	}
	for end := time.Now().Add(20 * time.Second); time.Now().Before(end) && ctx.Err() == nil; pause(ctx, 200*time.Millisecond) {
		var s string
		if c.eval(`document.readyState`, &s) == nil && s == "complete" {
			break
		}
	}
	if c.status >= 400 {
		return nil, bad("หน้าเว็บ %s ตอบว่า %d ลองเปิดในเบราว์เซอร์ดูก่อน", host, c.status)
	}
	pause(ctx, 1200*time.Millisecond) // ฟอนต์ ภาพ และการเคลื่อนไหวตอนเปิดหน้า
	c.eval(hideBanner, nil)
	p := &webPage{URL: link, Shot: true, Pics: []webPic{}}
	snap := func(kind string) error {
		d, err := c.shot()
		if err == nil {
			p.Pics = append(p.Pics, webPic{kind, "image/jpeg", d})
		}
		return err
	}
	if err := snap("top"); err != nil {
		return nil, err
	}
	var parts []int
	c.eval(findParts, &parts)
	for _, y := range parts {
		c.eval(fmt.Sprintf(`scrollTo({top:%d,behavior:'instant'})`, y), nil)
		pause(ctx, 800*time.Millisecond) // ภาพที่โหลดเมื่อเลื่อนถึง
		if err := snap("part"); err != nil {
			return nil, err
		}
	}
	var in struct {
		Title, Desc, Color, Text string
		Pics                     []string
	}
	if err := c.eval(readPage, &in); err != nil {
		return nil, err
	}
	p.Title, p.Desc, p.Text = clipText(in.Title, 200), clipText(in.Desc, 500), clipText(in.Text, webText)
	if hexColor.MatchString(in.Color) {
		p.Color = strings.ToLower(in.Color)
	}
	for _, u := range in.Pics {
		if m, d := c.resource(u); d != "" {
			p.Pics = append(p.Pics, webPic{"pic", m, d})
		}
	}
	if c.size(390, 844, 2.5, true) == nil {
		c.eval(`scrollTo({top:0,behavior:'instant'})`, nil)
		pause(ctx, 900*time.Millisecond)
		c.eval(hideBanner, nil)
		if err := snap("phone"); err != nil {
			return nil, err
		}
	}
	return p, ctx.Err()
}

// resource คืนภาพที่หน้าเว็บโหลดไว้แล้ว ไม่ขอจากเว็บซ้ำ
func (c *chrome) resource(u string) (mime, data string) {
	var t struct {
		FrameTree struct{ Frame struct{ ID string } }
	}
	if c.do("Page.getResourceTree", obj{}, &t) != nil {
		return
	}
	var r struct {
		Content       string
		Base64Encoded bool
	}
	if c.do("Page.getResourceContent", obj{"frameId": t.FrameTree.Frame.ID, "url": u}, &r) != nil || !r.Base64Encoded || len(r.Content) > 16<<20 {
		return
	}
	b, err := base64.StdEncoding.DecodeString(r.Content)
	if err != nil {
		return
	}
	if mime = http.DetectContentType(b); mime != "image/jpeg" && mime != "image/png" && mime != "image/webp" {
		return "", ""
	}
	return mime, r.Content
}

// removeSoon ลบโปรไฟล์ชั่วคราว โปรเซสลูกของเบราว์เซอร์อาจยังปิดไม่หมด จึงลองซ้ำ
func removeSoon(dir string) {
	for range 20 {
		if os.RemoveAll(dir) == nil {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func fetchText(ctx context.Context, link string) (*webPage, error) {
	q, err := http.NewRequestWithContext(ctx, http.MethodGet, link, nil)
	if err != nil {
		return nil, err
	}
	r, err := http.DefaultClient.Do(q)
	if err != nil {
		return nil, bad("เปิดหน้าเว็บ %s ไม่ได้ %s", q.URL.Host, clipText(err.Error(), 120))
	}
	defer r.Body.Close()
	if r.StatusCode >= 400 {
		return nil, bad("หน้าเว็บ %s ตอบว่า %d ลองเปิดในเบราว์เซอร์ดูก่อน", q.URL.Host, r.StatusCode)
	}
	if t := r.Header.Get("Content-Type"); t != "" && !strings.Contains(t, "html") {
		return nil, bad("ลิงก์นี้ไม่ใช่หน้าเว็บ")
	}
	in, err := charset.NewReader(io.LimitReader(r.Body, 4<<20), r.Header.Get("Content-Type"))
	if err != nil {
		return nil, err
	}
	n, err := html.Parse(in)
	if err != nil {
		return nil, err
	}
	p := &webPage{URL: link, Pics: []webPic{}}
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		switch n.Type {
		case html.TextNode:
			if t := strings.Join(strings.Fields(n.Data), " "); t != "" {
				b.WriteString(t + " ")
			}
			return
		case html.ElementNode:
			at := map[string]string{}
			for _, x := range n.Attr {
				at[x.Key] = x.Val
			}
			switch n.Data {
			case "script", "style", "noscript", "svg", "nav", "footer", "template":
				return
			case "title":
				if n.FirstChild != nil && p.Title == "" {
					p.Title = clipText(strings.TrimSpace(n.FirstChild.Data), 200)
				}
				return
			case "meta":
				if at["name"] == "description" {
					p.Desc = clipText(at["content"], 500)
				}
				if at["name"] == "theme-color" && hexColor.MatchString(at["content"]) {
					p.Color = strings.ToLower(at["content"])
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
		switch n.Data {
		case "p", "div", "li", "br", "h1", "h2", "h3", "h4", "section", "tr":
			b.WriteByte('\n')
		}
	}
	walk(n)
	p.Text = clipText(strings.TrimSpace(regexp.MustCompile(`\s*\n\s*`).ReplaceAllString(b.String(), "\n")), webText)
	return p, nil
}
