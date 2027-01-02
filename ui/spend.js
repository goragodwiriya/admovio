/* ---------- สมุดค่าใช้จ่าย AI: ยอดรายเดือนและรายแบรนด์ ไม่หายเมื่อลบโปรเจ็ค และเพดานต่อเดือน ---------- */
// SP คือยอดรวมของแต่ละแบรนด์ในแต่ละเดือน เป็นดอลลาร์ ฝั่งโปรแกรมจดทีละยอดใน spend.jsonl, spm คือเดือนที่กำลังดู
let SP=[],spm='';const KINDS={chat:'บทและแก้คลิป',draw:'วาดภาพ',voice:'เสียง',talk:'คนพูด',guess:'ประมาณ'};
const monthOf=t=>{const d=new Date(t);return`${d.getFullYear()}-${String(d.getMonth()+1).padStart(2,'0')}`};
const monthName=m=>new Date(+m.slice(0,4),m.slice(5)-1,1).toLocaleDateString(LANG==='en'?'en-GB':'th-TH',{month:'long',year:'numeric'});
const spSum=L=>L.reduce((a,r)=>a+Object.keys(KINDS).reduce((x,k)=>x+r[k],0),0),monthUse=()=>Math.max(0,spSum(SP.filter(r=>r.m===monthOf(Date.now()))));
const loadSpend=async()=>{try{SP=((await api('spend')).list||[]).filter(r=>/^\d{4}-\d\d$/.test(r.m)).map(r=>({m:r.m,b:str(r.b,40),n:str(r.n,40),...Object.fromEntries(Object.keys(KINDS).map(k=>[k,num(r[k],-1e5,1e5,0)]))}))}catch{}};
// จดยอด d เช่น {chat:.01} ให้แบรนด์ b ตามเวลาที่จ่าย
const note$=(d,b=S.brand,t=Date.now())=>{if(!Object.values(d).some(v=>v))return;const m=monthOf(t),n=BR.find(x=>x.id===b)?.name||'';let r=SP.find(r=>r.m===m&&r.b===b);if(!r)SP.unshift(r={m,b,n,chat:0,draw:0,voice:0,talk:0,guess:0});for(const k in d)r[k]+=d[k];api('spend',JSON.stringify({t,b,n,...d})).catch(()=>{})};
// เพดานที่จะเกินถ้าจ่ายอีก u ดอลลาร์: clip, month หรือว่าง own คือยอดที่จ่ายไปแล้วในคลิปนี้
// SB คืองบของการสั่งทำทั้งเรื่องในครั้งเดียว {id ชุด, cap, used, hold} เป็นดอลลาร์
let SB=null;const capHit=(u,own=S.cost)=>SB&&SB.used+u+SB.hold>SB.cap?'ser':thb(own+u)>(AI.set.cap||0)?'clip':AI.set.monthCap>0&&thb(monthUse()+u)>AI.set.monthCap?'month':'';
const spendTable=(L,name,head)=>`<div class="tbl"><table><thead><tr><th>${head}</th>${Object.values(KINDS).map(k=>`<th class="n">${tr(k)}</th>`).join('')}<th class="n">${tr('รวม')}</th></tr></thead><tbody>${L.map(r=>`<tr><td>${name(r)}</td>${Object.keys(KINDS).map(k=>`<td class="n">${Math.abs(r[k])<5e-7?'-':baht(r[k])}</td>`).join('')}<td class="n"><b>${baht(spSum([r]))}</b></td></tr>`).join('')}</tbody></table></div>`;
const ledgerView=()=>{const now=monthOf(Date.now()),ms=[...new Set([now,...SP.map(r=>r.m)])].sort().reverse();if(!ms.includes(spm))spm=now;const L=SP.filter(r=>r.m===spm).sort((a,b)=>spSum([b])-spSum([a])),use=monthUse(),cap=AI.set.monthCap||0,by=ms.map(m=>SP.filter(r=>r.m===m).reduce((a,r)=>{for(const k in KINDS)a[k]+=r[k];return a},{m,chat:0,draw:0,voice:0,talk:0,guess:0})).filter(r=>spSum([r])>1e-9);
open(`<div class="f"><div><h2 id="dt">${tr('สมุดค่าใช้จ่าย AI')}</h2><p class="s">${tr('ยอดที่จ่ายจากเครื่องนี้ รวมงานที่ Kit สั่งและโปรเจ็คที่ลบแล้ว หน่วยเป็นบาท')}</p></div><div><p><b>${cap?tr`เดือนนี้ ${baht(use)} จาก ${cap} บาท`:tr`เดือนนี้ ${baht(use)} บาท`}</b></p>${cap?`<progress max="${cap}" value="${Math.min(cap,thb(use))}" aria-label="${tr('ยอดเดือนนี้เทียบกับเพดาน')}"></progress>`:''}</div>
<div class="r"><h2>${tr('รายแบรนด์')}</h2><select id="sp-m" aria-label="${tr('เดือน')}" style="width:auto">${ms.map(m=>`<option value="${m}" ${m===spm?'selected':''}>${monthName(m)}</option>`).join('')}</select></div>${L.length?spendTable(L,r=>esc(brName(r.b)||r.n||tr('ไม่ใช้แบรนด์')),tr('แบรนด์')):`<p class="s">${tr('เดือนนี้ยังไม่มีค่าใช้จ่าย')}</p>`}
${by.length>1?`<h2>${tr('รายเดือน')}</h2>${spendTable(by,r=>monthName(r.m),tr('เดือน'))}`:''}
<div><label for="sp-cap">${tr('หยุดเรียก AI เมื่อเดือนหนึ่งเกิน (บาท) 0 คือไม่จำกัด')}</label><div class="r nw"><input type="number" id="sp-cap" min="0" step="1" value="${cap}" style="max-width:180px">${btn('spCap',tr('บันทึกเพดาน'))}</div></div><p class="s">${tr`คิดที่ ${AI.set.rate||33.97} บาทต่อดอลลาร์ ก่อนรุ่น 0.8.0 ไม่ได้จดวันที่จ่าย ยอดเก่าจึงอยู่ในเดือนที่แก้โปรเจ็คล่าสุด`}</p><div>${btn('close',tr('ปิด'))}</div></div>`,'wide')};
Object.assign(D,{
ledger:async()=>{await loadSpend();spm='';ledgerView()},
spCap:async()=>{try{AI=await api('ai',JSON.stringify({monthCap:Math.max(0,+$('#sp-cap').value||0)}));head();ledgerView();toast(tr('บันทึกแล้ว'))}catch(e){fail(e)}}});
document.addEventListener('change',e=>{if(e.target.id==='sp-m'){spm=e.target.value;ledgerView();$('#sp-m').focus()}});
