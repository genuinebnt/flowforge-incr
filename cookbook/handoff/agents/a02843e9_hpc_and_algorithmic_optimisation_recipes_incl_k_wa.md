# HPC and algorithmic optimisation recipes incl. k-way merge

- Agent ID: `a02843e940dcfe951` (type `general-purpose`, spawn depth 1)
- Ran 2026-11-26T02:49:42 to 2026-11-26T03:09:17 UTC. Cut off by the 5-hour usage limit. It never sent a final report.
- Full transcript: `/Users/genuinebasilnt/.claude/projects/-Users-genuinebasilnt-projects-flowforge/46de2e77-65d5-447d-a9c3-c8a64f095d49/subagents/agent-a02843e940dcfe951.jsonl`

## Verified state after reboot (2026-11-26)

- No files recorded through Write/Edit. It may have edited through shell commands: check the transcript.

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
First read /private/tmp/claude-501/-Users-genuinebasilnt-projects-flowforge/46de2e77-65d5-447d-a9c3-c8a64f095d49/scratchpad/BRIEF.md (including the TRY NEXT requirement) and follow it. Read examples/perf/simd_intrinsics.rs, matmul_optimization.rs, cache_locality.rs, false_sharing.rs, examples/concurrency/thread_pool_work_stealing.rs, examples/algorithms/sorting_searching.rs and sorting_networks_external_sort.rs, and examples/capstones/*.rs headers for style; also ROADMAP.md sections on hpc/ and algorithmic optimisation (read-only). Chapters: examples/hpc/ (exists in layout; create the folder) and examples/algorithms/.

YOUR FILES (RECIPE numbers 880-893; 450-1100 lines each):
examples/hpc/: 
1. parallel_prefix_scan_reduction.rs (880): Hillis-Steele vs Blelloch work-efficient scan, blocked three-phase parallel scan with rayon or std threads, segmented scan, parallel reduction with deterministic (tree) vs nondeterministic float summation and the reproducibility issue, stream compaction via scan; verify vs sequential on 2000 random inputs (integers exactly; floats within tolerance and exactly equal for the fixed-tree variant across thread counts).
2. jacobi_stencil_tiling.rs (881): 2-D 5-point Jacobi/heat stencil: naive, loop-tiled/blocked, row-parallel with rayon, temporal blocking described, ghost cells/halo exchange between subdomains simulated with threads and channels, convergence criterion; verify blocked == naive bit-exactly, parallel == serial, halo version == global grid; print GB/s-ish and speedups.
3. scaling_laws_amdahl_gustafson_roofline.rs (882): Amdahl, Gustafson, Karp-Flatt serial-fraction estimation from measured speedups (measure a real parallel kernel on 1..N threads, fit the serial fraction, assert fit residual bounded using a synthetic deterministic work model so the assert is not machine dependent), the universal scalability law (USL) fit with contention and coherency terms (least squares, recover the planted parameters from synthetic data), STREAM-style bandwidth kernels (copy/scale/add/triad) and a roofline model computing arithmetic intensity for the kernels in the cookbook and classifying memory- vs compute-bound.
4. mpi_collectives_simulation.rs (883): MPI-style collectives over a simulated message-passing network of N ranks (threads + channels): broadcast, reduce, allreduce (ring, recursive doubling, binomial tree, Rabenseifner reduce-scatter+allgather), allgather, alltoall, scatter/gather, barrier; alpha-beta cost model per algorithm with the crossover message sizes; verify results equal the sequential computation for rank counts 1..16 including non-powers of two, and that the measured message counts/bytes equal the cost-model formulas exactly.
5. sparse_kernels_spmv_csr.rs (884): CSR/CSC/COO/ELL/SELL-C-sigma formats, SpMV in each, row-parallel and merge-path load-balanced SpMV, sparse matrix-matrix (Gustavson) and sparse triangular solve with level scheduling, reordering (reverse Cuthill-McKee) to improve locality (measure bandwidth reduction); verify vs dense multiplication on 1000 random matrices (including empty rows/columns and duplicates in COO).
6. parallel_sample_sort_radix.rs (885): parallel sample sort and parallel LSD/MSD radix sort with histogram + prefix-sum scatter, comparison with std sort_unstable and rayon par_sort, skewed-key handling (many duplicates, sorted, reverse), memory-bandwidth analysis; verify sortedness and permutation on 2000 random arrays; printed timings.
7. loop_optimization_ladder.rs (886): a measured ladder on a few kernels (dot product, prefix sum, 3x3 convolution, histogram): baseline, bounds-check elimination idioms (iterators/chunks_exact/get_unchecked avoided), unrolling with multiple accumulators, prefetch hints (cfg), loop fusion/fission, strength reduction, branch removal (cmov/select), SoA vs AoS, alignment and `#[inline]`/`#[cold]`; each step asserted to produce identical output; print the speedup table and a 'why' comment each; no timing asserts.
examples/algorithms/:
8. kway_merge_family.rs (887): the k-way merge family with applications: heap-based merge, tournament/loser tree (fewer comparisons: measure comparison counts and assert loser tree <= heap), merge of k sorted iterators as a lazy `Iterator` adapter (generic over Ord, stable on ties by source index), merging sorted files/runs (external sort pass with block buffers and IO counts), LSM compaction merge with 'newest wins' dedupe and tombstones, merging k sorted linked lists, smallest range covering one element from each of k lists, k-th smallest in sorted matrix / pair sums / ugly numbers, top-k from streams, median of k sorted arrays, two-way merge variants (galloping/exponential search merge as in Timsort; branchless merge), and the 'merge path' parallel merge by diagonal partitioning; verify each against sort-everything oracles on 2000 random inputs including empty lists, duplicates and all-equal.
9. algorithmic_optimization_toolbox.rs (888): algorithmic (not micro) optimisation patterns with measured operation counts: replace O(n^2) with sorting + two pointers, hashing, prefix sums/difference arrays, sliding window with monotonic deque, meet-in-the-middle, sqrt decomposition (and Mo's algorithm), divide-and-conquer DP optimisation / Knuth optimisation / convex hull trick / SMAWK idea described, bitset acceleration, memoisation vs tabulation + state compression, amortised analysis examples (two-stack queue, dynamic array, union-find with path compression), randomised algorithms (quickselect, reservoir sampling, random pivot), approximation (HyperLogLog-lite referenced), early termination/pruning and A*, cache-oblivious ideas (recursive transposition/van Emde Boas layout): each pair (naive, optimised) verified equal on random inputs, op counts printed and the asymptotic gap asserted via counters (not time).
10. amortized_analysis_online_algorithms.rs (889; the course map expects this exact name): amortised analysis with the aggregate, accounting and potential methods demonstrated by instrumented data structures (dynamic array doubling vs additive growth, binary counter increments, splay-tree/ union-find sketches, Fibonacci-heap-lite decrease-key described), ONLINE algorithms and competitive analysis (ski rental deterministic 2-competitive and randomised e/(e-1), paging: LRU/FIFO k-competitive vs OPT/Belady with adversarial sequences, list update move-to-front, online bipartite matching RANKING, load balancing greedy 2-1/m), measuring competitive ratios against offline optimum on adversarial and random inputs and asserting the proven bounds hold on 2000 random instances.
11. approximation_randomized_algorithms.rs (890; the course map expects this exact name): approximation and randomised algorithms: vertex cover 2-approx via maximal matching, set cover greedy H(n), metric TSP MST-doubling 2-approx and Christofides-lite described with 1.5 on tiny instances via brute-force matching, max-cut random 1/2 and local search, k-center greedy 2-approx, knapsack FPTAS, load balancing LPT 4/3-1/(3m), Karger's min-cut with success probability amplification measured vs the bound, randomised quicksort/quickselect expected comparisons, Miller-Rabin and Freivalds' matrix check with error probability measured, skip-list/treap randomisation referenced, MinHash referenced; assert every approximation ratio against brute-force optimum on 1500 small random instances and measured probabilities within confidence bounds.
12. linear_programming_simplex.rs (891; the course map expects this exact name): LP: standard form, the SIMPLEX method with Bland's rule (cycling example demonstrating why), two-phase for infeasible starts, dual and complementary slackness check, sensitivity ranges, unboundedness/infeasibility detection, plus applications modelled as LPs: diet problem, max-flow as LP (compare with examples/algorithms/max_flow_dinic ideas, standalone), bipartite matching LP integrality, and a tiny branch-and-bound for integer programs (knapsack, assignment) with LP relaxation bounds; verify against brute-force vertex enumeration on 1500 random small LPs (objective equality), strong duality (primal == dual) and feasibility of returned solutions.
13. floating_point_ieee754.rs (892; examples/math_science/; course map expects this exact name): IEEE 754 in depth: bit layout decode/encode of f32/f64 by hand and checked against to_bits, subnormals, rounding modes and ties-to-even implemented in software for addition (a soft-float add/mul for binary16 or a custom 8-bit minifloat exhaustively verified against f64 reference), ulp and nextafter, catastrophic cancellation, Kahan/Neumaier/pairwise summation error measured, fused multiply-add benefits, comparison pitfalls (NaN != NaN, total_cmp, -0.0), float formatting round-trip (shortest repr), why `0.1+0.2` and how to test floats (relative+absolute tolerance, ulps distance), and fixed-point/decimal alternatives referenced.
14. decimal_fixed_point_money.rs (893; examples/math_science/): money handling: integer minor units newtypes, decimal fixed-point with scale, rounding modes (half-up, half-even/banker's, floor/ceil toward zero) with exhaustive tests, safe multiplication/division and allocation of remainders (largest remainder method so shares sum exactly), currency with differing exponents, interest/tax computation order pitfalls, overflow-checked arithmetic via checked_* with a typed error, formatting/parsing with locales-lite, a double-entry ledger invariant (sum of postings zero) with property tests, and comparison with f64 showing real drift; verify allocation sums, associativity pitfalls and round-trips on 3000 random cases.
````

## Its own notes (last 8)

> Six forks are writing the 14 recipes in parallel. I'm waiting for their results before verifying and reporting.

> Forks 880 and 881 are done. I'm waiting on the other five.

> Forks 880 to 883 are finished. I'm still waiting on the forks for 884-886, 887-888, 889-890 and 891-893.

> Forks 880 to 883 and 889 to 890 are finished. I'm still waiting on 884-886, 887-888 and 891-893.

> Forks 880 to 883, 889 to 890 and 891 to 893 are finished. I'm still waiting on 884-886 and 887-888.

> Forks 880 to 886 and 889 to 893 are finished. I'm still waiting on 887-888.


## Last 10 tool calls with results

**Read**
````text
{"file_path": "/private/tmp/claude-501/-Users-genuinebasilnt-projects-flowforge/46de2e77-65d5-447d-a9c3-c8a64f095d49/scratchpad/BRIEF.md"}
--- result ---
1	# Common brief for cookbook recipe agents (read fully before starting)
2	
3	Project: Rust learning cookbook at /Users/genuinebasilnt/projects/flowforge/cookbook (standalone cargo workspace, edition 2024, rustc 1.98; NOTE edition 2024 reserves the keyword `gen`, never use it as an identifier). Examples live in examples/<chapter>/<name>.rs (one file = one runnable example; chapters are existing folders only).
4	
5	SCOPE: cookbook only. Never modify ../src, ../tests, ../tasks, ../ff or any FlowForge file, and do not edit cookbook/Cargo.toml, README.md, INDEX.md, check.sh, index.py, layout.py, courses.py, paths.py or anything under courses/, paths/. Do not install tools. File names are FIXED (generated guides reference them): create exactly the names and folders given in your task, no numeric prefix.
6	Dependencies: prefer std only. Already available in the workspace: serde, serde_json, ra …[clipped]
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook && ls examples | head -50; ls examples/hpc examples/algorithms | head -40; head -40 examples/perf/false_sharing.rs; grep -n \"rayon\\|\\[\\[example\\|autoexamples\" Cargo.toml | head; cat gen_manifest.py | head -30"}
--- result ---
error: invalid value 'examples' for '--icons [<WHEN>]'
  [possible values: always, auto, never]

For more information, try '--help'.
error: invalid value 'examples/hpc' for '--icons [<WHEN>]'
  [possible values: always, auto, never]

For more information, try '--help'.
//! RECIPE 85 (perf): false sharing: two threads, two separate counters, one cache line, 5-10x slower.
//! LEVEL: advanced
//! Use in: per-thread/per-worker counters, stats, queues with head/tail indices, any hot shared atomics.   Run: cargo run --release --example false_sharing
//! COMMON USES: per-thread counters/metrics, queue head/tail indices, any hot shared atomics.
#![allow(dead_code)]
//!
//! Cores keep their own copy of each cache line and must agree via a coherence protocol. If thread A writes variable X and
//! thread B writes a DIFFERENT variable Y that happens to sit in the SAME 64-byte line, every write inval …[clipped]
````

**Agent**
````text
{"description": "Write hpc 880-881", "subagent_type": "fork", "prompt": "You are a fork. Do ONLY these files from my task (follow BRIEF fully incl. TRY NEXT, verification, 450-1100 lines each): examples/hpc/parallel_prefix_scan_reduction.rs (880) and examples/hpc/jacobi_stencil_tiling.rs (881). Create examples/hpc folder (mkdir -p). Run gen_manifest.py after. Final reply max 4 lines via SubagentHandback."}
--- result ---
Async agent launched successfully. (This tool result is internal metadata — never quote or paste any part of it, including the agentId below, into a user-facing reply.)
agentId: a1ee312abb3108d6a (internal ID - do not mention to user. Use SendMessage with to: 'a1ee312abb3108d6a', summary: '<5-10 word recap>' to continue this agent.)
The agent is working in the background. You will be notified automatically when it completes. You know nothing about its results until that notification arrives — do not report, assume, or predict them; continue other work or respond to the user in the meantime.
Do not duplicate this agent's work — avoid working with the same files or topics it is using.
output_file: /private/tmp/claude-501/-Users-genuinebasilnt-projects-flowforge/46de2e77-65d5-447d-a9c3-c8a64f095d49/tasks/a1ee312abb3108d6a.output
Do NOT Read or tail this file via the shell tool — it is the f …[clipped]
````

**Agent**
````text
{"description": "Write hpc 882-883", "subagent_type": "fork", "prompt": "You are a fork. Do ONLY these files from my task (follow BRIEF fully incl. TRY NEXT, verification, 450-1100 lines each): examples/hpc/scaling_laws_amdahl_gustafson_roofline.rs (882) and examples/hpc/mpi_collectives_simulation.rs (883). Create examples/hpc folder if missing (mkdir -p). Run gen_manifest.py after. Final reply max 4 lines via SubagentHandback."}
--- result ---
Async agent launched successfully. (This tool result is internal metadata — never quote or paste any part of it, including the agentId below, into a user-facing reply.)
agentId: a5545d5471db1509e (internal ID - do not mention to user. Use SendMessage with to: 'a5545d5471db1509e', summary: '<5-10 word recap>' to continue this agent.)
The agent is working in the background. You will be notified automatically when it completes. You know nothing about its results until that notification arrives — do not report, assume, or predict them; continue other work or respond to the user in the meantime.
Do not duplicate this agent's work — avoid working with the same files or topics it is using.
output_file: /private/tmp/claude-501/-Users-genuinebasilnt-projects-flowforge/46de2e77-65d5-447d-a9c3-c8a64f095d49/tasks/a5545d5471db1509e.output
Do NOT Read or tail this file via the shell tool — it is the f …[clipped]
````

**Agent**
````text
{"description": "Write hpc 884-886", "subagent_type": "fork", "prompt": "You are a fork. Do ONLY these files from my task (follow BRIEF fully incl. TRY NEXT, verification, 450-1100 lines each): examples/hpc/sparse_kernels_spmv_csr.rs (884), examples/hpc/parallel_sample_sort_radix.rs (885), examples/hpc/loop_optimization_ladder.rs (886). mkdir -p examples/hpc. Run gen_manifest.py after. Final reply max 4 lines via SubagentHandback."}
--- result ---
Async agent launched successfully. (This tool result is internal metadata — never quote or paste any part of it, including the agentId below, into a user-facing reply.)
agentId: a20261ca118b078df (internal ID - do not mention to user. Use SendMessage with to: 'a20261ca118b078df', summary: '<5-10 word recap>' to continue this agent.)
The agent is working in the background. You will be notified automatically when it completes. You know nothing about its results until that notification arrives — do not report, assume, or predict them; continue other work or respond to the user in the meantime.
Do not duplicate this agent's work — avoid working with the same files or topics it is using.
output_file: /private/tmp/claude-501/-Users-genuinebasilnt-projects-flowforge/46de2e77-65d5-447d-a9c3-c8a64f095d49/tasks/a20261ca118b078df.output
Do NOT Read or tail this file via the shell tool — it is the f …[clipped]
````

**Agent**
````text
{"description": "Write algorithms 887-888", "subagent_type": "fork", "prompt": "You are a fork. Do ONLY these files from my task (follow BRIEF fully incl. TRY NEXT, verification, 450-1100 lines each): examples/algorithms/kway_merge_family.rs (887) and examples/algorithms/algorithmic_optimization_toolbox.rs (888). Run gen_manifest.py after. Final reply max 4 lines via SubagentHandback."}
--- result ---
Async agent launched successfully. (This tool result is internal metadata — never quote or paste any part of it, including the agentId below, into a user-facing reply.)
agentId: a99bd228ca022cd8c (internal ID - do not mention to user. Use SendMessage with to: 'a99bd228ca022cd8c', summary: '<5-10 word recap>' to continue this agent.)
The agent is working in the background. You will be notified automatically when it completes. You know nothing about its results until that notification arrives — do not report, assume, or predict them; continue other work or respond to the user in the meantime.
Do not duplicate this agent's work — avoid working with the same files or topics it is using.
output_file: /private/tmp/claude-501/-Users-genuinebasilnt-projects-flowforge/46de2e77-65d5-447d-a9c3-c8a64f095d49/tasks/a99bd228ca022cd8c.output
Do NOT Read or tail this file via the shell tool — it is the f …[clipped]
````

**Agent**
````text
{"description": "Write algorithms 889-890", "subagent_type": "fork", "prompt": "You are a fork. Do ONLY these files from my task (follow BRIEF fully incl. TRY NEXT, verification, 450-1100 lines each): examples/algorithms/amortized_analysis_online_algorithms.rs (889) and examples/algorithms/approximation_randomized_algorithms.rs (890). Run gen_manifest.py after. Final reply max 4 lines via SubagentHandback."}
--- result ---
Async agent launched successfully. (This tool result is internal metadata — never quote or paste any part of it, including the agentId below, into a user-facing reply.)
agentId: aee3efb3dd105a046 (internal ID - do not mention to user. Use SendMessage with to: 'aee3efb3dd105a046', summary: '<5-10 word recap>' to continue this agent.)
The agent is working in the background. You will be notified automatically when it completes. You know nothing about its results until that notification arrives — do not report, assume, or predict them; continue other work or respond to the user in the meantime.
Do not duplicate this agent's work — avoid working with the same files or topics it is using.
output_file: /private/tmp/claude-501/-Users-genuinebasilnt-projects-flowforge/46de2e77-65d5-447d-a9c3-c8a64f095d49/tasks/aee3efb3dd105a046.output
Do NOT Read or tail this file via the shell tool — it is the f …[clipped]
````

**Agent**
````text
{"description": "Write LP, float, money 891-893", "subagent_type": "fork", "prompt": "You are a fork. Do ONLY these files from my task (follow BRIEF fully incl. TRY NEXT, verification, 450-1100 lines each): examples/algorithms/linear_programming_simplex.rs (891), examples/math_science/floating_point_ieee754.rs (892), examples/math_science/decimal_fixed_point_money.rs (893). Check math_science folder exists (mkdir -p if not). Run gen_manifest.py after. Final reply max 4 lines via SubagentHandback."}
--- result ---
Async agent launched successfully. (This tool result is internal metadata — never quote or paste any part of it, including the agentId below, into a user-facing reply.)
agentId: a21cb4e902c1e3566 (internal ID - do not mention to user. Use SendMessage with to: 'a21cb4e902c1e3566', summary: '<5-10 word recap>' to continue this agent.)
The agent is working in the background. You will be notified automatically when it completes. You know nothing about its results until that notification arrives — do not report, assume, or predict them; continue other work or respond to the user in the meantime.
Do not duplicate this agent's work — avoid working with the same files or topics it is using.
output_file: /private/tmp/claude-501/-Users-genuinebasilnt-projects-flowforge/46de2e77-65d5-447d-a9c3-c8a64f095d49/tasks/a21cb4e902c1e3566.output
Do NOT Read or tail this file via the shell tool — it is the f …[clipped]
````

**Bash**
````text
{"command": "python3 gen_manifest.py && for n in parallel_prefix_scan_reduction jacobi_stencil_tiling scaling_laws_amdahl_gustafson_roofline mpi_collectives_simulation sparse_kernels_spmv_csr parallel_sample_sort_radix loop_optimization_ladder kway_merge_family algorithmic_optimization_toolbox amortized_analysis_online_algorithms approximation_randomized_algorithms linear_programming_simplex floating_point_ieee754 decimal_fixed_point_money; do CARGO_TARGET_DIR=/tmp/cb_target_shared cargo run --release --example $n >/dev/null 2>/tmp/err_$n.txt && echo \"ok $n $(grep -c warning /tmp/err_$n.txt)\" || echo \"FAIL $n\"; done; grep -L \"TRY NEXT\" examples/hpc/*.rs examples/algorithms/{kway_merge_family,algorithmic_optimization_toolbox,amortized_analysis_online_algorithms,approximation_randomized_algorithms,linear_programming_simplex}.rs examples/math_science/{floating_point_ieee754,decimal_fi …[clipped]
--- result ---
399 examples registered
ok parallel_prefix_scan_reduction 0
ok jacobi_stencil_tiling 0
ok scaling_laws_amdahl_gustafson_roofline 0
ok mpi_collectives_simulation 0
ok sparse_kernels_spmv_csr 0
ok parallel_sample_sort_radix 0
ok loop_optimization_ladder 0
ok kway_merge_family 0
ok algorithmic_optimization_toolbox 0
ok amortized_analysis_online_algorithms 0
ok approximation_randomized_algorithms 0
ok linear_programming_simplex 0
ok floating_point_ieee754 0
ok decimal_fixed_point_money 0
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook && python3 gen_manifest.py && for n in parallel_prefix_scan_reduction jacobi_stencil_tiling scaling_laws_amdahl_gustafson_roofline mpi_collectives_simulation sparse_kernels_spmv_csr parallel_sample_sort_radix loop_optimization_ladder kway_merge_family algorithmic_optimization_toolbox amortized_analysis_online_algorithms approximation_randomized_algorithms linear_programming_simplex floating_point_ieee754 decimal_fixed_point_money; do CARGO_TARGET_DIR=/tmp/cb_target_shared cargo run --release --example $n >/dev/null 2>/tmp/err_$n.txt && echo \"ok $n $(grep -c warning /tmp/err_$n.txt)\" || echo \"FAIL $n\"; done; grep -L \"TRY NEXT\" examples/hpc/*.rs examples/algorithms/{kway_merge_family,algorithmic_optimization_toolbox,amortized_analysis_online_algorithms,approximation_randomized_algorithms,linear_programming_simplex}.rs  …[clipped]
--- result ---
399 examples registered
ok parallel_prefix_scan_reduction 0
ok jacobi_stencil_tiling 0
ok scaling_laws_amdahl_gustafson_roofline 0
ok mpi_collectives_simulation 0
ok sparse_kernels_spmv_csr 0
ok parallel_sample_sort_radix 0
ok loop_optimization_ladder 0
ok kway_merge_family 0
ok algorithmic_optimization_toolbox 0
ok amortized_analysis_online_algorithms 0
ok approximation_randomized_algorithms 0
ok linear_programming_simplex 0
ok floating_point_ieee754 0
ok decimal_fixed_point_money 0
````

