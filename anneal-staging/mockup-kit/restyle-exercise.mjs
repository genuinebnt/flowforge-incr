// The Rust exercise screen as a mini VS Code, made from the live /p/{id} page.
import { build, BASE } from './restyle-lib.mjs';

const ID = 'l1-fix-use-after-move';
const get = async (u) => (await fetch(BASE + u)).json();
const prob = await get('/api/problems/' + ID);
const cook = async (id) => { const d = await get('/api/cookbook/pages/' + id); return { id, title: String(d.page.title).replace(/`/g, ''), lede: String(d.page.lede || '').replace(/`/g, '') }; };
const help = [
    { name: 'Related', what: 'The idea behind the problem. No code for your case.', pages: [await cook('rust-ownership-borrowing-qa'), await cook('ref-patterns')] },
    { name: 'Similar', what: 'The same technique, worked on different code.', pages: [await cook('borrowck-patterns'), await cook('std-mem-replace-take-swap-forget')] },
    { name: 'Exact', what: 'A worked solution of this exercise. It gives the answer away.', pages: [] },
];
const symbols = [];
prob.starter.split('\n').forEach((l, i) => {
    let m;
    if ((m = l.match(/^\s*(?:pub )?struct (\w+)/))) symbols.push({ k: 'struct', n: m[1], line: i + 1, d: 0 });
    else if ((m = l.match(/^\s*(?:pub )?fn (\w+)/))) symbols.push({ k: 'fn', n: m[1], line: i + 1, d: 0 });
    else if ((m = l.match(/^ {4}pub (\w+):/))) symbols.push({ k: 'field', n: m[1], line: i + 1, d: 1 });
});
const starterLines = prob.starter.replace(/\n$/, '').split('\n').length;

async function prepare(page) {
    await page.waitForSelector('.cm-line');
    await page.waitForSelector('.cm-lintRange-error', { timeout: 60000 });
    await page.waitForTimeout(1500);
    const lines = await page.locator('.edit-host:not([hidden]) .cm-line').count();
    // the real rust-analyzer messages, read from its own hover cards
    const found = new Map();
    const marks = await page.$$('.cm-lintRange-error');
    for (let pass = 0; pass < 4 && found.size < marks.length; pass++) {
        for (const s of marks) {
            await page.mouse.move(0, 0);
            await page.waitForTimeout(700);
            await s.hover();
            await page.waitForTimeout(1800);
            const text = await page.evaluate(() => [...document.querySelectorAll('.cm-tooltip')].map((t) => t.innerText).join('\n'));
            for (const m of text.matchAll(/error\[(E\d+)\]\s+([^\n]+)\n+(\d+)/g)) found.set(m[2] + m[3], { code: m[1], msg: m[2].replace(/`/g, ''), line: Number(m[3]) });
        }
    }
    if (found.size < marks.length) throw new Error('read only ' + found.size + ' of ' + marks.length + ' rust-analyzer messages');
    await page.mouse.move(0, 0);
    await page.mouse.click(5, 400);
    await page.waitForTimeout(800);
    const x = { lines, diags: [...found.values()].sort((a, b) => a.line - b.line), left: {}, files: {}, cons: {} };
    const leftTabs = page.locator('.pane.l .tabs [role=tab]');
    for (const [i, k] of [[1, 'hints'], [2, 'solution'], [3, 'related']]) {
        await leftTabs.nth(i).click();
        await page.waitForTimeout(250);
        x.left[k] = await page.locator('.pane.l .pbody').innerHTML();
    }
    await leftTabs.nth(0).click();
    for (const [name, k] of [['tests.rs', 'tests'], ['main.rs', 'main']]) {
        await page.locator('.ftab', { hasText: name }).click();
        await page.waitForTimeout(900);
        x.files[k] = await page.locator('.pane.c .edit-host:not([hidden])').innerHTML();
    }
    await page.locator('.ftab', { hasText: 'src/lib.rs' }).click();
    await page.waitForTimeout(500);
    await page.locator('.pane.c .ftabs .tools button', { hasText: 'Aa' }).click();
    await page.waitForTimeout(400);
    x.aa = await page.evaluate(() => { const b = [...document.querySelectorAll('.pane.c .ftabs .tools button')].find((e) => e.textContent.trim() === 'Aa'); const host = b.parentElement; const pop = [...host.children].find((c) => c !== b); return pop ? pop.innerHTML : ''; });
    await page.locator('.pane.c .ftabs .tools button', { hasText: 'Aa' }).click();
    await page.keyboard.press('Escape');
    await page.waitForTimeout(300);
    await page.locator('.lay button').nth(1).click();
    await page.waitForSelector('.console-body');
    for (const k of ['Output', 'Timeline', 'Compiler']) {
        await page.locator('.console-tabs button', { hasText: k }).click();
        await page.waitForTimeout(250);
        x.cons[k] = await page.locator('.console-body').innerHTML();
    }
    await page.mouse.move(0, 0);
    await page.evaluate(() => document.activeElement?.blur());
    await page.waitForTimeout(400);
    console.log('editor lines rendered', lines, 'of', starterLines, '| rust-analyzer messages read', x.diags.length);
    return x;
}

function decorate({ extra: x, help, symbols }) {
    const q = (s, r = document) => r.querySelector(s);
    const main = q('#root main');
    main.classList.add('vs');
    const ws = q('.ws'), left = q('.pane.l'), center = q('.pane.c'), right = q('.pane.r');
    const ico = (d) => `<svg viewBox="0 0 20 20" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round">${d}</svg>`;
    const acts = [
        ['exercise', 'Exercise', '<path d="M5 3h8l3 3v11H5z"/><path d="M8 9h5M8 12h5"/>'],
        ['explorer', 'Files', '<path d="M3 6h5l2 2h7v8H3z"/>'],
        ['search', 'Search', '<circle cx="9" cy="9" r="5"/><path d="m13 13 4 4"/>'],
        ['outline', 'Outline', '<path d="M4 5h4M8 10h8M8 15h8M4 10h.01M4 15h.01M11 5h5"/>'],
        ['help', 'Stuck?', '<circle cx="10" cy="10" r="7"/><path d="M8 8a2 2 0 1 1 3 1.7c-.7.4-1 .8-1 1.6M10 14.2h.01"/>'],
        ['settings', 'Editor', '<path d="M3 6h9M15 6h2M3 14h2M8 14h9"/><circle cx="13.5" cy="6" r="1.7"/><circle cx="6.5" cy="14" r="1.7"/>'],
    ];
    ws.prepend($el('nav', 'vs-act', acts.map(([k, l, d]) => `<button type="button" data-view="${k}" class="${k === 'exercise' ? 'on' : ''}" title="${l}">${ico(d)}<span>${l}</span></button>`).join(''), { 'aria-label': 'Views (proposed)' }));

    /* side views */
    const view = (k, head, body) => $el('div', 'vs-view', `<header><h3>${head}</h3><span class="rs-tag">proposed</span></header><div class="vs-vbody">${body}</div>`, { 'data-view': k, hidden: '' });
    const file = (k, name, note, state) => `<button type="button" class="vs-file${state ? ' ' + state : ''}" data-open="${k}"${state === 'locked' ? ' disabled' : ''}><i></i><span>${name}</span><small>${note}</small></button>`;
    left.append(view('explorer', 'Explorer', `<p class="vs-dir">fix-use-after-move</p>${file('lib', 'src/lib.rs', 'yours')}${file('main', 'src/bin/scratch.rs', 'scratch')}${file('tests', 'tests/visible.rs', 'read-only')}${file('', 'tests/hidden.rs', 'after a solve', 'locked')}${file('', 'solution.rs', 'when unlocked', 'locked')}<p class="vs-note">A fixed set of files: nothing can be created, renamed or deleted, because there is no file system.</p>`));
    left.append(view('search', 'Search the files', `<input class="vs-sin" type="search" placeholder="batch, unwrap_or, tests…" aria-label="Search the exercise files"><div class="vs-sres"></div><p class="vs-note">Hidden tests and the solution are never searched while locked.</p>`));
    left.append(view('outline', 'Outline of lib.rs', symbols.map((s) => `<button type="button" class="vs-sym d${s.d}" data-line="${s.line}" data-name="${s.k === 'fn' ? 'fn ' : s.k === 'struct' ? 'struct ' : ''}${s.n}"><em class="k-${s.k}">${s.k}</em><span>${s.n}</span><small>${s.line}</small></button>`).join('') + '<p class="vs-note">Read from the starter file for this mockup. The app would ask rust-analyzer for document symbols (not tried).</p>'));
    left.append(view('help', 'Stuck? Help from the Cookbook', `<p class="vs-lead">Open only as far as you need. All three start closed.</p>` + help.map((h, i) => `<details class="vs-lvl l${i + 1}" data-add><summary><b>${i + 1}</b><span>${h.name}</span></summary><div><p>${h.what}</p>${h.pages.map((p) => `<a href="/cookbook/p/${p.id}" data-add><strong>${$esc(p.title)}</strong><small>${$esc(p.lede.length > 96 ? p.lede.slice(0, 96).replace(/\s+\S*$/, '') + '…' : p.lede)}</small></a>`).join('') || '<p class="vs-empty">No Cookbook page is mapped to this exercise as its exact solution yet. This is the place it would open. Whether opening it marks the attempt assisted is undecided.</p>'}</div></details>`).join('') + '<p class="vs-note">The choice of pages for each level was made by hand for this mockup.</p>'));
    left.append(view('settings', 'Editor settings', `<label class="vs-set"><span>Wrap long lines</span><input type="checkbox" data-wrapbox></label><label class="vs-set"><span>Relative line numbers<small>later</small></span><input type="checkbox" disabled></label><label class="vs-set"><span>Minimap<small>later</small></span><input type="checkbox" disabled></label><h4>Today's settings (the Aa popover)</h4><div class="vs-aa">${x.aa}</div>`));
    const pbody = q('.pbody', left);
    q('.stack', pbody)?.insertBefore($el('button', 'vs-stuck', '<b>Stuck?</b><span>Help from the Cookbook, in three closed steps</span><i class="rs-tag">proposed</i>', { type: 'button', 'data-goview': 'help' }), q('.stack', pbody).children[3] || null);
    for (const k of ['hints', 'solution', 'related']) left.append($el('div', 'pbody vs-ltab', x.left[k], { 'data-ltab': k, hidden: '' }));

    /* editor group */
    const tools = q('.ftabs .tools', center);
    tools.prepend($el('button', 'vs-tool', 'Find <kbd>⌘F</kbd>', { type: 'button', 'data-find': '' }), $el('button', 'vs-tool', 'Wrap', { type: 'button', 'data-wrap': '', 'aria-pressed': 'false' }));
    const tabs = [...center.querySelectorAll('.ftab')];
    tabs.forEach((t) => {
        const k = /lib/.test(t.textContent) ? 'lib' : /main/.test(t.textContent) ? 'main' : 'tests';
        t.dataset.file = k;
        if (k !== 'lib') t.append($el('span', 'vs-x', '×', { role: 'button', title: 'Close tab (⌥W)', 'data-close': k }));
    });
    const gbar = q('.gbar', center);
    const fp = q('.fp', gbar);
    [...fp.children].forEach((s, i) => { if (i > 0 && !/crates|std only/.test(s.textContent)) s.classList.add('vs-moved'); });
    fp.insertBefore($el('span', 'vs-crumb', '<i>›</i><button type="button" data-goview="outline">fn describe</button>'), fp.children[1]);
    const host = [...center.querySelectorAll('.edit-host')][0];
    for (const k of ['tests', 'main']) {
        const h = $el('div', 'edit-host vs-extra', x.files[k], { 'data-file': k, hidden: '' });
        center.insertBefore(h, q('.statusb', center));
    }
    host.dataset.file = 'lib';
    host.classList.add('vs-lib');
    center.insertBefore($el('div', 'vs-find', '<input type="search" placeholder="Find" aria-label="Find in file"><span>0 of 0</span><button type="button" data-prev title="Previous match">↑</button><button type="button" data-next title="Next match">↓</button><button type="button" data-fclose title="Close">×</button>', { hidden: '' }), host);
    const status = q('.statusb', center);
    const pos = q('.sb-pos', status);
    [['Vim off', ''], ['Wrap off', 'data-wrap'], ['Spaces 4', ''], ['edition 2021', ''], ['Rust', '']].forEach(([t, a]) => status.insertBefore($el(a ? 'button' : 'span', 'si vs-si', t, a ? { type: 'button', [a]: '' } : {}), pos.nextSibling));

    /* bottom panel */
    const cons = q('.console', center);
    const ctabs = q('.console-tabs', cons);
    ctabs.prepend($el('button', 'on', `Problems <em>${x.diags.length}</em>`, { type: 'button', 'data-btab': 'problems' }), $el('button', '', 'Test results', { type: 'button', 'data-btab': 'results' }));
    [...ctabs.querySelectorAll('[data-orig]')].forEach((b) => { b.classList.remove('on'); b.dataset.otab = b.textContent.trim().split(/\s/)[0]; });
    const body = q('.console-body', cons);
    const rows = x.diags.map((d) => `<button type="button" class="vs-prob" data-line="${d.line}"><i></i><span>${$esc(d.msg)}</span><code>${d.code}</code><small>src/lib.rs:${d.line}</small></button>`).join('');
    cons.append($el('div', 'console-body vs-b', `${rows}<p class="vs-note">Read from the live rust-analyzer session when this mockup was captured. Click a row to jump to the line.</p>`, { 'data-bbody': 'problems' }));
    const names = [...right.querySelectorAll('.tcase-h .nm')].map((e) => e.textContent.trim());
    cons.append($el('div', 'console-body vs-b', `<div class="vs-resbar"><span data-res-label>Not run yet. ${names.length} visible tests.</span><button type="button" data-sample>Preview a sample result</button></div><pre class="vs-res" data-res>${names.map((n) => 'test ' + n + ' ... not run').join('\n')}</pre><span class="rs-tag">proposed text view of the last run</span>`, { 'data-bbody': 'results', hidden: '' }));
    for (const k of ['Output', 'Timeline']) cons.append($el('div', 'console-body vs-b', x.cons[k], { 'data-bbody': k, hidden: '' }));
    body.dataset.bbody = 'Compiler';
    body.classList.add('vs-origbody');

    /* tests panel: the timer starts as one row */
    const ft = q('.ft', right);
    if (ft) right.insertBefore($el('div', 'vs-ftrow', '<span>Focus</span><b>25:00</b><button type="button" data-ft aria-expanded="false">Open the timer</button><i class="rs-tag">proposed</i>'), ft);

    /* command list */
    const cmds = [['Run tests', '⌘↵', ''], ['Format file', '⇧⌥F', ''], ['Find in file', '⌘F', 'find'], ['Go to symbol', '⇧⌘O', 'outline'], ['Search the files', '⇧⌘F', 'search'], ['Toggle line wrap', '⌥Z', 'wrap'], ['Stuck? Help from the Cookbook', '', 'help'], ['Show problems', '', 'problems']];
    main.append($el('div', 'vs-cmd', `<div><input type="text" placeholder="Editor commands" aria-label="Editor command"><ul>${cmds.map(([n, k, a]) => `<li><button type="button" data-cmd="${a}"${a ? '' : ' disabled title="Needs the real app"'}><span>${n}</span><kbd>${k}</kbd></button></li>`).join('')}</ul><span class="rs-tag">proposed list, ⇧⌘P or F1</span></div>`, { hidden: '' }));
    main.append($el('p', 'vs-honest', 'Mockup: static copy. All lines were rendered at capture (the real editor draws only visible ones). Nothing is live.'));
}

const skin = `
/* ---- mini VS Code: rounded panels with gaps in place of divider lines ---- */
.vs .subbar{height:52px;border:0;background:var(--bg);padding:0 14px}
.vs .subbar .vr{display:none}
.vs .ws{--side:284px;--rightw:264px;grid-template-columns:52px var(--side) minmax(0,1fr) var(--rightw)!important;gap:8px;padding:0 10px 6px;height:calc(100vh - 58px - 52px - 34px);min-height:620px;background:var(--bg)}
.vs .ws>.pane{border:0;border-radius:14px;overflow:hidden;background:var(--panel)}
.vs .ws>.pane.c{background:var(--inset)}
.vs .ftabs{overflow:visible;padding:4px 10px 0 4px;border:0;height:42px;gap:8px}
.vs .ftab-list{gap:2px}
.vs .ftab{border:0!important;border-radius:9px 9px 0 0;padding:0 12px}.vs .ftab.on{background:var(--bg);box-shadow:none!important}.vs .ftab.on::before,.vs .ftab.on::after{display:none!important}
.vs .ftab small{display:none}
.vs-x{margin-left:8px;padding:0 4px;border-radius:4px;color:var(--dim);font-size:14px}.vs-x:hover{background:var(--raise);color:var(--fg)}
.vs .ftabs .tools{gap:8px}
.vs-tool,.vs .ftabs .tools .vs-tool{height:28px;padding:0 9px;border-radius:7px;font:600 12px var(--mono);color:var(--mut);white-space:nowrap}.vs-tool:hover,.vs-tool.on{background:var(--raise);color:var(--fg)}.vs-tool kbd{display:none}
.vs .tools .ebtn kbd{display:none}
.vs .gbar{border:0;background:var(--bg)}.vs .gbar .fp{gap:10px;white-space:nowrap;overflow:hidden}.vs-moved{display:none}
.vs-crumb{display:inline-flex;gap:8px;align-items:center}.vs-crumb i{font-style:normal;color:var(--dim)}.vs-crumb button{color:var(--fn);font:inherit}
.vs .edit-host{background:var(--bg)}.vs .edit-host>*{flex:1;min-width:0;min-height:0}
.vs .cm-editor{height:100%!important}.vs .cm-scroller{overflow:auto!important}
.vs-wrap .cm-content{white-space:pre-wrap!important;overflow-wrap:anywhere;flex-shrink:1!important;min-width:0!important;width:0}.vs-wrap .cm-line{white-space:pre-wrap!important}.vs-wrap .cm-gutterElement{flex:none}.vs-wrap .cm-gutters,.vs-wrap .cm-gutter{height:auto!important}
.vs .cm-line.vs-flash{background:color-mix(in oklab,var(--acc) 20%,transparent)!important}
::highlight(vs-find){background:color-mix(in oklab,var(--warn) 38%,transparent)}::highlight(vs-cur){background:var(--warn);color:var(--on-acc)}
.vs-find{position:absolute;right:16px;top:80px;z-index:30;display:flex;gap:4px;align-items:center;padding:6px;border-radius:10px;background:var(--panel);box-shadow:0 10px 30px -10px var(--shadow),0 0 0 1px var(--line)}
.vs .pane.c{position:relative}
.vs-find input{width:190px;height:30px;padding:0 10px;border:0;border-radius:7px;background:var(--inset);color:var(--fg);font:13px var(--mono)}.vs-find span{min-width:62px;text-align:center;font:500 12px var(--mono);color:var(--dim)}.vs-find button{width:28px;height:28px;border-radius:7px;color:var(--mut)}.vs-find button:hover{background:var(--raise)}
.vs .statusb{border:0;background:var(--panel);gap:2px;height:30px;overflow:hidden}.vs .statusb .sb-pos{margin-left:auto}.vs .statusb .vs-si{color:var(--dim)}
.vs .console{border:0;height:220px!important;background:var(--panel);margin-top:2px}
.vs .console-bar{border:0}.vs .console-sum{display:none}
.vs .console-tabs{gap:2px;align-items:center}.vs .console-tabs button{height:28px;padding:0 10px;border:0!important;border-radius:7px;margin:0}.vs .console-tabs button.on{background:var(--inset);color:var(--fg)}
.vs .console-tabs em{font-style:normal;margin-left:3px;padding:0 6px;border-radius:999px;background:var(--bad-bg);color:var(--bad)}
.vs .console-toggle{margin-left:auto}
.vs .console-body{padding:4px 12px 12px;overflow:auto}
.vs [data-bbody][hidden]{display:none!important}
.vs-prob{display:grid;grid-template-columns:10px minmax(0,1fr) auto auto;gap:12px;align-items:center;width:100%;padding:8px 10px;border-radius:9px;text-align:left;color:var(--fg)}.vs-prob:hover{background:var(--raise)}
.vs-prob i{width:9px;height:9px;border-radius:50%;background:var(--bad)}.vs-prob span{font:500 12.5px/1.45 var(--mono)}.vs-prob code{font:600 12px var(--mono);color:var(--bad)}.vs-prob small{font:500 12px var(--mono);color:var(--dim)}
.vs-note{margin:10px 2px 0;font-size:12.5px;line-height:1.55;color:var(--dim)}
.vs-resbar{display:flex;gap:12px;align-items:center;justify-content:space-between;padding:4px 0 8px}.vs-resbar button{padding:5px 11px;border:1px dashed var(--line);border-radius:8px;font:600 12px var(--mono);color:var(--mut)}
.vs-res{margin:0 0 8px;padding:10px 12px;border-radius:10px;background:var(--inset);font:12.5px/1.7 var(--code);color:var(--fg);white-space:pre-wrap}
/* activity bar */
.vs-act{display:flex;flex-direction:column;gap:4px;padding:6px 4px;border-radius:14px;background:var(--panel);min-height:0}
.vs-act button{display:grid;justify-items:center;gap:3px;padding:8px 0 6px;border-radius:10px;color:var(--dim);font:600 12px var(--mono);letter-spacing:-.04em}.vs-act svg{width:19px;height:19px}.vs-act span{font-size:10.5px}
.vs-act button:hover{color:var(--fg);background:var(--raise)}.vs-act button.on{color:var(--fg);background:var(--inset)}.vs-act button[data-view=help]{color:var(--vio)}.vs-act button[data-view=settings]{margin-top:auto}
/* side bar */
.vs .pane.l>.tabs{border:0;gap:2px;padding:6px 8px 0;height:40px}.vs .pane.l>.tabs button{padding:0 9px;height:30px;border:0;border-radius:8px;font-size:12.5px}.vs .pane.l>.tabs button.on{background:var(--inset)}
.vs .pbody{padding:14px 16px 18px;max-height:none}
.vs .pbody>.stack>.lab:first-child{display:none}
.vs .pane.l:not(.never) .ptitle{font-size:21px}
body:has(#exercise:not([hidden])) .mocknav{bottom:2px}
@media (min-width:901px){.vs:has(.ws:not(.no-left)) .subbar .wtitle{display:none}}
.vs .pbody .stack>.stack[style*="border-top"]{border:0!important;padding-top:4px!important}
.vs-view{flex:1;min-height:0;display:flex;flex-direction:column}.vs-view header{display:flex;justify-content:space-between;align-items:center;gap:8px;padding:12px 14px 6px}.vs-view h3{margin:0;font-size:14px}
.vs-vbody{flex:1;min-height:0;overflow:auto;padding:6px 12px 14px;display:flex;flex-direction:column;gap:6px;font-size:13px;color:var(--mut)}
.vs-dir{margin:0 4px;font:600 12px var(--mono);color:var(--dim)}
.vs-file{display:grid;grid-template-columns:8px minmax(0,1fr) auto;gap:9px;align-items:center;padding:8px 9px;border-radius:9px;text-align:left;font:500 12.5px var(--mono);color:var(--fg)}.vs-file i{width:8px;height:8px;border-radius:2px;background:var(--acc)}.vs-file small{font-size:11.5px;color:var(--dim)}.vs-file:hover:not(:disabled),.vs-file.on{background:var(--inset)}.vs-file.locked{color:var(--dim)}.vs-file.locked i{background:var(--line)}
.vs-sin,.vs-cmd input{height:34px;padding:0 11px;border:0;border-radius:9px;background:var(--inset);color:var(--fg);font:13px var(--mono);flex:none}
.vs-sres{display:grid;gap:2px}.vs-sres button{display:grid;gap:2px;padding:6px 9px;border-radius:8px;text-align:left}.vs-sres button:hover{background:var(--inset)}.vs-sres small{font:600 12px var(--mono);color:var(--dim)}.vs-sres code{font:12px var(--code);color:var(--fg);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.vs-sym{display:grid;grid-template-columns:48px minmax(0,1fr) auto;gap:8px;align-items:center;padding:7px 9px;border-radius:9px;text-align:left;font:500 13px var(--mono);color:var(--fg)}.vs-sym.d1{margin-left:20px}.vs-sym:hover{background:var(--inset)}.vs-sym em{font-style:normal;font-size:12px;color:var(--vio)}.vs-sym em.k-fn{color:var(--fn)}.vs-sym em.k-field{color:var(--dim)}.vs-sym small{color:var(--dim);font-size:12px}
.vs-lead{margin:0 2px 4px}
.vs-lvl{border-radius:12px;background:var(--inset);--c:var(--fn)}.vs-lvl.l2{--c:var(--vio)}.vs-lvl.l3{--c:var(--warn)}
.vs-lvl summary{display:flex;gap:11px;align-items:center;padding:13px 12px;cursor:pointer;list-style:none;font-weight:700;font-size:15px;color:var(--fg)}.vs-lvl summary::-webkit-details-marker{display:none}.vs-lvl summary b{display:grid;place-items:center;width:24px;height:24px;border-radius:7px;background:color-mix(in oklab,var(--c) 18%,transparent);color:var(--c);font:700 12px var(--mono)}.vs-lvl summary::after{content:"Open";margin-left:auto;font:600 12px var(--mono);color:var(--c)}.vs-lvl[open] summary::after{content:"Close"}
.vs-lvl>div{display:grid;gap:8px;padding:0 12px 12px}.vs-lvl p{margin:0;line-height:1.55}.vs-lvl a{display:grid;gap:4px;padding:10px 11px;border-radius:10px;background:var(--panel);text-decoration:none;color:var(--fg)}.vs-lvl a small{font-size:12.5px;line-height:1.5;color:var(--mut)}.vs-lvl .vs-empty{padding:10px 11px;border:1px dashed var(--line);border-radius:10px}
.vs-stuck{display:grid;grid-template-columns:auto minmax(0,1fr);gap:2px 10px;align-items:center;padding:12px 13px;border-radius:12px;background:color-mix(in oklab,var(--vio) 12%,transparent);text-align:left;color:var(--fg);flex:none}.vs-stuck b{grid-row:1/span 2;color:var(--vio)}.vs-stuck span{font-size:12.5px;line-height:1.45}.vs-stuck i{justify-self:start;font-style:normal}
.vs-set{display:flex;justify-content:space-between;gap:12px;align-items:center;padding:9px 10px;border-radius:9px;background:var(--inset);color:var(--fg)}.vs-set small{margin-left:8px;color:var(--dim)}.vs-vbody h4{margin:10px 2px 2px;font-size:13px;color:var(--fg)}.vs-aa>*{display:grid;gap:8px}
/* tests panel */
.vs .pane.r>.tabs{border:0}.vs .pane.r>.tabs button,.vs .pane.l>.tabs button{border-bottom:0!important}.vs .pane.r .tcase,.vs .pane.r .tcases{border:0}.vs .pane.r .tcase{background-color:var(--inset);border-radius:11px;padding:6px 10px 10px;margin-bottom:8px}
.vs .pane.r .tstrip{border:0;background:var(--panel)}.vs .pane.r .tstrip .tsum{display:grid;grid-template-columns:minmax(0,1fr) auto;gap:2px 10px}.vs .pane.r .tstrip .tsum>span{grid-column:1;grid-row:2;margin:0;font-size:12px;white-space:normal!important;overflow:visible!important}.vs .pane.r .tstrip .tstrip-run{grid-column:2;grid-row:1/span 2;align-self:center}
.vs .pane.r .acts{border:0;padding:8px 14px 12px}.vs .pane.r .acts button{border-radius:10px;height:40px}
.vs-ftrow{display:flex;gap:10px;align-items:center;margin:0 14px;padding:8px 12px;border-radius:11px;background:var(--inset);font:600 12px var(--mono);color:var(--mut)}.vs-ftrow b{color:var(--fg);font-size:14px}.vs-ftrow button{margin-left:auto;color:var(--acc);font:600 12px var(--mono)}.vs-ftrow i{display:none}
.vs .pane.r .ft{display:none}.vs .pane.r.vs-ftopen .ft{display:block;margin:8px 14px 0}
.vs-cmd{position:fixed;inset:0;z-index:200;display:flex;justify-content:center;align-items:flex-start;padding-top:110px;background:color-mix(in oklab,#000 35%,transparent)}.vs-cmd>div{display:grid;gap:8px;width:min(520px,92vw);padding:12px;border-radius:14px;background:var(--panel);box-shadow:0 24px 60px -20px var(--shadow),0 0 0 1px var(--line)}.vs-cmd ul{list-style:none;margin:0;padding:0}.vs-cmd li button{display:flex;justify-content:space-between;width:100%;padding:8px 10px;border-radius:8px;font-size:13.5px;color:var(--fg)}.vs-cmd li button:hover:not(:disabled){background:var(--inset)}.vs-cmd li button:disabled{color:var(--dim)}.vs-cmd kbd{font:500 12px var(--mono);color:var(--dim)}
.vs-honest{margin:0 360px 0 12px;height:30px;font:500 11.5px/28px var(--mono);color:var(--warn);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
/* hidden panels */
.vs .ws.no-left{grid-template-columns:52px minmax(0,1fr) var(--rightw)!important}.vs .ws.no-left>.pane.l{display:none}
.vs .ws.no-right{grid-template-columns:52px var(--side) minmax(0,1fr)!important}.vs .ws.no-right>.pane.r{display:none}
.vs .ws.no-left.no-right{grid-template-columns:52px minmax(0,1fr)!important}
.vs .ws.no-bottom .console{display:none}
@media (max-width:1320px){.vs .ws{--side:264px;--rightw:250px}.vs-tool{display:none}.vs .subbar .subpills .pill:nth-child(n+3){display:none}}
@media (max-width:1180px){.vs .ws{--side:250px;--rightw:240px;grid-template-columns:52px var(--side) minmax(0,1fr)!important;height:calc(100vh - 180px)}.vs .ws>.pane.r{grid-column:2/-1;max-height:520px}.vs .ws{height:auto}.vs .ws>.pane.l,.vs .ws>.pane.c,.vs .vs-act{height:720px}.vs .ws>.pane.l .pbody{max-height:none}.vs .ws.no-left{grid-template-columns:52px minmax(0,1fr)!important}.vs .ws.no-left>.pane.r,.vs .ws.no-right>.pane.r{grid-column:2/-1}.vs .ws.no-right>.pane.r{display:none}.vs-honest{white-space:normal;height:auto}}
@media (max-width:900px){.vs .ws,.vs .ws.no-left,.vs .ws.no-right{display:flex;flex-direction:column;grid-template-columns:none!important;height:auto;min-height:0;padding:8px}
 .vs .ws>.pane{height:auto;max-height:none}.vs .ws>.pane.c{height:680px}.vs .ws[data-pane="l"]>.pane:not(.l),.vs .ws[data-pane="c"]>.pane:not(.c),.vs .ws[data-pane="r"]>.pane:not(.r){display:none}
 .vs .vs-act{flex-direction:row;height:auto;justify-content:space-between}.vs .ws:not([data-pane="l"]) .vs-act{display:none}.vs-act button{flex:1}.vs-act button[data-view=settings]{margin:0}
 .vs .subbar{height:auto;flex-wrap:wrap;padding:8px 12px;overflow:hidden}.vs .subbar .sbr{margin-left:0}.vs .subbar .subpills{display:none}.vs .subbar .crumb{flex-basis:100%;white-space:nowrap}.vs .subbar .wtitle{flex:1 1 100%;white-space:normal}
 .vs .ftabs{flex-wrap:wrap;height:auto;overflow:hidden}.vs .ftab-list{max-width:100%;overflow:auto}.vs .ftab{height:36px}.vs .ftabs .tools{margin-left:0;padding:4px}.vs .ftabs .tools .vs-tool{display:inline-block}
 .vs .console-bar{height:auto;flex-wrap:wrap;padding:6px}.vs .console-tabs{flex-wrap:wrap;height:auto}.vs-prob{grid-template-columns:10px minmax(0,1fr)}.vs-prob code,.vs-prob small{grid-column:2}.vs-find{left:10px;right:10px}.vs-find input{width:auto;flex:1;min-width:0}.vs-honest{margin:6px 12px 130px;height:auto;white-space:normal;line-height:1.5}.vs .ftabs{flex-direction:column;flex-wrap:nowrap;align-items:stretch;padding-right:4px}.vs .ftab-list{display:flex;flex:none;height:40px!important;min-height:0}.vs .ftabs{height:92px!important;flex:none}.vs .ftabs .tools{display:flex;flex-wrap:wrap;flex:none;width:100%;padding:6px 2px}.vs .console{height:250px!important}}
`;

const js = `
(()=>{const box=$('#exercise');if(!box)return;const ws=$('.ws',box),left=$('.pane.l',box),center=$('.pane.c',box),right=$('.pane.r',box),cons=$('.console',box);
const diags=$$('.vs-prob',box);
function viewOf(k){$$('.vs-act button',box).forEach(b=>b.classList.toggle('on',b.dataset.view===k));$$('.vs-view',left).forEach(v=>v.hidden=v.dataset.view!==k);const ex=k==='exercise';$(':scope>.tabs',left).style.display=ex?'':'none';const cur=$(':scope>.tabs button.on',left);const i=$$(':scope>.tabs button',left).indexOf(cur);ltab(ex?i:-1);ws.classList.remove('no-left');ws.dataset.pane=matchMedia('(max-width:900px)').matches?'l':ws.dataset.pane;sync()}
function ltab(i){const keys=['problem','hints','solution','related'];$$(':scope>.pbody',left).forEach(p=>{const k=p.dataset.ltab||'problem';const on=i>=0&&keys[i]===k;p.hidden=!on;p.style.display=on?'':'none'})}
$$(':scope>.tabs button',left).forEach((b,i,all)=>b.addEventListener('click',()=>{all.forEach(x=>x.classList.toggle('on',x===b));ltab(i)}));
$$('.vs-act button',box).forEach(b=>b.onclick=()=>{if(b.classList.contains('on')&&!ws.classList.contains('no-left')&&!matchMedia('(max-width:900px)').matches){ws.classList.add('no-left');sync()}else viewOf(b.dataset.view)});
$$('[data-goview]',box).forEach(b=>b.onclick=()=>viewOf(b.dataset.goview));
// files and tabs
function open(f){$$('.ftab',center).forEach(t=>{t.classList.toggle('on',t.dataset.file===f);if(t.dataset.file===f)t.style.display=''});$$('.edit-host',center).forEach(h=>{const on=h.dataset.file===f;h.hidden=!on});$('.gbar .fp>span',center).textContent={lib:'src/lib.rs',main:'src/bin/scratch.rs',tests:'tests/visible.rs'}[f];$('.vs-crumb',center).style.display=f==='lib'?'':'none';$$('.vs-file',box).forEach(x=>x.classList.toggle('on',x.dataset.open===f));ws.dataset.pane=matchMedia('(max-width:900px)').matches?'c':ws.dataset.pane;paneTabs();find();wrapSync()}
$$('.ftab',center).forEach(t=>t.addEventListener('click',e=>{const x=e.target.closest('[data-close]');if(x){t.style.display='none';if(t.classList.contains('on'))open('lib');return}open(t.dataset.file)}));
$$('.vs-file[data-open]',box).forEach(b=>b.addEventListener('click',()=>b.dataset.open&&open(b.dataset.open)));
const host=()=>$$('.edit-host',center).find(h=>!h.hidden);
function jump(line,name){open('lib');const l=$$('.cm-line',host())[line-1];if(!l)return;const sc=$('.cm-scroller',host());sc.scrollTop=Math.max(0,l.offsetTop-sc.clientHeight/3);l.classList.add('vs-flash');setTimeout(()=>l.classList.remove('vs-flash'),1600);if(name&&/^(fn|struct)/.test(name))$('.vs-crumb button',center).textContent=name;const p=$('.sb-pos',center);p.textContent='Ln '+line+', Col 1'}
$$('.vs-sym,.vs-prob',box).forEach(b=>b.onclick=()=>jump(+b.dataset.line,b.dataset.name));
// find
const fbox=$('.vs-find',box),fin=$('input',fbox);let hits=[],at=0;
function rangesIn(el,q){const out=[];const w=document.createTreeWalker(el,NodeFilter.SHOW_TEXT);const nodes=[];let t='';while(w.nextNode()){nodes.push([w.currentNode,t.length]);t+=w.currentNode.textContent}const low=t.toLowerCase();for(let i=low.indexOf(q);i>=0;i=low.indexOf(q,i+q.length)){const point=o=>{let n=nodes[0];for(const x of nodes)if(x[1]<=o)n=x;return [n[0],o-n[1]]};const r=new Range();r.setStart(...point(i));const [en,eo]=point(i+q.length-1);r.setEnd(en,eo+1);out.push(r)}return out}
function paint(){if(!window.Highlight)return;CSS.highlights.set('vs-find',new Highlight(...hits));CSS.highlights.set('vs-cur',new Highlight(...(hits[at]?[hits[at]]:[])));$('span',fbox).textContent=(hits.length?at+1:0)+' of '+hits.length;const r=hits[at];if(r){const sc=$('.cm-scroller',host());const y=r.getBoundingClientRect().top-sc.getBoundingClientRect().top;if(y<40||y>sc.clientHeight-30)sc.scrollTop+=y-sc.clientHeight/3}}
function find(){const q=fin.value.toLowerCase();hits=fbox.hidden||!q?[]:$$('.cm-line',host()).flatMap(l=>rangesIn(l,q));at=0;paint()}
function showFind(){fbox.hidden=false;fin.focus();fin.select();find()}
fin.oninput=find;const step=d=>{if(hits.length){at=(at+d+hits.length)%hits.length;paint()}};
$('[data-next]',fbox).onclick=()=>step(1);$('[data-prev]',fbox).onclick=()=>step(-1);$('[data-fclose]',fbox).onclick=()=>{fbox.hidden=true;find()};
fin.onkeydown=e=>{if(e.key==='Enter')step(e.shiftKey?-1:1);if(e.key==='Escape'){fbox.hidden=true;find()}};$('[data-find]',box).onclick=showFind;
// search across the files
$('.vs-sin',box).oninput=e=>{const q=e.target.value.toLowerCase(),out=$('.vs-sres',box);out.innerHTML='';if(!q)return;let n=0;for(const [f,name] of [['lib','src/lib.rs'],['main','scratch.rs'],['tests','tests/visible.rs']]){$$('.cm-line',$$('.edit-host',center).find(h=>h.dataset.file===f)).forEach((l,i)=>{if(n<40&&l.textContent.toLowerCase().includes(q)){n++;const b=document.createElement('button');b.type='button';const s=document.createElement('small');s.textContent=name+':'+(i+1);const c=document.createElement('code');c.textContent=l.textContent.trim();b.append(s,c);b.onclick=()=>{open(f);const sc=$('.cm-scroller',host()),ln=$$('.cm-line',host())[i];sc.scrollTop=Math.max(0,ln.offsetTop-sc.clientHeight/3);ln.classList.add('vs-flash');setTimeout(()=>ln.classList.remove('vs-flash'),1600)};out.append(b)}})}if(!n)out.textContent='No match in the three open files.'};
// wrap: the captured gutter has fixed row heights, so they are re-measured
let wrap=matchMedia('(max-width:900px)').matches;
function wrapSync(){center.classList.toggle('vs-wrap',wrap);$$('[data-wrap]',box).forEach(b=>{if(b.classList.contains('vs-si'))b.textContent='Wrap '+(wrap?'on':'off');else{b.classList.toggle('on',wrap);b.setAttribute('aria-pressed',wrap)}});const c=$('[data-wrapbox]',box);if(c)c.checked=wrap;const h=host();if(!h||!h.offsetHeight)return;const lines=$$('.cm-line',h);$$('.cm-lineNumbers .cm-gutterElement',h).slice(1).forEach((g,i)=>{if(lines[i])g.style.height=lines[i].getBoundingClientRect().height+'px'})}
const flip=()=>{wrap=!wrap;wrapSync();find()};$$('[data-wrap]',box).forEach(b=>b.onclick=flip);$('[data-wrapbox]',box).onchange=flip;addEventListener('resize',wrapSync);addEventListener('rs:show',()=>setTimeout(wrapSync,30));setTimeout(wrapSync,60);
// bottom panel
function btab(k){ws.classList.remove('no-bottom');$$('.console-tabs button',cons).forEach(b=>b.classList.toggle('on',(b.dataset.btab||b.dataset.otab)===k));$$('[data-bbody]',cons).forEach(p=>{p.hidden=p.dataset.bbody!==k;p.style.display=p.hidden?'none':''});sync()}
$$('.console-tabs button',cons).forEach(b=>b.onclick=()=>btab(b.dataset.btab||b.dataset.otab));
$('.console-toggle',cons).onclick=()=>{ws.classList.add('no-bottom');sync()};
const res=$('[data-res]',box),before=res.textContent,label=$('[data-res-label]',box),sb=$('[data-sample]',box);
sb.onclick=()=>{const on=sb.dataset.on!=='1';sb.dataset.on=on?'1':'';sb.textContent=on?'Back to the real state':'Preview a sample result';label.textContent=on?'SAMPLE, invented to show the layout. Nothing was run.':'Not run yet. 5 visible tests.';res.textContent=on?before.split('\\n').map((l,i)=>l.replace('not run',i===1?'FAILED (sample)':'ok (sample)')).join('\\n')+'\\n\\nunlabelled (sample)\\n  expected  "#7: 2 items (1 long), longest bbbb [unlabelled]"\\n  got       "#7: 2 items (1 long), longest bbbb"':before};
// panel toggles: the original three buttons
const lay=$$('.lay button',box),cls=['no-left','no-bottom','no-right'],names=['problem panel','console','tests panel'],keys=['⌘B','⌘J','⌥⌘B'];
function sync(){lay.forEach((b,i)=>{const on=!ws.classList.contains(cls[i]);b.classList.toggle('on',on);b.setAttribute('aria-pressed',on);const t=(on?'Hide':'Show')+' the '+names[i]+' · '+keys[i];b.title=t;b.setAttribute('aria-label',t)});wrapSync()}
lay.forEach((b,i)=>b.onclick=()=>{ws.classList.toggle(cls[i]);sync()});sync();btab('problems');
$('[data-ft]',box).onclick=e=>{const on=right.classList.toggle('vs-ftopen');e.target.setAttribute('aria-expanded',on);e.target.textContent=on?'Close the timer':'Open the timer'};
// phone: Problem, Code, Tests
const pt=$$('.ws-tabs button',box);function paneTabs(){pt.forEach((b,i)=>{const on=['l','c','r'][i]===ws.dataset.pane;b.classList.toggle('on',on);b.setAttribute('aria-selected',on)})}
pt.forEach((b,i)=>b.onclick=()=>{ws.dataset.pane=['l','c','r'][i];paneTabs();wrapSync()});
// command list and keys
const cmd=$('.vs-cmd',box);const closeCmd=()=>cmd.hidden=true;cmd.onclick=e=>{if(e.target===cmd)closeCmd();const b=e.target.closest('[data-cmd]');if(!b)return;closeCmd();const a=b.dataset.cmd;if(a==='find')showFind();else if(a==='wrap')flip();else if(a==='problems')btab('problems');else viewOf(a)};
addEventListener('keydown',e=>{if(box.hidden)return;const m=e.metaKey||e.ctrlKey;if(e.key==='F1'||(m&&e.shiftKey&&e.code==='KeyP')){e.preventDefault();cmd.hidden=false;$('input',cmd).focus()}else if(e.key==='Escape'){closeCmd();fbox.hidden=true;find()}else if(m&&e.shiftKey&&e.code==='KeyF'){e.preventDefault();viewOf('search');$('.vs-sin',box).focus()}else if(m&&e.shiftKey&&e.code==='KeyO'){e.preventDefault();viewOf('outline')}else if(m&&e.code==='KeyF'){e.preventDefault();showFind()}else if(e.altKey&&e.code==='KeyZ'){e.preventDefault();flip()}else if(m&&!e.shiftKey&&(e.code==='KeyB'||e.code==='KeyJ')){e.preventDefault();lay[e.code==='KeyJ'?1:e.altKey?2:0].click()}});
$('.vs-cmd input',box).oninput=e=>$$('li',cmd).forEach(li=>li.hidden=!li.textContent.toLowerCase().includes(e.target.value.toLowerCase()));
})();`;

await build({
    file: 'restyle-exercise.html',
    title: 'Mockup: Rust exercise workspace',
    screens: [{ id: 'exercise', label: 'Exercise', path: '/p/' + ID, sample: 'the exercise "Fix: use after move"', viewport: { width: 1500, height: 1700 }, prepare, decorate, data: { help, symbols } }],
    skin,
    js,
});
