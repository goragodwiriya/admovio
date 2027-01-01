**[What it does, with a clip you can try](https://goragodwiriya.github.io/admovio/en/)** · ภาษาไทยอยู่ด้านล่าง

Admovio makes short promo videos for people who don't edit video. Tell AI what clip you want, or pick one of 32 templates and type your own words. You get an MP4 in landscape, portrait, 4:5 or square.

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
