# Stage 7: Prove it, and make it deterministic

**Goal:** your order is correct on hundreds of random graphs and identical across runs and file orderings.

## Where this fits
Determinism is what makes the system debuggable and replayable. Later stages (event sourcing, persistence, retries)
all assume "same input, same decisions".

## Why it matters
If the same workflow produces a different order each run, bugs become unreproducible, caching breaks, and event logs
cannot be replayed. Rust's `HashMap` iterates in a *different order every run* by design, so determinism is something you
must build on purpose.

## Concepts you will meet
- **Property-based testing:** instead of example inputs, generate many random inputs and assert properties that must
  always hold (permutation, dependencies first). The tests in this stage do that.
- **Tie-breaking:** when several tasks are ready at once, a fixed rule decides who goes first.
- **BinaryHeap and `Reverse`:** std's heap pops the *largest* item; `Reverse` flips it to smallest-first.
- **Ordering of tuples:** `(a, b)` compares `a` first, then `b`.
- **Cost:** a heap makes each step O(log n) instead of O(1), so total O((V + E) log V). Worth it for determinism.

## Background
Example-based tests miss bugs. These tests generate random DAGs and check *properties*: every task appears
once, dependencies come first. And Rust's `HashMap` iterates in a random order per run, so naive code gives
different answers each time. Determinism matters for debugging, caching, and later for event replay.

## Your task
Whenever several tasks are ready, choose by a fixed rule, for example smallest id first. The output must not
depend on how the tasks are ordered in the file.

## How to approach it
1. Find where your code chooses among ready tasks. 2. Replace "whatever came first from the collection" with a rule you
can state in one sentence. 3. Make the rule independent of the order tasks appear in the file (test 4 checks that).

## Tests (`./ff test 7`)
200 random DAGs; shuffled declaration order; same output twice; same output across shuffles.

## Hints
### Hint 1
When two tasks are both ready, which goes first? Where does your code currently decide?
### Hint 2
You need a ready-set that always yields its minimum: `BinaryHeap` (with `Reverse`) or `BTreeSet`.
### Hint 3
Replace the FIFO queue with a min-heap keyed by task id. What does that do to the complexity?

## Reading
- https://doc.rust-lang.org/std/collections/struct.BinaryHeap.html
- https://doc.rust-lang.org/std/collections/struct.BTreeSet.html

## Rust craft
**Read the real `BinaryHeap`.** The standard library's implementation is a `Vec` plus sift-up/sift-down:
https://github.com/rust-lang/rust/blob/master/library/alloc/src/collections/binary_heap/mod.rs
Skim `push`, `pop` and `sift_up`. Why does it use a hole-based approach instead of repeated swaps?
**Property-based testing is a real tool, not just our harness.** BurntSushi's quickcheck
(https://github.com/BurntSushi/quickcheck) and proptest (https://github.com/proptest-rs/proptest) generate and
*shrink* failing inputs. Our tests generate but don't shrink. Ask me for a lesson on shrinking.
**Watch:** Jon Gjengset's "Crust of Rust" series on his YouTube channel covers iterators, `Ord`, and collections.

## Cookbook
Runnable examples in `cookbook/` for this stage: heap_tiebreak (heap + tie-break), shrinking (property testing with shrinking), testing_patterns (testing patterns), common_traits (Ord/PartialOrd), collections_tour (collections). Full list: `cookbook/INDEX.md`. Run with `cd cookbook && cargo run --release --example <name>`.
They use other domains on purpose: learn the technique, then apply it to FlowForge yourself.
