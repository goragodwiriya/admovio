/* ---------- คำของคลิป: คำอ่านที่ส่งให้เสียงพากย์ คำที่ห้ามตัดกลาง และเสียงที่สอง ---------- */
// S.terms คือ [{t คำที่เขียน, r อ่านว่า}] r ว่างคือแค่ห้ามขึ้นบรรทัดใหม่กลางคำ แบรนด์มีรายการของตัวเองใน terms ใส่แบรนด์แล้วรวมเข้าคลิป บทและซับบนจอใช้คำเดิมเสมอ
const MAXTERM=60;
const cleanTerms=L=>{const seen=new Set;return(Array.isArray(L)?L:[]).map(x=>({t:str(x?.t,60).replace(/\s+/g,' ').trim(),r:str(x?.r,120).replace(/\s+/g,' ').trim()})).filter(x=>x.t&&!seen.has(x.t.toLowerCase())&&seen.add(x.t.toLowerCase())).slice(0,MAXTERM)};
const termLines=L=>L.map(x=>x.r?`${x.t} = ${x.r}`:x.t).join('\n'),readTerms=t=>cleanTerms(t.split('\n').map(l=>{const i=l.indexOf('=');return i<0?{t:l}:{t:l.slice(0,i),r:l.slice(i+1)}}));
/* ---------- เสียงที่สอง: s.who===2 คือฉากที่ใช้เสียงที่สอง S.vname2 ว่างคือให้โปรแกรมเลือกเสียงที่ต่างจากเสียงหลัก S.two คือให้ AI เขียนเป็นสองคนคุยกัน ---------- */
const SHEV=['Kore','Zephyr','Leda','Aoede','Sulafat'],mainVoice=()=>S.vname||AI.set.name||'Kore',voice2=()=>S.vname2||(SHEV.includes(mainVoice())?'Puck':'Kore'),voiceOf=s=>s.who===2?voice2():S.vname;
const whoOpts=s=>[[1,tr`เสียงหลัก (${esc(mainVoice())})`],[2,tr`เสียงที่สอง (${esc(voice2())})`]].map(([k,l])=>`<option value="${k}" ${(s.who||1)===k?'selected':''}>${l}</option>`).join('');
const nameOpts=(v,none)=>`<option value="">${none}</option>`+[...new Set([...VOICES,v])].filter(Boolean).map(x=>`<option ${x===v?'selected':''}>${esc(x)}</option>`).join('');
// เปลี่ยนเสียงแล้วไฟล์เดิมใช้ไม่ได้ เสียงที่ผู้ใช้อัดเองไม่ถูกแตะ ไฟล์เก่ายังอยู่ เลือกเสียงเดิมกลับมาแล้วพากย์ใหม่ไม่เสียเงินซ้ำ
const dropSaid=f=>{let n=0;for(const s of[...S.scenes,...S.opens])if(isAI(s.snd)&&f(s)){s.snd=null;n++}return n};
const saidAgain=n=>n&&toast(tr`${n} ฉากต้องพากย์ใหม่ กดสร้างเสียงพากย์ในหน้าตรวจบท`);
const voicePan=()=>`<div class="f vcs"><span class="lb">${tr('เสียงพากย์')}</span><div class="r nw"><div style="flex:1"><label for="v-main">${tr('เสียงหลัก')}</label><select id="v-main">${nameOpts(S.vname,tr`ตามตั้งค่า AI (${esc(AI.set.name||'Kore')})`)}</select></div><div style="flex:1"><label for="v-two">${tr('เสียงที่สอง')}</label><select id="v-two">${nameOpts(S.vname2,tr`เลือกให้ (${esc(voice2())})`)}</select></div></div><p class="s">${tr('เลือกว่าฉากไหนใช้เสียงที่สองได้ในแท็บฉากนี้')}</p><div class="r">${btn('terms',`${ic('mic')} ${tr('คำอ่านและคำเฉพาะ')}${S.terms.length?` (${S.terms.length})`:''}`)}${wantVoice().length?btn('voiceAll',AI.has?tr`สร้างเสียงพากย์ ${bt(voiceCost(wantVoice()))} บาท`:tr('สร้างเสียงพากย์ AI')):''}</div></div>`;
/* ---------- หน้าต่างคำอ่าน ---------- */
// TM คือรายการที่กำลังแก้ ยังไม่ลงในคลิปจนกว่าจะกดบันทึก
let TM=[];
const clipSays=()=>[...S.scenes,...S.opens].map(s=>s.voice).join('\n');
// คำอังกฤษในบทพากย์ที่ยังไม่มีในรายการ เสียงพากย์มักอ่านคำพวกนี้เพี้ยน
const termHints=()=>{const has=new Set(TM.map(x=>x.t.toLowerCase())),n=new Map;for(const[w]of clipSays().matchAll(/[a-z][a-z0-9.+#-]*[a-z0-9+#]/gi)){const k=w.toLowerCase();if(!has.has(k)&&S.lang!=='en')n.set(k,[n.get(k)?.[0]||w,(n.get(k)?.[1]||0)+1])}return[...n.values()].sort((a,b)=>b[1]-a[1]).slice(0,10).map(x=>x[0])};
// ฉากที่เสียงเดิมอ่านไม่ตรงรายการใหม่
const termStale=L=>{const a=S.terms,V=[...S.scenes,...S.opens].filter(s=>isAI(s.snd)),old=V.map(s=>readAs(s.voice));S.terms=L;try{return V.filter((s,i)=>readAs(s.voice)!==old[i])}finally{S.terms=a}};
const termsView=()=>{const H=termHints(),b=brandOf(),L=cleanTerms(TM),st=termStale(L);open(`<div class="f"><div><h2 id="dt">${tr('คำอ่านและคำเฉพาะ')}</h2><p class="s">${tr('บอกว่าชื่อหรือศัพท์อ่านว่าอย่างไร เสียงพากย์อ่านตามนี้ ตัวหนังสือและซับบนจอยังเป็นคำเดิม คำในรายการไม่ถูกตัดขึ้นบรรทัดใหม่กลางคำ')}</p></div>
<ol class="tml">${TM.map((x,i)=>`<li><input type="text" id="tm-t${i}" data-tm="t" data-i="${i}" maxlength="60" value="${esc(x.t)}" aria-label="${tr`คำที่ ${i+1}`}" placeholder="${tr('คำ เช่น nginx')}"><input type="text" id="tm-r${i}" data-tm="r" data-i="${i}" maxlength="120" value="${esc(x.r)}" aria-label="${tr`คำที่ ${i+1} อ่านว่า`}" placeholder="${tr('อ่านว่า เช่น เอ็นจินเอ็กซ์')}">${btn('tmHear',ic('play'),'ic',`data-v="${i}" title="${tr('ลองฟัง')}" aria-label="${tr`ลองฟังคำที่ ${i+1}`}"`)}${btn('tmDrop',ic('bin'),'ic',`data-v="${i}" title="${tr('ลบ')}" aria-label="${tr`ลบคำที่ ${i+1}`}"`)}</li>`).join('')}</ol>
<div class="r">${btn('tmAdd',`${ic('plus')} ${tr('เพิ่มคำ')}`)}${H.length?`<span class="s">${tr('คำในบทที่ยังไม่ได้กำหนด')}</span>${H.map(w=>btn('tmHint',esc(w),'',`data-v="${esc(w)}"`)).join('')}`:''}</div>
${b?`<label class="ck"><input type="checkbox" id="tm-b" checked> ${tr`จำไว้กับแบรนด์ ${esc(b.name)} คลิปหน้าใช้ได้เลย`}</label>`:`<p class="s">${tr('เก็บไว้ในคลิปนี้ ถ้าใช้ชุดแบรนด์จะจำไว้ให้ทุกคลิป')}</p>`}
<div class="r" id="tm-go">${termGo(st)}</div></div>`)};
const termGo=st=>`${st.length&&AI.has?btn('tmKeep',tr`บันทึกและพากย์ใหม่ ${st.length} ฉาก ${bt(voiceCost(st))} บาท`,'go','data-v="say"')+btn('tmKeep',tr('บันทึกอย่างเดียว')):btn('tmKeep',tr('บันทึก'),'go')}${btn('close',tr('ปิด'),'sp')}`;
const tmAdd=t=>{TM.push({t,r:''});termsView();$(`#tm-${t?'r':'t'}${TM.length-1}`).focus()};
Object.assign(D,{
terms:()=>{TM=S.terms.map(x=>({...x}));if(!TM.length&&!termHints().length)TM.push({t:'',r:''});termsView()},
tmAdd:()=>TM.length<MAXTERM&&tmAdd(''),tmHint:w=>TM.length<MAXTERM&&tmAdd(w),
tmDrop:i=>{TM.splice(i,1);termsView()},
// อ่านคำเดียวด้วยเสียงของคลิป ค่าใช้จ่ายไม่ถึงสตางค์ คำเดิมฟังซ้ำไม่เสียเงิน
tmHear:async i=>{const x=TM[i],t=(x.r||x.t).trim();if(!t)return $('#tm-t'+i).focus();if(busy||needKey()||overCap(1.5*EST.sec))return;const b=$(`[data-a=tmHear][data-v="${i}"]`);b.disabled=true;try{const r=paid(await api('ai/voice',JSON.stringify({Text:t,Lang:S.lang,Name:S.vname})),1.5*EST.sec,'voice');if(r.lost)throw Error(r.bad);const d=await decodeSound(await api(`asset/${r.id}.snd`));actx??=new AudioContext({sampleRate:SR});await actx.resume();const n=actx.createBufferSource();n.buffer=d;n.connect(actx.destination);n.start()}catch(e){fail(e)}b.disabled=false},
tmKeep:v=>{const L=cleanTerms(TM),st=termStale(L),b=$('#tm-b')?.checked&&brandOf();if(v&&overCap(voiceCost(st)))return;mark();S.terms=L;if(b){b.terms=L;saveBr().catch(fail)}if(v)st.forEach(s=>s.snd=null);dlg.close();render();if(v)makeVoices(st).then(()=>{render();if(overLen()&&!dlg.open&&!busy)D.fitAsk()});else toast(tr(b?'บันทึกแล้ว จำไว้กับแบรนด์ด้วย':'บันทึกแล้ว'))}});
document.addEventListener('input',e=>{const{tm,i}=e.target.dataset||{};if(!tm)return;TM[i][tm]=e.target.value;$('#tm-go').innerHTML=termGo(termStale(cleanTerms(TM)))});
document.addEventListener('change',e=>{const t=e.target;if(t.id==='v-main'||t.id==='v-two'){const two=t.id==='v-two';mark();const was=voice2(),m0=mainVoice();S[two?'vname2':'vname']=t.value;saidAgain(dropSaid(s=>s.who===2?voice2()!==was:mainVoice()!==m0));pan();light();$('#'+t.id)?.focus()}else if(t.id==='p-who'){const s=S.scenes[S.sel];mark();if(t.value==='2')s.who=2;else delete s.who;if(isAI(s.snd))s.snd=null;pan();light();$('#p-who')?.focus()}else if(t.id==='c-two'){mark();S.two=t.checked;save()}});
