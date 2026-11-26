# Progress: concurrency / interview / microservices batch (resume of agent a0943d56)

## Done and verified (release, binary run directly)
- [x] interview/concurrency_interview_questions (650): Q11 panic was a bug in the TEST ORACLE (rejected edge never added to the full graph);
      detector was right. SPOILER line added to header (Q11 is cycle detection; owner decides). 2 warnings fixed; Q21 500ms check -> predicate-call count. 30/30.
- [x] concurrency/read_copy_update_and_hazard_patterns (903): added AtomicPtr RCU + drop-count reclamation, writer-progress demo,
      made blocked-writer check non-vacuous. 30/30; scaled copy clean under Miri seeds 0-3.
- [x] concurrent_hashmap_designs, concurrent_skiplist_btree_ordered_map, mpmc_queues_michael_scott_and_combining,
      concurrent_counters_and_statistics, model_checker_for_concurrent_code (900-902, 904, 905): unchanged, no warnings, 25/25.

## Were missing from the brief; all added
- [x] interview/systems_design_in_code (651): written, 16 questions, no warnings, 25/25. 1427 lines (over the 450-1100 target; not trimmed).
- [x] microservices/api_gateway_service_discovery (910): written, 742 lines, no warnings, 3/3, 3 links 200.
- [x] microservices/strangler_fig_shadow_traffic (911): written, 613 lines, no warnings, 3/3, 3 links 200.
- [x] microservices/idempotency_dedup_leader_fencing_store (912): written, 650 lines, no warnings, 25/25, 4 links 200.
- [x] dev_tools/metrics_prometheus_histograms_load_testing (913): written, no warnings, 25/25, 4 links 200.
- [x] networking/protobuf_grpc_wire_format (914): written, no warnings, 3/3; doc vectors checked against the live protobuf page. Over 1100 lines.
- [x] web/security_pitfalls_secure_coding (915): written, 859 lines, no warnings, 3/3, 4 links 200. Unix only.
- [x] DEPLOYMENT.md: written; 31 links 200; Rust shutdown snippet compiles; Dockerfile/YAML/Terraform NOT built, applied or validated.

## Notes for the coordinator
- All brief deliverables now exist. INDEX.md / courses / paths NOT regenerated (not this task). gen_manifest.py was run.
- Over the 450-1100 line target (not trimmed): 650 (~1550), 651 (~1430), 914 (~1280).
- Two bot-blocked links (dl.acm.org, leetcode.com returned 403) are now cited by name only.
- Owner decision: Q11 of concurrency_interview_questions is cycle detection (SPOILER line added).
