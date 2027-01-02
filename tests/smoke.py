"""เปิดโปรแกรมจริง สั่งผ่าน MCP ให้ดูตัวอย่างและสร้าง MP4 แล้วตรวจไฟล์ ใช้ทั้ง Windows และ Linux
python tests/smoke.py <โปรแกรม> <โฟลเดอร์ผลลัพธ์>"""
import base64, json, math, os, pathlib, struct, subprocess, sys, wave, zlib

exe, out = str(pathlib.Path(sys.argv[1]).resolve()), pathlib.Path(sys.argv[2]).resolve()
out.mkdir(parents=True, exist_ok=True)
sys.stdout.reconfigure(encoding="utf-8")
env = dict(os.environ, ADMOVIO_HOME=str(out / "home"))


def png(path, w, h):
    row = lambda y: b"\0" + b"".join(bytes((x * 255 // w, y * 255 // h, 160)) for x in range(w))
    chunk = lambda t, d: struct.pack(">I", len(d)) + t + d + struct.pack(">I", zlib.crc32(t + d))
    path.write_bytes(b"\x89PNG\r\n\x1a\n" + chunk(b"IHDR", struct.pack(">IIBBBBB", w, h, 8, 2, 0, 0, 0)) + chunk(b"IDAT", zlib.compress(b"".join(map(row, range(h))))) + chunk(b"IEND", b""))


def tone(path):
    with wave.open(str(path), "wb") as f:
        f.setparams((1, 2, 24000, 0, "NONE", ""))
        f.writeframes(b"".join(struct.pack("<h", int(9000 * math.sin(i / 12))) for i in range(48000)))


png(out / "จอ 1.png", 900, 600)
tone(out / "เสียง.wav")
(out / "home").mkdir(exist_ok=True)
(out / "home" / "brands.json").write_text(json.dumps({"list": [{"id": "aaaaaa", "name": "ร้านทดสอบ", "link": "Line @test", "pri": "#5b3a1e", "acc": "#f2b84b"}]}), encoding="utf-8")
p = subprocess.Popen([exe, "mcp"], stdin=subprocess.PIPE, stdout=subprocess.PIPE, env=env)
n = 0


def call(method, **params):
    global n
    n += 1
    p.stdin.write((json.dumps({"jsonrpc": "2.0", "id": n, "method": method, "params": params}) + "\n").encode())
    p.stdin.flush()
    r = json.loads(p.stdout.readline().decode())
    assert r["id"] == n and "result" in r, r
    return r["result"]


print(call("initialize", protocolVersion="2025-06-18")["serverInfo"])
video = dict(name="คิวดี", primary="#0b7285", music="bright", subtitles=True, scenes=[
    dict(type="hook", title="รอคิวนานไหม", voice="เคยยืนรอคิวนานไหม", sec=2, sound=str(out / "เสียง.wav")),
    dict(type="screen", title="เห็นทุกคิวในจอเดียว", media=str(out / "จอ 1.png"), zoom=[.5, .5, .4, .4], sec=3),
    dict(type="screen", title="SVG จาก Laisen", media=str(pathlib.Path(__file__).with_name("laisen.svg").resolve()), sec=2),
    dict(type="cta", title="ลองใช้ฟรี", sub="example.com", sec=2)])
r = call("tools/call", name="preview_video", arguments=video)
assert not r.get("isError"), r
(out / "preview.jpg").write_bytes(base64.b64decode(r["content"][0]["data"]))
pic = str(out / "จอ 1.png")
r = call("tools/call", name="preview_video", arguments=dict(name="คิวดี", template="tech", scenes=[
    dict(type="full", title="ภาพเต็มจอ", media=pic), dict(type="duo", title="สองภาพ", media=pic, media2=pic),
    dict(type="steps", title="เริ่มใช้", items=["โหลด", "สมัคร", "ใช้เลย"]), dict(type="cards", title="ช่วยอะไร", items=["เร็ว: ไม่ต้องรอ", "ง่าย: ใช้ได้ทันที"]),
    dict(type="chat", items=["ใช้ยากไหม", "ไม่ยากเลย"]), dict(type="chart", title="ผู้ใช้", items=["ม.ค.: 40", "ก.พ.: 90"]),
    dict(type="table", title="เมนูขายดี", items=["เมนู | ราคา", "ลาเต้ | 65", "ชาเขียวนม | 55"], voice="ลาเต้ราคาหกสิบห้าบาท", data="R1C2 @ หกสิบห้า"),
    dict(type="quote", title="ใช้ดีมาก", sub="ร้านตัวอย่าง"), dict(type="price", title="รายเดือน", sub="99 บาท", items=["ใช้ได้ทุกฟีเจอร์"])]))
assert not r.get("isError"), r
(out / "templates.jpg").write_bytes(base64.b64decode(r["content"][0]["data"]))
r = call("tools/call", name="preview_video", arguments=dict(name="เมนูใหม่", brand="ร้านทดสอบ", direction="s", scenes=video["scenes"]))
assert not r.get("isError"), r
(out / "brand.jpg").write_bytes(base64.b64decode(r["content"][0]["data"]))
r = call("tools/call", name="preview_video", arguments=dict(name="x", brand="ไม่มี", scenes=video["scenes"]))
assert r.get("isError") and "ร้านทดสอบ" in r["content"][0]["text"], r
# คลิปสอน: ชิ้นส่วนเป็น SVG ในคำขอและไฟล์ รหัสชิ้นที่ผิดต้องบอกกลับ และได้ไฟล์ซับ
svg = '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 200 200"><rect x="30" y="30" width="140" height="140" rx="20" fill="#0b7285"><animate attributeName="opacity" values="1;.5;1" dur="1s" repeatCount="indefinite"/></rect></svg>'
teach = dict(name="nginx", kind="teach", about="nginx รับคำขออย่างไร", length=15, direction="h", parts=[
    dict(id="web", label="เบราว์เซอร์", col=1, row=1, svg=svg), dict(id="srv", label="nginx", col=2, row=1, media=str(pathlib.Path(__file__).with_name("laisen.svg").resolve()))], scenes=[
    dict(type="hook", title="ใครตอบเรา", voice="กดเข้าเว็บแล้วใครเป็นคนตอบ", sec=3),
    dict(type="board", title="ด่านหน้า", beats=[dict(say="เบราว์เซอร์ส่งคำขอออกไป", show=["web"]), dict(say="nginx เป็นคนรับ", show=["web", "srv"], focus=["srv"], flow=[{"from": "web", "to": "srv", "label": "ขอหน้าเว็บ"}])])])
r = call("tools/call", name="preview_video", arguments=teach)
assert not r.get("isError"), r
(out / "teach.jpg").write_bytes(base64.b64decode(r["content"][0]["data"]))
r = call("tools/call", name="preview_video", arguments=dict(teach, scenes=[dict(type="board", title="x", beats=[dict(say="x", show=["ngnix"])])]))
assert r.get("isError") and "ngnix" in r["content"][0]["text"] and "web, srv" in r["content"][0]["text"], r
r = call("tools/call", name="create_video", arguments=dict(teach, output=str(out / "คลิปสอน.mp4"), subtitle_file=True, overwrite=True))
print(r["content"][0]["text"])
assert not r.get("isError") and (out / "คลิปสอน.mp4").stat().st_size > 30000, r
srt = (out / "คลิปสอน.srt").read_text(encoding="utf-8")
assert srt.startswith("1\n00:00:0") and "nginx เป็นคนรับ" in srt, srt
for d in "hvps":
    f = out / f"คลิป {d}.mp4"
    r = call("tools/call", name="create_video", arguments=dict(video, direction=d, output=str(f), overwrite=True))
    text = r["content"][0]["text"]
    print(text)
    assert not r.get("isError") and f.stat().st_size > 50000
    info = json.loads(text.splitlines()[-1])
    assert info["frames"] == 270 and info["drawn"] >= 180, info  # ฉาก SVG ต้องวาดใหม่ทุกเฟรม
    if os.name == "nt":
        assert info["codec"] == "webcodecs", info  # ต้องไม่พึ่ง ffmpeg
    b = f.read_bytes()
    assert b"avc1" in b and b"mp4a" in b and b[4:8] == b"ftyp"
# ต่อสองงานที่เพิ่งทำเป็นคลิปยาว ครั้งที่สองเปลี่ยนแค่ชื่อบท เนื้อคลิปต้องไม่ถูกวาดใหม่
join = dict(name="เรื่องยาว", projects=[str(out / "คลิป h.admovio"), str(out / "คลิปสอน.admovio")], intro=dict(title="เรื่องยาว", sec=2), end=dict(title="ขอบคุณ", sec=2), subtitle_file=True, output=str(out / "คลิปยาว.mp4"), overwrite=True)
for titles, drawn in ((["หนึ่ง", "สอง"], 4), (["หนึ่ง", "ชื่อใหม่"], 0)):
    r = call("tools/call", name="join_videos", arguments=dict(join, titles=titles))
    text = r["content"][0]["text"]
    print(text)
    assert not r.get("isError"), r
    info = json.loads(text.splitlines()[-1])
    assert info["parts"] == 4 and info["drawn_parts"] == drawn and info["frames"] > 600, info
    if os.name == "nt":
        assert info["codec"] == "web", info
b = (out / "คลิปยาว.mp4").read_bytes()
assert b"avc1" in b and b"mp4a" in b and b[4:8] == b"ftyp"
assert "nginx เป็นคนรับ" in (out / "คลิปยาว.srt").read_text(encoding="utf-8")
if os.name != "nt":
    # ผู้ช่วย AI บางตัวไม่ส่ง DISPLAY มา โปรแกรมต้องหาจอเอง หรือใช้ xvfb
    p.stdin.close()
    p.wait(10)
    p = subprocess.Popen([exe, "mcp"], stdin=subprocess.PIPE, stdout=subprocess.PIPE, env={k: v for k, v in env.items() if k not in ("DISPLAY", "WAYLAND_DISPLAY", "XAUTHORITY")})
    r = call("tools/call", name="create_video", arguments=dict(video, output=str(out / "ไม่มี DISPLAY.mp4"), overwrite=True))
    print(r["content"][0]["text"].splitlines()[0])
    assert not r.get("isError"), r
p.stdin.close()
assert p.wait(10) == 0
print("ผ่าน")
