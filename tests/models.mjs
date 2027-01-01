// ก่อนออกรุ่น: ส่งคำขอสั้น ๆ ทุกแบบคำตอบใน ui/model.js ไปยังโมเดลจริงที่ตั้งมาให้ เสียเงินจริงราว 1 ถึง 3 บาท จึงไม่อยู่ใน CI
// OPENROUTER_API_KEY=... node tests/models.mjs <โปรแกรมที่ build ด้วย -tags dev> [ชื่อแบบ,ชื่อแบบ]
process.env.ADMOVIO_WAIT||='600000';
const{open,finish}=await import('./chrome.mjs');const MAX=10; // บาท เกินนี้หยุด
if(!process.env.OPENROUTER_API_KEY){console.error('ต้องตั้ง OPENROUTER_API_KEY');process.exit(2)}
const u=await open(),only=process.argv[3]?.split(','),all=await u.run(`return Object.keys(SHAPES)`);let cost=0,bad=0;
const say=r=>{cost+=r.baht;if(!r.ok)bad++;console.log(r.ok?'ใช้ได้ ':'ใช้ไม่ได้',r.k.padEnd(10),r.model,r.baht.toFixed(3),'บาท',r.ok?'':r.why)};
for(const k of[...all,'voice']){if(only&&!only.includes(k))continue;if(cost>MAX){console.error(`เกิน ${MAX} บาท หยุด`);bad++;break}say(await u.run(`const r=await ${k==='voice'?'probeVoice()':`probeShape('${k}')`};return{...r,baht:thb(r.cost)}`))}
console.log(`รวม ${cost.toFixed(2)} บาท`,bad?`ใช้ไม่ได้ ${bad} แบบ`:'ใช้ได้ทุกแบบ');finish(bad?1:0);
