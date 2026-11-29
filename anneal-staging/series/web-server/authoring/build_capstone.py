"""Writes the B8 capstone track from the template, the test fragments and the step table below."""
import json, os, shutil, sys
from pathlib import Path

HERE = Path(__file__).parent
sys.path.insert(0, str(HERE))
from render import render
from capstone_steps import STEPS

OUT = Path(sys.argv[1]) / 'b8-web-server-capstone'
TMPL = (HERE / 'server.rs.tmpl').read_text()
T = lambda name: (HERE / 'tests' / name).read_text()

STAND_IN = """// Capstone, step {n} of 10: {title}.
//
// Everything outside the `todo!()`s is the reference code of the earlier steps. It is a STAND-IN until the app can
// carry your own code from step to step: replace it with yours if you like. The public names must stay.
//
// SPOILER: this code solves the earlier steps, and much of the preparation before them.

"""

def helpers(n):
    parts = []
    if n in (1, 2, 4):
        parts.append(T('helpers_pure.rs'))
    elif n == 3:
        parts.append(T('helpers_wire.rs'))
    else:
        parts += [T('helpers_pure.rs'), T('helpers_wire.rs'), T('helpers_net.rs')]
    return parts

def test_file(n, kind):
    body = T(f's{n}_{kind}.rs')
    pre = helpers(n)
    if n == 8:
        pre.append(T('s8_helpers.rs'))
    return 'use solution::*;\n\n' + '\n'.join(pre) + '\n' + body

def final_tests(kind):
    out = ['use solution::*;\n', T('helpers_pure.rs'), T('helpers_wire.rs'), T('helpers_net.rs')]
    for n in range(1, 11):
        body = T(f's{n}_{kind}.rs')
        if n == 8:
            body = T('s8_helpers.rs') + '\n' + body
        indented = '\n'.join(('    ' + l) if l else l for l in body.split('\n'))
        out.append(f'mod step{n:02d} {{\n    use super::*;\n\n{indented.rstrip()}\n}}\n')
    return '\n'.join(out)

def q(s):
    return json.dumps(s, ensure_ascii=False)

def toml(step, n):
    lines = [
        f'slug = {q(step["slug"])}', f'title = {q(step["title"])}', 'mode = "write"', f'level = {q(step["level"])}',
        f'stage = {q(step["stage"])}', f'order = {n}', 'status = "ready"',
        'tags = [' + ', '.join(q(t) for t in step['tags']) + ']',
        'teaches = [\n' + ''.join(f'  {q(t)},\n' for t in step['teaches']) + ']',
        f'follow_up = {q(step["follow_up"])}', 'related = ["B7", "B4"]',
    ]
    for kind, text in step['hints']:
        lines += ['', '[[hints]]', f'kind = {q(kind)}', f'text = {q(text)}']
    lines += ['', '[solution]', f'explanation = {q(step["explanation"])}', f'time = {q(step["time"])}', f'space = {q(step["space"])}']
    return '\n'.join(lines) + '\n'

def apply(code, edits, where):
    for old, new in edits:
        count = code.count(old)
        assert count >= 1, f'{where}: {old!r} not found'
        code = code.replace(old, new, 1)
    return code

if OUT.exists():
    shutil.rmtree(OUT)
OUT.mkdir(parents=True)
(OUT / 'track.toml').write_text('''code = "B8"
name = "Web server capstone"
section = "B"
tier = "core"
order = 8
summary = "Build a multithreaded HTTP/1.1 server on the standard library in ten steps. Each step's starter carries the earlier steps."

[[stages]]
slug = "protocol"
name = "The protocol, in memory"
band = "medium"

[[stages]]
slug = "server"
name = "The server"
band = "hard"
''')
for n, step in enumerate(STEPS, 1):
    d = OUT / 'problems' / step['slug']
    (d / 'tests').mkdir(parents=True)
    (d / 'wrong').mkdir()
    (d / 'problem.toml').write_text(toml(step, n))
    (d / 'statement.md').write_text(step['statement'].strip() + '\n')
    solution = render(TMPL, n, starter=False)
    head = STAND_IN.format(n=n, title=step['title'][0].lower() + step['title'][1:])
    (d / 'starter.rs').write_text(head + render(TMPL, n, starter=True) if n > 1 else render(TMPL, n, starter=True))
    (d / 'solution.rs').write_text(solution)
    for kind in ('visible', 'hidden'):
        (d / 'tests' / f'{kind}.rs').write_text(final_tests(kind) if n == 10 else test_file(n, kind))
    for name, edits in step['wrong'].items():
        (d / 'wrong' / f'{name}.rs').write_text(apply(solution, edits, f'step {n} {name}'))
print('capstone written to', OUT)
