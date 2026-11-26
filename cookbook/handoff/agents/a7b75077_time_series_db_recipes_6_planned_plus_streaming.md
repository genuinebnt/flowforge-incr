# Time-series DB recipes (6 planned) plus streaming

- Agent ID: `a7b75077d2d3ffb39` (type `general-purpose`, spawn depth 1)
- Ran 2026-11-26T02:46:41 to 2026-11-26T03:10:36 UTC. Cut off by the 5-hour usage limit. It never sent a final report.
- Full transcript: `/Users/genuinebasilnt/.claude/projects/-Users-genuinebasilnt-projects-flowforge/46de2e77-65d5-447d-a9c3-c8a64f095d49/subagents/agent-a7b75077d2d3ffb39.jsonl`

## Verified state after reboot (2026-11-26)

- `examples/encoding_compression/timeseries_gorilla.rs`: runs ok
- `examples/database/tsm_time_series_engine.rs`: runs ok
- `examples/database/hypertables_continuous_aggregates.rs`: runs ok
- `examples/database/asof_joins_gap_filling.rs`: runs ok
- `examples/database/timeseries_sketches_downsampling_anomaly.rs`: FAILS exit 101:  thread 'main' (108379) panicked at examples/database/timeseries_sketches_downsampling_anomaly.rs:189:9: noise: lttb mean error should not lose to every-nth note: run with `RUST_BACKTRACE=1` environment variable to display a backtrace 

"runs ok" means the binary exited 0 once. It does NOT mean the brief is complete.

## How to continue

1. Read the original brief below. It is the definition of done.
2. Compare each deliverable in it against the files on disk. Do not rewrite files that already satisfy it.
3. Fix the failures listed above first. A failing assertion may be a real bug: do not weaken it just to pass.
4. Write whatever is still missing, then run `./check.sh <name-prefix>` and report results truthfully.

### Names in the brief with no matching example file (automatic guess: may include function or crate names)

`stream_processing_windows`, `time_bucket_gapfill`, `time_series_databases`

## Original brief and any follow-up messages (verbatim)

````text
First read /private/tmp/claude-501/-Users-genuinebasilnt-projects-flowforge/46de2e77-65d5-447d-a9c3-c8a64f095d49/scratchpad/BRIEF.md and follow it exactly. Also read examples/encoding_compression/encodings_codecs.rs, examples/database/columnar_encodings.rs, examples/database/lsm_compaction_strategies.rs and examples/data_structures/hyperloglog.rs. Topic: TIME-SERIES DATABASES (the course map courses/time_series_databases.md lists these as planned; names are FIXED).

YOUR FILES (RECIPE numbers 860-865; 500-1000 lines each):
1. examples/encoding_compression/timeseries_gorilla.rs (860, advanced): Facebook Gorilla compression: delta-of-delta timestamp encoding with the bucketed variable-length prefix codes, XOR float compression with leading/trailing zero windows (control bits 0, 10, 11), a BitWriter/BitReader, a block/chunk format with header, then also the Chimp/Chimp128 and Elf-style improvements described or implemented in a simplified form, integer delta+zigzag+simple8b-like packing, and dictionary/RLE for tags; verify exact round trip on 3000 random series (regular, jittery, bursty, constant, random walk, NaN/inf/-0.0, i64 extremes, out-of-order input rejected or handled) and print bits per sample per dataset type vs raw 128 bits, with asserts that regular timestamps cost about 1 bit and constant values about 1 bit.
2. examples/database/tsm_time_series_engine.rs (861, advanced): a TSM/InfluxDB- or Prometheus-TSDB-style engine: series identified by (measurement, tag set) with an inverted index from tag key=value to postings of series ids (sorted, intersected/unioned with galloping search; regex/not-equals matchers), a write path with WAL + in-memory head block + out-of-order handling, flush to immutable compressed blocks (use simple delta/XOR encoding or reuse ideas from Gorilla, standalone), block index by time range, compaction merging overlapping blocks with retention/TTL deletion, tombstones, cardinality explosion accounting (series count growth by high-cardinality tags, printed), and a query layer: range selection, label matchers, downsampling by step with aggregation (sum/avg/min/max/count/rate with counter-reset handling, last), staleness markers. Verify against a brute-force in-memory oracle on 2000 random write/query/compaction/crash-recovery workloads (crash at random points: recover from the WAL, no acked sample lost).
3. examples/database/hypertables_continuous_aggregates.rs (862, advanced): TimescaleDB-style ideas: HYPERTABLE partitioning by time chunk (and optionally a space dimension hash), chunk exclusion by time predicates, chunk-level compression policy (older chunks converted to columnar segments with segment-by and order-by columns), retention by dropping whole chunks, CONTINUOUS AGGREGATES (materialised rollups by time_bucket with an invalidation log for late-arriving data, real-time aggregation = materialised part UNION raw tail, refresh policy), and gapfill / time_bucket_gapfill / last-observation-carried-forward semantics; verify query results equal a brute-force recomputation from raw data after 2000 random insert/late-arrival/delete/refresh sequences, with pruning stats printed (chunks scanned vs total).
4. examples/database/asof_joins_gap_filling.rs (863, intermediate): time-series join and alignment semantics: ASOF JOIN (backward, forward, nearest, with tolerance, grouped by key) via merge-style two-pointer and via binary search, window joins (all right rows within [t-a, t+b]), interval joins, resampling/downsampling with linear/forward-fill/zero/null fill, out-of-order and duplicate timestamps policies, time zones and daylight-saving pitfalls using integer epoch math (no external crates), irregular vs regular series alignment and the tolerance of join keys; verify against O(n*m) oracles on 3000 random inputs including ties, empty sides, equal timestamps and NaNs.
5. examples/database/timeseries_sketches_downsampling_anomaly.rs (864, advanced): analytics on streams of samples: LTTB (largest-triangle-three-buckets) and min/max-per-bucket downsampling for charts (assert the visual extrema are preserved for minmax), t-digest or DDSketch quantile sketches (merge across shards, relative-error guarantee asserted for DDSketch against exact quantiles on random data), exponentially-weighted moving averages with irregular time deltas, Holt-Winters or seasonal decomposition-lite, anomaly detection by robust z-score (median/MAD), CUSUM and EWMA control charts with false-alarm/detection-delay measurement on synthetic series with injected anomalies (assert detection within bounds and a bounded false-positive rate), change-point detection (PELT or binary segmentation with a penalty), and forecasting with a simple AR(1)/seasonal-naive baseline compared with MAE. Print the tables.
6. examples/distributed/stream_processing_windows.rs (865, advanced): stream processing: event time vs processing time, watermarks (bounded out-of-orderness and per-partition min watermark), tumbling/sliding/session windows, allowed lateness and late-data side output, triggers (on watermark, early firing, per-element), keyed state with checkpointing (aligned barriers in the Chandy-Lamport style, restart from the last checkpoint with exactly-once state effects via replayable source offsets and idempotent/transactional sink), joins of two streams within a time bound, and backpressure with a bounded buffer. Verify against a batch oracle that groups the full data set by event-time window: for 1000 random out-of-order streams with random failures/restarts the streaming result equals the oracle exactly when lateness is within bounds and the late-dropped counts are right when not; print window counts and latency.
Cite (confirm URLs): Pelkonen et al. 'Gorilla: A Fast, Scalable, In-Memory Time Series Database' (VLDB 2015), Liakos et al. 'Chimp', Steinarsson 'Downsampling Time Series for Visual Representation' (LTTB), Masson et al. 'DDSketch', Dunning 't-digest', Akidau et al. 'The Dataflow Model', Carbone et al. 'Lightweight Asynchronous Snapshots for Distributed Dataflows', the Prometheus TSDB docs/blog on its storage format, TimescaleDB docs.
````

## Its own notes (last 8)

> Not registered yet; run the manifest.


## Last 10 tool calls with results

**Bash**
````text
{"command": "python3 - <<'EOF'\np='examples/database/hypertables_continuous_aggregates.rs'\ns=open(p).read()\na=\"let mut out: Buckets = self.mat.range((lo, 0)..(hi.min(self.wm), 0)).filter(|(k, _)| keep(k)).map(|(k, v)| (*k, *v)).collect();\"\nassert a in s\ns=s.replace(a,\"let upto = hi.min(self.wm);\\n        let mut out: Buckets = if lo < upto { self.mat.range((lo, 0)..(upto, 0)).filter(|(k, _)| keep(k)).map(|(k, v)| (*k, *v)).collect() } else { Buckets::new() };\")\nopen(p,'w').write(s)\nEOF\nCARGO_TARGET_DIR=/tmp/cb_target_shared cargo build --release --example hypertables_continuous_aggregates 2>&1 | grep -E \"^(warning|error)\" -A5 | head -30; time (/tmp/cb_target_shared/release/examples/hypertables_continuous_aggregates 2>&1 | tail -12)", "timeout": 300000}
--- result ---
continuous aggregate demo (bucket 10, chunk 100):
  late row at t=33 -> invalidation (30,40); RealTime stale (count 2), Fresh/refresh see count 3; tail row t=71 needs no log entry
  after drop_chunks(100): raw rows 0 but bucket 0 still {count 2, sum 2}

2000 random hypertable workloads vs brute-force oracle: all equal
  ops 147379 (late inserts 74906, rejected inserts 5515, deletes 8746, refreshes 14605, compress runs 11763, chunks dropped 22169)
  cagg: fresh checks 79754, real-time checks 79754, stale buckets masked 72072, invalidations 78505, re-materialised ranges 75264
  decompress-on-delete events 3654
  pruning over all scans: chunks scanned 943905 of 3277313 visited-or-skipped (28.8%), segments skipped 161554 of 458433

all hypertables_continuous_aggregates checks passed
( /tmp/cb_target_shared/release/examples/hypertables_continuous_aggregates 2>)  0.82s user 0.01s system 29% cp …[clipped]
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook && python3 - <<'EOF'\np='examples/database/hypertables_continuous_aggregates.rs'\ns=open(p).read()\na=\"let mut out: Buckets = self.mat.range((lo, 0)..(hi.min(self.wm), 0)).filter(|(k, _)| keep(k)).map(|(k, v)| (*k, *v)).collect();\"\nassert a in s\ns=s.replace(a,\"let upto = hi.min(self.wm);\\n        let mut out: Buckets = if lo < upto { self.mat.range((lo, 0)..(upto, 0)).filter(|(k, _)| keep(k)).map(|(k, v)| (*k, *v)).collect() } else { Buckets::new() };\")\nopen(p,'w').write(s)\nEOF\nCARGO_TARGET_DIR=/tmp/cb_target_shared cargo build --release --example hypertables_continuous_aggregates 2>&1 | grep -E \"^(warning|error)\" -A5 | head -30; time (/tmp/cb_target_shared/release/examples/hypertables_continuous_aggregates 2>&1 | tail -12)", "timeout": 300000}
--- result ---
continuous aggregate demo (bucket 10, chunk 100):
  late row at t=33 -> invalidation (30,40); RealTime stale (count 2), Fresh/refresh see count 3; tail row t=71 needs no log entry
  after drop_chunks(100): raw rows 0 but bucket 0 still {count 2, sum 2}

2000 random hypertable workloads vs brute-force oracle: all equal
  ops 147379 (late inserts 74906, rejected inserts 5515, deletes 8746, refreshes 14605, compress runs 11763, chunks dropped 22169)
  cagg: fresh checks 79754, real-time checks 79754, stale buckets masked 72072, invalidations 78505, re-materialised ranges 75264
  decompress-on-delete events 3654
  pruning over all scans: chunks scanned 943905 of 3277313 visited-or-skipped (28.8%), segments skipped 161554 of 458433

all hypertables_continuous_aggregates checks passed
( /tmp/cb_target_shared/release/examples/hypertables_continuous_aggregates 2>)  0.82s user 0.01s system 29% cp …[clipped]
````

**Write**
````text
{"file_path": "/Users/genuinebasilnt/projects/flowforge/cookbook/examples/database/asof_joins_gap_filling.rs", "content": "//! RECIPE 863 (database): time-series joins and alignment: ASOF/window/interval joins, resampling and gap filling, ordering and duplicate policies, DST-safe integer time math.\n//! LEVEL: intermediate\n//! Use in: joining trades to the latest quote, sensor streams to reference data, aligning irregular series to a regular grid, daily rollups in a local time zone.   Run: cargo run --release --example asof_joins_gap_filling\n//! COMMON USES: ASOF JOIN in kdb+/q (`aj`), DuckDB, ClickHouse, QuestDB and Snowflake; pandas `merge_asof` and `resample().ffill()`; TimescaleDB\n//! `time_bucket_gapfill` + `locf`/`interpolate`; Flink/Beam interval joins; finance (trade/quote alignment), IoT (sensor fusion), observability (aligning metrics).\n//! Course: CMU 15-445/721 (join algo …[clipped]
--- result ---
File created successfully at: /Users/genuinebasilnt/projects/flowforge/cookbook/examples/database/asof_joins_gap_filling.rs (file state is current in your context — no need to Read it back)
````

**Bash**
````text
{"command": "python3 gen_manifest.py | tail -1; CARGO_TARGET_DIR=/tmp/cb_target_shared cargo build --release --example asof_joins_gap_filling 2>&1 | grep -E \"^(warning|error)\" -A7 | head -50; /tmp/cb_target_shared/release/examples/asof_joins_gap_filling 2>&1 | tail -50", "timeout": 400000}
--- result ---
398 examples registered
trades at [99,100,199 (sym1), 205 (sym2), 260 (sym1)] joined to quotes sym1@100=10 sym1@200=11 sym2@150=50:
  backward                : [None, Some(10.0), Some(10.0), Some(50.0), Some(11.0)]
  backward, exact excluded: [None, None, Some(10.0), Some(50.0), Some(11.0)]
  backward, tolerance 50  : [None, Some(10.0), None, None, None]
  forward                 : [Some(10.0), Some(10.0), Some(11.0), None, None]
  nearest                 : [Some(10.0), Some(10.0), Some(11.0), Some(50.0), Some(11.0)]

thread 'main' (73829004) panicked at examples/database/asof_joins_gap_filling.rs:503:5:
assertion `left == right` failed
  left: [None, Some(10.0), None, None, None]
 right: [None, Some(10.0), Some(10.0), Some(50.0), None]
note: run with `RUST_BACKTRACE=1` environment variable to display a backtrace
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook && python3 gen_manifest.py | tail -1; CARGO_TARGET_DIR=/tmp/cb_target_shared cargo build --release --example asof_joins_gap_filling 2>&1 | grep -E \"^(warning|error)\" -A7 | head -50; /tmp/cb_target_shared/release/examples/asof_joins_gap_filling 2>&1 | tail -50", "timeout": 400000}
--- result ---
398 examples registered
trades at [99,100,199 (sym1), 205 (sym2), 260 (sym1)] joined to quotes sym1@100=10 sym1@200=11 sym2@150=50:
  backward                : [None, Some(10.0), Some(10.0), Some(50.0), Some(11.0)]
  backward, exact excluded: [None, None, Some(10.0), Some(50.0), Some(11.0)]
  backward, tolerance 50  : [None, Some(10.0), None, None, None]
  forward                 : [Some(10.0), Some(10.0), Some(11.0), None, None]
  nearest                 : [Some(10.0), Some(10.0), Some(11.0), Some(50.0), Some(11.0)]

thread 'main' (73829004) panicked at examples/database/asof_joins_gap_filling.rs:503:5:
assertion `left == right` failed
  left: [None, Some(10.0), None, None, None]
 right: [None, Some(10.0), Some(10.0), Some(50.0), None]
note: run with `RUST_BACKTRACE=1` environment variable to display a backtrace
````

**Bash**
````text
{"command": "sed -i '' 's/tolerance 50  :/tolerance 60  :/; s/tolerance: Some(50), ..base }), vec!\\[None, Some(10.0), Some(10.0), Some(50.0), None\\]/tolerance: Some(60), ..base }), vec![None, Some(10.0), None, Some(50.0), Some(11.0)]/; s/AsofCfg { tolerance: Some(50), ..base }));/AsofCfg { tolerance: Some(60), ..base }));/' examples/database/asof_joins_gap_filling.rs && grep -n \"Some(50)\\|Some(60)\" examples/database/asof_joins_gap_filling.rs | head; CARGO_TARGET_DIR=/tmp/cb_target_shared cargo build --release --example asof_joins_gap_filling 2>&1 | grep -E \"^(warning|error)\" -A7 | head -30; /tmp/cb_target_shared/release/examples/asof_joins_gap_filling 2>&1 | tail -40", "timeout": 400000}
--- result ---
499:    println!("  backward, tolerance 60  : {:?}", show(&AsofCfg { tolerance: Some(60), ..base }));
503:    assert_eq!(show(&AsofCfg { tolerance: Some(60), ..base }), vec![None, Some(10.0), None, Some(50.0), Some(11.0)]);
trades at [99,100,199 (sym1), 205 (sym2), 260 (sym1)] joined to quotes sym1@100=10 sym1@200=11 sym2@150=50:
  backward                : [None, Some(10.0), Some(10.0), Some(50.0), Some(11.0)]
  backward, exact excluded: [None, None, Some(10.0), Some(50.0), Some(11.0)]
  backward, tolerance 60  : [None, Some(10.0), None, Some(50.0), Some(11.0)]
  forward                 : [Some(10.0), Some(10.0), Some(11.0), None, None]
  nearest                 : [Some(10.0), Some(10.0), Some(11.0), Some(50.0), Some(11.0)]
asof merge == bsearch == oracle on 3000 random cases (13510/35845 left rows matched)
window join and interval join (incl. empty and equal-start intervals) vs O(n*m)  …[clipped]
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook && sed -i '' 's/tolerance 50  :/tolerance 60  :/; s/tolerance: Some(50), ..base }), vec!\\[None, Some(10.0), Some(10.0), Some(50.0), None\\]/tolerance: Some(60), ..base }), vec![None, Some(10.0), None, Some(50.0), Some(11.0)]/; s/AsofCfg { tolerance: Some(50), ..base }));/AsofCfg { tolerance: Some(60), ..base }));/' examples/database/asof_joins_gap_filling.rs && grep -n \"Some(50)\\|Some(60)\" examples/database/asof_joins_gap_filling.rs | head; CARGO_TARGET_DIR=/tmp/cb_target_shared cargo build --release --example asof_joins_gap_filling 2>&1 | grep -E \"^(warning|error)\" -A7 | head -30; /tmp/cb_target_shared/release/examples/asof_joins_gap_filling 2>&1 | tail -40", "timeout": 400000}
--- result ---
499:    println!("  backward, tolerance 60  : {:?}", show(&AsofCfg { tolerance: Some(60), ..base }));
503:    assert_eq!(show(&AsofCfg { tolerance: Some(60), ..base }), vec![None, Some(10.0), None, Some(50.0), Some(11.0)]);
trades at [99,100,199 (sym1), 205 (sym2), 260 (sym1)] joined to quotes sym1@100=10 sym1@200=11 sym2@150=50:
  backward                : [None, Some(10.0), Some(10.0), Some(50.0), Some(11.0)]
  backward, exact excluded: [None, None, Some(10.0), Some(50.0), Some(11.0)]
  backward, tolerance 60  : [None, Some(10.0), None, Some(50.0), Some(11.0)]
  forward                 : [Some(10.0), Some(10.0), Some(11.0), None, None]
  nearest                 : [Some(10.0), Some(10.0), Some(11.0), Some(50.0), Some(11.0)]
asof merge == bsearch == oracle on 3000 random cases (13510/35845 left rows matched)
window join and interval join (incl. empty and equal-start intervals) vs O(n*m)  …[clipped]
````

**Bash**
````text
{"command": "python3 - <<'EOF'\np='examples/database/asof_joins_gap_filling.rs'\ns=open(p).read()\ns=s.replace(\"let utc: Vec<i64> = (from..to).step_by(3600).collect();\",\"let utc: Vec<i64> = (from..to).step_by(1800).collect();\")\ns=s.replace(\"in two years of hourly UTC samples\",\"in two years of half-hourly UTC samples\")\nopen(p,'w').write(s)\nEOF\nCARGO_TARGET_DIR=/tmp/cb_target_shared cargo build --release --example asof_joins_gap_filling 2>&1 | grep -E \"^(warning|error)\" -A7 | head -30; /tmp/cb_target_shared/release/examples/asof_joins_gap_filling 2>&1 | tail -8; wc -l examples/database/asof_joins_gap_filling.rs", "timeout": 400000}
--- result ---
         inf     100.0%

time zones: on 2024-11-03 hourly samples per bucket: local day 25, naive UTC day 24
  wall-clock readings that go backwards in two years of half-hourly UTC samples: 2 (one per fall-back)
  local-day lengths in 2024: 23h x1, 25h x1, 24h x364; fold hours seen 4
civil-date math, DST gap/fold resolution and local-day buckets: ok

all asof_joins_gap_filling checks passed
     673 examples/database/asof_joins_gap_filling.rs
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook && python3 - <<'EOF'\np='examples/database/asof_joins_gap_filling.rs'\ns=open(p).read()\ns=s.replace(\"let utc: Vec<i64> = (from..to).step_by(3600).collect();\",\"let utc: Vec<i64> = (from..to).step_by(1800).collect();\")\ns=s.replace(\"in two years of hourly UTC samples\",\"in two years of half-hourly UTC samples\")\nopen(p,'w').write(s)\nEOF\nCARGO_TARGET_DIR=/tmp/cb_target_shared cargo build --release --example asof_joins_gap_filling 2>&1 | grep -E \"^(warning|error)\" -A7 | head -30; /tmp/cb_target_shared/release/examples/asof_joins_gap_filling 2>&1 | tail -8; wc -l examples/database/asof_joins_gap_filling.rs", "timeout": 400000}
--- result ---
         inf     100.0%

time zones: on 2024-11-03 hourly samples per bucket: local day 25, naive UTC day 24
  wall-clock readings that go backwards in two years of half-hourly UTC samples: 2 (one per fall-back)
  local-day lengths in 2024: 23h x1, 25h x1, 24h x364; fold hours seen 4
civil-date math, DST gap/fold resolution and local-day buckets: ok

all asof_joins_gap_filling checks passed
     673 examples/database/asof_joins_gap_filling.rs
````

**Write**
````text
{"file_path": "/Users/genuinebasilnt/projects/flowforge/cookbook/examples/database/timeseries_sketches_downsampling_anomaly.rs", "content": "//! RECIPE 864 (database): analytics on sample streams: LTTB / min-max downsampling, DDSketch and t-digest quantiles, irregular EWMA, Holt-Winters, anomaly detectors, change points, forecasting.\n//! LEVEL: advanced\n//! Use in: the analysis layer on top of a time-series store: chart rendering, latency percentiles, alerting, capacity forecasts.   Run: cargo run --release --example timeseries_sketches_downsampling_anomaly\n//! COMMON USES: LTTB in Grafana-style chart panels; DDSketch in Datadog's agent and OpenTelemetry exponential histograms (same log-bucket idea); t-digest in Elasticsearch,\n//! Prometheus-adjacent tools and many OLAP engines; CUSUM/EWMA control charts in SPC and alerting; PELT in the `ruptures` library; Holt-Winters in RRDtool and …[clipped]
--- result ---
File created successfully at: /Users/genuinebasilnt/projects/flowforge/cookbook/examples/database/timeseries_sketches_downsampling_anomaly.rs (file state is current in your context — no need to Read it back)
````

