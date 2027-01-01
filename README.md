# Admovio

โปรแกรมทำวิดีโอสั้นบน Windows และ Linux สำหรับคนที่ตัดต่อไม่เป็น คุยกับ AI ในแชต แล้ว AI วางเรื่อง เขียนบท ทำฉาก วาดภาพประกอบเคลื่อนไหว และแก้ให้ตามสั่ง ได้เป็น MP4 ไม่ใช้ AI ก็ทำจากแม่แบบได้ หน้าจอมีภาษาไทยและอังกฤษ เปลี่ยนได้ที่ปุ่มมุมซ้ายล่าง ส่วนภาษาในคลิปเลือกแยกต่างหาก

## สร้างจากโค้ด

ต้องมี Go 1.27.5 และบน Linux ต้องมี `libgtk-3-dev libwebkit2gtk-4.1-dev ffmpeg`

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.4   # ใช้ทำไฟล์ Windows
packaging/build.sh linux      # dist/admovio_*_amd64.deb
packaging/build.sh windows    # dist/Admovio-*-windows-x64.exe
go test -tags dev,webkit2_41 .
go build -tags dev,webkit2_41 -o dist/admovio-dev . && node tests/ui.mjs dist/admovio-dev && node tests/lang.mjs dist/admovio-dev   # ทดสอบหน้าจอและสองภาษา ใช้ Chrome
```

## ให้ Kit หรือผู้ช่วย AI อื่นสั่งงาน

`admovio mcp` เป็นเซิร์ฟเวอร์ MCP แบบ stdio มีเครื่องมือ `preview_video` `create_video` และ `read_project`

```json
{"mcpServers": {"admovio": {"command": "/usr/bin/admovio", "args": ["mcp"]}}}
```

## โครงสร้าง

| ไฟล์ | หน้าที่ |
|---|---|
| `ui/scene.js` | วาดฉาก ใช้ทั้งตัวอย่างและไฟล์จริง |
| `ui/themes.js` | สไตล์ แบบฉาก และแม่แบบทั้งคลิป เพิ่มแม่แบบใหม่ที่ `TEMPLATES` เพิ่มชื่อใน `mcp.go` และคำอังกฤษใน `ui/lang.js` |
| `ui/svgmove.js` | SVG เคลื่อนไหวแบบ SMIL และ CSS ทีละเฟรม |
| `ui/export.js` | เสียง เพลงในตัว และการส่งออก MP4 |
| `ui/ai.js` | แชตกับ AI วางเรื่อง แก้ฉาก วาด SVG เสียงพากย์ และงานจาก MCP |
| `ui/app.js` | หน้าจอ |
| `ui/lang.js` `lang.go` | คำอังกฤษของทุกข้อความ ใช้ข้อความไทยในโค้ดเป็นกุญแจ เพิ่มข้อความใหม่แล้วต้องเพิ่มที่นี่ เทสต์จะเตือนถ้าลืม |
| `encode.go` `yuv.go` | ส่งภาพให้ ffmpeg (Linux) |
| `ai.go` | เรียก OpenRouter และเก็บคีย์ |
| `mcp.go` | เซิร์ฟเวอร์ MCP |
