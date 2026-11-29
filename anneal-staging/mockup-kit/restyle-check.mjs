// node restyle-check.mjs file.html [full] : screenshots (dark, light), page overflow at 1500/1180/390, script errors,
// and how many tagged original controls are in each screen of the finished file (and how many are not visible).
import { chromium } from '/Users/genuinebasilnt/projects/learn-rust/web/node_modules/@playwright/test/index.mjs';
const [file, mode] = process.argv.slice(2);
const url = 'file:///Users/genuinebasilnt/projects/learn-rust/docs/mockups/' + file;
const name = file.replace(/^restyle-|\.html$/g, '');
const b = await chromium.launch({ channel: 'chrome' });
const errors = [];
for (const scheme of ['dark', 'light']) {
    const p = await b.newPage({ viewport: { width: 1500, height: 950 }, colorScheme: scheme, reducedMotion: 'reduce' });
    p.on('pageerror', (e) => errors.push(e.message));
    p.on('console', (m) => m.type() === 'error' && errors.push(m.text()));
    await p.goto(url);
    const ids = await p.$$eval('.rs-screen', (s) => s.map((x) => x.id));
    for (const id of ids) {
        await p.goto(url + '#' + id);
        await p.reload();
        await p.waitForTimeout(900);
        await p.screenshot({ path: `shot-${name}-${id}-${scheme}.png` });
        if (mode === 'full') {
            const h = await p.evaluate(() => document.documentElement.scrollHeight);
            await p.screenshot({ path: `shot-${name}-${id}-${scheme}-full.png`, fullPage: true, clip: { x: 0, y: 0, width: 1500, height: Math.min(h, 2600) } });
        }
        if (scheme === 'dark') {
            const c = await p.evaluate((id) => { const all = [...document.getElementById(id).querySelectorAll('[data-orig]')]; const hidden = all.filter((e) => !e.getClientRects().length); return { n: all.length, hidden: hidden.length, which: [...new Set(hidden.map((e) => (e.textContent || e.getAttribute('aria-label') || e.tagName).trim().slice(0, 28)))].slice(0, 14) }; }, id);
            console.log(id, 'tagged originals in file', c.n, '| not visible at 1500 by default', c.hidden, c.hidden ? JSON.stringify(c.which) : '');
            // small decorative strips along the top of a card (the owner wants none): thin coloured ::before/::after,
            // a thicker coloured top border, or an inset top shadow
            const strips = await p.evaluate((id) => {
                const found = new Map();
                for (const e of document.getElementById(id).querySelectorAll('*')) {
                    const r = e.getBoundingClientRect();
                    if (r.width < 90 || r.height < 30) continue;
                    const key = e.tagName.toLowerCase() + '.' + String(e.className?.baseVal ?? e.className).trim().split(/\s+/).join('.');
                    for (const pe of ['::before', '::after']) {
                        const c = getComputedStyle(e, pe);
                        const h = parseFloat(c.height), w = parseFloat(c.width);
                        if (c.content !== 'none' && c.position === 'absolute' && h > 0 && h <= 4 && w >= 20 && parseFloat(c.top) <= 1 && !/rgba\(0, 0, 0, 0\)/.test(c.backgroundColor + c.backgroundImage.replace('none', 'rgba(0, 0, 0, 0)'))) found.set(key + pe, 1);
                    }
                    const c = getComputedStyle(e);
                    if (parseFloat(c.borderTopWidth) >= 2 && c.borderTopColor !== c.borderLeftColor) found.set(key + ' border-top', 1);
                    if (/ 0px [1-4]px 0px 0px inset/.test(c.boxShadow)) found.set(key + ' inset-top', 1);
                }
                return [...found.keys()].slice(0, 12);
            }, id);
            if (strips.length) console.log(id, 'TOP STRIPS', strips);
        }
    }
    await p.close();
}
for (const w of [1500, 1180, 390]) {
    const p = await b.newPage({ viewport: { width: w, height: w < 500 ? 844 : 900 }, colorScheme: 'dark', reducedMotion: 'reduce' });
    p.on('pageerror', (e) => errors.push(w + ' ' + e.message));
    await p.goto(url);
    const ids = await p.$$eval('.rs-screen', (s) => s.map((x) => x.id));
    for (const id of ids) {
        await p.goto(url + '#' + id);
        await p.reload();
        await p.waitForTimeout(700);
        const r = await p.evaluate((id) => {
            const over = document.documentElement.scrollWidth - innerWidth;
            const wide = [];
            if (over > 0) for (const e of document.getElementById(id).querySelectorAll('*')) { const r = e.getBoundingClientRect(); if (r.right > innerWidth + 1 && r.width) { wide.push((e.className?.baseVal ?? e.className) + ' ' + Math.round(r.right)); if (wide.length > 5) break; } }
            return { over, wide };
        }, id);
        console.log(`w${w}`, id, 'overflow', r.over, r.wide.length ? r.wide : '');
        if (w !== 1500) await p.screenshot({ path: `shot-${name}-${id}-w${w}.png` });
    }
    await p.close();
}
console.log('errors', errors.length ? [...new Set(errors)] : 'none');
await b.close();
