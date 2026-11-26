# Progress: HPC brief + Bw-tree hang (resumed run)

## Findings from old transcripts
- a2c4523b edited 4 files through shell heredocs (bw_tree_latch_free: Backoff + watchdog; optimistic_lock_coupling_btree: progress
  watchdog + reader yield; logging_schemes_group_commit: throughput assert replaced by fsync counts; lru_k: progress watchdog).
  It never reproduced the hang (25 loaded runs all ~1 s) and its post-edit stress never reported. All edits are on disk, UNVERIFIED.
- a02843e9: all 14 hpc/algorithms/math files exist; its last command ran each once, exit 0.

## Steps
- [done] REPRODUCED on pre-edit Bw-tree (built with rustc in scratchpad): 200 runs, ambient load ~11-17/12 cores, median 0.12s,
  worst 63.9s, 22 runs with overlap chain >1000 (max 97698). One more instrumented run was still in disjoint phase after 123s
  (15:47 CPU); `sample` showed all workers in consolidate->materialize->memmove. Cause: consolidator starvation (writers prepend
  faster than the O(chain*page) materialize+CAS), split also a second CAS that loses, so chain AND page grow -> quadratic.
- [running] stress of the on-disk (Backoff+watchdog) version.
- Planned fix: MAX_CHAIN gate (full chain is frozen except for consolidation), split folded into the consolidation CAS,
  help root when a sibling of an uninstalled root splits (latent assert panic), deterministic regression tests.
- [done] on-disk Backoff+watchdog version is NOT fixed: 196 runs, 3 TIMEOUT at 150s (disjoint phase), 35 runs chain >1000.
- [done] bw_tree_latch_free.rs FIXED (backoff+watchdog removed): 0 warnings, 3x exit 0; 1000 ambient runs worst 0.20s, 300 w/12 yes
  worst 0.15s, 100 w/24 yes worst 0.19s, peak chain always 24. Mutants (no gate / no root help) fail the new tests.
  (pre-edit under 12 yes: 100 runs worst 0.42s, chain max 6182: artificial load does not worsen it.)
- [next] stress optimistic_lock_coupling_btree and logging_schemes_group_commit
- [done] logging_schemes_group_commit: replaced schedule-dependent grp_fsyncs<grp_commits with deterministic held-device check.
  3x exit 0, 0 warnings. OLC / LRU-K pre-change stress: 0 failures (OLC 25 ambient + 14 w/12 yes, worst 4.4s).
- [running] longer OLC stress + gc2 stress
- [done] OLC: 124 runs (ambient, 12 and 24 yes) 0 failures, worst 4.7s. Old "slow run" NOT reproduced; no fix claimed.
- [done] 18 files (14 brief files + bw, group commit, OLC, LRU-K): forced rebuild 0 warnings, 3x exit 0.
- [done] brief compare for 880-893: nothing missing at the level of headers/functions/trial counts (not a line-by-line proof);
  no measured time reaches an assert in examples/hpc. No new example added, so gen_manifest.py not needed.
- COMPLETE. Not done: INDEX.md (out of scope), full check.sh.
