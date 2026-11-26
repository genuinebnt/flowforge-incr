# Stage 8: Scale

**Goal:** 20,000-task graphs in a few seconds, with no stack overflow.

## Where this fits
Real workflows can have thousands of tasks, and your engine will later schedule them continuously. This stage turns
"it works" into "it works at size", and teaches how to find out *why* something is slow.

## Why it matters
Performance bugs hide at small sizes: recursion depth, accidental O(n²) scans, per-item allocation. Learning to measure
before optimizing is worth more than any single trick.

## Concepts you will meet
- **Stack overflow:** each recursive call uses stack memory; a 20k-deep recursion can exhaust it. Iteration with an
  explicit queue or stack avoids it.
- **Big-O in practice:** `Vec::contains` inside a loop makes O(n²); a `HashMap` or dense index makes it O(1).
- **Debug vs release:** debug builds are often 10 to 50 times slower; benchmark with `--release`.
- **Allocation cost:** many small `String`/`Vec` allocations are slow; reuse buffers, pre-size with `with_capacity`, or
  map strings to integers once.
- **Profiling:** a flamegraph shows where time is actually spent.

## Background
Recursive DFS uses one stack frame per level: a 20k-deep chain can overflow it. Scanning a `Vec` to look up
ids makes things O(n^2). These bugs are invisible on small inputs.

## Your task
Make `validate` and `order` handle: a 20k-deep chain, 20k independent tasks, a dense 1500-node DAG, and a
20k-node ring, each within the time limit in `tests/stage_08_scale.rs`.

## How to approach it
1. Run the stage in release mode and see which test is slow. 2. Time the phases (parse, validate, order) separately.
3. Fix the worst phase only. 4. Re-measure. Do not guess.

## Tests (`./ff test 8`)
Four tests. Debug builds are slow, so also try `cargo test --release --test stage_08_scale`.

## Hints
### Hint 1
Time each phase. Is it parsing, validation, or ordering?
### Hint 2
Kahn is iterative by nature. If you used DFS, convert recursion to an explicit stack. Map ids to dense
integers once so inner loops use `Vec` indexing instead of hashing strings.
### Hint 3
Ask me for a lesson on profiling (`cargo flamegraph`, `criterion`) and on arena/index graphs. This stage is
where you learn to *measure* instead of guess.

## Reading
- https://nnethercote.github.io/perf-book/
- https://github.com/flamegraph-rs/flamegraph

## Rust craft
**Measure, then optimize.** Read the Rust Performance Book chapters on allocations and build config:
https://nnethercote.github.io/perf-book/. Jon Gjengset's `inferno` is a flamegraph generator in Rust and
a good codebase to read: https://github.com/jonhoo/inferno. For tight loops over bytes, study
BurntSushi's memchr: https://github.com/BurntSushi/memchr.
**Release profiles:** ripgrep's `Cargo.toml` keeps `[profile.release] debug = 1` so profilers get symbols,
and a separate `release-lto` profile for shipping builds:
https://github.com/BurntSushi/ripgrep/blob/master/Cargo.toml. Create your own `[profile.release]` with
`debug = 1` and profile stage 8 with `cargo flamegraph`.
**Avoid per-item allocation in hot loops:** `Vec::with_capacity`, reusing buffers, and mapping `String` ids to
`usize` once.
**Arena allocation in the wild.** Oxc allocates its AST in a bump arena instead of a `Box` per node:
https://github.com/oxc-project/oxc/tree/main/crates/oxc_allocator (its crate docs describe an `Allocator` plus
arena-backed `Box`, `Vec`, `String`, `HashMap` and `HashSet`). Compare that with your `Vec<Vec<usize>>`
adjacency list: which allocations are you making per task, and would an arena or one flat buffer remove them?
Also browse https://corrode.dev/blog/ for articles on performance and idiomatic Rust to read alongside.

## Cookbook
Runnable examples in `cookbook/` for this stage: index_graph (dense ids), bufwriter (buffered output), arena_ids (arena), bench_harness (benchmark harness), counting_allocator (counting allocator), data_layout (AoS vs SoA), fast_hashing (fast hashing), cache_locality (cache locality), struct_packing (struct packing), branches_vectorization (branches, bounds checks, SIMD), perf_checklist (perf checklist). Full list: `cookbook/INDEX.md`. Run with `cd cookbook && cargo run --release --example <name>`.
They use other domains on purpose: learn the technique, then apply it to FlowForge yourself.
