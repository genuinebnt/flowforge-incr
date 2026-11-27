# 06: A deterministic order

**Goal:** `flowforge order <file>` prints a safe execution order, one id per
line, and always the same one.

## Why now

The executor in the next step walks exactly this order. Making it repeatable
now makes every later test and every bug report reproducible.

## Contract

- Each task appears once, after all of its dependencies.
- Among ready tasks, the smallest id comes first.
- The order of tasks in the file makes no difference.

## What changed

The queue in `dag.Sort` became a priority queue. Compare the diff: it is the
whole price of determinism, an extra `log V`.

## Also added

Scale tests (20,000 tasks), output buffering, a benchmark and a fuzz test.
