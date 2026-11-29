import json, re, shutil, sys
from pathlib import Path
HERE = Path(__file__).parent
sys.path.insert(0, str(HERE))
from prep_meta import PREP

OUT = Path(sys.argv[1]) / 'b7-web-server-from-scratch'
q = lambda s: json.dumps(s, ensure_ascii=False)
if OUT.exists():
    shutil.rmtree(OUT)
OUT.mkdir(parents=True)
(OUT / 'track.toml').write_text('''code = "B7"
name = "A web server from scratch"
section = "B"
tier = "core"
order = 7
summary = "Preparation for the web server capstone: bounded work, requests that arrive in pieces, replies, routes, files, timings, sockets, time limits, shutdown and repeatable tests."

[[stages]]
slug = "one-piece-at-a-time"
name = "One piece at a time"
band = "medium"

[[stages]]
slug = "strict-and-live"
name = "Strict, and on a connection"
band = "hard"
''')
errors = []
for order, p in enumerate(PREP, 1):
    src = HERE / 'prep' / p['dir']
    d = OUT / 'problems' / p['dir']
    (d / 'tests').mkdir(parents=True)
    (d / 'wrong').mkdir()
    stage = 'one-piece-at-a-time' if p['level'] == 'medium' else 'strict-and-live'
    lines = [f'slug = {q(p["dir"])}', f'title = {q(p["title"])}', 'mode = "write"', f'level = {q(p["level"])}', f'stage = {q(stage)}', f'order = {order}', 'status = "ready"',
             'tags = [' + ', '.join(map(q, p['tags'])) + ']', 'teaches = [\n' + ''.join(f'  {q(t)},\n' for t in p['teaches']) + ']', f'follow_up = {q(p["follow_up"])}', 'related = ["B4", "B8"]']
    if p.get('perf'):
        lines += ['', '[perf]', 'count_allocs = true']
    for kind, text in p['hints']:
        lines += ['', '[[hints]]', f'kind = {q(kind)}', f'text = {q(text)}']
    lines += ['', '[solution]', f'explanation = {q(p["explanation"])}', f'time = {q(p["time"])}', f'space = {q(p["space"])}']
    (d / 'problem.toml').write_text('\n'.join(lines) + '\n')
    for name in ('statement.md', 'solution.rs', 'starter.rs'):
        shutil.copy(src / name, d / name)
    common = (src / 'common.rs').read_text()
    common = re.sub(r'(?m)^(?=(use|fn|struct|enum|const|impl|type) )', '#[allow(dead_code, unused_imports)]\n', common)
    for kind in ('visible', 'hidden'):
        (d / 'tests' / f'{kind}.rs').write_text('use solution::*;\n\n' + common + '\n' + (src / f'{kind}.rs').read_text())
    solution = (src / 'solution.rs').read_text()
    for name, edits in p['wrong'].items():
        code = solution
        for old, new in edits:
            if old not in code:
                errors.append(f"{p['dir']} {name}: not found: {old[:70]!r}")
            code = code.replace(old, new, 1)
        (d / 'wrong' / f'{name}.rs').write_text(code)
print('\n'.join(errors) or f'prep track written: {len(PREP)} problems')
sys.exit(bool(errors))
