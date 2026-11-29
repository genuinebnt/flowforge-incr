"""Run: python3 make.py && CARGO_TARGET_DIR=<scratch> cargo run

Builds src/main.rs from the unchanged Cookbook capstone: tokio parts and its main() removed, repro main() appended."""
from pathlib import Path
here = Path(__file__).parent
src = (here.parents[4] / 'cookbook/examples/capstones/mini_http_server_thread_pool.rs').read_text()
lines = src.split('\n')
def index(marker):
    return next(i for i, l in enumerate(lines) if marker in l)
tokio_start = index('tokio comparison server')
client_start = index('test client + load generator')
load_start = index('struct LoadReport {')
helpers_start = index('fn wait_until(')
main_start = index('fn main() {')
kept = lines[:tokio_start] + lines[client_start:load_start] + lines[helpers_start:main_start]
kept = [l for l in kept if not l.startswith('use tokio::') and not l.startswith('//!')]
(here / 'src/main.rs').write_text('\n'.join(kept) + '\n' + (here / 'repro_main.rs').read_text())
