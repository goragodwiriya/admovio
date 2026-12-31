// ทดสอบหน้าจอจริงใน Chrome แบบไม่มีหน้าต่าง: node tests/ui.mjs <โปรแกรมที่ build ด้วย -tags dev>
// ใช้ Node 18 ขึ้นไป ไม่ต้องติดตั้งแพ็กเกจ ตั้ง CHROME ได้ถ้าไม่ได้ชื่อ google-chrome
import{spawn,execFileSync}from'node:child_process';import fs from'node:fs';import os from'node:os';import path from'node:path';import assert from'node:assert/strict';
const exe=path.resolve(process.argv[2]),tmp=fs.mkdtempSync(path.join(os.tmpdir(),'admovio-ui-')),kids=[],sleep=ms=>new Promise(r=>setTimeout(r,ms));
const F=n=>path.join(tmp,n),env={...process.env,ADMOVIO_HOME:F('home'),ADMOVIO_SAVE:F('a.admovio'),ADMOVIO_VIDEO:F('out.mp4')};
const finish=code=>{for(const k of kids)k.kill();setTimeout(()=>{try{fs.rmSync(tmp,{recursive:true,force:true})}catch{}process.exit(code)},600)};
setTimeout(()=>{console.error('ใช้เวลานานเกินไป');finish(1)},120000).unref();
let port=18500+process.pid%1000;
let more={};
const open=async(...args)=>{const addr='127.0.0.1:'+ ++port,app=spawn(exe,args,{env:{...env,...more,ADMOVIO_DEV:addr},stdio:'ignore'}),ch=spawn(process.env.CHROME||'google-chrome',['--headless=new','--no-first-run','--window-size=1400,1000','--autoplay-policy=no-user-gesture-required','--user-data-dir='+F('chrome'+port),'--remote-debugging-pipe','about:blank'],{stdio:['ignore','ignore','ignore','pipe','pipe']});kids.push(app,ch);
let id=0,buf='',sid;const wait={},errors=[];ch.stdio[4].on('data',d=>{buf+=d;for(let i;(i=buf.indexOf('\0'))>=0;){const m=JSON.parse(buf.slice(0,i));buf=buf.slice(i+1);if(m.id)wait[m.id](m);else if(m.method==='Runtime.exceptionThrown')errors.push(m.params.exceptionDetails.exception?.description||m.params.exceptionDetails.text)}});
const send=(method,params={})=>new Promise(r=>{wait[++id]=r;ch.stdio[3].write(JSON.stringify({id,method,params,...(sid?{sessionId:sid}:{})})+'\0')});
let page;while(!page){page=(await send('Target.getTargets')).result.targetInfos.find(t=>t.type==='page');await sleep(100)}sid=(await send('Target.attachToTarget',{targetId:page.targetId,flatten:true})).result.sessionId;
const run=async x=>{const r=(await send('Runtime.evaluate',{expression:`(async()=>{${x}})()`,awaitPromise:true,returnByValue:true})).result;if(r.exceptionDetails)throw Error(r.exceptionDetails.exception?.description||r.exceptionDetails.text);return r.result.value};
const until=async(x,ms=20000)=>{for(const t=Date.now();Date.now()-t<ms;await sleep(100))if(await run(`return !!(${x})`).catch(()=>false))return;throw Error('รอไม่สำเร็จ: '+x)};
await send('Runtime.enable');for(let i=0;i<50;i++){if(!(await send('Page.navigate',{url:`http://${addr}/`})).result.errorText)break;await sleep(100)}await until(`typeof INFO==='object'&&INFO.version&&$('#main').innerHTML`);
return{run,until,errors,close:()=>{app.kill();ch.kill()}}};
const ask=`dlg.open&&$('[data-a=lvDrop]')`,test=async(n,f)=>{await f();console.log('ผ่าน',n)};
try{
let u=await open();
await test('แม่แบบทุกแบบวาดได้ทั้งสองสัดส่วน ข้อความครบ และหน้าตาไม่ซ้ำกัน',async()=>{const r=await u.run(`const bad=[],look=new Set,c=stage(480,270),keep=S;for(const[k,T]of Object.entries(TEMPLATES)){if(!GROUPS[T.g]||!THEMES[T.style]||!T.n||!T.d||!(T.music in {'@bright':1,'@calm':1,'@beat':1}))bad.push(k+' ข้อมูลไม่ครบ');look.add(T.style+T.pri);for(const dir of['h','v'])for(const brief of['',T.demo?.[1]||BRIEF])for(const len of[15,60]){S={...fresh(),dir,len,brief,tpl:k,style:T.style,pri:T.pri,acc:T.acc,name:brief&&T.demo?.[0]||''};for(const s of draftScenes()){if(brief&&['steps','list','cards'].includes(s.type)&&!s.items.length||s.type!=='chat'&&!s.title)bad.push(k+' '+s.type+' ว่าง');if(s.asset2==='phone'&&!s.asset)bad.push(k+' มีจอตัวอย่างในคลิปผู้ใช้');draw(c,s,3,{dir})}}}S=keep;return{bad:[...new Set(bad)],n:Object.keys(TEMPLATES).length,look:look.size}`);assert.deepEqual(r.bad,[]);assert.equal(r.look,r.n);assert(r.n>=32);
await u.run(`go('tpl')`);await u.until(`$$('[data-tt]').length===Object.keys(TEMPLATES).length&&$$('[data-tt]').every(c=>c.done)`)});
await test('CSP กันสคริปต์ที่แทรกเข้ามาในหน้า',async()=>{assert.equal(await u.run(`self.hit='';const s=document.createElement('script');s.textContent='hit+="script "';document.body.append(s);const d=document.createElement('div');d.innerHTML='<img src="data:," onerror="hit+=&quot;attr &quot;">';document.body.append(d);await new Promise(r=>setTimeout(r,300));s.remove();d.remove();return hit`),'')});
await test('คำขอ AI ที่ขาดกลางทางถูกนับเข้าเพดาน',async()=>{const r=await u.run(`const f=fetch,keep=AI;AI={has:true,set:{cap:1,rate:34}};self.fetch=(a,o)=>String(a).endsWith('/api/ai/chat')?Promise.resolve(Response.json({lost:true,cost:0,text:'',bad:'AI ตอบช้าเกินไป'})):f(a,o);S={...fresh(),scenes:[mk({type:'hook',title:'x'})]};const was=S.cost;await talk('แก้หน่อย');const one=S.cost-was;S.cost=0;await talk('ทำใหม่ทั้งหมด');const over=overCap(EST.draft);self.fetch=f;AI=keep;return{one,edit:EST.edit,last:S.chat.at(-1).t,over}`);assert.equal(r.one,r.edit);assert.equal(r.last,'AI ตอบช้าเกินไป');assert.equal(r.over,true);await u.run(`S=fresh();render()`)});
await test('งานที่ยังไม่บันทึกถูกถามก่อนทิ้ง',async()=>{await u.run(`S={...fresh(),name:'A',pri:'#ff0000',style:'bold',trans:'none',music:null,view:'edit',scenes:[0,1,2].map(i=>mk({type:'hook',title:'ฉาก '+i,sec:4}))};render();D.reset()`);await u.until(ask);
await u.run(`D.close()`);await u.until(`!dlg.open`);assert.equal(await u.run(`return S.scenes.length`),3);
await u.run(`D.reset()`);await u.until(ask);await u.run(`D.lvSave()`);await u.until(`!S.scenes.length`);assert(fs.existsSync(F('a.admovio')));
await u.run(`D.recent(0)`);await u.until(`S.name==='A'&&S.scenes.length===3`);assert.equal(await u.run(`return dirty()`),false);
await u.run(`D.play();D.play();D.sel(1);D.reset()`);await u.until(`!S.scenes.length`);assert.equal(await u.run(`return dlg.open`),false)});
await test('บันทึกอัตโนมัติไม่ได้ต้องแจ้ง',async()=>{await u.run(`self.f0=fetch;self.fetch=(a,o)=>String(a).endsWith('/api/auto')?Promise.resolve(new Response('disk full',{status:400})):f0(a,o);$('#toast').hidden=true;save()`);await u.until(`!$('#toast').hidden&&$('#toast').textContent.includes('disk full')`);await u.run(`self.fetch=f0`)});
// งาน B สีน้ำเงินเป็นไฟล์ งาน A สีแดงค้างอยู่โดยยังไม่บันทึก
await u.run(`S={...fresh(),name:'B',pri:'#0000ff',style:'bold',scenes:[mk({type:'hook',title:'งาน B'})]};await api('save?path='+q(${JSON.stringify(F('b.admovio'))}),JSON.stringify(doc()));S={...fresh(),name:'A',pri:'#ff0000',style:'bold',trans:'none',music:null,scenes:[0,1,2,3].map(i=>mk({type:'hook',title:'ฉาก '+i,sec:4}))};kept=null;save()`);await sleep(1200);assert.deepEqual(u.errors,[]);u.close();
u=await open(F('b.admovio'));
await test('เปิดโปรแกรมพร้อมไฟล์ งานที่ค้างอยู่ไม่ถูกทับ',async()=>{await u.until(ask);assert.equal(await u.run(`return S.name`),'A');await u.run(`D.close()`);await u.until(`!dlg.open`);assert.equal(await u.run(`return S.name+S.scenes.length`),'A4')});
await test('เปิดไฟล์อื่นระหว่างส่งออก วิดีโอยังเป็นของงานเดิม',async()=>{await u.run(`D.export();D.run(0,$('[data-a=run]',dlg))`);await u.until(`$('progress',dlg)`);await u.run(`openInitial();D.reset()`);await u.until(`!busy`,60000);assert.equal(await u.run(`return S.name+S.scenes.length`),'A4');
for(const t of[1,8,15]){const[r,,b]=execFileSync('ffmpeg',['-v','error','-ss',t,'-i',F('out.mp4'),'-frames:v','1','-vf','scale=1:1','-f','rawvideo','-pix_fmt','rgb24','-']);assert(r>150&&b<90,`วินาที ${t} สีผิด`)}
await u.run(`D.close()`);await u.until(ask);await u.run(`D.lvDrop()`);await u.until(`S.name==='B'`)});
assert.deepEqual(u.errors,[]);u.close();
// ffmpeg ปลอม ผ่านการลองตัวเข้ารหัสแล้วค้าง ไม่รับภาพ
fs.mkdirSync(F('bin'));fs.writeFileSync(F('bin/ffmpeg'),'#!/bin/sh\ncase "$*" in *lavfi*) exit 0;; esac\nexec sleep 60\n',{mode:0o755});more={ADMOVIO_HOME:F('home2'),PATH:F('bin')+':'+process.env.PATH};u=await open();
await test('ffmpeg ค้าง กดยกเลิกแล้วหลุดทันที',async()=>{await u.run(`S={...fresh(),music:null,scenes:[mk({type:'hook',title:'x',sec:4})]};render();D.export();D.run(0,$('[data-a=run]',dlg))`);await u.until(`$('progress',dlg)`);await sleep(1500);assert.equal(await u.run(`return !!busy`),true);await u.run(`D.close()`);await u.until(`!busy`,5000);assert(await u.run(`return $('#xp').textContent.includes('ยกเลิกแล้ว')`))});
assert.deepEqual(u.errors,[]);console.log('ผ่านทั้งหมด');finish(0)}catch(e){console.error(e);finish(1)}
