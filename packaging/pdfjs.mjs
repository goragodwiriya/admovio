// คัดลอก pdf.js จากแพ็กเกจ npm ไปไว้ใน ui/vendor: node packaging/pdfjs.mjs <โฟลเดอร์ package ของ pdfjs-dist ที่แตกไว้>
// แก้ต้นฉบับจุดเดียว ให้ getTextContent บอก ActualText ของช่วงข้อความด้วย PDF ไทยจาก Chrome, Google Docs และ LibreOffice
// เก็บข้อความจริงไว้ที่นั่น ไม่อ่านแล้ววรรณยุกต์หาย ถ้าหาจุดที่ต้องแก้ไม่เจอในรุ่นใหม่ สคริปต์จะหยุด
import fs from'node:fs';import path from'node:path';
const from=process.argv[2],to=new URL('../ui/vendor/',import.meta.url),read=f=>fs.readFileSync(path.join(from,f),'utf8'),v=/pdfjsVersion = (\S+)/.exec(read('legacy/build/pdf.worker.min.mjs'))?.[1]||'?';
const was='null;w.items.push({type:"beginMarkedContentProps",id:',now='null,$at=y[1]instanceof Dict?y[1].get("ActualText"):null;w.items.push({type:"beginMarkedContentProps",actualText:"string"==typeof $at?stringToPDFString($at):null,id:',w=read('legacy/build/pdf.worker.min.mjs');
if(w.split(was).length!==2)throw Error(`pdf.js ${v}: หาจุดที่ต้องแก้ไม่เจอ ดูตัวแปรรอบ beginMarkedContentProps แล้วแก้ในสคริปต์นี้`);
fs.writeFileSync(new URL('pdf.js',to),read('legacy/build/pdf.min.mjs'));
fs.writeFileSync(new URL('pdf.worker.js',to),`/* Modified for Admovio by packaging/pdfjs.mjs: getTextContent also reports the ActualText of marked content */\n${w.replace(was,()=>now)}`);
fs.copyFileSync(path.join(from,'LICENSE'),new URL('pdf-LICENSE.txt',to));console.log('pdf.js',v);
