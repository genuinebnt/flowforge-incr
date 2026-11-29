// The DSA problem page /d/{slug}: statement, hints and attempt history, made from the live page. Tags are not touched.
import { build, BLOG } from './restyle-lib.mjs';

function decorate() {
    const q = (s, r = document) => r.querySelector(s);
    const main = q('#root main');
    main.classList.add('rs', 'rs-dp');
    const secs = [...main.querySelectorAll('.pp-sec')];
    secs.forEach((s) => { s.dataset.key = (s.querySelector('h3 span')?.textContent || s.querySelector('h3')?.textContent || '').trim().toLowerCase(); });
    // the first tile repeats the difficulty tag under the title, so it shows the time instead (the tag is untouched)
    const tile = q('.ly-tiles .ly-tl');
    tile.classList.add('rs-time');
    tile.prepend($el('span', 'rs-tlab', 'Suggested time'));
    q('.d-hints').querySelectorAll('.d-hint').forEach((h, i) => h.prepend($el('i', 'rs-step', String(i + 1))));
    const hints = secs.find((s) => /hints/.test(s.dataset.key));
    const attempts = $el('section', 'pp-sec rs-attempts', `<h3><span>YOUR ATTEMPTS</span><em><i class="rs-tag">proposed placement</i></em></h3>
<div data-empty><p><b>No attempts logged.</b> Solve it on LeetCode, then log it with the four buttons (keys 1 to 4). Each log would appear here, newest first.</p></div>
<ol data-sample hidden>
<li class="ok"><b>On my own</b><span>sample · 12 Nov</span><small>14 min · next review in 2 weeks</small></li>
<li class="half"><b>With help</b><span>sample · 5 Nov</span><small>31 min · read hint 2</small></li>
<li class="no"><b>Attempted</b><span>sample · 2 Nov</span><small>40 min · off by one on the pair check</small></li></ol>
<button type="button" data-hist>Preview with sample attempts</button>`, { 'data-key': 'attempts' });
    hints.after(attempts);
    const rail = q('.pp-rail');
    const ft = q('.ft', rail);
    if (ft) ft.before($el('div', 'rs-ftrow', '<span>Focus</span><b>25:00</b><button type="button" data-ft aria-expanded="false">Open the timer</button>'));
    q('.pp-subnav').after($el('p', 'rs-tabnote', 'Proposed: each tab shows only its own part; Problem keeps hints and attempts with the statement.'));
    q('.pp-subnav').append($el('button', 'rs-all', 'All on one page', { type: 'button', 'aria-pressed': 'false' }));
}

const skin = BLOG + `
.rs-dp .ly-lay{grid-template-columns:248px minmax(0,1fr) 316px!important}
.rs-dp .rs-time em,.rs-dp .rs-time strong{display:none}.rs-dp .rs-time small{font:700 26px/1.3 var(--mono);color:var(--fg)}.rs-tlab{font:600 11px var(--mono);letter-spacing:.14em;text-transform:uppercase;color:var(--dim)}
.rs-dp .pp-main{display:grid;gap:14px;grid-template-columns:minmax(0,1fr)}.rs-dp .pp-main>*{margin:0}
.rs-dp .pp-subnav{gap:4px;padding:5px;border:0;border-radius:14px;background:var(--panel);flex-wrap:wrap}.rs-dp .pp-subnav button{border-radius:10px}
.rs-all{padding:7px 11px;font:600 12px var(--mono);color:var(--dim)}.rs-all[aria-pressed=true]{background:var(--inset);color:var(--fg)}
.rs-tabnote{font:500 12px/1.5 var(--mono);color:var(--warn);padding:0 4px}
.rs-dp .pp-sec{padding:28px 32px;border-radius:18px;border-color:var(--line2)}
.rs-dp .pp-sec *{max-width:none}
.rs-dp .pp-sec[hidden]{display:none!important}
.rs-dp .pp-sec h3{margin-bottom:18px}
.rs-dp .d-statement{font-size:16.5px;line-height:1.75}.rs-dp .d-statement>p{margin:0 0 14px}
.rs-dp .d-statement .pp-ex{margin:12px 0;padding:16px 20px;border:0;border-radius:14px;background:var(--bg)}.rs-dp .d-statement .pp-ex p{margin:4px 0}
.rs-dp .d-hints{display:grid;gap:10px}
.rs-dp .d-hint{display:grid;grid-template-columns:34px auto minmax(0,1fr);gap:14px;align-items:center;padding:14px 16px;border:0;border-radius:14px;background:var(--bg);text-align:left;height:auto!important;min-height:60px}
.rs-dp .d-hint>span:not(.rs-hinttext){grid-column:3;justify-self:end;text-align:right}
.rs-step{display:grid;place-items:center;width:32px;height:32px;border-radius:10px;background:var(--vio-bg);color:var(--vio);font:700 14px var(--mono);font-style:normal}
.rs-dp .d-hint>.rs-hinttext{grid-column:2/-1;text-align:left;line-height:1.6;color:var(--mut)}
.rs-attempts p{margin:0;line-height:1.65;color:var(--mut)}.rs-attempts ol{list-style:none;margin:0;padding:0;display:grid;gap:8px}
.rs-attempts li{display:grid;grid-template-columns:12px 130px minmax(0,1fr) auto;gap:6px 14px;align-items:center;padding:13px 16px;border-radius:14px;background:var(--bg);--c:var(--grn)}.rs-attempts li::before{content:"";width:11px;height:11px;border-radius:50%;background:var(--c)}.rs-attempts li.half{--c:var(--warn)}.rs-attempts li.no{--c:var(--bad)}
.rs-attempts li span{font:600 12px var(--mono);color:var(--warn)}.rs-attempts li small{font:500 12px var(--mono);color:var(--dim)}
.rs-attempts [data-hist]{margin-top:14px;padding:7px 13px;border:1px dashed var(--line);border-radius:9px;font:600 12px var(--mono);color:var(--mut)}
.rs-attempts [data-empty][hidden],.rs-attempts ol[hidden]{display:none}
.rs-dp .pp-card{border-radius:16px;border-color:var(--line2)}
.rs-dp .pp-rel{display:grid;gap:4px}.rs-dp .pp-rel a{border:0}
.rs-ftrow{display:flex;gap:10px;align-items:center;padding:12px 16px;border-radius:16px;background:var(--panel);border:1px solid var(--line2);font:600 12px var(--mono);color:var(--mut)}.rs-ftrow b{font-size:15px;color:var(--fg)}.rs-ftrow button{margin-left:auto;color:var(--acc);font:600 12px var(--mono)}
.rs-dp .pp-rail .ft{display:none}.rs-dp .pp-rail.rs-ftopen .ft{display:block}
@media (max-width:1250px){.rs-dp .ly-lay{grid-template-columns:230px minmax(0,1fr)!important}.rs-dp .ly-rp{grid-column:2}}
@media (max-width:900px){.rs-dp .ly-lay{grid-template-columns:minmax(0,1fr)!important}.rs-dp .ly-rp{grid-column:1}}
@media (max-width:700px){.rs-dp .pp-sec{padding:20px 16px}.rs-dp .d-hint{grid-template-columns:32px minmax(0,1fr)}.rs-dp .d-hint>span:not(.rs-hinttext){grid-column:2;justify-self:start;text-align:left}.rs-attempts li{grid-template-columns:12px minmax(0,1fr)}.rs-attempts li>*:not(b){grid-column:2}}
`;

const js = `
addEventListener('click',e=>{const b=e.target.closest('.ly-pbar button');if(b)b.closest('main').querySelector('.ly-lay').classList.add('open');if(e.target.closest('.ly-scrim'))e.target.closest('.ly-lay').classList.remove('open')});
(()=>{const m=$('#problem main');const secs=$$('.pp-sec',m),tabs=$$('.pp-subnav button:not(.rs-all):not(.pp-read)',m),all=$('.rs-all',m);
const keys={Problem:[/^problem/,/hints/,/attempts/],Hints:[/hints/],Idea:[/idea/],Approaches:[/approach/],'My solutions':[/my solution/,/attempts/],Tips:[/tips/,/pitfall/]};
function pick(name){all.setAttribute('aria-pressed',name==='*');tabs.forEach(t=>t.classList.toggle('on',t.textContent.trim()===name));const k=keys[name];secs.forEach(s=>s.hidden=name!=='*'&&!(k||[]).some(r=>r.test(s.dataset.key)))}
tabs.forEach(t=>t.addEventListener('click',()=>pick(t.textContent.trim())));all.onclick=()=>pick('*');const rm=$('.pp-read',m);if(rm)rm.addEventListener('click',()=>pick('*'));pick('Problem');
const h=$('[data-hist]',m);h.onclick=()=>{const s=$('ol[data-sample]',m),e=$('[data-empty]',m);const on=s.hidden;s.hidden=!on;e.hidden=on;h.textContent=on?'Back to the real state (no attempts)':'Preview with sample attempts'};
$$('.d-hint',m).forEach((d,i,list)=>d.addEventListener('click',()=>{if($('.rs-hinttext',d)||(i&&!$('.rs-hinttext',list[i-1])))return;const t=document.createElement('span');t.className='rs-hinttext';t.textContent='The text of hint '+(i+1)+' opens here. The mockup leaves it out.';d.append(t)}));
const ft=$('[data-ft]',m);if(ft)ft.onclick=()=>{const on=$('.pp-rail',m).classList.toggle('rs-ftopen');ft.setAttribute('aria-expanded',on);ft.textContent=on?'Close the timer':'Open the timer'};
$$('.pp-ltabs button',m).forEach(b=>b.addEventListener('click',()=>$$('.pp-ltabs button',m).forEach(x=>x.classList.toggle('on',x===b))));
})();`;

await build({
    file: 'restyle-dsa-problem.html',
    title: 'Mockup: DSA problem page',
    screens: [{ id: 'problem', label: 'Problem page', path: '/d/two-sum', sample: 'the Two Sum problem page', decorate }],
    skin,
    js,
});
