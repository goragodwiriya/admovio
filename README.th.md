# Admovio

[English](README.md) · **ภาษาไทย**

โปรแกรมทำวิดีโอสั้นบน Windows และ Linux สำหรับคนที่ตัดต่อไม่เป็น คุยกับ AI ในแชต แล้ว AI วางเรื่อง เขียนบท ทำฉาก วาดภาพประกอบเคลื่อนไหว และแก้ให้ตามสั่ง ไม่ใช้ AI ก็ทำจากแม่แบบได้ ได้ไฟล์เป็น MP4

**[หน้าเว็บ มีคลิปให้ลองทำ](https://goragodwiriya.github.io/admovio/)** · [โหลดรุ่นล่าสุด](https://github.com/goragodwiriya/admovio/releases/latest)

![คลิปร้านกาแฟในหน้าแก้คลิปของ Admovio มีแชตอยู่ทางขวา](docs/site/th/edit.webp)

## ติดตั้ง

| ระบบ | วิธี |
|---|---|
| Windows 10 และ 11 (64 บิต) | เปิด [Admovio-windows-x64.exe](https://github.com/goragodwiriya/admovio/releases/latest/download/Admovio-windows-x64.exe) ได้เลย ไม่ต้องติดตั้ง ไฟล์ยังไม่ได้เซ็นรับรอง เมื่อ Windows เตือนให้กด *ข้อมูลเพิ่มเติม* แล้วกด *เรียกใช้ต่อไป* ต้องมี WebView2 ซึ่งมากับ Windows 11 และ Windows 10 ที่อัปเดตแล้ว |
| Ubuntu 22.04, Linux Mint 21, Debian 12 ขึ้นไป (64 บิต) | โหลด [admovio_amd64.deb](https://github.com/goragodwiriya/admovio/releases/latest/download/admovio_amd64.deb) แล้วรัน `sudo apt install ./admovio_amd64.deb` |

หน้าจอมีภาษาไทยและอังกฤษ เปลี่ยนได้ที่ปุ่มมุมซ้ายล่าง ส่วนภาษาในคลิปเลือกแยกต่างหาก

## AI ค่าใช้จ่าย และข้อมูลของคุณ

- AI ทำงานผ่าน [OpenRouter](https://openrouter.ai) ด้วยคีย์ของคุณเอง โปรแกรมบอกราคาประมาณก่อน และหยุดเมื่อคลิปหนึ่งเกินเพดานที่ตั้งไว้ (เริ่มที่ 10 บาท)
- เมื่อใช้ AI เรื่องที่เล่า บท และข้อความในฉากถูกส่งไปที่ OpenRouter และผู้ให้บริการโมเดล ภาพที่แนบในแชตถูกย่อแล้วส่งไปด้วย เว้นแต่เอาเครื่องหมายที่ *ส่งภาพให้ AI ดู* ออก
- ถ้าไม่ใช้ AI ไม่มีอะไรออกจากเครื่อง วิดีโอสร้างในเครื่องของคุณเสมอ
- คีย์อยู่ในโฟลเดอร์ค่าตั้งของผู้ใช้ บน Windows เข้ารหัสไว้กับบัญชีของคุณ บน Linux อยู่ในไฟล์ที่คุณอ่านได้คนเดียว
- ไฟล์งานเก็บภาพต้นฉบับไว้ ถ้าปิดข้อมูลในภาพแล้วจะส่งให้คนอื่น ให้ส่งไฟล์ MP4 ไม่ใช่ไฟล์งาน

## ให้ Kit หรือผู้ช่วย AI อื่นสั่งงาน

`admovio mcp` เป็นเซิร์ฟเวอร์ MCP แบบ stdio มีเครื่องมือ `preview_video` `create_video` และ `read_project`

```json
{"mcpServers": {"admovio": {"command": "/usr/bin/admovio", "args": ["mcp"]}}}
```

วิธีสร้างจากโค้ด โครงสร้างไฟล์ และวิธีออกรุ่นใหม่อยู่ใน [README ภาษาอังกฤษ](README.md#build)

## สัญญาอนุญาต

MIT ดู [LICENSE](LICENSE) ฟอนต์และไลบรารีดู [THIRD_PARTY.md](THIRD_PARTY.md) ภาพถ่ายใน `docs/site/pic` มาจากคลังรูปของ [Kit](https://github.com/goragodwiriya/kit)
