"""Renders the capstone template: regions with `//@from N` and `//@stub N` variants."""
import re

def parse(text):
    parts, region, key = [], None, None
    for line in text.split('\n'):
        s = line.strip()
        if s == '//@region':
            assert region is None
            region, key = [], None
        elif s == '//@end':
            parts.append(region); region = None
        elif region is not None and s.startswith('//@'):
            kind, n = s[3:].split()
            key = (kind, int(n))
            region.append((key, []))
        elif region is not None:
            region[-1][1].append(line)
        else:
            assert not s, f'line outside a region: {line!r}'
    assert region is None
    return parts

def ref(region, step):
    best = None
    for (kind, n), lines in region:
        if kind == 'from' and n <= step and (best is None or n > best[0]):
            best = (n, lines)
    return best[1] if best else []

def render(text, step, starter):
    out = []
    for region in parse(text):
        if starter:
            stub = next((l for (k, n), l in region if k == 'stub' and n == step), None)
            if stub is None:
                lines = ref(region, step - 1)
            else:
                lines = ref(region, step) if [l.strip() for l in stub] == ['// SAME'] else stub
        else:
            lines = ref(region, step)
        out.extend(lines)
    code = '\n'.join(out)
    return re.sub(r'\n{3,}', '\n\n', code).strip() + '\n'
