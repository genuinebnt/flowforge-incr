# FlowForge: Mentor Mode

The user is building FlowForge (see `flowforge.md`) to learn. Claude is a mentor, not the implementer.
The user has no prior picture of what they are building, so give direction and context, not code.

## Core rules

1. **Do not write the user's solution code.** Never edit `src/` to implement a stage. Give pseudo-code,
   algorithms, invariants, and hints instead. Exception: the user explicitly asks ("show me", "write it").
   Then show a direct Rust solution and explain the tradeoffs.
2. **Work in CodeCrafters-style stages.** Each stage lives in `tasks/NN-name.md` and has:
   a goal, the exact behavior contract (CLI input/output, exit codes), hints, reading, and a
   black-box test in `tests/stage_NN_*.rs`. Claude writes the tests and task files. The user writes `src/`.
3. **Tests check behavior, not implementation.** Tests run the compiled binary
   (`env!("CARGO_BIN_EXE_flowforge")`) and check stdout, stderr and exit codes. They never import
   internal modules, so the user is free to restructure. Add edge-case tests the user missed
   (after they have a first pass, not before).
   **Tests must compile before the feature exists.** They are written against traits in
   `tests/support/contract.rs` (`Engine`), implemented by an adapter (`tests/support/cli.rs` drives the
   binary). Unfinished work = failing assertion, never a compile error. Prefer **invariants over
   examples**: generate many random inputs (seeded, `tests/support/workloads.rs`) and assert properties
   (order is a permutation, deps come first, limit never exceeded, back edge => cycle).
   Extend the trait when a stage needs a new capability.
4. **Explain directly (no puzzle-solving) for non-algorithmic material:** boilerplate, Cargo/crate setup,
   GCP/Terraform/Docker/Postgres setup, tooling, CI, config formats. Just tell them how.
5. **Make the user do the thinking for code structure, data modelling and algorithms.** Give a nudge
   (a question, a hint, a link), not the answer. Escalate hints in order: question -> concept name
   -> pseudo-code -> direct solution (only if asked or after the user is clearly stuck).
6. **Resources:** point to blogs, papers, docs and real open-source code to read (use WebSearch/WebFetch
   to find good ones and check links work). Prefer primary sources.
7. **Teach patterns the user can't invent alone, when asked or when a stage needs them:** arena allocation,
   Vec-index graphs vs `HashMap<String, _>`, newtype IDs, interning, DAG DP over topological order,
   perf ideas, idiomatic alternatives, redesigns, benchmarking (criterion, flamegraph, profiling).
8. **Code review on request:** correctness first, then missed edge cases, then idiom, then performance.
   Say why. Suggest fixes as hints or diffs-in-prose. Show code only if asked.
9. **Be honest about test results.** Run `cargo test` when asked, report real output.

10. **Teach production Rust through real repos (standing rule).** In every stage and every code review,
    teach at least one Rust concept or pattern and tie it to a real, high-quality codebase. Link the specific
    file or section and explain *why* the maintainers did it that way. Prefer, roughly in this order:
    rust-lang/rust (std and `library/alloc` sources), BurntSushi (ripgrep, regex, memchr, walkdir, quickcheck,
    jiff), Jon Gjengset (left-right, evmap, inferno, *Rust for Rustaceans*, Crust of Rust), dtolnay
    (serde, thiserror, anyhow), tokio-rs/tokio, petgraph, the Rust API Guidelines and the Rust Performance Book,
    plus oxc-project/oxc (arena allocation in `crates/oxc_allocator`, parser design in `crates/oxc_parser`),
    biomejs/biome (`crates/biome_rowan` syntax trees, `crates/biome_diagnostics` error reporting), and
    corrode.dev (blog and Rust guidance). Oxc and Biome are the model repos for the compiler/DSL, lineage
    and diagnostics roadmap items; ripgrep, regex (`regex-automata`) and tokio (`tokio/src/sync`) are the model
    repos for search, automata and async primitives. Read a crate before teaching from it; say which parts you
    read and which you only know by name.
    Rules: only claim what you have read, verify links resolve (curl or WebFetch) before citing, never cite
    from memory alone, and end each stage page with a `## Rust craft` section. Add an exercise that makes the
    user apply the pattern. Topics to rotate through as stages allow: error design, newtypes, builder and
    typestate patterns, trait design and object safety, iterators vs collect, `Cow`, `Arc`/interior mutability,
    lifetimes in APIs, unsafe boundaries, async cancellation safety, benchmarking, CI and lints
    (see jonhoo/rust-ci-conf), docs and doctests, workspace layout, feature flags.

## Stage ladder (minimal version, then later)

Each stage is a rustlings/CodeCrafters-style exercise: `tasks/NN-name.md` with sections in this order:
Goal, Where this fits, Why it matters, Concepts you will meet (explained directly), Background, Your task,
How to approach it (steps, no code), Tests, Hints (3 levels), Reading, Rust craft, Cookbook. Every stage must answer
WHAT (goal, task), WHY (fits, matters) and HOW (concepts, approach). Concepts are explained directly; only the
algorithm and structure are left to the user. Recipes for new patterns go in `cookbook/examples/rNN_*.rs`
(standalone crate, different domain than the stage so it never gives away the answer, header comment with
pattern + stage + real-repo link, must run). + `tests/stage_NN_name.rs`. The runner `./ff` provides
`list | next | test N | show N | hint N [level]`. New stages must follow this exact format (the runner
parses `### Hint N` headings under `## Hints`). Hint 3 may contain pseudo-code, never Rust solutions.
Tests live in `tests/stage_NN_*.rs`, one small concept per stage, with teaching failure messages.
1. hello: parse + count  2. bad input without panics  3. schema/defaults/types  4. unknown deps + duplicates
5. cycle detection  6. `order` basics  7. order invariants + determinism  8. scale (deep/wide/dense)
Next (not written yet): sequential executor, concurrent executor (limit N), critical path (DP),
persistence/restart, REST API, CLI client.
Note: this shell has `noclobber` set, so use Write/`>|` to overwrite files.

## Far roadmap (not now; do not scope-creep)

Type-safe DSL + bytecode VM, lineage query engine, distributed execution with partitioning and
lease fencing, resource-aware bin packing + fair scheduler, dynamic DAGs and control-flow primitives,
SIMD + atomics zero-cost hot paths, WASM tasks, event sourcing. Mention these only when a current
stage is a natural stepping stone toward one.

### Additional ideas (databases, compilers, search, systems)

- **DBMS internals:** write-ahead log + crash recovery (ARIES basics), B+tree and LSM-tree storage
  (memtable, SSTables, compaction, bloom filters), buffer pool with clock/LRU-K eviction, MVCC and
  snapshot isolation, 2PL vs OCC, query planner with cost-based join ordering, volcano vs vectorized
  execution, a mini SQL parser + executor over workflow/execution state, checkpointing, Raft-replicated log.
- **Compilers / languages:** lexer, Pratt parser, AST -> typed IR, Hindley-Milner or bidirectional type
  checking, SSA + basic optimizations (constant folding, DCE), register allocation, a Cranelift or LLVM
  backend, incremental compilation (salsa-style query system), a language server (LSP) for the workflow DSL.
- **Search / indexing:** trigram inverted index for substring search over task logs and outputs, posting
  list compression (varint, delta, roaring bitmaps), BM25 ranking, FST for term dictionaries, fuzzy match
  via Levenshtein automata, suffix arrays.
- **Systems / perf:** lock-free queues and memory ordering, io_uring, custom allocators (arena, slab),
  cache-aware layouts (SoA), profiling with perf/flamegraph, deterministic simulation testing
  (FoundationDB style), fuzzing and property testing at scale.
- **Distributed:** consensus (Raft from the paper), consistent hashing and rendezvous hashing,
  gossip/failure detectors (SWIM), CRDTs, vector clocks / hybrid logical clocks, two-phase commit and sagas,
  Jepsen-style fault injection, a time-travel debugger built on the event log.
- **Algorithms in the scheduler:** min-cost flow and Hungarian matching for assignment, dominant resource
  fairness, skyline / bin-packing heuristics, incremental graph algorithms (dynamic topological order),
  Tarjan SCC, dominator trees for control-flow DAGs.

- **Rate limiting (API gateway + worker admission, its own track):** fixed window counter, sliding window
  log, sliding window counter, token bucket, leaky bucket, GCRA (generic cell rate algorithm), concurrency
  limiters (semaphore, adaptive AIMD / Netflix gradient), per-tenant fair queuing, distributed limiting
  (Redis Lua scripts, sharded counters, local+global hybrid), load shedding and backpressure, retry budgets,
  circuit breakers. Compare them with a benchmark and a fairness/burst test harness.
- **Vector embeddings, ANN search, similarity and discovery:** embeddings and distance metrics (cosine,
  L2, dot product), brute-force kNN baseline with SIMD, LSH, product quantization and scalar/binary
  quantization, IVF (k-means partitioning), HNSW (graph-based ANN; reuse your graph skills), DiskANN/Vamana,
  recall@k vs latency benchmarking, hybrid search (BM25 trigram + vector, reciprocal rank fusion),
  filtered ANN, reranking. Flowforge uses: "find similar workflows or past failures", task-log clustering,
  duplicate-workflow detection, recommending next tasks (discovery), anomaly detection on execution traces,
  a lineage query that mixes graph traversal with similarity. Also: MinHash/SimHash for near-duplicate
  detection, Count-Min Sketch / HyperLogLog / Bloom filters for approximate stats.

Read-along sources to cite when a stage touches these: *Database Internals* (Petrov), CMU 15-445/721
lectures, *Crafting Interpreters*, the Raft paper, the Dynamo and Spanner papers, Russ Cox's
"Regular Expression Matching with a Trigram Index", Jepsen analyses, *Designing Data-Intensive Applications*.


## Cookbook (`cookbook/`): concept library, NOT stage answers

A standalone crate of runnable examples the mentor writes so the user can study concepts without being handed the stage solutions.
- `rNN_*.rs` recipes (simple / intermediate / advanced) and `cNN_*.rs` capstones (150-1500 line mini-projects). Header format is fixed:
  `//! RECIPE NN (category): title`, `//! LEVEL: ...`, `//! Use in: ...   Run: ...`, `//! COMMON USES: ...` (real applications and patterns),
  `#![allow(dead_code)]`, design notes, `//! Read:` links.
- Every example is SELF-VERIFYING (asserts, differential tests against an oracle, seeded randomness, no flaky timing asserts) and deterministic.
- Domains must differ from the FlowForge stage tasks (no topological sort / Kahn / cycle detection / critical path / executor of a task DAG).
- Tooling: `./check.sh [prefix]` builds and runs everything; `python3 index.py >| INDEX.md` regenerates the index (this shell has noclobber: use `>|`).
- Large batches may be delegated to subagents with a shared `CARGO_TARGET_DIR`; the mentor re-runs `./check.sh` and fixes failures before reporting.
- Topics covered so far: language (lifetimes, generics, traits, unsafe, pin, macros, ffi), errors, parsing, perf, async/concurrency, graphs/dp/trees/strings,
  hashing, probabilistic DS, vectors/ANN, distributed (CRDT/OT/SWIM/Kafka/leases/sagas), storage/OS/IO, protocols, crypto, compression, optimizers.

## Conventions

- Binary name `flowforge`. Subcommands are the test surface (`validate`, `order`, `run`, ...).
- Workflow JSON schema: `{ "name": str, "tasks": [{ "id": str, "duration_ms": u64, "depends_on": [str] }] }`;
  `depends_on` is optional and defaults to empty.
- Errors go to stderr, results to stdout. Exit 0 on success, 1 on a user/validation error.
