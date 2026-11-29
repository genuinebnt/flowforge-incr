# Cookbook ideas from books

Researched 2026-11-26. This is a plan for **reference pages only** (no exercises). The books give topic ideas and further reading. Pages
must use our own text, structure and code. Nothing here is copied from them.

## How to read this file

- **Where** = anneal subject tab and chapter number from `learn-rust/docs/cookbook/OUTLINE.md`. The tab-to-module mapping is my assumption:
  Rust = 1-3, Algorithms = 5, Systems = 6-7, Data = 8-9, Distributed & web = 10-11, Compilers = 12, Testing = 4, Projects = 13.
  `new` marks a chapter that does not exist yet.
- **Kind** = api, pattern, comparison, concept, testing or build.
- **Coverage**: `Covered` = existing code can carry the page, so the book only adds further reading. `Partial` = code exists and the named
  part is missing. `Gap` = no match found. `Gap (planned)` = OUTLINE lists a planned page but gives it no source.
  Paths are under `flowforge/cookbook/examples/`.
- Coverage was judged from the outline, file headers and keyword searches. I did **not** read the `.rs` files through, and I ran none of
  them. Check each `Covered`, `Partial` and `Gap` before writing a page.
- **Basis** (in the Source column) = how much of the cited source I read: **F** = that chapter, item or article in full; **S** = end-of-chapter
  summary plus section headings; **H** = headings or table of contents only; **T** = chapter title only; **N** = file or folder names only.
  With **T**, the page topic is my own proposal suggested by the title. It is not a statement about what the chapter says.
- **P** = priority: 1 first, 2 next, 3 later or further reading only.

## What I actually read

| Book or source | Read | Not read or not reached |
|---|---|---|
| Rust Atomics and Locks, Bos ([free online][a0]) | Ch 10 in full. End-of-chapter summaries of ch 1-9. Section headings of ch 1-10. Part of the preface, including the chapter overview. | Bodies of ch 1-9. `marabos.nl/atomics` redirects to `mara.nl/atomics`. |
| Rust for Rustaceans, Gjengset ([publisher][r4r], [author site][r4rs]) | Publisher page: description and the 13 chapter titles. Author site: updates and errata, which expose a few section names. | **No chapter text and no detailed table of contents.** The publisher's sample chapter 1, detailed contents and index PDFs returned HTTP 403. O'Reilly's page also returned 403. I did not retry or work around either. |
| Rust in Action, McNamara ([publisher][ria]) | Publisher description. The 12 chapter titles from a [Bookshare listing][riatoc] (contents only). The opening excerpt of the [free chapter 1 preview][ria1] (goals, list of example programs, first headings). File names in the [author's code repository][riac], branch `1st-edition`. | No full chapter. No source file opened. O'Reilly returned 403 and Simon & Schuster blocked the request. |
| Zero To Production in Rust, Palmieri ([site][z], [code][zc]) | The full table of contents (ch 1-11, with subsections) from the [official sample PDF][zs]. Two free articles in full: [test suite][z73] and [error handling][z8]. Headings only of the other articles linked below. | The rest of the sample's body text. Articles other than those two. The repository's code. No free text found for 7.5-7.8 or ch 9 (contents only). The articles are older drafts than the current book (for example, they use beta web-framework versions). |
| Extra: Effective Rust, Drysdale ([free online][er]) | Table of contents (35 item titles). Items 7, 24 and 30 in full. | The other 32 items. |
| Extra: The Rustonomicon ([official, free][nom]) | Table of contents. The Exception Safety page in full. | All other pages. |
| Extra: Algorithms for Modern Hardware, Slotin ([free online][amh]) | Table of contents. "Binary Search" and "Getting Accurate Results" in full. Its examples are C++. | All other pages. |

**Links.** All links below returned HTTP 200 on 2026-11-26. Exception: the No Starch book page loaded during research but returned 403 to a
later plain `curl` check, so open it in a browser. "Loads" does not mean "read". I did not check any licence.

**Why these three extras.** Each is free from its official or author site. Effective Rust fills dependency, API and tooling topics, the
Rustonomicon fills unsafe topics, and Algorithms for Modern Hardware connects Algorithms with Systems.

**FlowForge caution.** `CLAUDE.md` keeps cookbook domains away from the stage tasks. None of these ideas needs a task-DAG domain. Rows marked
(FF) sit near later FlowForge stages (workers, shutdown, persistence, API tests). Use another domain and do not give away the stage design.

## Ideas

### Rust: language, types and unsafe

| ID | Proposed page title | Where | Kind | Coverage | Source (basis) | P |
|---|---|---|---|---|---|---|
| R01 | Ownership, moves and lifetimes: a map | Rust 1.1 | concept | Covered: `language/lifetimes.rs`, `language/borrowck_patterns.rs` | [R4R 1 Foundations][r4r] (T); [RiA 4][riatoc] (T), [files][c4] (N) | 3 |
| R02 | Subtyping and variance, with cases that fail to compile | Rust 1.2 | concept | Partial: `language/phantomdata_typed.rs`; no standalone treatment | [R4R 1][r4rs] (errata mentions variance); [Nomicon subtyping][n-sub] (H) | 1 |
| R03 | Type layout, alignment, niches and dynamically sized types | Rust 1.7 | concept | Partial: `unsafe_ffi/repr_layout_ffi.rs`, `perf/struct_packing.rs`, `interview/rust_unsafe_memory_layout_qa.rs` | [R4R 2 Types][r4r] (T); [Nomicon exotic sizes][n-dst] (H) | 2 |
| R04 | Coherence and the orphan rule: what you may implement, and the ways round it | Rust 1.2 | concept | Partial: `std_tour/std_convert_from_into_asref.rs` (newtype section) | [R4R 2][r4r] (T, publisher names trait coherence); [Z2P 8 article][z8] (F) | 1 |
| R05 | Generics or trait objects, and what makes a trait usable as `dyn` | Rust 1.2 | comparison | Covered: `language/dyn_vs_generic.rs`, `patterns/type_erasure_vtable.rs` | [ER 12][er-gen] (H); [R4R 2-3][r4r] (T) | 3 |
| R06 | Designing an interface: unsurprising, flexible, hard to misuse | Rust 1.2 | pattern | Partial: `language/library_api_polish.rs`; no decision checklist | [R4R 3 Designing Interfaces][r4r] (T) | 2 |
| R07 | Default trait methods: grow a trait without breaking implementers | Rust 1.2 | pattern | Partial: `language/library_api_polish.rs`, `language/implementing_std_traits.rs` | [ER 13][er-def] (H) | 3 |
| R08 | Builders: consuming, borrowing and typestate | Rust 1.5 | comparison | Partial: `patterns/typestate_builder.rs`; check whether it compares owned and `&mut self` builders | [ER 7][er-build] (F) | 2 |
| R09 | Parse, don't validate: types that carry domain rules | Rust 1.5 | pattern | Partial: `language/newtype_ids.rs`, `web/backend_request_validation_extractors.rs` | [Z2P 6 article][z6] (H); [ER 1][er-types], [ER 6][er-new] (H) | 1 |
| R10 | Wrapper types, `Deref`, and when not to use it | Rust 1.2 | pattern | Partial: `std_tour/std_convert_from_into_asref.rs` | [R4R errata, ch 3 "Wrapper Types"][r4rs] (errata read) | 3 |
| R11 | Borrowed or owned in signatures, and where `Cow` fits | Rust 1.1 | comparison | Covered: `language/cow.rs`, `std_tour/std_cow_borrow_toowned.rs` | [R4R errata, ch 3 "Borrowed vs. Owned"][r4rs] (errata read) | 3 |
| R12 | Choosing a conversion: `From`, `TryFrom`, `as`, `AsRef`, coercion | Rust 1.2 | comparison | Covered: `language/conversions.rs` | [ER 5][er-cast] (H) | 3 |
| R13 | Method lookup, auto-ref, auto-deref and coercions | Rust 1.3 | concept | Partial: scattered in `interview/rust_ownership_borrowing_qa.rs`, `std_tour/std_ops_traits_overloading.rs` | [Nomicon dot operator][n-dot] (H) | 2 |
| R14 | What safe code may assume about unsafe code: soundness boundaries | Rust 1.7 | concept | Partial: `unsafe_ffi/unsafe_basics.rs`; OUTLINE plans a testing page | [Nomicon safe/unsafe][n-safe], [working with unsafe][n-work] (H); [R4R 9][r4r] (T) | 2 |
| R15 | Aliasing rules that unsafe code must keep | Rust 1.7 | concept | Partial: `std_tour/std_ptr_nonnull_slices_raw.rs`; no focused page | [Nomicon aliasing][n-alias] (H) | 2 |
| R16 | Panic safety: guards that keep data sound while unwinding | Rust 1.7 | pattern | Gap (brief mentions only, e.g. `unsafe_ffi/maybeuninit_fixedvec.rs`, `unsafe_ffi/ffi_c_interop.rs`) | [Nomicon exception safety][n-exc] (F) | 1 |
| R17 | Drop check, and why a generic container's `Drop` constrains lifetimes | Rust 1.7 | concept | Partial: `language/phantomdata_typed.rs` | [Nomicon drop check][n-dropck] (H) | 3 |
| R18 | Leaking is safe: designs that must not rely on `Drop` running | Rust 1.1 | concept | Partial: `language/drop_raii.rs`, `std_tour/std_mem_replace_take_swap_forget.rs` | [Atomics 1 "Leakpocalypse"][a1] (S); [Nomicon leaking][n-leak] (H) | 2 |
| R19 | Unbounded lifetimes from raw pointers | Rust 1.7 | concept | Gap | [Nomicon][n-unb] (H) | 3 |
| R20 | Splitting borrows in safe and unsafe code | Rust 1.1 | pattern | Covered: `std_tour/std_slice_chunks_windows_split.rs`, `language/borrowck_patterns.rs` | [Nomicon][n-split] (H) | 3 |
| R21 | Building `Vec`: raw capacity, drain and zero-sized types | Rust 1.7 | build | Partial: `interview/implement_std_from_scratch.rs` has `MyVec`; check zero-sized handling | [Nomicon Vec][n-vec], [ZSTs][n-zst] (H) | 3 |
| R22 | Declarative or procedural macro, or neither | Rust 1.3 | comparison | Partial: `language/macro_rules.rs` | [R4R 7 Macros][r4r] (T); [ER 28][er-mac] (H) | 2 |
| R23 | A first derive macro: parse, generate, report errors with spans, test | Rust 1.3 | build | Gap (`macro_rules.rs` says it cannot run them and links out) | [R4R 7][r4r] (T); [ER 28][er-mac] (H) | 1 |
| R24 | FFI: what may cross the boundary | Rust 1.7 | pattern | Covered: `unsafe_ffi/ffi_c_interop.rs`, `unsafe_ffi/repr_layout_ffi.rs` | [R4R 11][r4r] (T); [ER 34][er-ffi] (H); [Nomicon FFI][n-ffi] (H) | 3 |
| R25 | Linking, `build.rs` and generated bindings with bindgen | Rust 1.7 | build | Gap (mentions only) | [R4R errata, ch 11 "Link Kinds"][r4rs]; [ER 35][er-bind] (H) | 2 |
| R26 | `no_std`: what `core` and `alloc` give you, and keeping a library compatible | Rust 1.8 new | concept | Gap (`std_tour/std_alloc_layout_global_allocator.rs` touches it; OUTLINE notes there is no `core` or `alloc` reference) | [R4R 12][r4r] (T); [ER 33][er-nostd] (H); [Nomicon beneath std][n-std] (H) | 2 |

### Rust: errors, crates and project tooling

| ID | Proposed page title | Where | Kind | Coverage | Source (basis) | P |
|---|---|---|---|---|---|---|
| P01 | Four audiences for an error: caller, client status, operator log, user message | Rust 1.4 | concept | Partial: `errors/error_chain_retryable.rs`, `web/axum_errors.rs`; the model as a whole is missing | [Z2P 8.1 article][z8] (F) | 1 |
| P02 | Enumerated or opaque errors: choose by what the caller will do | Rust 1.4 | comparison | Covered: `errors/error_enum.rs`, `errors/anyhow_context.rs`, OUTLINE 3.2 `anyhow_thiserror_eyre_error_design` | [Z2P 8.3-8.4][z8] (F); [R4R 4][r4r] (T); [ER 4][er-err] (H) | 3 |
| P03 | Who logs an error: add context while propagating, log where it is handled | Rust 1.4 | pattern | Gap | [Z2P 8.5][z8] (F) | 1 |
| P04 | Error enums that follow layers, not every failing call | Rust 1.4 | pattern | Partial: `errors/error_chain_retryable.rs` | [Z2P 8.4][z8] (F) | 2 |
| P05 | Panic or `Result`: where each belongs | Rust 1.4 | comparison | Partial: `std_tour/std_panic_process_exit_catch.rs`, `std_tour/std_result_methods.rs` | [ER 18][er-panic] (H); [Z2P 6.6-6.7][z6] (H) | 2 |
| P06 | Cargo project layout: lib and bin, modules, workspaces | Rust 3.3 new | build | Gap | [R4R 5 Project Structure][r4r] (T) | 1 |
| P07 | Cargo features and conditional compilation: additive design, testing combinations | Rust 3.3 new | concept | Gap | [R4R errata, ch 5 "Conditional Compilation"][r4rs]; [ER 26][er-feat] (H); [ER 30][er-test] (F, advises testing feature combinations) | 1 |
| P08 | SemVer and minimum supported Rust version: what breaks users | Rust 3.3 new | concept | Gap (`language/library_api_polish.rs` covers `non_exhaustive` only in part) | [ER 21][er-semver] (H); [R4R errata, ch 5 MSRV][r4rs] | 1 |
| P09 | Dependency types in your public API: when to re-export | Rust 3.3 new | pattern | Gap | [ER 24][er-reexp] (F) | 2 |
| P10 | Managing the dependency graph: duplicates, versions, trimming | Rust 3.3 new | concept | Gap | [ER 25][er-dep] (H) | 2 |
| P11 | Visibility and imports as API surface | Rust 1.3 | pattern | Covered: `language/modules_visibility.rs` | [ER 22][er-vis], [ER 23][er-wild] (H) | 3 |
| P12 | rustdoc that cannot rot: doc tests, panic and safety sections, examples | Rust 3.3 new | build | Gap (`library_api_polish.rs` mentions doc tests in its header) | [ER 27][er-doc] (H); [ER 30][er-test] (F) | 1 |
| P13 | Lints and formatting as project policy | Rust 3.3 new | build | Gap | [ER 29][er-clippy] (H); [Z2P 1.5][z1] (H) | 2 |
| P14 | A tooling map: what each cargo tool is for | Rust 3.3 new | comparison | Gap | [ER 31][er-tools] (H); [R4R 13][r4r] (T) | 3 |
| P15 | The fast inner loop: linking, watch mode, editor feedback | Rust 3.3 new | build | Gap. Check every tool's current status: the source's tool choices may be out of date | [Z2P 1.3-1.4 article][z1] (H) | 3 |

### Testing

| ID | Proposed page title | Where | Kind | Coverage | Source (basis) | P |
|---|---|---|---|---|---|---|
| T01 | Which Rust test goes where: unit, integration, doc, example, bench, fuzz | Testing 4.1 | testing | Partial: `dev_tools/testing_patterns.rs`; OUTLINE plans the page | [ER 30][er-test] (F); [R4R 6][r4r] (T) | 1 |
| T02 | Organising integration tests: one crate per file, shared helpers, one binary | Testing 4.5 | testing | Gap | [Z2P 7.3 article][z73] (F) | 1 |
| T03 | Start the real application in a test: shared startup code, port 0, handle returned (FF) | Testing 4.5 | testing | Gap (`std_tour/std_net_tcp_udp_ip_addr.rs` uses port 0, not an application harness) | [Z2P 7.3 article][z73] (F) | 1 |
| T04 | A test API client, so route changes touch one place | Testing 4.6 | testing | Gap | [Z2P 7.3.9][z73] (F) | 2 |
| T05 | Black-box endpoint tests with table-driven bad inputs (FF) | Testing 4.6 | testing | Partial: `web/http_client_server_loopback.rs`, `capstones/job_service_axum.rs` | [Z2P 3.4-3.7][z3] (H); [Z2P 7.3 article][z73] (F) | 2 |
| T06 | An isolated database for each test (FF) | Testing 4.14 | testing | Gap | [Z2P 3.8.3, 3.10.1][z3] (H); [Z2P 7.3 article][z73] (F, shows the setup) | 1 |
| T07 | Mock the service you call: HTTP expectations and failure cases | Testing 4.6 | testing | Gap (planned). `web/http_client_resilience.rs` has a hand-written flaky server | [Z2P 7.2 article][z72] (H) | 1 |
| T08 | Prove error handling: break a dependency on purpose, then check status and report | Testing 4.5 | testing | Gap | [Z2P 8.2 article][z8] (F) | 2 |
| T09 | Test setup through the public API, and scoped mocks | Testing 4.6 | testing | Gap | [Z2P 9.2-9.3][zs] (H) | 3 |
| T10 | Telemetry in tests: initialise once, show logs only on request | Testing 4.5 | testing | Gap | [Z2P 4.5.11 article][z4] (H) | 2 |
| T11 | Property-based testing of input parsers | Testing 4.2 | testing | Covered: OUTLINE 4.2 `shrinking`, `criterion_proptest_insta_testing` | [Z2P 6.13 article][z6] (H) | 3 |
| T12 | First fuzz target, and when to run fuzzing | Testing 4.3 | testing | Gap (planned) | [ER 30][er-test] (F) | 1 |
| T13 | Benchmarks that lie: optimised-away work, latency versus throughput, cold cache, input order, noise | Testing 4.12 | testing | Partial: `perf/bench_harness.rs`; check latency versus throughput and input distribution | [AMH accurate results][h-noise] (F); [ER 30][er-test] (F) | 1 |
| T14 | Choosing a profiler: instrumentation, sampling, simulation, machine-code analysis | Testing 4.12 | comparison | Gap (planned in part) | [AMH sampling][h-events], [simulation][h-sim], [MCA][h-mca] (H) | 2 |
| T15 | Testing reference-counting code, with Miri | Testing 4.10 | testing | Partial: `concurrency/own_arc_refcount.rs` (its header says Miri was not installed) | [Atomics 6 "Testing It", "Miri"][a6] (S) | 2 |
| T16 | A CI pipeline for Rust: test, lint, format, coverage, advisories | Testing 4.1 | build | Gap (planned) | [Z2P 1.5 article][z1] (H); [ER 32][er-ci] (H) | 1 |
| T17 | Tests as design feedback, and keeping test code maintainable | Testing 4.1 | concept | Gap (planned) | [Z2P 7.3.1-7.3.3][z73] (F) | 3 |

### Systems: threads, atomics and locks

| ID | Proposed page title | Where | Kind | Coverage | Source (basis) | P |
|---|---|---|---|---|---|---|
| S01 | Rust concurrency basics: scoped threads, `Send`, `Sync`, interior mutability | Systems 6.1 | concept | Covered: `concurrency/threads_channels.rs`, `concurrency/shared_state.rs` | [Atomics 1][a1] (S) | 3 |
| S02 | Atomic operations by job: stop flag, progress, ids, lazy init | Systems 6.2 | api | Covered: `std_tour/std_atomics_ordering_use_cases.rs` | [Atomics 2][a2] (S) | 3 |
| S03 | Happens-before: the one model behind every ordering | Systems 6.2 | concept | Covered: `concurrency/atomics_ordering.rs`, `concurrency/memory_ordering_litmus.rs` | [Atomics 3][a3] (S) | 3 |
| S04 | Memory-ordering misconceptions, fences and compiler fences | Systems 6.2 | concept | Partial: litmus and atomics files; no misconceptions page | [Atomics 3][a3] (S, section headings) | 2 |
| S05 | Spin lock: from an unsafe interface to a guard | Systems 6.2 | build | Covered: `concurrency/memory_ordering_litmus.rs`, `concurrency/mutex_condvar_channel.rs` | [Atomics 4][a4] (S) | 3 |
| S06 | One-shot channel designs: runtime checks, type-enforced use, borrowed storage, blocking | Systems 6.3 | comparison | Gap (no one-shot channel of our own found) | [Atomics 5][a5] (S) | 1 |
| S07 | `Arc` and `Weak`: why each ordering is there, then optimising | Systems 6.2 | build | Covered: `concurrency/own_arc_refcount.rs` | [Atomics 6][a6] (S) | 3 |
| S08 | What atomic operations compile to on x86-64 and ARM64 | Systems 6.2 | comparison | Gap (SIMD files discuss targets, not atomic instructions) | [Atomics 7][a7] (S) | 1 |
| S09 | Cache coherence, and why a failed compare-and-swap still costs | Systems 7.2 | concept | Partial: `perf/false_sharing.rs`, `concurrency/mutex_condvar_channel.rs`; no coherence protocol walkthrough | [Atomics 7][a7] (S) | 1 |
| S10 | Waiting in the OS: futex, pthreads, `os_unfair_lock`, Windows primitives | Systems 7.3 | comparison | Gap (`mutex_condvar_channel.rs` emulates a futex; no real OS wait comparison) | [Atomics 8][a8] (S) | 1 |
| S11 | A mutex on a real wait primitive: avoid system calls, spin, benchmark | Systems 6.2 | build | Partial: `concurrency/mutex_condvar_channel.rs`; no real address-based wait | [Atomics 9][a9] (S) | 2 |
| S12 | Condition variables: lost and spurious wake-ups, thundering herd | Systems 6.1 | concept | Covered: `concurrency/mutex_condvar_channel.rs`, `interview/concurrency_interview_questions.rs` | [Atomics 9][a9] (S) | 3 |
| S13 | Reader-writer locks and writer starvation | Systems 6.1 | pattern | Covered: `interview/concurrency_interview_questions.rs` (Q4) | [Atomics 9][a9] (S) | 3 |
| S14 | Semaphores: what else they can build | Systems 6.1 | pattern | Covered: `concurrency/mutex_condvar_channel.rs`, `concurrency/joinset_semaphore.rs` | [Atomics 10][a10] (F) | 3 |
| S15 | RCU and the reclamation question: a chooser | Systems 6.3 | comparison | Covered: `concurrency/read_copy_update_and_hazard_patterns.rs`, `concurrency/epoch_hazard_pointer_reclamation.rs` | [Atomics 10][a10] (F) | 3 |
| S16 | A linked list with lock-free reads and locked writers | Systems 6.3 | pattern | Gap | [Atomics 10][a10] (F) | 3 |
| S17 | Queue-based and parking-lot locks: very small mutexes | Systems 6.3 | concept | Gap (parking lot named in passing only) | [Atomics 10][a10] (F) | 2 |
| S18 | Sequence locks, and the data-race problem in the memory model | Systems 6.2 | pattern | Covered: `concurrency/seqlock_and_priority_inversion.rs`; check the data-race caveat | [Atomics 10][a10] (F) | 3 |
| S19 | Async from the ground up: futures, pinning, wakers (FF) | Systems 6.4 | concept | Covered: `async/futures_by_hand.rs`, `async/waker_executor.rs`, `unsafe_ffi/pin_projection.rs` | [R4R 8][r4r] (T; errata names "Pin and Unpin") | 3 |
| S20 | Choosing parallelism: shared memory, worker pool or actors (FF) | Systems 6.1 | comparison | Partial: separate files (`concurrency/actor_model.rs`, `rayon_data_parallelism.rs`, `thread_pool_work_stealing.rs`) and interview Q17; no single chooser | [R4R 10][r4r] (T); [RiA 10][riatoc] (T), [files][c10] (N); [ER 17][er-dead] (H) | 2 |
| S21 | Keeping blocking and CPU-heavy work off the async executor | Systems 6.4 | pattern | Partial: `async/async_patterns.rs`, `interview/rust_async_qa.rs` | [Z2P 10.2.4 article][z10p] (H) | 2 |

### Systems: memory, OS, networking and performance

| ID | Proposed page title | Where | Kind | Coverage | Source (basis) | P |
|---|---|---|---|---|---|---|
| S22 | What the bits mean: integers, floats, endianness, fixed point | Algorithms 5.7 | concept | Covered: `math_science/floating_point_ieee754.rs`, `math_science/decimal_fixed_point_money.rs`, `perf/byte_order_keys.rs` | [RiA 5 Data in depth][riatoc] (T), [files][c5] (N) | 3 |
| S23 | A toy CPU: fetch, decode, execute | Compilers 12.3 | build | Gap (bytecode and WASM VMs exist: `text_and_parsing/bytecode_vm.rs`, `compilers_runtimes/wasm_binary_interpreter.rs`) | [RiA 5 files `ch5-cpu1` to `cpu4`][c5] (N) | 3 |
| S24 | Looking at a running process's memory: pointers, regions, pages | Systems 7.3 | concept | Partial: `os_and_storage/virtual_memory_sim.rs` is a simulation | [RiA 6 Memory][riatoc] (T), [files `memscan`, `meminfo-win`][c6] (N) | 2 |
| S25 | An append-only key-value file with an index and checksums | Data 8.2 | build | Covered: `os_and_storage/wal_append_log.rs`, `capstones/mini_kv_store.rs` | [RiA 7][riatoc] (T), [files `actionkv`][c7] (N) | 3 |
| S26 | A network request layer by layer: Ethernet to HTTP | Distributed & web 11.3 | concept | Partial: `networking/packet_parsing_checksums.rs`, `dns_message_codec.rs`, `http1_parser.rs`; no end-to-end page | [RiA 8][riatoc] (T), [files `mget`][c8] (N) | 2 |
| S27 | Clocks and time sync: wall versus monotonic, setting time, NTP | Systems 7.3 | concept | Covered: `std_tour/std_time_instant_duration_systemtime.rs`, `distributed/clock_sync_and_trace_context.rs` | [RiA 9][riatoc] (T), [files `clock0` to `clock3`][c9] (N) | 3 |
| S28 | Threads, processes, containers and WebAssembly: isolation compared | Systems 7.3 | comparison | Gap | [RiA 10][riatoc] (T; title only supports processes, threads, containers) | 2 |
| S29 | A minimal bare-metal kernel: no operating system, panic handler, screen output | Systems 7.3 | build | Gap | [RiA 11 Kernel][riatoc] (T), [files `fledgeos`][c11] (N); [Nomicon panic handler][n-panic] (H) | 3 |
| S30 | Signals and interrupts: safe handlers and shutdown | Systems 7.3 | concept | Covered: `std_tour/std_signals_env_exit_hooks_ctrlc.rs`, `os_and_storage/process_pipes_signals.rs` | [RiA 12][riatoc] (T), [files][c12] (N) | 3 |
| S31 | Making binary search fast: branch-free code and prefetching | Algorithms 5.6 | pattern | Partial: `std_tour/std_slice_search_sort_binary.rs` covers API use only | [AMH binary search][h-bs] (F) | 2 |
| S32 | Eytzinger and static B-tree layouts for read-only search | Algorithms 5.2 | comparison | Gap | [AMH binary search][h-bs] (F), [static B-trees][h-stree] (H) | 1 |
| S33 | Search trees and segment trees tuned for caches and SIMD | Algorithms 5.2 | comparison | Partial: `data_structures/segment_fenwick.rs`, `data_structures/bplus_tree.rs` | [AMH search trees][h-btree], [segment trees][h-seg] (H) | 3 |
| S34 | Pipelines and branch cost: when branch-free code wins | Systems 7.1 | concept | Covered: `perf/branches_vectorization.rs` | [AMH pipelining][h-pipe], [branchless][h-branchless] (H) | 3 |
| S35 | Latency versus throughput inside a CPU core | Systems 7.1 | concept | Partial: `hpc/loop_optimization_ladder.rs` | [AMH throughput][h-tp] (H) | 2 |
| S36 | Memory latency, parallel misses and prefetching, measured | Systems 7.2 | concept | Partial: `perf/cache_locality.rs`, `os_and_storage/buffered_io_internals.rs` (check what its prefetch is about) | [AMH latency][h-lat], [parallel misses][h-mlp] (H) | 2 |
| S37 | Cache associativity surprises at power-of-two sizes | Systems 7.2 | concept | Gap | [AMH associativity][h-assoc] (H); [AMH binary search][h-bs] (F, mentions the effect) | 2 |
| S38 | Smaller pointers and indices for denser data | Systems 7.2 | pattern | Partial: `memory/arena_ids.rs`, `perf/data_layout.rs` | [AMH pointer alternatives][h-ptr] (H) | 3 |
| S39 | Helping the optimiser: assertions, bounds checks, hints, precomputation | Systems 7.1 | pattern | Partial: `perf/inlining_codegen.rs`, `language/const_and_generics_advanced.rs` | [AMH contracts][h-contract], [situational][h-sit], [precomputation][h-precalc] (H) | 2 |
| S40 | Machine-code layout and hot/cold paths | Systems 7.1 | concept | Partial: `perf/inlining_codegen.rs` | [AMH layout][h-layout] (H) | 3 |
| S41 | SIMD building blocks: masking, shuffles, argmin, prefix sums | Systems 7.1 | pattern | Partial: `perf/simd_intrinsics.rs`, `hpc/parallel_prefix_scan_reduction.rs` | [AMH masking][h-mask], [shuffles][h-shuf], [argmin][h-argmin], [prefix][h-prefix] (H) | 3 |
| S42 | Fast integer division and modular arithmetic | Algorithms 5.7 | pattern | Gap (`algorithms/bit_tricks.rs` only mentions Montgomery) | [AMH division][h-div], [Montgomery][h-mont] (H) | 3 |
| S43 | Cache-oblivious algorithms and list ranking | Algorithms 5.6 | concept | Partial: `algorithms/algorithmic_optimization_toolbox.rs`; no list ranking found | [AMH cache-oblivious][h-obl], [list ranking][h-rank] (H) | 3 |

### Distributed & web, and data

| ID | Proposed page title | Where | Kind | Coverage | Source (basis) | P |
|---|---|---|---|---|---|---|
| W01 | Anatomy of a web service: routes, extractors, shared state, workers (FF) | Distributed & web 11.1 | concept | Covered: `web/axum_router_state.rs`. Source uses another framework, so keep it framework-neutral | [Z2P 3.3, 3.9][zs] (H) | 3 |
| W02 | Choosing a database access crate: compile-time checks, query style, async | Rust 3.2 | comparison | Partial: OUTLINE 3.2 `sqlx_sqlite_queries_transactions` covers one crate | [Z2P 3.8 article][z3] (H) | 3 |
| W03 | Service configuration: layered files and environment, typed and checked at startup | Distributed & web 11.6 new | pattern | Partial: `std_tour/std_env_args_vars.rs` (layered config) | [Z2P 5.3.6 article][z5] (H) | 1 |
| W04 | Keeping secrets out of logs with wrapper types | Distributed & web 11.2 | pattern | Partial: `std_tour/std_fmt_display_debug_deep.rs` (redacting `Debug`) | [Z2P 4.5.13 article][z4] (H) | 2 |
| W05 | Observability for one request: spans, request id, async instrumentation, subscriber setup | Distributed & web 11.6 new | build | Partial: `dev_tools/tracing_logs.rs`, `web/axum_middleware.rs` | [Z2P 4 article][z4] (H) | 1 |
| W06 | A container image for a Rust service: stages, size, build cache, offline query checks | Distributed & web 11.6 new | build | Gap | [Z2P 5.3 article][z5] (H) | 1 |
| W07 | Going live: platform spec, injected secrets, database wiring | Distributed & web 11.6 new | concept | Gap. Keep vendor-neutral; the source uses one hosting provider | [Z2P 5.4 article][z5] (H) | 3 |
| W08 | Zero-downtime releases: strategies and who runs old and new code together | Distributed & web 11.6 new | comparison | Partial: `microservices/strangler_fig_shadow_traffic.rs` (canary), `async/graceful_shutdown.rs` | [Z2P 7.5][zs] (H) | 2 |
| W09 | Multi-step schema migrations alongside deploys | Data 8.8 | pattern | Covered: `database/online_schema_change.rs` (expand and contract) | [Z2P 7.6][zs] (H) | 3 |
| W10 | Transactions in application code: all-or-nothing request handlers (FF) | Data 8.6 | pattern | Partial: OUTLINE 3.2 sqlx recipe; theory is well covered | [Z2P 7.8][zs] (H) | 2 |
| W11 | A REST client component: connection reuse, timeouts, error statuses | Distributed & web 11.1 | pattern | Covered: `web/http_client_resilience.rs` | [Z2P 7.2 article][z72] (H) | 3 |
| W12 | Email confirmation flows: tokens, pending state, safe links | Distributed & web 11.2 | pattern | Partial: `web/backend_password_accounts_totp_mfa.rs` | [Z2P 7.1, 7.7][zs] (H) | 3 |
| W13 | Re-validating stored data: old rows may break new rules | Distributed & web 11.1 | pattern | Gap | [Z2P 9.8][zs] (H) | 2 |
| W14 | Password authentication: storage, user enumeration, blocking cost | Distributed & web 11.2 | concept | Covered: `web/backend_password_accounts_totp_mfa.rs`, `cryptography/secure_random_and_passwords.rs`; check the stored-string format | [Z2P 10.2 article][z10p] (H) | 3 |
| W15 | Choosing authentication: person, machine, or machine on behalf of a person | Distributed & web 11.2 | comparison | Partial: `web/auth_basic_bearer_jwt.rs`, `web/oauth2_pkce_flow.rs`; no chooser | [Z2P 10.3 article][z10p] (H) | 2 |
| W16 | Sessions, cookies and redirect messages: signed data, XSS, session stores | Distributed & web 11.2 | pattern | Covered: `web/cookies_sessions_csrf.rs`, `web/security_pitfalls_secure_coding.rs`; one-time redirect messages not found | [Z2P 10.5-10.7 article][z10s] (H) | 3 |
| W17 | Idempotency keys under concurrency: save and replay, in-flight duplicates (FF) | Distributed & web 10.5 | pattern | Covered: `web/axum_idempotency.rs`, `microservices/idempotency_dedup_leader_fencing_store.rs`; check database-backed in-flight handling | [Z2P 11.4-11.9 article][z11] (H) | 2 |
| W18 | Multi-step work that must finish: backward recovery, forward recovery, background queue (FF) | Distributed & web 10.2 | comparison | Partial: `distributed/saga_orchestrator.rs`, `distributed/two_phase_commit.rs`; no side-by-side chooser | [Z2P 11.10 article][z11] (H) | 2 |
| W19 | A database table as a job queue: claim, retry, expire (FF) | Distributed & web 10.4 | build | Partial: `microservices/transactional_outbox_inbox_sqlite.rs` (outbox; `SKIP LOCKED` discussed, not run) | [Z2P 11.10.4 article][z11] (H) | 2 |

### Projects

| ID | Proposed page title | Where | Kind | Coverage | Source (basis) | P |
|---|---|---|---|---|---|---|
| J01 | A production-style API, end to end: reading order through the web, testing and ops pages (FF) | Projects 13.1 | build | Partial: `capstones/job_service_axum.rs` runs in process, with no database or deployment | [Z2P contents][zs] (H), [code][zc] (not read) | 2 |
| J02 | Systems projects index: what each small program teaches | Projects 13.1 | concept | Partial: capstones exist; no systems-themed path | [RiA code][riac] (N) | 3 |

## Notes for whoever writes the pages

- Do not mirror a book's chapter order or reuse its example domain, listings or diagrams. The Z2P example is an email newsletter: use a
  different domain.
- A **T**, **H**, **S** or **N** basis is not enough to cite a source for a claim. Read the section first, then update the basis.
- Verify crate APIs against current docs. Several sources are years old.
- Possible bug in OUTLINE.md, noticed while reading and not changed: some "Related chapters elsewhere" numbers look one module behind
  (for example "5.4 Async Rust", while async is 6.4).

## Top 20 gaps (in suggested order)

All are marked Gap or Gap (planned) above. The order is my judgement of usefulness and of what unblocks other pages. It was not measured.

1. **T03** Start the real application in a test.
2. **T02** Organising integration tests.
3. **P06** Cargo project layout and workspaces.
4. **T16** A CI pipeline for Rust.
5. **T06** An isolated database for each test.
6. **T07** Mock the service you call.
7. **R16** Panic safety and guards.
8. **P07** Cargo features and conditional compilation.
9. **P12** rustdoc and doc tests.
10. **T12** First fuzz target.
11. **P03** Who logs an error.
12. **P08** SemVer and minimum supported Rust version.
13. **S06** One-shot channel designs.
14. **S08** Atomics on x86-64 and ARM64.
15. **S10** OS waiting primitives.
16. **R23** A first derive macro.
17. **W06** A container image for a Rust service.
18. **S32** Eytzinger and static B-tree layouts.
19. **R26** `no_std`, `core` and `alloc`.
20. **R25** Linking, `build.rs` and bindgen.

Strong **partials** to schedule alongside these: S09 (cache coherence), T13 (misleading benchmarks), P01 (error audiences),
R04 (orphan rule), R02 (variance), R09 (domain types), W03 (configuration), W05 (request observability), T01 (test map).

[a0]: https://mara.nl/atomics/
[a1]: https://mara.nl/atomics/basics.html
[a2]: https://mara.nl/atomics/atomics.html
[a3]: https://mara.nl/atomics/memory-ordering.html
[a4]: https://mara.nl/atomics/building-spinlock.html
[a5]: https://mara.nl/atomics/building-channels.html
[a6]: https://mara.nl/atomics/building-arc.html
[a7]: https://mara.nl/atomics/hardware.html
[a8]: https://mara.nl/atomics/os-primitives.html
[a9]: https://mara.nl/atomics/building-locks.html
[a10]: https://mara.nl/atomics/inspiration.html

[r4r]: https://nostarch.com/rust-rustaceans
[r4rs]: https://rust-for-rustaceans.com/

[ria]: https://www.manning.com/books/rust-in-action
[ria1]: https://livebook.manning.com/book/rust-in-action/chapter-1/
[riatoc]: https://www.bookshare.org/browse/book/4350303
[riac]: https://github.com/rust-in-action/code/tree/1st-edition
[c4]: https://github.com/rust-in-action/code/tree/1st-edition/ch4
[c5]: https://github.com/rust-in-action/code/tree/1st-edition/ch5
[c6]: https://github.com/rust-in-action/code/tree/1st-edition/ch6
[c7]: https://github.com/rust-in-action/code/tree/1st-edition/ch7
[c8]: https://github.com/rust-in-action/code/tree/1st-edition/ch8
[c9]: https://github.com/rust-in-action/code/tree/1st-edition/ch9
[c10]: https://github.com/rust-in-action/code/tree/1st-edition/ch10
[c11]: https://github.com/rust-in-action/code/tree/1st-edition/ch11
[c12]: https://github.com/rust-in-action/code/tree/1st-edition/ch12

[z]: https://www.zero2prod.com/
[zs]: https://www.zero2prod.com/assets/sample_zero2prod.pdf
[zc]: https://github.com/LukeMathWalker/zero-to-production
[z1]: https://lpalmieri.com/posts/2020-06-06-zero-to-production-1-setup-toolchain-ides-ci/
[z3]: https://lpalmieri.com/posts/2020-08-31-zero-to-production-3-5-html-forms-databases-integration-tests/
[z4]: https://lpalmieri.com/posts/2020-09-27-zero-to-production-4-are-we-observable-yet/
[z5]: https://lpalmieri.com/posts/2020-11-01-zero-to-production-5-how-to-deploy-a-rust-application/
[z6]: https://lpalmieri.com/posts/2020-12-11-zero-to-production-6-domain-modelling/
[z72]: https://lpalmieri.com/posts/how-to-write-a-rest-client-in-rust-with-reqwest-and-wiremock/
[z73]: https://lpalmieri.com/posts/skeleton-and-principles-for-a-maintainable-test-suite/
[z8]: https://lpalmieri.com/posts/error-handling-rust/
[z10p]: https://lpalmieri.com/posts/password-authentication-in-rust/
[z10s]: https://lpalmieri.com/posts/session-based-authentication-in-rust/
[z11]: https://lpalmieri.com/posts/idempotency/

[er]: https://effective-rust.com/
[er-types]: https://effective-rust.com/use-types.html
[er-err]: https://effective-rust.com/errors.html
[er-cast]: https://effective-rust.com/casts.html
[er-new]: https://effective-rust.com/newtype.html
[er-build]: https://effective-rust.com/builders.html
[er-gen]: https://effective-rust.com/generics.html
[er-def]: https://effective-rust.com/default-impl.html
[er-dead]: https://effective-rust.com/deadlock.html
[er-panic]: https://effective-rust.com/panic.html
[er-semver]: https://effective-rust.com/semver.html
[er-vis]: https://effective-rust.com/visibility.html
[er-wild]: https://effective-rust.com/wildcard.html
[er-reexp]: https://effective-rust.com/re-export.html
[er-dep]: https://effective-rust.com/dep-graph.html
[er-feat]: https://effective-rust.com/features.html
[er-doc]: https://effective-rust.com/documentation.html
[er-mac]: https://effective-rust.com/macros.html
[er-clippy]: https://effective-rust.com/clippy.html
[er-test]: https://effective-rust.com/testing.html
[er-tools]: https://effective-rust.com/use-tools.html
[er-ci]: https://effective-rust.com/ci.html
[er-nostd]: https://effective-rust.com/no-std.html
[er-ffi]: https://effective-rust.com/ffi.html
[er-bind]: https://effective-rust.com/bindgen.html

[nom]: https://doc.rust-lang.org/nomicon/
[n-exc]: https://doc.rust-lang.org/nomicon/exception-safety.html
[n-sub]: https://doc.rust-lang.org/nomicon/subtyping.html
[n-dropck]: https://doc.rust-lang.org/nomicon/dropck.html
[n-dst]: https://doc.rust-lang.org/nomicon/exotic-sizes.html
[n-split]: https://doc.rust-lang.org/nomicon/borrow-splitting.html
[n-leak]: https://doc.rust-lang.org/nomicon/leaking.html
[n-safe]: https://doc.rust-lang.org/nomicon/safe-unsafe-meaning.html
[n-work]: https://doc.rust-lang.org/nomicon/working-with-unsafe.html
[n-alias]: https://doc.rust-lang.org/nomicon/aliasing.html
[n-vec]: https://doc.rust-lang.org/nomicon/vec/vec.html
[n-zst]: https://doc.rust-lang.org/nomicon/vec/vec-zsts.html
[n-ffi]: https://doc.rust-lang.org/nomicon/ffi.html
[n-unb]: https://doc.rust-lang.org/nomicon/unbounded-lifetimes.html
[n-dot]: https://doc.rust-lang.org/nomicon/dot-operator.html
[n-std]: https://doc.rust-lang.org/nomicon/beneath-std.html
[n-panic]: https://doc.rust-lang.org/nomicon/panic-handler.html

[amh]: https://en.algorithmica.org/hpc/
[h-bs]: https://en.algorithmica.org/hpc/data-structures/binary-search/
[h-stree]: https://en.algorithmica.org/hpc/data-structures/s-tree/
[h-btree]: https://en.algorithmica.org/hpc/data-structures/b-tree/
[h-seg]: https://en.algorithmica.org/hpc/data-structures/segment-trees/
[h-noise]: https://en.algorithmica.org/hpc/profiling/noise/
[h-events]: https://en.algorithmica.org/hpc/profiling/events/
[h-sim]: https://en.algorithmica.org/hpc/profiling/simulation/
[h-mca]: https://en.algorithmica.org/hpc/profiling/mca/
[h-pipe]: https://en.algorithmica.org/hpc/pipelining/
[h-branchless]: https://en.algorithmica.org/hpc/pipelining/branchless/
[h-tp]: https://en.algorithmica.org/hpc/pipelining/throughput/
[h-sit]: https://en.algorithmica.org/hpc/compilation/situational/
[h-contract]: https://en.algorithmica.org/hpc/compilation/contracts/
[h-precalc]: https://en.algorithmica.org/hpc/compilation/precalc/
[h-div]: https://en.algorithmica.org/hpc/arithmetic/division/
[h-mont]: https://en.algorithmica.org/hpc/number-theory/montgomery/
[h-obl]: https://en.algorithmica.org/hpc/external-memory/oblivious/
[h-rank]: https://en.algorithmica.org/hpc/external-memory/list-ranking/
[h-lat]: https://en.algorithmica.org/hpc/cpu-cache/latency/
[h-mlp]: https://en.algorithmica.org/hpc/cpu-cache/mlp/
[h-assoc]: https://en.algorithmica.org/hpc/cpu-cache/associativity/
[h-ptr]: https://en.algorithmica.org/hpc/cpu-cache/pointers/
[h-shuf]: https://en.algorithmica.org/hpc/simd/shuffling/
[h-mask]: https://en.algorithmica.org/hpc/simd/masking/
[h-argmin]: https://en.algorithmica.org/hpc/algorithms/argmin/
[h-prefix]: https://en.algorithmica.org/hpc/algorithms/prefix/
[h-layout]: https://en.algorithmica.org/hpc/architecture/layout/
