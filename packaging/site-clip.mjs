// ทำคลิปแนะนำ Admovio ที่อยู่บนหน้าเว็บ ด้วย Admovio เองผ่าน MCP: node packaging/site-clip.mjs <โปรแกรม admovio>
// ใช้ภาพหน้าจอจาก site-shots.mjs แล้วย่อเป็น 720p ด้วย ffmpeg ตัวเต็ม 1080p อยู่ใน dist/
import{spawn,execFileSync}from'node:child_process';import fs from'node:fs';import readline from'node:readline';import{fileURLToPath}from'node:url';
const root=fileURLToPath(new URL('..',import.meta.url)),site=root+'docs/site/',home=root+'dist/clip-home';
const T={
th:{music:'bright',scenes:p=>[
{type:'hook',title:'อยากมีคลิปโปรโมต แต่ตัดต่อไม่เป็น?',sec:3},
{type:'logo',title:'Admovio',sub:'พิมพ์บอก แล้วได้คลิปพร้อมโพสต์',sec:3},
{type:'screen',title:'เล่าสั้น ๆ ว่าอยากได้คลิปอะไร',media:p('chat'),zoom:[.3,.38,.56,.22],sec:5},
{type:'screen',title:'หรือเลือกแม่แบบ\nมีให้ 32 แบบ',media:p('tpl'),sec:4},
{type:'screen',title:'แก้คำแล้วเห็นผลทันที',media:p('script'),zoom:[.17,.18,.5,.42],sec:5},
{type:'screen',title:'สั่งแก้ในแชตต่อได้',media:p('edit'),zoom:[.32,.05,.68,.77],sec:5},
{type:'list',title:'ได้ครบในตัว',items:['แนวนอนและแนวตั้ง','เพลงและเสียงพากย์','ซับจากบทพากย์','ส่งออก MP4 1080p'],sec:5},
{type:'cta',title:'โหลดใช้ฟรี บน Windows และ Linux',sub:'goragodwiriya.github.io/admovio',sec:4}]},
en:{music:'bright',scenes:p=>[
{type:'hook',title:"Need a promo clip, but can't edit video?",sec:3},
{type:'logo',title:'Admovio',sub:'Describe it. Get a clip ready to post.',sec:3},
{type:'screen',title:'Say what clip you want',media:p('chat'),zoom:[.3,.38,.56,.22],sec:5},
{type:'screen',title:'Or start from 32 templates',media:p('tpl'),sec:4},
{type:'screen',title:'Edit the words, see it right away',media:p('script'),zoom:[.17,.18,.5,.42],sec:5},
{type:'screen',title:'Keep editing by chat',media:p('edit'),zoom:[.32,.05,.68,.77],sec:5},
{type:'list',title:'All in one app',items:['Landscape and portrait','Music and narration','Subtitles from the script','1080p MP4 export'],sec:5},
{type:'cta',title:'Free for Windows and Linux',sub:'goragodwiriya.github.io/admovio/en',sec:4}]}};
fs.mkdirSync(home,{recursive:true});
const p=spawn(process.argv[2],['mcp'],{env:{...process.env,ADMOVIO_HOME:home},stdio:['pipe','pipe','inherit']}),wait={};let id=0;
readline.createInterface({input:p.stdout}).on('line',l=>{const m=JSON.parse(l);wait[m.id]?.(m)});
const call=(name,args)=>new Promise((ok,no)=>{wait[++id]=m=>m.error||m.result.isError?no(Error(JSON.stringify(m.error||m.result.content))):ok(m.result.content);p.stdin.write(JSON.stringify({jsonrpc:'2.0',id,method:'tools/call',params:{name,arguments:args}})+'\n')});
try{for(const[l,t]of Object.entries(T)){const png=n=>{const f=`${home}/${l}-${n}.png`;execFileSync('dwebp',['-quiet',`${site}${l}/${n}.webp`,'-o',f]);return f};
const full=`${root}dist/admovio-${l}.mp4`,v={name:'Admovio',language:l,style:'clean',primary:'#0b7285',accent:'#ffb020',logo:root+'build/appicon.png',music:t.music,transition:'slide',scenes:t.scenes(png)};
console.log((await call('create_video',{...v,direction:'h',output:full,overwrite:true}))[0].text);
execFileSync('ffmpeg',['-v','error','-y','-i',full,'-vf','scale=1280:-2','-c:v','libx264','-preset','slow','-crf','25','-pix_fmt','yuv420p','-c:a','aac','-b:a','112k','-movflags','+faststart',`${site}${l}/admovio.mp4`]);
execFileSync('ffmpeg',['-v','error','-y','-ss','5','-i',full,'-frames:v','1','-vf','scale=1280:-2',`${home}/${l}.png`]);execFileSync('cwebp',['-quiet','-q','80',`${home}/${l}.png`,'-o',`${site}${l}/admovio.webp`])}}
catch(e){console.error(e);process.exitCode=1}finally{p.stdin.end()}
