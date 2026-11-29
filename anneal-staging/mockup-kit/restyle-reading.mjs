// System design: the reading page and the practice drill (brief, drill, compare), made from the live pages.
import { build, BLOG } from './restyle-lib.mjs';

const SAMPLE_ANSWERS = [
    'Sample answer: shorten a long URL, redirect a short one. 100:1 reads to writes.',
    'Sample answer: Link (code, long URL, owner, expiry), User.',
    'Sample answer: POST /links returns a code. GET /{code} redirects.',
    'Sample answer: API behind a load balancer, a cache in front of the store, a counter service for codes.',
    'Sample answer: hot links are cached; codes come from ranges handed to each server.',
];

// the drill is driven in a throwaway browser: Start, boxes on the canvas and typing stay in that browser's storage
async function toStep(page, step) {
    await page.getByRole('button', { name: /Start the clock/ }).click();
    await page.waitForSelector('.sd-art textarea');
    for (let i = 0; i < step; i++) {
        await page.fill('.sd-art textarea', SAMPLE_ANSWERS[i]);
        await page.locator('.sd-art .sd-go').click();
    }
}
async function drill(page) {
    await toStep(page, 3);
    await page.fill('.sd-art textarea', SAMPLE_ANSWERS[3]);
    for (const [label, kind] of [['Load balancer', 'Service'], ['Link service', 'Service'], ['Cache', 'Store'], ['Link store', 'Store']]) {
        await page.fill('.sd-tool input', label);
        await page.locator('.sd-tool button', { hasText: '+ ' + kind }).click();
        await page.waitForTimeout(80);
    }
}
async function drillSettled(page) {
    await drill(page);
    await page.waitForTimeout(1600);
}
async function compare(page) {
    await toStep(page, 4);
    await page.fill('.sd-art textarea', SAMPLE_ANSWERS[4]);
    await page.locator('.sd-art .sd-go').click(); // "I'm done, compare": the save is answered inside the browser
    await page.waitForSelector('.sd-cmp');
    await page.waitForTimeout(1500);
}

function decorateLearn() {
    const q = (s, r = document) => r.querySelector(s);
    const main = q('#root main');
    main.classList.add('rs', 'rs-learn');
    document.querySelectorAll('.rd-sec').forEach((s, i) => { s.dataset.sec = i; });
    document.querySelectorAll('figure.sd-fig').forEach((f) => f.prepend($el('button', 'rs-expand', 'Expand diagram', { type: 'button', 'data-expand': '' })));
    const sets = q('.rd-sets');
    sets.prepend($el('button', 'rs-skim', 'Skim: headings, first lines, figures <i class="rs-tag">proposed</i>', { type: 'button', 'aria-pressed': 'false' }));
    document.querySelectorAll('.sd-checks .sd-q').forEach((c, i) => {
        c.prepend($el('span', 'rs-qno', String(i + 1).padStart(2, '0')));
        c.append($el('div', 'rs-cmp', '<div><small>YOURS</small><p data-mine>Nothing written.</p></div><div><small>ANSWER</small><p>The page\'s own answer opens here. The mockup leaves it out, so this check is not given away.</p></div>', { hidden: '' }));
    });
}

function decorateBrief() {
    const q = (s, r = document) => r.querySelector(s);
    q('#root main').classList.add('rs', 'rs-brief');
    const art = q('.sd-art');
    art.querySelector('h2').classList.add('rs-dup');
    art.insertBefore(art.querySelector('.sd-row'), art.querySelector('.sd-steps'));
    const total = [...art.querySelectorAll('.sd-steps li span')].reduce((n, s) => n + parseInt(s.textContent, 10), 0);
    art.querySelectorAll('.sd-steps li').forEach((li) => li.append($el('i', 'rs-minbar', `<b style="width:${(parseInt(li.querySelector('span').textContent, 10) / total) * 100}%"></b>`)));
}

function decorateDrill() {
    const q = (s, r = document) => r.querySelector(s);
    const main = q('#root main');
    main.classList.add('rs', 'rs-drill');
    q('.sd-art').prepend($el('p', 'rs-note', 'The answer and the four boxes are sample content typed for this mockup.'));
    q('.sd-art h2').classList.add('rs-dup');
    const cv = q('.sd-canvas');
    cv.prepend($el('div', 'rs-cvbar', '<button type="button" data-big aria-pressed="false">Give the diagram the whole screen</button><button type="button" data-wide aria-pressed="false">Hide side panels</button><i class="rs-tag">proposed</i>'));
}

function decorateCompare() {
    const q = (s, r = document) => r.querySelector(s);
    q('#root main').classList.add('rs', 'rs-compare');
    q('.sd-art').prepend($el('p', 'rs-note', 'Your answers are sample text typed for this mockup; nothing was saved. The references and rubric are the real ones for this drill (they give the drill away).'));
    const nav = [...document.querySelectorAll('.sd-cmp')].filter((s) => s.id);
    q('.sd-art').append($el('div', 'rs-jump', nav.map((s, i) => `<button type="button" data-jump="${s.id}"><b>${String(i + 1).padStart(2, '0')}</b>${$esc(s.querySelector('h4').textContent)}</button>`).join('') + '<i class="rs-tag">proposed</i>'));
}

const skin = BLOG + `
/* shared: no divider lines, same width for text, code, figures and panels */
.rs .ly-pn{border-color:var(--line2)}
.rs-note{margin:0 0 10px;padding:8px 12px;border-radius:10px;background:var(--warn-bg);color:var(--warn);font:600 12px/1.5 var(--mono)}
.rs-dup{position:absolute!important;width:1px;height:1px;overflow:hidden;clip-path:inset(50%)}
/* ---- reading ---- */
.rs-learn .ly-lay{grid-template-columns:260px minmax(0,1fr) 240px!important}
.rs-learn .ly-cp .rd-wrap{max-width:none!important;width:100%;margin:0}
.rs-learn .rd-wrap>*,.rs-learn .rd-wrap>div>.ly-pn{max-width:none!important;width:100%;box-sizing:border-box}
.rs-learn .rd-art{padding:40px 44px 36px}
.rs-learn .rd-art *{max-width:none!important}
.rs-learn .rd-art>.sd-k,.rs-learn .rd-art>h2{display:none}
.rs-learn .rd-art .sd-lede{font-size:21px;line-height:1.6;color:var(--fg);margin-top:0}
.rs-learn .rd-art .sd-md{font-size:var(--rs-size,17px);line-height:var(--rs-lh,1.75)}
.rs-learn .rd-sum{border-radius:16px}
.rs-learn .rd-sec{margin-top:46px;scroll-margin-top:110px;border:0}
.rs-learn .rd-h{display:grid;grid-template-columns:56px minmax(0,1fr) auto;align-items:baseline;gap:0;margin-bottom:6px}
.rs-learn .rd-h em{font:700 32px/1 var(--sans);font-style:normal;letter-spacing:-.04em;color:color-mix(in oklab,var(--warn) 62%,var(--panel))}
.rs-learn .rd-h h3{font-size:27px;letter-spacing:-.025em;margin:0}
.rs-learn .sd-code{border:0;border-radius:14px;background:var(--bg)}.rs-learn .sd-code pre{overflow:auto;font-size:13.5px}.rs-learn .sd-ln,.rs-learn .sd-ln *{white-space:pre-wrap!important;overflow-wrap:anywhere}.rs-learn .sd-ln>*:last-child{min-width:0}.rs-learn .sd-code-h{border:0}
.rs-learn figure.sd-fig{position:relative;margin:26px 0;padding:46px 18px 18px;border-radius:16px;background:var(--bg);border:0}
.rs-learn figure.sd-fig svg{width:100%!important;height:auto!important;max-height:520px;min-height:300px}
.rs-learn figure.sd-fig figcaption{font-size:15px;margin:10px 0}
.rs-expand{position:absolute;right:12px;top:10px;padding:6px 12px;border-radius:8px;background:var(--panel);font:600 12px var(--mono);color:var(--mut)}
.rs-learn figure.sd-fig.rs-big{position:fixed;inset:20px;z-index:200;margin:0;overflow:auto;box-shadow:0 0 0 100vmax color-mix(in oklab,#000 55%,transparent);align-content:center}.rs-learn figure.sd-fig.rs-big svg{max-height:68vh;min-height:56vh}
.rs-learn aside.sd-call{border:0;border-radius:14px}
.rs-learn .rd-srcs{display:grid;grid-template-columns:repeat(auto-fill,minmax(min(100%,300px),1fr));gap:10px}.rs-learn .sd-srcs{border:0}
.rs-learn.rs-skimming .rd-sec .sd-md>*:not(:first-child),.rs-learn.rs-skimming .rd-sec .sd-code,.rs-learn.rs-skimming aside.sd-call{display:none}
.rs-learn.rs-skimming .rd-sec{margin-top:28px}
.rs-skim{display:grid;gap:6px;justify-items:start;width:100%;padding:10px 12px;margin-bottom:4px;border-radius:10px;background:var(--inset);text-align:left;font-size:13px;font-weight:600}.rs-skim[aria-pressed=true]{box-shadow:inset 0 0 0 1px var(--warn)}
.rs-learn .sd-checks{padding:28px 32px;margin-top:16px}
.rs-learn .sd-checks .sd-q{display:grid;grid-template-columns:56px minmax(0,1fr);row-gap:12px;padding:20px 0;border:0}
.rs-learn .sd-checks .sd-q>*{grid-column:2}.rs-learn .sd-checks .sd-q>.rs-qno{grid-column:1;grid-row:1;font:700 28px/1 var(--sans);letter-spacing:-.03em;color:var(--dim)}
.rs-learn .sd-checks .sd-q>b{grid-row:1;font-size:17px;line-height:1.5}
.rs-learn .sd-checks textarea{width:100%;min-height:150px;box-sizing:border-box;border-radius:12px;font-size:15px;padding:12px 14px}
.rs-cmp{display:grid;grid-template-columns:1fr 1fr;gap:10px}.rs-cmp>div{padding:12px 14px;border-radius:12px;background:var(--inset)}.rs-cmp small{font:600 11px var(--mono);letter-spacing:.12em;color:var(--dim)}.rs-cmp p{margin:6px 0 0;line-height:1.6}
.rs-learn.rs-w-n .rd-wrap{max-width:780px!important;margin:0 auto}
.rs-learn.rs-w-w .ly-lay{grid-template-columns:260px minmax(0,1fr)!important}.rs-learn.rs-w-w .ly-rp{display:none}
.rs-learn.rs-focus .ly-lay{grid-template-columns:minmax(0,1fr)!important}.rs-learn.rs-focus .ly-lp,.rs-learn.rs-focus .ly-rp{display:none}
.rs-unfocus{position:fixed;left:16px;top:70px;z-index:60;padding:7px 12px;border-radius:999px;background:var(--panel);border:1px solid var(--line);font:600 12px var(--mono)}
/* ---- brief ---- */
.rs-brief .sd-art{padding:40px 44px;border-radius:20px;background:radial-gradient(120% 90% at 100% 0%,color-mix(in oklab,var(--warn) 16%,transparent),transparent 60%),var(--panel)}
.rs-brief .sd-art *{max-width:none}
.rs-brief .sd-lede{font-size:clamp(20px,2vw,27px);line-height:1.45;letter-spacing:-.015em;color:var(--fg);margin:12px 0 20px}
.rs-brief .sd-steps{display:grid;gap:10px;padding:0}
.rs-brief .sd-steps li{display:grid;grid-template-columns:minmax(0,1fr) auto;gap:4px 18px;padding:16px 20px 16px 76px;border-radius:14px;background:var(--panel);position:relative;border:1px solid var(--line2)}
.rs-brief .sd-steps li::before{position:absolute;left:20px;top:50%;translate:0 -50%;font:700 30px/1 var(--sans);letter-spacing:-.03em;color:var(--dim);background:none;border:0;width:auto;height:auto}
.rs-brief .sd-steps li b{font-size:17px;grid-column:1;grid-row:1}.rs-brief .sd-steps li small{grid-column:1;grid-row:2}.rs-brief .sd-steps li span{grid-column:2;grid-row:1/span 2;align-self:center;font:600 14px var(--mono);color:var(--warn)}
.rs-minbar{grid-column:1/-1;display:block;height:4px;margin-top:6px;border-radius:2px;background:var(--line2)}.rs-minbar b{display:block;height:100%;border-radius:2px;background:var(--warn)}
.rs-brief .sd-row{margin:0 0 20px}.rs-brief .sd-row .sd-go{height:52px;padding:0 30px;font-size:16px;border-radius:12px}
/* ---- drill ---- */
.rs-drill .ly-lay{grid-template-columns:230px minmax(0,1fr) 240px!important}
.rs-drill .ly-cp,.rs-compare .ly-cp{display:grid;gap:14px;grid-template-columns:minmax(0,1fr)}
.rs-drill .ly-cp>*,.rs-compare .ly-cp>*{max-width:none!important;margin:0}
.rs-drill .sd-art{padding:24px 28px}.rs-drill .sd-art *{max-width:none}.rs-drill .sd-lede{font-size:18px;line-height:1.55;color:var(--fg)}
.rs-drill .sd-art textarea{width:100%;box-sizing:border-box;height:96px;min-height:96px;padding:14px 16px;border-radius:12px;font-size:15px;line-height:1.65}
.rs-drill .sd-svg{width:100%;height:auto;aspect-ratio:720/300;min-height:320px;background:var(--bg);border-radius:12px;border:0}
.rs-cvbar{display:flex;flex-wrap:wrap;gap:8px;align-items:center;margin-bottom:8px}.rs-cvbar button{padding:6px 12px;border-radius:8px;border:1px dashed var(--line);font:600 12px var(--mono);color:var(--mut)}.rs-cvbar button[aria-pressed=true]{color:var(--fg);border-color:var(--warn)}
.rs-drill .sd-canvas.rs-big{position:fixed;inset:20px;z-index:200;padding:16px;border-radius:16px;background:var(--panel);box-shadow:0 0 0 100vmax color-mix(in oklab,#000 55%,transparent);overflow:auto}.rs-drill .sd-canvas.rs-big .sd-svg{aspect-ratio:auto;height:calc(100vh - 190px)}
.rs-drill.rs-wide .ly-lay{grid-template-columns:minmax(0,1fr)!important}.rs-drill.rs-wide .ly-lp,.rs-drill.rs-wide .ly-rp{display:none}
/* ---- compare ---- */
.rs-compare .ly-lay{grid-template-columns:230px minmax(0,1fr) 240px!important}
.rs-compare .sd-art,.rs-compare .sd-cmp{padding:24px 28px}.rs-compare .sd-art *,.rs-compare .sd-cmp *{max-width:none}
.rs-compare .sd-cmp{scroll-margin-top:110px}.rs-compare .sd-cmp h4{font-size:22px;letter-spacing:-.02em;margin-bottom:14px}
.rs-compare .sd-two{display:grid;grid-template-columns:minmax(0,2fr) minmax(0,3fr);gap:12px}.rs-compare .sd-two>div{padding:14px 16px;border-radius:12px;background:var(--inset);border:0;line-height:1.7;overflow:hidden}.rs-compare .sd-two>div:first-child{align-self:start;position:sticky;top:118px}.rs-compare .sd-two pre{white-space:pre-wrap;overflow-wrap:anywhere;background:none;padding:0;border:0}
.rs-compare .sd-rub{display:grid;gap:8px;margin-top:14px;border:0}.rs-compare .sd-rub>div{display:grid;grid-template-columns:minmax(0,1fr) auto;gap:16px;align-items:center;padding:12px 16px;border-radius:12px;border:1px solid var(--line2)}
.rs-jump{display:flex;flex-wrap:wrap;gap:8px;align-items:center;margin-top:14px}.rs-jump button{display:inline-flex;gap:8px;padding:8px 14px;border-radius:999px;background:var(--inset);font-size:13px;font-weight:600}.rs-jump b{color:var(--warn);font-family:var(--mono)}
@media (max-width:1250px){.rs-learn .ly-lay,.rs-drill .ly-lay,.rs-compare .ly-lay{grid-template-columns:220px minmax(0,1fr)!important}.rs-learn .ly-rp,.rs-drill .ly-rp,.rs-compare .ly-rp{grid-column:2}}
@media (max-width:900px){.rs-learn .ly-lay,.rs-drill .ly-lay,.rs-compare .ly-lay{grid-template-columns:minmax(0,1fr)!important}.rs-learn .ly-rp,.rs-drill .ly-rp,.rs-compare .ly-rp{grid-column:1}}
@media (max-width:700px){.rs-learn .rd-art .sd-lede{font-size:17px}.rs-compare .sd-two>div:first-child{position:static}.rs-learn .rd-art,.rs-brief .sd-art,.rs-drill .sd-art,.rs-compare .sd-art,.rs-compare .sd-cmp,.rs-learn .sd-checks{padding:20px 16px}.rs-learn .rd-h{grid-template-columns:40px minmax(0,1fr) auto}.rs-learn .rd-h em{font-size:22px}.rs-learn .rd-h h3{font-size:21px}.rs-learn .sd-checks .sd-q{grid-template-columns:34px minmax(0,1fr)}.rs-cmp,.rs-compare .sd-two,.rs-compare .sd-rub>div{grid-template-columns:minmax(0,1fr)}.rs-brief .sd-steps li{padding-left:56px}.rs-brief .sd-steps li::before{left:14px;font-size:20px}.rs-drill .sd-svg{min-height:170px}.rs-learn figure.sd-fig svg{min-height:0}}
`;

const js = `
// side panel drawer on narrow screens
addEventListener('click',e=>{const b=e.target.closest('.ly-pbar button');if(b){b.closest('main').querySelector('.ly-lay').classList.add('open')}if(e.target.closest('.ly-scrim'))e.target.closest('.ly-lay').classList.remove('open')});
(()=>{const m=$('#learn main');if(!m)return;const secs=$$('.rd-sec',m);
$$('.rd-toc a',m).forEach((a,i)=>a.addEventListener('click',e=>{e.preventDefault();$$('.rd-toc a',m).forEach(x=>x.classList.toggle('on',x===a));(secs[i]||$('.sd-checks',m)).scrollIntoView({behavior:'smooth',block:'start'})}));
const seg=(row,fn)=>$$('button',row).forEach(b=>b.addEventListener('click',()=>{$$('button',row).forEach(x=>x.classList.toggle('on',x===b));fn(b.textContent.trim())}));
const rows=$$('.rd-set',m);seg(rows[0],v=>{m.classList.toggle('rs-w-n',v==='N');m.classList.toggle('rs-w-w',v==='W')});
seg(rows[1],v=>m.style.setProperty('--rs-size',{S:'15px',M:'17px',L:'19px',XL:'21px'}[v]));seg(rows[2],v=>m.style.setProperty('--rs-lh',{Tight:'1.55',Normal:'1.75',Relaxed:'2'}[v]));
const sk=$('.rs-skim',m);sk.onclick=()=>sk.setAttribute('aria-pressed',m.classList.toggle('rs-skimming'));
const focus=()=>{const on=m.classList.toggle('rs-focus');let u=$('.rs-unfocus',m);if(on&&!u){u=document.createElement('button');u.className='rs-unfocus';u.type='button';u.textContent='Leave focus mode (F)';u.onclick=focus;m.append(u)}else if(!on&&u)u.remove()};$('.rd-focus',m).onclick=focus;
addEventListener('keydown',e=>{if(!m.closest('.rs-screen').hidden&&e.key==='f'&&!/INPUT|TEXTAREA/.test(e.target.tagName))focus()});
$$('[data-expand]',m).forEach(b=>b.onclick=()=>{const big=b.parentElement.classList.toggle('rs-big');b.textContent=big?'Close':'Expand diagram'});
addEventListener('keydown',e=>{if(e.key==='Escape')$$('figure.rs-big').forEach(f=>{f.classList.remove('rs-big');$('[data-expand]',f).textContent='Expand diagram'})});
$$('.sd-q',m).forEach(c=>{const b=$('.sd-row button',c);b.addEventListener('click',()=>{const box=$('.rs-cmp',c);box.hidden=!box.hidden;$('[data-mine]',box).textContent=$('textarea',c).value||'Nothing written.'})});
})();
(()=>{const m=$('#drill main');if(!m)return;const cv=$('.sd-canvas',m),big=$('[data-big]',m),wide=$('[data-wide]',m);
big.onclick=()=>{const on=cv.classList.toggle('rs-big');big.setAttribute('aria-pressed',on);big.textContent=on?'Close the full screen':'Give the diagram the whole screen'};
wide.onclick=()=>{const on=m.classList.toggle('rs-wide');wide.setAttribute('aria-pressed',on);wide.textContent=on?'Show side panels':'Hide side panels'};})();
(()=>{const m=$('#compare main');if(!m)return;$$('[data-jump]',m).forEach(b=>b.onclick=()=>document.getElementById(b.dataset.jump).scrollIntoView({behavior:'smooth'}));
const save=$('.sd-submit .sd-go',m),total=$$('.sd-seg',m).length;
$$('.sd-seg button',m).forEach(b=>b.addEventListener('click',()=>{$$('button',b.parentElement).forEach(x=>x.classList.toggle('on',x===b));const n=$$('.sd-seg',m).filter(g=>$('.on',g)).length;save.disabled=n<total;save.textContent=n<total?'Mark every point ('+n+'/'+total+')':'Save my marks'}))})();
const brief=$('#brief .sd-go');if(brief)brief.addEventListener('click',()=>location.hash='drill');
`;

const p = '/sd/practice/url-shortener';
const fulfil = (r) => (/\/api\/sd\/attempts?$/.test(new URL(r.url()).pathname) ? { id: 1 } : null);
await build({
    file: 'restyle-reading.html',
    title: 'Mockup: System design reading and drill',
    screens: [
        { id: 'learn', label: 'Reading', path: '/sd/learn/consistent-hashing', sample: 'the Consistent hashing page', decorate: decorateLearn },
        { id: 'brief', label: 'Drill: brief', path: p, sample: 'the URL shortener drill', decorate: decorateBrief },
        { id: 'drill', label: 'Drill: step 4', path: p, prepare: drillSettled, decorate: decorateDrill },
        { id: 'compare', label: 'Drill: compare', path: p, prepare: compare, decorate: decorateCompare, fulfil },
    ],
    skin,
    js,
});
