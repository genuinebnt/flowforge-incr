# std tour C + D progress

## Existing 8 files (1040-1043, 1060-1063): checked against briefs
- Names from briefs all present in code (grep). Added a DEFINED IN header line to each (from 1.98.1 library source).
- FIXED flaky std_hashmap_entry_api_patterns: asserted capacity unchanged after drain; failed ~26% of runs (78/300). Now >=; 0/1000 failures.
- Other 7: 100 runs each, 0 failures. All 8 rebuilt after header edit: see below.

## Missing at start (write order)
1048 sync, 1064 time, 1044 btree/heap, 1066 process, 1067 thread, 1065 net, 1046 mem, 1045 vecdeque, 1068 stdio, 1049 atomics, 1070 fs testing, 1069 serialization, 1071 signals, 1047 ptr

## Done
- 1048 std_sync_primitives_use_cases: new; no warnings, 3x exit 0, +100 repeat runs 0 failures.
- 1064 std_time_instant_duration_systemtime: new; no warnings, 3x exit 0.
- 1044 std_btree_binaryheap_ordered: new; no warnings, 3x exit 0 (oracles: interval map, top-k, dijkstra, sliding median, btree vs Vec).
- 1066 std_process_command_pipelines: new; no warnings, 3x exit 0, +50 repeats 0 failures (same for 1044, 1064). Only macOS run.
- 1067 std_thread_scope_local_park: new; no warnings, 3x exit 0, +200 repeats 0 failures.
- 1065 std_net_tcp_udp_ip_addr: new; no warnings, 3x exit 0, +150 repeats 0 failures. Only macOS run.
- 1046 std_mem_replace_take_swap_forget: new; no warnings, 3x exit 0. Miri NOT run.
- 1045 std_vecdeque_linkedlist_ring_buffers: new; no warnings, 3x exit 0. Brief said "O(1) split" for LinkedList: WRONG (split_off walks min(at,len-at)); file says so.
- 1068 std_io_stdio_terminal_text_processing: new; no warnings, 3x exit 0, +100 repeats 0 failures. is_terminal==true path not exercised.
- 1049 std_atomics_ordering_use_cases: new; no warnings, 3x exit 0, +100 repeats 0 failures. Miri/loom NOT run. fetch_update is deprecated since 1.99.0 in 1.98.1 source; file teaches try_update/update.
- 1070 std_fs_watch_polling_tempdir_testing: new; no warnings, 3x exit 0, +100 repeats 0 failures, no leftover temp dirs. Only macOS run.
- 1069 std_hash_collections_io_serialization_formats: new; no warnings, 3x exit 0. Test caught a real decoder bug (bare read did not retry Interrupted), fixed.
- 1071 std_signals_env_exit_hooks_ctrlc: new; no warnings, 3x exit 0, repeats see below. Linux path NOT run.
- 1047 std_ptr_nonnull_slices_raw: new; no warnings, 3x exit 0. Miri clean (SB; TB+strict-provenance).
- Miri also: mem (SB, TB, with -Zmiri-ignore-leaks), atomics (default, seeds 1-6, TB). This supersedes "Miri NOT run" above.
## All 14 missing files written. Next: final pass (repeat runs of all 22, claim review, report).

## Final state (2026-11-26)
- 22/22 (1040-1049, 1060-1071): forced rebuild, no warnings, exit 0 three times; each passes `cargo test --release --example`; then 30 rounds of all 22 = 0 failures.
- Header claims fixed after stable-rustc probes: cmp_by (unstable, was listed as covered), Path::file_prefix (stable 1.91, was called nightly; now asserted),
  BufWriter::into_raw_parts and File::sync (do not exist), Exclusive -> SyncView. METHODS lists checked against code by name.
- NOT done: INDEX.md not regenerated, full ./check.sh not run, no commit. Linux/Windows never run. Read: links not fetched.
