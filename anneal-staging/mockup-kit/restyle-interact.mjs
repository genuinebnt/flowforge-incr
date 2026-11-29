// Drives the added toggles on the reading and DSA problem mockups and prints what changed.
import { chromium } from '/Users/genuinebasilnt/projects/learn-rust/web/node_modules/@playwright/test/index.mjs';
const dir = 'file:///Users/genuinebasilnt/projects/learn-rust/docs/mockups/';
const b = await chromium.launch({ channel: 'chrome' });
const E = [];
const open = async (file, id, scheme = 'dark') => {
    const p = await b.newPage({ viewport: { width: 1500, height: 950 }, colorScheme: scheme, reducedMotion: 'reduce' });
    p.on('pageerror', (e) => E.push(file + ' ' + e.message));
    await p.goto(dir + file + '#' + id);
    await p.waitForTimeout(700);
    return p;
};
const say = async (p, what, fn) => console.log(what.padEnd(34), JSON.stringify(await p.evaluate(fn)));

let p = await open('restyle-reading.html', 'learn');
const h = () => p.evaluate(() => document.querySelector('#learn .rd-wrap').getBoundingClientRect().height | 0);
console.log('height full', await h());
await p.click('#learn .rs-skim');
console.log('height skim', await h());
await p.click('#learn .rs-skim');
for (const w of ['N', 'W', 'S']) {
    await p.locator('#learn .rd-set').nth(0).locator('button', { hasText: w }).click();
    await say(p, 'width ' + w + ': article, code, figure', () => ['.rd-art', '.sd-code', 'figure.sd-fig', '.rd-sum'].map((s) => document.querySelector('#learn ' + s).getBoundingClientRect().width | 0).concat(document.querySelector('#learn .sd-checks').getBoundingClientRect().width | 0));
}
await p.locator('#learn .rd-set').nth(1).locator('button', { hasText: 'XL' }).click();
await say(p, 'size XL', () => getComputedStyle(document.querySelector('#learn .rd-sec .sd-md')).fontSize);
await p.locator('#learn .rd-set').nth(1).locator('button', { hasText: 'M' }).click();
await p.click('#learn .rd-focus');
await say(p, 'focus mode side panels', () => document.querySelector('#learn .ly-lp').getClientRects().length);
await p.keyboard.press('f');
await say(p, 'F leaves focus', () => document.querySelector('#learn .ly-lp').getClientRects().length);
await p.locator('#learn .rd-toc a').nth(2).click();
await p.waitForTimeout(900);
await p.screenshot({ path: 'int-read-section.png' });
await p.locator('#learn [data-expand]').first().click();
await p.screenshot({ path: 'int-read-figure.png' });
await p.keyboard.press('Escape');
await p.locator('#learn .sd-q textarea').first().fill('my sample note');
await p.locator('#learn .sd-q .sd-row button').first().click();
await p.locator('#learn .sd-checks').scrollIntoViewIfNeeded();
await p.screenshot({ path: 'int-read-check.png' });
await say(p, 'compare opens', () => document.querySelector('#learn .rs-cmp').getClientRects().length);
await p.close();

p = await open('restyle-reading.html', 'drill', 'light');
await p.click('#drill [data-big]');
await p.screenshot({ path: 'int-drill-big.png' });
await p.click('#drill [data-big]');
await p.click('#drill [data-wide]');
await say(p, 'drill wide: svg width', () => document.querySelector('#drill .sd-svg').getBoundingClientRect().width | 0);
await p.locator('#drill .sd-svg').scrollIntoViewIfNeeded();
await p.screenshot({ path: 'int-drill-wide.png' });
await p.close();

p = await open('restyle-reading.html', 'compare');
await p.locator('#compare [data-jump]').nth(3).click();
await p.waitForTimeout(900);
await p.screenshot({ path: 'int-compare-hld.png' });
await p.locator('#compare .sd-seg button').first().click();
await say(p, 'mark one', () => document.querySelector('#compare .sd-submit .sd-go').textContent);
await p.close();

p = await open('restyle-reading.html', 'brief');
await p.click('#brief .sd-go');
await p.waitForTimeout(300);
await say(p, 'start goes to', () => location.hash);
await p.close();

p = await open('restyle-dsa-problem.html', 'problem');
const shown = () => [...document.querySelectorAll('#problem .pp-sec')].filter((e) => e.getClientRects().length).map((e) => e.dataset.key);
await say(p, 'default sections', shown);
await p.locator('#problem .rs-attempts').scrollIntoViewIfNeeded();
await p.locator('#problem .d-hint').first().click();
await p.click('#problem [data-hist]');
await p.evaluate(() => scrollTo(0, document.querySelector('#problem .rs-attempts').getBoundingClientRect().bottom + scrollY - 880));
await p.screenshot({ path: 'int-dp-attempts.png' });
for (const t of ['Hints', 'Idea', 'Approaches', 'My solutions', 'Tips']) {
    await p.locator('#problem .pp-subnav button', { hasText: t }).click();
    await say(p, 'tab ' + t, shown);
}
await p.locator('#problem .pp-subnav button', { hasText: 'Approaches' }).click();
await p.evaluate(() => scrollTo(0, 0));
await p.screenshot({ path: 'int-dp-approaches.png' });
await p.click('#problem .rs-all');
await say(p, 'all on one page', shown);
await p.click('#problem [data-ft]');
await say(p, 'timer opens', () => document.querySelector('#problem .pp-rail .ft').getClientRects().length);
await p.close();
console.log('errors', E.length ? E : 'none');
await b.close();
