**[What it does, with a clip you can try](https://goragodwiriya.github.io/admovio/en/)** · ภาษาไทยอยู่ด้านล่าง

Admovio makes short promo videos for people who don't edit video. Tell AI what clip you want, or pick one of 32 templates and type your own words. You get an MP4 in landscape, portrait, 4:5 or square.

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
