# FlowForge Roadmap and Idea Bank

Living list of everything we said "later" to. Move items into `tasks/` as real stages when their time comes.

## 1. Stage ladder

Done (written, waiting for you to implement): 01 hello, 02 bad-input, 03 shape, 04 references, 05 cycles,
06 order-basics, 07 order-invariants, 08 scale.

Next stages to write:
- 09 sequential executor (async/await, fake tasks that sleep, per-task timeout)
- 10 concurrent executor (`JoinSet`, `Semaphore`, concurrency limit never exceeded; needs in-process hooks, so extend the `Engine` trait and add `src/lib.rs`)
- 11 cancellation and graceful shutdown (`select!`, cooperative cancel)
- 12 retries with backoff and jitter
- 13 critical path (DAG DP), priority policies, "why is this task ready/blocked"
- 14 persistence and restart recovery (Postgres/SQLx or SQLite first)
- 15 REST API (axum), consistent errors, pagination, idempotency keys
- 16 SSE event stream with replay (`Last-Event-ID`)
- 17 CLI client (clap + reqwest)
- 18 outbox + idempotent consumers, then Pub/Sub, then GCP deploy (Cloud Run, Terraform) and observability

## 2. Far roadmap (from you, original list)
Type-safe DSL + bytecode VM; lineage query engine; distributed system with partitioning and lease fencing;
resource-aware bin packing and fair scheduler; dynamic DAGs and control-flow primitives; SIMD + atomics and
zero-cost hot paths; WASM tasks; event sourcing.

## 3. Idea tracks
- **DBMS internals:** WAL + crash recovery (ARIES basics), B+tree, LSM-tree (memtable, SSTables, compaction, bloom filters), buffer pool (clock, LRU-K), MVCC and snapshot isolation, 2PL vs OCC, cost-based query planner, volcano vs vectorized execution, mini SQL engine over execution state, checkpointing, Raft-replicated log.
- **Compilers/languages:** lexer, Pratt parser, AST to typed IR, Hindley-Milner / bidirectional type checking, SSA and optimizations, register allocation, Cranelift/LLVM backend, incremental compilation (salsa), LSP for the DSL.
- **Search/indexing:** trigram inverted index (Russ Cox, "Regular Expression Matching with a Trigram Index"), posting-list compression (varint, delta, roaring), BM25, FSTs, Levenshtein automata, suffix arrays.
- **Vector search and discovery:** embeddings and metrics (cosine, L2, dot), brute-force kNN with SIMD, LSH, product/scalar/binary quantization, IVF, HNSW, DiskANN/Vamana, recall@k vs latency, hybrid BM25 + vector with reciprocal rank fusion, filtered ANN, reranking; MinHash/SimHash, Count-Min Sketch, HyperLogLog, Bloom filters. FlowForge uses: similar past failures, log clustering, duplicate workflows, next-task recommendations, trace anomaly detection, lineage queries mixing graph traversal and similarity.
- **Rate limiting (own track):** fixed window, sliding log, sliding counter, token bucket, leaky bucket, GCRA, adaptive concurrency limits (AIMD, gradient), per-tenant fair queuing, distributed limiting (Redis Lua, sharded counters, local+global hybrid), load shedding, retry budgets, circuit breakers. Build a burst/fairness harness to compare.
- **Systems/perf:** lock-free queues and memory ordering, io_uring, arena/slab allocators, SoA layouts, perf/flamegraph, deterministic simulation testing, fuzzing.
- **Distributed:** Raft, consistent and rendezvous hashing, SWIM gossip, CRDTs, vector clocks / HLC, 2PC and sagas, Jepsen-style fault injection, time-travel debugger on the event log.
- **Scheduler algorithms:** min-cost flow, Hungarian matching, dominant resource fairness, bin-packing heuristics, dynamic topological order, Tarjan SCC, dominator trees.

## 4. Pending lessons and exercises (promised, not yet taught)
- Index-graph / arena pattern in Rust (Vec indices vs `HashMap<String,_>` vs `Rc<RefCell>`)
- DAG DP pattern for critical path
- Property-test shrinking (our harness generates but does not shrink; show quickcheck/proptest)
- Profiling lesson: `cargo flamegraph`, criterion, reading a flamegraph
- Add a `[profile.release] debug = 1` and profile stage 8
- Switch stage 6 output to `BufWriter` over `stdout().lock()` and measure
- Question: why does ripgrep exit 2 on error while we use 1? (stage 2)
- Question: report the first error or all errors from `validate`? (stage 4)
- Question: `TaskId` newtype vs `String`; `deny_unknown_fields` or not? (stage 3)
- Compare Kahn vs DFS-colouring after finishing one (stage 5)
- Compare a min-heap tie-break against BTreeSet and discuss complexity (stage 7)
- Read Biome's `biome_rowan` and `biome_diagnostics` before teaching from them
- Pick specific corrode.dev articles per stage (none read yet)
- Teaching topics to rotate: error design, newtypes, builder/typestate, trait design and object safety, iterators vs collect, `Cow`, `Arc`/interior mutability, lifetimes in APIs, unsafe boundaries, async cancellation safety, benchmarking, CI and lints, docs/doctests, workspace layout, feature flags

## 5. Reference repos and resources
Verified reachable on 2026-11-25 unless noted.
- Std source: https://github.com/rust-lang/rust (BinaryHeap: library/alloc/src/collections/binary_heap/mod.rs)
- BurntSushi: ripgrep (crates/core/main.rs, messages.rs, Cargo.toml profiles), regex and regex-automata, memchr, walkdir, quickcheck, jiff; essay https://blog.burntsushi.net/rust-error-handling/
- Jon Gjengset: left-right, evmap, inferno, rust-ci-conf; Crust of Rust (YouTube); *Rust for Rustaceans*
- dtolnay: serde, thiserror, anyhow
- tokio (`tokio/src/sync`), petgraph (https://docs.rs/petgraph/latest/petgraph/algo/index.html; direct file links in the repo 404, use docs.rs)
- oxc (`crates/oxc_allocator` read; `crates/oxc_parser` not yet), biome (`biome_rowan`, `biome_diagnostics`, not yet read)
- corrode.dev blog: https://corrode.dev/blog/
- Rust API Guidelines https://rust-lang.github.io/api-guidelines/, Perf Book https://nnethercote.github.io/perf-book/, Nomicon https://doc.rust-lang.org/nomicon/
- Books/courses: *Database Internals*, CMU 15-445/721, *Crafting Interpreters*, DDIA; papers: Raft, Dynamo, Spanner
- Dead links to avoid: petgraph `src/algo/*.rs` GitHub paths, jonhoo/rust-for-rustaceans-code

### More resources (links verified reachable 2026-11-25; none read in depth yet, so say so when citing)
- Rust learning: Comprehensive Rust https://google.github.io/comprehensive-rust/ , Rust Design Patterns https://rust-unofficial.github.io/patterns/ , Effective Rust https://www.lurklurk.org/effective-rust/ , Rust Atomics and Locks https://marabos.nl/atomics/ , Too Many Lists https://rust-unofficial.github.io/too-many-lists/ , Tokio tutorial https://tokio.rs/tokio/tutorial , Async Book https://rust-lang.github.io/async-book/ , rustlings https://github.com/rust-lang/rustlings , This Week in Rust https://this-week-in-rust.org/
- Blogs: matklad https://matklad.github.io/ (Pratt parsing post: https://matklad.github.io/2020/04/13/simple-but-powerful-pratt-parsing.html), fasterthanli.me https://fasterthanli.me/ , Jon Gjengset https://www.youtube.com/@jonhoo , "Parse, don't validate" https://lexi-lambda.github.io/blog/2019/11/05/parse-don-t-validate/
- Big Rust codebases: rust-analyzer https://github.com/rust-analyzer/rust-analyzer , cargo https://github.com/rust-lang/cargo , clippy https://github.com/rust-lang/rust-clippy , wasmtime https://github.com/bytecodealliance/wasmtime , DataFusion https://github.com/apache/datafusion , tantivy https://github.com/quickwit-oss/tantivy , qdrant https://github.com/qdrant/qdrant , Temporal Rust core https://github.com/temporalio/sdk-core
- Databases: CMU 15-445 https://15445.courses.cs.cmu.edu/ , mini-lsm https://github.com/skyzh/mini-lsm , toydb (Rust) https://github.com/erikgrinaker/toydb , PingCAP talent-plan https://github.com/pingcap/talent-plan , Database Internals companion https://www.databass.dev/
- Distributed: Raft https://raft.github.io/ , MIT 6.824 https://pdos.csail.mit.edu/6.824/ , Maelstrom https://github.com/jepsen-io/maelstrom , Fly.io Gossip Glomers https://fly.io/dist-sys/
- Compilers/search: Crafting Interpreters https://craftinginterpreters.com/ , Russ Cox trigram index https://swtch.com/~rsc/regexp/regexp4.html
- Vectors: ANN benchmarks https://ann-benchmarks.com/ , HNSW paper https://arxiv.org/abs/1603.09320
- Rate limiting: Stripe https://stripe.com/blog/rate-limiters , governor crate https://github.com/boinkor-net/governor , tower limit https://docs.rs/tower/latest/tower/limit/index.html
- Testing/perf: loom https://github.com/tokio-rs/loom , turmoil https://github.com/tokio-rs/turmoil , cargo-nextest https://nexte.st/ , Rust Fuzz Book https://rust-fuzz.github.io/book/ , Algorithms for Modern Hardware https://en.algorithmica.org/hpc/

### Cookbook (`cookbook/`)
serde_defaults serde defaults, error_enum error enum, newtype_ids newtype ids, index_graph index graph, heap_tiebreak heap tie-break, bufwriter BufWriter, joinset_semaphore JoinSet + Semaphore, arena_ids arena ids. Planned: DAG DP (critical path, add with stage 13), typestate builder, `Cow`, atomics and memory ordering, `select!` cancellation, retry with jitter, token bucket, trigram index, Pratt parser.

## 6. Working agreement
See `CLAUDE.md`: mentor mode, no solution code unless asked, black-box invariant tests behind the `Engine` trait,
rustlings/CodeCrafters-style stages via `./ff`, and teach production Rust from real repos in every stage.
\n
### 7. Cookbook queue (ideas requested, not yet written; launch in waves)
- Capstones: mini-Redis server (RESP + store + expiry + pub/sub over loopback), mini-Kafka broker (topics, partitions, consumer groups over channels),
  collaborative editor on a text CRDT/OT with simulated network partitions, Raft leader election + log replication simulator (deterministic),
  a bytecode VM with a register allocator and SSA optimiser, a columnar analytics engine (Parquet-like encodings: dictionary, RLE, bit-packing),
  HTTP/1.1 server with the sans-IO pattern on the mini runtime, a git-like content-addressed object store with packfiles and delta compression.
- Systems: cgroups/namespaces concepts via `unshare` on Linux (cfg), ptrace-based syscall tracer (Linux cfg), seccomp filter, eBPF concepts (aya link),
  huge pages/NUMA/CPU affinity, `perf_event_open` counters (Linux cfg), time/TSC and clock sources, signals deep dive, shared memory + semaphores between processes.
- Rust features: more edition-2024 migration cases, `std::simd` status, `Allocator` API status, `generic_const_exprs` status, `async` drop status, `Pin` ergonomics proposals.
- Algorithms: suffix automaton, wavelet tree, van Emde Boas, link-cut trees, HLD, persistent segment tree, LSH variants, learned indexes, FST (finite state transducers),
  Bloom-filtered LSM compaction strategies (leveled vs tiered), succinct data structures (LOUDS), skip-list concurrent version, hazard pointers and epoch reclamation.

### 8. Gap analysis (what the cookbook still lacks), by priority
**P1, FlowForge needs these soon (none exists yet):**
- Database access: SQLx/SQLite or Postgres usage, connection pools, transactions and isolation levels, migrations, prepared statements, optimistic locking, the transactional OUTBOX.
- Metrics and load testing: histograms and percentiles (HdrHistogram-style), Welford mean/variance, Prometheus text format, a small load generator with latency percentiles and coordinated-omission awareness.
- Serialization on the wire: protobuf encoding by hand, schema evolution, MessagePack/CBOR, gRPC framing and HTTP/2 + HPACK.
- Deployment: Dockerfile (cargo-chef), CI, Terraform for Cloud Run, health/readiness endpoints, SIGTERM graceful shutdown, config precedence (env > file > flags), secrets handling.
- Security pitfalls: path traversal, TOCTOU, ReDoS (our NFA is immune), zip bombs, SSRF URL parsing, SQL injection via parameters, XSS escaping, integer overflow in size maths.
**P2, core systems/CS topics not yet covered:**
- Distributed: Raft (log replication + election), Paxos, 2PC/3PC, quorum reads/writes, Chandy-Lamport snapshots, a Wing-Gong LINEARIZABILITY checker, W3C traceparent propagation, clock sync (Cristian/Berkeley).
- Databases: MVCC + snapshot isolation (and write skew), lock manager with deadlock detection, ARIES-style recovery, columnar encodings (dictionary/RLE/bit-packing/delta), hash vs sort-merge join, hash/bitmap indexes.
- Memory and runtimes: garbage collectors (mark-sweep, Cheney copying, generational, RC with cycle collection), a WASM binary decoder + interpreter, register allocation and SSA/dominators, Hindley-Milner inference, LR/PEG/Earley parsers.
- Networking: UDP and multicast, TCP congestion control simulation (Reno/Cubic/BBR), packet header parsing with checksums, socket options (NODELAY, REUSEPORT), TLS handshake model, X.509/ASN.1 DER.
- Concurrency: epoch-based reclamation / hazard pointers, concurrent skiplist, seqlock, priority inversion + inheritance, structured concurrency (CancellationToken/TaskTracker), crossbeam `select!`.
- Performance: explicit SIMD (NEON/SSE/AVX2 + scalar fallback), GEMM optimisation (naive/blocked/SIMD/rayon), PGO notes, zero-copy sendfile/splice.
**P3, Rust craft and tooling:**
- Implementing std traits (FromIterator, Extend, IntoIterator x3, Index, Hash/Eq/Ord consistency, Display with formatter flags), custom serde (Deserialize by hand, `with`, `flatten`, `untagged`, borrowed/Cow, RawValue).
- Multi-crate recipes (need a `crates/` folder): procedural macros (derive/attribute/function-like with syn+quote), `build.rs` codegen, workspaces and feature flags, `#![no_std]`, cdylib + cbindgen header.
- Real testing crates: proptest, loom model checking, cargo-fuzz harnesses, insta snapshots, criterion/divan.
- Data engineering: stream processing with windows/watermarks/late data, MapReduce, time-series compression (Gorilla), HAMT/persistent maps.
- Fun/extra: tiny autodiff neural net, Unicode normalisation and grapheme clusters, Markdown/TOML/glob parsers, Myers diff, decimal/fixed-point money arithmetic.
\n
### 9. Queued wave B (specs agreed, launch as capacity frees)
- **hpc/**: parallel prefix scan and reductions; Jacobi stencil with tiling and rayon; Amdahl/Gustafson scaling with Karp-Flatt serial fraction; STREAM bandwidth and roofline; MPI-style collectives simulation (ring/tree/recursive-doubling allreduce, alpha-beta cost model); parallel sample sort and CSR SpMV; loop optimisation ladder (unrolling, prefetch, fusion, strength reduction).
- **algorithms/** (algorithmic optimisation + advanced): optimisation techniques (amortisation, two pointers, sliding window, difference arrays, binary lifting, sqrt decomposition, meet-in-the-middle), DP optimisations (convex hull trick, divide and conquer, Knuth), range-query techniques (Mo's algorithm, persistent segment tree), HLD + centroid decomposition + LCA, simplex LP, suffix automaton + wavelet tree, k-way merge family (loser tree, galloping/Timsort runs, merge path, LSM compaction, federated search).
- **concurrency/** (concurrent DSA): optimistic lazy skip list, Chase-Lev work-stealing deque, Vyukov MPSC queue, optimistic-lock-coupling B+tree, flat combining and striped counters, concurrent resizable hash map and sharded LRU.
- **microservices/**: transactional outbox + inbox on SQLite (rusqlite is already a dependency) with crash injection at every step, API gateway + service discovery, strangler fig with shadow traffic, leader election with fencing on a shared store, idempotency and deduplication patterns.
\n
### 10. Interview chapter (researched; being written)
Research (web, 2026): the recurring Rust interview themes are ownership/borrowing/NLL, `'static` misconceptions, Box/Rc/Arc/RefCell/Weak and reference cycles, Send/Sync (why Rc is not Send), Mutex vs Condvar vs channels and poisoning, generics vs `dyn Trait` and object safety, closures Fn/FnMut/FnOnce, lazy iterators, and async (Pin, spawn_blocking, Send across await, select cancellation). Coding rounds: linked lists/trees with `Option<Box<_>>` and `Rc<RefCell<_>>`, LRU cache (hash map + doubly linked list, hard in Rust), rate limiter (token bucket), thread pool with bounded queue, and the LeetCode trie set (208, 211, 212, 421, 648, 720, 1268). Sources: techinterview.org Rust/trie/linked-list guides, codeforgeek, mentorcruise, coderpad, hyring, interviewing.io, Effective Rust item 12, quinedot's dyn-Trait guide, too-many-lists.
Intentionally omitted (they are FlowForge stage exercises): topological sort questions (Course Schedule, Alien Dictionary), cycle detection in dependency graphs, critical path.
