# Vector DB recipes (8 planned) plus capstone

- Agent ID: `ab709a4564a6a8318` (type `general-purpose`, spawn depth 1)
- Ran 2026-11-26T02:46:41 to 2026-11-26T03:08:55 UTC. Cut off by the 5-hour usage limit. It never sent a final report.
- Full transcript: `/Users/genuinebasilnt/.claude/projects/-Users-genuinebasilnt-projects-flowforge/46de2e77-65d5-447d-a9c3-c8a64f095d49/subagents/agent-ab709a4564a6a8318.jsonl`

## Verified state after reboot (2026-11-26)

- `examples/search_vectors/vector_distance_kernels_simd.rs`: runs ok
- `examples/search_vectors/scalar_binary_quantization_rescoring.rs`: runs ok
- `examples/search_vectors/filtered_ann_hybrid_search.rs`: runs ok
- `examples/search_vectors/vector_index_updates_persistence.rs`: runs ok
- `examples/search_vectors/spann_disk_ivf_lite.rs`: FAILS exit 101:  thread 'main' (109033) panicked at examples/search_vectors/spann_disk_ivf_lite.rs:601:5: query-aware pruning should save I/O at similar recall note: run with `RUST_BACKTRACE=1` environment variable to display a backtrace 

"runs ok" means the binary exited 0 once. It does NOT mean the brief is complete.

## How to continue

1. Read the original brief below. It is the definition of done.
2. Compare each deliverable in it against the files on disk. Do not rewrite files that already satisfy it.
3. Fix the failures listed above first. A failing assertion may be a real bug: do not weaken it just to pass.
4. Write whatever is still missing, then run `./check.sh <name-prefix>` and report results truthfully.

### Names in the brief with no matching example file (automatic guess: may include function or crate names)

`ann_evaluation_harness`, `dimensionality_reduction_jl_pca`, `mini_vector_database`

## Original brief and any follow-up messages (verbatim)

````text
First read /private/tmp/claude-501/-Users-genuinebasilnt-projects-flowforge/46de2e77-65d5-447d-a9c3-c8a64f095d49/scratchpad/BRIEF.md and follow it exactly. Also read ALL existing files in examples/search_vectors/ (knn_bruteforce, ivf_flat, product_quantization, hnsw_lite, vamana_diskann_lite, bloom_filter, trigram_index, autocomplete_engine) and examples/perf/simd_intrinsics.rs so you REUSE their ideas but stay standalone (copy small helpers; do not depend on other examples). Topic: VECTOR DATABASES (the course map courses/vector_databases.md lists these as planned; names are FIXED).

YOUR FILES in examples/search_vectors/ (RECIPE numbers 870-877; 500-1300 lines each; seeded synthetic data: gaussian clusters, uniform, and a 'real-like' anisotropic set with low intrinsic dimension; recall@k computed against exact brute force):
1. vector_distance_kernels_simd.rs (870, intermediate): L2, dot, cosine, hamming, inner-product kernels: scalar, unrolled with multiple accumulators, chunked autovectorisation-friendly (chunks_exact), std::arch AVX2/FMA (x86_64) and NEON (aarch64) behind cfg and runtime detection with a scalar fallback, f16/bf16 and i8 storage with widening, the norm-precompute trick for L2 via dot, batch distance of one query vs a contiguous matrix (row-major vs blocked), early-abandon partial distance, and numerical accuracy discussion (float summation order, Kahan); verify every kernel against an f64 scalar oracle within tolerance on 2000 random vectors of many dimensions including non-multiples of the lane width, zero vectors, and huge/small magnitudes; print GFLOP/s-ish and bytes/s (printed only). Any unsafe: SAFETY comment and cfg-gated.
2. scalar_binary_quantization_rescoring.rs (871, intermediate): scalar quantisation (int8 per-dimension min/max, per-vector scale, asymmetric distance computation), binary quantisation (sign bits, Hamming via popcount, multi-bit variants), RaBitQ-style or random rotation + 1-bit with error bounds described, product quantisation vs scalar vs binary on recall/memory/speed (reuse PQ idea but standalone, small), and RESCORING: search compressed codes for oversampled candidates (k * oversample) then rerank with full precision; measure the recall@10 vs oversample factor curve; verify quantise->dequantise error bounds, that rescoring with oversample large enough reaches recall 1.0 relative to exact on the candidate set, and monotone improvement of recall with oversample; print memory per vector.
3. filtered_ann_hybrid_search.rs (872, advanced): filtered ANN and hybrid search: attribute filters (equality, range, set) with PRE-filtering (brute force on selected ids), POST-filtering (over-fetch), IN-ALGORITHM filtering in a small graph index (filter during traversal with expansion through non-matching nodes), selectivity-based planner choosing between them (print the crossover), per-label partitioned or filtered-DiskANN-like label-aware edges described, and HYBRID lexical + vector search: a small BM25 inverted index + dense vector search fused by reciprocal rank fusion and by weighted score normalisation, with a synthetic relevance set to compute nDCG/recall; verify filtered results never violate the filter, exact recall against filtered brute force at high ef, the planner never picks a plan that is more than 3x worse than the best on 300 random queries, and RRF properties (ties, missing docs).
4. vector_index_updates_persistence.rs (873, advanced): operating a vector index: inserts, DELETES via tombstones with graph repair or lazy cleaning in an HNSW-style graph, updates as delete+insert, LSM-style segments (mutable memtable index + immutable segments + merge/compaction with index rebuild, like Lucene/Milvus/Weaviate), WAL for durability, snapshot save/load of the graph to bytes (hand-written format with versioning and checksum), crash recovery tests, concurrency with RwLock/epoch swap of immutable segments, and recall drift after many deletes (measured); verify with 1500 random operation sequences including crash/restart that search results never include deleted ids, every acknowledged insert is findable (exact for tiny n), recall stays above a threshold after compaction, and the serialised index round-trips bit-exactly.
5. spann_disk_ivf_lite.rs (874, advanced): disk-resident ANN in the SPANN/IVF-on-SSD style: centroids in memory, posting lists on 'disk' (a simulated block device counting reads), balanced partitioning with boundary-vector replication (closure assignment with RNG pruning), query-aware dynamic pruning of probed postings, and a comparison with DiskANN-like graph reads in number of I/Os per query for the same recall; also a page-aligned layout for posting lists; verify recall vs exact, I/O counts consistent with the model, and replication increases recall for fixed nprobe on boundary-heavy data.
6. ann_evaluation_harness.rs (875, intermediate): how to evaluate ANN honestly: recall@k definitions (set recall vs distance-ratio), QPS vs recall Pareto curves (the ann-benchmarks methodology), build time and memory, tail latency percentiles, the effect of intrinsic dimensionality and the 'curse of dimensionality' (distance concentration measured), hubness, dataset difficulty measures (relative contrast, local intrinsic dimensionality), out-of-distribution queries, and a generic Index trait harness that runs brute force, IVF-lite and an HNSW-lite (small, standalone) over datasets and prints a Pareto table; verify the harness's recall computation against hand-computed cases and metamorphic properties (adding exact results increases recall, ties handled by distance), and assert that brute force has recall 1.0 and IVF recall is monotone in nprobe on average.
7. dimensionality_reduction_jl_pca.rs (876, intermediate): random projection (Johnson-Lindenstrauss: Gaussian, sparse Achlioptas, SRHT/fast JL with a Walsh-Hadamard transform) with measured distortion vs the JL bound on random point sets, PCA via power iteration/ Jacobi eigen-decomposition on the covariance (standalone small linear algebra), whitening, OPQ-style rotation to balance variance before PQ (show the recall gain with a tiny PQ), and Matryoshka-style truncated embeddings (prefix dimensions) evaluated for recall; verify JL distortion within eps for the chosen k with high probability over 200 trials, PCA eigenvectors orthonormal and reconstruction error equal to the sum of discarded eigenvalues, and orthogonality/ isometry of the Hadamard transform.
8. mini_vector_database.rs (877, advanced, a CAPSTONE of 1500-2500 lines; put the header line as `//! CAPSTONE ...` following the exact header convention used in examples/capstones/*.rs, check one first): an embedded vector database: collections with schema (vector dim/metric, typed metadata fields), insert/upsert/delete/get by id, a write-ahead log + memtable + immutable segments with background-style compaction, per-segment HNSW-lite index plus flat index for small segments, scalar-quantised storage with rescoring, metadata filtering with an inverted index/bitmaps and the pre/post/in-filter planner, hybrid BM25 + vector search with RRF, a query language/builder (top_k, filter expression parser with and/or/not/in/range, score threshold), snapshot/restore, multi-threaded readers with a single writer (RwLock + segment swapping), a tiny line-protocol or RESP-like text API driven in-process, and metrics counters. Verify with a model-based test over 3000 random operations against an exact brute-force oracle (exactness for small collections, recall thresholds for large), crash/restart points (WAL replay), 4-thread read stress (5 passes), and a scripted end-to-end session transcript printed.
Cite (confirm URLs): Malkov-Yashunin HNSW, Subramanya et al. DiskANN, Chen et al. SPANN, Jégou et al. PQ, Gao-Long 'RaBitQ', Aumüller et al. ann-benchmarks (https://ann-benchmarks.com), Gollapudi et al. 'Filtered-DiskANN', Cormack et al. RRF, Johnson-Lindenstrauss refs; cite by title if no confirmed URL.
````

## Its own notes (last 8)

none

## Last 10 tool calls with results

**Bash**
````text
{"command": "python3 - <<'EOF'\np='examples/search_vectors/vector_index_updates_persistence.rs'\ns=open(p).read()\ns=s.replace(\"c + rng.gauss() * 0.8\",\"c + rng.gauss() * 1.6\")\ns=s.replace(\"ef=40)\",\"ef=20)\").replace(\"search_live(q, 10, 40)\",\"search_live(q, 10, 20)\").replace(\"ef: 48, flush_at: 500\",\"ef: 24, flush_at: 500\").replace(\"search_live(&queries[0], 10, 48)\",\"search_live(&queries[0], 10, 24)\").replace(\"search_raw(&queries[1], 48, &|_| true), back.search_raw(&queries[1], 48,\",\"search_raw(&queries[1], 24, &|_| true), back.search_raw(&queries[1], 24,\")\ns=s.replace(\"flush_at: 8, flat_threshold: 16\",\"flush_at: 8, flat_threshold: 7\")\nopen(p,'w').write(s)\nEOF\nCARGO_TARGET_DIR=/tmp/cb_target_shared cargo run --release --example vector_index_updates_persistence 2>&1 | grep -v \"^\\s*Compiling\" | tail -30", "timeout": 600000}
--- result ---
    Blocking waiting for file lock on package cache
    Updating crates.io index
    Blocking waiting for file lock on package cache
    Blocking waiting for file lock on package cache
    Blocking waiting for file lock on build directory
    Finished `release` profile [optimized] target(s) in 1m 18s
     Running `/tmp/cb_target_shared/release/examples/vector_index_updates_persistence`
=== PART A: deleting from a proximity graph (n=3000, dim=16, k=10, ef=20) ===
 deleted strategy   recall@10 dist calls/q   avg degree
     30% tombstone      0.997          283         19.0
     30% repair         0.993          223         23.9
     30% rebuild        0.995          221         19.0
     60% tombstone      0.999          373         19.0
     60% repair         0.999          190         24.0
     60% rebuild        0.998          195         19.1
     80% tombstone      0.999          57 …[clipped]
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook && python3 - <<'EOF'\np='examples/search_vectors/vector_index_updates_persistence.rs'\ns=open(p).read()\ns=s.replace(\"c + rng.gauss() * 0.8\",\"c + rng.gauss() * 1.6\")\ns=s.replace(\"ef=40)\",\"ef=20)\").replace(\"search_live(q, 10, 40)\",\"search_live(q, 10, 20)\").replace(\"ef: 48, flush_at: 500\",\"ef: 24, flush_at: 500\").replace(\"search_live(&queries[0], 10, 48)\",\"search_live(&queries[0], 10, 24)\").replace(\"search_raw(&queries[1], 48, &|_| true), back.search_raw(&queries[1], 48,\",\"search_raw(&queries[1], 24, &|_| true), back.search_raw(&queries[1], 24,\")\ns=s.replace(\"flush_at: 8, flat_threshold: 16\",\"flush_at: 8, flat_threshold: 7\")\nopen(p,'w').write(s)\nEOF\nCARGO_TARGET_DIR=/tmp/cb_target_shared cargo run --release --example vector_index_updates_persistence 2>&1 | grep -v \"^\\s*Compiling\" | tail -3 …[clipped]
--- result ---
    Blocking waiting for file lock on package cache
    Updating crates.io index
    Blocking waiting for file lock on package cache
    Blocking waiting for file lock on package cache
    Blocking waiting for file lock on build directory
    Finished `release` profile [optimized] target(s) in 1m 18s
     Running `/tmp/cb_target_shared/release/examples/vector_index_updates_persistence`
=== PART A: deleting from a proximity graph (n=3000, dim=16, k=10, ef=20) ===
 deleted strategy   recall@10 dist calls/q   avg degree
     30% tombstone      0.997          283         19.0
     30% repair         0.993          223         23.9
     30% rebuild        0.995          221         19.0
     60% tombstone      0.999          373         19.0
     60% repair         0.999          190         24.0
     60% rebuild        0.998          195         19.1
     80% tombstone      0.999          57 …[clipped]
````

**Bash**
````text
{"command": "python3 - <<'EOF'\np='examples/search_vectors/vector_index_updates_persistence.rs'\ns=open(p).read()\ns=s.replace(\"//! COMMON USES: Lucene HNSW segments\",\"//! HONEST RESULT (Part A): on this clustered data recall stays ~0.99+ under all three strategies; the drift you can see is COST: tombstoned\\n//! graphs need ~2x the distance computations at 80% deletes (570 vs ~170 calls/query after repair or rebuild). Harder data (high intrinsic\\n//! dimension, small ef) shows recall loss too: try it via TRY NEXT.\\n//! COMMON USES: Lucene HNSW segments\",1)\nopen(p,'w').write(s)\nEOF\necho ok"}
--- result ---
ok
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook && python3 - <<'EOF'\np='examples/search_vectors/vector_index_updates_persistence.rs'\ns=open(p).read()\ns=s.replace(\"//! COMMON USES: Lucene HNSW segments\",\"//! HONEST RESULT (Part A): on this clustered data recall stays ~0.99+ under all three strategies; the drift you can see is COST: tombstoned\\n//! graphs need ~2x the distance computations at 80% deletes (570 vs ~170 calls/query after repair or rebuild). Harder data (high intrinsic\\n//! dimension, small ef) shows recall loss too: try it via TRY NEXT.\\n//! COMMON USES: Lucene HNSW segments\",1)\nopen(p,'w').write(s)\nEOF\necho ok"}
--- result ---
ok
````

**Write**
````text
{"file_path": "/Users/genuinebasilnt/projects/flowforge/cookbook/examples/search_vectors/spann_disk_ivf_lite.rs", "content": "//! RECIPE 874 (vectors): SPANN-style disk-resident ANN: centroids in RAM, posting lists on a simulated SSD, boundary replication, query-aware pruning, I/O accounting vs a DiskANN-style graph.\n//! LEVEL: advanced\n//! Use in: billion-scale vector search where the vectors do not fit in RAM and the SSD is the bottleneck: count BLOCK READS, not distance computations.   Run: cargo run --release --example spann_disk_ivf_lite\n#![allow(dead_code)]\n//!\n//! THE COST MODEL: on an SSD one random 4 KiB read costs ~80-100 us at queue depth 1, and the next sequential blocks of the same request cost ~5-10 us each.\n//! So an index is judged by (a) how many requests (\"seeks\") a query issues and (b) how many blocks they cover, at a given recall. The simulated\n//! `Device` c …[clipped]
--- result ---
File created successfully at: /Users/genuinebasilnt/projects/flowforge/cookbook/examples/search_vectors/spann_disk_ivf_lite.rs (file state is current in your context — no need to Read it back)
````

**Bash**
````text
{"command": "python3 gen_manifest.py && CARGO_TARGET_DIR=/tmp/cb_target_shared cargo run --release --example spann_disk_ivf_lite 2>&1 | grep -v \"^\\s*Compiling\" | tail -60", "timeout": 600000}
--- result ---
406 examples registered
    Blocking waiting for file lock on package cache
    Blocking waiting for file lock on build directory
    Finished `release` profile [optimized] target(s) in 22.29s
     Running `/tmp/cb_target_shared/release/examples/spann_disk_ivf_lite`
=== replication at FIXED nprobe (same centroids; recall@10 plain -> replicated) ===
separated          replication x1.00 (max 2 copies), space 0.9 MiB vs 0.9 MiB | np=1: 0.938->0.938 np=2: 0.989->0.989 np=3: 0.999->0.999 np=5: 1.000->1.000
boundary-heavy     replication x1.01 (max 3 copies), space 0.9 MiB vs 0.9 MiB | np=1: 0.907->0.907 np=2: 0.985->0.985 np=3: 0.996->0.996 np=5: 0.997->0.997

thread 'main' (74261315) panicked at examples/search_vectors/spann_disk_ivf_lite.rs:513:9:
boundary-heavy: replication should raise recall at fixed nprobe on boundary-heavy data
note: run with `RUST_BACKTRACE=1` environment variable to  …[clipped]
````

**Write**
````text
{"file_path": "/Users/genuinebasilnt/projects/flowforge/cookbook/examples/search_vectors/spann_disk_ivf_lite.rs", "content": "//! RECIPE 874 (vectors): SPANN-style disk-resident ANN: centroids in RAM, posting lists on a simulated SSD, boundary replication, query-aware pruning, I/O accounting vs a DiskANN-style graph.\n//! LEVEL: advanced\n//! Use in: billion-scale vector search where the vectors do not fit in RAM and the SSD is the bottleneck: count BLOCK READS, not distance computations.   Run: cargo run --release --example spann_disk_ivf_lite\n#![allow(dead_code)]\n//!\n//! THE COST MODEL: on an SSD one random 4 KiB read costs ~80-100 us at queue depth 1, and the next sequential blocks of the same request cost ~5-10 us each.\n//! So an index is judged by (a) how many requests (\"seeks\") a query issues and (b) how many blocks they cover, at a given recall. The simulated\n//! `Device` c …[clipped]
--- result ---
File created successfully at: /Users/genuinebasilnt/projects/flowforge/cookbook/examples/search_vectors/spann_disk_ivf_lite.rs (file state is current in your context — no need to Read it back)
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook && python3 gen_manifest.py && CARGO_TARGET_DIR=/tmp/cb_target_shared cargo run --release --example spann_disk_ivf_lite 2>&1 | grep -v \"^\\s*Compiling\" | tail -60", "timeout": 600000}
--- result ---
406 examples registered
    Blocking waiting for file lock on package cache
    Blocking waiting for file lock on build directory
    Finished `release` profile [optimized] target(s) in 22.29s
     Running `/tmp/cb_target_shared/release/examples/spann_disk_ivf_lite`
=== replication at FIXED nprobe (same centroids; recall@10 plain -> replicated) ===
separated          replication x1.00 (max 2 copies), space 0.9 MiB vs 0.9 MiB | np=1: 0.938->0.938 np=2: 0.989->0.989 np=3: 0.999->0.999 np=5: 1.000->1.000
boundary-heavy     replication x1.01 (max 3 copies), space 0.9 MiB vs 0.9 MiB | np=1: 0.907->0.907 np=2: 0.985->0.985 np=3: 0.996->0.996 np=5: 0.997->0.997

thread 'main' (74261315) panicked at examples/search_vectors/spann_disk_ivf_lite.rs:513:9:
boundary-heavy: replication should raise recall at fixed nprobe on boundary-heavy data
note: run with `RUST_BACKTRACE=1` environment variable to  …[clipped]
````

**Bash**
````text
{"command": "python3 - <<'EOF'\np='examples/search_vectors/spann_disk_ivf_lite.rs'\ns=open(p).read()\ns=s.replace('clusters(6000 + 100, dim, 40, 1.2, 1.0, &mut rng), true)','clusters(6000 + 100, dim, 40, 0.5, 1.0, &mut rng), true)')\ns=s.replace(\"Spann::build(data, &cents, k_cent, 0.15, 8, Layout::Aligned)\",\"Spann::build(data, &cents, k_cent, REPL_EPS, 8, Layout::Aligned)\")\ns=s.replace(\"const ENTRY_BYTES_PER_DIM: usize = 4;\",\"const ENTRY_BYTES_PER_DIM: usize = 4;\\n/// Closure slack: a centroid within (1+eps) of the nearest one is a replica candidate. In high dimensions distances\\n/// concentrate (d_2/d_1 is close to 1), so useful eps values are larger than intuition from 2-D pictures suggests.\\nconst REPL_EPS: f32 = 0.25;\")\ns=s.replace(\"Spann::build(&data, &cents, k_cent, 0.15, 8, Layout::Packed)\",\"Spann::build(&data, &cents, k_cent, REPL_EPS, 8, Layout::Packed)\").replac …[clipped]
--- result ---
    Blocking waiting for file lock on build directory
    Finished `release` profile [optimized] target(s) in 23.39s
     Running `/tmp/cb_target_shared/release/examples/spann_disk_ivf_lite`
=== replication at FIXED nprobe (same centroids; recall@10 plain -> replicated) ===
separated          replication x1.00 (max 2 copies), space 0.9 MiB vs 0.9 MiB | np=1: 0.938->0.938 np=2: 0.989->0.989 np=3: 0.999->0.999 np=5: 1.000->1.000
boundary-heavy     replication x1.01 (max 3 copies), space 0.9 MiB vs 0.9 MiB | np=1: 0.232->0.237 np=2: 0.357->0.364 np=3: 0.435->0.443 np=5: 0.555->0.565
anisotropic        replication x1.71 (max 7 copies), space 1.4 MiB vs 0.9 MiB | np=1: 0.560->0.712 np=2: 0.773->0.901 np=3: 0.873->0.968 np=5: 0.962->0.994
uniform            replication x1.00 (max 1 copies), space 0.9 MiB vs 0.9 MiB | np=1: 0.173->0.173 np=2: 0.283->0.283 np=3: 0.368->0.368 np=5: 0.481->0.481

 …[clipped]
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook && python3 - <<'EOF'\np='examples/search_vectors/spann_disk_ivf_lite.rs'\ns=open(p).read()\ns=s.replace('clusters(6000 + 100, dim, 40, 1.2, 1.0, &mut rng), true)','clusters(6000 + 100, dim, 40, 0.5, 1.0, &mut rng), true)')\ns=s.replace(\"Spann::build(data, &cents, k_cent, 0.15, 8, Layout::Aligned)\",\"Spann::build(data, &cents, k_cent, REPL_EPS, 8, Layout::Aligned)\")\ns=s.replace(\"const ENTRY_BYTES_PER_DIM: usize = 4;\",\"const ENTRY_BYTES_PER_DIM: usize = 4;\\n/// Closure slack: a centroid within (1+eps) of the nearest one is a replica candidate. In high dimensions distances\\n/// concentrate (d_2/d_1 is close to 1), so useful eps values are larger than intuition from 2-D pictures suggests.\\nconst REPL_EPS: f32 = 0.25;\")\ns=s.replace(\"Spann::build(&data, &cents, k_cent, 0.15, 8, Layout::Packed)\",\"Spann::build(&data …[clipped]
--- result ---
    Blocking waiting for file lock on build directory
    Finished `release` profile [optimized] target(s) in 23.39s
     Running `/tmp/cb_target_shared/release/examples/spann_disk_ivf_lite`
=== replication at FIXED nprobe (same centroids; recall@10 plain -> replicated) ===
separated          replication x1.00 (max 2 copies), space 0.9 MiB vs 0.9 MiB | np=1: 0.938->0.938 np=2: 0.989->0.989 np=3: 0.999->0.999 np=5: 1.000->1.000
boundary-heavy     replication x1.01 (max 3 copies), space 0.9 MiB vs 0.9 MiB | np=1: 0.232->0.237 np=2: 0.357->0.364 np=3: 0.435->0.443 np=5: 0.555->0.565
anisotropic        replication x1.71 (max 7 copies), space 1.4 MiB vs 0.9 MiB | np=1: 0.560->0.712 np=2: 0.773->0.901 np=3: 0.873->0.968 np=5: 0.962->0.994
uniform            replication x1.00 (max 1 copies), space 0.9 MiB vs 0.9 MiB | np=1: 0.173->0.173 np=2: 0.283->0.283 np=3: 0.368->0.368 np=5: 0.481->0.481

 …[clipped]
````

