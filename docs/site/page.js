// หน้าเว็บของ Admovio ตัวลองเล่นใช้โค้ดวาดชุดเดียวกับโปรแกรม: app/lang.js app/scene.js app/themes.js
// (packaging/build.sh site คัดลอกมาจาก ui/) S กับ A คือสองตัวที่โค้ดชุดนั้นอ่าน
const A = {};
let S;
{
  LANG = document.documentElement.lang === 'en' ? 'en' : 'th';
  const $ = s => document.querySelector(s), th = LANG === 'th';
  const say = (t, e) => th ? t : e;

  /* ธุรกิจตัวอย่าง {n} คือชื่อที่ผู้ชมพิมพ์ ฉากเขียนเป็น [แบบ, หัวเรื่อง, บรรทัดรอง, รายการ, ภาพ, ภาพที่สอง] */
  const SHOPS = {
    cafe: { label: say('ร้านกาแฟ', 'Coffee shop'), name: say('บ้านกาแฟ', 'Garden Cafe'), style: 'leaf', pri: '#0b7285', acc: '#ffb020', trans: 'fade', s: th ? [
      ['full', 'เช้านี้ ดริปสักแก้วไหม', 'เมล็ดไทยคั่วใหม่', [], 'drip'],
      ['logo', '{n}', 'ร้านกาแฟในสวน'],
      ['cards', 'เมนูแนะนำ', '', ['กาแฟดริป: เมล็ดไทยคั่วใหม่', 'ครัวซองต์: อบสดทุกเช้า', 'มัทฉะลาเต้: หวานน้อยได้']],
      ['full', 'อบสดทุกเช้า', 'หมดแล้วหมดเลย', [], 'bakery'],
      ['cta', 'แวะมานั่งเล่นกันนะ', '{n}'],
    ] : [
      ['full', 'Drip coffee this morning?', 'Thai beans, freshly roasted', [], 'drip'],
      ['logo', '{n}', 'A coffee shop in a garden'],
      ['cards', 'On the menu', '', ['Drip coffee: freshly roasted beans', 'Croissants: baked every morning', 'Matcha latte: less sweet if you like']],
      ['full', 'Baked every morning', 'Come before they are gone', [], 'bakery'],
      ['cta', 'Come and sit with us', '{n}'],
    ] },
    food: { label: say('ร้านอาหาร', 'Restaurant'), name: say('ครัวคุณยาย', "Grandma's Kitchen"), style: 'pop', pri: '#c2410c', acc: '#facc15', trans: 'slide', s: th ? [
      ['hook', 'เที่ยงนี้กินอะไรดี'],
      ['full', 'ผัดไทยกุ้งสด', 'ผัดจานต่อจาน', [], 'padthai'],
      ['logo', '{n}', 'อาหารไทยตามสั่ง ส่งถึงบ้าน'],
      ['steps', 'สั่งง่ายใน 3 ขั้นตอน', '', ['เลือกเมนู', 'แจ้งที่อยู่', 'รอรับหน้าบ้าน']],
      ['cta', 'หิวเมื่อไร สั่งได้เลย', '{n}'],
    ] : [
      ['hook', "What's for lunch?"],
      ['full', 'Pad Thai with shrimp', 'Cooked to order', [], 'padthai'],
      ['logo', '{n}', 'Thai food, delivered'],
      ['steps', 'Order in 3 steps', '', ['Pick a dish', 'Tell us where', 'Meet us at the door']],
      ['cta', 'Hungry? Order now', '{n}'],
    ] },
    stay: { label: say('ที่พัก', 'Resort'), name: say('เล สบาย', 'Easy Shore'), style: 'wave', pri: '#0369a1', acc: '#fb7185', trans: 'fade', s: th ? [
      ['full', 'วันหยุดนี้ ไปทะเลกันไหม', '', [], 'pool'],
      ['logo', '{n}', 'ที่พักริมทะเล'],
      ['list', 'มาแล้วได้ทำอะไร', '', ['ดำน้ำดูปะการัง', 'พายเรือดูพระอาทิตย์ตก', 'อาหารทะเลสดทุกเย็น']],
      ['full', 'ตื่นมาเจอสวน', 'ห้องพักแบบไทย', [], 'room'],
      ['cta', 'จองวันหยุดของคุณ', '{n}'],
    ] : [
      ['full', 'A weekend by the sea?', '', [], 'pool'],
      ['logo', '{n}', 'A small seaside resort'],
      ['list', 'Things to do', '', ['Snorkel over the reef', 'Paddle out at sunset', 'Fresh seafood every evening']],
      ['full', 'Wake up to a garden', 'Thai style rooms', [], 'room'],
      ['cta', 'Book your days off', '{n}'],
    ] },
    event: { label: say('งานดนตรี', 'Concert'), name: say('ดนตรีในสวน', 'Park Live'), style: 'film', pri: '#be123c', acc: '#fb7185', trans: 'slide', s: th ? [
      ['full', 'คืนนี้ มาร้องไปด้วยกัน', '', [], 'concert'],
      ['logo', '{n}', 'เทศกาลดนตรีกลางแจ้ง'],
      ['cards', 'ไฮไลต์ในงาน', '', ['เวทีหลัก: วงดนตรีสดทั้งคืน', 'ตลาดนัด: อาหารและงานฝีมือ', 'ลานเด็ก: กิจกรรมทั้งวัน']],
      ['steps', 'เข้างานอย่างไร', '', ['ซื้อบัตร', 'รับ QR', 'สแกนหน้างาน']],
      ['cta', 'แล้วเจอกันในงาน', '{n}'],
    ] : [
      ['full', 'Sing with us tonight', '', [], 'concert'],
      ['logo', '{n}', 'An open-air music festival'],
      ['cards', 'Highlights', '', ['Main stage: live bands all night', 'Market: food and crafts', 'Kids area: activities all day']],
      ['steps', 'How to get in', '', ['Buy a ticket', 'Get a QR code', 'Scan at the gate']],
      ['cta', 'See you there', '{n}'],
    ] },
    app: { label: say('แอป', 'App'), name: say('คิวดี', 'Queuely'), style: 'grad', pri: '#4338ca', acc: '#f472b6', trans: 'slide', s: th ? [
      ['hook', 'ยังยืนรอคิวอยู่หรือเปล่า'],
      ['logo', '{n}', 'แอปจองคิวร้านอาหาร'],
      ['screen', 'สแกน QR แล้วรับคิวได้ทันที', '', [], 'phone'],
      ['screen', 'หน้าร้านเห็นทุกคิว', '', [], 'desk'],
      ['cta', 'ให้ลูกค้ารอที่ไหนก็ได้', '{n}'],
    ] : [
      ['hook', 'Still standing in line?'],
      ['logo', '{n}', 'A queue app for restaurants'],
      ['screen', 'Scan a QR code to join', '', [], 'phone'],
      ['screen', 'See every guest at the front desk', '', [], 'desk'],
      ['cta', 'Let guests wait anywhere', '{n}'],
    ] },
  };
  const SEC = { cards: 4.2, list: 4.2, steps: 4, full: 3.4, screen: 3.4 }, root = document.documentElement;
  const cv = $('#clip'), nameIn = $('#shop'), colorIn = $('#color'), playBtn = $('#play'), bar = $('#bar');
  let key = 'cafe', dir = 'h', scenes = [], T = 0, playing = !matchMedia('(prefers-reduced-motion: reduce)').matches, seen = true, typed = false;

  const load = id => {
    if (!id || id in SHOTS || A[id]) return;
    const im = new Image();
    im.src = new URL('pic/' + id + '.webp', document.querySelector('script[src$="page.js"]').src);
    im.onload = show;
    A[id] = { id, k: 'image', im };
  };
  const total = () => scenes.reduce((a, s) => a + s.sec, 0);
  const at = t => { let i = 0; while (i < scenes.length - 1 && t >= scenes[i].sec) t -= scenes[i++].sec; return [i, t]; };
  const show = () => {
    const [i, t] = at(T);
    draw(cv, scenes[i], t, { dir, prev: i ? scenes[i - 1] : null });
    bar.style.width = T / total() * 100 + '%';
  };
  // สีของหน้าแรกตามสีหลักของคลิป ปรับให้ตัวหนังสืออ่านออกเสมอ
  const paintPage = () => {
    const dark = contrast(S.pri, '#0a2e38') >= 6, back = dark ? S.pri : visible(S.pri, '#ffffff', 5);
    root.style.setProperty('--hero', back);
    root.style.setProperty('--on', dark ? '#0a2e38' : '#ffffff');
  };
  const build = () => {
    const o = SHOPS[key], n = nameIn.value.trim() || o.name;
    S = { name: n, lang: LANG, style: o.style, pri: colorIn.value, acc: o.acc, trans: o.trans, dir, logo: null, subs: false, blur: {}, pics: [], scenes: [] };
    scenes = o.s.map(([type, title, sub = '', items = [], asset = null]) => ({
      type, title: title.replace('{n}', n), sub: sub.replace('{n}', n), items, asset, asset2: null, frame: type === 'full' ? 'none' : 'auto', focus: null, voice: '', snd: null, sec: SEC[type] || 2.8,
    }));
    scenes.forEach(s => load(s.asset));
    paintPage();
    show();
  };
  const pick = k => {
    key = k;
    if (!typed) nameIn.value = SHOPS[k].name;
    colorIn.value = SHOPS[k].pri;
    T = playing ? 0 : 1.5;
    document.querySelectorAll('[data-shop]').forEach(b => b.setAttribute('aria-pressed', b.dataset.shop === k));
    build();
  };
  const shape = d => {
    dir = d;
    cv.width = d === 'v' ? 720 : 1280;
    cv.height = d === 'v' ? 1280 : 720;
    cv.parentElement.className = 'stage ' + d;
    document.querySelectorAll('[data-dir]').forEach(b => b.setAttribute('aria-pressed', b.dataset.dir === d));
    build();
  };
  const label = () => { playBtn.setAttribute('aria-label', playing ? say('หยุด', 'Pause') : say('เล่น', 'Play')); playBtn.dataset.on = playing; };

  $('#shops').innerHTML = Object.entries(SHOPS).map(([k, o]) => `<button type="button" data-shop="${k}"><i style="background:${o.pri}"></i>${o.label}</button>`).join('');
  document.addEventListener('click', async e => {
    const b = e.target.closest('button');
    if (!b) return;
    if (b.dataset.shop) pick(b.dataset.shop);
    else if (b.dataset.dir) shape(b.dataset.dir);
    else if (b === playBtn) { playing = !playing; label(); }
    else if (b.dataset.copy) {
      const code = document.getElementById(b.dataset.copy), old = b.textContent;
      try { await navigator.clipboard.writeText(code.textContent); b.textContent = say('คัดลอกแล้ว', 'Copied'); setTimeout(() => { b.textContent = old; }, 1800); }
      catch { getSelection().selectAllChildren(code); }
    }
  });
  nameIn.addEventListener('input', () => {
    typed = !!nameIn.value.trim();
    // ระหว่างพิมพ์ ให้เห็นฉากชื่อร้านทันที
    const i = scenes.findIndex(s => s.type === 'logo');
    T = scenes.slice(0, i).reduce((a, s) => a + s.sec, 0) + 1.2;
    build();
  });
  colorIn.addEventListener('input', build);

  let last = 0;
  const tick = now => {
    const d = (now - last) / 1000;
    if (d > .03) {
      last = now;
      if (playing && seen && !document.hidden) { T = (T + Math.min(d, .1)) % total(); show(); }
    }
    requestAnimationFrame(tick);
  };
  new IntersectionObserver(([x]) => { seen = x.isIntersecting; }).observe(cv);

  /* แม่แบบทั้งหมด ชื่อมาจากโปรแกรม ภาพมาจาก packaging/site-shots.mjs */
  $('#wall').innerHTML = Object.entries(TEMPLATES).map(([k, t]) => `<li><img src="${new URL(`${LANG}/t/${k}.webp`, document.querySelector('script[src$="page.js"]').src)}" width="400" height="225" loading="lazy" alt=""><b>${tr(t.n)}</b><span>${tr(t.d)}</span></li>`).join('');
  document.querySelectorAll('[data-count]').forEach(e => { e.textContent = Object.keys(e.dataset.count === 'styles' ? THEMES : TEMPLATES).length; });
  if (/Linux/.test(navigator.userAgent) && !/Android/.test(navigator.userAgent)) $('.get').classList.add('linux');

  label();
  pick('cafe');
  shape(matchMedia('(max-width: 40rem)').matches ? 'v' : 'h');
  // ฟอนต์มาช้ากว่าภาพแรก ล้างการจัดบรรทัดที่จำไว้แล้ววาดใหม่
  Promise.all(['700 40px Kanit', '400 40px Sarabun', '700 40px Sarabun'].map(f => document.fonts.load(f, 'กA'))).then(() => { LAY.clear(); for (const k in cache) delete cache[k]; show(); document.documentElement.dataset.ready = ''; });
  requestAnimationFrame(tick);
}
