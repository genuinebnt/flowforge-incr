// Drives the graph, practice, mock, course and calendar mockups.
import { chromium } from '/Users/genuinebasilnt/projects/learn-rust/web/node_modules/@playwright/test/index.mjs';
const dir = 'file:///Users/genuinebasilnt/projects/learn-rust/docs/mockups/';
const b = await chromium.launch({ channel: 'chrome' });
const E = [];
const open = async (file, id, scheme = 'dark', vp = { width: 1500, height: 950 }) => {
    const p = await b.newPage({ viewport: vp, colorScheme: scheme, reducedMotion: 'reduce' });
    p.on('pageerror', (e) => E.push(file + ' ' + e.message));
    await p.goto(dir + file + '#' + id);
    await p.waitForTimeout(900);
    return p;
};
const say = async (p, what, fn, arg) => console.log(what.padEnd(36), JSON.stringify(await p.evaluate(fn, arg)));

let p = await open('restyle-dsa-tools.html', 'graph');
const g = () => ({ ...document.querySelector('#graph .rs-gsvg').dataset, lines: document.querySelectorAll('#graph .rs-gsvg line').length, nodes: document.querySelectorAll('#graph .rs-gsvg [data-n]').length });
const overlaps = () => { const r = [...document.querySelectorAll('#graph .rs-gsvg text')].map((t) => t.getBoundingClientRect()); let n = 0; for (let i = 0; i < r.length; i++) for (let j = i + 1; j < r.length; j++) if (r[i].left < r[j].right - 2 && r[i].right > r[j].left + 2 && r[i].top < r[j].bottom - 3 && r[i].bottom > r[j].top + 3) n++; return n; };
await say(p, 'default', g);
await say(p, 'default overlapping label pairs', overlaps);
for (let i = 0; i < 2; i++) await p.locator('#graph .gr-ctl button').nth(0).click();
await say(p, 'zoomed twice', g);
await say(p, 'zoomed overlapping label pairs', overlaps);
await p.screenshot({ path: 'int-graph-zoom.png' });
for (let i = 0; i < 2; i++) await p.locator('#graph .gr-ctl button').nth(0).click();
await say(p, 'zoomed four times', g);
await p.screenshot({ path: 'int-graph-zoom4.png' });
await p.locator('#graph .gr-ctl button', { hasText: 'Fit view' }).click();
await say(p, 'fit view', g);
const dot = await p.evaluate(() => { const r = document.querySelector('#graph .rs-gsvg circle').getBoundingClientRect(); return [r.x + r.width / 2, r.y + r.height / 2]; });
await p.mouse.move(...dot);
await p.waitForTimeout(200);
await say(p, 'hover a node', g);
await p.mouse.down();
await p.mouse.up();
await say(p, 'click: inspector', () => document.querySelector('#graph .rs-insp').innerText.slice(0, 80));
await p.screenshot({ path: 'int-graph-click.png' });
await p.keyboard.press('Escape');
await p.locator('#graph .gr-legend button', { hasText: 'Trees' }).click();
await say(p, 'legend: hide Trees', g);
await p.locator('#graph .gr-legend button', { hasText: 'Trees' }).click();
await p.locator('#graph .gr-legend button', { hasText: 'asked by a company' }).click();
await say(p, 'legend: hide asks links', g);
await p.locator('#graph .gr-legend button', { hasText: 'asked by a company' }).click();
await p.fill('#graph .gr-find input', 'tree');
await say(p, 'find "tree"', g);
await p.fill('#graph .gr-find input', '');
await p.getByRole('radio', { name: 'My progress' }).click();
await say(p, 'my progress key visible', () => document.querySelector('#graph .rs-statekey').getClientRects().length);
await p.getByRole('radio', { name: 'Pattern' }).click();
for (const [k, n] of [['s', 'looks like'], ['p', 'path'], ['l', 'start']]) {
    await p.locator('#graph .gr-modes button').nth({ l: 0, s: 1, p: 2 }[k]).click();
    await say(p, 'mode ' + n, () => [...document.querySelector('#graph .ly-lp').children].filter((e) => e.getClientRects().length).map((e) => e.innerText.replace(/\n/g, ' ').slice(0, 50)).slice(1, 3));
}
await p.locator('#graph .gr-modes button').nth(2).click();
await p.locator('#graph .rs-mode[data-mode=path] button', { hasText: 'Pick two' }).click();
for (const i of [0, 9]) {
    const at = await p.evaluate((i) => { const r = document.querySelectorAll('#graph .rs-gsvg circle')[i * 7].getBoundingClientRect(); return [r.x + r.width / 2, r.y + r.height / 2]; }, i);
    await p.mouse.move(...at);
    await p.mouse.down();
    await p.mouse.up();
}
await say(p, 'path picked', () => document.querySelector('#graph .rs-mode[data-mode=path] .gr-h').textContent);
await p.screenshot({ path: 'int-graph-path.png' });
await p.close();

p = await open('restyle-dsa-tools.html', 'practice');
const h = () => document.documentElement.scrollHeight;
const vis = () => [...document.querySelectorAll('#practice .d-prow')].filter((e) => e.getClientRects().length).length;
await say(p, 'rows in page / visible by default', () => [document.querySelectorAll('#practice .d-prow').length, [...document.querySelectorAll('#practice .d-prow')].filter((e) => e.getClientRects().length).length]);
await say(p, 'height folded (live was 14552)', h);
await p.locator('#practice [data-all=open]').click();
await say(p, 'height all open', h);
await say(p, 'row heights (min, max)', () => { const a = [...document.querySelectorAll('#practice .d-prow')].map((r) => Math.round(r.getBoundingClientRect().height)); return [Math.min(...a), Math.max(...a)]; });
await say(p, 'row parts missing', () => [...document.querySelectorAll('#practice .d-prow')].filter((r) => !['.d-st', '.d-pnum', '.d-ptitle', '.d-pext', '.d-ins', '.d-bdg.lv', '.pl-tags', '.d-pmeta', '.d-cos .d-co', '.d-acts button'].every((s) => r.querySelector(s)?.getClientRects().length)).length);
await p.evaluate(() => scrollTo(0, 2200));
await p.waitForTimeout(300);
await say(p, 'scrolled: filters and bar on screen', () => ['.ly-lp', '.rs-groupbar'].map((s) => { const r = document.querySelector('#practice ' + s).getBoundingClientRect(); return Math.round(r.top); }));
await p.screenshot({ path: 'int-practice-scrolled.png' });
await p.locator('#practice .fchip', { hasText: 'Hard' }).click();
await say(p, 'filter Hard: visible rows', vis);
await p.locator('#practice .fchip', { hasText: 'Hard' }).click();
await p.locator('#practice [data-all=shut]').click();
await say(p, 'fold all: visible rows', vis);
await p.evaluate(() => scrollTo(0, 0));
await p.screenshot({ path: 'int-practice-folded.png' });
await p.locator('#practice .d-th').nth(3).click();
await say(p, 'open group 4: visible rows', vis);
await p.selectOption('#practice .rs-groupbar select', 'rs-t7');
await say(p, 'jump opens group 8', () => !document.getElementById('rs-t7').classList.contains('rs-shut'));
await p.close();

p = await open('restyle-dsa-tools.html', 'mock');
await p.locator('#mock .mi-pc').nth(2).click();
await say(p, 'preset summary', () => document.querySelector('#mock [data-sum]').textContent);
await p.click('#mock .rs-more');
await say(p, 'settings open', () => document.querySelector('#mock .rs-settings').getClientRects().length);
await p.screenshot({ path: 'int-mock-open.png', fullPage: true });
for (const i of [1, 2, 3, 0]) {
    await p.locator('#mock .mi-tabs button').nth(i).click();
    await say(p, 'tab ' + i, () => [...document.querySelector('#mock .ly-cp').children].filter((e) => !e.classList.contains('mi-tabs') && e.getClientRects().length).map((e) => e.innerText.replace(/\n/g, ' ').slice(0, 50))[0]);
    if (i === 3) await p.screenshot({ path: 'int-mock-clock.png' });
}
await p.close();

p = await open('restyle-courses-plan.html', 'calendar');
const days = () => [...document.querySelectorAll('#calendar .c-day')].filter((e) => e.getClientRects().length).length;
await say(p, 'calendar days shown', days);
await p.click('#calendar .rs-earlier');
await say(p, 'earlier weeks opened', days);
await p.goto(dir + 'restyle-courses-plan.html#stage');
await p.waitForTimeout(500);
await p.locator('#stage [data-jump=tests]').click();
await p.waitForTimeout(900);
await say(p, 'stage jump to tests, scrollY', () => Math.round(scrollY));
await p.screenshot({ path: 'int-stage-tests.png' });
await p.close();
console.log('errors', E.length ? E : 'none');
await b.close();
