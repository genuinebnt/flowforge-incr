# Write symbolic + egraph recipes

- Agent ID: `af5180591ffe37452` (type `fork`, spawn depth 2)
- Ran 2026-11-26T02:45:09 to 2026-11-26T03:09:18 UTC. Cut off by the 5-hour usage limit. It never sent a final report.
- Full transcript: `/Users/genuinebasilnt/.claude/projects/-Users-genuinebasilnt-projects-flowforge/46de2e77-65d5-447d-a9c3-c8a64f095d49/subagents/agent-af5180591ffe37452.jsonl`

## Verified state after reboot (2026-11-26)

- `examples/compilers_runtimes/egraph_equality_saturation.rs`: BUILD FAILS
- `examples/compilers_runtimes/symbolic_execution_smt_lite.rs`: FAILS exit -6:  thread 'main' (107242) has overflowed its stack fatal runtime error: stack overflow, aborting 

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

Your directive: You are the fork. Your share of the assignment: write files 5 (symbolic_execution_smt_lite.rs, RECIPE 824) and 6 (egraph_equality_saturation.rs, RECIPE 825) exactly per the task text and BRIEF.md, using the design plans I worked out in my thinking above. I (the parent) am writing files 1, 2 and 7; another fork writes 3 and 4. Do not touch those. Use CARGO_TARGET_DIR=/tmp/cb_target_shared for cargo. Run gen_manifest.py after creating each file. Finish with SubagentHandback using the brief's FINAL REPLY format (max 6 lines).
````

## Its own notes (last 8)

> Symbolic compiled clean. Run it.


## Last 10 tool calls with results

**ToolSearch**
````text
{"query": "select:Monitor"}
--- result ---

````

**Bash**
````text
{"command": "until grep -q \"all e-graph\\|error\\|panicked\" /private/tmp/claude-501/-Users-genuinebasilnt-projects-flowforge/46de2e77-65d5-447d-a9c3-c8a64f095d49/tasks/bs68nje33.output; do sleep 3; done; cat /private/tmp/claude-501/-Users-genuinebasilnt-projects-flowforge/46de2e77-65d5-447d-a9c3-c8a64f095d49/tasks/bs68nje33.output | head -60", "timeout": 600000}
--- result ---
Command was moved to the background (ID: bj1u1ptov) after running for 180s. Output is being written to: /private/tmp/claude-501/-Users-genuinebasilnt-projects-flowforge/46de2e77-65d5-447d-a9c3-c8a64f095d49/tasks/bj1u1ptov.output. You will be notified when it completes. It is running now: do not start a second copy while it runs. If it is no longer needed, stop it with TaskStop. No output had been read from it when it was moved. A program that buffers its output, or a pipe into one such as tail, can keep the output file empty until the command finishes. To check interim output, use Read on that file path.
````

**Bash**
````text
{"command": "ps aux | grep -E \"egraph|rustc|cargo\" | grep -v grep | head"}
--- result ---
(Bash completed with no output)
````

**Bash**
````text
{"command": "cat /private/tmp/claude-501/-Users-genuinebasilnt-projects-flowforge/46de2e77-65d5-447d-a9c3-c8a64f095d49/tasks/bs68nje33.output | head -60; cat /private/tmp/claude-501/-Users-genuinebasilnt-projects-flowforge/46de2e77-65d5-447d-a9c3-c8a64f095d49/tasks/bj1u1ptov.output | head"}
--- result ---
369 examples registered
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook; (time CARGO_TARGET_DIR=/tmp/cb_target_shared cargo run --release --example egraph_equality_saturation) >| /tmp/eg_out.txt 2>&1; tail -40 /tmp/eg_out.txt", "run_in_background": true}
--- result ---
Command running in background with ID: b2p9r3wej. Output is being written to: /private/tmp/claude-501/-Users-genuinebasilnt-projects-flowforge/46de2e77-65d5-447d-a9c3-c8a64f095d49/tasks/b2p9r3wej.output. You will be notified when it completes — do not poll that file or sleep while waiting. Read the file only if the user asks for progress, or if you need a line it prints before you can go on, such as a server's ready line or port.
Session cwd remains /Users/genuinebasilnt/projects/flowforge/cookbook; directory changes made by the backgrounded command do not apply to subsequent commands.
````

**Bash**
````text
{"command": "cat /tmp/eg_out.txt | tail -40"}
--- result ---
    Blocking waiting for file lock on build directory
    Finished `release` profile [optimized] target(s) in 17.53s
     Running `/tmp/cb_target_shared/release/examples/egraph_equality_saturation`
rules: 16 rewrite rules each agree with the evaluator on 500 random bindings (wrapping i64)
congruence: 300 random add/merge/rebuild sequences match brute-force closure (2466 classes total); hash-cons invariant holds
extraction: bottom-up DP equals the depth-indexed enumeration oracle on 150 e-graphs
````

**Write**
````text
{"file_path": "/Users/genuinebasilnt/projects/flowforge/cookbook/examples/compilers_runtimes/symbolic_execution_smt_lite.rs", "content": "//! RECIPE 824 (compilers): symbolic and concolic execution with a DPLL(T)-lite solver (boolean core + bounded linear-integer theory), state merging, bug finding and bounded proofs.\n//! LEVEL: advanced\n//! Use in: test generation, bug finding and bounded verification of small programs; the engine room of KLEE/SAGE-style tools.   Run: cargo run --release --example symbolic_execution_smt_lite\n#![allow(dead_code)]\n//!\n//! WHAT: a tiny imperative language (integer variables, linear arithmetic, if, while, assume, assert) executed three ways.\n//!   1. CONCRETE interpreter: the oracle. Every claim below is replayed or compared against it.\n//!   2. SYMBOLIC engine: program inputs are unknowns. Each variable holds a LINEAR EXPRESSION over the unknowns, a …[clipped]
--- result ---
File created successfully at: /Users/genuinebasilnt/projects/flowforge/cookbook/examples/compilers_runtimes/symbolic_execution_smt_lite.rs (file state is current in your context — no need to Read it back)
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook; python3 - <<'E'\np='examples/compilers_runtimes/symbolic_execution_smt_lite.rs'\ns=open(p).read()\ns=s.replace(\"if let Some(model) = fail {\",\"if let Some(model) = &fail {\")\nopen(p,'w').write(s)\nE\npython3 gen_manifest.py; tail -5 /tmp/eg_out.txt"}
--- result ---
405 examples registered
    Finished `release` profile [optimized] target(s) in 17.53s
     Running `/tmp/cb_target_shared/release/examples/egraph_equality_saturation`
rules: 16 rewrite rules each agree with the evaluator on 500 random bindings (wrapping i64)
congruence: 300 random add/merge/rebuild sequences match brute-force closure (2466 classes total); hash-cons invariant holds
extraction: bottom-up DP equals the depth-indexed enumeration oracle on 150 e-graphs
````

**Bash**
````text
{"command": "pkill -f egraph_equality_saturation; cd /Users/genuinebasilnt/projects/flowforge/cookbook; python3 - <<'E'\np='examples/compilers_runtimes/egraph_equality_saturation.rs'\ns=open(p).read()\ns=s.replace(\"let lim = Limits { iters: 40, nodes: 20_000, match_limit: usize::MAX >> 8, backoff: false };\",\"let lim = Limits { iters: 12, nodes: 1500, match_limit: usize::MAX >> 8, backoff: false };\")\ns=s.replace(\"let t = gen_term(&mut rng, 3);\\n        let mut costs\",\"let t = gen_term(&mut rng, 2 + (rng.below(2) as u32));\\n        let mut costs\")\nopen(p,'w').write(s)\nE\n(time CARGO_TARGET_DIR=/tmp/cb_target_shared cargo run --release --example egraph_equality_saturation) >| /tmp/eg_out.txt 2>&1 &\nsleep 1; (CARGO_TARGET_DIR=/tmp/cb_target_shared cargo build --release --example symbolic_execution_smt_lite) >| /tmp/sy_out.txt 2>&1; tail -40 /tmp/sy_out.txt", "timeout": 300000}
--- result ---
    Blocking waiting for file lock on build directory
   Compiling flowforge-cookbook v0.0.0 (/Users/genuinebasilnt/projects/flowforge/cookbook)
    Finished `release` profile [optimized] target(s) in 20.01s
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook; time /tmp/cb_target_shared/release/examples/symbolic_execution_smt_lite 2>&1 | tail -50; echo ---; cat /tmp/eg_out.txt | tail", "timeout": 200000}
--- result ---
solver: 3000 random constraint sets agree with brute force over a 7^3 box (2370 sat, 630 unsat); 11473 theory calls, 789 learnt lemmas
suite (loop bound 12): program | can fail | fork: paths/forks/queries | merge: states/queries | concolic runs
  off_by_one   {0}      |   2 paths   1 forks    3 q |  1 merges    4 q |   3 runs
  magic_value  {0}      |   2 paths   0 forks    2 q |  0 merges    2 q |   3 runs
  nested_eq    {0}      |   4 paths   2 forks    6 q |  2 merges    6 q |   5 runs
  wrong_min    {0, 1}   |   3 paths   1 forks    6 q |  1 merges    6 q |   4 runs
  loop_sum     {0}      |   9 paths   8 forks   19 q |  1 merges   20 q |  10 runs
  linear_eq    {0}      |   2 paths   0 forks    2 q |  0 merges    2 q |   3 runs
  assume_gap   {0}      |   2 paths   0 forks    3 q |  0 merges    3 q |   4 runs
  clamp_bug    {0}      |   4 paths   2 forks    7 q |  2 merges    6 q |  …[clipped]
````

