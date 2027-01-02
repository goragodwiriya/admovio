/* ---------- แบบคำตอบทุกแบบที่ขอจาก AI และการทดสอบว่าโมเดลที่ตั้งไว้รับได้จริง ----------
   เพิ่มคำขอใหม่ต้องเพิ่มที่นี่ แล้วรัน tests/models.mjs กับโมเดลจริงก่อนออกรุ่น เทสต์ที่ใช้ AI ปลอมไม่รู้ว่าโมเดลรับแบบคำตอบนั้นไหม */
const SHAPES={promo:{kind:'draft',of:()=>TALK},teach:{kind:'draft',of:()=>TEACH},promoEdit:{kind:'edit',of:()=>slimTalk(TALK)},teachEdit:{kind:'edit',of:()=>slimTalk(TEACH)},
draw:{kind:'draw',of:()=>OBJ({svg:T_S})},parts:{kind:'draw',of:()=>OBJ({parts:{type:'array',items:OBJ({id:T_S,svg:T_S})}})},
cover:{kind:'edit',of:()=>OBJ({covers:{type:'array',items:OBJ({title:T_S,highlight:T_S,small:T_S,picture:T_S})}})},
fact:{kind:'draft',of:()=>OBJ({issues:{type:'array',items:OBJ({n:T_I,level:E(Object.keys(LVL)),why:T_S,fix:T_S,quote:T_S})},summary:T_S})},
fit:{kind:'draft',of:()=>OBJ({scenes:{type:'array',items:OBJ({scene:T_I,say:T_L})}})},
plan:{kind:'draft',of:()=>OBJ({topics:{type:'array',items:OBJ({day:T_I,kind:E(['promo','teach']),title:T_S,hook:T_S,points:T_L,direction:E(Object.keys(SIZES)),length:T_I})}})},
opens:{kind:'edit',of:()=>OBJ({openings:{type:'array',items:OBJ(SCENE)}})},
posts:{kind:'edit',of:()=>OBJ({posts:{type:'array',items:OBJ({ch:E(Object.keys(CHAN)),title:T_S,text:T_S,tags:T_L})}})},
quiz:{kind:'draft',of:()=>OBJ({list:{type:'array',items:OBJ({question:T_S,options:T_L,right:T_I,ask:T_S,why:T_S,tell:T_S})}})},
series:{kind:'draft',of:()=>OBJ({name:T_S,about:T_S,pictures:{type:'array',items:OBJ({id:T_S,label:T_S,draw:T_S})},episodes:{type:'array',items:OBJ({title:T_S,points:T_L})}})},
chops:{kind:'draft',of:()=>OBJ({list:{type:'array',items:OBJ({chapter:T_I,title:T_S,say:T_S,picks:{type:'array',items:T_I},why:T_S})}})},
short:{kind:'draft',of:()=>OBJ({list:{type:'array',items:OBJ({title:T_S,say:T_S,picks:{type:'array',items:T_I},why:T_S})}})},
point:{kind:'edit',of:()=>OBJ({points:{type:'array',items:OBJ({line:T_I,what:T_S,left:T_I,top:T_I,right:T_I,bottom:T_I,kind:E(['ring','arrow','box','spot']),zoom:{type:'boolean'},label:T_S})}})},
bump:{kind:'edit',of:()=>OBJ({options:{type:'array',items:OBJ({name:T_S,title:T_S,sub:T_S,lines:T_L,move:E(Object.keys(BMOVE)),deco:E(Object.keys(BDECO)),back:E(Object.keys(BBACK)),main:T_S,accent:T_S,sound:E(Object.keys(BJING)),sec:T_N,picture:T_S})}})},
lingo:{kind:'draft',of:()=>OBJ({list:{type:'array',items:OBJ({n:T_I,text:T_S})}})}};
// ที่ปุ่มในหน้าตั้งค่าลอง: แบบที่ใหญ่ที่สุดของแต่ละโมเดล แบบเล็กกว่านั้นผ่านตามไปด้วย
const MDTEST=[['teach','ร่างบท'],['promoEdit','แก้คลิปโปรโมต'],['teachEdit','แก้คลิปสอน']],MDCOST=.014;
// คืน {k, ok, why, model, cost} ไม่ให้โมเดลร่างทำแทน จึงรู้ผลของโมเดลที่ตั้งไว้จริง
const probeShape=async k=>{const s=SHAPES[k];try{const r=await api('ai/chat',JSON.stringify({Kind:s.kind,Exact:true,Max:2500,System:'You check that a response format works. Keep it minimal.',User:'Set reply to ok if there is one. Every other string is empty or keep, every number is 0, every list is empty.',Schema:s.of()}));spend(r.cost||0,'chat','');let ok=false;try{ok=!!JSON.parse(r.text)}catch{}return{k,ok,why:ok?'':r.bad||tr('คำตอบจาก AI ใช้ไม่ได้ ลองอีกครั้ง'),model:r.model||'',cost:r.cost||0}}catch(e){return{k,ok:false,why:e.message,model:AI.set[s.kind==='edit'?'edit':'draft'],cost:0}}};
const probeVoice=async()=>{try{const r=await api('ai/voice',JSON.stringify({Text:tr('ทดสอบเสียงพากย์'),Lang:S.lang,Name:'',Take:1+Date.now()%1e6}));spend(r.cost||0,'voice','');return{k:'voice',ok:!!r.id&&!r.lost,why:r.bad||'',model:AI.set.voice,cost:r.cost||0}}catch(e){return{k:'voice',ok:false,why:e.message,model:AI.set.voice,cost:0}}};
Object.assign(D,{
mdTest:async()=>{if(busy)return toast(tr('รอ AI ทำงานเดิมให้เสร็จก่อน'));if(await D.saveAI()!==true||needKey()||overCap(MDCOST,0))return;const out=[];await waiting(tr('กำลังทดสอบโมเดล'),async say=>{for(const[k,l]of MDTEST){if(busy.stop)throw Error('stop');say(tr(l));out.push({...await probeShape(k),l})}if(busy.stop)throw Error('stop');say(tr('เสียงพากย์'));out.push({...await probeVoice(),l:'เสียงพากย์'})});if(out.length<=MDTEST.length)return;const bad=out.filter(r=>!r.ok);open(`<div class="f"><div><h2 id="dt">${tr(bad.length?'มีโมเดลที่ใช้ไม่ได้':'โมเดลใช้ได้ทั้งหมด')}</h2><p class="s">${tr`ใช้ไป ${thb(out.reduce((a,r)=>a+r.cost,0)).toFixed(2)} บาท`}</p></div><ul class="mds">${out.map(r=>`<li class="${r.ok?'':'bad'}"><b>${tr(r.l)}</b> <small>${esc(r.model)}</small><p>${r.ok?`${ic('check')} ${tr('ใช้ได้')}`:esc(r.why)}</p></li>`).join('')}</ul><p class="s">${tr('ไม่ได้ทดสอบโมเดลถอดเสียง วาดภาพ และทำคลิปคนพูด')}</p><div class="r">${bad.length?btn('setAI',tr('กลับไปเลือกโมเดล'),'go'):''}${btn('close',tr('ปิด'),'sp')}</div></div>`)}});
