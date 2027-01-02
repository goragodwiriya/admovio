/* ---------- ปุ่มและคำบรรยายของแอปที่บังคลิปแนวตั้ง ---------- */
/* ค่าโดยประมาณบนภาพ 1080 x 1920 ของโพสต์ปกติ แต่ละแหล่งให้ตัวเลขไม่ตรงกันและแอปเปลี่ยนได้ จึงบอกผู้ใช้ว่าเป็นค่าประมาณ
   top แถบบน bot แถบชื่อกับแคปชัน side แถวปุ่มด้านขวา ตั้งแต่ from ลงมาถึงแถบล่าง */
const ZONES={tiktok:{n:'TikTok',top:110,bot:320,side:120,from:860},reels:{n:'Reels',top:210,bot:310,side:84,from:1010},shorts:{n:'Shorts',top:120,bot:300,side:96,from:900}};
const zoneBox=k=>{const z=ZONES[k];return[[0,0,1080,z.top],[1080-z.side,z.from,1080,1920-z.bot],[0,1920-z.bot,1080,1920]]};
// แอปที่บังกรอบ r (หน่วยของภาพแนวตั้ง) เกินครึ่งตัวอักษร แตะขอบนิดเดียวไม่นับ
const zoneHit=(r,z)=>Object.keys(ZONES).filter(k=>zoneBox(k).some(b=>{const w=Math.min(r[2],b[2])-Math.max(r[0],b[0]),h=Math.min(r[3],b[3])-Math.max(r[1],b[1]);return w>z*.6&&h>z*.3}));
let zone='';
const zoneDraw=(cv,k)=>{const g=cv.getContext('2d'),z=ZONES[k];g.save();g.setTransform(cv.width/1080,0,0,cv.height/1920,0,0);g.fillStyle='#e0314b55';for(const[a,b,c,d]of zoneBox(k))g.fillRect(a,b,c-a,d-b);const x=1080-z.side/2,n=4,y0=z.from+70,gap=(1920-z.bot-60-y0)/(n-1);g.fillStyle='#ffffffd9';for(let i=0;i<n;i++)disc(g,x,y0+gap*i,Math.min(34,z.side*.36),'#ffffffd9');const y=1920-z.bot+56;box(g,50,y,300,34,17,'#ffffffd9');box(g,50,y+62,720,28,14,'#ffffffa6');box(g,50,y+108,520,28,14,'#ffffffa6');g.restore()};
const zoneSel=()=>`<select id="zn" aria-label="${tr('ดูส่วนที่ปุ่มของแอปบัง')}" title="${tr('ค่าโดยประมาณ แอปเปลี่ยนตำแหน่งปุ่มได้')}" style="width:auto"><option value="">${tr('ไม่แสดงปุ่มแอป')}</option>${Object.entries(ZONES).map(([k,z])=>`<option value="${k}" ${zone===k?'selected':''}>${tr`ปุ่มของ ${z.n}`}</option>`).join('')}</select>`;
document.addEventListener('change',e=>{if(e.target.id==='zn'){zone=e.target.value;paint()}});
