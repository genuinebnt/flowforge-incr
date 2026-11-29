# Handoff: cookbook work interrupted on 2026-11-26

The old session (`46de2e77-65d5-447d-a9c3-c8a64f095d49`) hit the 5-hour usage limit at about 03:08 UTC (08:38 IST)
while subagents were running; the machine was later restarted. Of 114 subagent transcripts, 93 completed and
21 were cut off. All transcripts survive. `/tmp` was wiped.

## Progress (read this first; the tables below are the state at the time of the cut-off)

**Wave 1 done and re-verified** (each file built without warnings and exited 0 three times):
agents `a8d88e75`, `af518059`, `a07469c9`, `a087c819`, `affa802d`, `acef9467`.
Covers 4 files from the first two, 9 compiler/PL files, 7 database files, 18 crate-tour examples (+19 crate tests).
Not committed yet. Full `./check.sh` still not run.

Open from wave 1:
- Several files exceed the brief's line targets; 15 of 18 crate examples are shorter than the 400-line minimum.
- Crate tour gaps: clap env fallback not exercised; eyre/miette and bit-set/bitvec not covered.
- User decision: the union-find unifier in term_rewriting has a DFS cycle check, and dataflow_analysis_framework
  computes reverse post-order. Both are close to stage topics that CLAUDE.md bars from the cookbook.

**Wave 2:** `a9a7b76a`, `aa050814`, `a7b75077` done and re-verified (17 files built without warnings, exit 0 three times).
`ab709a45` (vector) done and re-verified (8 files; capstone also 25 extra runs, 0 failures). WAVE 2 COMPLETE.
Not met: filtered_ann_hybrid_search planner is up to 7.7x worse than best-in-hindsight (brief asked 3x); header says so.
G1 (crate tour) done and re-verified: 18 examples, 20 tests. color-eyre and miette `fancy` not covered.
Open from wave 2: markdown_block_parser round-trip fails on 32 of 100,000 unseen seeds (documented in its header);
FugueMax is not implemented (basic Fugue only); some files exceed line targets; session windows beyond lateness bounds
check only count/sum conservation (G2); the editor's tree-move cycle check is also close to a stage topic.
**Wave 3:** `a0943d56`, `a1193267`, `a64051c9`.

## Backup
`~/flowforge-backups/<timestamp>/`: `project.tgz` (repo without build output) and `claude-sessions.tgz`
(session history and memory). The repo had no git commits when this was written.

## Two ways to continue
1. **Keep each agent's full context:** `claude --resume 46de2e77-65d5-447d-a9c3-c8a64f095d49`, then ask it to send
   a message to each agent ID below telling it to continue and to read its handoff file. This has NOT been tested
   after the reboot.
2. **Start fresh agents:** give each one its file in `agents/` (brief, verified state, last actions). Cheaper per
   agent than reloading a long transcript is likely to be, but it loses reasoning not captured in the file.

Run in small waves (3 or 4 at a time). Running many at once is what used up the limit.
Rules for all agents: the "Cookbook" section of `../../CLAUDE.md` (self-verifying, no stage answers, never edit `src/`).

## Cut-off agents
| Task | Agent ID | Files written | Known failures |
|---|---|---|---|
| [PL theory recipes: lambda calculus, types, effects, CPS](agents/a087c819_pl_theory_recipes_lambda_calculus_types_effects_cp.md) | `a087c819572388778` | 3 | dependent_types_nbe.rs |
| [Write alias + loop-opt recipes](agents/a8d88e75_write_alias_loop_opt_recipes.md) | `a8d88e7591948038b` | 2 | loop_optimizations.rs |
| [CRDT todo app, Fugue text, block editor, markdown blocks](agents/a9a7b76a_crdt_todo_app_fugue_text_block_editor_markdown_blo.md) | `a9a7b76a653d1ba8d` | 3 | crdt_block_editor_notion_like.rs |
| [PL analysis recipes: abstract interpretation, dataflow, e-graphs](agents/a07469c9_pl_analysis_recipes_abstract_interpretation_datafl.md) | `a07469c9b69cad1a7` | 3 | abstract_interpretation_intervals.rs, term_rewriting_unification_logic_programming.rs |
| [Write symbolic + egraph recipes](agents/af518059_write_symbolic_egraph_recipes.md) | `af5180591ffe37452` | 2 | egraph_equality_saturation.rs, symbolic_execution_smt_lite.rs |
| [DB production recipes: CDC, schema change, simulation testing, codegen](agents/aa050814_db_production_recipes_cdc_schema_change_simulation.md) | `aa05081490d2d9bd3` | 4 | deterministic_simulation_testing.rs |
| [Time-series DB recipes (6 planned) plus streaming](agents/a7b75077_time_series_db_recipes_6_planned_plus_streaming.md) | `a7b75077d2d3ffb39` | 5 | timeseries_sketches_downsampling_anomaly.rs |
| [DB research recipes: WCOJ, IVM, Datalog, cracking, curves, succinct](agents/affa802d_db_research_recipes_wcoj_ivm_datalog_cracking_curv.md) | `affa802d894eb6ffe` | 6 | succinct_wavelet_fm_index.rs |
| [Vector DB recipes (8 planned) plus capstone](agents/ab709a45_vector_db_recipes_8_planned_plus_capstone.md) | `ab709a4564a6a8318` | 5 | spann_disk_ivf_lite.rs |
| [LSP gaps: workspace symbols, real editor/stdio tests, formatter](agents/a1193267_lsp_gaps_workspace_symbols_real_editor_stdio_tests.md) | `a1193267a3a75f21e` | 3 | see file |
| [HPC and algorithmic optimisation recipes incl. k-way merge](agents/a02843e9_hpc_and_algorithmic_optimisation_recipes_incl_k_wa.md) | `a02843e940dcfe951` | 0 | none seen |
| [Compiler gaps: SSA, GVN, LICM, error spans, modules, lint](agents/a9e2e0ab_compiler_gaps_ssa_gvn_licm_error_spans_modules_lin.md) | `a9e2e0ab937eacf81` | 0 | see file |
| [Concurrent DSA, concurrency interview, microservice patterns, P1 gaps](agents/a0943d56_concurrent_dsa_concurrency_interview_microservice.md) | `a0943d56c47d0b1f4` | 7 | concurrency_interview_questions.rs |
| [Fix intermittent hang in Bw-tree and stress concurrent examples](agents/a2c4523b_fix_intermittent_hang_in_bw_tree_and_stress_concur.md) | `a2c4523b5372cd831` | 0 | see file |
| [Popular crates tour: chrono, time, serde, sqlx, itertools, regex, more](agents/acef9467_popular_crates_tour_chrono_time_serde_sqlx_itertoo.md) | `acef9467aa8971234` | 3 | serde_attributes_enum_representations.rs |
| [Std tour C: iterator, collections, mem, ptr, hash maps](agents/a3100f75_std_tour_c_iterator_collections_mem_ptr_hash_maps.md) | `a3100f75d130d78b6` | 4 | none seen |
| [Std tour D: io, fs, path, time, net, process](agents/a9abed3e_std_tour_d_io_fs_path_time_net_process.md) | `a9abed3e4ee1ed151` | 4 | none seen |
| [Std tour B: str, String, char, slice, array, Vec, numbers](agents/a5caad3b_std_tour_b_str_string_char_slice_array_vec_numbers.md) | `a5caad3bc4a9bd114` | 3 | none seen |
| [Std tour A: Option, Result, convert, borrow, any, error, ops](agents/a1225a63_std_tour_a_option_result_convert_borrow_any_error.md) | `a1225a636bcb95494` | 5 | none seen |
| [Reference backend crate assembling all building blocks](agents/a64051c9_reference_backend_crate_assembling_all_building_bl.md) | `a64051c9b15bfc5bf` | 1 | see file |
| [Backend building-block recipes (gap fillers in web chapter)](agents/a6e61dcf_backend_building_block_recipes_gap_fillers_in_web.md) | `a6e61dcf875c37bec` | 3 | none seen |

## Verified failures (cut-off agents' examples; each run once, 90s limit)
- `dependent_types_nbe`: FAILS exit 101: s:1077:9: assertion `left == right` failed   left: true  right: false note: run with `RUST_BACKTRACE=1` environment variable to display a backtrace  thread 'main' (104596) panicked at examples/compilers_runtimes/dependent_types_nbe.rs:1129:10: 
- `loop_optimizations`: BUILD FAILS
- `crdt_block_editor_notion_like`: FAILS exit 101:  thread 'main' (104787) panicked at examples/distributed/crdt_block_editor_notion_like.rs:941:5: assertion `left == right` failed   left: "<p>Hello </p><p><strong>world</strong></p>"  right: "<p>Hello world</p>" note: run with `RUST_BACKTRACE=1
- `abstract_interpretation_intervals`: TIMEOUT >90s
- `term_rewriting_unification_logic_programming`: BUILD FAILS
- `egraph_equality_saturation`: BUILD FAILS
- `symbolic_execution_smt_lite`: FAILS exit -6:  thread 'main' (107242) has overflowed its stack fatal runtime error: stack overflow, aborting 
- `deterministic_simulation_testing`: FAILS exit 101:  thread 'main' (108187) panicked at examples/distributed/deterministic_simulation_testing.rs:1077:9: seed 589: cluster did not recover and converge after healing note: run with `RUST_BACKTRACE=1` environment variable to display a backtrace 
- `timeseries_sketches_downsampling_anomaly`: FAILS exit 101:  thread 'main' (108379) panicked at examples/database/timeseries_sketches_downsampling_anomaly.rs:189:9: noise: lttb mean error should not lose to every-nth note: run with `RUST_BACKTRACE=1` environment variable to display a backtrace 
- `succinct_wavelet_fm_index`: BUILD FAILS
- `spann_disk_ivf_lite`: FAILS exit 101:  thread 'main' (109033) panicked at examples/search_vectors/spann_disk_ivf_lite.rs:601:5: query-aware pruning should save I/O at similar recall note: run with `RUST_BACKTRACE=1` environment variable to display a backtrace 
- `concurrency_interview_questions`: FAILS exit 101:  thread 'main' (113905) panicked at examples/interview/concurrency_interview_questions.rs:831:9: assertion `left == right` failed: incremental detector disagrees with the full-graph check   left: true  right: false note: run with `RUST_BACKTRAC
- `cb-crate-tour`: example `serde_attributes_enum_representations` does not compile.
- `cb-compiler-tools`: failing tests in `fmt_range.rs` and `lsp_golden.rs`.
- `cb-backend-reference`: compiles, zero tests.

NOT checked: examples written only by completed agents were compiled today but not run. The full `./check.sh`
has not been run since the cut-off.

Check: `concurrency_interview_questions` fails on a deadlock-detector assertion that looks like graph cycle
detection (from the assertion text only). CLAUDE.md bars cycle detection from the cookbook, so review that section.

## Coordinator's remaining to-do (reconstructed from its last messages and summary)
- [ ] Finish the 21 tasks above.
- [ ] `stream_processing_windows`, `mini_vector_database` and any other planned recipe still missing (see `../courses/`).
- [ ] The Bw-tree load-only hang: confirm a root-cause fix. Also recheck the optimistic-lock-coupling B-tree and the group-commit throughput assertion.
- [ ] The five recipe names invented in `../projects/` (marked as planned there): write them or remove them.
- [ ] Practice docs for recipes added after the practice-doc agents ran.
- [ ] Full `./check.sh` on an idle machine, then fix failures and timing-dependent asserts.
- [ ] Check that `Read:` links resolve.
- [ ] Regenerate: `python3 gen_manifest.py`, `python3 index.py >| INDEX.md` (also check courses.py and paths.py).
- [ ] Final report: separate verified from agent-reported (Linux/Windows/x86 code only type-checked; Miri not run).

Older context: `coordinator_last_summary.md`. The FlowForge stages themselves are untouched by this batch.

## Gap queue (user asked on 2026-11-26 to fix identified gaps)
Run at most 4 agents at once, counting waves. Do NOT trim over-length files: that deletes working lessons.
- [x] G1 crate tour: deepen the 15 examples under the 400-line minimum; exercise clap env fallback; cover eyre/miette and
      bit-set/bitvec; itertools sorted_by; run the "std Mutex across await" broken case safely if it can be deterministic.
- [ ] G2 time-series/streaming: exact oracle for session windows beyond lateness bounds (now only count/sum conservation);
      targeted test for the t-digest upper-tail fix; test that catches a source keeping pre-crash max_ts after restore.
- [ ] G3 PL/compiler test gaps: directed test for loop unroll's compare-register refusal; check the random tests (not only
      hand-written ones) catch a guarded-arm coverage bug in pattern_match; random 0..=255 range columns there;
      random generator/scheduler programs in algebraic_effects.
- [ ] G4 gaps reported by wave 2 and wave 3 agents (add here as they report).
- [ ] G5 old briefs with no known failure that were never confirmed complete: std tours (`a1225a63`, `a5caad3b`,
      `a3100f75`, `a9abed3e`), HPC `a02843e9`, compiler gaps `a9e2e0ab`, Bw-tree hang `a2c4523b`, web `a6e61dcf`.
- [ ] G6 (after all agents) five invented recipe names in projects/, practice docs, regenerate INDEX/courses/paths,
      full ./check.sh on an idle machine, check links.

Waiting on the user: spoiler warnings for the cycle-check / reverse post-order sections; per-wave commits.

## Wave 3
- `a0943d56` (concurrency, interview, microservices, P1 gaps) done and re-verified: 14 files, no warnings, 10 runs each, 0 failures.
- `a1193267` + `a9e2e0ab` (compiler tooling) done and re-verified: cb-compiler 70 and cb-compiler-tools 83 tests pass, 3 runs.
  NOT started: compiler brief item 4 (modules, imports, cross-file navigation) and item 6 (unqualified enum variants).
  lsp_golden was re-blessed by the agent after its own review; not re-reviewed here. cargo fmt reformatted much of cb-compiler.
- `a64051c9` (reference backend) still running when this was written.
- Owner decision: Q11 in concurrency_interview_questions is graph cycle detection (SPOILER note in the header).


## Wave 4 (user: "continue old agent tasks", 2026-11-26)
Running with at most 4 agents at once (reference backend `a64051c9` may still be running).
- W4a: std tours A + B (`a1225a63`, `a5caad3b`); notes in progress/std_ab.md
- W4b: std tours C + D (`a3100f75`, `a9abed3e`); notes in progress/std_cd.md
- W4c: Bw-tree hang (`a2c4523b`), then HPC and algorithms (`a02843e9`); notes in progress/hpc_bwtree.md
Queued for wave 5: web backend gap fillers (`a6e61dcf`), G2, G3, compiler brief items 4 and 6. Then G6.

- 2026-11-26: reference backend `a64051c9` done and re-verified (153 tests, 3 runs). WAVE 3 COMPLETE.
  Dockerfile/compose never built; gaps listed in crates/cb-backend-reference/docs/PRODUCTION_CHECKLIST.md.
  Its report says it ran rm -rf on scratchpad/mut/crate (a temporary folder another agent used) without checking first.
- Wave 4 (std AB, std CD, Bw-tree + HPC) still running.
- Wave 4 std tours done and re-verified: all 45 files in examples/std_tour build without warnings and exit 0 three times;
  std_hashmap_entry_api_patterns had been flaky (78/300 per its agent), now 0 failures in 100 runs here.
  Pages A/B are shorter than the brief (310-710 lines vs 600-1500). Linux/Windows/x86 never run.
- Still running: Bw-tree + HPC. Queued: web backend gap fillers, G2, G3, compiler items 4 and 6, then G6.

## Owner direction (2026-11-26)
Finish all recipes and generate the additional information here first; then move the cookbook into anneal
(`~/projects/learn-rust`) and implement it there. Plan: `learn-rust/docs/COOKBOOK.md` (section 19), outline in
`learn-rust/docs/cookbook/OUTLINE.md`. Write pages in anneal's SdMd format; approve one page per kind before bulk writing.

- Bw-tree + HPC agent reported: hang reproduced and fixed (bounded delta chain); HPC/algorithm files 880-893 already present.
  OLC B-tree old slow run not reproduced, no fix claimed.
- Re-verified 2026-11-26: bw_tree_latch_free, logging_schemes_group_commit, optimistic_lock_coupling_btree and
  lru_k_replacer_disk_scheduler each passed 100 runs (worst 0.47 s, 3.57 s, 4.54 s, 1.41 s). WAVE 4 COMPLETE.

## Sample pages (user agreed to the "ready to move" checklist and samples first)
- Format: ../pages/FORMAT.md; checker: ../pages/check.py (self-test: passes a good page, rejects 7 planted faults).
- Three agents writing 6 samples: testing-unsafe-code, mini-kv-store, hashmap-entry-api, cow-borrow-until-you-must-own,
  choosing-an-error-type, acquire-release-ordering. Owner approves these before any bulk page writing.
- Still queued: web backend gap fillers, G2, G3, compiler brief items 4 and 6, then G6.
- Agreed and in the mockup: GitBook-like structure (COOKBOOK.md section 21).
- 2026-11-26: user said "do what's best and useful" on format questions. Format upgraded (compile_fail, [[methods]],
  anchors, hl and title checks, --strict); decisions in pages/FORMAT.md. hashmap-entry-api and cow pages reported, checked,
  and sent back to adopt the upgrade. Waiting on: those revisions, testing-unsafe-code, mini-kv-store,
  choosing-an-error-type, acquire-release-ordering.

- 4/6 samples verified (strict + links): hashmap, cow, choosing-an-error-type, acquire-release-ordering (+8 loom, 5 miri tests). Waiting: testing-unsafe-code, mini-kv-store. Pending format gaps: loom/miri not run by check.py; compile_fail std-only; quoted output unchecked; inline links unchecked.
- rustfmt applied (544 cookbook files differ from checkpoint incl. earlier edits; root tests/ formatted, src/ unchanged); full check.sh running. Mockup: subject tabs, one-page subject indexes, all stored user features removed (COOKBOOK.md section 22).
- 2026-11-26 post-rustfmt: full check.sh 473 pass, 1 fail (cb-macros-demo trybuild stderr, quoted source lines only; re-blessed, crate tests pass; full script not rerun after fix). Two 2021-edition page crates reformatted with cargo fmt; 6/6 pages pass --strict --links; loom 8, planted 4/4, miri sound 20. Format with cargo fmt per project, not rustfmt --edition 2024 on every file. Awaiting owner approval of samples.

## 2026-11-26, after "commit and deploy to anneal"
- FlowForge local commit 61c9d1b (no remote).
- Anneal: fast-forwarded to origin/master, Cookbook first release implemented (not yet committed at the time of this note);
  UI improvements with ideas from the genuine.dev blog/wiki designs; docs/COOKBOOK.md is now the current guide there.
- Owner: keep all guide material public, including the rlox review.
- Queued research in handoff/ideas/: books.md, 40tude.md, interview-guide.md. Owner asked for books ideas and separate 40tude and
  interview-guide sections.
- The mini_kv_store problems reported by the sample author are still unfixed and unverified.
