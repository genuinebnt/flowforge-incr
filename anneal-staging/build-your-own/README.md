# Build-your-own: six interview-sized builds (staged, not integrated)

Waiting for the owner's review. Nothing here is in the anneal repository. The catalogue they come from is anneal's
`docs/rust-practice/BUILD_YOUR_OWN.md`. The layout and bar follow `../rust-practice/` (the earlier 20).

| Folder | Kind | Problems | Time box | Tests (visible + hidden) | Wrong solutions |
|---|---|---|---|---|---|
| `s5-queues-heaps` | new track | binary-heap, indexed-priority-queue | 60, 60 | 6+14, 6+12 | 5, 7 |
| `f4-hashing-structures` | **addition** to F4 | union-find, prefix-trie, range-queries | 60, 60, 120 | 6+12, 6+12, 5+13 | 5, 5, 6 |
| `m2-machine-coding` | new track | rate-limiter | 120 | 6+17 | 7 |

S5 and M2 use the codes and names planned in `docs/CURRICULUM.md` (S5 "Queues & heaps", M2 "Machine coding"). The new
ids are `s5-binary-heap`, `s5-indexed-priority-queue`, `f4-union-find`, `f4-prefix-trie`, `f4-range-queries` and
`m2-rate-limiter`. They were checked against every current id and `content/retired.txt`. No existing id changes.

## Integration

1. Copy `s5-queues-heaps` and `m2-machine-coding` to `content/tracks/`.
2. Copy the three problem folders of `f4-hashing-structures/problems/` into
   `content/tracks/f4-hashing-structures/problems/`.
3. Append the stage in `f4-hashing-structures/track.toml.addition` to that track's `track.toml` (without the comment
   line). Orders 6, 7 and 8 are used. The earlier batch adds `lru-cache-arena` at order 5; either batch can go first.
   Optionally extend the F4 `summary`, which lists its problems.
4. Adding to F4 lowers its readiness percentage (readiness divides by all problems). No stored data changes.
5. Web app, as for the earlier batch (its README, sections 2 and 3): add `PLANNED` entries for S5 and M2 in
   `web/src/curriculum.ts` and raise F4's planned count. M2 is in section `M`: the loader knows it; check that the web
   app's section types, names, navigation and the progress areas in `crates/api/src/progress.rs` include it.
6. `cookbook-refs.toml` stays outside `content/` until `problem.toml` has a field for it. `builds_on` and
   `used_again_in` should be closed until asked.
7. Do not copy this README or the `.toml.addition` file into `content/`.

## Time box and parts

`problem.toml` has no time field, so each statement's first line gives the box and a tag (`60-min`, `120-min`)
repeats it. The workspace clock will show the budget for the mode and level (25 or 40 minutes). A
`time_box_minutes` field would need `ProblemFile`, the problem view, `BUDGET` in `Workspace.tsx` and `budget` in
`progress.rs`.

The runner cannot run or pass one part alone. All follow-up signatures are in the starters as `todo!()`; tests are
named `core_`, `part2_`, `part3_`, `part4_`. Checked: with only the core implemented, every `core_` test passes.
A solve needs all parts.

## Verification (host runner, on a copy of `content/`; not the Docker sandbox)

`anneal validate`: 49 tracks, 1231 problems, 0 issues. `anneal verify S5`, `M2` and `F4`: every reference passes,
every starter fails, every wrong solution is rejected. Separately, each wrong solution was run to see why: behaviour
tests catch most; those with the wrong complexity are caught by a scale test reaching the runner's 15 s limit (the
repository's usual method; no test asserts a time). Clippy on references: `f4-range-queries` has one style warning
(`manual_isolate_lowest_one`); the host toolchain was rustc 1.98.1 and edition 2021.

Two limits of the tests: nothing can stop a learner from calling `std::collections::BinaryHeap` or `BTreeMap` where a
statement forbids it (only fix-mode problems have rules); the comparator, change-priority and memory parts make that
hard but not impossible. And the rate limiter's "no `std::time`" rule is not enforced.
