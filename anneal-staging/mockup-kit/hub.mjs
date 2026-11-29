// One local address that behaves like the app: paths that have a redesign mockup serve it, every other path (and the API)
// goes to the local preview. Extra routes come from docs/mockups/restyle-routes.json when it exists:
//   [{ "match": "^/p/[^/]+$", "file": "restyle-exercise.html", "hash": "ex" }, …]   ($1 in "hash" is the first group)
import http from 'node:http';
import { readFileSync, existsSync } from 'node:fs';
const ROOT = '/Users/genuinebasilnt/projects/learn-rust/docs/mockups/';
const APP = { host: '127.0.0.1', port: 8800 };
const PORT = Number(process.env.HUB_PORT || 8810);
const BASE = [
  { match: '^/rust$', file: 'rust-practice-v2.html', hash: 'home' },
  { match: '^/t/((?:l|s|c|y|f)\\d+-[a-z0-9-]+)$', file: 'rust-practice-v2.html', hash: 't-$1' },
  { match: '^/dsa$', file: 'dsa-system-design-v1.html', hash: 'dsa' },
  { match: '^/sd$', file: 'dsa-system-design-v1.html', hash: 'sd' },
  { match: '^/sd/learn$', file: 'dsa-system-design-v1.html', hash: 'sd-learn' },
  { match: '^/sd/problems$', file: 'dsa-system-design-v1.html', hash: 'sd-problems' },
];
const routes = () => {
  const extra = existsSync(ROOT + 'restyle-routes.json') ? JSON.parse(readFileSync(ROOT + 'restyle-routes.json', 'utf8')) : [];
  return [...extra, ...BASE].filter((r) => existsSync(ROOT + r.file)).map((r) => ({ ...r, re: new RegExp(r.match) }));
};
const find = (path) => {
  for (const r of routes()) { const m = r.re.exec(path); if (m) return { file: r.file, hash: (r.hash || '').replace('$1', m[1] || '') }; }
  return null;
};
// runs before the page's own scripts: every in-app link is a real navigation, so it can land on a mockup or on the app
const bridge = (mock, hash) => `<script>(()=>{const R=${JSON.stringify(routes().map((r) => r.match))}.map(s=>new RegExp(s));const MOCK=${mock};
${hash ? `if(!location.hash)history.replaceState(null,'',location.pathname+location.search+'#${hash}');` : ''}
const HASH={'#home':'/rust','#dsa':'/dsa','#sd':'/sd','#sd-learn':'/sd/learn','#sd-problems':'/sd/problems'};
addEventListener('click',e=>{if(e.defaultPrevented||e.button!==0||e.metaKey||e.ctrlKey||e.shiftKey)return;const a=e.target.closest&&e.target.closest('a[href]');if(!a||a.target==='_blank')return;let h=a.getAttribute('href');
 if(MOCK&&HASH[h])h=HASH[h];else if(MOCK&&/^#t-/.test(h)&&!a.dataset.jump)h='/t/'+h.slice(3);
 if(!h.startsWith('/'))return;const path=h.split(/[?#]/)[0];if(MOCK||R.some(r=>r.test(path))){e.preventDefault();e.stopImmediatePropagation();location.assign(h)}},true);
addEventListener('keydown',e=>{if(MOCK&&(e.metaKey||e.ctrlKey)&&e.key.toLowerCase()==='k'){e.preventDefault();location.assign('/cookbook')}});
addEventListener('DOMContentLoaded',()=>{const b=document.createElement('div');b.textContent=MOCK?'Redesign mockup':'';if(!MOCK)return;b.style.cssText='position:fixed;left:12px;bottom:44px;z-index:99;padding:6px 12px;border-radius:999px;border:1px solid var(--line);background:var(--panel);color:var(--warn);font:600 12px var(--mono,monospace);pointer-events:none';document.body.append(b);document.querySelectorAll('.mocknav,.mockbar').forEach(x=>x.style.display='none')});})()</script>`;
const send = (res, code, type, body) => { res.writeHead(code, { 'content-type': type, 'cache-control': 'no-store' }); res.end(body); };

http.createServer((req, res) => {
  const url = new URL(req.url, 'http://x');
  if (req.method === 'GET') {
    const hit = find(url.pathname);
    if (hit) {
      const page = readFileSync(ROOT + hit.file, 'utf8');
      const at = page.indexOf('<head>') + 6;
      return send(res, 200, 'text/html; charset=utf-8', page.slice(0, at) + bridge(true, hit.hash) + page.slice(at));
    }
  }
  const out = http.request({ ...APP, path: req.url, method: req.method, headers: { ...req.headers, host: `${APP.host}:${APP.port}`, 'accept-encoding': 'identity', ...(req.headers.origin ? { origin: `http://${APP.host}:${APP.port}` } : {}) } }, (up) => {
    const type = up.headers['content-type'] || '';
    if (req.method === 'GET' && type.startsWith('text/html')) {
      let body = ''; up.setEncoding('utf8'); up.on('data', (d) => (body += d));
      return up.on('end', () => send(res, up.statusCode, type, body.replace('<head>', '<head>' + bridge(false, ''))));
    }
    res.writeHead(up.statusCode, up.headers); up.pipe(res);
  });
  out.on('error', () => send(res, 502, 'text/plain', 'The local preview on port 8800 is not running.'));
  req.pipe(out);
}).listen(PORT, '127.0.0.1', () => console.log(`hub on http://127.0.0.1:${PORT}`));
