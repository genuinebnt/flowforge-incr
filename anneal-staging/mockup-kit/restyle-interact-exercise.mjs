// Drives every added toggle on the exercise mockup and prints what changed.
import { chromium } from '/Users/genuinebasilnt/projects/learn-rust/web/node_modules/@playwright/test/index.mjs';
const url = 'file:///Users/genuinebasilnt/projects/learn-rust/docs/mockups/restyle-exercise.html';
const scheme = process.argv[2] || 'dark';
const b = await chromium.launch({ channel: 'chrome' });
const p = await b.newPage({ viewport: { width: 1500, height: 950 }, colorScheme: scheme, reducedMotion: 'reduce' });
const E = [];
p.on('pageerror', (e) => E.push(e.message));
await p.goto(url);
await p.waitForTimeout(800);
const shot = (n) => p.screenshot({ path: `int-ex-${n}-${scheme}.png` });
const say = async (what, fn) => console.log(what.padEnd(40), JSON.stringify(await p.evaluate(fn)));
const box = '#exercise ';
for (const v of ['explorer', 'search', 'outline', 'help', 'settings']) {
    await p.click(box + `.vs-act button[data-view=${v}]`);
    if (v === 'search') await p.fill(box + '.vs-sin', 'batch');
    await say('view ' + v, () => [...document.querySelectorAll('#exercise .pane.l > *')].filter((e) => e.getClientRects().length).map((e) => e.dataset.view || e.className.slice(0, 12)));
    await shot(v);
}
await p.click(box + '.vs-act button[data-view=help]');
await say('help levels open at first', () => [...document.querySelectorAll('#exercise .vs-lvl')].map((d) => d.open));
for (const s of await p.$$(box + '.vs-lvl summary')) await s.click();
await shot('help-open');
await p.click(box + '.vs-act button[data-view=outline]');
await p.click(box + '.vs-sym[data-line="28"]');
await say('outline jump: crumb, status', () => [document.querySelector('#exercise .vs-crumb button').textContent, document.querySelector('#exercise .sb-pos').textContent]);
await p.click(box + '.vs-act button[data-view=exercise]');
for (const i of [1, 2, 3, 0]) {
    await p.locator(box + '.pane.l > .tabs button').nth(i).click();
    await say('left tab ' + i, () => [...document.querySelectorAll('#exercise .pane.l > .pbody')].filter((e) => e.getClientRects().length).map((e) => e.innerText.slice(0, 40)));
}
await p.locator(box + '.lay button').nth(0).click();
await say('hide left panel', () => document.querySelector('#exercise .pane.l').getClientRects().length);
await p.locator(box + '.lay button').nth(2).click();
await say('hide right panel; code width', () => [document.querySelector('#exercise .pane.r').getClientRects().length, Math.round(document.querySelector('#exercise .pane.c').getBoundingClientRect().width)]);
await shot('zen');
await p.locator(box + '.lay button').nth(0).click();
await p.locator(box + '.lay button').nth(2).click();
await say('code width, all panels', () => Math.round(document.querySelector('#exercise .pane.c').getBoundingClientRect().width));
await p.locator(box + '.lay button').nth(1).click();
await say('hide bottom', () => document.querySelector('#exercise .console').getClientRects().length);
await p.keyboard.press('Meta+j');
await say('cmd-J shows bottom', () => document.querySelector('#exercise .console').getClientRects().length);
await p.click(box + '[data-wrap].vs-tool');
await p.waitForTimeout(200);
await say('wrap: gutter rows match lines', () => { const h = document.querySelector('#exercise .vs-lib'); const l = [...h.querySelectorAll('.cm-line')]; const g = [...h.querySelectorAll('.cm-lineNumbers .cm-gutterElement')].slice(1); const off = l.map((x, i) => Math.abs(x.getBoundingClientRect().top - g[i].getBoundingClientRect().top)); return { lines: l.length, tallest: Math.max(...l.map((x) => x.offsetHeight)), worstOffsetPx: Math.max(...off), hscroll: h.querySelector('.cm-scroller').scrollWidth - h.querySelector('.cm-scroller').clientWidth }; });
await shot('wrap');
await p.click(box + '[data-wrap].vs-tool');
await p.keyboard.press('Meta+f');
await p.keyboard.type('batch');
await say('find count', () => document.querySelector('#exercise .vs-find span').textContent);
await p.keyboard.press('Enter');
await p.keyboard.press('Enter');
await say('find next x2', () => document.querySelector('#exercise .vs-find span').textContent);
await shot('find');
await p.keyboard.press('Escape');
await p.locator(box + '.ftab').nth(2).click();
await p.waitForTimeout(200);
await say('tests tab', () => [...document.querySelectorAll('#exercise .pane.c .edit-host')].filter((e) => e.getClientRects().length).map((e) => e.dataset.file + ' ' + e.innerText.slice(0, 40)));
await shot('tests-tab');
await p.locator(box + '.vs-x').nth(1).click();
await say('close tests tab', () => [...document.querySelectorAll('#exercise .ftab')].map((t) => t.dataset.file + ':' + !!t.getClientRects().length));
await p.click(box + '.vs-act button[data-view=explorer]');
await p.click(box + '.vs-file[data-open=tests]');
await say('explorer reopens it', () => [...document.querySelectorAll('#exercise .ftab')].map((t) => t.dataset.file + ':' + !!t.getClientRects().length));
await p.click(box + '.vs-file[data-open=lib]');
for (const t of ['Test results', 'Compiler', 'Output', 'Timeline']) {
    await p.locator(box + '.console-tabs button', { hasText: t }).click();
    await say('bottom ' + t, () => [...document.querySelectorAll('#exercise .console [data-bbody]')].filter((e) => e.getClientRects().length).map((e) => e.innerText.slice(0, 60)));
}
await p.locator(box + '.console-tabs button', { hasText: 'Test results' }).click();
await p.click(box + '[data-sample]');
await shot('sample-results');
await p.click(box + '[data-sample]');
await p.locator(box + '.console-tabs button', { hasText: 'Problems' }).click();
await p.locator(box + '.vs-prob').nth(2).click();
await say('problem row jumps', () => document.querySelector('#exercise .sb-pos').textContent);
await p.click(box + '[data-ft]');
await say('timer opens', () => document.querySelector('#exercise .pane.r .ft').getClientRects().length);
await shot('timer');
await p.click(box + '[data-ft]');
await p.keyboard.press('F1');
await shot('commands');
await p.click(box + '[data-cmd=help]');
await say('command opens help', () => document.querySelector('#exercise .vs-view[data-view=help]').getClientRects().length);
await p.setViewportSize({ width: 390, height: 844 });
await p.reload();
await p.waitForTimeout(700);
for (const [i, n] of ['problem', 'code', 'tests'].entries()) {
    await p.locator(box + '.ws-tabs button').nth(i).click();
    await p.waitForTimeout(250);
    await say('phone ' + n + ': panes shown, overflow', () => [[...document.querySelectorAll('#exercise .ws > .pane')].filter((e) => e.getClientRects().length).map((e) => e.className), document.documentElement.scrollWidth - innerWidth]);
    await p.screenshot({ path: `int-ex-phone-${n}-${scheme}.png`, fullPage: true });
}
console.log('errors', E.length ? E : 'none');
await b.close();
