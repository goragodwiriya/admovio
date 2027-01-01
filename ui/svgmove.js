// SVG เคลื่อนไหว (SMIL และ CSS) วาดทีละเฟรมตามเวลาของฉาก ไม่ขึ้นกับความเร็วเครื่อง
// ไฟล์อยู่ในกรอบที่ห้ามสคริปต์และห้ามโหลดของจากที่อื่น ภาพแต่ละเฟรมคือสำเนาที่เขียนค่า ณ เวลานั้นลงไปแล้ว
const SF=30,ANI=/^(animate|animateTransform|animateMotion|animateColor|set)$/,SVGNS='http://www.w3.org/2000/svg',SVGMAX=5e6;
const svgParse=text=>{const d=new DOMParser().parseFromString(text,'image/svg+xml'),r=d.documentElement;if(r.localName!=='svg'||r.namespaceURI!==SVGNS||d.querySelector('parsererror'))return null;
const js=!!r.querySelector('script');for(const e of[...r.querySelectorAll('*')])if(/^(script|foreignObject|iframe|object|embed|audio|video)$/i.test(e.localName))e.remove();
for(const e of[r,...r.querySelectorAll('*')])for(const x of[...e.attributes])if(/^on/i.test(x.localName)||x.localName==='href'&&!/^\s*(#|data:image\/)/i.test(x.value))e.removeAttributeNode(x);
return{r,js}};
// เวลาที่การเคลื่อนไหวจบ วนไม่จบหรือเริ่มตามเหตุการณ์อื่นถือว่าไม่จบ
const secs=v=>{const m=/^\s*\+?([\d.]+)(ms|s|min|h)?\s*$/.exec(v);return m?m[1]*({ms:.001,min:60,h:3600}[m[2]]||1):NaN};
const smilEnd=e=>{const b=secs(e.getAttribute('begin')||'0'),d=e.getAttribute('dur')?secs(e.getAttribute('dur')):0,n=e.getAttribute('repeatCount'),rd=e.getAttribute('repeatDur');if(!Number.isFinite(b)||!Number.isFinite(d)||rd||n==='indefinite')return Infinity;return b+d*(parseFloat(n)||1)};
// WebKit ไม่บอกรูปทรงระหว่างทางของเส้นที่แปลงร่าง จึงคำนวณเอง
const bez=(p,x)=>{const[a,b,c,d]=p,f=(u,m,n)=>3*u*(1-u)**2*m+3*u*u*(1-u)*n+u**3;let l=0,h=1;for(let i=0;i<24;i++){const m=(l+h)/2;if(f(m,a,c)<x)l=m;else h=m}return f((l+h)/2,b,d)};
const morph=(a,t)=>{const A=k=>a.getAttribute(k),V=(A('values')?A('values').split(';'):[A('from')??(a.targetElement||a.parentElement).getAttribute('d'),A('to')]).map(x=>x?.trim()).filter(Boolean),b=secs(A('begin')||'0'),d=secs(A('dur')||''),num=/[+-]?(?:\d+\.?\d*|\.\d+)(?:e[+-]?\d+)?/gi,N=V.length;if(N<2||!(d>0)||!Number.isFinite(b)||t<b)return null;
const n=A('repeatCount')==='indefinite'?Infinity:parseFloat(A('repeatCount'))||1,r=(t-b)/d;if(r>=n&&A('fill')!=='freeze')return null;let p=r>=n?n%1||1:r%1;const K=(A('keyTimes')||'').split(';').filter(x=>x.trim()).map(Number),T=K.length===N?K:V.map((_,i)=>i/(N-1)),mode=A('calcMode');if(mode==='discrete')return V[Math.min(N-1,K.length===N?T.findLastIndex(x=>x<=p):Math.floor(p*N))];
const i=Math.min(N-2,Math.max(0,T.findLastIndex(x=>x<=p)));let q=T[i+1]>T[i]?(p-T[i])/(T[i+1]-T[i]):1;const sp=mode==='spline'&&(A('keySplines')||'').split(';')[i]?.trim().split(/[\s,]+/).map(Number);if(sp?.length===4)q=bez(sp,q);
const x=V[i].match(num),y=V[i+1].match(num);if(!x||x.length!==y?.length||V[i].replace(num,'').replace(/[\s,]/g,'')!==V[i+1].replace(num,'').replace(/[\s,]/g,''))return q<.5?V[i]:V[i+1];let j=0;return V[i].replace(num,()=>{const o=+x[j]+(y[j]-x[j])*q;j++;return' '+(+o.toFixed(4))})};
// รอบที่ภาพวนกลับมาเหมือนเดิม นับเป็นเฟรม เฟรมที่วาดแล้วจึงใช้ซ้ำได้ทั้งคลิป null คือหารอบไม่ได้
const gcd=(a,b)=>b?gcd(b,a%b):a,loopOf=(smil,css)=>{let from=0;const P=[];for(const e of smil){const b=secs(e.getAttribute('begin')||'0'),d=e.getAttribute('dur')?secs(e.getAttribute('dur')):0,n=e.getAttribute('repeatCount');if(!Number.isFinite(b)||!Number.isFinite(d)||e.getAttribute('repeatDur')||n==='indefinite'&&e.getAttribute('accumulate')==='sum')return null;if(n==='indefinite'&&d>0){P.push(d);from=Math.max(from,b)}else from=Math.max(from,b+d*(parseFloat(n)||1))}
for(const a of css){const c=a.effect.getComputedTiming();if(c.iterations===Infinity){P.push(c.duration/1e3*(/alternate/.test(c.direction)?2:1));from=Math.max(from,c.delay/1e3)}else from=Math.max(from,c.endTime/1e3)}
const F=P.map(d=>d*SF);if(F.some(x=>x<1||Math.abs(x-Math.round(x))>.01))return null;const len=F.map(Math.round).reduce((a,b)=>a/gcd(a,b)*b,1);return len>SF*12?null:{from:Math.ceil(from*SF-1e-6),len}};
const svgMount=async text=>{const p=svgParse(text);if(!p)return null;const f=document.createElement('iframe');f.setAttribute('sandbox','allow-same-origin');f.setAttribute('aria-hidden','true');f.tabIndex=-1;
const vb=(p.r.getAttribute('viewBox')||'').trim().split(/[\s,]+/).map(Number),px=k=>{const v=p.r.getAttribute(k);return v&&/^\s*[\d.]+(px)?\s*$/.test(v)?parseFloat(v):0};let w=px('width'),h=px('height');const ok=vb.length===4&&vb[2]>0&&vb[3]>0;
if(!ok&&!(w&&h)){w=w||300;h=h||150}if(!w&&!h){w=vb[2];h=vb[3]}else if(!w)w=h*vb[2]/vb[3];else if(!h)h=w*vb[3]/vb[2];if(!ok)p.r.setAttribute('viewBox',`0 0 ${w} ${h}`);p.r.setAttribute('width',w);p.r.setAttribute('height',h);
f.style.cssText=`position:fixed;left:0;top:0;width:${Math.min(w,2000)}px;height:${Math.min(h,2000)}px;border:0;opacity:.01;z-index:-1;pointer-events:none`;
f.srcdoc='<!doctype html><meta http-equiv="Content-Security-Policy" content="default-src \'none\';style-src \'unsafe-inline\';img-src data:;font-src data:"><style>body{margin:0}</style><body>';
await new Promise(r=>{f.onload=r;document.body.append(f)});const d=f.contentDocument,s=d.importNode(p.r,true);d.body.append(s);
await new Promise(r=>setTimeout(r,300));s.pauseAnimations();
const all=[s,...s.querySelectorAll('*')],at=new Map(all.map((e,i)=>[e,i])),smil=all.filter(e=>ANI.test(e.localName)&&e.namespaceURI===SVGNS&&(e.targetElement||e.parentElement)),css=(d.getAnimations?.()||[]).filter(a=>at.has(a.effect?.target)&&!a.effect.pseudoElement);css.forEach(a=>a.pause());
const kebab=k=>k==='cssOffset'?'offset':k.replace(/[A-Z]/g,c=>'-'+c.toLowerCase()),props=new Map;for(const a of css){const o=props.get(a.effect.target)||new Set;for(const k of a.effect.getKeyframes())for(const n in k)if(!/^(offset|computedOffset|easing|composite)$/.test(n))o.add(kebab(n));if(o.has('transform')||o.has('rotate')||o.has('scale')||o.has('translate'))o.add('transform-origin');props.set(a.effect.target,o)}
const end=Math.max(0,...smil.map(smilEnd),...css.map(a=>{const e=a.effect.getComputedTiming().endTime;return e===Infinity?e:e/1e3}));
const k=Math.min(4,1600/Math.max(w,h)),W=Math.max(1,Math.round(w*k)),H=Math.max(1,Math.round(h*k)),list=v=>{const o=[];for(let i=0;i<v.numberOfItems;i++){const q=v.getItem(i);o.push(q.matrix?`matrix(${q.matrix.a} ${q.matrix.b} ${q.matrix.c} ${q.matrix.d} ${q.matrix.e} ${q.matrix.f})`:'x'in q&&'y'in q?q.x+','+q.y:q.value)}return o.join(' ')};
const value=(e,n)=>{if(n==='points'&&e.animatedPoints)return list(e.animatedPoints);const v=e[n]?.animVal;if(v===undefined||v===null)return null;if(typeof v!=='object')return n in e&&/^(number|string)$/.test(typeof v)?String(v):null;if('numberOfItems'in v)return list(v);if('width'in v)return[v.x,v.y,v.width,v.height].join(' ');return'value'in v?String(v.value):null};
return{root:s,js:p.js,moves:smil.length+css.length>0,end,loop:loopOf(smil,css),box:()=>s.getBBox(),w:W,h:H,bake:t=>{s.setCurrentTime(t);css.forEach(a=>{a.currentTime=t*1e3});const c=s.cloneNode(true),C=[c,...c.querySelectorAll('*')],V=d.defaultView,done=new Set;
for(const a of smil){const e=a.targetElement||a.parentElement,i=at.get(e);if(i===undefined)continue;const q=C[i],n=a.localName==='animateMotion'?'~':a.getAttribute('attributeName')?.replace(/^xlink:/,'')||'',key=i+n;if(!n||done.has(key))continue;done.add(key);
if(n==='~'||n==='transform'){if(smil.some(b=>b.localName==='animateMotion'&&(b.targetElement||b.parentElement)===e)){const p=e.parentElement.getScreenCTM?.(),m=p&&e.getScreenCTM()&&p.inverse().multiply(e.getScreenCTM());if(m)q.setAttribute('transform',`matrix(${m.a} ${m.b} ${m.c} ${m.d} ${m.e} ${m.f})`)}else q.setAttribute('transform',value(e,'transform')||'');continue}
if(n==='href'){const v=e.href?.animVal;if(v&&/^(#|data:image\/)/.test(v)){q.removeAttributeNS('http://www.w3.org/1999/xlink','href');q.setAttribute('href',v)}continue}
if(n==='d'&&!/Chrome\//.test(navigator.userAgent)){const m=morph(a,t);if(m)q.setAttribute('d',m);continue}
if(n==='class'){q.setAttribute('class',e.className.animVal);continue}
const v=value(e,n);if(v!==null){q.style.removeProperty(n);q.setAttribute(n,v)}const g=V.getComputedStyle(e).getPropertyValue(n);if(g&&n!=='viewBox')q.style.setProperty(n,g,'important')}
for(const[e,o]of props){const q=C[at.get(e)],g=V.getComputedStyle(e);for(const n of o)q.style.setProperty(n,g.getPropertyValue(n),'important')}
for(const a of css)C[at.get(a.effect.target)].style.setProperty('animation','none','important');
for(const e of smil)C[at.get(e)].remove();c.setAttribute('width',W);c.setAttribute('height',H);return new XMLSerializer().serializeToString(c)},close:()=>f.remove()}};
const svgIm=x=>loadIm('data:image/svg+xml;charset=utf-8,'+encodeURIComponent(x));
// asset ที่ขยับได้มี a.mo เป็นตัววาด โหลดเมื่อใช้ครั้งแรก
const mover=a=>a.mo??=(async()=>{const x=a.src??await(await fetch('/api/asset/'+a.id+'.svg')).text();delete a.src;const m=await svgMount(x);a.mv=m;soon();return m})().catch(()=>null);
const svgIdx=(a,t)=>{const i=Math.floor(Math.max(0,Math.min(t,a.end||1e9))*SF+1e-6),l=a.mv?.loop;return l&&i>=l.from+l.len?l.from+(i-l.from)%l.len:i};
const sframe=(a,i)=>{let f=a.fr.get(i);if(!f){f=svgIm(a.mv.bake(i/SF));f.ok.then(()=>soon());a.fr.set(i,f);if(a.fr.size>Math.max(KEEP,Math.min(240,(a.mv.loop?.from||0)+(a.mv.loop?.len||0))))a.fr.delete(a.fr.keys().next().value)}return f};
const svgFrame=(a,t)=>{if(!a.mv){mover(a);return a.im}const i=svgIdx(a,t),f=sframe(a,i);if(f.complete&&f.naturalWidth)return f;for(let n=1;n<20;n++){const p=a.fr.get(i-n);if(p?.complete&&p.naturalWidth)return p}return a.im};
const svgReady=async(a,t)=>{if(!await mover(a)||!a.mv)return a.im.ok;return sframe(a,svgIdx(a,t)).ok};
