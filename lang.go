package main

import (
	"fmt"
	"sync/atomic"
)

// ข้อความฝั่ง Go ที่ผู้ใช้เห็น ใช้หลักเดียวกับ ui/lang.js: ข้อความไทยคือกุญแจ คำอังกฤษอยู่ใน en
// เพิ่มข้อความใหม่แล้วต้องเพิ่มที่นี่ด้วย มีเทสต์ตรวจให้

// english คือภาษาของหน้าจอ ตั้งตอนเปิดโปรแกรมและตอนผู้ใช้เปลี่ยนภาษา
var english atomic.Bool

func tr(s string, v ...any) string {
	if e, ok := en[s]; ok && english.Load() {
		s = e
	}
	if len(v) == 0 {
		return s
	}
	return fmt.Sprintf(s, v...)
}

// say คือข้อผิดพลาดที่แปลตอนแสดง ตัวที่ประกาศไว้ล่วงหน้าอย่าง errSlow จึงเปลี่ยนภาษาตามได้
type say struct {
	s string
	v []any
}

func (e *say) Error() string { return tr(e.s, e.v...) }

func bad(s string, v ...any) error { return &say{s, v} }

// น้ำเสียงตั้งต้นของเสียงพากย์ เลือกตามภาษาในคลิป ไม่ใช่ภาษาของหน้าจอ
const toneTH = "พูดภาษาไทยแบบคลิปแนะนำแอป น้ำเสียงเป็นมิตร ชัดถ้อยชัดคำ"
const toneEN = "Speak like a friendly app promo video, clear and natural"

var en = map[string]string{
	// ไฟล์และงาน
	"บันทึกไม่ได้":                                           "Could not save",
	"เลือกโฟลเดอร์เก็บวิดีโอ":                                "Choose a folder for the videos",
	"ไม่พบโฟลเดอร์ที่เลือก":                                  "The chosen folder was not found",
	"อ่านตารางนี้ไม่ได้ ใช้ไฟล์ .xlsx หรือ .csv":             "Could not read this table. Use an .xlsx or .csv file",
	"ตารางต้องมีหัวตารางหนึ่งแถว และสินค้าอย่างน้อยหนึ่งแถว": "The table needs one heading row and at least one product row",
	// รุ่นใหม่
	"ตรวจรุ่นใหม่ไม่ได้ ลองอีกครั้งเมื่อต่ออินเทอร์เน็ต":  "Could not check for a new version. Try again when you are online",
	"ไม่พบรุ่นที่ใหม่กว่านี้":                             "There is no newer version",
	"โหลดรุ่นใหม่ไม่สำเร็จ ลองอีกครั้ง":                   "Could not download the new version. Try again",
	"ไฟล์ที่โหลดมาไม่ตรงกับที่ประกาศไว้ จึงไม่ได้เก็บไว้": "The download does not match the published checksum, so it was not kept",
	"ชื่อไฟล์ไม่ถูกต้อง":                                  "The file name is not valid",
	"ไม่พบไฟล์ภาพ":                                        "The picture file was not found",
	"ไม่พบไฟล์ของงาน":                                     "The file for this job was not found",
	"เปิดไฟล์ไม่ได้ %s":                                   "Could not open the file %s",
	"ชื่อไฟล์ภาพไม่ถูกต้อง":                               "The picture file name is not valid",
	"ไม่พบไฟล์งานนี้ อาจถูกย้ายหรือลบไปแล้ว":              "This project was not found. It may have been moved or deleted",
	"ไม่รู้จักคำสั่ง %s":                                  "Unknown command %s",
	"ข้อมูลภาพในงานไม่ถูกต้อง":                            "The picture data in this project is not valid",
	"เปิดไฟล์นี้ไม่ได้ ไม่ใช่งานของ Admovio หรือไฟล์เสีย": "Could not open this file. It is not an Admovio project, or it is damaged",
	"ไฟล์งานเสียหรือใหญ่เกินไป":                           "The project file is damaged or too large",
	"ไฟล์งานไม่มีข้อมูลโปรเจ็กต์":                         "The file has no project data",
	"ไฟล์คลิปเสียหรือไม่รองรับ":                           "The clip is damaged or not supported",
	"ไม่พบภาพในคลิปนี้":                                   "No pictures were found in this clip",
	"อ่านไฟล์เสียงนี้ไม่ได้":                              "Could not read this sound file",
	"รหัสโปรเจ็คไม่ถูกต้อง":                               "The project ID is not valid",
	"รับไฟล์คลิปมาไม่ครบ ลองอีกครั้ง":                     "The video did not arrive complete. Try again",
	"ไฟล์คลิปใหญ่เกิน 8 GB":                               "The video is larger than 8 GB",
	"ไม่พบโปรเจ็คนี้ อาจถูกลบไปแล้ว":                      "This project was not found. It may have been deleted",
	// หน้าต่างเลือกไฟล์
	"งานวิดีโอ (*.admovio)": "Video project (*.admovio)",
	"วิดีโอ MP4 (*.mp4)":    "MP4 video (*.mp4)",
	"ภาพ JPEG (*.jpg)":      "JPEG picture (*.jpg)",
	"เปิดงาน":               "Open project",
	"บันทึก":                "Save",
	// ส่งออก
	"ไม่พบตัวเข้ารหัส H.264 ให้ติดตั้ง ffmpeg ก่อน":       "No H.264 encoder was found. Install ffmpeg first",
	"ที่เก็บไฟล์ไม่ถูกต้อง":                               "The file location is not valid",
	"ชื่อไฟล์ต้องลงท้ายด้วย .mp4":                         "The file name must end in .mp4",
	"ขนาดวิดีโอไม่ถูกต้อง":                                "The video size is not valid",
	"ยังไม่ได้เริ่มส่งออก":                                "The export has not started",
	"จำนวนภาพไม่ถูกต้อง":                                  "The number of frames is not valid",
	"ได้ภาพมาไม่ครบ":                                      "The frame is incomplete",
	"ตัวเข้ารหัสหยุดกลางทาง %s":                           "The encoder stopped partway. %s",
	"เข้ารหัสไม่สำเร็จ %s":                                "Encoding failed. %s",
	"ใช้: admovio --export งาน.admovio ออก.mp4 [h|v|p|s]": "Usage: admovio --export project.admovio out.mp4 [h|v|p|s]",
	// ไมโครโฟน
	"เปิดไมโครโฟนไม่ได้":                   "Could not open the microphone",
	"ไม่พบไมโครโฟน หรือโปรแกรมอื่นใช้อยู่": "No microphone was found, or another app is using it",
	"ไม่ได้อัดเสียงอยู่":                   "Nothing is being recorded",
	"ไม่ได้ยินเสียงจากไมโครโฟน":            "No sound came from the microphone",
	// หน้าเว็บ
	"ลิงก์ไม่ถูกต้อง ใช้ลิงก์ที่ขึ้นต้นด้วย https://":  "The link is not valid. Use one that starts with https://",
	"หน้าเว็บ %s ตอบช้าเกินไป":                         "The web page %s took too long to answer",
	"เปิดหน้าเว็บ %s ไม่ได้ %s":                        "Could not open the web page %s. %s",
	"หน้าเว็บ %s ตอบว่า %d ลองเปิดในเบราว์เซอร์ดูก่อน": "The web page %s answered %d. Try opening it in a browser first",
	"ลิงก์นี้ไม่ใช่หน้าเว็บ":                           "This link is not a web page",
	// kb
	"ตั้งค่า kb ไม่ถูกต้อง วางข้อความตั้งค่า MCP หรือคำสั่งที่ใช้เปิดเซิร์ฟเวอร์": "The kb setting is not valid. Paste the MCP setting, or the command that starts the server",
	"kb ไม่ตอบ ตรวจว่าเซิร์ฟเวอร์เปิดได้":                                         "The kb did not answer. Check that its server can start",
	"kb ตอบว่าทำไม่ได้ %s":                                             "The kb could not do this. %s",
	"เปิดเซิร์ฟเวอร์ kb ไม่ได้ %s":                                     "Could not start the kb server. %s",
	"เซิร์ฟเวอร์นี้ไม่มีเครื่องมือ knowledge_add และ knowledge_search": "This server does not have the tools knowledge_add and knowledge_search",
	"ยังไม่ได้เชื่อมต่อ kb":                                            "No kb is connected",
	// AI
	"AI ตอบช้าเกินไป ลองอีกครั้ง":                              "AI took too long to answer. Try again",
	"ยังไม่ได้ใส่คีย์ AI":                                      "No AI key has been added yet",
	"ต่อกับ OpenRouter ไม่ได้ ตรวจอินเทอร์เน็ตแล้วลองอีกครั้ง": "Could not reach OpenRouter. Check the internet connection and try again",
	"คีย์ AI ใช้ไม่ได้ ตรวจในหน้าตั้งค่า":                      "The AI key does not work. Check it in AI settings",
	"เงินใน OpenRouter ไม่พอ เติมเงินก่อน":                     "Not enough credit in OpenRouter. Add credit first",
	"เรียก AI ถี่เกินไป รอสักครู่แล้วลองอีกครั้ง":              "Too many AI requests. Wait a moment and try again",
	"AI ตอบว่าทำไม่ได้ (%d) %s":                                "AI could not do this (%d) %s",
	"คำตอบจาก AI ไม่สมบูรณ์ ลองอีกครั้ง":                       "The answer from AI is incomplete. Try again",
	"AI ไม่ได้ตอบอะไรกลับมา ลองอีกครั้ง":                       "AI sent nothing back. Try again",
	"คำตอบยาวเกินไป ลองลดรายละเอียดแล้วสั่งใหม่":               "The answer is too long. Ask for less detail and try again",
	"AI ปฏิเสธคำขอนี้ ลองเปลี่ยนคำ":                            "AI refused this request. Try different words",
	"บทพากย์ว่างหรือยาวเกินไป":                                 "The narration is empty or too long",
	"รับเสียงมาไม่ครบ ลองอีกครั้ง":                             "The sound did not arrive in full. Try again",
	"AI ไม่ได้ส่งเสียงกลับมา ลองอีกครั้ง":                      "AI sent no sound back. Try again",
	"ว่าง": "Empty",
	// สำรองข้อมูลและปฏิทิน
	"ไฟล์สำรอง (*.zip)": "Backup (*.zip)",
	"เลือกไฟล์สำรอง":    "Choose a backup file",
	"ปฏิทิน (*.ics)":    "Calendar (*.ics)",
	"โมเดลนี้รับแบบคำตอบของโปรแกรมไม่ได้ เลือกโมเดลอื่นในหน้าตั้งค่า": "This model can't answer in the format the app needs. Choose another model in Settings",
	"ภาพ SVG (*.svg)":      "SVG image (*.svg)",
	"เอกสาร PDF (*.pdf)":   "PDF document (*.pdf)",
	"คิวส่งออกยังไม่เสร็จ": "The export queue isn't finished",
	"เหลืออีก %d ไฟล์ ปิดแล้วจะทำต่อเมื่อเปิดโปรแกรมครั้งหน้า ปิดเลยไหม": "%d files are left. If you close Admovio now, it picks them up again the next time you open it. Close anyway?",
	"ชื่อไฟล์ต้องลงท้ายด้วย %s": "The file name must end with %s",
	"ไฟล์ซับ (*.srt)":           "Subtitles (*.srt)",
	"ไฟล์นี้ไม่ใช่ไฟล์สำรองของ Admovio หรือไฟล์เสีย":     "This is not an Admovio backup, or the file is damaged",
	"ไฟล์สำรองนี้มาจากรุ่นที่ใหม่กว่า อัปเดตโปรแกรมก่อน": "This backup is from a newer version. Update Admovio first",
	"เลือกไฟล์สำรองก่อน":                                 "Choose a backup file first",
	// เอกสารและภาพปก
	"ไฟล์นี้เป็นแบบเก่าหรือมีรหัสผ่าน เปิดใน Word หรือ PowerPoint แล้วบันทึกเป็น .docx หรือ .pptx ก่อน": "This file is in an old format or has a password. Open it in Word or PowerPoint and save it as .docx or .pptx first",
	"เปิดเอกสารนี้ไม่ได้ ไฟล์อาจเสีย":                                                                   "This document could not be opened. The file may be damaged",
	"ใช้ไฟล์ .pdf, .docx, .pptx, .txt หรือ .md":                                                         "Use a .pdf, .docx, .pptx, .txt or .md file",
	"เอกสารนี้ไม่มีข้อความให้อ่าน":                                                                      "This document has no text to read",
	"โน้ตผู้บรรยาย":        "Speaker notes",
	"เอกสารใหญ่เกิน 80 MB": "The document is larger than 80 MB",
	"เสียงที่ให้คนพูดต้องยาวไม่เกิน %d วินาที":                                 "The line to speak can be up to %d seconds long",
	"ทำคลิปคนพูดไม่สำเร็จ %s":                                                  "The talking clip could not be made. %s",
	"OpenRouter กันเงินไว้ให้งานที่ยังทำอยู่ รอให้งานนั้นเสร็จแล้วลองอีกครั้ง": "OpenRouter is holding credit for a job that is still running. Wait for it to finish, then try again",
	"บอกก่อนว่าอยากได้ภาพอะไร":                                                 "Say what the picture should show first",
	"AI ไม่ได้ส่งภาพกลับมา ลองอีกครั้ง":                                        "AI sent no picture back. Try again",
	"ข้อมูลเสียงไม่ถูกต้อง":                                                    "The sound data is not valid",
	"ชิ้นส่วนของคลิปยาวหายไป ลองส่งออกอีกครั้ง":                                "A part of the long video is missing. Export it again",
	"ต่อคลิปไม่สำเร็จ %s":                                                      "The clips could not be joined. %s",
}
