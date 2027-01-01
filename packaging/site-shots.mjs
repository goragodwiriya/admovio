// ถ่ายภาพสำหรับหน้าเว็บจากโปรแกรมจริง ทั้งสองภาษา: node packaging/site-shots.mjs <โปรแกรมที่ build ด้วย -tags dev> [โฟลเดอร์]
// ใช้ cwebp รูปในคลิปตัวอย่างอยู่ที่ docs/site/pic
import{execFileSync}from'node:child_process';import fs from'node:fs';import path from'node:path';import{fileURLToPath}from'node:url';import{F,open,sleep,finish}from'../tests/chrome.mjs';
const site=fileURLToPath(new URL('../docs/site/',import.meta.url)),out=process.argv[3]||site;
const webp=(png,to,w,q=82)=>{fs.writeFileSync(F('s.png'),png);fs.mkdirSync(path.dirname(to),{recursive:true});execFileSync('cwebp',['-quiet','-q',q,'-m','6','-resize',w,0,F('s.png'),'-o',to])};
const T={
th:{name:'บ้านกาแฟ',brief:'ร้านกาแฟในสวน ใกล้มหาวิทยาลัย\nปัญหา: หาที่นั่งทำงานเงียบ ๆ ยาก\n- กาแฟดริป: เมล็ดไทยคั่วใหม่\n- ครัวซองต์: อบสดทุกเช้า\n- มัทฉะลาเต้: หวานน้อยได้',q:'คลิปแนะนำร้านกาแฟ เปิดใหม่ใกล้มหาวิทยาลัย มีที่นั่งทำงานและปลั๊กทุกโต๊ะ',
s:[['full','เช้านี้ ดริปสักแก้วไหม','เมล็ดไทยคั่วใหม่ทุกสัปดาห์',[],0,'เช้านี้ ดริปสักแก้วไหม'],['logo','บ้านกาแฟ','ร้านกาแฟในสวน ใกล้มหาวิทยาลัย',[],null,'บ้านกาแฟ ร้านกาแฟในสวน ใกล้มหาวิทยาลัย'],['cards','เมนูแนะนำ','',['กาแฟดริป: เมล็ดไทยคั่วใหม่','ครัวซองต์: อบสดทุกเช้า','มัทฉะลาเต้: หวานน้อยได้'],null,'กาแฟดริป ครัวซองต์อบสด และมัทฉะลาเต้'],['full','อบสดทุกเช้า','หมดแล้วหมดเลย',[],1,'ขนมอบสดทุกเช้า หมดแล้วหมดเลย'],['cta','แวะมานั่งเล่นกันนะ','เปิดทุกวัน 8.00-18.00',[],null,'แวะมานั่งเล่นกันนะ']],
say:['สลับฉาก 3 กับ 4','เปลี่ยนเป็นสีน้ำเงิน','ทำเป็นแนวตั้ง']},
en:{name:'Garden Cafe',brief:'A garden cafe near the university\nProblem: quiet places to work are hard to find\n- Drip coffee: freshly roasted Thai beans\n- Croissants: baked every morning\n- Matcha latte: less sweet if you like',q:'A clip for a new coffee shop near the university, with work seats and a socket at every table',
s:[['full','Drip coffee this morning?','Thai beans, freshly roasted',[],0,'How about a drip coffee this morning?'],['logo','Garden Cafe','A garden cafe near the university',[],null,'Garden Cafe, near the university'],['cards','On the menu','',['Drip coffee: freshly roasted Thai beans','Croissants: baked every morning','Matcha latte: less sweet if you like'],null,'Drip coffee, fresh croissants and matcha latte'],['full','Baked every morning','Come before they are gone',[],1,'Baked every morning. Come before they are gone'],['cta','Come and sit with us','Open daily 8:00-18:00',[],null,'Come and sit with us']],
say:['Swap scenes 3 and 4','Make it blue','Make it portrait']}};
try{const u=await open(),pics=['drip','bakery'].map(n=>fs.readFileSync(site+'pic/'+n+'.webp').toString('base64'));
for(const[l,t]of Object.entries(T)){const shot=async n=>webp(await u.shot(1360,860,1.5),path.join(out,l,n+'.webp'),1760);
await u.run(`await keepNow();S=fresh();for(const c of LIB)await api('projects/drop?id='+c.id,'');await loadLib();/* โปรเจ็คของภาษาก่อนไม่ต้องโผล่ในเมนู */await D.lang('${l}');S=fresh();S.lang='${l}';go('chat');render();$('#q').value=${JSON.stringify(t.q)};$('#q').dispatchEvent(new Event('input',{bubbles:true}))`);await shot('chat');
// ภาพหน้าแม่แบบ วาดด้วยโค้ดเดียวกับหน้าแม่แบบในโปรแกรม
await u.run(`go('tpl')`);await u.until(`$$('[data-tt]').length&&$$('[data-tt]').every(c=>c.done)`);await shot('tpl');
for(const[k,b]of Object.entries(await u.run(`return Object.fromEntries($$('[data-tt]').map(c=>[c.dataset.tt,c.toDataURL('image/png').split(',')[1]]))`)))webp(Buffer.from(b,'base64'),path.join(out,l,'t',k+'.webp'),400,80);
await u.run(`S={...fresh(),lang:'${l}',name:${JSON.stringify(t.name)},brief:${JSON.stringify(t.brief)},style:'leaf',pri:'#0b7285',acc:'#ffb020',dir:'h'};await addFiles(${JSON.stringify(pics)}.map((b,i)=>new File([Uint8Array.from(atob(b),c=>c.charCodeAt(0))],['drip','bakery'][i]+'.webp',{type:'image/webp'})));
S.scenes=${JSON.stringify(t.s)}.map(([type,title,sub,items,p,voice])=>mk({type,title,sub,items,voice,asset:p==null?null:S.pics[p],sec:4}));go('script')`);await sleep(600);await shot('script');
// คำสั่งเหล่านี้โปรแกรมทำเอง ไม่ได้เรียก AI
await u.run(`S.tab='ai';go('edit')`);for(const q of t.say)await u.run(`$('#q').value=${JSON.stringify(q)};D.ask()`);
await u.run(`S.sel=0;T=2.6;render();paint()`);await sleep(600);await shot('edit')}
if(u.errors.length)throw Error(u.errors.join('\n'));finish(0)}catch(e){console.error(e);finish(1)}
