// Courses home, one course stage, and DSA Plan, Review and Calendar, made from the live pages.
import { build, BLOG } from './restyle-lib.mjs';

function decorateCourses() {
    const q = (s, r = document) => r.querySelector(s);
    q('#root .k-wrap').classList.add('rs-courses');
    const map = q('.k-map');
    map.querySelector('h5 span').textContent;
    map.before($el('h2', 'rs-secth', 'The path<small>in order, each part builds on the one before</small>'));
    map.querySelectorAll('.kp-card').forEach((c, i) => c.prepend($el('span', 'rs-no', String(i).padStart(2, '0'))));
    const side = q('.k-side');
    side.querySelector(':scope > *')?.before($el('p', 'rs-sidelead', 'Do these once on your machine, then every stage is: write code, run the test.'));
}

function decorateStage() {
    const q = (s, r = document) => r.querySelector(s);
    const stage = q('.k-stage');
    stage.classList.add('rs-stagepage');
    const cli = q('.k-cli');
    const how = $el('ol', 'rs-how', '<li><b>1</b><div><strong>Read the task</strong><span>The box marked "Your turn" is all you must build.</span><button type="button" data-jump="task">Go to the task</button></div></li><li><b>2</b><div><strong>Write it in your repo</strong><span>Any design is fine; the tests use only the public methods.</span><button type="button" data-jump="tests">See what is tested</button></div></li><li><b>3</b><div><strong>Run the tests</strong><span>The result also appears under "Last run".</span><div data-slot></div></div></li>');
    cli.before(how);
    how.querySelector('[data-slot]').append(cli); // the original command and COPY button move into step 3
    const pane = q('.k-pane.k-on');
    q('.k-task', pane)?.setAttribute('data-anchor', 'task');
    const sh = [...pane.children].find((c) => c.classList.contains('k-sh') && /TESTS/i.test(c.textContent));
    const tests = sh?.nextElementSibling;
    if (tests) {
        sh.setAttribute('data-anchor', 'tests');
        tests.classList.add('rs-tests');
        tests.prepend($el('p', 'rs-testlead', `${tests.querySelectorAll('li').length} behaviours are checked.`));
    }
}

function today() {
    const item = (label) => { const e = [...document.querySelectorAll('.sb-i')].find((x) => x.querySelector('i')?.textContent.trim() === label); return e ? { b: e.querySelector('b')?.textContent.trim(), s: e.querySelector('small')?.textContent.trim() } : {}; };
    return { today: item('TODAY'), next: item('NEXT UP'), due: item('REVIEWS DUE') };
}

function decoratePlan({ slug }) {
    const q = (s, r = document) => r.querySelector(s);
    const main = q('#root main');
    main.classList.add('rs', 'rs-plan-' + (location.pathname.split('/').pop()));
    main.classList.add('rs-daily');
    const item = (label) => { const e = [...document.querySelectorAll('.sb-i')].find((x) => x.querySelector('i')?.textContent.trim() === label); return { b: e?.querySelector('b')?.textContent.trim() || '', s: e?.querySelector('small')?.textContent.trim() || '' }; };
    const next = item('NEXT UP').b, day = item('TODAY'), due = item('REVIEWS DUE');
    const hero = $el('section', 'rs-today', `<div><p class="rs-kick">Today · ${$esc(day.b)}</p><h2>Next: solve <span class="rs-grad">${$esc(next)}</span></h2><p>Your next new problem. Solve it on LeetCode, then log how it went.</p><a class="rs-go" data-add href="/d/${slug}">Open the problem</a></div>
<ol><li class="done"><b>1</b><div><strong>Reviews</strong><span>${$esc(due.b)} due${due.s ? ', ' + $esc(due.s) : ''}</span></div></li><li class="now"><b>2</b><div><strong>New problem</strong><span>1 planned today</span></div></li><li><b>3</b><div><strong>Log it</strong><span>keys 1 to 4 on the problem page</span></div></li></ol>`);
    q('.ly-head').after(hero);
}

function decorateReview() {
    const q = (s, r = document) => r.querySelector(s);
    q('#root main').classList.add('rs', 'rs-review');
    q('.rv-card').classList.add('rs-lead');
    q('.rv-card.rs-lead').append($el('ol', 'rs-order', '<li class="done"><b>1</b><div><strong>Reviews</strong><span>nothing due</span></div></li><li class="now"><b>2</b><div><strong>New problem</strong><span>the button above</span></div></li><li><b>3</b><div><strong>Log it</strong><span>it comes back here later</span></div></li>'));
}

function decorateCalendar(args) {
    const q = (s, r = document) => r.querySelector(s);
    const rows = [...document.querySelectorAll('.c-grid .c-row')].filter((r) => r.querySelector('.c-day'));
    const at = rows.findIndex((r) => r.querySelector('.c-day.today, .c-day.now') || /TODAY/i.test(r.textContent));
    const earlier = at > 0 ? rows.slice(0, at) : [];
    earlier.forEach((r) => r.classList.add('rs-past'));
    if (earlier.length) rows[0].before($el('button', 'rs-earlier', `Show ${earlier.length} earlier week${earlier.length > 1 ? 's' : ''} <i class="rs-tag">proposed: past weeks start folded</i>`, { type: 'button', 'data-earlier': String(earlier.length), 'aria-expanded': 'false' }));
}

const skin = BLOG + `
/* ---------- courses home: a numbered path ---------- */
.rs-courses .k-hero{border:0;padding-bottom:4px}
.rs-courses .k-hero h1{letter-spacing:-.04em}.rs-courses .k-hero h1 em{font-style:normal;background-image:linear-gradient(90deg,var(--grn),var(--fn),var(--grn))!important;-webkit-background-clip:text!important;background-clip:text!important;color:transparent!important;-webkit-text-fill-color:transparent;padding-bottom:.08em;display:inline-block}
.rs-courses .k-mod .k-body a,.rs-courses .k-mod .k-body li,.rs-courses .k-mod .k-body>*>*{border-top-color:transparent!important;border-bottom-color:transparent!important}
.rs-courses .k-stats{border-radius:16px;overflow:hidden}
.rs-courses .k-cont{border-radius:20px;padding:30px;border-color:color-mix(in oklab,var(--grn) 40%,var(--line2));background:radial-gradient(120% 110% at 100% 0%,color-mix(in oklab,var(--grn) 18%,transparent),transparent 62%),var(--panel)}
.rs-courses .k-cont::before,.rs-courses .k-cont::after,.rs-courses .kp-card::before,.rs-courses .kp-card::after,.rs-courses .k-map::before,.rs-courses .k-side>*::before,.rs-courses .k-mod::before{display:none!important}
.rs-courses .k-cont h3{font-size:clamp(24px,2.6vw,36px);letter-spacing:-.03em}
.rs-secth{margin:26px 0 6px;font-size:21px;letter-spacing:-.02em}.rs-secth small{margin-left:12px;font:500 12px var(--mono);color:var(--dim)}
.rs-courses .k-map{border:0;background:none;padding:0;box-shadow:none}.rs-courses .k-map h5{border:0;padding:0 2px 8px}
.rs-courses .kp-grid{grid-template-columns:minmax(0,1fr)!important;gap:10px}
.rs-courses .kp-card{box-shadow:none!important;display:grid;grid-template-columns:76px minmax(0,1fr) 230px;grid-template-rows:auto auto auto auto;gap:8px 18px;align-items:start;padding:20px 22px;border-radius:16px;background:var(--panel);border:1px solid var(--line2)}
.rs-courses .kp-card::selection{background:none}
.rs-no{grid-column:1;grid-row:1/span 4;font:700 40px/1 var(--sans);letter-spacing:-.04em;color:color-mix(in oklab,var(--grn) 45%,var(--panel))}
.rs-courses .kp-card header{grid-column:2;grid-row:1;justify-content:flex-start;gap:14px;flex-direction:row-reverse;align-items:center;justify-self:start}
.rs-courses .kp-card header .kp-lab em{font-size:20px;letter-spacing:-.02em}
.rs-courses .kp-card .kp-stage{grid-column:3;grid-row:1/span 4;align-self:center;height:auto;min-height:0}.rs-courses .kp-stage svg{width:100%;height:auto;max-height:130px}
.rs-courses .kp-card .kp-tag{grid-column:2;grid-row:2;margin:0;font-size:14.5px;line-height:1.65;max-width:none;min-height:0}
.rs-courses .kp-card .k-nodes{grid-column:2;grid-row:3;margin:0}
.rs-courses .kp-card .kp-foot{grid-column:2;grid-row:4;margin:4px 0 0;border:0;padding:0}
.rs-courses .k-side>*{border-radius:16px}.rs-sidelead{margin:0 2px 10px;font-size:13.5px;line-height:1.6;color:var(--mut);background:none;border:0}
.rs-courses .k-mod{border-radius:14px;overflow:hidden}
@media (max-width:1180px){.rs-courses .kp-card{grid-template-columns:60px minmax(0,1fr)}.rs-courses .kp-card .kp-stage{display:none}}
@media (max-width:700px){.rs-courses .kp-card{grid-template-columns:minmax(0,1fr);padding:16px}.rs-courses .kp-card>*{grid-column:1!important;grid-row:auto!important}.rs-no{font-size:24px}}
/* ---------- course stage ---------- */
.rs-stagepage .k-prose,.rs-stagepage .k-prose *{max-width:none!important}
.rs-stagepage .k-pane *{max-width:none}
.rs-stagepage .k-tabs{border:0}.rs-stagepage .k-ul{display:none}.rs-stagepage .k-tabs button.k-on{background:var(--panel);border-radius:10px}.rs-stagepage .k-tabs button{padding-inline:14px}
.rs-stagepage .k-sh::after{display:none}.rs-stagepage .k-sh{margin-top:36px;font-size:15px}
.rs-how{list-style:none;margin:18px 0;padding:0;display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:10px}
.rs-how li{display:grid;grid-template-columns:34px minmax(0,1fr);gap:12px;padding:16px;border-radius:14px;background:var(--panel);border:1px solid var(--line2)}
.rs-how li>b{font:700 26px/1 var(--sans);color:var(--grn)}.rs-how li div{display:grid;gap:7px;align-content:start;min-width:0}.rs-how strong{font-size:15.5px}.rs-how span{font-size:13px;line-height:1.55;color:var(--mut)}
.rs-how [data-jump]{justify-self:start;font:600 12px var(--mono);color:var(--grn)}
.rs-how .k-cli{display:flex;flex-wrap:wrap;gap:6px;margin:0}.rs-how .k-cli>span{display:none}.rs-how .k-cli code{overflow-wrap:anywhere;white-space:normal}
.rs-stagepage .k-task{border-radius:16px}.rs-stagepage .k-th span{display:none}.rs-stagepage .k-th{border:0}
.rs-stagepage [data-anchor]{scroll-margin-top:130px}
.rs-tests ul{list-style:none;margin:0;padding:0;display:grid;gap:8px;counter-reset:t}
.rs-tests li{counter-increment:t;display:grid;grid-template-columns:44px minmax(0,1fr);padding:14px 16px;border-radius:14px;background:var(--panel);border:1px solid var(--line2);margin:0}
.rs-tests li::before{content:counter(t,decimal-leading-zero);font:700 18px/1.4 var(--sans);color:var(--grn)}.rs-tests li>*{grid-column:2}
.rs-tests li{display:block;position:relative;padding-left:60px}.rs-tests li::before{position:absolute;left:18px;top:13px}
.rs-testlead{font-size:13px!important;color:var(--dim)}
@media (max-width:900px){.rs-how{grid-template-columns:minmax(0,1fr)}}
/* ---------- plan, review, calendar: today first ---------- */
.rs-today{display:grid;grid-template-columns:minmax(0,1fr) minmax(0,1fr);gap:20px;align-items:center;margin:0 0 14px;padding:18px 24px;border-radius:20px;border:1px solid color-mix(in oklab,var(--acc) 40%,var(--line2));background:radial-gradient(120% 120% at 100% 0%,color-mix(in oklab,var(--acc) 18%,transparent),transparent 62%),var(--panel)}
.rs-today>div{display:grid;grid-template-columns:minmax(0,1fr) auto;gap:2px 18px;align-items:center}.rs-today>div>*{grid-column:1}.rs-today>div>.rs-go{grid-column:2;grid-row:1/span 3}.rs-today h2{margin:2px 0;font-size:clamp(22px,2.2vw,30px);line-height:1.15;letter-spacing:-.03em}.rs-today p{margin:0;color:var(--mut);line-height:1.5;font-size:13.5px}.rs-today ol{grid-template-columns:repeat(3,minmax(0,1fr))}.rs-kick{margin:0!important;font:600 12px var(--mono);letter-spacing:.12em;text-transform:uppercase;color:var(--acc)!important}
.rs-go{display:inline-block;padding:14px 24px;border-radius:11px;background:var(--acc);color:var(--on-acc);font-weight:700;text-decoration:none}
.rs-today ol,.rs-order{list-style:none;margin:0;padding:0;display:grid;gap:8px}
.rs-today li,.rs-order li{display:grid;grid-template-columns:34px minmax(0,1fr);gap:12px;align-items:center;padding:12px 14px;border-radius:13px;background:var(--inset)}
.rs-today li>b,.rs-order li>b{display:grid;place-items:center;width:30px;height:30px;border-radius:50%;background:var(--panel);font:700 13px var(--mono);color:var(--dim)}
.rs-today li div,.rs-order li div{display:grid;gap:2px}.rs-today li span,.rs-order li span{font-size:12.5px;color:var(--mut)}
.rs-today li.now,.rs-order li.now{box-shadow:inset 0 0 0 1px var(--acc)}.rs-today li.now>b,.rs-order li.now>b{background:var(--acc);color:var(--on-acc)}.rs-today li.done>b,.rs-order li.done>b{color:var(--grn)}
@media (max-width:1250px){.rs-today{grid-template-columns:minmax(0,1fr)}}@media (max-width:700px){.rs-today{padding:16px}.rs-today>div{grid-template-columns:minmax(0,1fr)}.rs-today>div>.rs-go{grid-column:1;grid-row:auto;justify-self:start;margin-top:10px}.rs-today ol{grid-template-columns:minmax(0,1fr)}}
.rs-plan-calendar .ly-tl{min-width:0;padding:10px 14px}.rs-plan-calendar .ly-tl strong{font-size:21px}.rs-plan-calendar .ly-tl em{font-size:11px;letter-spacing:.12em}
.rs-stagepage pre,.rs-stagepage pre *{white-space:pre-wrap!important;overflow-wrap:anywhere}
.rs-daily .p-card,.rs-daily .c-grid,.rs-daily .c-load{border-radius:16px}
.rs-daily .p-rows .p-r{border:0;border-radius:11px}.rs-daily .p-rows .p-r:not(.head){background:var(--inset);margin-bottom:6px;padding-inline:12px}.rs-daily .p-rows .p-r.head{padding-inline:12px}
.rs-daily .p-kv>div{border:0}
.rs-review .rv-wide{grid-template-columns:minmax(0,3fr) minmax(0,2fr)!important;gap:16px;max-width:none}
.rs-review .rv-card{border-radius:20px;padding:30px 32px}
.rs-review .rv-card.rs-lead{background:radial-gradient(120% 120% at 100% 0%,color-mix(in oklab,var(--acc) 18%,transparent),transparent 62%),var(--panel);border-color:color-mix(in oklab,var(--acc) 40%,var(--line2))}
.rs-review .rv-title{font-size:clamp(32px,3.6vw,48px);letter-spacing:-.035em}.rs-review .rv-note{max-width:none;font-size:15.5px}
.rs-review .rv-go{padding-block:16px;height:auto}
.rs-order{margin-top:28px;grid-template-columns:repeat(3,minmax(0,1fr))}
@media (max-width:900px){.rs-review .rv-wide{grid-template-columns:minmax(0,1fr)!important}.rs-order{grid-template-columns:minmax(0,1fr)}.rs-review .rv-card{padding:20px 16px}}
.c-grid .rs-past{display:none!important}.c-grid.rs-showpast .rs-past{display:grid!important}
.rs-earlier{width:100%;padding:9px;margin:6px 0;border-radius:10px;background:var(--inset);font:600 12px var(--mono);color:var(--mut)}
`;

const js = `
addEventListener('click',e=>{const b=e.target.closest('.ly-pbar button');if(b)b.closest('main').querySelector('.ly-lay').classList.add('open');if(e.target.closest('.ly-scrim'))e.target.closest('.ly-lay').classList.remove('open')});
$$('#stage [data-jump]').forEach(b=>b.onclick=()=>$('#stage [data-anchor="'+b.dataset.jump+'"]').scrollIntoView({behavior:'smooth'}));
$$('#stage .k-oh').forEach(b=>b.addEventListener('click',()=>b.closest('.k-opt').classList.toggle('k-open')));
const er=$('#calendar .rs-earlier');if(er){const label=er.innerHTML;er.onclick=()=>{const on=er.closest('.c-grid').classList.toggle('rs-showpast');er.setAttribute('aria-expanded',on);er.innerHTML=on?'Fold the earlier weeks':label}}
`;

const data = { slug: 'unique-paths' };
await build({
    file: 'restyle-courses-plan.html',
    title: 'Mockup: Courses and DSA planning',
    screens: [
        { id: 'courses', label: 'Courses', path: '/courses', sample: 'the courses home', decorate: decorateCourses },
        { id: 'stage', label: 'Course stage', path: '/courses/bustub/1a-01', sample: 'BusTub stage 1a-01', decorate: decorateStage },
        { id: 'plan', label: 'DSA plan', path: '/dsa/plan', decorate: decoratePlan, data },
        { id: 'review', label: 'DSA review', path: '/dsa/review', decorate: decorateReview },
        { id: 'calendar', label: 'DSA calendar', path: '/dsa/calendar', data, decorate: new Function('args', `(${decoratePlan})(args);(${decorateCalendar})(args);`) },
    ],
    skin,
    js,
});
