# Time-series recipes (860-865): progress (resuming agent a7b75077): COMPLETE

All six build with 0 warnings and exit 0 in 3 runs each (well within 90s), identical output across runs.

- 860 timeseries_gorilla: unchanged
- 861 tsm_time_series_engine: unchanged
- 862 hypertables_continuous_aggregates: unchanged
- 863 asof_joins_gap_filling: header comments only (wrong type name Dup -> DupPolicy)
- 864 timeseries_sketches_downsampling_anomaly: FIXED. The "lttb mean error <= every-nth" claim was false
  (300-seed harness: ratio 1.29-1.49 on noise). Also fixed: "minmax keeps every spike" and max-error claims (false),
  DDSketch cap=150 claim (false), t-digest upper-tail edge case.
- 865 stream_processing_windows: NEW; gen_manifest.py run. 7 of 8 planted bugs caught (survivor only delays watermarks).

## Left open
- Over the 500-1000 line target: 860, 861, 865
- courses/time_series_databases.md still shows these recipes as planned (not edited: not owned)
- INDEX.md not regenerated (by instruction); check.sh not run (it also tests other agents' files)
