# PL analysis recipes: abstract interpretation, dataflow, e-graphs

- Agent ID: `a07469c9b69cad1a7` (type `general-purpose`, spawn depth 1)
- Ran 2026-11-26T02:45:09 to 2026-11-26T03:11:17 UTC. Cut off by the 5-hour usage limit. It never sent a final report.
- Full transcript: `/Users/genuinebasilnt/.claude/projects/-Users-genuinebasilnt-projects-flowforge/46de2e77-65d5-447d-a9c3-c8a64f095d49/subagents/agent-a07469c9b69cad1a7.jsonl`

## Verified state after reboot (2026-11-26)

- `examples/compilers_runtimes/dataflow_analysis_framework.rs`: runs ok
- `examples/compilers_runtimes/abstract_interpretation_intervals.rs`: TIMEOUT >90s
- `examples/compilers_runtimes/term_rewriting_unification_logic_programming.rs`: BUILD FAILS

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
First read /private/tmp/claude-501/-Users-genuinebasilnt-projects-flowforge/46de2e77-65d5-447d-a9c3-c8a64f095d49/scratchpad/BRIEF.md and follow it exactly. Also read examples/compilers_runtimes/ssa_register_allocation.rs and examples/algorithms/sat_solver_cdcl.rs for style. Chapter folder for ALL files: examples/compilers_runtimes/ (the course map expects the names below). Topic: static analysis, optimisation and program reasoning that the cookbook lacks.

YOUR FILES (RECIPE numbers 820-826; 500-1100 lines each; each uses a small imperative IR with a builder/parser and has a concrete interpreter as the oracle):
1. dataflow_analysis_framework.rs (820, intermediate): a generic monotone dataflow framework over a CFG (trait with lattice join/bottom, transfer function, direction; worklist solver with reverse post-order) instantiated as reaching definitions, live variables, available expressions, very busy expressions, constant propagation (lattice with Top/Const/Bottom), and a sign analysis; show the iteration counts with worklist orders; verify soundness by differential testing against concrete execution on 1500 random programs (every concrete state is contained in the abstract state at that point; liveness: the set is a superset of what is read later on the observed path), monotonicity of transfer functions on random inputs, and that the solution is a fixpoint.
2. abstract_interpretation_intervals.rs (821, advanced): abstract interpretation (Cousot): the interval domain with widening and narrowing, the Galois-connection ideas (alpha/gamma) shown on small examples, comparison with sign and parity domains, a reduced product, relational domain sketch (octagon-lite with difference bounds matrices and Floyd-Warshall closure), analysis of loops with widening thresholds, and use cases: proving absence of array out-of-bounds, division by zero, integer overflow in small programs; verify soundness on 2000 random programs by running the concrete interpreter on random inputs and asserting every observed value lies in the inferred interval, and that widening terminates on all programs; print precision comparisons (how many accesses proven safe per domain).
3. alias_analysis_points_to.rs (822, advanced): pointer analysis: Andersen's inclusion-based (constraint graph with difference propagation and cycle elimination via SCC collapse) and Steensgaard's unification-based (union-find, near-linear), field-sensitivity on/off, flow-insensitive vs a flow-sensitive strong-update variant on straight-line code, heap abstraction by allocation site, context sensitivity (k-CFA with k=0,1) for call sites; verify soundness against concrete execution of random programs with a heap (every observed alias pair is reported as may-alias), Andersen is more precise than Steensgaard (subset of alias pairs) on all random programs, and print precision/time tables. Relate to Rust: why &mut XOR & makes alias analysis easy (noalias) and what LLVM gains.
4. loop_optimizations.rs (823, intermediate): loop optimisations on a CFG IR: natural loop detection via dominators (Cooper-Harvey-Kennedy iterative dominators) and back edges, loop-invariant code motion with the safety conditions (dominates all exits, no side effects, not just speculation), induction variable detection and strength reduction, loop unrolling with remainder loop, loop fusion/fission conditions, loop interchange for cache locality with the dependence test (GCD test / distance vectors) on small affine nests, and bounds-check hoisting; verify each transformation preserves behaviour on 1500 random programs by comparing the interpreter on random inputs before and after, and print the dynamic instruction counts saved. 
5. symbolic_execution_smt_lite.rs (824, advanced): symbolic execution of a small imperative language: path conditions, forking at branches with a path explosion counter, merging strategies (state merging with ite), concolic testing (DART/SAGE style) driving new inputs by negating branch conditions, loop bounding, and a small constraint solver for linear integer arithmetic and booleans: DPLL(T)-lite = a CDCL-or-DPLL boolean core plus a Fourier-Motzkin or simplex-lite/bounds theory solver (bounded integers allowed, bit-blast fallback); use it to find inputs that trigger assertion failures and to prove small properties; verify: every reported counterexample is replayed concretely and fails the assertion, solver agrees with brute force over a small bounded domain on 3000 random constraint sets, and the symbolic engine finds all bugs in a hand-written suite of 12 buggy programs while the verified-safe ones report none within bounds.
6. egraph_equality_saturation.rs (825, advanced): e-graphs and equality saturation (egg, Willsey et al.): hash-consed e-nodes, union-find over e-classes, congruence closure with deferred rebuilding, e-matching of patterns with variables, rewrite rules (algebraic laws, strength reduction, constant folding as an analysis), equality saturation loop with a scheduler to stop explosion, and extraction by a cost function (greedy bottom-up and an ILP-free dynamic version); examples: arithmetic simplification, tensor-expression-like rewrites, and rediscovering a classic optimisation. Verify: every extracted term is semantically equal to the input on 2000 random inputs (evaluate before/after), congruence invariants hold after rebuild (checked by a brute force closure on random merges), saturation result independent of rule application order (same best cost), and print e-graph growth.
7. term_rewriting_unification_logic_programming.rs (826, advanced): first-order unification (with occurs check, Martelli-Montanari, and an efficient union-find version), term rewriting systems with confluence/termination checks (critical pairs, Knuth-Bendix completion for a small group/monoid example), and a mini Prolog-like engine with SLD resolution, backtracking, cut, and a miniKanren-style relational interpreter (conj/disj/fresh, run*, appendo, relational arithmetic, a quine or program synthesis demo); also Datalog bottom-up evaluation as the contrast. Verify: unification returns most general unifiers (check mgu property against brute force substitutions on random term pairs), completion of the group axioms yields the known confluent system, Prolog engine solutions equal a brute-force enumeration oracle on 500 random programs (e.g. graph reachability, list relations), and relational append runs forwards and backwards.
````

## Its own notes (last 8)

none

## Last 10 tool calls with results

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook && wc -l examples/compilers_runtimes/dataflow_analysis_framework.rs; for u in https://cs.au.dk/~amoeller/spa/ https://www.cs.cornell.edu/courses/cs6120/2020fa/lesson/4/ https://rustc-dev-guide.rust-lang.org/mir/dataflow.html https://en.wikipedia.org/wiki/Data-flow_analysis; do curl -s -o /dev/null -w \"%{http_code} $u\\n\" -L $u; done"}
--- result ---
    1198 examples/compilers_runtimes/dataflow_analysis_framework.rs
200 https://cs.au.dk/~amoeller/spa/
200 https://www.cs.cornell.edu/courses/cs6120/2020fa/lesson/4/
200 https://rustc-dev-guide.rust-lang.org/mir/dataflow.html
200 https://en.wikipedia.org/wiki/Data-flow_analysis
````

**Bash**
````text
{"command": "sed -n 95,110p examples/compilers_runtimes/dataflow_analysis_framework.rs | cat -A | head -20"}
--- result ---
····Copy(Var,·Var),␊
····Bin(Var,·Op,·Opnd,·Opnd),␊
····Input(Var),␊
}␊
#[derive(Clone,·Copy,·PartialEq,·Eq,·Debug)]␊
enum·Term·{␊
····Jump(usize),␊
····Br(Var,·usize,·usize),·//·nonzero·->·first·target␊
····Ret(Var),␊
}␊
#[derive(Clone,·Debug)]␊
struct·Block·{␊
····instrs:·Vec<Instr>,␊
····term:·Term,␊
}␊
#[derive(Clone,·Debug)]␊
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook && sed -n 95,110p examples/compilers_runtimes/dataflow_analysis_framework.rs | cat -A | head -20"}
--- result ---
····Copy(Var,·Var),␊
····Bin(Var,·Op,·Opnd,·Opnd),␊
····Input(Var),␊
}␊
#[derive(Clone,·Copy,·PartialEq,·Eq,·Debug)]␊
enum·Term·{␊
····Jump(usize),␊
····Br(Var,·usize,·usize),·//·nonzero·->·first·target␊
····Ret(Var),␊
}␊
#[derive(Clone,·Debug)]␊
struct·Block·{␊
····instrs:·Vec<Instr>,␊
····term:·Term,␊
}␊
#[derive(Clone,·Debug)]␊
````

**Write**
````text
{"file_path": "/Users/genuinebasilnt/projects/flowforge/cookbook/examples/compilers_runtimes/abstract_interpretation_intervals.rs", "content": "//! RECIPE 821 (compilers): abstract interpretation: interval, sign, parity and reduced-product domains, widening/narrowing, difference bounds.\n//! LEVEL: advanced\n//! Use in: static analysers that must prove \"this array access / division / addition can never go wrong\" for ALL inputs without running the program.   Run: cargo run --release --example abstract_interpretation_intervals\n//! COMMON USES: Astree (flight-control software proofs of absence of run-time errors), Frama-C's Eva plugin, the Clang Static Analyzer's range\n//! constraints, LLVM's ConstantRange / CorrelatedValuePropagation (drops bounds checks and overflow flags), rustc's MIR const-prop and range\n//! lints, the JIT range analyses in V8 and HotSpot that remove bounds checks, …[clipped]
--- result ---
File created successfully at: /Users/genuinebasilnt/projects/flowforge/cookbook/examples/compilers_runtimes/abstract_interpretation_intervals.rs (file state is current in your context — no need to Read it back)
````

**Bash**
````text
{"command": "python3 gen_manifest.py >/dev/null 2>&1; CARGO_TARGET_DIR=/tmp/cb_target_shared cargo run --release --example abstract_interpretation_intervals 2>&1 | grep -v \"^\\s*Compiling\" | head -90", "timeout": 600000}
--- result ---
    Blocking waiting for file lock on build directory
warning: unused variable: `p`
    --> examples/compilers_runtimes/abstract_interpretation_intervals.rs:1021:24
     |
1021 | fn check_sound<D: Dom>(p: &Prog, an: &An<D>, runs: &[Conc]) {
     |                        ^ help: if this is intentional, prefix it with an underscore: `_p`
     |
     = note: `#[warn(unused_variables)]` (part of `#[warn(unused)]`) on by default

warning: `flowforge-cookbook` (example "abstract_interpretation_intervals") generated 1 warning (run `cargo fix --example "abstract_interpretation_intervals" -p flowforge-cookbook` to apply 1 suggestion)
    Finished `release` profile [optimized] target(s) in 2m 25s
     Running `/tmp/cb_target_shared/release/examples/abstract_interpretation_intervals`
== Galois connection and the reduced product ==
  alpha({1,2,5}) = R(1, 5), alpha({-3,4}) = Sign(5) (sign mask), alp …[clipped]
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook && python3 gen_manifest.py >/dev/null 2>&1; CARGO_TARGET_DIR=/tmp/cb_target_shared cargo run --release --example abstract_interpretation_intervals 2>&1 | grep -v \"^\\s*Compiling\" | head -90", "timeout": 600000}
--- result ---
    Blocking waiting for file lock on build directory
warning: unused variable: `p`
    --> examples/compilers_runtimes/abstract_interpretation_intervals.rs:1021:24
     |
1021 | fn check_sound<D: Dom>(p: &Prog, an: &An<D>, runs: &[Conc]) {
     |                        ^ help: if this is intentional, prefix it with an underscore: `_p`
     |
     = note: `#[warn(unused_variables)]` (part of `#[warn(unused)]`) on by default

warning: `flowforge-cookbook` (example "abstract_interpretation_intervals") generated 1 warning (run `cargo fix --example "abstract_interpretation_intervals" -p flowforge-cookbook` to apply 1 suggestion)
    Finished `release` profile [optimized] target(s) in 2m 25s
     Running `/tmp/cb_target_shared/release/examples/abstract_interpretation_intervals`
== Galois connection and the reduced product ==
  alpha({1,2,5}) = R(1, 5), alpha({-3,4}) = Sign(5) (sign mask), alp …[clipped]
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook/examples/compilers_runtimes && wc -l abstract_interpretation_intervals.rs dataflow_analysis_framework.rs; sed -n 1,12p abstract_interpretation_intervals.rs | cut -c1-60"}
--- result ---
    1458 abstract_interpretation_intervals.rs
    1198 dataflow_analysis_framework.rs
    2656 total
//! RECIPE 821 (compilers): abstract interpretation: interva
//! LEVEL: advanced
//! Use in: static analysers that must prove "this array acc
//! COMMON USES: Astree (flight-control software proofs of a
//! constraints, LLVM's ConstantRange / CorrelatedValuePropa
//! lints, the JIT range analyses in V8 and HotSpot that rem
//! Course: Cousot and Cousot, "Abstract interpretation: a u
//! Moller and Schwartzbach "Static Program Analysis" chapte
#![allow(dead_code)]
//!
//! THE IDEA. A program's concrete behaviours are sets of st
//! sets (here: intervals [lo,hi], sign sets, parity) relate
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook/examples/compilers_runtimes && python3 - <<'E'\nf='abstract_interpretation_intervals.rs'\ns=open(f).read()\ns=s.replace(\"fn check_sound<D: Dom>(p: &Prog,\",\"fn check_sound<D: Dom>(_p: &Prog,\")\ns=s.replace('''            assert_eq!(an.fuse_trips, 1, \"without widening the chain [0,0] < [0,1] < ... must hit the fuse\");''','''            assert!(an.iters >= 100, \"without widening the chain [0,0] < [0,1] < ... takes one step per value\");''')\nopen(f,'w').write(s)\nE\ncd ../.. && CARGO_TARGET_DIR=/tmp/cb_target_shared cargo run --release --example abstract_interpretation_intervals 2>&1 | grep -v \"^\\s*Compiling\" | tail -50", "timeout": 600000}
--- result ---
    Blocking waiting for file lock on build directory
    Finished `release` profile [optimized] target(s) in 19.52s
     Running `/tmp/cb_target_shared/release/examples/abstract_interpretation_intervals`
== Galois connection and the reduced product ==
  alpha({1,2,5}) = R(1, 5), alpha({-3,4}) = Sign(5) (sign mask), alpha({2,4,10}) = Par(1) (parity mask)
  reduced product: [1,6] meet even = Prod(R(2, 6), Par(1))  (interval tightened to [2,6]); singleton [4,4] with parity top gets parity Par(1)
  local soundness (op, guards, widening bound) held for 4 domains x 3000 random set pairs

== widening and narrowing on a counting loop ==
  i = 0; while (i < 100) i = i + 1     (value of i at loop exit)
    no widening (join only): exit i = Some(R(100, 100)), fixpoint iterations 100, gave up (fuse) 0
    widening to infinity    : exit i = Some(R(100, 2147483647)), fixpoint iterations 2, gave up (f …[clipped]
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook/examples/compilers_runtimes && python3 - <<'E'\nf='abstract_interpretation_intervals.rs'\ns=open(f).read()\ns=s.replace(\"    init.assign_const(i, 0);\\n    let mut inv\",\"    init.assign_const(i, 0);\\n    assert!(init.close()); // the first widening operand must be closed; later ones are widening results and must NOT be\\n    let mut inv\")\nopen(f,'w').write(s)\nE\ncd ../.. && CARGO_TARGET_DIR=/tmp/cb_target_shared cargo run --release --example abstract_interpretation_intervals 2>&1 | grep -v \"^\\s*Compiling\" | tail -32", "timeout": 600000}
--- result ---
Command was moved to the background (ID: bv5mibaok) after running for 180s. Output is being written to: /private/tmp/claude-501/-Users-genuinebasilnt-projects-flowforge/46de2e77-65d5-447d-a9c3-c8a64f095d49/tasks/bv5mibaok.output. You will be notified when it completes. It is running now: do not start a second copy while it runs. If it is no longer needed, stop it with TaskStop. No output had been read from it when it was moved. A program that buffers its output, or a pipe into one such as tail, can keep the output file empty until the command finishes. To check interim output, use Read on that file path.
Session cwd remains /Users/genuinebasilnt/projects/flowforge/cookbook; directory changes made by the backgrounded command do not apply to subsequent commands.
````

**Write**
````text
{"file_path": "/Users/genuinebasilnt/projects/flowforge/cookbook/examples/compilers_runtimes/term_rewriting_unification_logic_programming.rs", "content": "//! RECIPE 826 (compilers): unification, term rewriting + Knuth-Bendix completion, a Prolog engine, miniKanren and Datalog.\n//! LEVEL: advanced\n//! Use in: type checkers, theorem provers, rule engines, query languages and program synthesis: everything that solves equations between terms.   Run: cargo run --release --example term_rewriting_unification_logic_programming\n//! COMMON USES: Hindley-Milner type inference (unification is its core, see hindley_milner_inference), Rust's trait solver (chalk and the next-gen\n//! solver are Prolog-style resolution over trait goals), SWI-Prolog and Scryer, core.logic / miniKanren (relational programming and program synthesis),\n//! Datalog engines (Souffl\u00e9, Datomic queries, the Rust-borrow- …[clipped]
--- result ---
File created successfully at: /Users/genuinebasilnt/projects/flowforge/cookbook/examples/compilers_runtimes/term_rewriting_unification_logic_programming.rs (file state is current in your context — no need to Read it back)
````

