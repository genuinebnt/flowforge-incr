# Vector DB recipes: progress (resume of agent ab709a45)

STATUS: brief's 8 files exist and pass (0 warnings, 3x exit 0 within 90s).

- vector_distance_kernels_simd (870): unchanged. x86_64 path type-checked only, never run.
- scalar_binary_quantization_rescoring (871): unchanged.
- filtered_ann_hybrid_search (872): header now says the planner 3x bound is vs ELIGIBLE plans (hindsight ratio 7.7x,
  so the brief's stronger "3x of the best" is NOT met); BTreeMap print.
- vector_index_updates_persistence (873): was nondeterministic (HashMap oracle sampled by position) -> BTreeMap;
  header ratio fixed. 200-run stress: 0 failures, 1 distinct output.
- spann_disk_ivf_lite (874): FIXED. Pruning code correct; claim false on near-isotropic data. Equal-I/O study now.
  Also empty-list read count + capacity doc.
- ann_evaluation_harness (875): new.
- dimensionality_reduction_jl_pca (876): new.
- mini_vector_database (877): new capstone, header "CAPSTONE 877"; ~2730 lines (brief said 1500-2500).
  Fixed a flaky test bug (TOKEN row matched the readers' filter at version 1). 200-run stress: 0 failures.
  7/7 planted bugs caught (scratch copies).

Not done by this task (shared files): INDEX.md, search_vectors/README.md, courses/vector_databases.md still say planned.
Full ./check.sh not run.
