# Owner, 2026-11-26: the editor has no extra side pane. Run after restyle-exercise.mjs: removes the activity strip and
# moves its one button without another home (Outline) into the editor toolbar.
import pathlib
p=pathlib.Path('/Users/genuinebasilnt/projects/learn-rust/docs/mockups/restyle-exercise.html'); s=p.read_text()
assert 'data-nostrip' not in s, 'already applied'
n=s.count('52px var(--side)')+s.count('52px minmax(0,1fr)'); assert n, 'column rules not found'
s=s.replace('grid-template-columns:52px ','grid-template-columns:').replace('grid-column:2/-1','grid-column:1/-1')
add='''<style data-nostrip>.vs .vs-act,.vs-act{display:none!important}.vs-outline-btn.on{color:var(--fg);background:var(--inset)}</style>
<script data-nostrip>addEventListener('DOMContentLoaded',()=>setTimeout(()=>{document.querySelectorAll('.vs').forEach(box=>{const find=box.querySelector('button[data-find]');const strip=box.querySelector('.vs-act');if(!find||!strip||box.querySelector('.vs-outline-btn'))return;
const b=document.createElement('button');b.type='button';b.className=find.className+' vs-outline-btn';b.textContent='Outline';find.before(b);
b.addEventListener('click',()=>{const open=b.classList.toggle('on');const go=strip.querySelector('button[data-view='+(open?'outline':'exercise')+']');if(go&&!go.classList.contains('on'))go.click()})})},60))</script>'''
i=s.rfind('</body>'); s=s[:i]+add+s[i:] if i>=0 else s+add
p.write_text(s); print('column rules changed:',n)
