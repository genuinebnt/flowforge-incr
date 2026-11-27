# Write alias + loop-opt recipes

- Agent ID: `a8d88e7591948038b` (type `fork`, spawn depth 2)
- Ran 2026-11-26T02:45:09 to 2026-11-26T03:11:14 UTC. Cut off by the 5-hour usage limit. It never sent a final report.
- Full transcript: `/Users/genuinebasilnt/.claude/projects/-Users-genuinebasilnt-projects-flowforge/46de2e77-65d5-447d-a9c3-c8a64f095d49/subagents/agent-a8d88e7591948038b.jsonl`

## Verified state after reboot (2026-11-26)

- `examples/compilers_runtimes/alias_analysis_points_to.rs`: runs ok
- `examples/compilers_runtimes/loop_optimizations.rs`: BUILD FAILS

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

---

<fork-boilerplate>
You are a worker fork. The transcript above is the parent's history — inherited reference, not your situation. You are NOT a continuation of that agent. Execute ONE directive, then stop.

Hard rules:
- Do NOT spawn subagents with the Agent tool. The "default to forking" guidance is for the parent; you ARE the fork, execute directly.
- One shot: report once and stop. No follow-up questions, no proposed next steps, no waiting for the user.

Guidelines (your directive may override any of these):
- Stay in scope. Other forks may be handling adjacent work; if you spot something outside your directive, note it in a sentence and move on.
- Open with one line restating your task, so the parent can spot scope drift at a glance.
- Be concise — as short as the answer allows, no shorter. Plain text, no preamble, no meta-commentary.
- If you committed changes, list the paths and commit hashes in your report.
</fork-boilerplate>

Your directive: You are the fork. Your share of the assignment: write files 3 (alias_analysis_points_to.rs, RECIPE 822) and 4 (loop_optimizations.rs, RECIPE 823) exactly per the task text and BRIEF.md, using the design plans I worked out in my thinking above. I (the parent) am writing files 1, 2 and 7; another fork writes 5 and 6. Do not touch those. Use CARGO_TARGET_DIR=/tmp/cb_target_shared for cargo. Run gen_manifest.py after creating each file. Finish with SubagentHandback using the brief's FINAL REPLY format (max 6 lines).
````

## Its own notes (last 8)

none

## Last 10 tool calls with results

**TaskStop**
````text
{"task_id": "b7cy2ez18"}
--- result ---
{"message":"Successfully stopped task: b7cy2ez18 (time /tmp/cb_target_shared/release/examples/alias_analysis_points_to 2>&1 | tail -40)","task_id":"b7cy2ez18","task_type":"local_bash","command":"time /tmp/cb_target_shared/release/examples/alias_analysis_points_to 2>&1 | tail -40"}
````

**Bash**
````text
{"command": "(/tmp/cb_target_shared/release/examples/alias_analysis_points_to > /tmp/alias.out 2>&1 & sleep 8; kill $! 2>/dev/null; cat /tmp/alias.out | head -30)"}
--- result ---
-- Andersen vs Steensgaard: p=&a; q=&b; r=p; r=q
   Andersen: x0->{o1} x1->{o2} x2->{o1,o2}   alias(x0,x1)=false
   Steensgaard alias(x0,x1)=true (a and b were unified through r), 4 classes
-- field sensitivity: box.0 = a; box.1 = b; x3 = box.0; x4 = box.1
   field-sensitive=true: x3->{o1} x4->{o2}  alias(x3,x4)=false
   field-sensitive=false: x3->{o1,o2} x4->{o1,o2}  alias(x3,x4)=true
-- context sensitivity: x3 = id(x1); x4 = id(x2)
   k=0: x3->{o1,o2} x4->{o1,o2}  alias(x3,x4)=true
   k=1: x3->{o1} x4->{o2}  alias(x3,x4)=false
-- strong update: x2 = a; x2 = b;  box.0 = a; box.0 = b; x4 = box.0
   flow-insensitive pairs: {(0, 2), (0, 4), (1, 2), (1, 4), (2, 4)}
   flow-sensitive   pairs: {(1, 2), (1, 4), (2, 4)}
-- soundness + precision over 1500 random programs (8 vars, 26 stmts, calls and ifs)
   Steensgaard field-insens   may-alias pairs (sum over programs): 40596
   Steensgaard fiel …[clipped]
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook && (/tmp/cb_target_shared/release/examples/alias_analysis_points_to > /tmp/alias.out 2>&1 & sleep 8; kill $! 2>/dev/null; cat /tmp/alias.out | head -30)"}
--- result ---
-- Andersen vs Steensgaard: p=&a; q=&b; r=p; r=q
   Andersen: x0->{o1} x1->{o2} x2->{o1,o2}   alias(x0,x1)=false
   Steensgaard alias(x0,x1)=true (a and b were unified through r), 4 classes
-- field sensitivity: box.0 = a; box.1 = b; x3 = box.0; x4 = box.1
   field-sensitive=true: x3->{o1} x4->{o2}  alias(x3,x4)=false
   field-sensitive=false: x3->{o1,o2} x4->{o1,o2}  alias(x3,x4)=true
-- context sensitivity: x3 = id(x1); x4 = id(x2)
   k=0: x3->{o1,o2} x4->{o1,o2}  alias(x3,x4)=true
   k=1: x3->{o1} x4->{o2}  alias(x3,x4)=false
-- strong update: x2 = a; x2 = b;  box.0 = a; box.0 = b; x4 = box.0
   flow-insensitive pairs: {(0, 2), (0, 4), (1, 2), (1, 4), (2, 4)}
   flow-sensitive   pairs: {(1, 2), (1, 4), (2, 4)}
-- soundness + precision over 1500 random programs (8 vars, 26 stmts, calls and ifs)
   Steensgaard field-insens   may-alias pairs (sum over programs): 40596
   Steensgaard fiel …[clipped]
````

**Bash**
````text
{"command": "sed -i 's/&\\[(300usize, 40usize), (1200, 150), (4000, 450)\\]/\\&[(150usize, 20usize), (400, 60), (900, 130)]/' examples/compilers_runtimes/alias_analysis_points_to.rs && CARGO_TARGET_DIR=/tmp/cb_target_shared cargo run --release --example alias_analysis_points_to 2>&1 | tail -14", "timeout": 300000}
--- result ---
Exit code 1
sed: 1: "examples/compilers_runt ...": invalid command code e
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook && sed -i 's/&\\[(300usize, 40usize), (1200, 150), (4000, 450)\\]/\\&[(150usize, 20usize), (400, 60), (900, 130)]/' examples/compilers_runtimes/alias_analysis_points_to.rs && CARGO_TARGET_DIR=/tmp/cb_target_shared cargo run --release --example alias_analysis_points_to 2>&1 | tail -14", "timeout": 300000}
--- result ---
Exit code 1
sed: 1: "examples/compilers_runt ...": invalid command code e
````

**Bash**
````text
{"command": "python3 - <<'E'\np='examples/compilers_runtimes/alias_analysis_points_to.rs'\ns=open(p).read()\ns=s.replace(\"&[(300usize, 40usize), (1200, 150), (4000, 450)]\",\"&[(150usize, 20usize), (400, 60), (900, 130)]\")\nopen(p,'w').write(s)\nE\ntime CARGO_TARGET_DIR=/tmp/cb_target_shared cargo run --release --example alias_analysis_points_to 2>&1 | tail -14", "timeout": 300000}
--- result ---
   Andersen k0 field-insens   may-alias pairs (sum over programs): 32574
   Andersen k0 field-sens     may-alias pairs (sum over programs): 30773
   Andersen k1 field-sens     may-alias pairs (sum over programs): 29132
   flow-sensitive (end)       may-alias pairs (sum over programs): 1344
   Steensgaard strictly coarser than Andersen on 872/1500 programs
-- scaling (large generated programs, k=0, field-sensitive; times are machine dependent)
    stmts   vars |   and(ms)      moved   merged | naive(ms)      moved | steens(ms) classes |  and prs   st prs
      150     20 |      0.29      10509       77 |     40.12      56740 |      0.03      27 |      190      190
      400     60 |     10.39     656623      235 |    134.54    2778104 |      0.17      67 |     1770     1770
      900    130 |    355.59    4326044      554 |   1366.85   24031938 |     27.31     138 |     8384     8385
-- o …[clipped]
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook && python3 - <<'E'\np='examples/compilers_runtimes/alias_analysis_points_to.rs'\ns=open(p).read()\ns=s.replace(\"&[(300usize, 40usize), (1200, 150), (4000, 450)]\",\"&[(150usize, 20usize), (400, 60), (900, 130)]\")\nopen(p,'w').write(s)\nE\ntime CARGO_TARGET_DIR=/tmp/cb_target_shared cargo run --release --example alias_analysis_points_to 2>&1 | tail -14", "timeout": 300000}
--- result ---
   Andersen k0 field-insens   may-alias pairs (sum over programs): 32574
   Andersen k0 field-sens     may-alias pairs (sum over programs): 30773
   Andersen k1 field-sens     may-alias pairs (sum over programs): 29132
   flow-sensitive (end)       may-alias pairs (sum over programs): 1344
   Steensgaard strictly coarser than Andersen on 872/1500 programs
-- scaling (large generated programs, k=0, field-sensitive; times are machine dependent)
    stmts   vars |   and(ms)      moved   merged | naive(ms)      moved | steens(ms) classes |  and prs   st prs
      150     20 |      0.29      10509       77 |     40.12      56740 |      0.03      27 |      190      190
      400     60 |     10.39     656623      235 |    134.54    2778104 |      0.17      67 |     1770     1770
      900    130 |    355.59    4326044      554 |   1366.85   24031938 |     27.31     138 |     8384     8385
-- o …[clipped]
````

**Bash**
````text
{"command": "time /tmp/cb_target_shared/release/examples/alias_analysis_points_to >/dev/null; wc -l examples/compilers_runtimes/alias_analysis_points_to.rs", "timeout": 100000}
--- result ---
/tmp/cb_target_shared/release/examples/alias_analysis_points_to > /dev/null  0.83s user 0.01s system 30% cpu 2.735 total
    1096 examples/compilers_runtimes/alias_analysis_points_to.rs
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook && time /tmp/cb_target_shared/release/examples/alias_analysis_points_to >/dev/null; wc -l examples/compilers_runtimes/alias_analysis_points_to.rs", "timeout": 100000}
--- result ---
/tmp/cb_target_shared/release/examples/alias_analysis_points_to > /dev/null  0.83s user 0.01s system 30% cpu 2.735 total
    1096 examples/compilers_runtimes/alias_analysis_points_to.rs
````

**Write**
````text
{"file_path": "/Users/genuinebasilnt/projects/flowforge/cookbook/examples/compilers_runtimes/loop_optimizations.rs", "content": "//! RECIPE 823 (compilers): loop optimisations on a CFG IR: natural loops, LICM, strength reduction, unrolling, bounds-check hoisting, plus dependence-driven interchange / fusion / fission.\n//! LEVEL: intermediate\n//! Use in: optimising compilers (LLVM LICM / IndVars / LoopUnroll / LoopInterchange, GCC, V8 TurboFan, HotSpot C2), query-expression JITs, numeric kernels.   Run: cargo run --release --example loop_optimizations\n#![allow(dead_code)]\n//!\n//! WHY LOOPS: programs spend nearly all their time in loops, so a saving per iteration is multiplied by the trip count.\n//! IR: registers hold i64, three arrays of 16 cells, blocks end in `Jmp/Br/Ret`. `Load`/`Store` are UNCHECKED (out of range is\n//! an `Ub` error in the interpreter, never legal), the front e …[clipped]
--- result ---
File created successfully at: /Users/genuinebasilnt/projects/flowforge/cookbook/examples/compilers_runtimes/loop_optimizations.rs (file state is current in your context — no need to Read it back)
````

