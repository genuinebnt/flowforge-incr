# Compiler gaps: SSA, GVN, LICM, error spans, modules, lint

- Agent ID: `a9e2e0ab937eacf81` (type `general-purpose`, spawn depth 1)
- Ran 2026-11-26T02:49:42 to 2026-11-26T03:08:50 UTC. Cut off by the 5-hour usage limit. It never sent a final report.
- Full transcript: `/Users/genuinebasilnt/.claude/projects/-Users-genuinebasilnt-projects-flowforge/46de2e77-65d5-447d-a9c3-c8a64f095d49/subagents/agent-a9e2e0ab937eacf81.jsonl`

## Verified state after reboot (2026-11-26)

- No files recorded through Write/Edit. It may have edited through shell commands: check the transcript.

crate cb-compiler tests: pass (1 ignored). cb-compiler-tools, which depends on it, has failing tests; cause not diagnosed, so it may or may not come from this agent.

"runs ok" means the binary exited 0 once. It does NOT mean the brief is complete.

## How to continue

1. Read the original brief below. It is the definition of done.
2. Compare each deliverable in it against the files on disk. Do not rewrite files that already satisfy it.
3. Fix the failures listed above first. A failing assertion may be a real bug: do not weaken it just to pass.
4. Write whatever is still missing, then run `./check.sh <name-prefix>` and report results truthfully.

### Names in the brief with no matching example file (automatic guess: may include function or crate names)

none

## Original brief and any follow-up messages (verbatim)

````text
You are closing the KNOWN GAPS of the Pebble compiler in /Users/genuinebasilnt/projects/flowforge/cookbook/crates/cb-compiler (lib `pebble`, bin `pebblec`; stage 1 frontend, stage 2 MIR/optimiser/bytecode VM exist; read README.md, docs/ARCHITECTURE.md, docs/MIR.md, docs/OPTIMISATIONS.md, docs/BYTECODE.md, src/mir, src/opt, src/bc, src/vm first). Another agent works CONCURRENTLY on crates/cb-compiler-tools (formatter/LSP); do not edit that crate; keep the public APIs it uses backward compatible (SemanticIndex, syntax::parse, sema::check, diag::*, fmt-related ast types) and if you must change an AST/HIR type, extend it additively. SCOPE: only crates/cb-compiler. Never touch ../src, ../tests, ../tasks, ../ff or any FlowForge file, or the cookbook root files. No new external dependencies. Verification command: `cd /Users/genuinebasilnt/projects/flowforge/cookbook && CARGO_TARGET_DIR=/tmp/cb_target_shared cargo test -q --release -p cb-compiler` must pass with no warnings (<~120 s), and every existing test stays green. No `gen` identifiers (edition 2024).
FIX THESE GAPS (each with tests; keep docs in sync):
1. SOURCE LOCATIONS IN VM RUNTIME ERRORS: carry spans from MIR through bytecode (a per-function line/span table, emitted by codegen, kept through optimisation passes by propagating spans to merged/inlined instructions; inlined frames show an 'inlined from' note) so VM errors/traps print the same `-->` location and stack trace as the tree-walking interpreter; make the differential tests compare messages INCLUDING locations at -O0 and at least kind+function at -O3 (document precisely what is compared). Also make fuel limits report like the interpreter where feasible.
2. SSA FORM + GLOBAL VALUE NUMBERING: add an SSA construction pass (dominators via Cooper-Harvey-Kennedy, dominance frontiers, phi placement, renaming) as an optional MIR form with an SSA verifier (single definition, dominance of uses, phi arity), SSA-based sparse conditional constant propagation (SCCP) and dominator-tree GVN (with the redundancy elimination of pure expressions across blocks), then out-of-SSA conversion (critical-edge splitting, parallel-copy sequentialisation avoiding the lost-copy and swap problems) back to the register-based form; wire into -O3 (`--dump-after=ssa|sccp|gvn|out-of-ssa`); tests: golden MIR before/after for the classic cases, differential behaviour on every run test and 1500 generated programs at -O3 vs interpreter, a dedicated lost-copy and swap-problem test, verifier negative tests, and SSA property tests (random CFGs: every use dominated by its def).
3. LOOP-INVARIANT CODE MOTION (+ loop-rotation if needed): natural loops from the dominator tree, preheader insertion, hoisting of pure invariant instructions with the safety conditions (no traps hoisted past guards: division and indexing are not speculated unless provably safe), LICM golden tests and differential tests; add a benchmark example where it matters; print instruction counts before/after (printed only).
4. MODULES / MULTI-FILE PROGRAMS: add a minimal module system to the LANGUAGE: `import "relative/path.peb" as name;` (or `use`), `pub` visibility on items, qualified access `name::item`, cycle detection between files, deterministic load order, per-file diagnostics with correct file names and spans (extend source map/FileId), name resolution and type checking across files, the SemanticIndex answering definition/references ACROSS files (so tools can offer cross-file navigation), and a project driver (`pebblec check|run DIR_OR_ENTRY`); keep single-file programs working unchanged; tests: UI golden cases for import errors (missing file, cycle, private item, duplicate import name), run tests with 3-file programs, fuzz that resolution never panics; update docs/LANGUAGE.md. Provide the public API the language server needs: `analyze_project(entry, loader) -> ProjectAnalysis` with an in-memory file loader trait (so an editor can supply unsaved buffers) and per-file diagnostics/index.
5. SKIPPED CHECKS: run the test suite in the DEBUG profile too (`cargo test -p cb-compiler`) and fix debug-only failures (overflow, recursion depth, stack size); run `cargo clippy -p cb-compiler --all-targets` and fix real warnings (if clippy is not installed say so; do NOT install it); run `cargo fmt -p cb-compiler` / rustfmt on the crate if rustfmt exists (do not reformat other crates). Report what you could and could not run.
6. Enum variants must currently be written qualified (`Option::Some`): add unqualified use of variants when the expected type is known or via `use Enum::*`-style import in the same file (documented), with tests. Keep the work incremental: finish and verify each numbered item before the next; if you run out of room, stop after the last fully verified item and say which remain. Update README.md, docs/ARCHITECTURE.md, docs/MIR.md, docs/OPTIMISATIONS.md accordingly. FINAL REPLY (max 8 lines): per item done/not done, tests added, any behaviour changes, anything unverified.
````

## Its own notes (last 8)

> My column guess was off (`mid(5)` is col 28). Fix the expectation.

> Write docs for item 1 now.


## Last 10 tool calls with results

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook/crates/cb-compiler && cat >| src/opt/licm.rs <<'EOF'\n//! Loop-invariant code motion on SSA form.\n//!\n//! Loops are the natural loops of the dominator tree (`dom::natural_loops`,\n//! innermost first). For one loop the pass hoists, in program order, every\n//! assignment whose operands are all defined outside the loop, into the\n//! *preheader*: the unique block that falls into the header from outside\n//! (created, with phis merged, when the header has several outside entries).\n//!\n//! **What may move.** In SSA an operand defined outside the loop dominates the\n//! header, so the hoisted value is available everywhere the original was.\n//! The danger is *speculation*: the original instruction may never run (a\n//! zero-trip loop, a branch inside the body), and PEBBLE has traps that are\n//! observable, so:\n//!\n//! * …[clipped]
--- result ---
(Bash completed with no output)
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook/crates/cb-compiler && python3 - <<'EOF'\ndef sub(p, pairs):\n    s=open(p).read()\n    for a,b in pairs:\n        if a not in s: raise Exception((p,a))\n        s=s.replace(a,b,1)\n    open(p,'w').write(s)\nsub('src/opt/licm.rs',[(\"                } else if rv.may_trap_or_effect() || !matches!(class, Class::Speculatable) && !matches!(rv, Rvalue::Use(_)) {\",\"                } else if rv.may_trap_or_effect() {\")])\nsub('src/opt/mod.rs',[\n('pub const PASS_NAMES: &[&str] = &[\"simplify-cfg\", \"const-prop\", \"copy-prop\", \"cse\", \"strength\", \"dce\", \"inline\", \"tco\", \"bce\"];',\n '''pub const PASS_NAMES: &[&str] = &[\"simplify-cfg\", \"const-prop\", \"copy-prop\", \"cse\", \"strength\", \"dce\", \"inline\", \"tco\", \"bce\", \"ssa\", \"sccp\", \"gvn\", \"licm\", \"out-of-ssa\"];\n\n/// Passes that only make sense …[clipped]
--- result ---
error: failed to load manifest for workspace member `/Users/genuinebasilnt/projects/flowforge/cookbook/crates/cb-backend-reference`
referenced via `crates/*` by workspace at `/Users/genuinebasilnt/projects/flowforge/cookbook/Cargo.toml`

Caused by:
  failed to read `/Users/genuinebasilnt/projects/flowforge/cookbook/crates/cb-backend-reference/Cargo.toml`

Caused by:
  No such file or directory (os error 2)
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook; sleep 20; ls crates; export CARGO_TARGET_DIR=/tmp/cb_target_shared; cargo build -q --release -p cb-compiler 2>&1 | grep -E \"^(error|warning)\" -A8 | head -60"}
--- result ---
error: invalid value 'crates' for '--icons [<WHEN>]'
  [possible values: always, auto, never]

For more information, try '--help'.
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook; export CARGO_TARGET_DIR=/tmp/cb_target_shared; S=/private/tmp/claude-501/-Users-genuinebasilnt-projects-flowforge/46de2e77-65d5-447d-a9c3-c8a64f095d49/scratchpad; cat >| $S/t2.peb <<'EOF'\nfn main() {\n    let n = 10;\n    let mut i = 0;\n    let mut s = 0;\n    while i < n * 2 {\n        let k = n * 3;\n        s = s + k + i;\n        i += 1;\n    }\n    println(to_str(s));\n}\nEOF\nB=$CARGO_TARGET_DIR/release/pebblec; $B run --opt-level=3 $S/t2.peb; $B run --opt-level=3 --dump-after=ssa --dump-after=licm --dump-after=out-of-ssa $S/t2.peb 2>&1 | head -120"}
--- result ---
790
=== MIR after `ssa` ===
// monomorphisation: 1 function instances
// fn#0 (main)
fn main() -> () {  // ssa
    let _0: int;  // i
    let _1: int;  // s
    let _2: bool;
    let _3: int;
    let _4: str;
    let _5: ();
    let _6: int;  // i
    let _7: int;  // s
    let _8: int;  // s
    let _9: int;  // i
  bb0:
    _0 = 0
    _1 = 0
    goto bb1
  bb1:
    _6 = phi [bb0: _0, bb2: _9]
    _7 = phi [bb0: _1, bb2: _8]
    _2 = _6 < 20
    branch _2 -> bb2, bb3
  bb2:
    _3 = _7 + 30
    _8 = _3 + _6
    _9 = _6 + 1
    goto bb1
  bb3:
    _4 = to_str(_7)
    _5 = println(_4)
    return ()
}

=== MIR after `licm` ===
// monomorphisation: 1 function instances
// fn#0 (main)
fn main() -> () {  // ssa
    let _0: int;  // i
    let _1: int;  // s
    let _2: bool;
    let _3: int;
    let _4: str;
    let _5: ();
    let _6: int;  // i
    let _7: int;  // s
    let _8: int;  // s
  …[clipped]
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook; export CARGO_TARGET_DIR=/tmp/cb_target_shared; time cargo test -q --release -p cb-compiler 2>&1 | grep -v \"^\\.*$\" | grep -E \"test result|FAILED|panicked|failed|error|warning|mismatch|differs\" -A6 | head -80"}
--- result ---
test result: ok. 4 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.00s
running 0 tests
test result: ok. 0 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.00s
running 18 tests
i... 4/18
every_pass_alone_preserves_behaviour_on_all_programs --- FAILED
failures:
---- every_pass_alone_preserves_behaviour_on_all_programs stdout ----
thread '<unnamed>' (73854340) panicked at crates/cb-compiler/tests/backend.rs:188:93:
/Users/genuinebasilnt/projects/flowforge/cookbook/crates/cb-compiler/tests/run/array_aliasing.peb / sccp: pass `sccp` cannot run on `main`: it is not in SSA form
note: run with `RUST_BACKTRACE=1` environment variable to display a backtrace
thread 'every_pass_alone_preserves_behaviour_on_all_programs' (73854328) panicked at crates/cb-compiler/tests/common/mod.rs:15:95:
test thread panicked: Any { .. }
failures:
    every_pass_alone_pres …[clipped]
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook/crates/cb-compiler && python3 - <<'EOF'\np='tests/backend.rs'\ns=open(p).read()\na=\"                let c = pebble::driver::compile_passes(&an.hir, &[pass]).unwrap_or_else\"\nb=\"\"\"                // SSA passes only run between `ssa` and `out-of-ssa`.\n                let seq: Vec<&str> = if *pass == \"ssa\" || pebble::opt::SSA_ONLY.contains(pass) { [\"ssa\", pass, \"out-of-ssa\"].into_iter().filter(|p| !(p == &\"ssa\" && pass == &\"ssa\") && !(p == &\"out-of-ssa\" && pass == &\"out-of-ssa\")).collect() } else { vec![pass] };\n                let seq: Vec<&str> = if *pass == \"ssa\" { vec![\"ssa\", \"out-of-ssa\"] } else if *pass == \"out-of-ssa\" { vec![\"ssa\", \"out-of-ssa\"] } else { seq };\n                let c = pebble::driver::compile_passes(&an.hir, &seq).unwrap_or_else\"\"\"\nassert a in s\ns=s.replace(a,b)\no …[clipped]
--- result ---
test result: ok. 17 passed; 0 failed; 1 ignored; 0 measured; 0 filtered out; finished in 16.17s
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook/crates/cb-compiler && python3 - <<'EOF'\np='tests/backend.rs'\ns=open(p).read()\ni=s.index(\"                let seq: Vec<&str> = if *pass == \\\"ssa\\\" ||\")\nj=s.index(\"                let c = pebble::driver::compile_passes(&an.hir, &seq)\")\ns=s[:i]+\"\"\"                let seq: Vec<&str> = match *pass {\n                    \"ssa\" | \"out-of-ssa\" => vec![\"ssa\", \"out-of-ssa\"],\n                    p if pebble::opt::SSA_ONLY.contains(&p) => vec![\"ssa\", p, \"out-of-ssa\"],\n                    p => vec![p],\n                };\n\"\"\"+s[j:]\nopen(p,'w').write(s)\nEOF\nsed -n 60,160p tests/mir.rs; ls tests/mir | head -30; cat tests/mir/cse_local.mir"}
--- result ---
        let (_, a) = read("bce_not_proved");
        assert!(!a.contains("!nocheck"), "pop in the loop must keep the check:\n{a}");
        let (_, a) = read("bce_length_hoisted");
        assert!(a.contains("!nocheck"), "hoisted length is still provable:\n{a}");
        let (b, a) = read("tail_recursion");
        assert!(b.matches("call fn#1").count() == 2 && a.matches("call fn#1").count() == 1, "the self call should become a jump:\n{a}");
        let (b, a) = read("cse_local");
        assert!(b.matches(" * ").count() == 2 && a.matches(" * ").count() == 1, "second multiplication should be reused:\n{a}");
        let (_, a) = read("keep_trapping_ops");
        assert!(a.contains(" / ") || a.contains("/ "), "division by zero must survive:\n{a}");
        let (_, a) = read("inline_single_site");
        assert!(a.matches("fn work").count() == 0, "inlined single-site callee should be remo …[clipped]
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook/crates/cb-compiler && sed -n 1,60p tests/mir.rs; cat tests/mir/const_fold_across_blocks.mir | head -10; command ls tests/mir"}
--- result ---
//! MIR golden tests: lower a small program, run the passes named in its
//! `// passes:` line and compare the printed MIR (before and after) with
//! `tests/mir/NAME.mir`. `BLESS=1` rewrites the goldens. Each case is also run
//! on the VM and must behave like the unoptimised program.

mod common;
use common::*;
use pebble::interp::RunOptions;

fn snapshot(src: &str) -> (String, pebble::sema::Program) {
    let an = analyze_ok(src);
    let passes = passes_directive(src);
    let refs: Vec<&str> = passes.iter().map(|s| s.as_str()).collect();
    let before = pebble::driver::compile_passes(&an.hir, &[]).unwrap_or_else(|e| panic!("{e}"));
    let after = pebble::driver::compile_passes(&an.hir, &refs).unwrap_or_else(|e| panic!("{e}"));
    (format!("=== before ===\n{}\n=== after: {} ===\n{}", before.mir, passes.join(", "), after.mir), an.hir)
}

#[test]
fn mir_golden_snapshots() {
    big_ …[clipped]
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook/crates/cb-compiler && sed -n 1,110p tests/verify.rs"}
--- result ---
//! Verifier negative tests and VM fuzzing: corrupted MIR and bytecode must be
//! rejected (never panic), and arbitrary bytecode must never crash the VM and
//! must always terminate under the fuel limit.

mod common;
use common::*;
use pebble::bc::{self, text};
use pebble::interp::RunOptions;
use pebble::mir::{self, *};
use pebble::sema::Ty;

const SRC: &str = "struct P { a: int, b: bool }\nenum E { A, B(int) }\n\
fn add(x: int, y: int) -> int { x + y }\n\
fn main() {\n  let p = P { a: 1, b: true };\n  let xs = [1, 2, 3];\n  let mut i = 0;\n  while i < len(xs) { println(to_str(add(xs[i], p.a))); i += 1; }\n\
  match E::B(4) { E::A => println(\"a\"), E::B(n) => println(to_str(n)) }\n}\n";

fn good_mir() -> MirProgram {
    let an = analyze_ok(SRC);
    let m = mir::lower::lower(&an.hir).unwrap();
    mir::verify::verify(&m).expect("pristine MIR verifies");
    m
}

fn rejects(name: &str …[clipped]
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook/crates/cb-compiler && sed -n 1,60p tests/common/progen.rs; grep -n \"pub fn\\|pub struct\" tests/common/impgen.rs | head"}
--- result ---
//! The type-directed program generator shared by the property tests (`props.rs`)
//! and the back-end differential tests (`backend.rs`).
#![allow(dead_code)]

use super::Rng;

#[derive(Clone, Copy, PartialEq, Debug)]
pub enum T {
    Int,
    Bool,
    Str,
    Arr,
    Tup,
    P,
    E,
}
pub const ALL: [T; 7] = [T::Int, T::Bool, T::Str, T::Arr, T::Tup, T::P, T::E];

pub fn tname(t: T) -> &'static str {
    match t {
        T::Int => "int",
        T::Bool => "bool",
        T::Str => "str",
        T::Arr => "[int]",
        T::Tup => "(int, bool)",
        T::P => "P",
        T::E => "E",
    }
}

pub struct Sig {
    pub name: String,
    pub params: Vec<T>,
    pub ret: T,
}

pub struct Gen {
    pub rng: Rng,
    pub fns: Vec<Sig>,
    pub counter: usize,
}

pub type Env = Vec<(String, T)>;

impl Gen {
    pub fn fresh(&mut self) -> String {
        self.counter += 1;
        f …[clipped]
````

