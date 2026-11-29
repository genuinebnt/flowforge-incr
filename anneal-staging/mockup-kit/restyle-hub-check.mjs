// Opens every restyled screen at its real path through the local hub, clicks the app header between them, and collects errors.
import { chromium } from '/Users/genuinebasilnt/projects/learn-rust/web/node_modules/@playwright/test/index.mjs';
const hub = 'http://127.0.0.1:8810';
const paths = [
    ['/p/l1-fix-use-after-move', 'exercise'], ['/p/l1-fix-small-struct-copy', 'exercise'], ['/sd/learn/consistent-hashing', 'learn'], ['/sd/learn/caching', 'learn'],
    ['/sd/practice/url-shortener', 'brief'], ['/d/two-sum', 'problem'], ['/d/unique-paths', 'problem'], ['/courses', 'courses'], ['/courses/bustub', 'courses'], ['/courses/bustub/1a-01', 'stage'],
    ['/dsa/plan', 'plan'], ['/dsa/review', 'review'], ['/dsa/calendar', 'calendar'], ['/dsa/graph', 'graph'], ['/dsa/mock', 'mock'], ['/dsa/practice/D1', 'practice'],
    ['/progress', 'progress'], ['/analytics', 'analytics'], ['/settings', 'settings'],
];
const b = await chromium.launch({ channel: 'chrome' });
const p = await b.newPage({ viewport: { width: 1500, height: 950 }, colorScheme: 'dark', reducedMotion: 'reduce' });
const E = [];
const stopped = [];
p.on('pageerror', (e) => E.push(new URL(p.url()).pathname + ' ' + e.message));
p.on('console', (m) => m.type() === 'error' && E.push(new URL(p.url()).pathname + ' console: ' + m.text()));
await p.route('**/*', (r) => (r.request().method() === 'GET' ? r.continue() : (stopped.push(r.request().method() + ' ' + r.request().url()), r.abort())));
const state = () => p.evaluate(() => ({ path: location.pathname, screen: [...document.querySelectorAll('.rs-screen')].find((s) => !s.hidden)?.id || '(live app)', note: !!document.querySelector('.rs-screen:not([hidden]) .rs-sample'), nav: getComputedStyle(document.querySelector('.mocknav') || document.body).display }));
for (const [path, want] of paths) {
    await p.goto(hub + path);
    await p.waitForTimeout(700);
    const s = await state();
    console.log(s.screen === want ? 'ok ' : 'BAD', path.padEnd(32), s.screen, s.note ? '(sample note shown)' : '', 'switcher', s.nav);
}
console.log('--- header clicks');
const click = async (sel, label) => {
    await p.locator('.rs-screen:not([hidden]) ' + sel).first().click();
    await p.waitForTimeout(1100);
    const s = await state();
    console.log('click', label.padEnd(18), '->', s.path.padEnd(24), s.screen);
};
await p.goto(hub + '/dsa/plan');
await p.waitForTimeout(700);
for (const href of ['/dsa/review', '/dsa/calendar', '/dsa/mock', '/dsa/graph', '/dsa/plan']) await click(`.hdr .hd-t2 a[href="${href}"]`, href);
await click('.hdr .hd-areas a[href="/courses"]', 'Courses');
await click('.hdr .hd-areas a[href="/progress"]', 'Progress');
await click('.hdr .hd-t2 a[href="/analytics"]', 'Analytics');
await click('.hdr .hd-t2 a[href="/settings"]', 'Settings');
await click('.hdr .hd-areas a[href="/sd"]', 'System design');
await p.goto(hub + '/dsa/plan');
await p.waitForTimeout(700);
await click('.rs-today .rs-go', 'plan: open problem');
await p.goto(hub + '/sd/practice/url-shortener');
await p.waitForTimeout(700);
await click('.sd-go', 'brief: start');
console.log('non-GET stopped:', stopped.length ? [...new Set(stopped)] : 'none');
console.log('errors', E.length ? [...new Set(E)] : 'none');
await b.close();
