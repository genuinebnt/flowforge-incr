# DB production recipes (850-856): progress (resumed from agent aa050814)

STATUS: COMPLETE. All 7 built from a forced rebuild with no warnings, 3x exit 0 each (slowest ~15s), same output apart from timings and thread-schedule counters.

- 850 transactional_outbox_inbox_sqlite: unchanged, re-checked
- 851 cdc_logical_replication_log: unchanged, re-checked
- 852 online_schema_change: unchanged, re-checked (the naive-ALTER lock duration is computed analytically, not simulated)
- 853 deterministic_simulation_testing: FIXED seed 589. Cause: the liveness probe had the ordinary 14-attempt client budget, plus fsync faults were
  injected after the T_END heal. Protocol was fine. Also added crash-after-durable-ack buggify to the correct path. 200k-seed sweep clean; negative
  controls (no elections / node 0 drops appends after heal) still fail liveness. Not changed: a deposed leader keeps its stale election deadline.
- 854 query_compilation_data_centric_codegen: new. One-off: 1000 emitted programs compiled with rustc and matched the oracle (not part of the example).
  1864 lines, over the brief's 1100.
- 855 buffer_management_vmcache_swizzling: new; +100 extra stress runs clean. No Miri/TSan/loom (no `unsafe` in the file).
- 856 hybrid_logical_clock_snapshots_percolator: new. HLC itself is only mentioned (covered by vector_clocks_hlc).

gen_manifest.py was run (new examples). INDEX.md NOT regenerated. clippy / check.sh NOT run.
