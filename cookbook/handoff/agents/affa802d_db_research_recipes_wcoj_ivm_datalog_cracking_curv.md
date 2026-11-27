# DB research recipes: WCOJ, IVM, Datalog, cracking, curves, succinct

- Agent ID: `affa802d894eb6ffe` (type `general-purpose`, spawn depth 1)
- Ran 2026-11-26T02:46:41 to 2026-11-26T03:10:41 UTC. Cut off by the 5-hour usage limit. It never sent a final report.
- Full transcript: `/Users/genuinebasilnt/.claude/projects/-Users-genuinebasilnt-projects-flowforge/46de2e77-65d5-447d-a9c3-c8a64f095d49/subagents/agent-affa802d894eb6ffe.jsonl`

## Verified state after reboot (2026-11-26)

- `examples/database/leapfrog_triejoin_worst_case_optimal.rs`: runs ok
- `examples/database/incremental_view_maintenance_dbsp.rs`: runs ok
- `examples/database/datalog_engine_semi_naive.rs`: runs ok
- `examples/database/database_cracking_zone_maps_imprints.rs`: runs ok
- `examples/math_science/space_filling_curves_zorder_hilbert.rs`: runs ok
- `examples/database/succinct_wavelet_fm_index.rs`: BUILD FAILS

"runs ok" means the binary exited 0 once. It does NOT mean the brief is complete.

## How to continue

1. Read the original brief below. It is the definition of done.
2. Compare each deliverable in it against the files on disk. Do not rewrite files that already satisfy it.
3. Fix the failures listed above first. A failing assertion may be a real bug: do not weaken it just to pass.
4. Write whatever is still missing, then run `./check.sh <name-prefix>` and report results truthfully.

### Names in the brief with no matching example file (automatic guess: may include function or crate names)

`consistent_snapshots_sql_logic_tests`

## Original brief and any follow-up messages (verbatim)

````text
First read /private/tmp/claude-501/-Users-genuinebasilnt-projects-flowforge/46de2e77-65d5-447d-a9c3-c8a64f095d49/scratchpad/BRIEF.md and follow it exactly. Also read examples/database/join_algorithms.rs, examples/database/columnar_encodings.rs and examples/data_structures/bitset_rank_select_roaring.rs for style. Topic: DBMS RESEARCH ideas the cookbook has not covered yet. All files in examples/database/ unless stated.

YOUR FILES (RECIPE numbers 840-846; 500-1000 lines each):
1. leapfrog_triejoin_worst_case_optimal.rs (840, advanced): worst-case optimal joins: the triangle query where binary-join plans produce O(N^2) intermediates, AGM bound computation for small queries (fractional edge cover via brute force LP over vertices), Generic Join and LEAPFROG TRIEJOIN (sorted iterators with seek, trie iterator interface open/up/next/seek, variable ordering heuristics), applied to triangles, 4-cliques and a path query; verify result equality vs a nested-loop oracle on 500 random graphs, print intermediate sizes and operation counts vs hash-join plans showing the asymptotic gap on a skewed 'bad' graph, and assert the leapfrog work stays within the AGM-bound-times-log factor on random instances.
2. incremental_view_maintenance_dbsp.rs (841, advanced): incremental view maintenance: z-sets (weights, with negative multiplicities for deletes), the DBSP / differential-dataflow style operators lifted to deltas (map, filter, project, join with the bilinear delta rule d(A join B) = dA join B + A join dB + dA join dB, distinct via integration, group-by aggregates count/sum, a recursive/fixpoint query with a nested timestamp or semi-naive iteration), integration/differentiation operators I and D, delayed/z^-1 feedback; compare against re-running the whole query from scratch after every batch of updates on 500 random update sequences (assert identical results at every step) and print the work saved for small deltas; include a 'materialised view of top-k or join + aggregate' example and counting-based deletion pitfalls.
3. datalog_engine_semi_naive.rs (842, advanced): Datalog: parser for rules/facts, stratified negation with dependency-graph stratification and rejection of unstratifiable programs, naive vs SEMI-NAIVE evaluation (delta relations) with iteration counts, indexes on join columns chosen from the rule bodies, magic-sets-lite for goal-directed queries, aggregation in a stratum (count/min), and examples: transitive closure, same-generation, points-to analysis rules (ties to program analysis), access-control/permission inheritance; verify against a brute-force fixpoint oracle on 500 random programs, naive == semi-naive on all, and print the rule-evaluation work saved.
4. database_cracking_zone_maps_imprints.rs (843, intermediate): lightweight adaptive indexing: ZONE MAPS (per-block min/max with pruning, effectiveness vs data clustering), COLUMN IMPRINTS or small materialised aggregates, DATABASE CRACKING (the column is partially sorted by queries: crack-in-two/three, cracker index as a sorted map of pivots, cost of the first query vs steady state, convergence curve), adaptive merging idea described, sideways cracking for multi-column described, and a comparison with full sort-then-binary-search and with a scan on 2000 random range queries (assert identical result counts; print cumulative work curves showing cracking's amortisation and the crossover point).
5. space_filling_curves_zorder_hilbert.rs (844, intermediate; place in examples/math_science/ if that chapter exists else examples/algorithms/): Z-order (Morton) and Hilbert curve encoding/decoding in 2-D and 3-D (bit interleaving with magic-number spreading and the PDEP-free method, Hilbert via the state-machine/Gray-code algorithm), range-query decomposition into curve intervals (the BIGMIN/LITMAX algorithm for Z-order and an interval-splitting approach for Hilbert), locality metrics (average clustering number, jump distance) comparing row-major, Z, Hilbert, geohash-style and S2/H3-like hierarchical cell ideas described, multi-dimensional clustering for database tables (Z-ordering data skipping in Delta/Iceberg) with partition pruning effectiveness on random rectangle queries; verify encode/decode round trips exhaustively for small grids and randomly for 32-bit coordinates, and that range-query decomposition returns exactly the points in the box (oracle: filter).
6. succinct_wavelet_fm_index.rs (845, advanced): succinct data structures: a rank/select bitvector with two-level sampling (superblock/block counts), a WAVELET TREE/MATRIX over a byte alphabet answering access/rank/select/quantile/range-count, the Burrows-Wheeler transform (via suffix array), BACKWARD SEARCH and the FM-INDEX (count and locate with sampled suffix array), and Elias-Fano encoding of monotone sequences with select; compare space in bytes against plain Vec/suffix array; verify against naive implementations on 2000 random strings/patterns (count/locate exactly match a naive scan; wavelet queries match brute force) and BWT round-trips via inverse; print bits per character vs entropy-ish baselines.
7. consistent_snapshots_sql_logic_tests.rs (846, intermediate): database TESTING ideas used by real engines: a mini sqllogictest-style runner (script format with statement ok/error, query with sort modes and hash thresholds) against your own small in-memory table engine, differential testing of two engine implementations (hash join vs nested loop) with a query generator, METAMORPHIC testing as in SQLancer (ternary logic partitioning TLP: WHERE p vs NOT p vs p IS NULL partitions must union to the whole result; NoREC: optimised vs unoptimised form of the same predicate), test-case shrinking/reduction (delta-debugging) of a failing query against a deliberately injected optimiser bug (inject one: e.g. wrong NULL handling in a pushdown rule), and a coverage-guided mutation of queries; assert the framework FINDS the injected bug within a bounded number of generated queries, that the reducer shrinks the failing case to a small repro, and that the correct engine passes 5000 generated queries.
Cite (confirm URLs): Veldhuizen 'Leapfrog Triejoin', Ngo et al. 'Worst-case optimal join algorithms', Budiu et al. 'DBSP: Automatic Incremental View Maintenance', Idreos et al. 'Database Cracking', Navarro 'Compact Data Structures' / Ferragina-Manzini, Rigger-Su SQLancer papers; cite by title if no confirmed URL.
````

## Its own notes (last 8)

> Insert TRY NEXT into file 1 (after the Read block, before `use`).


## Last 10 tool calls with results

**Write**
````text
{"file_path": "/Users/genuinebasilnt/projects/flowforge/cookbook/examples/math_science/space_filling_curves_zorder_hilbert.rs", "content": "//! RECIPE 844 (math-science): space-filling curves: Morton/Z-order, Hilbert, BIGMIN/LITMAX, range decomposition, data-skipping layouts.\n//! LEVEL: intermediate\n//! Use in: multi-dimensional clustering of tables (Delta/Iceberg Z-order), spatial indexes, geohash/S2 cells, cache-friendly array layouts.   Run: cargo run --release --example space_filling_curves_zorder_hilbert\n//! COMMON USES: Delta Lake `OPTIMIZE ... ZORDER BY` and Iceberg sort/z-order rewrite (data skipping on several columns),\n//! Databricks liquid clustering (Hilbert), UB-trees (Z-order keys in a B-tree, queried with BIGMIN), geohash (Morton on lon/lat\n//! bits, Base32 text), Google S2 (Hilbert curve on the faces of a cube, 64-bit cell ids whose range contains all descendants),\n …[clipped]
--- result ---
File created successfully at: /Users/genuinebasilnt/projects/flowforge/cookbook/examples/math_science/space_filling_curves_zorder_hilbert.rs (file state is current in your context — no need to Read it back)
````

**Bash**
````text
{"command": "python3 gen_manifest.py >/dev/null; CARGO_TARGET_DIR=/tmp/cb_target_shared cargo run --release --example space_filling_curves_zorder_hilbert 2>&1 | tail -50", "timeout": 300000}
--- result ---
    Blocking waiting for file lock on build directory
   Compiling flowforge-cookbook v0.0.0 (/Users/genuinebasilnt/projects/flowforge/cookbook)
    Finished `release` profile [optimized] target(s) in 33.17s
     Running `/tmp/cb_target_shared/release/examples/space_filling_curves_zorder_hilbert`
exhaustive: 10140 (curve,grid,index) cases: Morton/Hilbert round trips, bijection, Hilbert adjacency; xy2d == Skilling up to symmetry
random round trips: 2-D at 32 bits and 3-D at 21 bits per coordinate, Morton (magic numbers vs bit loop) and Hilbert
BIGMIN/LITMAX equal brute force on 38299 out-of-box keys (2-D and 3-D)
interval decomposition == filter oracle (every grid point checked per box); ranges per box and cells visited:
   Hilbert 2-D: 60.1 ranges/box, 629 cells visited/box
   Hilbert 3-D: 75.8 ranges/box, 716 cells visited/box
    Morton 2-D: 130.3 ranges/box, 716 cells visited/box
     …[clipped]
````

**Write**
````text
{"file_path": "/Users/genuinebasilnt/projects/flowforge/cookbook/examples/math_science/space_filling_curves_zorder_hilbert.rs", "content": "//! RECIPE 844 (math-science): space-filling curves: Morton/Z-order, Hilbert, BIGMIN/LITMAX, range decomposition, data-skipping layouts.\n//! LEVEL: intermediate\n//! Use in: multi-dimensional clustering of tables (Delta/Iceberg Z-order), spatial indexes, geohash/S2 cells, cache-friendly array layouts.   Run: cargo run --release --example space_filling_curves_zorder_hilbert\n//! COMMON USES: Delta Lake `OPTIMIZE ... ZORDER BY` and Iceberg sort/z-order rewrite (data skipping on several columns),\n//! Databricks liquid clustering (Hilbert), UB-trees (Z-order keys in a B-tree, queried with BIGMIN), geohash (Morton on lon/lat\n//! bits, Base32 text), Google S2 (Hilbert curve on the faces of a cube, 64-bit cell ids whose range contains all descendants),\n …[clipped]
--- result ---
File created successfully at: /Users/genuinebasilnt/projects/flowforge/cookbook/examples/math_science/space_filling_curves_zorder_hilbert.rs (file state is current in your context — no need to Read it back)
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook && python3 gen_manifest.py >/dev/null; CARGO_TARGET_DIR=/tmp/cb_target_shared cargo run --release --example space_filling_curves_zorder_hilbert 2>&1 | tail -50", "timeout": 300000}
--- result ---
    Blocking waiting for file lock on build directory
   Compiling flowforge-cookbook v0.0.0 (/Users/genuinebasilnt/projects/flowforge/cookbook)
    Finished `release` profile [optimized] target(s) in 33.17s
     Running `/tmp/cb_target_shared/release/examples/space_filling_curves_zorder_hilbert`
exhaustive: 10140 (curve,grid,index) cases: Morton/Hilbert round trips, bijection, Hilbert adjacency; xy2d == Skilling up to symmetry
random round trips: 2-D at 32 bits and 3-D at 21 bits per coordinate, Morton (magic numbers vs bit loop) and Hilbert
BIGMIN/LITMAX equal brute force on 38299 out-of-box keys (2-D and 3-D)
interval decomposition == filter oracle (every grid point checked per box); ranges per box and cells visited:
   Hilbert 2-D: 60.1 ranges/box, 629 cells visited/box
   Hilbert 3-D: 75.8 ranges/box, 716 cells visited/box
    Morton 2-D: 130.3 ranges/box, 716 cells visited/box
     …[clipped]
````

**Bash**
````text
{"command": "python3 - <<'E'\np='examples/math_science/space_filling_curves_zorder_hilbert.rs'\ns=open(p).read()\ns=s.replace('''        } else if w == 2 {\n            assert!(means[0] > 1.5 * means[2] || means[0] < means[2] * 1.5, \"just printed for the reader\");\n        }\n    }''','''        } else {\n            thin.push(means);\n        }\n    }\n    // row-major is wildly asymmetric (a 2x64 box is 2 runs, a 64x2 box is 64); Hilbert treats both orientations alike\n    assert!(thin[0][0] * 10.0 < thin[1][0], \"row-major: tall thin box ~free, wide thin box expensive: {thin:?}\");\n    assert!((thin[0][2] / thin[1][2]).max(thin[1][2] / thin[0][2]) < 1.3, \"Hilbert should be nearly orientation-symmetric: {thin:?}\");\n    assert!(thin[0][1] / thin[1][1] > 1.3 || thin[1][1] / thin[0][1] > 1.3, \"Z is visibly asymmetric: x bits sit below y bits: {thin:?}\");''')\ns=s.replace(\"let mut …[clipped]
--- result ---
BIGMIN scan of 100k Z-sorted points, 200 boxes: visited 94209 keys (+12563 seeks) vs 1471493 for a naive zmin..zmax scan

clustering number (index runs needed to read a box; lower = fewer seeks), mean over 300 random boxes on a 256x256 grid:
 box w x h  row-major     Morton    Hilbert
       8x8        8.0       13.8        7.8
     32x32       32.0       61.3       31.3
      2x64        2.0       69.3       32.7
      64x2       64.0       37.2       33.3
jump distance |index(p) - index(neighbour)| over all 4-neighbours of a 128x128 grid:
     curve           mean          max      % within 16
  RowMajor           64.5          128            50.0%
    Morton           64.5         5462            81.9%
   Hilbert           77.9        13653            83.6%
  (the MEAN is dominated by a few huge jumps at quadrant seams, so compare the fraction of neighbours that stay close)

data skip …[clipped]
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook && python3 - <<'E'\np='examples/math_science/space_filling_curves_zorder_hilbert.rs'\ns=open(p).read()\ns=s.replace('''        } else if w == 2 {\n            assert!(means[0] > 1.5 * means[2] || means[0] < means[2] * 1.5, \"just printed for the reader\");\n        }\n    }''','''        } else {\n            thin.push(means);\n        }\n    }\n    // row-major is wildly asymmetric (a 2x64 box is 2 runs, a 64x2 box is 64); Hilbert treats both orientations alike\n    assert!(thin[0][0] * 10.0 < thin[1][0], \"row-major: tall thin box ~free, wide thin box expensive: {thin:?}\");\n    assert!((thin[0][2] / thin[1][2]).max(thin[1][2] / thin[0][2]) < 1.3, \"Hilbert should be nearly orientation-symmetric: {thin:?}\");\n    assert!(thin[0][1] / thin[1][1] > 1.3 || thin[1][1] / thin[0][1] > 1.3, \"Z is visibly asymmetric: x bits s …[clipped]
--- result ---
BIGMIN scan of 100k Z-sorted points, 200 boxes: visited 94209 keys (+12563 seeks) vs 1471493 for a naive zmin..zmax scan

clustering number (index runs needed to read a box; lower = fewer seeks), mean over 300 random boxes on a 256x256 grid:
 box w x h  row-major     Morton    Hilbert
       8x8        8.0       13.8        7.8
     32x32       32.0       61.3       31.3
      2x64        2.0       69.3       32.7
      64x2       64.0       37.2       33.3
jump distance |index(p) - index(neighbour)| over all 4-neighbours of a 128x128 grid:
     curve           mean          max      % within 16
  RowMajor           64.5          128            50.0%
    Morton           64.5         5462            81.9%
   Hilbert           77.9        13653            83.6%
  (the MEAN is dominated by a few huge jumps at quadrant seams, so compare the fraction of neighbours that stay close)

data skip …[clipped]
````

**Write**
````text
{"file_path": "/Users/genuinebasilnt/projects/flowforge/cookbook/examples/database/succinct_wavelet_fm_index.rs", "content": "//! RECIPE 845 (database): succinct data structures: rank/select bitvector, wavelet matrix, BWT, FM-index, Elias-Fano.\n//! LEVEL: advanced\n//! Use in: full-text and genome search in compressed space, column stores with compressed posting lists, any \"index smaller than the data\".   Run: cargo run --release --example succinct_wavelet_fm_index\n//! COMMON USES: bowtie/BWA read aligners (FM-index over a genome), the `sdsl-lite` library, Elias-Fano posting lists in search\n//! engines (Lucene has Elias-Fano for doc-id sets; PISA/Partitioned Elias-Fano), wavelet trees for rank/quantile queries over\n//! sequences and sorted columns, succinct tries and graph representations, bzip2 (BWT as the transform).\n//! Course: Navarro \"Compact Data Structures\" (the book); Fe …[clipped]
--- result ---
File created successfully at: /Users/genuinebasilnt/projects/flowforge/cookbook/examples/database/succinct_wavelet_fm_index.rs (file state is current in your context — no need to Read it back)
````

**Bash**
````text
{"command": "python3 gen_manifest.py >/dev/null; CARGO_TARGET_DIR=/tmp/cb_target_shared cargo run --release --example succinct_wavelet_fm_index 2>&1 | tail -40; curl -s -o /dev/null -w \"%{http_code}\\n\" -L https://arxiv.org/abs/1206.4300", "timeout": 300000}
--- result ---
   Compiling flowforge-cookbook v0.0.0 (/Users/genuinebasilnt/projects/flowforge/cookbook)
error[E0499]: cannot borrow `r` as mutable more than once at a time
   --> examples/database/succinct_wavelet_fm_index.rs:556:45
    |
556 |         let mut s = random_text(&mut r, 1 + r.below(4), 1 + r.below(40) as usize);
    |                     ----------- ------      ^ second mutable borrow occurs here
    |                     |           |
    |                     |           first mutable borrow occurs here
    |                     first borrow later used by call

error[E0499]: cannot borrow `r` as mutable more than once at a time
   --> examples/database/succinct_wavelet_fm_index.rs:556:61
    |
556 |         let mut s = random_text(&mut r, 1 + r.below(4), 1 + r.below(40) as usize);
    |                     ----------- ------                      ^ second mutable borrow occurs here
    …[clipped]
````

**Write**
````text
{"file_path": "/Users/genuinebasilnt/projects/flowforge/cookbook/examples/database/succinct_wavelet_fm_index.rs", "content": "//! RECIPE 845 (database): succinct data structures: rank/select bitvector, wavelet matrix, BWT, FM-index, Elias-Fano.\n//! LEVEL: advanced\n//! Use in: full-text and genome search in compressed space, column stores with compressed posting lists, any \"index smaller than the data\".   Run: cargo run --release --example succinct_wavelet_fm_index\n//! COMMON USES: bowtie/BWA read aligners (FM-index over a genome), the `sdsl-lite` library, Elias-Fano posting lists in search\n//! engines (Lucene has Elias-Fano for doc-id sets; PISA/Partitioned Elias-Fano), wavelet trees for rank/quantile queries over\n//! sequences and sorted columns, succinct tries and graph representations, bzip2 (BWT as the transform).\n//! Course: Navarro \"Compact Data Structures\" (the book); Fe …[clipped]
--- result ---
File created successfully at: /Users/genuinebasilnt/projects/flowforge/cookbook/examples/database/succinct_wavelet_fm_index.rs (file state is current in your context — no need to Read it back)
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook && python3 gen_manifest.py >/dev/null; CARGO_TARGET_DIR=/tmp/cb_target_shared cargo run --release --example succinct_wavelet_fm_index 2>&1 | tail -40; curl -s -o /dev/null -w \"%{http_code}\\n\" -L https://arxiv.org/abs/1206.4300", "timeout": 300000}
--- result ---
   Compiling flowforge-cookbook v0.0.0 (/Users/genuinebasilnt/projects/flowforge/cookbook)
error[E0499]: cannot borrow `r` as mutable more than once at a time
   --> examples/database/succinct_wavelet_fm_index.rs:556:45
    |
556 |         let mut s = random_text(&mut r, 1 + r.below(4), 1 + r.below(40) as usize);
    |                     ----------- ------      ^ second mutable borrow occurs here
    |                     |           |
    |                     |           first mutable borrow occurs here
    |                     first borrow later used by call

error[E0499]: cannot borrow `r` as mutable more than once at a time
   --> examples/database/succinct_wavelet_fm_index.rs:556:61
    |
556 |         let mut s = random_text(&mut r, 1 + r.below(4), 1 + r.below(40) as usize);
    |                     ----------- ------                      ^ second mutable borrow occurs here
    …[clipped]
````

