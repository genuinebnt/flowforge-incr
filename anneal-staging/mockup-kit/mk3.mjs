// Mockups of the DSA and System design pages: the live pages themselves, restyled after the blog. Elements are only added;
// every original control is counted before and after.
import { chromium } from '/Users/genuinebasilnt/projects/learn-rust/web/node_modules/@playwright/test/index.mjs';
import { writeFileSync } from 'node:fs';
const base='http://127.0.0.1:8800', OUT='/Users/genuinebasilnt/projects/learn-rust/docs/mockups/dsa-system-design-v1.html';
const sd=await (await fetch(base+'/api/sd')).json();
const PAGES=[['dsa','/dsa'],['sd','/sd'],['sd-learn','/sd/learn'],['sd-problems','/sd/problems']];
const b=await chromium.launch({channel:'chrome'}); const p=await b.newPage({viewport:{width:1500,height:950},colorScheme:'dark',reducedMotion:'reduce'});
const screens=[]; const css=new Set();
const CONTROLS='a[href],button,input,select,textarea,summary';
for (const [id,path] of PAGES) {
  await p.goto(base+path); await p.waitForTimeout(2800);
  const r=await p.evaluate(({id,sd,sel})=>{
    const root=document.getElementById('root'); const sig=()=>[...root.querySelectorAll(sel)].map(e=>e.tagName+'|'+(e.getAttribute('href')||'')+'|'+(()=>{const c=e.cloneNode(true);c.querySelectorAll('.bk-ghost,.bk-no,.bk-bar').forEach(x=>x.remove());return (c.textContent||'').trim()})()+'|'+(e.getAttribute('placeholder')||e.getAttribute('aria-label')||''));
    const before=sig(); const main=root.querySelector('main'); main.classList.add('bk','bk-'+id);
    const el=(tag,cls,html)=>{const e=document.createElement(tag);e.className=cls;if(html!==undefined)e.innerHTML=html;return e};
    const esc=s=>String(s).replace(/&/g,'&amp;').replace(/</g,'&lt;');
    if(id==='sd') {
      const cards=[...main.querySelectorAll('.sd-grid .sd-sec')];
      cards.forEach((c,i)=>{ const group=(c.getAttribute('href')||'').split('#')[1]; const pages=sd.concepts.filter(x=>x.group===group).sort((a,b)=>a.order-b.order);
        const wrap=el('section','bk-book'); const color=getComputedStyle(c.querySelector('div')||c).getPropertyValue('--c')||''; c.before(wrap); wrap.append(el('span','bk-ghost',String(i+1).padStart(2,'0'))); wrap.append(c);
        if(pages.length) wrap.append(el('ol','bk-list',pages.slice(0,5).map(x=>`<li><a href="/sd/learn/${x.id}"><span>${esc(x.title)}</span><small>${x.checked}/${x.checks}</small></a></li>`).join('')+(pages.length>5?`<li class="more">and ${pages.length-5} more</li>`:'')));
        wrap.style.setProperty('--bk',['var(--acc)','var(--warn)','var(--grn)','var(--vio)','var(--bad)','var(--fn)','var(--mac)','var(--lt)'][i%8]); });
    }
    if(id==='sd-learn') {
      main.querySelectorAll('.sd-list a').forEach(a=>{const g=(a.getAttribute('href')||'').split('#')[1]; const ps=sd.concepts.filter(x=>x.group===g); if(ps.length) a.append(el('i','bk-bar',ps.map(x=>`<b class="${x.checked>=x.checks&&x.checks?'done':x.checked?'part':''}"></b>`).join('')))});
      main.querySelectorAll('.sd-group').forEach(g=>g.querySelectorAll('.sd-cards .ly-it').forEach((c,i)=>c.prepend(el('span','bk-no',String(i+1).padStart(2,'0')))));
    }
    if(id==='sd-problems') main.querySelectorAll('.sd-cards .ly-it').forEach((c,i)=>c.prepend(el('span','bk-no',String(i+1).padStart(2,'0'))));
    const after=sig(); const left=[...after]; const missing=before.filter(x=>{const i=left.indexOf(x); if(i<0) return true; left.splice(i,1); return false});
    return {html:root.innerHTML,before:before.length,after:after.length,missing:missing.length,attrs:Object.fromEntries([...document.documentElement.attributes].map(a=>[a.name,a.value]))};
  },{id,sd,sel:CONTROLS});
  console.log(path.padEnd(14),'controls before',r.before,'after',r.after,'original ones missing',r.missing);
  screens.push([id,r.html]);
  for (const s of await p.evaluate(()=>[...document.styleSheets].map(s=>{try{return [...s.cssRules].map(r=>r.cssText).join('\n')}catch{return ''}}))) if(s) css.add(s);
}
await b.close();
const skin=`
/* ---- the blog's finish on anneal's own layout ---- */
.bk .ly-crumb{font-size:12px;letter-spacing:.14em}
.bk .ly-head{align-items:flex-end;padding-top:18px;margin-bottom:22px}
.bk .ly-h1{font-size:clamp(34px,4.4vw,58px)!important;line-height:1.04!important;letter-spacing:-.04em;font-weight:700;max-width:16ch}
.bk .ly-h1 em{font-style:normal;background-image:linear-gradient(90deg,var(--acc),var(--vio),var(--fn),var(--grn),var(--acc))!important;background-size:300% 100%!important;-webkit-background-clip:text!important;background-clip:text!important;-webkit-text-fill-color:transparent}
.bk .ly-sub{font-size:16.5px;line-height:1.6;max-width:62ch}
.bk .ly-tl{border-radius:14px;padding:14px 18px;min-width:130px}.bk .ly-tl strong{font-size:28px}
.bk .ly-pn{border-radius:14px}
.bk-ghost{position:absolute;right:16px;top:12px;font:700 44px/1 var(--sans,inherit);letter-spacing:-.04em;color:color-mix(in oklab,var(--bk,var(--acc)) 24%,transparent);pointer-events:none}
/* DSA: the next problem leads; the patterns are numbered books */
.bk-dsa .s-card.s-next{border-radius:18px;padding:28px 30px;background:radial-gradient(120% 90% at 100% 0%,color-mix(in oklab,var(--acc) 18%,transparent),transparent 62%),var(--panel)}
.bk-dsa .s-next h3{font-size:clamp(28px,3vw,42px);line-height:1.08;letter-spacing:-.035em}
.bk-dsa .d-goals .d-goal{border-radius:14px}
.bk-dsa .s-grid{gap:16px}
.bk-dsa .s-grid .s-trk{position:relative;border-radius:16px;padding:22px;overflow:hidden;--bk:var(--k,var(--acc))}
.bk-dsa .s-grid .s-trk:nth-of-type(6n+2){--bk:var(--vio)}.bk-dsa .s-grid .s-trk:nth-of-type(6n+3){--bk:var(--fn)}.bk-dsa .s-grid .s-trk:nth-of-type(6n+4){--bk:var(--grn)}.bk-dsa .s-grid .s-trk:nth-of-type(6n+5){--bk:var(--warn)}.bk-dsa .s-grid .s-trk:nth-of-type(6n+6){--bk:var(--bad)}
.bk-dsa .s-grid .s-trk h4{font-size:20px;letter-spacing:-.02em}
.bk-dsa .s-grid .s-trk::after,.bk-dsa .s-grid .s-trk::before{display:none!important}.bk-dsa .s-grid .s-trk{border-top-color:var(--line2)!important;box-shadow:none!important}
.bk-dsa .s-trk>.bk-ghost{right:auto;left:auto;right:92px;top:18px;font-size:38px}
.bk-dsa .s-trk .s-th .s-num,.bk-dsa .s-trk .s-th>i:first-child{opacity:.55}
/* System design home: the next page leads; sections are books that list their pages */
.bk-sd .sd-next{border-radius:18px;padding:30px;min-height:230px;display:grid;align-content:center;background:radial-gradient(120% 100% at 100% 0%,color-mix(in oklab,var(--warn) 18%,transparent),transparent 62%),var(--panel)}
.bk-sd .sd-next h2{font-size:clamp(30px,3.4vw,46px);letter-spacing:-.035em;line-height:1.08;margin:10px 0}
.bk-sd .sd-grid{grid-template-columns:repeat(auto-fill,minmax(min(100%,300px),1fr))!important;gap:16px;align-items:stretch}
.bk-sd .bk-book{position:relative;display:grid;grid-template-rows:auto 1fr;gap:6px;padding:20px 20px 14px;border:1px solid var(--line2);border-radius:16px;background:var(--panel);overflow:hidden}
.bk-sd .bk-book:hover{border-color:color-mix(in oklab,var(--bk) 55%,var(--line))}
.bk-sd .bk-book>.sd-sec{border:0;background:none;padding:0;margin:0;align-content:start}
.bk-sd .bk-book>.sd-sec::after{content:"";grid-column:1/-1;height:3px;margin-top:10px;border-radius:2px;background:linear-gradient(90deg,var(--bk) 38%,var(--raise) 0)}
.bk-list{list-style:none;margin:0;padding:4px 0 0;display:grid;gap:2px;align-content:start}
.bk-list a{display:flex;justify-content:space-between;gap:10px;margin:0 -8px;padding:6px 8px;border-radius:7px;color:var(--mut);font-size:13.5px;text-decoration:none}
.bk-list a:hover{background:var(--raise);color:var(--fg)}.bk-list small{font:600 12px var(--mono);color:var(--bk)}.bk-list .more{padding:4px 0;font:500 12px var(--mono);color:var(--dim)}
/* Learn and Problems: numbered parts, as on a blog series */
.bk-sd-learn .sd-cards,.bk-sd-problems .sd-cards{display:grid;grid-template-columns:minmax(0,1fr)!important;gap:10px}
.bk-sd-learn .sd-cards .ly-it,.bk-sd-problems .sd-cards .ly-it{display:grid;grid-template-columns:62px minmax(0,1fr) auto;column-gap:18px;row-gap:5px;align-items:center;padding:18px 22px;border-radius:14px}
.bk-no{grid-column:1;grid-row:1/span 3;font-size:30px;font-weight:700;letter-spacing:-.03em;color:var(--dim)}
.bk-sd-learn .sd-cards .ly-it>:not(.bk-no),.bk-sd-problems .sd-cards .ly-it>:not(.bk-no){grid-column:2/-1}
.bk-sd-learn .ly-it .ly-itt,.bk-sd-problems .ly-it .ly-itt{font-size:17px;font-weight:700;letter-spacing:-.01em}
.bk-sd-learn .sd-cards .ly-it:hover .bk-no,.bk-sd-problems .sd-cards .ly-it:hover .bk-no{color:var(--warn)}
.bk-sd-learn .sd-group{margin-bottom:26px}.bk-sd-learn .sd-gh{font-size:20px;letter-spacing:-.01em}
.bk-sd-learn .sd-list a{display:grid;gap:7px;padding:11px 12px;border:1px solid var(--line2);border-radius:12px;margin-bottom:8px;background:var(--panel)}
.bk-bar{display:flex;gap:2px;height:4px}.bk-bar b{flex:1;border-radius:2px;background:var(--line2)}.bk-bar b.part{background:color-mix(in oklab,var(--warn) 50%,var(--line2))}.bk-bar b.done{background:var(--warn)}
.bk-sd .bk-book>.sd-sec{padding-right:68px}.bk-sd .bk-book>.bk-ghost{top:16px;right:16px;font-size:38px}
.bk-sd-learn .sd-list a{grid-template-columns:auto minmax(0,1fr) auto!important;grid-auto-flow:row;align-items:center;column-gap:10px;row-gap:9px}
.bk-sd-learn .sd-list a>i:first-child{grid-column:1;grid-row:1;margin:0}.bk-sd-learn .sd-list a>em{grid-column:3;grid-row:1;margin:0;font-style:normal;font:600 12px var(--mono);color:var(--dim)}
.bk-sd-learn .sd-list a{font-size:14px;font-weight:600;color:var(--fg);text-align:left}
.bk-sd-learn .sd-cards .ly-it p{font-size:13.5px;line-height:1.65;display:-webkit-box;-webkit-line-clamp:3;-webkit-box-orient:vertical;overflow:hidden}
.bk-sd-learn .sd-list a>.bk-bar{grid-column:1/-1;grid-row:2;width:100%}
@media (max-width:700px){.bk-sd-learn .sd-cards .ly-it,.bk-sd-problems .sd-cards .ly-it{grid-template-columns:38px minmax(0,1fr);padding:14px;column-gap:12px}.bk-no{font-size:20px}.bk-dsa .s-trk>.bk-ghost{display:none}}
.screen[hidden]{display:none!important}
.mocknav{position:fixed;right:12px;bottom:52px;z-index:90;display:flex;gap:4px;padding:5px;border:1px solid var(--line);border-radius:999px;background:var(--panel);box-shadow:0 8px 24px -12px var(--shadow)}
.mocknav b{padding:6px 8px;font:600 12px var(--mono);color:var(--warn)}.mocknav a{padding:6px 11px;border-radius:999px;font:600 12px var(--mono);color:var(--mut);text-decoration:none}.mocknav a.on{background:var(--inset);color:var(--fg)}`;
const js=`const ids=${JSON.stringify(PAGES.map(x=>x[0]))},paths=${JSON.stringify(Object.fromEntries(PAGES.map(([i,p])=>[p,i])))};
function show(){const h=location.hash.slice(1);const id=ids.includes(h)?h:'dsa';document.querySelectorAll('.screen').forEach(s=>s.hidden=s.id!==id);document.querySelectorAll('.mocknav a').forEach(a=>a.classList.toggle('on',a.hash==='#'+id));scrollTo(0,0)}addEventListener('hashchange',show);show();
document.addEventListener('click',e=>{const a=e.target.closest('a[href^="/"]');if(!a)return;e.preventDefault();const [path,anchor]=a.getAttribute('href').split('#');const to=paths[path];if(to){location.hash=to;if(anchor)setTimeout(()=>document.querySelector('#'+to+' [id="'+anchor+'"]')?.scrollIntoView({block:'start'}),60)}});`;
const rootAttrs=''; 
writeFileSync(OUT,`<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Mockup: DSA and System design</title><style>${[...css].join('\n').replace(/<\/style/gi,'')}\n${skin}</style></head><body>${screens.map(([id,h])=>`<div class="screen" id="${id}" hidden>${h}</div>`).join('')}<nav class="mocknav" aria-label="Mockup pages"><b>Mockup</b><a href="#dsa">DSA</a><a href="#sd">Design home</a><a href="#sd-learn">Learn</a><a href="#sd-problems">Problems</a></nav><script>${js}</script></body></html>`);
