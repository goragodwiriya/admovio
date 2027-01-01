/* ---------- เสียงพูดในคลิป: AI ถอดเป็นซับ แก้ข้อความทีละบรรทัด และฟังเทียบได้ ---------- */
// เล่นเสียงช่วงสั้นเพื่อฟังตรวจ ทีละเสียง คืนเมื่อจบหรือถูกหยุด
let bit=null;const stopBit=()=>{const b=bit;bit=null;try{b?.stop()}catch{}};
const playBit=(b,a=0,n=b.duration)=>{stopBit();playing=false;sound(false);pbtn();actx??=new AudioContext({sampleRate:SR});const s=bit=actx.createBufferSource();s.buffer=b;s.connect(actx.destination);return new Promise(r=>{s.onended=()=>{if(bit===s)bit=null;r()};actx.resume().then(()=>s.start(0,a,n),r)})};
const hearCost=ids=>ids.reduce((a,k)=>a+A[k].n/CF*EST.hear,0);
// คลิปที่มีเสียงแต่ยังไม่เคยถอด ถอดครั้งเดียวใช้ได้ทุกฉากที่ใช้คลิปนั้น
const unheard=L=>[...new Set(L)].filter(k=>A[k]?.k==='video'&&A[k].au&&!S.said[k]);
// เวลาของแต่ละตัวอักษรใน x จากชิ้นข้อความที่ AI บอกเวลามา ชิ้นไม่ตรงกับข้อความคืน null
const alignTimes=(x,P)=>{let at=0;const T=new Array(x.length);for(const{t,a,b}of P){const i=x.indexOf(t,at);if(i<0||i-at>40)return null;for(let k=0;k<t.length;k++)T[i+k]=[a+(b-a)*k/t.length,a+(b-a)*(k+1)/t.length];at=i+t.length}return T};
// ภาษาไทยได้เวลามาเป็นกลุ่มตัวอักษร ไม่ใช่คำ จึงต่อเป็นข้อความแล้วตัดคำเอง
const saidWords=(text,P)=>{const one=x=>String(x||'').replace(/\s+/g,' ').trim();P=(Array.isArray(P)?P:[]).map(p=>({...p,t:one(p.t)})).filter(p=>p.t);let x=one(text),T=alignTimes(x,P);if(!T){x=P.reduce((s,p)=>s+(/[\w.,!?]$/.test(s)&&/^[\w"'(]/.test(p.t)?' ':'')+p.t,'');T=alignTimes(x,P)||[]}let at=0;const W=[],r=v=>Math.round(v*100)/100;for(const w of words(x)){const q=T.slice(at,at+w.length).filter(Boolean);at+=w.length;if(q.length)W.push([w,r(q[0][0]),r(q.at(-1)[1])]);else if(W.length)W.at(-1)[0]+=w}return W};
// ข้อความที่แก้เองไม่มีเวลาของแต่ละคำ แบ่งช่วงเดิมตามความยาวเมื่ออ่านออกเสียง
const retime=(x,a,b)=>{const W=[];for(const w of words(x.replace(/\s+/g,' ').trim()))if(w.trim()||!W.length)W.push([w,Math.max(.3,sayLen(w))]);else W.at(-1)[0]+=w;if(W.length)W.at(-1)[0]+=' ';const n=W.reduce((s,w)=>s+w[1],0);let t=a;return W.filter(w=>w[0].trim()).map(([w,l])=>[w,t,t+=(b-a)*l/n])};
const hearClip=async id=>{const r=paid(await api('ai/hear?lang='+S.lang,wavOf(await resound(await sndBuf(id),1,16000))),hearCost([id]),'voice');if(busy?.stop)throw Error('stop');if(r.lost)throw Error(r.bad);return saidWords(r.text,r.words)};
/* หน้าต่างแก้ซับ: saidNow คือคลิปที่กำลังแก้ กับบรรทัดที่แบ่งไว้ตอนเปิด บรรทัดจึงไม่ขยับระหว่างพิมพ์ */
let saidNow=null;
const clipWarn=s=>S.said[s.asset]?.length&&ownSnd(s)&&(s.voice.trim()||s.snd)?`<p class="warn" style="margin-top:8px">${tr('ฉากนี้มีบทพากย์อยู่ด้วย ซับจึงมาจากบทพากย์ และเสียงในคลิปเบาลงตอนพากย์')} ${btn('saidOnly',tr('ใช้เสียงในคลิปแทนบทพากย์'),'lk')}</p>`:'';
const saidView=()=>{const{id,L}=saidNow,s=S.scenes[S.sel];open(`<div class="f"><div><h2 id="dt">${tr('ซับจากเสียงพูด')}</h2><p class="s">${tr('AI อาจฟังผิดบางคำ กดฟังเทียบแล้วแก้ได้เลย บรรทัดที่ไม่อยากให้ขึ้นซับให้ลบข้อความออก')}</p></div>${s?.asset===id?clipWarn(s):''}<ol class="said">${L.map((l,i)=>`<li>${btn('saidPlay',ic('play'),'ic',`data-v="${i}" title="${tr('ฟัง')}" aria-label="${tr`ฟังบรรทัดที่ ${i+1}`}"`)}<small>${hms(l.a)}</small><input type="text" data-said="${i}" maxlength="200" value="${esc(l.x)}" aria-label="${tr`ซับบรรทัดที่ ${i+1}`}"></li>`).join('')}</ol><div class="r">${btn('close',tr('เสร็จแล้ว'),'go')}${btn('saidDrop',`${ic('bin')} ${tr('ลบซับจากเสียงพูด')}`,'del sp')}</div></div>`,'wide')};
// ส่วนของแผงฉาก: ความดังของเสียงเดิม และซับจากเสียงพูด
const clipPan=(s,i)=>{const a=hasPic(s)&&A[s.asset];if(a?.k!=='video')return'';if(!a.au)return`<p class="s">${tr(a.au===false?'คลิปนี้ไม่มีเสียง':'คลิปนี้ใส่ไว้ก่อนรุ่น 0.9.0 จึงไม่มีเสียงเดิม ใส่ไฟล์อีกครั้งถ้าอยากได้เสียง')}</p>`;const W=S.said[a.id];return`<div><label for="p-ov">${tr`เสียงในคลิป ${`<output id="o-ov">${loud(s)}</output>`}% (0 คือปิด)`}</label><input type="range" id="p-ov" min="0" max="200" step="5" value="${loud(s)}" data-s="${i}" data-m="ov"><div class="r">${!W?btn('hear',`${ic('text')} ${tr`ทำซับจากเสียงพูด ${bt(hearCost([a.id]))} บาท`}`):W.length?btn('saidEdit',`${ic('text')} ${tr('แก้ซับจากเสียงพูด')}`):`<span class="s">${tr('ไม่มีเสียงพูดในคลิปนี้')}</span>`}</div>${clipWarn(s)}</div>`};
Object.assign(D,{
hear:()=>{const id=S.scenes[S.sel].asset;if(needKey()||overCap(hearCost([id])))return;let W;waiting(tr('AI กำลังฟังเสียงในคลิป'),async()=>{W=await hearClip(id);mark();S.said={...S.said,[id]:W};if(W.length)S.subs=true}).then(()=>{if(!W)return;pan();light();if(W.length)D.saidEdit();else toast(tr('ไม่มีเสียงพูดในคลิปนี้'))})},
saidEdit:()=>{const id=S.scenes[S.sel].asset;saidNow={id,L:saidLines(S.said[id],60).map(l=>({...l,x0:l.x,src0:l.src}))};saidView()},
saidPlay:async i=>{const l=saidNow.L[i],b=$(`[data-a=saidPlay][data-v="${i}"]`,dlg),was=b.innerHTML;if(b.dataset.on)return stopBit();try{const s=await sndBuf(saidNow.id),a=Math.max(0,l.a-.15),end=playBit(s,a,l.b-a+.2);b.dataset.on=1;b.innerHTML=ic('stop');await end}catch(e){fail(e)}delete b.dataset.on;b.innerHTML=was},
saidOnly:()=>{const s=S.scenes[S.sel];mark();s.voice='';s.snd=null;pan();light();if(dlg.open)saidView()},
saidDrop:()=>{mark();const{[saidNow.id]:_,...m}=S.said;S.said=m;dlg.close();pan();light()}});
document.addEventListener('change',e=>{const i=e.target.dataset?.said,l=saidNow?.L[i];if(!l||e.target.value===l.x)return;mark();l.x=e.target.value;l.src=l.x===l.x0?l.src0:retime(l.x,l.a,l.b);const W=saidNow.L.flatMap(l=>l.src);S.said={...S.said,[saidNow.id]:W};if(!W.length)delete S.said[saidNow.id];pan();light()});
dlg.addEventListener('close',()=>{stopBit();if(!dlg.open)saidNow=null});
