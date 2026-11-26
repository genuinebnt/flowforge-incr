# Std tour A + B progress (resumed agent)
Original BRIEF.md / STD_BRIEF.md are recoverable from the old subagent transcripts (quoted in handoffs/agents only partly).
Missing at resume: 1005-1009, 1011, 1023-1031 (15 files). On disk: 1000-1004, 1020-1022.
## Status
Existing 8 (1000-1004, 1020-1022): DONE. Checked brief items by grep, 0 warnings, exit 0 x3. Fixed wrong claims: Result::flatten (1.89)/map_or_default (1.98),
  Option::get_or_insert_default (1.83)/map_or_default, str::substr_range (1.98), String::extend_from_within (1.87) had been labelled nightly; added demos;
  Cow += comment; String growth-doubling marked as non-guarantee; added "DEFINED IN:" header line to all 8.
Verification tools (scratchpad, session-only): api.py/cmp.py list pub fns + #[stable since] from rust-src and diff against a page.
Write order for missing: 1025 1027 1007 1023 1005 1008 1011 1029 1024 1009 1028 1006 1026 1030 1031
[done] 1025 std_vec_vecdeque_methods: 0 warn, exit 0 x3; api diff vs alloc source (75/76 stable names, only internal from_elem absent); panic claims from rustdoc "# Panics"; 20k-step diff test.
[done] 1027 std_integer_methods_overflow: 0 warn, exit 0 x3; panic conditions from int_macros/uint_macros "# Panics"; since values from rust-src; 30k-pair differential vs i128.
[done] 1007 std_cmp_hash_default_traits: 0 warn, exit 0 x3; tie rules/clamp panics from core/src/cmp.rs docs; since from rust-src.
[done] 1023 std_slice_search_sort_binary: 0 warn, exit 0 x3; panic conditions from core/src/slice "# Panics"; differential vs linear oracles.
[done] 1005 std_any_error_marker_traits: 0 warn, exit 0 x3; all "does not compile" comments verified with scratch rustc; io::Error::source forwarding verified in core/src/io/error.rs.
[done] 1008 std_fmt_display_debug_deep: 0 warn, exit 0 x3; precision/width rules checked vs alloc/src/fmt.rs docs + asserts.
[done] 1011 std_env_args_vars: 0 warn, exit 0 x3; set_var safety/panics quoted from std/src/env.rs; unix paths cfg-gated; child-process env test.
[done] 1029 std_num_parsing_formatting: 0 warn, exit 0 x3; float grammar from core/src/num/float_parse.rs; 5000-value round trips (grouping, money, f64/f32 bits). ParseFloatError kind is private (documented in page).
[done] 1024 std_slice_chunks_windows_split: 0 warn, exit 0 x3; panic conditions from core slice docs.
TODO at end: verify every clippy lint name cited in my pages (clippy unknown_lints check).
[done] 1009 std_panic_process_exit_catch: 0 warn, exit 0 x3; exit codes/signals verified via self-spawned child (unix cfg); exit/abort/Child-drop claims from std/src/process.rs.
[done] 1028 std_float_methods_total_order: 0 warn, exit 0 x3; core-vs-std split verified from rust-src stability attrs; Duration panic text from core/src/time.rs.
[done] 1006 std_ops_traits_overloading: 0 warn, exit 0 x3; BTreeMap::range panics from alloc docs. Note: brief's "orphan trick" for Mul<Vector> for f64 is not needed (legal as Mul<&Vector> for f64); page says so.
[done] 1026 std_array_tuple_unit_never: 0 warn, exit 0 x3; Default<=32 / tuple arity 12 limits from primitive_docs.rs; since from rust-src.
[done] 1030 std_collections_choice_guide: 0 warn, exit 0 x3; cost table from std/src/collections/mod.rs; comparison/hash counts asserted, timings printed only.
[done] 1031 std_alloc_layout_global_allocator: 0 warn, exit 0 x3; only_core module also compiled with #![no_std] via scratch rustc.

## FINAL (all of std tour A + B complete: 23 files, 1000-1009, 1011, 1020-1031)
Final pass: all 23 rebuilt with 0 warnings and exit 0 x3; headers complete (incl. DEFINED IN, TRY NEXT); 65 cited clippy lint names exist in clippy 0.1.98;
header URLs return 200. Nothing left to write. Optional follow-ups: pages are 310-710 lines (brief hoped 600-1500); many "Production tips" items are
comments without their own assertion; language-feature "since" versions (inline const, c"..", if-let chains, Infallible patterns, trait upcasting, offset_of!) are not source-verified.
INDEX.md not regenerated (as instructed).
