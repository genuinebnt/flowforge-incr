// Progress, Analytics and Settings: tidy spacing only. Analytics shows this machine's containers, kernel and requests,
// so those are replaced with labelled sample values before the page is copied.
import { build, BLOG } from './restyle-lib.mjs';

function decorateCommon() {
    document.querySelector('#root main').classList.add('rs', 'rs-tidy', 'rs-' + location.pathname.slice(1));
}

function decorateProgress() {
    document.querySelector('#root main').classList.add('rs', 'rs-tidy', 'rs-progress');
    // end labels of the readiness chart sit on top of each other when both lines are at the same value
    document.querySelectorAll('.pbox svg').forEach((svg) => {
        const seen = [];
        svg.querySelectorAll('text').forEach((t) => {
            const a = t.getBBox();
            let dy = 0;
            while (seen.some((b) => a.x < b.x + b.width && a.x + a.width > b.x && a.y + dy < b.y + b.height && a.y + dy + a.height > b.y)) dy -= a.height;
            if (dy) t.setAttribute('dy', String(dy));
            seen.push({ x: a.x, y: a.y + dy, width: a.width, height: a.height });
        });
    });
}

function decorateAnalytics() {
    const main = document.querySelector('#root main');
    main.classList.add('rs', 'rs-tidy', 'rs-analytics');
    main.querySelectorAll('.an-tr:not(.th)').forEach((r, i) => {
        if (i >= 8) return r.remove();
        const b = r.querySelector('b');
        if (b) b.textContent = ['sample-api', 'sample-db', 'sample-runner', 'sample-proxy', 'sample-worker', 'sample-cache', 'sample-backup', 'sample-metrics'][i];
        const st = r.querySelector('.an-st');
        if (st) { st.textContent = i < 4 ? 'running' : 'exited'; st.className = 'an-st ' + (i < 4 ? 'running' : 'exited'); }
        const cells = [...r.children];
        cells.slice(2).forEach((c, k) => {
            const text = i < 4 ? ['0.2%', '120MiB', '1MB / 2MB', 'Up 2 days'][k] : ['–', '–', '–', 'Exited (0)'][k];
            const small = c.querySelector('small');
            if (small) small.textContent = text; else c.textContent = text;
            c.removeAttribute('title');
        });
        r.removeAttribute('title');
    });
    const kv = { Host: 'sample-host', OS: 'Sample Linux', Kernel: '6.0.0-sample', CPUs: '4', App: 'v0.1.0 · sample' };
    main.querySelectorAll('.ly-kv>div').forEach((d) => { const k = d.querySelector('span')?.textContent.trim(); if (kv[k]) d.querySelector('b').textContent = kv[k]; });
    main.querySelectorAll('.an-kpi').forEach((k) => { const s = k.querySelector('small'); if (s && /CPUs/.test(s.textContent)) s.textContent = '4 CPUs'; });
    const log = [...main.querySelectorAll('.ly-rp .ly-pn')].find((p) => /live log/i.test(p.textContent));
    if (log) {
        const rows = [...log.querySelectorAll('*')].filter((e) => e.children.length >= 2 && /^(200|304|4\d\d|5\d\d)/.test(e.textContent.trim()) && /(GET|POST)/.test(e.textContent) && ![...e.children].some((c) => /(GET|POST)/.test(c.textContent) && /^\d{3}/.test(c.textContent.trim())));
        const paths = ['/dsa', '/progress', '/tracks', '/settings', '/plan', '/sd'];
        rows.forEach((r, i) => { if (i >= 12) return r.remove(); const c = r.children; c[0].textContent = '200'; c[1].textContent = 'GET ' + paths[i % paths.length]; if (c[2]) c[2].textContent = (i % 5) + 3 + ' ms'; r.removeAttribute('title'); });
    }
    const first = main.querySelector('.ly-tiles .ly-tl:last-child small');
    if (first) first.textContent = 'sample free space';
    const d = main.querySelector('.ly-tiles .ly-tl:last-child strong');
    if (d) d.firstChild.textContent = '42';
    const req = [...main.querySelectorAll('.an-kpi')].find((k) => /requests/i.test(k.textContent));
    if (req) { const s = req.querySelector('strong'); if (s) s.textContent = '1000'; const sm = req.querySelector('small'); if (sm) sm.textContent = 'sample numbers'; }
    main.querySelector('.ly-head').after($el('p', 'rs-note', 'Sample data: machine details, containers, disk, request counts and the log are made up for this mockup. The live page shows the real machine.'));
}

const skin = BLOG + `
/* tidy spacing: one gap, one radius, rows separated by space instead of lines */
.rs-tidy .ly-lay{gap:16px}
.rs-tidy .ly-lp,.rs-tidy .ly-cp,.rs-tidy .ly-rp{row-gap:16px}
.rs-tidy .ly-pn,.rs-tidy .pbox,.rs-tidy .an-kpi,.rs-tidy .st-card{border-radius:16px}
.rs-tidy .ly-pn,.rs-tidy .pbox{padding:22px 24px}
.rs-tidy .ly-cp{display:grid;grid-template-columns:minmax(0,1fr);align-content:start}
.rs-tidy .ly-cp>*{margin:0;min-width:0;max-width:none}
.rs-tidy table{border-collapse:separate;border-spacing:0 3px}
.rs-tidy table th,.rs-tidy table td{border:0!important}
.rs-tidy table tbody td{background:var(--inset);padding-block:9px}.rs-tidy table tbody td:first-child{border-radius:9px 0 0 9px;padding-left:10px}.rs-tidy table tbody td:last-child{border-radius:0 9px 9px 0;padding-right:10px}
.rs-tidy .pr-secs>div,.rs-tidy .ly-kv>div,.rs-tidy .an-tr,.rs-tidy .set-row,.rs-tidy .ly-pn hr{border:0!important}
.rs-progress .ly-lay{grid-template-columns:264px minmax(0,1fr) 330px!important}
.rs-progress .pr-secs>div{padding-block:8px;gap:3px 10px}.rs-progress .pr-secs span,.rs-progress .ly-rp td,.rs-progress .ly-rp [class*=name]{white-space:normal!important;overflow:visible!important;text-overflow:clip!important}
.rs-progress .ly-rp .ly-pn,.rs-progress .ly-rp .pbox{padding:18px 16px}
.rs-analytics .an-kpis,.rs-analytics .an-grid{gap:16px}.rs-analytics .an-tr:not(.th){background:var(--inset);border-radius:9px;margin-bottom:3px;padding-inline:10px}.rs-analytics .an-tr.th{padding-inline:10px}
.rs-settings .ly-cp .ly-pn,.rs-settings .ly-cp section{padding:24px 28px;border-radius:16px}
.rs-note{margin:0 0 14px;padding:10px 14px;border-radius:10px;background:var(--warn-bg);color:var(--warn);font:600 12px/1.5 var(--mono)}
@media (max-width:1250px){.rs-progress .ly-lay{grid-template-columns:240px minmax(0,1fr)!important}}
@media (max-width:900px){.rs-progress .ly-lay{grid-template-columns:minmax(0,1fr)!important}}
@media (max-width:700px){.rs-tidy .ly-pn,.rs-tidy .pbox,.rs-settings .ly-cp section{padding:16px 14px}}
`;

const js = `addEventListener('click',e=>{const b=e.target.closest('.ly-pbar button');if(b)b.closest('main').querySelector('.ly-lay').classList.add('open');if(e.target.closest('.ly-scrim'))e.target.closest('.ly-lay').classList.remove('open')});`;

await build({
    file: 'restyle-more.html',
    title: 'Mockup: Progress, Analytics and Settings',
    screens: [
        { id: 'progress', label: 'Progress', path: '/progress', decorate: decorateProgress },
        { id: 'analytics', label: 'Analytics (sample)', path: '/analytics', decorate: decorateAnalytics },
        { id: 'settings', label: 'Settings', path: '/settings', decorate: decorateCommon },
    ],
    skin,
    js,
});
