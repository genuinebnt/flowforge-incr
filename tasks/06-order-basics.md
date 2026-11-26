# Stage 6: `flowforge order`

**Goal:** print a safe execution order, one task id per line.

## Where this fits
`order` is the *plan* the executor will follow. Stage 9 (sequential executor) will simply walk this order and run each
task. Separating planning from executing keeps both simple and testable.

## Why it matters
An order is only useful if it is safe: no task starts before its dependencies. Having the engine produce and print it
makes the scheduler's behaviour inspectable, which matters for debugging real runs.

## Concepts you will meet
- **Topological order:** a list where every task appears after everything it depends on. Usually many valid
  orders exist; only chains have exactly one.
- **Pure functions:** `topo_order(&Workflow) -> Result<Vec<..>, Error>` does no printing, so unit tests and the executor can reuse it.
- **Buffered output:** printing 20,000 lines one `println!` at a time is slow (see cookbook bufwriter).

## Background
Kahn's algorithm already produces it: the sequence in which tasks leave the queue is a *topological order*.

## Your task
`flowforge order <file>` prints every task id once, each after all its dependencies. It must validate first
and print nothing on failure (same errors as `validate`).

## How to approach it
1. Revisit your stage 5 loop: in what order do tasks leave the queue? 2. Return that sequence instead of discarding it.
3. Make `validate` and `order` share the function. 4. Print only after success.

## Tests (`./ff test 6`)
Single task, a chain declared backwards, the video-pipeline diamond, invalid inputs rejected, independent tasks.

## Hints
### Hint 1
Can your cycle check hand back the order it discovered instead of throwing it away?
### Hint 2
Refactor: one function `topo_order(&Workflow) -> Result<Vec<..>, Error>`. `validate` calls it and ignores the order.
### Hint 3
Don't print as you go: if the graph turns out cyclic you would already have emitted a partial order.

## Reading
- https://doc.rust-lang.org/std/collections/struct.VecDeque.html

## Rust craft
**Pure core, effectful shell.** Keep `topo_order` pure (data in, data out) and do the printing in `main`/`run`.
Print through a locked, buffered writer: ripgrep wraps output in locked macros
(`eprintln_locked!` in https://github.com/BurntSushi/ripgrep/blob/master/crates/core/messages.rs) so
concurrent writes don't interleave. For 20k lines, `println!` per line locks and flushes constantly.
**Exercise:** change your output to use `std::io::BufWriter` over `stdout().lock()`, and measure before/after in stage 8.

## Cookbook
Runnable examples in `cookbook/` for this stage: index_graph (index graph), bufwriter (buffered output), io_files_paths (IO), iterator_adapters (iterator adapters). Full list: `cookbook/INDEX.md`. Run with `cd cookbook && cargo run --release --example <name>`.
They use other domains on purpose: learn the technique, then apply it to FlowForge yourself.
