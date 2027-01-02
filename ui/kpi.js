/* ---------- ฉากสรุปตัวเลข: ตัวเลขหลัก 2 ถึง 4 ตัวจากตาราง โปรแกรมคิดเอง AI เลือกได้แค่ว่าใช้ตัวไหน ----------
   s.kp  ที่มาของแต่ละบรรทัด เขียนว่า T1:sum:4+3 คือตาราง 1 ผลรวมของคอลัมน์ 4 เทียบกับคอลัมน์ 3 ไม่มี + ก็ได้
         ไม่เทียบคอลัมน์ไหนและคลิปทำจากงวดก่อน (T.was) จะเทียบกับงวดก่อนให้เอง */
const KPF={sum:'รวม',avg:'เฉลี่ย',max:'สูงสุด',min:'ต่ำสุด',last:'ล่าสุด'};
const readKp=(x,raw)=>{const m=/^\s*T?(\d)\s*:\s*(sum|avg|max|min|last)\s*:\s*(\d{1,2})(?:\s*\+\s*(\d{1,2}))?\s*$/i.exec(String(x||''));if(!m)return null;const k={n:m[1]-1,f:m[2].toLowerCase(),v:m[3]-1,...(m[4]&&m[4]!==m[3]?{w:m[4]-1}:{})};if(k.n<0||k.v<0)return null;if(raw)return k;const T=S.tabs[k.n];if(!T)return null;const{nums}=tabCols(T.rows);if(!nums.includes(k.v))return null;if(!nums.includes(k.w))delete k.w;return k};
const kpStr=k=>`T${k.n+1}:${k.f}:${k.v+1}${k.w>=0?`+${k.w+1}`:''}`;
const cleanKp=L=>{const K=(Array.isArray(L)?L:[]).map(x=>readKp(x,1)).filter(Boolean).slice(0,4).map(kpStr);return K.length?K:null};
const usesTab=(s,i)=>s.tb?.n===i||s.tv?.n===i||!!s.kp?.some(x=>readKp(x,1)?.n===i);
const f2=v=>{const x=String(+Math.abs(v).toFixed(2)),[a,b]=x.split('.');return(v<0?'-':'')+Number(a).toLocaleString('en-US')+(b?'.'+b:'')};
// แถวที่ใช้คิด เทียบสองคอลัมน์ใช้เฉพาะแถวที่มีครบทั้งคู่
const kpRows=(rows,v,w)=>{const{lab}=tabCols(rows);return rows.slice(1).filter(r=>isNum(r[v]||'')&&!isSum((r[lab]||'').trim())&&(w===undefined||isNum(r[w]||''))).map(r=>({a:(r[lab]||'').trim(),n:numIn(r[v]),m:w===undefined?0:numIn(r[w])}))};
const kpOf=(R,f,k='n')=>{if(!R.length)return null;const S0=R.reduce((a,x)=>a+x[k],0),hi=R.reduce((a,x)=>x[k]>a[k]?x:a),lo=R.reduce((a,x)=>x[k]<a[k]?x:a),z=R.at(-1);return f==='sum'?{n:S0}:f==='avg'?{n:S0/R.length}:f==='max'?{n:hi[k],a:hi.a}:f==='min'?{n:lo[k],a:lo.a}:{n:z[k],a:z.a}};
// คอลัมน์เดียวกันของไฟล์งวดก่อน เทียบได้เมื่อมีจำนวนแถวเท่ากัน
const wasCol=(T,c)=>{if(!T.was)return-1;const key=x=>String(x||'').replace(/\s+/g,'').toLowerCase(),j=T.was.rows[0].findIndex(h=>key(h)&&key(h)===key(T.rows[0][c]));return j>=0&&tabCols(T.was.rows).nums.includes(j)&&kpRows(T.was.rows,j).length===kpRows(T.rows,c).length?j:-1};
const unitOf=h=>{const m=/^(.*?)\s*[(（]([^()（）]{1,14})[)）]\s*$/.exec(h||'');return m&&m[1].trim()?[m[1].trim(),m[2].trim()]:[(h||'').trim(),'']};
const kpItem=k=>{const T=S.tabs[k.n],R=kpRows(T.rows,k.v,k.w),x=kpOf(R,k.f);if(!x)return null;const[h,u]=unitOf(T.rows[0][k.v]),lab=({sum:h,avg:tc`${h} เฉลี่ย`,max:tc`${h} สูงสุด`,min:tc`${h} ต่ำสุด`,last:tc`${h} ล่าสุด`})[k.f]+(x.a?` ${x.a}`:'');let y=null,by='';
if(k.w!==undefined){y=kpOf(R,k.f,'m').n;by=tc`จาก${unitOf(T.rows[0][k.w])[0]}`}else{const j=wasCol(T,k.v);if(j>=0){y=kpOf(kpRows(T.was.rows,j),k.f).n;by=tc('จากงวดก่อน')}else if(k.f==='last'&&R.length>1){y=R.at(-2).n;by=tc`จาก${R.at(-2).a||tc('แถวก่อนหน้า')}`}}
const d=y>0?(x.n-y)/y*100:null,pct=u==='%';return`${lab.replace(/[:：|]/g,' ').slice(0,40).trim()}: ${f2(x.n)}${u?pct?'%':' '+u:''}${d===null?'':` | ${f2(d)==='0'||f2(d)==='-0'?'0':(d>0?'+':'')+f2(d)}% ${by}`}`};
const fillKp=s=>{if(!s.kp)return;const L=s.kp.map(x=>readKp(x)).filter(Boolean).map(kpItem).filter(Boolean);if(L.length)s.items=L;else delete s.kp};
// ค่าที่เหมาะจะเริ่มให้: ผลรวมของแต่ละคอลัมน์ เปอร์เซ็นต์ใช้ค่าเฉลี่ย
const kpAuto=i=>{const T=S.tabs[i];return tabCols(T.rows).nums.slice(0,3).map(v=>kpStr({n:i,f:/%|ร้อยละ|อัตรา|rate|เฉลี่ย|avg/i.test(T.rows[0][v]||'')?'avg':'sum',v}))};
const kpiBy=(s,x)=>{const K=cleanKp(String(x.data||'').split(/[;,\n]+/).filter(y=>readKp(y)));if(K)s.kp=K;else if(!s.kp&&!s.items.length&&S.tabs.length)s.kp=kpAuto(0);fillKp(s);s.items=s.items.slice(0,4)};
const kpiTab=T=>{if(!tabCols(T.rows).nums.length)throw Error(tr('ตารางนี้ไม่มีคอลัมน์ตัวเลข'));mark();TD={n:T.n,rows:T.rows,own:-1};const i=tabKeep(),s=S.scenes[S.sel];s.kp=kpAuto(i);fillKp(s);dlg.close();showSel();pan();light()};
// เทียบงวดก่อน บอก AI เฉพาะผลต่าง ไม่บอกยอดเก่า จะได้ไม่เอาตัวเลขเก่ามาพูด
const wasDiff=T=>T.was?tabCols(T.rows).nums.flatMap(c=>{const j=wasCol(T,c);if(j<0)return[];const x=kpOf(kpRows(T.rows,c),'sum').n,y=kpOf(kpRows(T.was.rows,j),'sum').n;return y>0?[{h:T.rows[0][c],up:x>=y,p:f2(Math.abs(x-y)/y*100),d:f2(Math.abs(x-y))}]:[]}):[];
const wasText=T=>{const L=wasDiff(T);return L.length?`\nเทียบผลรวมกับงวดก่อน (${T.was.n}): ${L.map(x=>`${x.h} ${x.up?'เพิ่มขึ้น':'ลดลง'} ${x.p}% (${x.d})`).join(', ')}`:''};
// คอลัมน์เป้า: บอก AI ว่าแถวไหนถึงเป้า
const isGoal=h=>/เป้า|target|goal|budget/i.test(h||'');
const goalText=T=>{const{nums,lab}=tabCols(T.rows),G=nums.filter(c=>isGoal(T.rows[0][c]));return G.flatMap(g=>nums.filter(c=>!G.includes(c)).flatMap(c=>{const R=T.rows.slice(1).filter(r=>isNum(r[c]||'')&&isNum(r[g]||'')&&!isSum((r[lab]||'').trim())),x=R.reduce((a,r)=>a+numIn(r[c]),0),y=R.reduce((a,r)=>a+numIn(r[g]),0);if(!R.length||!(x>0&&y>0)||x/y>5||y/x>5)return[];const ok=R.filter(r=>numIn(r[c])>=numIn(r[g])).map(r=>r[lab]||'');return[`\n${T.rows[0][c]} (คอลัมน์ ${c+1}) เทียบ ${T.rows[0][g]} (คอลัมน์ ${g+1}): ถึงเป้า ${ok.length} จาก ${R.length}${ok.length?` คือ ${ok.join(', ')}`:''}`]})).join('')};
const KPIRULES=`- ฉาก kpi: สรุปตัวเลขหลัก 2 ถึง 4 ตัวในฉากเดียว เหมาะเป็นภาพรวมตอนต้นหรือตอนสรุป data เขียนทีละตัวคั่นด้วย ; เช่น T1:sum:4+3; T1:sum:2 คือผลรวมของคอลัมน์ 4 เทียบกับคอลัมน์ 3 แล้วผลรวมของคอลัมน์ 2 ใช้ sum รวม avg เฉลี่ย max สูงสุด min ต่ำสุด last แถวท้าย คอลัมน์ที่เป็นเปอร์เซ็นต์หรืออัตราห้ามใช้ sum โปรแกรมคิดค่าและ % ให้เอง items จึงให้เป็น [] บทพากย์พูดเฉพาะตัวที่สำคัญที่สุด 1 ถึง 2 ตัว
`;
const kpiPan=s=>{const T=S.tabs,K=(s.kp||[]).map(x=>readKp(x)).filter(Boolean),opt=(v,l,on)=>`<option value="${v}" ${on?'selected':''}>${esc(l)}</option>`,cols=(k,on,no)=>tabCols(T[k.n].rows).nums.filter(c=>c!==no).map(c=>opt(c,T[k.n].rows[0][c]||tr`คอลัมน์ ${c+1}`,c===on)).join('');return`<div class="f kps">${K.map((k,j)=>`<fieldset><legend>${tr`ตัวเลขที่ ${j+1}`}</legend><div class="r nw"><select id="kp-f-${j}" aria-label="${tr('วิธีคิด')}">${Object.entries(KPF).map(([v,l])=>opt(v,tr(l),v===k.f)).join('')}</select><select id="kp-v-${j}" aria-label="${tr('คอลัมน์')}">${cols(k,k.v)}</select>${btn('kpRm',ic('bin'),'ic',`data-v="${j}" aria-label="${tr`เอาตัวเลขที่ ${j+1} ออก`}"`)}</div><select id="kp-w-${j}" aria-label="${tr('เทียบกับ')}">${opt(-1,tr('ไม่เทียบคอลัมน์อื่น'),k.w===undefined)}${cols(k,k.w,k.v)}</select></fieldset>`).join('')}<div class="r">${K.length?K.length<4?btn('kpAdd',`${ic('plus')} ${tr('เพิ่มตัวเลข')}`):'':btn('kpTab',`${ic('table')} ${tr('ใช้ตัวเลขจากตาราง')}`)}${T.length?btn('chPaste',tr('ตารางอื่น')):''}</div>${K.length?`<p class="s chsrc">${tr('โปรแกรมคิดจากตารางให้เอง แก้ข้อความเองแล้วจะไม่ผูกกับตาราง')}</p>`:''}</div>`};
const frag=h=>document.createRange().createContextualFragment(h);
const kpSet=f=>{const s=S.scenes[S.sel];if(s?.type!=='kpi')return;mark();f(s);fillKp(s);showSel();pan();light()};
Object.assign(D,{
kpTab:()=>{if(!S.tabs.length)return D.chPaste();kpSet(s=>{s.kp=kpAuto(S.tabs.length-1)})},
kpAdd:()=>kpSet(s=>{const k=readKp(s.kp.at(-1)),all=kpAuto(k.n);s.kp=[...s.kp,all.find(x=>!s.kp.includes(x))||kpStr({n:k.n,f:k.f==='max'?'min':'max',v:k.v})]}),
kpRm:j=>kpSet(s=>{s.kp=s.kp.filter((_,i)=>i!==+j);if(!s.kp.length)delete s.kp})});
document.addEventListener('change',e=>{const m=/^kp-([fvw])-(\d)$/.exec(e.target.id);if(!m)return;kpSet(s=>{const k=readKp(s.kp[m[2]]);if(!k)return;if(m[1]==='f')k.f=e.target.value;else if(+e.target.value<0)delete k.w;else k[m[1]]=+e.target.value;if(k.w===k.v)delete k.w;s.kp=s.kp.map((x,i)=>i===+m[2]?kpStr(k):x)})});
