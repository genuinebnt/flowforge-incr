// DSA Graph, a pattern's Practice tab and the Mock interview setup, made from the live pages.
// Run with: node --experimental-strip-types restyle-dsa-tools.mjs   (it imports the app's own graph model, read-only)
import { build, BLOG, BASE } from './restyle-lib.mjs';
import { buildGraph, rng } from '/Users/genuinebasilnt/projects/learn-rust/web/src/graph.ts';

/* ---------------- graph: the app's model, a clustered layout computed here ---------------- */
const o = await (await fetch(BASE + '/api/dsa')).json();
const scope = o.problems.filter((p) => !(o.settings.goal.free_only && p.premium) && p.lists.includes(o.settings.goal.list));
const g = buildGraph(o, scope);
const rand = rng(11);
const pats = g.nodes.filter((n) => n.kind === 'pat');
pats.forEach((n, i) => { const a = (i / pats.length) * Math.PI * 2 - Math.PI / 2; n.x = Math.cos(a) * 560; n.y = Math.sin(a) * 345; });
const parent = new Map();
for (const [u, v, k] of g.edges) if (k === 'uses') parent.set(v, u);
for (const kind of ['tec', 'pro']) {
    const groups = new Map();
    g.nodes.filter((n) => n.kind === kind).forEach((n) => { const p = parent.get(n.id); if (!groups.has(p)) groups.set(p, []); groups.get(p).push(n); });
    for (const [pid, kids] of groups) {
        const c = g.nodes[pid];
        const out = Math.atan2(c.y, c.x);
        kids.forEach((n, i) => {
            // children fan outwards, away from the middle where the companies sit
            const spread = Math.min(Math.PI * 1.35, kids.length * (kind === 'tec' ? 0.5 : 0.62));
            const a = out + (kids.length === 1 ? 0 : (i / (kids.length - 1) - 0.5) * spread);
            const r = (kind === 'tec' ? 62 : 26) + (i % 2) * (kind === 'tec' ? 26 : 10) + rand() * 5;
            n.x = c.x + Math.cos(a) * r;
            n.y = c.y + Math.sin(a) * r;
        });
    }
}
g.nodes.filter((n) => n.kind === 'co').forEach((n, i, all) => { const a = (i / all.length) * Math.PI * 2; n.x = Math.cos(a) * 190; n.y = Math.sin(a) * 115; });
for (let it = 0; it < 160; it++) {
    for (let i = 0; i < g.nodes.length; i++) for (let j = i + 1; j < g.nodes.length; j++) {
        const a = g.nodes[i], b = g.nodes[j], dx = b.x - a.x, dy = b.y - a.y, d = Math.hypot(dx, dy) || 0.01, min = a.r + b.r + 5;
        if (d < min) { const push = (min - d) / d / 2; if (a.kind !== 'pat') { a.x -= dx * push; a.y -= dy * push; } if (b.kind !== 'pat') { b.x += dx * push; b.y += dy * push; } }
    }
}
const graphData = {
    nodes: g.nodes.map((n) => [Math.round(n.x * 10) / 10, Math.round(n.y * 10) / 10, n.kind, n.label, n.pat, n.r, n.state || '', n.slug || '']),
    edges: g.edges,
    patterns: o.patterns.map((p) => p.name),
};
console.log('graph model', g.nodes.length, 'nodes', g.edges.length, 'links');

async function graphPrepare(page, select) {
    const x = { modes: {} };
    await page.waitForSelector('.gr-wrap canvas');
    if (select) { await page.locator('.ly-lp .ly-it').first().click(); await page.waitForTimeout(500); x.selectedLabel = (await page.locator('.gr-insp h3').innerText()).trim(); }
    // the other modes' panels, copied by switching to them (a client-side switch)
    for (const [key, k] of [['s', 'like'], ['p', 'path'], ['l', 'start']]) {
        await page.keyboard.press(key);
        await page.waitForTimeout(500);
        x.modes[k] = await page.evaluate(() => [...document.querySelector('.ly-lp').children].filter((c) => !c.classList.contains('gr-modes')).map((c) => c.outerHTML).join(''));
    }
    await page.getByRole('radio', { name: 'My progress' }).click();
    await page.waitForTimeout(400);
    x.stateKey = await page.evaluate(() => { const l = document.querySelector('.gr-legend'); const out = []; for (const c of l.children) { if (c.textContent.trim() === 'Patterns') break; out.push(c.outerHTML); } return out.join(''); });
    await page.getByRole('radio', { name: 'Pattern' }).click();
    await page.waitForTimeout(1200);
    await page.mouse.move(0, 0);
    return x;
}

function graphDecorate({ extra: x, sel }) {
    const q = (s, r = document) => r.querySelector(s);
    const main = q('#root main');
    main.classList.add('rs', 'rs-graph');
    const wrap = q('.gr-wrap');
    wrap.querySelector('canvas').setAttribute('hidden', '');
    wrap.prepend($el('div', 'rs-svgbox', '<svg class="rs-gsvg" role="img" aria-label="The DSA graph (mockup drawing)"></svg>'));
    q('.gr-legend').prepend($el('div', 'rs-statekey', x.stateKey, { hidden: '' }));
    q('.gr-keys').before($el('p', 'rs-note rs-gnote', '<b>Mockup drawing, proposed declutter.</b> Pattern and company names only at first; technique names from 1.6× zoom, problem names from 2.8×, and around whatever you hover or select. The layout is computed by this mockup, not by the app\'s live force engine, so dragging a node, the settling motion, the "All" scope, "Looks like" results for newly clicked nodes and Export are not shown.'));
    for (const k of ['like', 'path', 'start']) q('.ly-lp').append($el('div', 'rs-mode', x.modes[k], { 'data-mode': k, hidden: '' }));
    q('.ly-rp').prepend($el('section', 'ly-pn rs-insp', '<h5 class="ly-pnh"><span>Selected in the mockup</span></h5><div data-insp></div>', { hidden: '' }));
    main.dataset.sel = sel ? '1' : '';
    main.dataset.sellabel = x.selectedLabel || '';
}

/* ---------------- practice: compact rows, foldable technique groups, filters in reach ---------------- */
async function practiceDecorate() {
    const q = (s, r = document) => r.querySelector(s);
    const main = q('#root main');
    main.classList.add('rs-practice');
    const rowSig = () => [...document.querySelectorAll('.d-prow')].map((r) => r.outerHTML.replace(/ data-orig=""/g, '')).join('\n');
    const rowsBefore = rowSig();
    const techs = [...document.querySelectorAll('.d-tech')];
    window.__pxBefore = document.documentElement.scrollHeight;
    techs.forEach((t, i) => {
        t.id = 'rs-t' + i;
        const n = t.querySelectorAll('.d-prow').length;
        q('.d-th', t).prepend($el('button', 'rs-fold', '', { type: 'button', 'aria-expanded': String(i === 0), 'aria-label': 'Fold or open ' + q('h2', t).textContent }));
        q('.d-th', t).append($el('span', 'rs-showing', `${n} problem${n === 1 ? '' : 's'}`));
        if (i) t.classList.add('rs-shut');
    });
    techs[0].before($el('div', 'rs-groupbar', `<select aria-label="Jump to a technique">${techs.map((t, i) => `<option value="rs-t${i}">${$esc(q('h2', t).textContent)}</option>`).join('')}</select><span class="rs-diffs">${['Easy', 'Medium', 'Hard'].map((d) => `<button type="button" data-diff="${d}" aria-pressed="false">${d}</button>`).join('')}</span><span class="rs-count" data-count>${techs.length} techniques</span><button type="button" data-all="open">Open all</button><button type="button" data-all="shut">Fold all</button><i class="rs-tag">proposed</i>`));
    if (rowsBefore !== rowSig()) throw new Error('a problem row changed');
    document.documentElement.dataset.rows = String(document.querySelectorAll('.d-prow').length);
}

/* ---------------- mock interview: presets and start first, the settings folded ---------------- */
async function mockPrepare(page) {
    await page.waitForSelector('.mi-presets');
    const x = { tabs: {} };
    const tabs = page.locator('.mi-tabs button');
    for (const [i, k] of [[1, 'topics'], [2, 'companies'], [3, 'clock']]) {
        await tabs.nth(i).click();
        await page.waitForTimeout(500);
        x.tabs[k] = await page.evaluate(() => { const cp = document.querySelector('.ly-cp'); return [...cp.children].filter((c) => !c.classList.contains('mi-tabs')).map((c) => c.outerHTML).join(''); });
    }
    await tabs.nth(0).click();
    await page.waitForTimeout(600);
    return x;
}

function mockDecorate({ extra: x }) {
    const q = (s, r = document) => r.querySelector(s);
    const main = q('#root main');
    main.classList.add('rs', 'rs-mock');
    const presets = q('.mi-presets');
    const presetBox = presets.closest('section');
    const railCard = q('.ly-rp').firstElementChild;
    const go = [...railCard.querySelectorAll('button')].find((b) => /Draw and start/i.test(b.textContent));
    const lay = q('.ly-lay');
    const start = $el('section', 'rs-start', '<div class="rs-s1"><p class="rs-kick">1 · Pick a preset</p><div data-presets></div></div><div class="rs-s2"><p class="rs-kick">2 · Start</p><div data-go></div><p class="rs-sum" data-sum></p></div>');
    lay.before(start);
    // the original presets panel and the original start button move up; nothing is copied or removed
    q('[data-presets]', start).append(presetBox);
    q('[data-go]', start).append(go);
    const big = [...railCard.querySelectorAll('*')].find((e) => /problems\s*·\s*\d+ min/.test(e.textContent) && e.textContent.length < 40);
    q('[data-sum]', start).textContent = 'The round below: ' + (big ? big.textContent.replace(/^(\d+)\s*/, '$1 ').trim() : 'as set below') + '.';
    lay.before($el('button', 'rs-more', '<b>3 · Change the round</b><span>pool, topics, companies, clock and each slot</span><em data-label>Open</em><i class="rs-tag">proposed: starts folded</i>', { type: 'button', 'aria-expanded': 'false' }));
    lay.classList.add('rs-settings', 'rs-folded');
    for (const k of ['topics', 'companies', 'clock']) q('.ly-cp').append($el('div', 'rs-mtab', x.tabs[k], { 'data-mtab': k, hidden: '' }));
    const rounds = [...q('.ly-lp').querySelectorAll('section')].find((s) => /Your rounds/i.test(s.textContent));
    if (rounds) { const after = $el('div', 'rs-rounds'); lay.after(after); after.append(rounds); }
}

const skin = BLOG + `
.rs-note{margin:10px 0;padding:10px 14px;border-radius:10px;background:var(--warn-bg);color:var(--warn);font:500 12px/1.6 var(--mono)}
/* ---------- graph ---------- */
.rs-graph .ly-lay{grid-template-columns:262px minmax(0,1fr) 262px!important}
.rs-graph .gr-wrap{position:relative;height:calc(100vh - 370px);min-height:560px;border-radius:18px;overflow:hidden;display:grid;grid-template-columns:230px minmax(0,1fr);grid-template-rows:minmax(0,1fr)}
.rs-graph .gr-wrap>canvas{display:none}
.rs-graph .gr-legend{position:relative;grid-column:1;grid-row:1;inset:auto;width:auto;max-height:none;height:auto;min-height:0;overflow:auto;margin:10px;border:0;background:var(--inset);border-radius:12px;padding:10px}
.rs-svgbox{grid-column:2;grid-row:1;min-width:0;min-height:0;position:relative}.rs-gsvg{position:absolute;inset:0;width:100%;height:100%;cursor:grab;touch-action:none;user-select:none}
.rs-gsvg text{font-family:Inter,system-ui,sans-serif;paint-order:stroke;stroke:var(--bg);stroke-width:3.5px;stroke-linejoin:round;fill:var(--fg);pointer-events:none}.rs-gsvg [data-n]{cursor:pointer}
.rs-statekey{display:grid;gap:inherit}.rs-statekey[hidden]{display:none}
.rs-graph .gr-stat{right:12px;top:12px}.rs-graph .gr-ctl{left:calc(50% + 115px)}
.rs-graph .gr-li[aria-pressed=false]{opacity:.4}
.rs-gnote{margin:10px 0 4px}
.rs-insp ul{list-style:none;margin:8px 0 0;padding:0;display:grid;gap:3px}.rs-insp li button{display:flex;justify-content:space-between;gap:8px;width:100%;padding:6px 9px;border-radius:8px;background:var(--inset);text-align:left;font-size:12.5px}.rs-insp li small{color:var(--dim);font:500 11px var(--mono)}
.rs-insp a{display:inline-block;margin-top:10px}
.rs-mode{display:grid;gap:12px}.rs-mode[hidden]{display:none}
@media (max-width:1250px){.rs-graph .ly-lay{grid-template-columns:230px minmax(0,1fr)!important}.rs-graph .ly-rp{grid-column:2}}
@media (max-width:900px){.rs-graph .ly-lay{grid-template-columns:minmax(0,1fr)!important}.rs-graph .ly-rp{grid-column:1}}
@media (max-width:700px){.rs-graph .gr-wrap{grid-template-columns:minmax(0,1fr);grid-template-rows:440px 220px;height:auto;min-height:0}.rs-graph .gr-legend{grid-column:1;grid-row:2}.rs-svgbox{grid-column:1;grid-row:1}.rs-graph .gr-ctl{left:50%;bottom:232px}.rs-graph .gr-bar{flex-wrap:wrap}.rs-graph .gr-stat{display:none}}
/* ---------- practice: spacing and layout only; every element of a row stays as it is ---------- */
.rs-practice .d-tech{margin:0 0 6px}
.rs-practice .d-th{position:sticky;top:calc(var(--hdr-h,102px) + 50px);z-index:4;display:flex;align-items:center;gap:10px;padding:7px 10px;margin:0;border:0;border-radius:11px;background:var(--panel)}
.rs-practice .d-th h2{font-size:15.5px;margin:0}
.rs-fold{width:28px;height:28px;border-radius:8px;color:var(--mut);flex:none}.rs-fold::before{content:"▾";font-size:15px}.rs-fold[aria-expanded=false]::before{content:"▸"}.rs-fold:hover{background:var(--raise)}
.rs-showing{margin-left:auto;font:500 12px var(--mono);color:var(--dim)}
.rs-practice .rs-shut>.d-tfrom,.rs-practice .rs-shut>.d-plist{display:none}
.rs-practice .d-tfrom{margin:6px 4px}
.rs-practice .d-plist{display:grid;gap:4px}
.rs-practice .d-prow{display:grid;grid-template-columns:30px minmax(0,1fr) auto;gap:0 12px;align-items:center;padding:8px 12px;margin:0;border-radius:10px;min-height:0}
.rs-practice .d-prow>*{margin:0}
.rs-practice .d-prow .d-pbody{display:flex;flex-direction:row;flex-wrap:wrap;justify-content:flex-start;align-items:center;gap:3px 12px;min-width:0;text-align:left}
.rs-practice .d-prow .d-pbody>*{margin:0}
.rs-practice .d-prow .d-ph,.rs-practice .d-prow .d-pbody>.d-ins{flex:0 0 100%;min-width:0;justify-content:flex-start!important;text-align:left!important}
.rs-practice .d-prow .d-pmeta,.rs-practice .d-prow .d-cos{justify-content:flex-start!important}
@media (min-width:901px){.rs-diffs{display:none}}
.rs-practice .d-prow .d-ptitle{font-size:14.5px}
.rs-practice .d-prow .d-ins{justify-content:flex-start;text-align:left;padding:0;min-height:0;height:auto;font-size:12px;line-height:1.5}
.rs-practice .d-prow .d-pmeta,.rs-practice .d-prow .d-cos{flex:0 1 auto;gap:4px 8px;line-height:1.4}
.rs-practice .d-prow .d-co{padding-block:1px}
.rs-practice .d-prow .d-acts button{width:30px;height:28px}
.rs-groupbar{position:sticky;top:calc(var(--hdr-h,102px) + 2px);z-index:5;display:flex;flex-wrap:wrap;gap:8px;align-items:center;padding:7px 10px;margin:0 0 8px;border-radius:12px;background:var(--bg)}
.rs-groupbar select{height:30px;max-width:240px;padding:0 8px;border:0;border-radius:8px;background:var(--panel);color:var(--fg);font:600 12px var(--mono)}
.rs-groupbar button{height:30px;padding:0 11px;border-radius:8px;background:var(--panel);font:600 12px var(--mono);color:var(--mut)}.rs-groupbar button[aria-pressed=true]{color:var(--fg);box-shadow:inset 0 0 0 1px var(--acc)}
.rs-count{margin-left:auto;font:500 12px var(--mono);color:var(--dim)}
.rs-practice .ly-lp{position:sticky;top:calc(var(--hdr-h,102px) + 12px);align-self:start}
.rs-practice .rs-hide{display:none!important}
@media (max-width:900px){.rs-practice .ly-lp{position:fixed;top:0}.rs-practice .d-th{position:static}}
@media (max-width:700px){.rs-practice .d-prow{grid-template-columns:24px minmax(0,1fr)}.rs-practice .d-prow .d-pside{grid-column:2;justify-self:start;margin-top:6px}.rs-groupbar{position:static}.rs-showing{display:none}}
/* ---------- mock interview ---------- */
.rs-start{display:grid;grid-template-columns:minmax(0,2fr) minmax(0,1fr);gap:20px;margin-bottom:14px;padding:24px 28px;border-radius:20px;border:1px solid color-mix(in oklab,var(--acc) 40%,var(--line2));background:radial-gradient(120% 120% at 100% 0%,color-mix(in oklab,var(--acc) 18%,transparent),transparent 62%),var(--panel)}
.rs-kick{margin:0 0 10px;font:600 12px var(--mono);letter-spacing:.12em;text-transform:uppercase;color:var(--acc)}
.rs-start .ly-pn{padding:0;border:0;background:none}.rs-start .ly-pnh{display:none}
.rs-start .mi-presets{display:grid;grid-template-columns:repeat(auto-fit,minmax(170px,1fr));gap:10px}.rs-start .mi-pc{padding:18px;border-radius:14px;background:var(--inset);text-align:left}.rs-start .mi-pc b{font-size:18px}.rs-start .mi-pc.rs-sel{box-shadow:inset 0 0 0 2px var(--acc)}
.rs-s2{display:flex;flex-direction:column}.rs-s2 [data-go] button{width:100%;height:76px;border-radius:14px;background:var(--acc);color:var(--on-acc);font-size:18px;font-weight:700;border:0}
.rs-sum{margin:10px 2px 0;color:var(--mut);font-size:13.5px}
.rs-more{display:flex;flex-wrap:wrap;gap:6px 16px;align-items:center;width:100%;padding:16px 22px;margin-bottom:14px;border-radius:14px;background:var(--panel);border:1px solid var(--line2);text-align:left}.rs-more b{font-size:16px}.rs-more span{color:var(--mut);font-size:13.5px}.rs-more em{margin-left:auto;font:600 12px var(--mono);font-style:normal;color:var(--acc)}.rs-more i{font-style:normal}
.rs-mock .rs-settings.rs-folded{display:none!important}
.rs-mock .mk-sec{border-radius:16px}
.rs-mtab[hidden]{display:none}
.rs-rounds{margin-top:14px}.rs-rounds .ly-pn{border-radius:16px}
@media (max-width:900px){.rs-start{grid-template-columns:minmax(0,1fr);padding:18px 16px}}
`;

const js = `
addEventListener('click',e=>{const b=e.target.closest('.ly-pbar button');if(b)b.closest('main').querySelector('.ly-lay').classList.add('open');if(e.target.closest('.ly-scrim'))e.target.closest('.ly-lay').classList.remove('open')});
/* practice */
(()=>{const m=$('#practice main');if(!m)return;const techs=$$('.d-tech',m);const set=(t,open)=>{t.classList.toggle('rs-shut',!open);$('.rs-fold',t).setAttribute('aria-expanded',open)};
techs.forEach(t=>{$('.d-th',t).addEventListener('click',e=>{if(!e.target.closest('a,select'))set(t,t.classList.contains('rs-shut'))})});
$$('[data-all]',m).forEach(b=>b.onclick=()=>techs.forEach(t=>set(t,b.dataset.all==='open')));
$('.rs-groupbar select',m).onchange=e=>{const t=document.getElementById(e.target.value);set(t,true);t.scrollIntoView({block:'start'});scrollBy(0,-150)};
const chips=$$('.fchip',m),mine=$$('[data-diff]',m),picked=new Set();
function apply(){chips.forEach(c=>{c.classList.toggle('on',picked.has(c.textContent.trim()));c.setAttribute('aria-pressed',picked.has(c.textContent.trim()))});mine.forEach(b=>b.setAttribute('aria-pressed',picked.has(b.dataset.diff)));let shown=0,groups=0;techs.forEach(t=>{let n=0;$$('.d-prow',t).forEach(r=>{const ok=!picked.size||picked.has($('.d-bdg.lv',r).textContent.trim());r.classList.toggle('rs-hide',!ok);if(ok)n++});$('.rs-showing',t).textContent=n+(n===1?' problem':' problems');t.classList.toggle('rs-hide',!n);shown+=n;if(n)groups++});$('[data-count]',m).textContent=picked.size?shown+' problems in '+groups+' techniques':techs.length+' techniques'}
const flip=v=>{picked.has(v)?picked.delete(v):picked.add(v);apply()};chips.forEach(c=>c.onclick=()=>flip(c.textContent.trim()));mine.forEach(b=>b.onclick=()=>flip(b.dataset.diff));
$$('.ps-fseg button',m).forEach(b=>b.onclick=()=>$$('.ps-fseg button',m).forEach(x=>x.classList.toggle('on',x===b)));
$$('.d-ins-hide',m).forEach(b=>b.onclick=()=>{b.textContent='The key idea shows here (left out of the mockup)'})})();
/* mock interview */
(()=>{const m=$('#mock main');if(!m)return;const more=$('.rs-more',m),lay=$('.rs-settings',m);more.onclick=()=>{const open=!lay.classList.toggle('rs-folded');more.setAttribute('aria-expanded',open);$('[data-label]',more).textContent=open?'Fold':'Open'};
const tabs=$$('.mi-tabs button',m),keys=['pool','topics','companies','clock'],cp=$('.ly-cp',m);tabs.forEach((b,i)=>b.onclick=()=>{tabs.forEach(x=>x.classList.toggle('on',x===b));[...cp.children].forEach(c=>{if(c.classList.contains('mi-tabs'))return;const k=c.dataset.mtab||'pool';c.hidden=k!==keys[i];c.style.display=c.hidden?'none':''})});
const pc=$$('.mi-pc',m);pc.forEach(b=>b.onclick=()=>{pc.forEach(x=>x.classList.toggle('rs-sel',x===b));$('[data-sum]',m).textContent=$('b',b).textContent+': '+$('small',b).textContent+'. (In the mockup the settings below do not change.)'})})();
/* graph */
const G=${JSON.stringify(graphData)};
function graph(id){const m=$('#'+id+' main');if(!m)return;const svg=$('.rs-gsvg',m);const N=G.nodes.map((n,i)=>({i,x:n[0],y:n[1],kind:n[2],label:n[3],pat:n[4],r:n[5],state:n[6],slug:n[7]}));const E=G.edges;const adj=N.map(()=>new Set());E.forEach(([a,b])=>{adj[a].add(b);adj[b].add(a)});
const HUES=[150,250,40,300,200,20,120,330,80,270,180,0,100,220,60,310,160,350];const col=n=>n.kind==='co'?'var(--fg)':'oklch(0.70 0.12 '+HUES[n.pat%HUES.length]+')';
const KIND={pat:'pattern',tec:'technique',pro:'problem',co:'company'};
let k=1,tx=0,ty=0,sel=null,hover=null,query='',colour='pattern',path=null,pick=null;const hiddenP=new Set(),hiddenE=new Set();let W=800,H=600,base=1;
if(m.dataset.sel){sel=N.find(n=>n.label===m.dataset.sellabel)?.i??null}
const initial=sel;
const on=n=>n.pat<0||!hiddenP.has(n.pat);
const fill=n=>colour==='state'?(n.kind==='co'?'var(--fg)':'var(--dim)'):col(n);
function fit(){const r=svg.getBoundingClientRect();if(!r.width)return;W=r.width;H=r.height;const xs=N.map(n=>n.x),ys=N.map(n=>n.y);const w=Math.max(...xs)-Math.min(...xs),h=Math.max(...ys)-Math.min(...ys);base=Math.min((W-150)/w,(H-70)/h);k=1;tx=W/2-(Math.max(...xs)+Math.min(...xs))/2*base;ty=H/2-(Math.max(...ys)+Math.min(...ys))/2*base;if(initial!==null&&sel===initial){k=3.4;tx=W/2-N[sel].x*base*k;ty=H/2-N[sel].y*base*k}draw()}
function draw(){const S=base*k;const P=N.map(n=>[n.x*S+tx,n.y*S+ty]);const focus=new Set();if(sel!==null){focus.add(sel);adj[sel].forEach(x=>focus.add(x))}if(path)path.forEach(x=>focus.add(x));
const hv=new Set();if(hover!==null){hv.add(hover);adj[hover].forEach(x=>hv.add(x))}
const dimming=focus.size>0;const sc=Math.max(.55,Math.min(1.7,Math.sqrt(k)*Math.min(1,base*1.15)));let out='';
for(const [a,b,t] of E){if(hiddenE.has(t)||!on(N[a])||!on(N[b]))continue;const hot=(sel!==null&&(a===sel||b===sel))||(hover!==null&&(a===hover||b===hover))||(path&&path.includes(a)&&path.includes(b)&&Math.abs(path.indexOf(a)-path.indexOf(b))===1);const op=hot?.9:dimming?.04:t==='asks'?.07:t==='tag'?.12:.28;out+='<line x1="'+P[a][0].toFixed(1)+'" y1="'+P[a][1].toFixed(1)+'" x2="'+P[b][0].toFixed(1)+'" y2="'+P[b][1].toFixed(1)+'" stroke="'+(hot?'var(--acc)':'var(--mut)')+'" stroke-opacity="'+op+'" stroke-width="'+(hot?1.8:1)+'"'+(t==='tag'?' stroke-dasharray="3 3"':'')+'/>'}
for(const n of N){if(!on(n))continue;const [x,y]=P[n.i];const r=n.r*.62*sc;const op=dimming&&!focus.has(n.i)&&!hv.has(n.i)?.18:query&&!n.label.toLowerCase().includes(query)?.18:1;const a=' data-n="'+n.i+'" fill="'+fill(n)+'" opacity="'+op+'"'+(n.i===sel?' stroke="var(--fg)" stroke-width="2.5"':'');
if(n.kind==='tec')out+='<rect x="'+(x-r*.8)+'" y="'+(y-r*.8)+'" width="'+r*1.6+'" height="'+r*1.6+'" transform="rotate(45 '+x+' '+y+')"'+a+'/>';else if(n.kind==='co')out+='<path d="M'+x+' '+(y-r)+'L'+(x+r)+' '+(y+r*.75)+'H'+(x-r)+'Z"'+a+'/>';else out+='<circle cx="'+x+'" cy="'+y+'" r="'+r+'"'+a+'/>'}
// labels: only what the zoom, the pointer, the selection or the search asks for, and never on one another
const want=[];for(const n of N){if(!on(n))continue;let p=0;if(n.i===sel||n.i===hover)p=100;else if(path&&path.includes(n.i))p=90;else if(query&&n.label.toLowerCase().includes(query))p=80;else if(sel!==null&&adj[sel].has(n.i))p=n.kind==='pro'?55:70;else if(hover!==null&&adj[hover].has(n.i))p=50;else if(!dimming&&!query){if(n.kind==='pat')p=40;else if(n.kind==='co')p=30;else if(n.kind==='tec'&&k>=1.6)p=20;else if(n.kind==='pro'&&k>=2.8)p=10}else if(n.kind==='pat')p=5;if(p)want.push([p,n])}
want.sort((a,b)=>b[0]-a[0]||adj[b[1].i].size-adj[a[1].i].size);const boxes=[];let shown=0;
const keep=N.filter(n=>n.kind==='pat'||n.kind==='co').map(n=>{const r=n.r*.62*sc;return[P[n.i][0]-r,P[n.i][1]-r,r*2,r*2,n.i]});
for(const [p,n] of want){const [x,y]=P[n.i];const fs=n.kind==='pat'?13:n.kind==='co'?12:11.5;const text=n.label.length>34?n.label.slice(0,32)+'…':n.label;const w=text.length*fs*.58+6,h=fs+5,r=n.r*.62*sc;const outward=n.kind==='pat'&&Math.abs(n.x)>150?(n.x<0?[x-r-4-w/2,y]:[x+r+4+w/2,y]):null;
const spots=[outward,[x,y-r-h/2-1],[x,y+r+h/2+1],[x+r+4+w/2,y],[x-r-4-w/2,y],...(p>=50?[[x+r+w/2,y-h-4],[x+r+w/2,y+h+4],[x-r-w/2,y-h-4],[x-r-w/2,y+h+4],[x,y-r-h*1.9],[x,y+r+h*1.9]]:[])].filter(Boolean);for(const [cx,cy] of spots){const b=[cx-w/2,cy-h/2,w,h];if(b[0]<2||b[0]+w>W-2||b[1]<2||b[1]+h>H-2)continue;const hit=q=>b[0]<q[0]+q[2]&&b[0]+b[2]>q[0]&&b[1]<q[1]+q[3]&&b[1]+b[3]>q[1];if(boxes.some(hit)||keep.some(q=>q[4]!==n.i&&hit(q)))continue;boxes.push(b);shown++;out+='<text data-l="'+n.i+'" x="'+cx.toFixed(1)+'" y="'+(cy+fs*.35).toFixed(1)+'" text-anchor="middle" font-size="'+fs+'" font-weight="'+(n.kind==='pat'||n.i===sel?700:500)+'">'+text.replace(/&/g,'&amp;').replace(/</g,'&lt;')+'</text>';break}}
svg.innerHTML=out;svg.dataset.labels=shown;svg.dataset.zoom=k.toFixed(2)}
function inspect(){const mine=$('.rs-insp',m),orig=[...$('.ly-rp',m).children].filter(c=>c!==mine&&!c.classList.contains('ly-how'))[0];const same=sel===initial;mine.hidden=same||sel===null;orig.style.display=!same&&sel!==null?'none':'';if(same||sel===null)return;const n=N[sel],box=$('[data-insp]',mine);box.innerHTML='';const h=document.createElement('h3');h.className='gr-h';h.textContent=n.label;const p=document.createElement('p');p.textContent=KIND[n.kind]+(n.pat>=0?' · '+G.patterns[n.pat]:'')+' · '+adj[sel].size+' links';const ul=document.createElement('ul');[...adj[sel]].slice(0,8).forEach(j=>{const li=document.createElement('li'),b=document.createElement('button');b.type='button';const s=document.createElement('span');s.textContent=N[j].label;const t=document.createElement('small');t.textContent=KIND[N[j].kind];b.append(s,t);b.onclick=()=>choose(j);li.append(b);ul.append(li)});box.append(h,p,ul);if(n.slug){const a=document.createElement('a');a.href='/d/'+n.slug;a.textContent='Open the problem';box.append(a)}}
function bfs(a,b){const prev=new Map([[a,null]]),q=[a];while(q.length){const c=q.shift();if(c===b)break;for(const x of adj[c])if(!prev.has(x)){prev.set(x,c);q.push(x)}}if(!prev.has(b))return null;const out=[];for(let c=b;c!==null;c=prev.get(c))out.unshift(c);return out}
function choose(i){if(pick!==null&&i!==null){if(pick===-1){pick=i;sel=i}else if(i!==pick){path=bfs(pick,i);pick=null;sel=null;pathPanel()}}else{sel=i;if(i===null){path=null}}inspect();draw()}
function pathPanel(){const h=$('.rs-mode[data-mode=path] .gr-h',m);if(h&&path)h.textContent=N[path[0]].label+' → '+N[path[path.length-1]].label+' ('+(path.length-1)+' links)'}
// modes: the original three buttons and the keys L, S, P
const modeBtns=$$('.gr-modes button',m);const lp=$('.ly-lp',m);const originals=[...lp.children].filter(c=>!c.classList.contains('gr-modes')&&!c.classList.contains('rs-mode'));
function mode(i){const key=['start','like','path'][i];modeBtns.forEach((b,j)=>{b.classList.toggle('on',i===j);b.setAttribute('aria-selected',i===j)});originals.forEach(c=>c.style.display=key==='start'?'':'none');$$('.rs-mode',lp).forEach(c=>c.hidden=c.dataset.mode!==key||key==='start')}
modeBtns.forEach((b,i)=>b.onclick=()=>mode(i));
$$('.rs-mode[data-mode=path] button',m).forEach(b=>{if(/Pick two/.test(b.textContent))b.onclick=()=>{pick=-1;path=null;sel=null;b.textContent='Click two nodes in the graph';inspect();draw()}});
$$('.ly-lp .ly-it',m).forEach(b=>b.addEventListener('click',()=>{const t=$('h5',b)?.textContent.trim();const n=N.find(x=>x.kind==='tec'&&x.label===t);if(n)choose(n.i)}));
// legend: patterns and link kinds filter, as in the app
$$('.gr-legend button.gr-li',m).forEach(b=>b.addEventListener('click',()=>{const t=b.textContent.trim();const pi=G.patterns.indexOf(t);const set=pi>=0?hiddenP:hiddenE;const key=pi>=0?pi:/uses/.test(t)?'uses':/tags/.test(t)?'tag':'asks';set.has(key)?set.delete(key):set.add(key);b.setAttribute('aria-pressed',!set.has(key));draw()}));
const seg=$$('.gr-bar .ui-seg',m);$$('button',seg[1]).forEach((b,i)=>b.onclick=()=>{colour=i?'state':'pattern';$$('button',seg[1]).forEach(x=>{x.classList.toggle('on',x===b);x.setAttribute('aria-checked',x===b)});$('.rs-statekey',m).hidden=!i;draw()});
$('.gr-find input',m).addEventListener('input',e=>{query=e.target.value.trim().toLowerCase();draw()});
const zoom=(f,cx=W/2,cy=H/2)=>{const nk=Math.max(.5,Math.min(7,k*f));const r=nk/k;tx=cx-(cx-tx)*r;ty=cy-(cy-ty)*r;k=nk;draw()};
const ctl=$$('.gr-ctl button',m);ctl[0].onclick=()=>zoom(1.35);ctl[1].onclick=()=>zoom(1/1.35);ctl[2].onclick=fit;ctl[3].onclick=()=>{N.forEach(n=>{n.x+=(Math.random()-.5)*60;n.y+=(Math.random()-.5)*60});draw();setTimeout(()=>{N.forEach((n,i)=>{n.x=G.nodes[i][0];n.y=G.nodes[i][1]});draw()},450)};ctl[4].onclick=fit;
let drag=null,moved=false;svg.addEventListener('wheel',e=>{e.preventDefault();const r=svg.getBoundingClientRect();zoom(e.deltaY<0?1.15:1/1.15,e.clientX-r.left,e.clientY-r.top)},{passive:false});
svg.addEventListener('pointerdown',e=>{drag=[e.clientX,e.clientY,tx,ty,e.target.dataset.n];moved=false});
addEventListener('pointerup',()=>{if(drag&&!moved)choose(drag[4]===undefined?null:+drag[4]);drag=null});
svg.addEventListener('pointermove',e=>{if(drag){const dx=e.clientX-drag[0],dy=e.clientY-drag[1];if(Math.abs(dx)+Math.abs(dy)>4)moved=true;if(moved){tx=drag[2]+dx;ty=drag[3]+dy;draw()}return}const h=e.target.dataset.n===undefined?null:+e.target.dataset.n;if(h!==hover){hover=h;draw()}});
svg.addEventListener('pointerleave',()=>{if(hover!==null){hover=null;draw()}});
addEventListener('keydown',e=>{if(m.closest('.rs-screen').hidden||/INPUT|SELECT|TEXTAREA/.test(e.target.tagName)||e.metaKey||e.ctrlKey)return;const i={l:0,s:1,p:2}[e.key];if(i!==undefined)mode(i);if(e.key==='Escape'){sel=null;path=null;pick=null;inspect();draw()}});
new ResizeObserver(fit).observe(svg)}
graph('graph');graph('graph-selected');
`;

await build({
    file: 'restyle-dsa-tools.html',
    title: 'Mockup: DSA graph, practice and mock setup',
    screens: [
        { id: 'graph', label: 'Graph', path: '/dsa/graph', prepare: (p) => graphPrepare(p, false), decorate: graphDecorate, data: { sel: false } },
        { id: 'graph-selected', label: 'Graph: a node selected', path: '/dsa/graph', prepare: (p) => graphPrepare(p, true), decorate: graphDecorate, data: { sel: true } },
        { id: 'practice', label: 'Practice tab', path: '/dsa/practice/D1', sample: 'the Arrays & Hashing practice list (D1)', decorate: practiceDecorate, wait: 5000 },
        { id: 'mock', label: 'Mock setup', path: '/dsa/mock', prepare: mockPrepare, decorate: mockDecorate },
    ],
    skin,
    js,
});
