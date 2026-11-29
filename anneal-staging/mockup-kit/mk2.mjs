// A mockup of the Rust practice pages made from the running app: its real header and styles, the cookbook's layout classes,
// and the real tracks and problems. Nothing in the app is changed.
import { chromium } from '/Users/genuinebasilnt/projects/learn-rust/web/node_modules/@playwright/test/index.mjs';
import { writeFileSync } from 'node:fs';
const base='http://127.0.0.1:8800', OUT='/Users/genuinebasilnt/projects/learn-rust/docs/mockups/rust-practice-v2.html';
const get=async u=>(await fetch(base+u)).json();
const SECTIONS={L:['Rust language','var(--vio)','Ownership, borrowing, lifetimes, traits and generics.'],S:['Standard library','var(--acc)','Option and Result, text, collections.'],C:['Concurrency & async','var(--fn)','Threads, channels, atomics and async.'],Y:['Systems Rust','var(--grn)','Unsafe, FFI, protocols and engines.'],F:['Performance Rust','var(--warn)','Allocation, layout and CPU-level work.']};
const tracks=(await get('/api/tracks')).filter(t=>SECTIONS[t.section]);
const order='LSCYF'; tracks.sort((a,b)=>order.indexOf(a.section)-order.indexOf(b.section)||a.order-b.order||a.code.localeCompare(b.code));
for (const t of tracks) { t.full=await get('/api/tracks/'+t.slug);
  for (const p of t.full.problems.filter(p=>p.status==='ready')) { const d=await get('/api/problems/'+p.id); const para=String(d.statement||'').split(/\n\s*\n/)[0].replace(/\s+/g,' ').replace(/^[#>]+\s*/,'').replace(/\*\*/g,'').trim(); const first=para.match(/^.{20,}?[.!?](?=\s|$)/)?.[0]||para; p.dek=first.length>190?first.slice(0,190).replace(/\s+\S*$/,'')+'…':first; } }
const all=tracks.flatMap(t=>t.full.problems.filter(p=>p.status==='ready').map(p=>({...p,t})));
const modes=all.reduce((m,p)=>(m[p.mode]=(m[p.mode]||0)+1,m),{});
const b=await chromium.launch({channel:'chrome'}); const pg=await b.newPage({viewport:{width:1500,height:950},colorScheme:'dark'});
await pg.goto(base+'/rust'); await pg.waitForSelector('.hdr'); await pg.waitForTimeout(1500);
const header=await pg.evaluate(()=>document.querySelector('.hdr').outerHTML);
const grab=()=>pg.evaluate(()=>[...document.styleSheets].map(s=>{try{return [...s.cssRules].map(r=>r.cssText).join('\n')}catch{return ''}}).join('\n'));
let css=await grab(); await pg.goto(base+'/cookbook'); await pg.waitForSelector('.cb-intro'); await pg.waitForTimeout(800); const css2=await grab(); if(css2.length>css.length) css=css2;
await b.close();
const e=s=>String(s).replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/"/g,'&quot;');
const MODE={fix:'Fix the code',write:'Write it'}; const mode=m=>MODE[m]||m;
const color=t=>SECTIONS[t.section][1];
const first=all[0];
const mini=(c,k,t,d,thumb,go)=>`<a class="cb-mini" href="#${go}" style="--c:${c}"><span><span class="cb-dotline"><span>${k}</span></span><span class="cb-mini-t">${t}</span><span class="cb-mini-d">${d}</span></span><span class="cb-thumb"><code>${thumb}</code></span></a>`;
const book=(t,i)=>`<section class="cb-book" style="--c:${color(t)}" data-sec="${t.section}" data-find="${e((t.code+' '+t.name+' '+t.full.problems.map(p=>p.title+' '+p.tags.join(' ')).join(' ')).toLowerCase())}"><span class="cb-ghost">${e(t.code)}</span><div><h3><a href="#t-${t.slug}">${e(t.name)}</a></h3><p>${e(SECTIONS[t.section][0])}</p></div><ol>${t.full.stages.slice(0,6).map(s=>`<li><a href="#t-${t.slug}"><span>${e(s.name)}</span><small>${s.total}</small></a></li>`).join('')}</ol><a class="cb-book-foot" href="#t-${t.slug}"><span>${t.solved} of ${t.total} solved</span><span>${t.full.stages.length>6?'all '+t.full.stages.length+' stages':'open the track'}</span></a></section>`;
const home=`<main class="page cb-page cb-home screen" id="home" style="--c:var(--vio)">
<div class="cb-intro"><div><h1>Close the reference. <em class="cb-rgb">Write the code.</em></h1><p>Solve it yourself first. When you are stuck, open as much help from the Cookbook as you need, and no more.</p></div>
<dl class="cb-tiles"><div><dt>Problems</dt><dd>${all.length}</dd></div><div><dt>Tracks</dt><dd>${tracks.length}</dd></div><div><dt>Solved</dt><dd>${tracks.reduce((n,t)=>n+t.solved,0)}</dd></div></dl></div>
<section class="cb-feature"><a class="cb-lead" href="/p/${first.id}" style="--c:var(--vio)"><span class="cb-dotline"><b>Next up</b><span>${e(first.t.code+' '+first.t.name)}</span><span>${mode(first.mode)}</span></span><span class="cb-art-chips"><code>error[${e(first.tags[0]||'')}]</code><code>read it → change the code → run</code></span><span><span class="cb-lead-t">${e(first.title)}</span><span class="cb-lead-d">${e(first.tags.join(', '))}. ${e(first.level)}.</span><span class="cb-btn">Open the problem</span></span></a>
<div class="cb-minis">${mini('var(--acc)','Practise','Write it',`${modes.write||0} problems: write code until the tests pass.`,'fn solve()\n→ tests pass','home')}${mini('var(--bad)','Practise','Fix the code',`${modes.fix||0} problems: repair code that fails to compile or misbehaves.`,'error[E0502]\n→ fixed','home')}${mini('var(--mac)','When stuck · proposed','Help in three steps','From the idea, to the technique, to a solution. Each stays closed until you open it.','related\nsimilar\nexact','t-'+first.t.slug)}</div></section>
<div class="cb-kbar"><label class="cb-search"><input id="q" type="search" placeholder="Find a track, a problem or a compiler error: borrow, E0502, atomics…" aria-label="Search the practice"><kbd>/</kbd></label><div class="cb-chips" id="chips"><button class="on" data-s="">All<small>${tracks.length}</small></button>${Object.entries(SECTIONS).map(([k,v])=>`<button data-s="${k}" style="--c:${v[1]}">${v[0]}<small>${tracks.filter(t=>t.section===k).length}</small></button>`).join('')}</div></div>
${Object.entries(SECTIONS).map(([k,v])=>`<div class="secgroup" data-sec="${k}"><h2 class="cb-secth">${v[0]}<small>${v[2]}</small></h2><div class="cb-books">${tracks.filter(t=>t.section===k).map(book).join('')}</div></div>`).join('')}
<p class="cb-note" id="none" hidden>No track matches. Clear the search to see them all.</p></main>`;
const rich=x=>e(x).replace(/`([^`]*)`/g,'<code>$1</code>');
const bar=t=>`<i class="sr-bar" aria-hidden="true">${t.full.problems.filter(p=>p.status==='ready').map(p=>`<b class="${p.progress}"></b>`).join('')}</i>`;
const rail=cur=>`<nav class="sr-rail" aria-label="Tracks"><input type="search" class="sr-filter" placeholder="Filter tracks…" aria-label="Filter tracks"><div class="sr-list">${Object.entries(SECTIONS).map(([k,v])=>`<div class="sr-group"><h6><span>${v[0]}</span><small>${tracks.filter(t=>t.section===k).length}</small></h6>${tracks.filter(t=>t.section===k).map(t=>`<a class="sr-card${t===cur?' on':''}" href="#t-${t.slug}" style="--c:${color(t)}" data-find="${e((t.code+' '+t.name).toLowerCase())}"><span class="sr-card-h"><strong>${e(t.name)}</strong><small>${t.solved}/${t.total}</small></span>${bar(t)}${t===cur?`<span class="sr-card-d">${rich(t.summary||v[2])}</span>`:''}<span class="sr-card-f"><em>${e(t.code)}</em><small>${t.full.stages.length} stages</small></span></a>`).join('')}</div>`).join('')}</div></nav>`;
const trackScreen=t=>{const words=t.name.split(' ');const tail=words.splice(Math.max(1,words.length-1));const ready=t.full.problems.filter(p=>p.status==='ready');const next=ready.find(p=>p.progress!=='solved')||ready[0];const count=m=>ready.filter(p=>p.mode===m).length;let n=0;
return `<main class="page cb-page cb-sub screen" id="t-${t.slug}" style="--c:${color(t)}" hidden><aside class="cb-side">${rail(t)}</aside><div class="cb-main">
<header class="cb-banner sr-hero"><div class="cb-dotline"><b>Track ${e(t.code)}</b><span class="sr-dot">${e(SECTIONS[t.section][0])}</span><span>${count('write')} to write</span><span>${count('fix')} to fix</span></div>
<h1>${e(words.join(' '))} <em class="cb-rgb">${e(tail.join(' '))}.</em></h1><p>${rich(t.summary||SECTIONS[t.section][2])}</p>
<div class="sr-foot"><div><div class="sr-phase"><span>${t.full.stages.length} stages</span><span>${t.solved} of ${ready.length} solved</span></div>${bar(t)}</div><div class="sr-acts"><a class="cb-btn" href="/p/${next.id}">${t.solved?'Continue':'Start problem 1'}</a><a class="sr-ghost" href="/cookbook">Cookbook topic</a></div></div></header>
<h2 class="cb-secth sr-partsh">Problems<small>${ready.length} in order</small></h2>
${t.full.stages.map(s=>{const ps=ready.filter(p=>p.stage===s.slug);return `<section class="sr-stage" id="s-${t.slug}-${s.slug}"><h3><span>${e(s.name)}</span><em class="band-${e(s.band)}">${e(s.band)}</em><small>${ps.length} problems</small></h3><div class="sr-parts">${ps.map(p=>{n++;return `<a class="sr-part${p===next?' cur':''}${p.progress==='solved'?' done':''}" href="/p/${p.id}"><span class="no">${String(n).padStart(2,'0')}</span><span class="body"><span class="h">${e(p.title)}</span><span class="d">${rich(p.dek)}</span><span class="rp-tags">${p.tags.slice(0,5).map(x=>`<code>${e(x)}</code>`).join('')}</span></span><span class="state"><span class="box">${p.progress==='solved'?'Solved':p===next?'Start here':'Not started'}</span><small class="${p.mode==='fix'?'fix':''}">${mode(p.mode)}</small></span></a>`}).join('')}</div></section>`}).join('')}
</div></main>`};
const extra=`.mockbar{all:unset;position:fixed;right:12px;bottom:10px;z-index:80;padding:6px 12px;border:1px solid var(--line);border-radius:999px;background:var(--panel);color:var(--warn);font:600 12px var(--mono)}
.rp-tags{display:flex;flex-wrap:wrap;gap:6px}.rp-tags code{padding:3px 9px;border:1px solid var(--line2);border-radius:7px;font:12px var(--code);color:var(--mut)}
.st{display:inline-block;width:9px;height:9px;margin-right:10px;border-radius:50%;border:1.5px solid var(--line)}.st.solved{background:var(--grn);border-color:var(--grn)}
.cb-book .cb-ghost{font-size:40px}.cb-rgb{background-image:linear-gradient(90deg,var(--acc),var(--vio),var(--fn),var(--grn),var(--acc))!important;background-size:300% 100%!important;-webkit-background-clip:text!important;background-clip:text!important;-webkit-text-fill-color:transparent;display:inline-block;padding-bottom:.06em}
.cb-intro .cb-rgb{display:inline}
.cb-banner p code,.sr-part .d code,.sr-card-d code{padding:1px 6px;border-radius:5px;background:var(--inset);font:.9em var(--code);color:var(--fg)}
.sr-rail{display:flex;flex-direction:column;gap:10px;max-height:calc(100vh - var(--hdr-h,52px) - 24px)}
.sr-filter{flex:none;height:38px;padding:0 12px;border:1px solid var(--line2);border-radius:9px;background:var(--panel);color:var(--fg);font:13px var(--mono)}
.sr-list{min-height:0;overflow-y:auto;scrollbar-width:none;display:grid;gap:14px;align-content:start}
.sr-group{display:grid;gap:8px}.sr-group h6{display:flex;justify-content:space-between;margin:0 2px;font:600 12px var(--mono);color:var(--dim)}
.sr-card{display:grid;gap:9px;padding:13px 14px;border:1px solid var(--line2);border-radius:12px;background:var(--panel);color:var(--fg);text-decoration:none}
.sr-card:hover{border-color:color-mix(in oklab,var(--c) 50%,var(--line))}
.sr-card.on{border-color:color-mix(in oklab,var(--c) 60%,var(--line));background:color-mix(in oklab,var(--c) 11%,var(--panel))}
.sr-card.on strong{color:var(--c)}
.sr-card-h{display:flex;justify-content:space-between;gap:10px;font-size:14px}.sr-card-h small{font:600 12px var(--mono);color:var(--dim)}
.sr-card-d{font-size:12.5px;line-height:1.55;color:var(--mut)}
.sr-card-f{display:flex;gap:10px;align-items:center}.sr-card-f em{font:600 12px var(--mono);font-style:normal;padding:2px 9px;border-radius:999px;background:color-mix(in oklab,var(--c) 15%,transparent);color:var(--c)}.sr-card-f small{font:500 12px var(--mono);color:var(--dim)}
.sr-bar{display:flex;gap:2px;height:4px}.sr-bar b{flex:1;min-width:0;border-radius:2px;background:var(--line2)}.sr-bar b.solved{background:var(--c)}.sr-bar b.in_progress{background:color-mix(in oklab,var(--c) 45%,var(--line2))}
.sr-hero .sr-dot::before{content:"";display:inline-block;width:7px;height:7px;margin-right:7px;border-radius:50%;background:var(--c)}
.sr-foot{display:grid;grid-template-columns:minmax(0,1fr) auto;gap:20px;align-items:end;margin-top:28px}
.sr-phase{display:flex;justify-content:space-between;padding:9px 14px;margin-bottom:8px;border:1px solid var(--line2);border-radius:8px;font:600 12px var(--mono);color:var(--mut)}
.sr-foot .sr-bar{height:6px}.sr-acts{display:flex;flex-wrap:wrap;gap:10px}.sr-acts .cb-btn{margin:0;padding:15px 24px}
.sr-ghost{padding:14px 22px;border:1px solid var(--line);border-radius:9px;color:var(--fg);font-weight:600;font-size:14px;text-decoration:none}
.sr-partsh{margin-top:30px!important}
.sr-stage{margin-top:22px;scroll-margin-top:calc(var(--hdr-h,52px) + 14px)}
.sr-stage h3{display:flex;align-items:center;gap:12px;margin:0 0 10px;font-size:16px}.sr-stage h3 small{font:500 12px var(--mono);color:var(--dim)}
.sr-stage h3 em{padding:2px 9px;border-radius:999px;font:600 12px var(--mono);font-style:normal;color:var(--grn);background:var(--grn-bg)}.sr-stage h3 em.band-medium{color:var(--warn);background:var(--warn-bg)}.sr-stage h3 em.band-hard{color:var(--bad);background:var(--bad-bg)}
.sr-parts{display:grid;gap:10px}
.sr-part{display:grid;grid-template-columns:62px minmax(0,1fr) 148px;gap:18px;align-items:center;padding:18px 22px;border:1px solid var(--line2);border-radius:14px;background:var(--panel);color:var(--fg);text-decoration:none}
.sr-part:hover{border-color:color-mix(in oklab,var(--c) 50%,var(--line))}
.sr-part .no{font-size:30px;font-weight:700;letter-spacing:-.03em;color:var(--dim)}
.sr-part .body{display:grid;gap:7px;min-width:0}.sr-part .h{font-size:17px;font-weight:700;letter-spacing:-.01em}.sr-part .d{font-size:13.5px;line-height:1.55;color:var(--mut)}
.sr-part .state{display:grid;gap:8px;justify-items:end;text-align:right}.sr-part .box{justify-self:stretch;padding:5px 10px;border:1px solid var(--line2);border-radius:6px;font:600 12px var(--mono);letter-spacing:.06em;text-transform:uppercase;color:var(--dim);text-align:left}
.sr-part .state small{font:600 12px var(--mono);color:var(--c)}.sr-part .state small.fix{color:var(--bad)}
.sr-part.cur{border-color:color-mix(in oklab,var(--c) 55%,var(--line));box-shadow:0 0 0 4px color-mix(in oklab,var(--c) 13%,transparent)}.sr-part.cur .no,.sr-part.cur .box{color:var(--c)}.sr-part.cur .box{border-color:var(--c)}
.sr-part.done .no{color:var(--grn)}.sr-card[hidden]{display:none}
@media (max-width:980px){.sr-foot{grid-template-columns:minmax(0,1fr)}.sr-part{grid-template-columns:44px minmax(0,1fr)}.sr-part .state{grid-column:2;display:flex;justify-content:space-between;align-items:center}.sr-part .box{justify-self:start}.sr-part .no{font-size:22px}}
@media (max-width:640px){.sr-part{padding:14px;grid-template-columns:36px minmax(0,1fr);gap:12px}}
.screen[hidden],.secgroup[hidden],.cb-book[hidden]{display:none!important}`;
const js=`const $$=(s)=>[...document.querySelectorAll(s)];function show(){const id=location.hash.slice(1)||'home';setTimeout(()=>{const on=document.querySelector('.screen:not([hidden]) .sr-list .sr-card.on');if(on){const l=on.closest('.sr-list');l.scrollTop+=on.getBoundingClientRect().top-l.getBoundingClientRect().top-60}},30);const on=document.getElementById(id)&&document.getElementById(id).classList.contains('screen')?id:'home';$$('.screen').forEach(s=>s.hidden=s.id!==on);scrollTo(0,0)}addEventListener('hashchange',show);show();
let sec='';function filter(){const w=document.getElementById('q').value.toLowerCase().split(/\\s+/).filter(Boolean);let n=0;$$('.cb-book').forEach(b=>{const ok=(!sec||b.dataset.sec===sec)&&w.every(x=>b.dataset.find.includes(x));b.hidden=!ok;if(ok)n++});$$('.secgroup').forEach(g=>g.hidden=![...g.querySelectorAll('.cb-book')].some(b=>!b.hidden));document.getElementById('none').hidden=n>0}
document.getElementById('q').addEventListener('input',filter);$$('#chips button').forEach(b=>b.addEventListener('click',()=>{sec=b.dataset.s;$$('#chips button').forEach(x=>x.classList.toggle('on',x===b));filter()}));
$$('.sr-filter').forEach(i=>i.addEventListener('input',()=>{const w=i.value.toLowerCase();i.parentElement.querySelectorAll('.sr-card').forEach(c=>c.hidden=!c.dataset.find.includes(w));i.parentElement.querySelectorAll('.sr-group').forEach(g=>g.hidden=![...g.querySelectorAll('.sr-card')].some(c=>!c.hidden))}));
addEventListener('keydown',e=>{if(e.key==='/'&&!e.target.closest('input')){e.preventDefault();document.getElementById('q').focus()}});
document.addEventListener('click',e=>{const j=e.target.closest('[data-jump]');if(j){e.preventDefault();document.getElementById(j.dataset.jump).scrollIntoView({block:'start'});return}const a=e.target.closest('a[href^="/"]');if(a)e.preventDefault()});`;
writeFileSync(OUT,`<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Mockup: Rust practice</title><style>${css.replace(/<\/style/gi,'')}\n${extra}</style></head><body>${header}${home}${tracks.map(trackScreen).join('')}<div class="mockbar">Mockup · real tracks, empty progress</div><script>${js}</script></body></html>`);
console.log('tracks',tracks.length,'problems',all.length,'modes',JSON.stringify(modes));
