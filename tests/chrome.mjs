// เปิดโปรแกรมที่ build ด้วย -tags dev แล้วสั่งหน้าจอใน Chrome แบบไม่มีหน้าต่าง เทสต์หน้าจอทุกไฟล์ใช้ร่วมกัน
// ใช้ Node 18 ขึ้นไป ไม่ต้องติดตั้งแพ็กเกจ ตั้ง CHROME ได้ถ้าไม่ได้ชื่อ google-chrome
import{spawn}from'node:child_process';import fs from'node:fs';import os from'node:os';import path from'node:path';import net from'node:net';
const exe=path.resolve(process.argv[2]),tmp=fs.mkdtempSync(path.join(os.tmpdir(),'admovio-ui-')),kids=[];export const sleep=ms=>new Promise(r=>setTimeout(r,ms));
export const F=n=>path.join(tmp,n),env={...process.env,ADMOVIO_HOME:F('home'),ADMOVIO_SAVE:F('a.admovio'),ADMOVIO_VIDEO:F('out.mp4'),ADMOVIO_FOLDER:F('out'),ADMOVIO_UPDATE:'off'};
fs.mkdirSync(F('out'));
export const finish=code=>{for(const k of kids)k.kill();setTimeout(()=>{try{fs.rmSync(tmp,{recursive:true,force:true})}catch{}process.exit(code)},600)};
setTimeout(()=>{console.error('ใช้เวลานานเกินไป');finish(1)},+process.env.ADMOVIO_WAIT||120000).unref();
let port=20000+process.pid%1500*8; // เผื่อช่องให้แต่ละโปรเซส เทสต์หลายไฟล์จึงรันพร้อมกันได้
// พอร์ตที่โปรแกรมอื่นใช้อยู่ต้องข้าม ไม่อย่างนั้นเทสต์จะไปคุยกับโปรแกรมผิดตัว
const free=p=>new Promise(r=>{const s=net.createServer();s.once('error',()=>r(false));s.listen(p,'127.0.0.1',()=>s.close(()=>r(true)))});
export const open=async(...args)=>{while(!await free(++port));const addr='127.0.0.1:'+port,app=spawn(exe,args,{env:{...env,ADMOVIO_DEV:addr},stdio:'ignore'});kids.push(app);
const v=await visit(`http://${addr}/`,`typeof INFO==='object'&&INFO.version&&$('#main').innerHTML`);return{...v,close:()=>{app.kill();v.close()}}};
// เปิดหน้าเว็บใดก็ได้ แล้วรอจน ready เป็นจริง
export const visit=async(url,ready)=>{const ch=spawn(process.env.CHROME||'google-chrome',['--headless=new','--no-first-run',/* จำลองเมาส์ เพราะ Chrome แบบนี้ทำตัวเป็นจอสัมผัส */'--blink-settings=primaryHoverType=2,availableHoverTypes=2,primaryPointerType=4,availablePointerTypes=4','--window-size=1400,1000','--autoplay-policy=no-user-gesture-required','--user-data-dir='+F('chrome'+ ++port),'--remote-debugging-pipe','about:blank'],{stdio:['ignore','ignore','ignore','pipe','pipe']});kids.push(ch);
let id=0,buf='',sid;const wait={},errors=[];ch.stdio[4].on('data',d=>{buf+=d;for(let i;(i=buf.indexOf('\0'))>=0;){const m=JSON.parse(buf.slice(0,i));buf=buf.slice(i+1);if(m.id)wait[m.id](m);else if(m.method==='Runtime.exceptionThrown')errors.push(m.params.exceptionDetails.exception?.description||m.params.exceptionDetails.text)}});
const send=(method,params={})=>new Promise(r=>{wait[++id]=r;ch.stdio[3].write(JSON.stringify({id,method,params,...(sid?{sessionId:sid}:{})})+'\0')});
let page;while(!page){page=(await send('Target.getTargets')).result.targetInfos.find(t=>t.type==='page');await sleep(100)}sid=(await send('Target.attachToTarget',{targetId:page.targetId,flatten:true})).result.sessionId;
const run=async x=>{const r=(await send('Runtime.evaluate',{expression:`(async()=>{${x}})()`,awaitPromise:true,returnByValue:true})).result;if(r.exceptionDetails)throw Error(r.exceptionDetails.exception?.description||r.exceptionDetails.text);return r.result.value};
const until=async(x,ms=20000)=>{for(const t=Date.now();Date.now()-t<ms;await sleep(100))if(await run(`return !!(${x})`).catch(()=>false))return;throw Error('รอไม่สำเร็จ: '+x)};
// ขนาดพื้นที่หน้าเว็บ รอสองเฟรมให้จัดหน้าและวาดใหม่เสร็จ
const size=async(width,height)=>{await send('Emulation.setDeviceMetricsOverride',{width,height,deviceScaleFactor:1,mobile:false});await run(`await new Promise(r=>requestAnimationFrame(()=>requestAnimationFrame(r)))`)};
// ภาพหน้าจอ PNG scale คือจำนวนพิกเซลจริงต่อหนึ่งพิกเซลของหน้าเว็บ
const shot=async(width,height,scale=1)=>{await send('Emulation.setDeviceMetricsOverride',{width,height,deviceScaleFactor:scale,mobile:false});await sleep(500);return Buffer.from((await send('Page.captureScreenshot',{format:'png'})).result.data,'base64')};
await send('Runtime.enable');for(let i=0;i<50;i++){if(!(await send('Page.navigate',{url})).result.errorText)break;await sleep(100)}await until(ready).catch(e=>{throw Error([e.message,...errors].join('\n'))});
return{run,until,size,shot,errors,close:()=>ch.kill()}};
export const test=async(n,f)=>{await f();console.log('ผ่าน',n)};
