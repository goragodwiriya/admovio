package main

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// admovio mcp: ให้ผู้ช่วย AI เช่น Kit สั่งสร้างวิดีโอได้ พูดกันทาง stdin/stdout บรรทัดละข้อความ
// ตัวนี้ไม่วาดเอง แต่เปิดโปรแกรมเดียวกันแบบซ่อนหน้าต่างให้ทำงาน ภาพจึงตรงกับที่เห็นในโปรแกรม

const sceneHelp = `Scene types: hook (opening line in title), logo (app name in title, one line in sub), screen (screenshot or screen recording in media, short title beside it, sub is not shown), full (a picture that fills the frame in media, title over it, sub), duo (two pictures in media and media2, title), list (title, up to 5 items), steps (title, up to 5 items in order), cards (title, up to 6 items written as Heading: detail), compare (title, exactly 2 items: before, after; the boxes are already labeled Before and After, so don't repeat those words), chat (up to 5 short messages in items, question and answer in turn), number (a figure in title, what it means in sub), kpi (title and 2 to 4 key figures in items, each written as Label: value or Label: value | +12% vs last month; with a spreadsheet, use data instead and the app works out the values and the change), chart (title, items written as Label: number, shape bar, line or pie; the chart highlights the label being spoken, so say the labels in voice; with a spreadsheet, list the file in tables and point at the columns in data instead of typing numbers), table (title, a real table on screen: items is one string per row with cells separated by |, the header row first, 2 to 4 columns and 2 to 6 rows, cells under 18 characters, a short caption in sub; the row, column or cell being spoken lights up; use this instead of drawing a table with code), quote (words of a real customer in title, who said it in sub), price (plan in title, price in sub, what is included in items), cta (call to action in title, link in sub), quiz (a question in title, 2 to 4 short options in items, the number of the right one in right; the app counts down after the voice has read the question) followed at once by answer (a short reason in sub and the answer in voice; the app copies the question and options; ask only what the clip has explained), board (an animated diagram, see below), code (source code explained line by line, see below). Use at least 5 scenes unless the user asks for fewer. Keep titles under 40 characters. sec is 2 to 12 (up to 30 for a recording). voice is the narration, about 11 Thai characters a second, and figures take as long as they are read aloud. Never invent prices, figures or features.`

// boardHelp สอนผู้ช่วยทำคลิปสอน: แผนภาพชุดเดียวทั้งคลิป โปรแกรมจัดวาง วาดเส้น และคุมจังหวะตามเสียงเอง
const boardHelp = `Animated explainer: to teach how something works, set kind to teach, describe the pictures of one diagram in parts, and tell the story with board scenes that reuse those parts. The app places the parts, draws the arrows and times everything to the narration. Give 5 to 9 parts, each one thing that can be drawn. col is the step from source to destination, row separates things on the same step. In each board scene, beats has 2 to 5 steps of one idea each: say is the narration of that step (25 to 90 characters), show lists every part id on screen at that moment, focus lists the ids being talked about, flow is what travels between parts with a short label, note is a short remark pointing at note_at. Start with few parts and add more. Leave voice empty and leave sec out in board scenes. Use hook first and list or cta at the end. For the pictures, write a simple flat SVG of about 400 by 400 yourself in svg (SMIL animate allowed, no text, no scripts), or give a file in media, or a saved picture in library, or set ai_draw with draw texts when the user agrees to pay. A board scene can set look: time puts the parts on a timeline, cycle puts them in a ring with arrows between them, stack shows layers with the top one first. These three order the parts by col, so give each part in such a scene its own col, and use flow only for something that really travels. To explain code or a config file, use a code scene: put the whole snippet in code (4 to 14 lines of up to 46 characters, no real secrets), the file name in sub, and in beats say what is being explained and the first and last line in lines, such as [2, 4].`

const sceneSchema = `{"type":"array","minItems":1,"maxItems":40,"items":{"type":"object","properties":{"type":{"type":"string","enum":["hook","logo","screen","full","duo","list","steps","cards","compare","chat","number","kpi","chart","table","quote","price","board","code","quiz","answer","cta"]},"title":{"type":"string"},"sub":{"type":"string"},"items":{"type":"array","items":{"type":"string"}},"shape":{"type":"string","enum":["bar","line","pie"],"description":"Kind of chart. bar compares up to 8 values, line shows change over time with up to 24 points, pie shows parts of a whole"},"data":{"type":"string","description":"For chart: where the numbers come from, as T1:1:3 for table 1, labels in column 1 and values in column 3, or T1:1:3:2-8 for rows 2 to 8 only. T1:1:4+3 compares column 4 with column 3 in one bar or line chart, main series first. Add >5 to draw the targets in column 5 as a line, or >=250000 for one target, as in T1:1:4>5. For kpi: 2 to 4 figures separated by ; each as T1:sum:4 or T1:sum:4+3 to compare with column 3. Use sum, avg, max, min or last, and never sum percentages. Leave items out. For table: what to light up while it is spoken, separated by ;, as in C3 @ price; R2 @ latte; R1C2,R3C2 @ over fifty. R is a row not counting the header, C is a column, and the words after @ are copied from voice. Left out, the app finds the names and values in voice. To fill the cells from a spreadsheet, start with T1:1,3,4:1-6 for columns 1, 3 and 4, rows 1 to 6 of table 1, and leave items out"},"goal":{"type":"number","description":"For a bar or line chart with items typed in: the target to reach. It is drawn as a line with a count of how many values reached it"},"series":{"type":"array","minItems":2,"maxItems":2,"items":{"type":"string"},"description":"For a bar or line chart that compares two sets without a table: their names, with items written as Label: first | second. Names come from the headings when data is used"},"right":{"type":"integer","minimum":1,"maximum":4,"description":"For quiz: number of the right option, starting at 1"},"wait":{"type":"integer","minimum":3,"maximum":10,"description":"For quiz: seconds to think after the question, 5 if left out"},"voice":{"type":"string"},"sec":{"type":"number"},"mascot":{"type":"boolean","description":"Set to false to keep the cartoon mascot out of this scene"},"mood":{"type":"string","enum":["joy","ask","wow","sad","none"],"description":"Face of the mascot in this scene. Left out, the app picks it from the words"},"presenter_corner":{"type":"boolean","description":"With presenter: show the person in a small circle in a corner over this scene, which keeps its own content such as a screen, chart or list. Works in every scene type. The narration of the scene is used, and only the seconds it lasts are charged"},"presenter":{"type":"string","description":"Name of a presenter the user saved in Admovio. The person is seen speaking the words in voice, with lips that follow the sound, and the scene is marked as made with AI. For hook, logo, full and cta scenes, up to 20 seconds. Uses the user's OpenRouter key and costs about 0.05 US dollars a second, so ask them first. An unknown name is answered with the saved names. Never use it as a customer review. It takes a few minutes. Best for the first or last scene"},"speaker":{"type":"string","enum":["main","second"],"description":"Who speaks this scene. Use second for the person who asks in a two-person conversation"},"look":{"type":"string","enum":["flow","time","cycle","stack"],"description":"How a board scene arranges its parts"},"code":{"type":"string","description":"The snippet of a code scene, with real line breaks"},"media":{"type":"string","description":"Full path of a picture, video or animated SVG (SMIL or CSS, no scripts), for screen, full and duo"},"media2":{"type":"string","description":"Second picture, for duo"},"frame":{"type":"string","enum":["auto","none","phone","browser"],"description":"Frame around the picture"},"media_start":{"type":"number","description":"Second of the video in media to start from, for a long recording. Each scene uses up to 30 seconds"},"media_sound":{"type":"boolean","description":"Keep the sound of the video in media, such as a person talking to the camera. Left out, the video is silent. Music gets quieter while it plays. Leave voice empty for such a scene"},"sound":{"type":"string","description":"Full path of a narration sound file for this scene"},"beats":{"type":"array","maxItems":8,"description":"For board: the steps of the diagram, in order","items":{"type":"object","properties":{"say":{"type":"string","description":"Narration of this step"},"show":{"type":"array","items":{"type":"string"},"description":"Ids of all parts on screen, including those still there from the step before. Up to 6"},"focus":{"type":"array","items":{"type":"string"},"description":"Ids being talked about. The others fade a little"},"flow":{"type":"array","maxItems":4,"description":"Things that travel along an arrow, one after another","items":{"type":"object","properties":{"from":{"type":"string"},"to":{"type":"string"},"label":{"type":"string","description":"Up to 18 characters"}},"required":["from","to"]}},"note_at":{"type":"string"},"note":{"type":"string","description":"Up to 30 characters"},"lines":{"type":"array","items":{"type":"integer"},"minItems":1,"maxItems":2,"description":"First and last line to highlight, in code scenes"}}}},"points":{"type":"array","maxItems":8,"description":"For screen: things to point at in the picture or video while the narration talks about them. Look at the picture first to place them","items":{"type":"object","properties":{"region":{"type":"array","items":{"type":"number"},"minItems":4,"maxItems":4,"description":"[x, y, width, height] as fractions of the picture from 0 to 1"},"line":{"type":"integer","minimum":1,"description":"Sentence of voice that it appears with, starting at 1. Sentences end at punctuation or a Thai space"},"at":{"type":"number","description":"Second of the scene, when not using line"},"kind":{"type":"string","enum":["ring","arrow","box","spot","none"],"description":"spot darkens the rest of the picture. none only zooms"},"label":{"type":"string","description":"Up to 40 characters"},"zoom":{"type":"boolean"}},"required":["region"]}},"zoom":{"type":"array","items":{"type":"number"},"description":"[x, y, width, height] of the part to zoom to, as fractions 0 to 1 of the picture"}},"required":["type","title"]}}`

// partSchema คือชิ้นส่วนของแผนภาพในคลิปสอน
const partSchema = `{"type":"array","maxItems":14,"description":"Pictures of the diagram, used by board scenes","items":{"type":"object","properties":{"id":{"type":"string","description":"Short id in a-z, 0-9, - or _"},"label":{"type":"string","description":"Shown with the picture, up to 16 characters"},"col":{"type":"integer","description":"Step from source to destination, starting at 1. Left to right, or top to bottom in a vertical video"},"row":{"type":"integer","description":"Order within the same step, starting at 1"},"svg":{"type":"string","description":"A complete <svg> element with xmlns and a viewBox. SMIL animation is kept. No scripts, nothing loaded from outside"},"media":{"type":"string","description":"Full path of an SVG or picture file, instead of svg"},"library":{"type":"string","description":"Name of a picture the user saved in the picture library of Admovio, instead of svg. An unknown name is answered with the saved names"},"draw":{"type":"string","description":"What to draw and how it moves, for ai_draw"}},"required":["id","label","col","row"]}}`

// อินโทรและปิดท้าย ใช้ทั้งตอนทำคลิปและตอนต่อหลายคลิป
const bumpProps = `"intro":{"type":"object","description":"Short branded intro, added outside the scene list. Use saved for one the user keeps, or design one. Drawn by the app, no AI cost. A saved brand can have its own","properties":{"saved":{"type":"string","description":"Name of one the user saved in Admovio. none leaves out the one of the brand"},"name":{"type":"string"},"title":{"type":"string","description":"Large text. The name of the clip is used if left out"},"sub":{"type":"string","description":"Tagline"},"lines":{"type":"array","maxItems":3,"items":{"type":"string"},"description":"For end: contact channels or things to do"},"motion":{"type":"string","enum":["rise","zoom","wipe","drop","turn"]},"decor":{"type":"string","enum":["rings","rays","shapes","wave","dots","confetti","stripes","none"]},"back":{"type":"string","enum":["pri","acc","grad","dark","light"]},"sound":{"type":"string","enum":["chime","bell","pop","whoosh","none"]},"sec":{"type":"number","minimum":2,"maximum":10},"qr":{"type":"boolean","description":"For end: QR code of the web address in link"},"svg":{"type":"string","description":"One complete <svg> element shown above the text, no scripts and nothing loaded from outside"}}},"end":{"type":"object","description":"Branded end screen after the last scene. Same fields as intro. With it, a cta scene is often not needed","properties":{"saved":{"type":"string","description":"Name of one the user saved in Admovio. none leaves out the one of the brand"},"name":{"type":"string"},"title":{"type":"string","description":"Large text. The name of the clip is used if left out"},"sub":{"type":"string","description":"Tagline"},"lines":{"type":"array","maxItems":3,"items":{"type":"string"},"description":"For end: contact channels or things to do"},"motion":{"type":"string","enum":["rise","zoom","wipe","drop","turn"]},"decor":{"type":"string","enum":["rings","rays","shapes","wave","dots","confetti","stripes","none"]},"back":{"type":"string","enum":["pri","acc","grad","dark","light"]},"sound":{"type":"string","enum":["chime","bell","pop","whoosh","none"]},"sec":{"type":"number","minimum":2,"maximum":10},"qr":{"type":"boolean","description":"For end: QR code of the web address in link"},"svg":{"type":"string","description":"One complete <svg> element shown above the text, no scripts and nothing loaded from outside"}}},`

const videoProps = `"kind":{"type":"string","enum":["promo","teach"],"description":"teach makes an animated explainer from parts and board scenes"},"parts":` + partSchema + `,"tables":{"type":"array","maxItems":3,"items":{"type":"string"},"description":"Full paths of .xlsx or .csv files with a header row, for chart, kpi and table scenes. Numbers are read from the file as they are"},` + bumpProps + `"intro_after_opening":{"type":"boolean","description":"Play the intro after the first scene, so the hook comes first. Good for short vertical clips"},"mascot":{"type":"string","enum":["bot","cat","bear","bun","bird","none"],"description":"A cartoon character that stands in a free corner, points at new things, nods and moves its mouth with the narration. Drawn by the app, no AI cost. Scenes without room leave it out. A saved brand can have its own, and none turns it off"},"mascot_color":{"type":"string","description":"Hex color of the mascot. The main color is used if left out"},"sources":{"type":"array","maxItems":40,"items":{"type":"object","properties":{"figure":{"type":"string","description":"The number as it appears in the video, such as 375"},"url":{"type":"string"},"name":{"type":"string","description":"Name of the source, when there is no link"},"date":{"type":"string","description":"Day the number was true, as YYYY-MM-DD. Today if left out"}},"required":["figure"]},"description":"Where the numbers in the video come from. The app adds a closing scene that lists them and warns about numbers older than 90 days. Only give sources you have really read"},"second_mascot":{"type":"string","enum":["bot","cat","bear","bun","bird","none"],"description":"Who speaks the scenes with speaker set to second. Picked by the app if left out"},"about":{"type":"string","description":"What the video is about, in a few sentences. Kept in the project for later edits"},"length":{"type":"integer","enum":[15,30,45,60,90,120,180],"description":"Length in seconds the user asked for. With ai_voice, narration that runs over is shortened by AI in the longest scenes and spoken again, which adds a small cost"},"sound_effects":{"type":"boolean","description":"Quiet sounds when parts appear and arrows arrive in board scenes. On unless set to false"},"name":{"type":"string","description":"Name of the app being promoted, or the topic of an explainer"},"scenes":` + sceneSchema + `,"pronounce":{"type":"array","maxItems":60,"description":"How to say names and terms in the narration. Text on screen stays as written","items":{"type":"object","properties":{"word":{"type":"string"},"say":{"type":"string"}},"required":["word","say"]}},"second_voice":{"type":"string","description":"Voice name for scenes with speaker second. Admovio picks one that differs from the main voice if left out"},"brand":{"type":"string","description":"Name of a brand the user saved in Admovio. Fills in the logo, colors, font, style and voice that you leave out"},"direction":{"type":"string","enum":["h","v","p","s"],"description":"h is 1920x1080, v is 1080x1920, p is 1080x1350 for feeds, s is 1080x1080"},"style":{"type":"string","enum":["clean","dark","bold","grad","soft","tech","paper","mini","neon","split","wave","stripe","lux","film","ray","pop","leaf","memo","party","city"]},"my_template":{"type":"string","description":"Name of a template the user saved in Admovio. Fills in the style, colors, music, subtitles, size, mascot, intro and end that you leave out. A brand comes first"},"template":{"type":"string","enum":["launch","modern","howto","story","chat","tech","promo","review","update","shop","data","neon","cafe","food","flash","beauty","fashion","home","travel","fit","unbox","pitch","hiring","folio","notice","thanks","brand","course","tips","event","invite","cause"],"description":"Ready-made look: sets style, colors, music and transitions that you leave out"},"primary":{"type":"string","description":"Main color, #rrggbb"},"accent":{"type":"string","description":"Second color, #rrggbb"},"logo":{"type":"string","description":"Full path of the logo picture"},"music":{"type":"string","description":"bright, calm, beat, none, or the full path of a sound file"},"subtitles":{"type":"boolean","description":"Show the narration as subtitles"},"subtitle_words":{"type":"boolean","description":"Show subtitles in short, large pieces and color each word as it is spoken, as on TikTok and Reels"},"language":{"type":"string","enum":["th","en"],"description":"Language of the labels the app adds to the clip, such as Before and After. Left out, it is th when the scenes have Thai text and en otherwise"}`

var mcpTools = json.RawMessage(`[
{"name":"create_video","description":` + quote("Make an app promo video or an animated explainer on this computer and save it as MP4, with a project file next to it that the user can open and edit in Admovio. Use preview_video first and look at the picture. "+sceneHelp+" "+boardHelp) + `,"inputSchema":{"type":"object","properties":{` + videoProps + `,"output":{"type":"string","description":"Full path of the MP4 file to write"},"overwrite":{"type":"boolean","description":"Replace the files if they exist"},"ai_voice":{"type":"boolean","description":"Have Admovio speak the narration with its own OpenRouter key. This costs the user money, so ask them first"},"ai_draw":{"type":"boolean","description":"Have Admovio draw the parts that have no picture from their draw text, with its own OpenRouter key. This costs the user about 0.012 US dollars a part, so ask them first"},"cover":{"type":"object","description":"Also write a cover picture as a .jpg next to the MP4","properties":{"title":{"type":"string","description":"Headline, up to 26 characters"},"highlight":{"type":"string","description":"Words copied from title to show in the accent color"},"small":{"type":"string","description":"Short line above the headline"},"layout":{"type":"string","enum":["left","bottom","panel"]},"background":{"type":"string","enum":["pic","art","scene"],"description":"pic uses a picture from the scenes, art uses diagram parts on the clip colors, scene uses a whole scene"}}},"handout":{"type":"boolean","description":"Also save an A4 PDF with the pictures and the narration next to the video, for the audience to keep"},"subtitle_file":{"type":"boolean","description":"Also write the narration as an .srt file next to the MP4, for uploading to YouTube or Facebook"},"ai_subtitles":{"type":"boolean","description":"Write subtitles from the speech in scenes that have media_sound, using Admovio's own OpenRouter key. The sound is sent to OpenRouter and costs the user about 0.2 US dollars an hour of speech, so ask them first"}},"required":["name","scenes","output"]},"annotations":{"title":"Create video","readOnlyHint":false,"destructiveHint":true,"openWorldHint":false}},
{"name":"preview_video","description":` + quote("Draw one picture of every scene, without saving a video. Same fields as create_video. "+sceneHelp+" "+boardHelp) + `,"inputSchema":{"type":"object","properties":{` + videoProps + `},"required":["name","scenes"]},"annotations":{"title":"Preview video","readOnlyHint":true,"openWorldHint":false}},
{"name":"join_videos","description":"Join 2 to 30 Admovio projects into one long MP4, in order, with one intro, one end screen, a card before each chapter and one music track across the whole video. Use this for videos longer than about 90 seconds: make each chapter with create_video, 30 to 90 seconds each, without intro and end, then join the .admovio files it saved. Chapters are drawn one at a time, so there is no limit from memory. The user can find it in Admovio under Projects, play it from start to end, reorder it and export again. To change one chapter, make it again, then call this with the same name and overwrite: chapters that did not change are not drawn again. No AI cost","inputSchema":{"type":"object","properties":{"name":{"type":"string","description":"Name of the long video"},"projects":{"type":"array","minItems":2,"maxItems":30,"items":{"type":"string"},"description":"Full paths of .admovio files in playing order. If the user edited a project in Admovio, the edited one is used"},"titles":{"type":"array","maxItems":30,"items":{"type":"string"},"description":"Chapter titles, in the same order. The name of each project is used if left out"},"chapter_cards":{"type":"boolean","description":"Show a short card with the chapter number and title before each chapter. Default true"},"direction":{"type":"string","enum":["v","h","p","s"],"description":"v 9:16, h 16:9, p 4:5, s 1:1. The one of the first project is used if left out"},"music":{"type":"string","description":"bright, calm, beat, none, own to keep the music of each project, or the full path of an audio file. The music of the first project is used if left out"},` + bumpProps + `"subtitle_file":{"type":"boolean","description":"Also save a .srt next to the video, timed for the whole video"},"output":{"type":"string","description":"Full path of the MP4 file to write"},"overwrite":{"type":"boolean","description":"Replace the files if they exist"}},"required":["name","projects","output"]},"annotations":{"title":"Join videos","readOnlyHint":false,"destructiveHint":false,"openWorldHint":false}},
{"name":"read_project","description":"Read the scenes of a Admovio project file (.admovio).","inputSchema":{"type":"object","properties":{"path":{"type":"string"}},"required":["path"]},"annotations":{"title":"Read project","readOnlyHint":true,"openWorldHint":false}}
]`)

func quote(s string) string { b, _ := json.Marshal(s); return string(b) }

type rpc struct {
	ID     json.RawMessage `json:"id"`
	Method string          `json:"method"`
	Params struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
		Protocol  string          `json:"protocolVersion"`
	} `json:"params"`
}

func serveMCP(a *App, in io.Reader, out io.Writer) error {
	rd, w := bufio.NewReaderSize(in, 1<<16), json.NewEncoder(out)
	for {
		line, err := rd.ReadBytes('\n')
		if len(bytes.TrimSpace(line)) > 0 {
			var m rpc
			if json.Unmarshal(line, &m) != nil {
				w.Encode(obj{"jsonrpc": "2.0", "id": nil, "error": obj{"code": -32700, "message": "parse error"}})
			} else if len(m.ID) > 0 && string(m.ID) != "null" {
				res, e := a.mcp(m)
				if e != nil {
					w.Encode(obj{"jsonrpc": "2.0", "id": m.ID, "error": obj{"code": -32601, "message": e.Error()}})
				} else {
					w.Encode(obj{"jsonrpc": "2.0", "id": m.ID, "result": res})
				}
			}
		}
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

func (a *App) mcp(m rpc) (any, error) {
	switch m.Method {
	case "initialize":
		v := m.Params.Protocol
		if v == "" {
			v = "2025-06-18"
		}
		return obj{"protocolVersion": v, "capabilities": obj{"tools": obj{}}, "serverInfo": obj{"name": "admovio", "version": version}}, nil
	case "ping":
		return obj{}, nil
	case "tools/list":
		return obj{"tools": mcpTools}, nil
	case "tools/call":
		c, err := a.tool(m.Params.Name, m.Params.Arguments)
		if err != nil {
			return obj{"isError": true, "content": []obj{{"type": "text", "text": err.Error()}}}, nil
		}
		return obj{"content": c}, nil
	}
	return nil, errors.New("method not found")
}

func (a *App) tool(name string, args json.RawMessage) ([]obj, error) {
	say := func(s string) obj { return obj{"type": "text", "text": s} }
	switch name {
	case "read_project":
		var in struct{ Path string }
		if json.Unmarshal(args, &in) != nil || !isProject(in.Path) {
			return nil, errors.New("path must be a .admovio file")
		}
		b, err := projectDoc(in.Path)
		if err != nil {
			return nil, err
		}
		return []obj{say(string(b))}, nil
	case "join_videos":
		var in struct {
			Output    string
			Overwrite bool
			Srt       bool `json:"subtitle_file"`
			Projects  []string
		}
		if err := json.Unmarshal(args, &in); err != nil {
			return nil, err
		}
		if len(in.Projects) < 2 || len(in.Projects) > 30 {
			return nil, errors.New("projects needs 2 to 30 .admovio files")
		}
		for _, f := range in.Projects {
			if !isProject(f) {
				return nil, fmt.Errorf("projects must be .admovio files: %s", f)
			}
		}
		files := []string{in.Output}
		if in.Srt {
			files = append(files, srtName(in.Output))
		}
		if err := canWrite(in.Output, files, in.Overwrite); err != nil {
			return nil, err
		}
		res, err := a.runPlan(jobFile{Plan: args, Out: in.Output}, 2*time.Hour)
		if err != nil {
			return nil, err
		}
		var done struct{ Path string }
		if json.Unmarshal([]byte(res), &done) == nil && done.Path != "" {
			in.Output = done.Path // ไฟล์เดิมถูกล็อก โปรแกรมจึงใช้ชื่ออื่น
		}
		return []obj{say("Saved " + in.Output + "\nThe user can open it in Admovio under Projects, Long videos\n" + res)}, nil
	case "create_video", "preview_video":
		var in struct {
			Output    string
			Overwrite bool
			Srt       bool `json:"subtitle_file"`
			Handout   bool
			Cover     *obj
		}
		if err := json.Unmarshal(args, &in); err != nil {
			return nil, err
		}
		j := jobFile{Plan: args}
		t, err := os.MkdirTemp("", "admovio-")
		if err != nil {
			return nil, err
		}
		defer os.RemoveAll(t)
		if name == "preview_video" {
			j.Sheet = filepath.Join(t, "sheet.jpg")
		} else {
			j.Out = in.Output
			j.Save = strings.TrimSuffix(in.Output, filepath.Ext(in.Output)) + ".admovio"
			files := []string{j.Out, j.Save}
			if in.Srt {
				files = append(files, srtName(j.Save))
			}
			if in.Handout {
				files = append(files, pdfName(j.Save))
			}
			if in.Cover != nil {
				files = append(files, coverName(j.Save))
			}
			if err := canWrite(in.Output, files, in.Overwrite); err != nil {
				return nil, err
			}
		}
		res, err := a.runPlan(j, 15*time.Minute)
		if err != nil {
			return nil, err
		}
		if j.Sheet != "" {
			p, err := os.ReadFile(j.Sheet)
			if err != nil {
				return nil, errors.New("no picture was made")
			}
			return []obj{{"type": "image", "mimeType": "image/jpeg", "data": base64.StdEncoding.EncodeToString(p)}, say(res)}, nil
		}
		var done struct{ Path string }
		if json.Unmarshal([]byte(res), &done) == nil && done.Path != "" {
			j.Out = done.Path // ไฟล์เดิมถูกล็อก โปรแกรมจึงใช้ชื่ออื่น
		}
		s := fmt.Sprintf("Saved %s\nProject the user can edit in Admovio: %s\n", j.Out, j.Save)
		if in.Srt {
			s += "Subtitles: " + srtName(j.Save) + "\n"
		}
		if in.Handout {
			s += "Handout: " + pdfName(j.Save) + "\n"
		}
		if in.Cover != nil {
			s += "Cover: " + coverName(j.Save) + "\n"
		}
		return []obj{say(s + res)}, nil
	}
	return nil, errors.New("unknown tool " + name)
}

// canWrite ตรวจที่เก็บวิดีโอก่อนเริ่มงาน ไม่เขียนทับไฟล์ที่มีอยู่ถ้าผู้ใช้ไม่ได้บอก
func canWrite(out string, files []string, overwrite bool) error {
	if !filepath.IsAbs(out) || !strings.EqualFold(filepath.Ext(out), ".mp4") {
		return errors.New("output must be a full path that ends in .mp4")
	}
	if st, err := os.Stat(filepath.Dir(out)); err != nil || !st.IsDir() {
		return errors.New("the folder of output does not exist")
	}
	for _, f := range files {
		if _, err := os.Stat(f); err == nil && !overwrite {
			return fmt.Errorf("%s exists. Choose another name, or set overwrite when the user agrees", f)
		}
	}
	return nil
}

// runPlan เปิดโปรแกรมอีกตัวมาทำงานตามแผนจนจบ
func (a *App) runPlan(j jobFile, limit time.Duration) (string, error) {
	t, err := os.MkdirTemp("", "admovio-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(t)
	b, _ := json.Marshal(j)
	f := filepath.Join(t, "job.json")
	if err := os.WriteFile(f, b, 0o600); err != nil {
		return "", err
	}
	return runSelf(f, limit)
}

// srtName คือไฟล์ซับข้างไฟล์งาน หน้าจอตั้งชื่อด้วยกฎเดียวกัน
func srtName(project string) string {
	return strings.TrimSuffix(project, filepath.Ext(project)) + ".srt"
}

// pdfName คือเอกสารแจกข้างไฟล์งาน หน้าจอตั้งชื่อด้วยกฎเดียวกัน
func pdfName(project string) string {
	return strings.TrimSuffix(project, filepath.Ext(project)) + ".pdf"
}

// coverName คือภาพปกข้างไฟล์งาน หน้าจอตั้งชื่อด้วยกฎเดียวกัน
func coverName(project string) string {
	return strings.TrimSuffix(project, filepath.Ext(project)) + ".jpg"
}

func runSelf(job string, limit time.Duration) (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	s, err := runJob(hidden(false, exe, "--job", job), job, limit)
	if errors.Is(err, errNoScreen) {
		if c := hidden(true, exe, "--job", job); c != nil {
			return runJob(c, job, limit)
		}
	}
	return s, err
}

// runJob อ่านผลจากไฟล์ เพราะโปรแกรมหน้าต่างบน Windows อาจไม่มี stdout
func runJob(c *exec.Cmd, job string, limit time.Duration) (string, error) {
	quiet(c)
	var e bytes.Buffer
	c.Stderr = &e
	if err := c.Start(); err != nil {
		return "", err
	}
	t := time.AfterFunc(limit, func() { c.Process.Kill() })
	err := c.Wait()
	t.Stop()
	b, rerr := os.ReadFile(job + ".result")
	if err != nil || rerr != nil {
		if len(b) > 0 {
			return "", errors.New(string(b))
		}
		return "", runError(e.Bytes())
	}
	return string(b), nil
}

type jobFile struct {
	Plan             json.RawMessage
	Out, Save, Sheet string
}

// readJob อ่านงานจาก MCP และเก็บรายชื่อไฟล์ที่แผนอ้างถึง หน้าจอขอได้เฉพาะไฟล์ในรายชื่อนี้
func (a *App) readJob(f string) error {
	b, err := os.ReadFile(f)
	if err != nil {
		return err
	}
	var j jobFile
	if err := json.Unmarshal(b, &j); err != nil {
		return err
	}
	var p map[string]any
	if err := json.Unmarshal(j.Plan, &p); err != nil {
		return err
	}
	a.job = &job{Out: j.Out, Save: j.Save, Sheet: j.Sheet}
	a.result = f + ".result"
	ref := func(m map[string]any, k string) error {
		s, _ := m[k].(string)
		if s == "" || (k == "music" && !filepath.IsAbs(s)) {
			return nil
		}
		st, err := os.Stat(s)
		if err != nil || !st.Mode().IsRegular() || !filepath.IsAbs(s) {
			os.WriteFile(a.result, []byte(k+": file not found, use a full path: "+s), 0o600)
			return errors.New("file not found")
		}
		m[k] = len(a.job.Files)
		a.job.Files = append(a.job.Files, s)
		a.job.Names = append(a.job.Names, filepath.Base(s))
		return nil
	}
	for _, k := range []string{"logo", "music"} {
		if err := ref(p, k); err != nil {
			return err
		}
	}
	tabs, _ := p["tables"].([]any)
	for i, x := range tabs {
		m := map[string]any{"tables": x}
		if err := ref(m, "tables"); err != nil {
			return err
		}
		tabs[i] = m["tables"]
	}
	docs, _ := p["projects"].([]any)
	for i, x := range docs {
		m := map[string]any{"projects": x}
		if err := ref(m, "projects"); err != nil {
			return err
		}
		docs[i] = m["projects"]
	}
	parts, _ := p["parts"].([]any)
	for _, x := range parts {
		if m, ok := x.(map[string]any); ok {
			if err := ref(m, "media"); err != nil {
				return err
			}
		}
	}
	sc, _ := p["scenes"].([]any)
	for _, s := range sc {
		if m, ok := s.(map[string]any); ok {
			for _, k := range []string{"media", "media2", "sound"} {
				if err := ref(m, k); err != nil {
					return err
				}
			}
		}
	}
	a.job.Plan, err = json.Marshal(p)
	return err
}
