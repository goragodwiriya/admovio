**[What it does, with a clip you can try](https://goragodwiriya.github.io/admovio/en/)** · ภาษาไทยอยู่ด้านล่าง

Admovio makes short promo videos for people who don't edit video. Tell AI what clip you want, or pick one of 32 templates and type your own words. You get an MP4, landscape or portrait.

## New in 0.6.0

- **Projects.** Every clip is saved on its own. Open one later, change it and export it again. Each project shows its real AI cost.
- **Web pages.** Put a link in the chat and AI reads the page to plan the clip. With Chrome or Edge installed, it uses real pictures of the page.
- **Memory.** AI remembers what you tell it and learns from finished clips. You can see, delete or switch it off, and connect your own knowledge base over MCP.
- AI plans at least five scenes, so clips are no longer too short.
- Fixed: after a successful export the app said that the export had failed. The MP4 was complete.
- Fixed: a browser frame appeared around photos, and subtitles covered the text of full-screen scenes.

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

Admovio เป็นโปรแกรมทำวิดีโอสั้นสำหรับคนที่ตัดต่อไม่เป็น เล่าให้ AI ฟังว่าอยากได้คลิปอะไร หรือเลือกจาก 32 แม่แบบแล้วใส่ข้อความเอง ได้ไฟล์ MP4 แนวนอนหรือแนวตั้ง

### ใหม่ในรุ่น 0.6.0

- **โปรเจ็ค** ทุกคลิปถูกเก็บให้เอง เปิดมาแก้แล้วส่งออกใหม่ทีหลังได้ แต่ละโปรเจ็คบอกค่า AI ที่จ่ายจริง
- **หน้าเว็บ** วางลิงก์ในแชต AI อ่านหน้านั้นมาวางเรื่อง ถ้ามี Chrome หรือ Edge จะใช้ภาพหน้าเว็บจริงในคลิปด้วย
- **ความจำ** AI จำสิ่งที่คุณบอกและเรียนรู้จากคลิปที่ทำเสร็จ ดู ลบ หรือปิดได้ และเชื่อม kb ของคุณผ่าน MCP ได้
- AI วางเรื่องอย่างน้อยห้าฉาก คลิปจึงไม่สั้นเกินไป
- แก้: ส่งออกสำเร็จแต่โปรแกรมบอกว่าไม่สำเร็จ ทั้งที่ไฟล์ MP4 ครบ
- แก้: กรอบเบราว์เซอร์ขึ้นบนภาพถ่าย และซับทับข้อความของฉากเต็มจอ

### ติดตั้ง

**Windows** 10 และ 11 (64 บิต): เปิด `Admovio-windows-x64.exe` ได้เลย ไม่ต้องติดตั้ง ไฟล์ยังไม่ได้เซ็นรับรอง เมื่อ Windows เตือนให้กด *ข้อมูลเพิ่มเติม* แล้วกด *เรียกใช้ต่อไป*

**Linux** Ubuntu 22.04, Linux Mint 21, Debian 12 ขึ้นไป (64 บิต): `sudo apt install ./admovio_amd64.deb`

ส่วนที่ใช้ AI ต้องมีคีย์ของคุณเองจาก [OpenRouter](https://openrouter.ai/keys) ส่วนอื่นใช้ได้ครบโดยไม่ต้องมีคีย์ · ตรวจไฟล์ที่โหลดได้จาก `SHA256SUMS`

ยังเป็นรุ่นแรก ๆ บน Windows ผ่านการทดสอบอัตโนมัติ แต่ยังไม่ได้ลองใช้งานจริงมากนัก ถ้าพบปัญหา [แจ้งได้ที่นี่](https://github.com/goragodwiriya/admovio/issues)
