**[What it does, with a clip you can try](https://goragodwiriya.github.io/admovio/en/)** · ภาษาไทยอยู่ด้านล่าง

Admovio makes short promo videos for people who don't edit video. Tell AI what clip you want, or pick one of 32 templates and type your own words. You get an MP4 in landscape, portrait, 4:5 or square.

## New in 0.23.0

- **A whole long video in one go.** Type a topic, choose 3 to 12 episodes and set a total budget. The app outlines, writes, draws, voices and joins everything, then opens the long video for you to watch. It can export the file too. It stops before an episode it can't afford, and you can raise the budget and go on from there.
- **Series cost less to make.** Pictures used in several episodes are drawn once. From the second episode on, a cheaper model writes the script, and the main model writes it again if it comes back too short or with too few diagrams. In our test, three one-minute episodes with voices cost 11.5 baht instead of 14.7. This is on by default, and you can turn it off in each series.
- **Tables that follow the voice.** A new *Table* scene shows a real table, and the row, column or cell lights up as the narration mentions it. Type it, or fill it from Excel or CSV. It needs no AI, and AI uses it in explainers instead of drawing tables as code.
- **Short clips to promote a long video.** Get one portrait clip for each chapter, with its own headline and the same pictures and voice. AI can write the headlines and pick the parts, or you can do it yourself. Each clip can end by inviting people to the full video.
- **For AI assistants over MCP.** Scenes of type `table`, with `data` that says what to light up and when.

## New in 0.22.0

- **Join clips into a long video.** Pick up to 30 projects, put them in order and get one MP4. There is one intro at the start, one end screen at the end, an optional card before each chapter, and music that plays across every clip.
- **Watch it all before you export.** Play every clip in a row with the real music and narration, go to any scene and change the order.
- **Only the clip you changed is drawn again.** Finished clips are kept for 30 days. Changing the order or a chapter title only draws the chapter cards again.
- **Chapters and subtitles for the whole video.** Copy the YouTube chapters, or save one `.srt`.
- **Series of up to 12 episodes.** You can ask AI to write them as chapters of one long video, and join them with one button.
- **For AI assistants over MCP.** `join_videos` joins several `.admovio` files into one long video.

It joins clips made in Admovio, not videos from other programs.

## New in 0.21.0

- **Point at the screen.** Add circles, arrows, boxes or a spotlight to a screenshot or screen recording, with a label and a zoom if you like. Each one appears with the sentence you choose. Drag on the picture to place them, or let AI look at the picture and point from the script, for no more than about 0.2 baht a screenshot.
- **Your own templates.** Save a clip you like as a template. The next clip keeps its scene order, style, music, intro and end screen, and AI writes the new text. Or copy the old script and edit it without AI.
- **12 ready-made intros and end screens.** Pick one and use it, no AI needed.
- **See what the app buttons cover.** In portrait clips, show the areas that TikTok, Reels or Shorts cover, and get a warning before export when text may be hidden. The areas are approximate.
- **Changed: portrait clips.** Subtitles and the text of full-screen scenes sit a little higher, clear of the app's caption area. Older projects get this too when you export them again.
- **For AI assistants over MCP.** `points` points at parts of a picture, and `my_template` uses a template you saved.

## New in 0.20.0

- **Intros and end screens you can reuse.** Design them once and use them in every clip. The name, logo and colors follow each clip. End screens can show your contacts and a QR code.
- **AI can design them.** Describe what you want and get three designs for about 0.2 baht. AI can also draw a moving picture for one, for about 1.7 baht. Or start without AI and choose the motion, pattern, background and sound.
- **Saved with your brand.** Pick an intro and end screen in a brand and every new clip gets them. Changing a saved one later does not change clips you already made.
- **The opening can still come first.** Play the intro after the opening scene, which suits short clips.
- **For AI assistants over MCP.** `intro`, `end` and `intro_after_opening` use a saved design or a new one.
- **Fixed: subtitles over boxes.** In landscape clips, subtitles no longer cover boxes, cards or picture frames, and *Before* and *After* labels no longer appear twice. Assistants are told when text they sent is not shown in that type of scene.

## New in 0.19.0

- **The app listens to its own narration.** After narrating, it turns the sound back into text, compares it with your script and shows lines that were misread, skipped or changed. Narrate just that part again. The check costs less than 0.1 baht for 30 seconds and can be turned off.
- **Planning a promo clip costs much less.** Economy mode is on by default and plans promo clips with the cheaper model, for under 1 baht instead of 2 to 4 in our tests. Explainer clips still use the stronger model. You can turn it off in the AI settings, and it stays off if you had chosen your own drafting model.
- **Numbers with sources.** Numbers found on a page you linked get its link and date. Add a source for the others yourself. The app adds a closing scene that lists them, warns about numbers older than 90 days, and can read the page again to see if they are still there. No AI is used.
- **Your own character.** Bring an SVG file and show the app the mouth, eyes, head and arm, or let AI draw a character from a description for about 1.7 baht.
- **Characters with feelings.** They look happy, curious, surprised or worried to match the scene, and you can choose the mood yourself. No AI cost.
- **A person in a small circle.** Put a speaking person in a corner while the scene shows a screen, chart or list. It uses the narration you already have, at about 1.7 baht a second, and you can keep the person only until the end of a sentence.
- **Better checks and subtitles.** The check before export warns about charts that don't say what their numbers are, and charts can now show a unit under the title. Subtitles break between phrases, so a verb stays with its question word and a number with its unit.
- AI assistants can use sources, moods and the small circle too.
- Fixed: buttons in the fact check results were the wrong size.

## New in 0.18.0

- **A mascot for your brand.** Pick a robot, cat, bear, rabbit or bird in your brand color. It points at what appears, nods at the end of a line and moves its mouth with the narration. It is drawn on your computer, so there is no AI cost.
- **Two voices, two characters.** When scenes use the second voice, a second character joins. One talks while the other listens.
- **It stays out of the way.** The mascot stands in a corner that covers no text. Scenes without room leave it out, and you can turn it off scene by scene. Save it with the brand and new clips get the same one.
- AI assistants can add the mascot too.

## New in 0.17.0

- **Open with a person speaking.** Pick a person, write one line, and get a scene where the lips follow the voice, with subtitles already timed. It works for openings, logos, full pictures and closings, up to 20 seconds a scene.
- **The same face in every clip.** Describe an invented adult presenter and let AI create the picture, or use your own picture once you confirm you have permission. Saved people are free to choose again in later clips.
- **The price comes first.** About 1.7 baht ($0.05) a second, so a 7-second opening is about 12 baht. That is over the starting limit of 10 baht per clip, and the window lets you raise it. If you stop waiting, make the same line again within a day to pick up the clip without paying twice.
- **Marked as made with AI.** The label is always in the video, and the app warns you when a line sounds like a customer review. Your picture and the voice go to OpenRouter and the model provider.
- You can ask for a presenter in the chat, and AI assistants can use people you saved.

## New in 0.16.0

- **A report for every branch at once.** Choose several files and get one clip for each. The app swaps the branch name everywhere, updates the charts and text, and queues the clips that are ready. Clips that still have old data are listed with the reason.
- **New cover and captions too.** When you make next month's report, AI writes a new cover headline and new captions from the new figures. The cover keeps its picture, so there is nothing to pay for drawing.
- **Key figures in one scene.** Show 2 to 4 main numbers from your table with an arrow and the change from last year or the last period. The app does the math, and AI cannot change the values.
- **Targets in charts.** Add a target line from a column or a single number to a bar or line chart. Bars that reach it get a tick, and the chart counts how many did.
- **Handouts with your brand.** The PDF now has your logo, colors, contact details and a QR code to your clip or shop.
- AI assistants can use key figures and targets too.
- Fixed: writing captions sometimes failed because AI sent back empty text. The app now tries once more by itself.
- Fixed: a picture deleted from the library and brought back right away could be missing the next time the app was opened.

## New in 0.15.0

- **Next month's report in one go.** Choose the new file and the app makes a whole new clip from the one you have. Charts change, AI rewrites the text that still has old data, scenes with a new script get a new voice, and the file goes to the export queue. If anything old is left, it stops and shows you the scene. The original clip stays as it was.
- **Two sets of numbers in one chart.** Compare this year with last year, or one branch with another, as bars or lines. Choose the second column from the table, or type both values yourself. AI also gets the difference worked out, so it doesn't have to calculate.
- **The export queue survives closing the app.** Open Admovio again and it makes the files that were left.
- **Test your AI models.** One button in the AI settings sends short real requests to the models you chose and tells you which ones don't work, before you need them.
- Fixed: a chart from a table could use a column of numbers as its labels instead of the names or months.

## New in 0.14.0

- **A question at the end.** AI writes questions from what the clip taught. Viewers get time to think, a countdown, then the answer and the reason. You can also write your own.
- **A PDF handout.** Save the diagrams, charts and narration of a clip as A4 pages to give to your audience. Questions stay in place and the answers are at the end. The text can be searched and copied. No AI, no cost.
- **An export queue.** Send several clips, in several sizes, to the queue and keep editing while they are made. You can also select clips in *Projects* and export them all.
- **New numbers, same clip.** Put in next month's file and every chart built on the old one changes. The app lists the scenes whose text or narration still has old numbers, and AI can update just those.
- **Clip length is closer the first time.** The app learns how fast each voice really speaks, and counts figures the way they are read aloud. If a new script is too long, it is shortened before you pay for the voice.
- AI assistants can add questions to a clip and ask for the PDF handout too.
- Fixed: changing a finished clip in the chat failed with "(400) Provider returned error" when the default editing model was used. This affected explainers since 0.10.0 and promo clips since 0.12.0.

## New in 0.13.0

- **Fix one sentence of the narration.** Play the voice part by part. When AI reads a name or a phrase wrong, voice only that part again. Everything else stays as it was, and you pay for that part only. You can go back to the old voice.
- **Short clips from a long one.** Pick the best parts of an explainer, or let AI suggest two or three versions. You get new portrait clips of 15 to 60 seconds that reuse the pictures and the voice you already have.
- **Charts from your table.** Add an Excel or CSV file and choose the columns for a bar, line or pie chart. The numbers come straight from the file, and AI cannot change them. The chart highlights the value the voice is talking about.
- **A check before you export.** The app draws every scene and tells you about text too small for a phone, colors that are hard to read, text that goes by too fast, scenes with no voice, and numbers that are not in your table. It can fix the timing for you. No AI, no cost.
- AI assistants can use tables in charts too, and get the results of the check.

## New in 0.12.0

- **Clips from a document.** Add a PDF, Word, PowerPoint or text file and choose the pages to use. AI plans an explainer or a promo from them. Scanned pages are read as pictures.
- **A long topic in 3 to 5 episodes.** AI outlines the series, you edit it, and the app makes one episode after another with the same look and the same pictures.
- **Cover pictures.** AI writes four headlines and draws a background. The app sets the text itself, so you can fix every word. You can also use your own picture, and save the cover in any of the four sizes.
- **Pronunciation.** Tell the app how a name or term is said. The narration follows it, and the text on screen stays as you wrote it. Your brand remembers it for the next clip.
- **Two voices.** Have AI write the narration as a conversation between two people, or choose the voice of each scene yourself.
- **New diagrams.** Timelines, cycles and stacked layers, plus a code scene that highlights the lines being explained.
- **YouTube chapters,** ready to copy into the video description. No AI needed.
- **Translations that keep the length.** If the translated clip would run over, the script is shortened in the same step.
- **Thai lines break between words.** A list of 26,000 Thai words keeps compound and borrowed words whole, and you can add your own.

## New in 0.11.0

- **Clips that fit the length you asked for.** When a clip runs over, the app says by how much. Press *Fit to length* and AI shortens only the longest scenes and voices only those again. In a real test, a 108-second clip came down to 89 seconds for a 90-second target, for under 1 baht.
- **Translate a clip.** Turn a Thai clip into English, or the other way round. Titles, labels, subtitles and narration are translated into a new project that uses the same pictures. Your original stays as it is.
- **Subtitle files.** Save subtitles as `.srt` and upload them with your video on YouTube or Facebook. No AI needed.
- **Picture library.** Keep the pictures AI drew and use them in other clips. Their colors follow the new clip. For explainers, AI looks there first, so the same thing is not drawn and paid for twice.
- **Fact check.** AI reads an explainer again, points out what is wrong or uncertain and suggests new text. Add links you trust and it compares the clip with them. You decide on each point.
- **Quiet sounds** when pictures appear and arrows arrive in new explainers. Turn them off in the *Whole clip* tab.
- **Explainers in the week plan.** Each topic can be a promo or an explainer.
- **Explainers from Kit and other AI assistants.** They can now ask for an explainer, with their own SVG pictures or ones from your library.

## New in 0.10.0

- **Animated explainers.** Choose *Explainer, fully animated* and say what you want to teach. AI plans the lesson, draws one set of moving pictures for the whole clip, and shows them step by step with the narration: what sends what to where, and which part is being talked about. You need no pictures or videos of your own.
- **Every picture is an SVG you can keep.** Save one part or the whole diagram, edit it in any SVG editor and bring it back. A change shows in every scene that uses the part. You can also change parts, arrows and steps in the app without AI.
- **Longer clips.** Clip length now goes up to 90 seconds, 2 minutes and 3 minutes.
- Pictures AI draws in promo clips can be saved as SVG too.
- Subtitles from the script now break where the sentence pauses, so they are easier to read.
- Fixed: some subtitles lost the space between two words, and a period or question mark could start a new line.
- Fixed: a clip with more than 60 scenes lost the extra scenes when you opened it again. The app now stops at 60 and tells you, and older clips with more open in full.

## New in 0.9.0

- **The sound of your videos.** A video you add keeps its own sound. Set how loud it is for each scene. It gets quieter while the narration speaks. Videos you added before this version have no sound until you add the file again.
- **Subtitles from speech.** AI turns what people say in your video into subtitles that follow the speech. You can correct each line. In the chat, AI also uses what is said to pick the best part of the video.
- **Posting days.** The first page shows which clips are due today, with the video file and the captions ready to copy. You can also send the week plan to Google Calendar, Outlook or Apple Calendar as a file.
- **Backup.** Save all projects, brands, AI memory, post plans and the spending log in one file, and restore it on another computer. The file never contains your AI key.
- Fixed: on Linux, mono sound files and narration came out quieter than on Windows.
- Fixed: *Make this clip* did nothing for topics you added to the week plan yourself.
- Fixed: project files from the first versions could replace each other in *Projects*.

## New in 0.8.0

- **Week plan.** Pick a brand and AI suggests 5 to 7 clip topics for the week. Choose the ones you like and it makes each one as a project.
- **Long videos.** Choose which part of a long recording to use, up to 30 seconds each, and take several parts from one file. Before, only the first 30 seconds worked.
- **Word-by-word subtitles.** Large words, with the one being spoken in color, for TikTok and Reels. Turn it on in the *Whole clip* tab.
- **Results.** Enter the views each opening got. AI remembers what worked and uses it for the next clip.
- **Spending log.** AI cost by month and by brand. It stays when you delete a project, and you can set a monthly limit.
- **Many projects.** Search, filter by brand and delete several at once. Deleted projects stay in the trash for 30 days.
- Fixed: some Thai compound words were split between two lines or two subtitles.

## New in 0.7.2

- Fixed: on Linux, AI assistants such as Kit got "Admovio could not run" when they asked for a clip, because they don't pass on which screen is in use. Admovio now finds it. On a computer without a screen it uses `xvfb` if that is installed.

## New in 0.7.1

- Every project now shows its AI cost and a *Delete* button at all times. Before, the buttons appeared only when you pointed at the card.
- The list of recent projects on the left shows the AI cost of each one.
- You can delete the open project from the editor, in the *Whole clip* tab.

## New in 0.7.0

- **Brands.** Save the name, logo, colors, font, contact details and voice of each business, and use them in every new clip.
- **Four sizes in one export.** Landscape, portrait, 4:5 and square.
- **Openings.** Ask AI for three more first scenes, then export them all to see which one works.
- **Captions.** AI writes a caption and hashtags for Facebook, Instagram, TikTok, YouTube and LINE.
- **Batches.** Add a product table from Excel, CSV or Google Sheets and get one clip for every row.
- **New version notice.** The app asks GitHub once a day for the latest version. It sends none of your data, and you can turn it off.
- Fixed: subtitles covered the boxes of list scenes in portrait clips, and ๆ could start a new line.

## Install

**Windows** 10 and 11 (64-bit): open `Admovio-windows-x64.exe`, no installation. The file isn't signed yet: when Windows warns you, click *More info*, then *Run anyway*.

**Linux**: Ubuntu 22.04, Linux Mint 21, Debian 12 or newer (64-bit)

```bash
sudo apt install ./admovio_amd64.deb
```

AI features use your own key from [OpenRouter](https://openrouter.ai/keys). Everything else works without one. Check a download against `SHA256SUMS`. `THIRD_PARTY.md` lists the licenses of the software inside.

This is an early version. On Windows it passes automated tests but has had little hands-on use, so please [report what goes wrong](https://github.com/goragodwiriya/admovio/issues).

---

## ภาษาไทย

**[หน้าแนะนำ มีคลิปให้ลองทำในหน้าเว็บ](https://goragodwiriya.github.io/admovio/)**

Admovio เป็นโปรแกรมทำวิดีโอสั้นสำหรับคนที่ตัดต่อไม่เป็น เล่าให้ AI ฟังว่าอยากได้คลิปอะไร หรือเลือกจาก 32 แม่แบบแล้วใส่ข้อความเอง ได้ไฟล์ MP4 แนวนอน แนวตั้ง 4:5 หรือจัตุรัส

### ใหม่ในรุ่น 0.23.0

- **สั่งครั้งเดียวได้วิดีโอยาวทั้งเรื่อง** พิมพ์หัวข้อ เลือก 3 ถึง 12 ตอน แล้วตั้งงบรวม โปรแกรมวางเค้า เขียนบท วาด พากย์ และต่อเป็นเรื่องเดียว แล้วเปิดให้ดู เลือกให้ทำไฟล์วิดีโอต่อเลยก็ได้ โปรแกรมหยุดก่อนเริ่มตอนที่งบไม่พอ เพิ่มงบแล้วทำต่อจากตรงนั้นได้
- **ทำชุดหลายตอนถูกลง** ภาพที่ใช้หลายตอนวาดครั้งเดียว ตั้งแต่ตอนที่ 2 ใช้โมเดลที่ถูกกว่าเขียนบท ถ้าบทสั้นหรือมีแผนภาพน้อยเกินไป โมเดลหลักจะเขียนใหม่ให้ ในการทดสอบของเรา 3 ตอน ตอนละหนึ่งนาทีพร้อมเสียง ใช้ 11.5 บาท จากเดิม 14.7 บาท เปิดไว้ให้ตั้งแต่แรก และปิดได้ในแต่ละชุด
- **ตารางที่เด่นขึ้นตามเสียง** ฉาก *ตาราง* แบบใหม่แสดงตารางจริง แถว คอลัมน์ หรือช่องเด่นขึ้นตอนที่เสียงพากย์พูดถึง พิมพ์เองหรือเติมจาก Excel หรือ CSV ก็ได้ ไม่ต้องใช้ AI ในคลิปสอน AI ใช้ฉากนี้แทนการวาดตารางเป็นโค้ด
- **คลิปสั้นโปรโมตวิดีโอยาว** ได้คลิปแนวตั้งบทละคลิป มีพาดหัวของตัวเอง ใช้ภาพและเสียงเดิม ให้ AI คิดพาดหัวและเลือกช่วง หรือทำเองก็ได้ ปิดท้ายชวนดูเรื่องเต็มได้
- **ผู้ช่วย AI สั่งผ่าน MCP ได้** ฉากแบบ `table` ใช้ `data` บอกว่าจะเน้นตรงไหนตอนพูดคำไหน

### ใหม่ในรุ่น 0.22.0

- **ต่อหลายคลิปเป็นวิดีโอยาว** เลือกได้ถึง 30 โปรเจ็ค เรียงลำดับ แล้วได้ MP4 ไฟล์เดียว มีอินโทรครั้งเดียวตอนต้น ปิดท้ายครั้งเดียวตอนจบ เลือกใส่หน้าคั่นบทได้ และเพลงเล่นต่อเนื่องข้ามทุกคลิป
- **ดูทั้งเรื่องก่อนทำวิดีโอ** เล่นทุกคลิปต่อกันพร้อมเพลงและเสียงพากย์จริง กดไปดูฉากไหนก็ได้ และสลับลำดับได้
- **แก้คลิปไหน วาดใหม่แค่คลิปนั้น** คลิปที่วาดแล้วเก็บไว้ 30 วัน ถ้าสลับลำดับหรือเปลี่ยนชื่อบทจะวาดใหม่แค่หน้าคั่น
- **สารบัญและซับของทั้งเรื่อง** คัดลอกสารบัญ YouTube หรือบันทึกเป็นไฟล์ `.srt` ไฟล์เดียว
- **ชุดหลายตอนได้ถึง 12 ตอน** สั่งให้ AI เขียนเป็นบทของวิดีโอยาวเรื่องเดียว แล้วต่อทั้งชุดได้ในปุ่มเดียว
- **ผู้ช่วย AI สั่งผ่าน MCP ได้** `join_videos` ต่อไฟล์ `.admovio` หลายคลิปเป็นวิดีโอยาว

ต่อได้เฉพาะคลิปที่ทำจาก Admovio ไม่ใช่วิดีโอจากโปรแกรมอื่น

### ใหม่ในรุ่น 0.21.0

- **ชี้จุดบนหน้าจอ** ใส่วงกลม ลูกศร กรอบ หรือส่องจุดบนภาพหน้าจอและคลิปหน้าจอ ใส่ป้ายและซูมเข้าได้ แต่ละจุดขึ้นตามประโยคที่เลือก ลากบนภาพเพื่อวาง หรือให้ AI ดูภาพแล้วชี้ตามบท ไม่เกินราว 0.2 บาทต่อภาพ
- **แม่แบบของตัวเอง** เก็บคลิปที่ชอบเป็นแม่แบบ คลิปหน้าใช้ลำดับฉาก สไตล์ เพลง อินโทร และฉากปิดท้ายเดิม ให้ AI เขียนเนื้อหาใหม่ หรือใช้บทเดิมแล้วแก้เองโดยไม่ใช้ AI
- **อินโทรและปิดท้ายสำเร็จรูป 12 แบบ** เลือกแล้วใช้ได้เลย ไม่ใช้ AI
- **ดูว่าปุ่มของแอปบังตรงไหน** คลิปแนวตั้งแสดงส่วนที่ปุ่มของ TikTok, Reels หรือ Shorts บังได้ และเตือนก่อนส่งออกเมื่อข้อความอาจโดนบัง เป็นตำแหน่งโดยประมาณ
- **คลิปแนวตั้งเปลี่ยนไปเล็กน้อย** ซับและข้อความของฉากเต็มจอขยับสูงขึ้นให้พ้นแคปชันของแอป งานเก่าที่ส่งออกใหม่ก็เปลี่ยนด้วย
- **ผู้ช่วย AI สั่งผ่าน MCP ได้** `points` ชี้จุดบนภาพ และ `my_template` ใช้แม่แบบที่เก็บไว้

### ใหม่ในรุ่น 0.20.0

- **อินโทรและปิดท้ายที่ใช้ซ้ำได้** ออกแบบครั้งเดียว ใช้ได้ทุกคลิป ชื่อ โลโก้ และสีเปลี่ยนตามคลิปให้เอง ฉากปิดท้ายใส่ช่องทางติดต่อและ QR ได้
- **ให้ AI ออกแบบให้** บอกแบบที่อยากได้ AI เสนอ 3 แบบ ราว 0.2 บาท ให้วาดภาพประกอบเคลื่อนไหวเพิ่มได้ ราว 1.7 บาท หรือเริ่มเองโดยไม่ใช้ AI เลือกการเข้าจอ ลวดลาย พื้นหลัง และเสียง
- **เก็บไว้กับแบรนด์** เลือกอินโทรและปิดท้ายในแบรนด์ คลิปใหม่ใส่ให้เอง แก้แบบที่เก็บไว้ทีหลังไม่เปลี่ยนคลิปที่ทำไปแล้ว
- **ให้ฉากเปิดขึ้นก่อนได้** วางอินโทรหลังฉากเปิด เหมาะกับคลิปสั้น
- **ผู้ช่วย AI สั่งผ่าน MCP ได้** ด้วย `intro` `end` และ `intro_after_opening` ใช้แบบที่เก็บไว้หรือออกแบบใหม่
- **แก้ซับทับกล่อง** ในคลิปแนวนอน ซับไม่ทับกล่อง การ์ด และกรอบภาพแล้ว ป้ายก่อนกับหลังไม่ขึ้นซ้ำ และผู้ช่วย AI ได้รับแจ้งเมื่อข้อความที่ส่งมาไม่แสดงในฉากแบบนั้น

### ใหม่ในรุ่น 0.19.0

- **โปรแกรมฟังเสียงพากย์ให้เอง** พากย์เสร็จแล้วถอดเสียงกลับเป็นข้อความ เทียบกับบท และชี้ประโยคที่อ่านผิด ตกคำ หรือพูดเกิน กดพากย์ใหม่เฉพาะช่วงนั้นได้ ค่าตรวจไม่ถึง 0.1 บาทต่อ 30 วินาที ปิดได้
- **วางเรื่องคลิปโปรโมตถูกลงมาก** โหมดประหยัดเปิดมาให้เลย วางเรื่องด้วยโมเดลที่ถูกกว่า ในการทดสอบของเราไม่ถึง 1 บาท จากเดิม 2 ถึง 4 บาท คลิปสอนยังใช้โมเดลเดิม ปิดได้ในตั้งค่า AI และถ้าเคยเลือกโมเดลร่างบทเองไว้จะยังไม่เปิดให้
- **ตัวเลขมีที่มา** ตัวเลขที่ตรงกับหน้าเว็บที่คุณให้ลิงก์ได้ลิงก์กับวันที่เอง ที่เหลือใส่เองได้ โปรแกรมทำฉากอ้างอิงท้ายคลิป เตือนเมื่อข้อมูลเก่าเกิน 90 วัน และอ่านหน้าเว็บอีกครั้งเพื่อดูว่าตัวเลขยังอยู่ไหม ไม่ใช้ AI
- **ตัวละครของคุณเอง** นำไฟล์ SVG เข้ามาแล้วชี้ว่าส่วนไหนคือปาก ตา หัว และแขน หรือให้ AI วาดจากคำบอก ราว 1.7 บาท
- **ตัวละครมีอารมณ์** ดีใจ สงสัย ตกใจ หรือกังวลตามเนื้อหาของฉาก เลือกเองได้ ไม่มีค่า AI
- **คนพูดในกรอบเล็ก** คนพูดอยู่มุมจอขณะที่ฉากแสดงหน้าจอ กราฟ หรือรายการ ใช้เสียงพากย์ที่มีอยู่แล้ว ราว 1.7 บาทต่อวินาที เลือกให้ขึ้นถึงแค่จบประโยคที่ต้องการได้
- **ตัวตรวจและซับดีขึ้น** เตือนกราฟที่ไม่บอกหน่วย กราฟมีบรรทัดหน่วยใต้หัวข้อแล้ว และซับตัดตามวลี กริยาไม่แยกจากคำถาม ตัวเลขไม่แยกจากหน่วย
- ผู้ช่วย AI ที่สั่งงานผ่าน MCP ใส่ที่มา อารมณ์ และคนพูดในกรอบเล็กได้ด้วย
- แก้แล้ว: ปุ่มในหน้าต่างผลตรวจข้อเท็จจริงมีขนาดเพี้ยน

### ใหม่ในรุ่น 0.18.0

- **ตัวละครประจำแบรนด์** เลือกหุ่นยนต์ แมว หมี กระต่าย หรือนก ในสีของแบรนด์ ชี้สิ่งที่ขึ้นจอ พยักหน้าตอนจบท่อน และขยับปากตามเสียงพากย์ วาดในเครื่อง จึงไม่มีค่า AI
- **สองเสียง สองตัวละคร** ฉากที่ใช้เสียงที่สองมีอีกตัวมาคุยด้วย ตัวหนึ่งพูด อีกตัวฟัง
- **ไม่บังเนื้อหา** ยืนในมุมที่ไม่ทับข้อความ ฉากที่ไม่มีที่ว่างจะไม่ขึ้น และปิดทีละฉากได้ เก็บกับแบรนด์แล้วคลิปใหม่ได้ตัวเดิม
- ผู้ช่วย AI ที่สั่งงานผ่าน MCP ใส่ตัวละครได้ด้วย

### ใหม่ในรุ่น 0.17.0

- **เปิดคลิปด้วยคนพูด** เลือกคน เขียนบทหนึ่งท่อน ได้ฉากที่ปากขยับตามเสียง พร้อมซับตรงเวลา ใช้กับฉากเปิด โลโก้ ภาพเต็มจอ และปิดท้าย ยาวได้ 20 วินาทีต่อฉาก
- **ใช้คนเดิมได้ทุกคลิป** บอกว่าอยากได้คนแบบไหนแล้วให้ AI สร้างภาพคนสมมติวัยผู้ใหญ่ หรือใช้ภาพของคุณเองหลังยืนยันว่ามีสิทธิ์ คนที่เก็บไว้เลือกใช้ซ้ำได้โดยไม่เสียค่าภาพอีก
- **บอกราคาก่อน** ราว 1.7 บาทต่อวินาที ฉากเปิด 7 วินาทีจึงราว 12 บาท เกินเพดานตั้งต้น 10 บาทต่อคลิป แต่เพิ่มเพดานได้ในหน้าต่างนั้น ถ้าเลิกรอ ให้สร้างด้วยบทเดิมภายในหนึ่งวันเพื่อรับคลิปโดยไม่จ่ายซ้ำ
- **มีป้ายว่าสร้างด้วย AI** อยู่ในวิดีโอเสมอ และเตือนเมื่อบทฟังเหมือนรีวิวของลูกค้า ภาพและเสียงถูกส่งไป OpenRouter และผู้ให้บริการโมเดล
- ขอคนพูดในแชตได้ และผู้ช่วย AI ที่สั่งงานผ่าน MCP ใช้คนที่เก็บไว้ได้

### ใหม่ในรุ่น 0.16.0

- **รายงานทุกสาขาในครั้งเดียว** เลือกหลายไฟล์พร้อมกัน ได้คลิปไฟล์ละคลิป โปรแกรมเปลี่ยนชื่อสาขาให้ทุกที่ แก้กราฟและข้อความ แล้วส่งคลิปที่พร้อมเข้าคิว คลิปที่ยังมีข้อมูลเก่าจะแยกไว้พร้อมเหตุผล
- **ปกและแคปชันเปลี่ยนตามด้วย** ตอนทำรายงานเดือนใหม่ AI เขียนพาดหัวปกและแคปชันใหม่จากตัวเลขชุดใหม่ ใช้ภาพปกเดิม จึงไม่เสียค่าวาด
- **สรุปตัวเลขหลักในฉากเดียว** แสดง 2 ถึง 4 ตัวจากตาราง มีลูกศรและ % เทียบปีก่อนหรืองวดก่อน โปรแกรมคิดให้เอง AI แก้ค่าไม่ได้
- **เส้นเป้าในกราฟ** ใช้คอลัมน์ในตารางหรือตัวเลขเดียวเป็นเป้า ได้ทั้งกราฟแท่งและเส้น แท่งที่ถึงเป้ามีเครื่องหมายถูก และนับให้ว่าถึงเป้ากี่ตัว
- **เอกสารแจกเป็นของแบรนด์คุณ** PDF มีโลโก้ สี ช่องทางติดต่อ และ QR ไปยังคลิปหรือร้าน
- ผู้ช่วย AI ที่สั่งงานผ่าน MCP ใช้ฉากสรุปตัวเลขและเส้นเป้าได้ด้วย
- แก้แล้ว: เขียนแคปชันไม่สำเร็จเป็นบางครั้งเพราะ AI ตอบเปล่า ตอนนี้โปรแกรมลองใหม่ให้เองหนึ่งครั้ง
- แก้แล้ว: ภาพที่ลบจากคลังแล้วกดเอาคืนทันที อาจหายไปเมื่อเปิดโปรแกรมครั้งถัดไป

### ใหม่ในรุ่น 0.15.0

- **รายงานเดือนใหม่ในครั้งเดียว** เลือกไฟล์ใหม่ ได้คลิปใหม่ทั้งคลิปจากคลิปที่มีอยู่ กราฟเปลี่ยนตาม AI แก้ข้อความที่ยังเป็นข้อมูลเก่า พากย์ใหม่เฉพาะฉากที่บทเปลี่ยน แล้วเข้าคิวส่งออก ถ้ายังเหลือข้อมูลเก่า โปรแกรมจะหยุดและบอกว่าฉากไหน คลิปเดิมไม่เปลี่ยน
- **เทียบสองชุดในกราฟเดียว** เช่น ปีนี้กับปีก่อน หรือสองสาขา เป็นแท่งหรือเส้น เลือกคอลัมน์ที่สองจากตาราง หรือพิมพ์สองค่าเอง โปรแกรมคิดผลต่างให้ AI ด้วย AI จึงไม่ต้องคำนวณเอง
- **ปิดโปรแกรมแล้วคิวส่งออกยังอยู่** เปิดใหม่แล้วทำไฟล์ที่เหลือต่อให้เอง
- **ทดสอบโมเดล AI** ปุ่มเดียวในหน้าตั้งค่า ส่งคำขอสั้น ๆ ไปยังโมเดลที่เลือกจริง แล้วบอกว่าตัวไหนใช้ไม่ได้ รู้ก่อนถึงเวลาใช้งาน
- แก้แล้ว: กราฟจากตารางบางครั้งใช้คอลัมน์ตัวเลขเป็นป้ายแทนชื่อหรือเดือน

### ใหม่ในรุ่น 0.14.0

- **คำถามท้ายคลิป** AI แต่งคำถามจากเรื่องที่คลิปสอน คนดูมีเวลาคิด มีนับถอยหลัง แล้วเฉลยพร้อมเหตุผล เขียนคำถามเองก็ได้
- **เอกสารแจก PDF** รวมแผนภาพ กราฟ และบทของคลิปเป็นหน้า A4 ไว้แจกคนดู คำถามอยู่ในเนื้อหา เฉลยอยู่ท้ายเอกสาร ค้นหาและคัดลอกข้อความได้ ไม่ใช้ AI ไม่เสียเงิน
- **คิวส่งออก** สั่งหลายคลิปหลายขนาดทิ้งไว้ แล้วแก้คลิปอื่นต่อได้ระหว่างรอ หรือเลือกหลายคลิปในหน้า *โปรเจ็ค* แล้วส่งออกพร้อมกัน
- **ตัวเลขใหม่ คลิปเดิม** ใส่ไฟล์ของเดือนใหม่ กราฟทุกฉากที่ใช้ไฟล์เดิมเปลี่ยนตาม โปรแกรมบอกว่าข้อความหรือบทพากย์ฉากไหนยังเป็นตัวเลขเก่า และให้ AI แก้เฉพาะฉากนั้นได้
- **ความยาวใกล้ที่ตั้งไว้ตั้งแต่ครั้งแรก** โปรแกรมจำความเร็วจริงของแต่ละเสียง และนับตัวเลขตามที่อ่านออกเสียง ถ้าบทใหม่ยาวเกิน จะย่อให้ก่อนเสียค่าพากย์
- ผู้ช่วย AI ที่สั่งงานผ่าน MCP ใส่คำถามในคลิปและขอเอกสารแจก PDF ได้ด้วย
- แก้แล้ว: สั่งแก้คลิปที่ทำเสร็จแล้วในแชตไม่ได้ ขึ้นว่า "(400) Provider returned error" เมื่อใช้โมเดลแก้คลิปที่โปรแกรมตั้งมาให้ เกิดกับคลิปสอนตั้งแต่รุ่น 0.10.0 และคลิปโปรโมตตั้งแต่รุ่น 0.12.0

### ใหม่ในรุ่น 0.13.0

- **แก้เสียงพากย์ทีละประโยค** กดฟังทีละช่วง ตรงไหน AI อ่านชื่อหรือคำเพี้ยน พากย์ใหม่เฉพาะช่วงนั้น ส่วนอื่นคงเดิม จ่ายเฉพาะช่วงที่แก้ และกลับไปใช้เสียงเดิมได้
- **คลิปสั้นจากคลิปยาว** เลือกช่วงเด่นของคลิปสอนเอง หรือให้ AI เสนอสองสามแบบ ได้คลิปแนวตั้งใหม่ยาว 15 ถึง 60 วินาที ใช้ภาพและเสียงที่มีอยู่แล้ว
- **กราฟจากตารางของคุณ** ใส่ไฟล์ Excel หรือ CSV แล้วเลือกคอลัมน์ ได้กราฟแท่ง เส้น หรือวงกลม ตัวเลขมาจากไฟล์ตรง ๆ AI แก้ไม่ได้ กราฟเน้นค่าที่เสียงกำลังพูดถึง
- **ตรวจคลิปก่อนส่งออก** โปรแกรมวาดทุกฉากแล้วบอกว่าตรงไหนตัวหนังสือเล็กเกินบนมือถือ สีอ่านยาก ข้อความขึ้นเร็วจนอ่านไม่ทัน ฉากไหนไม่มีเสียง และตัวเลขไหนไม่มีในตาราง เรื่องเวลากดให้แก้ได้เลย ไม่ใช้ AI ไม่เสียเงิน
- ผู้ช่วย AI ที่สั่งงานผ่าน MCP ใช้ตารางทำกราฟได้ และได้ผลตรวจกลับไปด้วย

### ใหม่ในรุ่น 0.12.0

- **ทำคลิปจากเอกสาร** ใส่ไฟล์ PDF, Word, PowerPoint หรือไฟล์ข้อความ เลือกหน้าที่จะใช้ แล้ว AI วางเป็นคลิปสอนหรือคลิปโปรโมต หน้าที่สแกนมา AI อ่านจากภาพ
- **แบ่งเรื่องยาวเป็น 3 ถึง 5 ตอน** AI วางเค้าทั้งชุดให้แก้ก่อน แล้วโปรแกรมทำต่อกันทีละตอน ทุกตอนหน้าตาเหมือนกันและใช้ภาพชุดเดียวกัน
- **ภาพปก** AI คิดพาดหัวให้สี่แบบและวาดพื้นหลัง ตัวหนังสือโปรแกรมวางเอง จึงแก้ได้ทุกคำ ใช้ภาพของคุณเองก็ได้ บันทึกได้ครบทั้งสี่ขนาด
- **กำหนดคำอ่าน** บอกว่าชื่อหรือศัพท์อ่านว่าอย่างไร เสียงพากย์อ่านตามนั้น ตัวหนังสือบนจอยังเป็นคำเดิม แบรนด์จำไว้ใช้กับคลิปหน้าให้ด้วย
- **สองเสียง** ให้ AI เขียนบทพากย์เป็นสองคนคุยกัน หรือเลือกเสียงเองทีละฉาก
- **แผนภาพแบบใหม่** มีเส้นเวลา วงจร และชั้นซ้อนกัน กับฉากโค้ดที่เน้นบรรทัดที่กำลังอธิบาย
- **สารบัญ YouTube** พร้อมคัดลอกไปวางในคำอธิบายวิดีโอ ไม่ใช้ AI
- **แปลแล้วยาวเท่าเดิม** ถ้าแปลแล้วยาวเกิน บทถูกย่อให้ในขั้นตอนเดียวกัน
- **ขึ้นบรรทัดใหม่ไม่ผ่ากลางคำ** ใช้รายการคำไทย 26,000 คำ คำประสมและคำยืมจึงอยู่ครบคำ เพิ่มคำของคุณเองได้

### ใหม่ในรุ่น 0.11.0

- **คลิปยาวพอดีกับที่ตั้งไว้** ถ้าคลิปยาวเกิน โปรแกรมบอกว่าเกินเท่าไร กด *ย่อให้พอดี* แล้ว AI ย่อบทเฉพาะฉากที่ยาวที่สุดและพากย์ใหม่เฉพาะฉากนั้น ลองจริงกับคลิปยาว 108 วินาทีที่ตั้งไว้ 90 ได้ 89 วินาที ราคาไม่ถึง 1 บาท
- **แปลทั้งคลิป** จากไทยเป็นอังกฤษหรืออังกฤษเป็นไทย หัวข้อ ป้าย ซับ และบทพากย์ถูกแปลทั้งหมดเป็นโปรเจ็คใหม่ที่ใช้ภาพชุดเดิม คลิปต้นฉบับไม่เปลี่ยน
- **ไฟล์ซับ** บันทึกซับเป็น `.srt` ไปอัปโหลดคู่กับวิดีโอใน YouTube หรือ Facebook ไม่ใช้ AI
- **คลังภาพ** เก็บภาพที่ AI วาดแล้วไว้ใช้กับคลิปอื่น สีเปลี่ยนตามคลิปให้เอง ตอนทำคลิปสอน AI เลือกจากคลังก่อน จึงไม่ต้องจ่ายค่าวาดของเดิมซ้ำ
- **ตรวจข้อเท็จจริง** AI อ่านคลิปสอนทวนอีกรอบ ชี้ข้อที่ผิดหรือไม่แน่ใจพร้อมข้อความใหม่ให้เลือก ใส่ลิงก์ที่เชื่อถือได้ให้เทียบก็ได้ คุณตัดสินเองทีละข้อ
- **เสียงเบา ๆ** ตอนภาพโผล่และลูกศรไปถึงในคลิปสอนที่ทำใหม่ ปิดได้ในแท็บ *ทั้งคลิป*
- **แผนโพสต์มีคลิปสอนได้** เลือกได้ทีละหัวข้อว่าจะเป็นคลิปโปรโมตหรือคลิปสอน
- **Kit และผู้ช่วย AI อื่นสั่งคลิปสอนได้** ใช้ภาพ SVG ที่ผู้ช่วยเขียนมาหรือภาพในคลังของคุณ

### ใหม่ในรุ่น 0.10.0

- **คลิปสอนแบบแอนิเมชันล้วน** เลือก *คลิปสอน แอนิเมชันล้วน* แล้วบอกว่าอยากสอนเรื่องอะไร AI วางบทเรียน วาดภาพเคลื่อนไหวชุดเดียวใช้ทั้งคลิป แล้วเผยทีละขั้นตามเสียงพากย์ เห็นว่าอะไรส่งอะไรไปที่ไหน และกำลังพูดถึงชิ้นไหน ไม่ต้องมีภาพหรือคลิปของตัวเอง
- **ทุกภาพเป็น SVG ที่เก็บต้นฉบับได้** บันทึกทีละชิ้นหรือทั้งแผนภาพ ไปแก้ในโปรแกรม SVG ที่ใช้อยู่ แล้วนำกลับเข้ามา ทุกฉากที่ใช้ชิ้นนั้นเปลี่ยนตาม แก้ชิ้น ลูกศร และจังหวะในโปรแกรมเองได้โดยไม่ใช้ AI
- **คลิปยาวขึ้น** เลือกความยาวได้ถึง 90 วินาที 2 นาที และ 3 นาที
- ภาพที่ AI วาดในคลิปโปรโมตบันทึกเป็น SVG ได้ด้วย
- ซับจากบทพากย์ตัดตรงวรรคของประโยคก่อน จึงอ่านง่ายขึ้น
- แก้: ซับบางช่วงช่องว่างระหว่างคำหาย และจุดหรือเครื่องหมายคำถามไปขึ้นต้นบรรทัดใหม่
- แก้: คลิปที่เกิน 60 ฉาก ฉากส่วนเกินหายเมื่อเปิดใหม่ ตอนนี้โปรแกรมหยุดที่ 60 ฉากแล้วบอก ส่วนคลิปเดิมที่เกินเปิดได้ครบ

### ใหม่ในรุ่น 0.9.0

- **เสียงเดิมของคลิป** คลิปที่ใส่เข้ามามีเสียงของตัวเองแล้ว ปรับดังเบาได้ทีละฉาก และเบาลงเองตอนมีเสียงพากย์ คลิปที่ใส่ไว้ก่อนรุ่นนี้ต้องใส่ไฟล์อีกครั้งจึงจะมีเสียง
- **ซับจากเสียงพูด** AI ถอดคำพูดในคลิปเป็นซับที่ขึ้นตรงเวลา แก้ได้ทีละบรรทัด และในแชต AI ใช้คำพูดเลือกช่วงที่เหมาะของคลิปให้
- **วันโพสต์** หน้าแรกบอกว่าวันนี้ต้องโพสต์คลิปไหน พร้อมไฟล์วิดีโอและแคปชันให้คัดลอก ส่งแผนทั้งสัปดาห์เข้า Google Calendar, Outlook หรือปฏิทินของ Apple เป็นไฟล์ได้
- **สำรองข้อมูล** เก็บทุกโปรเจ็ค แบรนด์ ความจำของ AI แผนโพสต์ และสมุดค่าใช้จ่ายไว้ในไฟล์เดียว แล้วกู้ในเครื่องอื่นได้ ไฟล์นี้ไม่มีคีย์ AI
- แก้: บน Linux ไฟล์เสียงและเสียงพากย์แบบโมโนเบากว่าบน Windows
- แก้: กด *ทำคลิปนี้* ของหัวข้อที่เพิ่มเองในแผนโพสต์แล้วไม่ทำงาน
- แก้: ไฟล์งานจากรุ่นแรก ๆ ทับกันเองในหน้า *โปรเจ็ค*

### ใหม่ในรุ่น 0.8.0

- **แผนโพสต์ทั้งสัปดาห์** เลือกแบรนด์ แล้ว AI เสนอ 5 ถึง 7 หัวข้อ เลือกข้อที่ชอบ โปรแกรมทำเป็นโปรเจ็คให้ทีละคลิป
- **คลิปยาว** เลือกช่วงที่จะใช้จากคลิปยาวได้ ช่วงละไม่เกิน 30 วินาที และใช้หลายช่วงจากไฟล์เดียวได้ เดิมใช้ได้แค่ 30 วินาทีแรก
- **ซับทีละคำ** ตัวใหญ่ คำที่กำลังพูดเปลี่ยนสี แบบ TikTok และ Reels เปิดได้ในแท็บ *ทั้งคลิป*
- **จดผลโพสต์** กรอกยอดวิวของฉากเปิดแต่ละแบบ แล้ว AI จำไว้ใช้กับคลิปหน้า
- **สมุดค่าใช้จ่าย** ค่า AI รายเดือนและรายแบรนด์ ไม่หายเมื่อลบโปรเจ็ค และตั้งเพดานต่อเดือนได้
- **โปรเจ็คจำนวนมาก** ค้นหา กรองตามแบรนด์ และลบหลายรายการพร้อมกัน โปรเจ็คที่ลบอยู่ในถังขยะ 30 วัน
- แก้: คำประสมบางคำ เช่น ขั้นตอน ถูกตัดไปอยู่คนละบรรทัดหรือคนละซับ

### ใหม่ในรุ่น 0.7.2

- แก้: บน Linux ผู้ช่วย AI เช่น Kit สั่งทำคลิปแล้วได้ข้อความ "Admovio could not run" เพราะไม่ได้บอกว่าจอไหนใช้อยู่ ตอนนี้โปรแกรมหาจอเองได้ เครื่องที่ไม่มีจอจะใช้ `xvfb` ถ้าติดตั้งไว้

### ใหม่ในรุ่น 0.7.1

- ทุกโปรเจ็คแสดงค่า AI และปุ่ม *ลบ* ตลอด เดิมปุ่มโผล่เฉพาะตอนเอาเมาส์ชี้ที่การ์ด
- รายการโปรเจ็คล่าสุดทางซ้ายบอกค่า AI ของแต่ละโปรเจ็ค
- ลบโปรเจ็คที่เปิดอยู่ได้จากหน้าแก้คลิป ในแท็บ *ทั้งคลิป*

### ใหม่ในรุ่น 0.7.0

- **แบรนด์** เก็บชื่อ โลโก้ สี ฟอนต์ ช่องทางติดต่อ และเสียงพากย์ของแต่ละร้าน แล้วใช้กับทุกคลิปใหม่
- **ส่งออกสี่ขนาดในครั้งเดียว** แนวนอน แนวตั้ง 4:5 และจัตุรัส
- **ฉากเปิดหลายแบบ** ให้ AI คิดเพิ่มสามแบบ แล้วส่งออกครบทุกแบบไปลองว่าแบบไหนได้ผล
- **แคปชัน** AI เขียนแคปชันและแฮชแท็กให้ Facebook, Instagram, TikTok, YouTube และ LINE
- **ทำเป็นชุด** ใส่ตารางสินค้าจาก Excel, CSV หรือ Google Sheets ได้คลิปครบทุกแถว
- **แจ้งรุ่นใหม่** โปรแกรมถาม GitHub วันละครั้งว่ารุ่นล่าสุดคืออะไร ไม่ส่งข้อมูลของคุณ และปิดได้
- แก้: ซับทับกล่องข้อความในคลิปแนวตั้ง และ ๆ ไปขึ้นต้นบรรทัดใหม่

### ติดตั้ง

**Windows** 10 และ 11 (64 บิต): เปิด `Admovio-windows-x64.exe` ได้เลย ไม่ต้องติดตั้ง ไฟล์ยังไม่ได้เซ็นรับรอง เมื่อ Windows เตือนให้กด *ข้อมูลเพิ่มเติม* แล้วกด *เรียกใช้ต่อไป*

**Linux** Ubuntu 22.04, Linux Mint 21, Debian 12 ขึ้นไป (64 บิต): `sudo apt install ./admovio_amd64.deb`

ส่วนที่ใช้ AI ต้องมีคีย์ของคุณเองจาก [OpenRouter](https://openrouter.ai/keys) ส่วนอื่นใช้ได้ครบโดยไม่ต้องมีคีย์ · ตรวจไฟล์ที่โหลดได้จาก `SHA256SUMS`

ยังเป็นรุ่นแรก ๆ บน Windows ผ่านการทดสอบอัตโนมัติ แต่ยังไม่ได้ลองใช้งานจริงมากนัก ถ้าพบปัญหา [แจ้งได้ที่นี่](https://github.com/goragodwiriya/admovio/issues)
