// สร้าง ui/words.js จากรายการคำของ PyThaiNLP: node packaging/thai-words.mjs words_th.txt ui/words.js
// words_th.txt อยู่ที่ https://github.com/PyThaiNLP/pythainlp โฟลเดอร์ pythainlp/corpus สัญญาอนุญาต CC0-1.0
// เก็บเฉพาะคำที่ตัวตัดคำของเบราว์เซอร์ (ICU) ผ่ากลาง: คำที่ได้เศษซึ่งไม่ใช่คำ และคำประสมสองถึงสามส่วนที่สั้น คำประสมยาวปล่อยให้ตัดได้ เพราะคนอ่านยังเข้าใจ
import fs from'node:fs';
const set=new Set(fs.readFileSync(process.argv[2],'utf8').split('\n').map(x=>x.trim()).filter(Boolean));
const seg=new Intl.Segmenter('th',{granularity:'word'}),P=w=>[...seg.segment(w)].map(x=>x.segment);
const PRE=/^(การ|ความ|ผู้|นัก|น่า|ชาว)/;// คำนำหน้าเหล่านี้โปรแกรมต่อกับคำถัดไปเองเสมอ
const ok=[...set].filter(w=>{if(!/^[ก-๎]+$/.test(w)||w.length>16)return false;const p=P(w),bad=p.some(x=>!set.has(x));return p.length>1&&(bad?p.length<6:p.length<4&&w.length<=10&&!PRE.test(w))}).sort();
let prev='',out='';for(const w of ok){let n=0;while(n<35&&n<prev.length&&n<w.length&&prev[n]===w[n])n++;out+=n.toString(36)+w.slice(n);prev=w}
fs.writeFileSync(process.argv[3],`// รายการคำไทยที่ตัวตัดคำของเบราว์เซอร์ผ่ากลาง ใช้ต่อกลับไม่ให้ขึ้นบรรทัดใหม่กลางคำ มาจาก words_th ของ PyThaiNLP (CC0-1.0) กรองด้วย packaging/thai-words.mjs\n// อักษรหน้าแต่ละคำคือจำนวนตัวอักษรที่เหมือนคำก่อนหน้า เป็นเลขฐาน 36\nconst THAIW='${out}';\n`);
console.log(ok.length,'คำ');
