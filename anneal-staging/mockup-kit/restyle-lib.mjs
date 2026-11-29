// Shared method for the restyle mockups (after mk3.mjs): load the LIVE page from the read-only preview, tag every
// original control, add a CSS skin and ADD elements only, then prove that no original control was lost.
// Every request that is not a GET is stopped in the browser, so nothing is written to the preview.
import { chromium } from '/Users/genuinebasilnt/projects/learn-rust/web/node_modules/@playwright/test/index.mjs';
import { writeFileSync } from 'node:fs';

export const BASE = 'http://127.0.0.1:8800';
export const OUT = '/Users/genuinebasilnt/projects/learn-rust/docs/mockups/';
const CONTROLS = 'a[href],button,input,select,textarea,summary';

// runs in the page before the app: small helpers for the decorators
const helpers = `
window.$el=(tag,cls,html,attrs)=>{const e=document.createElement(tag);if(cls)e.className=cls;if(html!==undefined)e.innerHTML=html;e.setAttribute('data-add','');for(const k in attrs||{})e.setAttribute(k,attrs[k]);return e};
window.$esc=s=>String(s).replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/"/g,'&quot;');
window.$sig=(sel)=>{const root=document.getElementById('root');return [...root.querySelectorAll(sel)].filter(e=>e.hasAttribute('data-orig')||!e.closest('[data-add]')).map(e=>{const c=e.cloneNode(true);c.querySelectorAll('[data-add]').forEach(x=>x.remove());return e.tagName+'|'+(e.getAttribute('href')||'')+'|'+(c.textContent||'').trim()+'|'+(e.getAttribute('placeholder')||e.getAttribute('aria-label')||'')})};
`;

export async function build({ file, title, screens, skin, js = '', blockedNote = true }) {
    const browser = await chromium.launch({ channel: 'chrome' });
    const css = new Set();
    const out = [];
    const rows = [];
    const blocked = [];
    const errors = [];
    for (const s of screens) {
        const ctx = await browser.newContext({ viewport: s.viewport || { width: 1500, height: 950 }, colorScheme: 'dark', reducedMotion: 'reduce' });
        const page = await ctx.newPage();
        page.on('pageerror', (e) => errors.push(s.id + ': ' + e.message));
        await page.addInitScript(helpers);
        await page.route('**/*', async (route) => {
            const r = route.request();
            if (r.method() === 'GET') return route.continue();
            const fake = s.fulfil?.(r);
            blocked.push(`${r.method()} ${new URL(r.url()).pathname}${fake ? ' (answered inside the browser)' : ' (stopped)'}`);
            return fake ? route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify(fake) }) : route.abort();
        });
        await page.goto(BASE + s.path);
        await page.waitForTimeout(s.wait || 3200);
        const extra = s.prepare ? await s.prepare(page) : undefined;
        const before = await page.evaluate((sel) => {
            [...document.getElementById('root').querySelectorAll(sel)].forEach((e) => e.setAttribute('data-orig', ''));
            return window.$sig(sel);
        }, CONTROLS);
        if (s.decorate) await page.evaluate(s.decorate, { ...(s.data || {}), extra });
        const r = await page.evaluate(({ sel }) => {
            const root = document.getElementById('root');
            // a static copy keeps only attributes, so write what the fields currently hold into the markup
            root.querySelectorAll('input').forEach((i) => { if (i.type === 'checkbox' || i.type === 'radio') i.toggleAttribute('checked', i.checked); else i.setAttribute('value', i.value); });
            root.querySelectorAll('textarea').forEach((t) => (t.textContent = t.value));
            return { after: window.$sig(sel), html: root.innerHTML };
        }, { sel: CONTROLS });
        const left = [...r.after];
        const missing = before.filter((x) => { const i = left.indexOf(x); if (i < 0) return true; left.splice(i, 1); return false; });
        rows.push({ id: s.id, path: s.path, before: before.length, missing });
        out.push({ ...s, html: r.html });
        // take the stylesheet SOURCE where there is one: serialising rules back through cssText drops values of
        // shorthands that use var() (tile labels grew, gradient text turned invisible)
        const sheets = await page.evaluate(async () => Promise.all([...document.styleSheets, ...document.adoptedStyleSheets].map(async (sh) => {
            if (sh.href) return new URL(sh.href).origin === location.origin ? (await fetch(sh.href)).text() : '';
            const source = sh.ownerNode?.textContent;
            if (source && source.trim()) return source;
            try { return [...sh.cssRules].map((x) => x.cssText).join('\n'); } catch { return ''; }
        })));
        sheets.filter(Boolean).forEach((x) => css.add(x));
        await ctx.close();
    }
    await browser.close();

    const meta = out.map((s) => ({ id: s.id, label: s.label, path: s.path, sample: s.sample || '' }));
    const common = `
.rs-screen[hidden]{display:none!important}
.mocknav{position:fixed;right:12px;bottom:46px;z-index:190;display:flex;flex-wrap:wrap;justify-content:flex-end;gap:2px;padding:4px;max-width:calc(100vw - 24px);border:1px solid var(--line);border-radius:18px;background:var(--panel);box-shadow:0 8px 24px -12px var(--shadow)}
.mocknav b{padding:4px 8px;font:600 12px var(--mono);color:var(--warn)}.mocknav a,.mocknav button{padding:4px 10px;border:0;border-radius:999px;background:none;font:600 12px var(--mono);color:var(--mut);text-decoration:none;cursor:pointer}.mocknav a.on{background:var(--inset);color:var(--fg)}
.mocknav .why{display:none}
.rs-sample{margin:10px 20px 0;padding:9px 14px;border-radius:10px;background:var(--warn-bg);color:var(--warn);font:600 12px/1.5 var(--mono)}
.rs-tag{display:inline-block;padding:2px 8px;border-radius:999px;background:var(--warn-bg);color:var(--warn);font:600 11px var(--mono);letter-spacing:.04em;text-transform:none;white-space:nowrap}
[data-add][hidden]{display:none!important}
*{scrollbar-width:none}*::-webkit-scrollbar{display:none}`;
    const runtime = `
const META=${JSON.stringify(meta).replace(/</g, '\\u003c')};
const $=(s,r=document)=>r.querySelector(s),$$=(s,r=document)=>[...r.querySelectorAll(s)];
let CUR=null;
function show(){const h=decodeURIComponent(location.hash.slice(1));const m=META.find(x=>x.id===h);if(!m&&CUR)return;const id=m?h:META[0].id;if(id===CUR)return;CUR=id;
 $$('.rs-screen').forEach(s=>s.hidden=s.id!==id);$$('.mocknav a').forEach(a=>a.classList.toggle('on',a.hash==='#'+id));scrollTo(0,0);dispatchEvent(new CustomEvent('rs:show',{detail:id}))}
addEventListener('hashchange',show);
// the original theme button works here too
addEventListener('click',e=>{if(!e.target.closest('.hdr .thm, .mocknav .theme'))return;const r=document.documentElement;const dark=r.dataset.theme?r.dataset.theme==='dark':!matchMedia('(prefers-color-scheme: light)').matches;r.dataset.theme=dark?'light':'dark'});
// a sample note shows when the address is not the page this screen was made from (the hub points many paths at one screen)
if(location.protocol!=='file:')META.forEach(m=>{if(m.sample&&location.pathname!==m.path){const box=$('#'+CSS.escape(m.id));const n=document.createElement('p');n.className='rs-sample';n.textContent='Sample screen: this redesign mockup stands in for '+location.pathname+' with '+m.sample+'.';(box.querySelector('main, .k-root')||box).prepend(n)}});
// opened as a file, in-app links move between the screens that exist here
if(location.protocol==='file:')addEventListener('click',e=>{const a=e.target.closest('a[href^="/"]');if(!a)return;e.preventDefault();const m=META.find(x=>x.path===a.getAttribute('href').split(/[?#]/)[0]);if(m)location.hash=m.id});
`;
    const body = out.map((s) => `<div class="rs-screen rs-${s.id}" id="${s.id}" hidden>${s.html}</div>`).join('\n');
    const nav = `<nav class="mocknav" aria-label="Mockup screens" title="Static capture of the running app on an empty database. Tagged items are proposed."><b>Mockup</b>${meta.map((m) => `<a href="#${m.id}">${m.label}</a>`).join('')}<button type="button" class="theme">Light / dark</button></nav>`;
    const html = `<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>${title}</title><link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Inter:opsz,wght@14..32,400..800&family=JetBrains+Mono:wght@400;500;600&family=Fira+Code:wght@400;500;600&display=swap"><style>${[...css].join('\n').replace(/<\/style/gi, '<\\/style')}\n${common}\n${skin}</style></head><body>\n${body}\n${nav}\n<script>${runtime}\n${js}\nshow();</script></body></html>`;
    writeFileSync(OUT + file, html.replaceAll(BASE, 'http://127.0.0.1:8800'));
    for (const r of rows) console.log(r.id.padEnd(12), r.path.padEnd(34), 'original controls', r.before, 'missing', r.missing.length, r.missing.slice(0, 6));
    console.log('non-GET requests:', blocked.length ? [...new Set(blocked)] : 'none');
    console.log('page errors:', errors.length ? errors : 'none');
    console.log(file, (html.length / 1024 / 1024).toFixed(2), 'MB');
    return rows;
}

// the finish the owner approved (mk3's skin): big headline with a gradient accent, soft rounded cards
export const BLOG = `
.rs .ly-crumb{font-size:12px;letter-spacing:.14em}
.rs .ly-head{align-items:flex-end;padding-top:18px;margin-bottom:22px}
.rs .ly-h1{font-size:clamp(32px,4.2vw,54px)!important;line-height:1.06!important;letter-spacing:-.04em;font-weight:700}
.rs .ly-h1>em,.rs .ly-h1>span:not(.pp-titlerow),.rs .rs-grad{font-style:normal;background-image:linear-gradient(90deg,var(--acc),var(--vio),var(--fn),var(--grn),var(--acc))!important;background-size:300% 100%!important;-webkit-background-clip:text!important;background-clip:text!important;color:transparent;-webkit-text-fill-color:transparent;padding-bottom:.06em}
.rs .ly-sub{font-size:16px;line-height:1.6;max-width:72ch}
.rs .ly-tl{border-radius:14px;padding:14px 18px;min-width:130px}.rs .ly-tl strong{font-size:26px}
.rs .ly-pn{border-radius:16px}
.rs .ly-lay{gap:16px}
@media (max-width:700px){.rs .ly-crumb,.rs .ly-crumb>span,.rs .ly-crumb span span{display:inline-flex;flex-wrap:wrap;align-items:center;gap:0 6px;line-height:1.8}.rs .ly-h1{font-size:32px!important}.rs .ly-tl{min-width:0}}
`;
