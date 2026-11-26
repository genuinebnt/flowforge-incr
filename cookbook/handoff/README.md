# Handoff: cookbook work interrupted on 2026-11-26

The old session (`46de2e77-65d5-447d-a9c3-c8a64f095d49`) hit the 5-hour usage limit at about 03:08 UTC (08:38 IST)
while subagents were running; the machine was later restarted. Of 114 subagent transcripts, 93 completed and
21 were cut off. All transcripts survive. `/tmp` was wiped.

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
