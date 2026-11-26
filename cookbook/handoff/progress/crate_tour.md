# cb-crate-tour: closing coverage gaps

Order: explicit gaps first (anyhow/eyre, clap env, collections bit sets, itertools), then thinnest first
(uuid, url, bytes, regex, time, criterion, tracing, tempfile, reqwest, serde formats, sqlx, tokio).
chrono and serde attributes: no listed gap and above 400 lines; not planned.

Baseline: examples build. Each entry below is added only after the example has run with exit 0.

## Done
- anyhow_thiserror_eyre_error_design: eyre (custom EyreHandler), miette spans, anyhow edges (from_boxed / into_boxed downcast pitfalls). Ran 3x ok. deps eyre, miette added. color-eyre skipped (reason in header).
- clap_derive_cli_tool: env fallback via self re-exec (new #[cfg(test)] child_entry => one more test), env pitfalls, more constraint attrs. Ran 3x ok + smoke filter ok.
- indexmap_smallvec_arrayvec_collections: bit-set 0.11 + bitvec 1 added (only additions in Cargo.lock), positional editing, bitflags external bits. Ran 3x ok.
- itertools_adaptors_cookbook: sorted_by + std twins for all remaining brief items + grouping_map/coalesce/results. Ran 3x ok.
- tokio: std Mutex across .await demonstrated (try_lock proof, join! in one task), !Send probe, tokio::Mutex fix, logical async deadlock. 200 runs with 30s alarm, no hang. All 5 listed gaps are now closed.
- uuid_rand_ids_tokens: GUID byte order, slice/fields, serde modules, v7 range scans, Distribution impl, more rand API + sampling pitfalls. Ran 3x ok.
- url_base64_hex_percent_encoding: setters, Position redaction, file URLs, custom engine/buffers/streams, data-encoding Specification. Ran 3x ok.
- bytes_buf_buf_mut_framing: odd-width ints, own Buf impl, vectored/partial writes, from_owner, try_reclaim, panics (smoke.rs: takes PANIC_HOOK). Ran 3x ok.
- regex_text_processing: offsets/context pitfall, Replacer impl, captures_read, builder options, class algebra. Ran 3x ok.
- time_crate_dates_formatting: arithmetic traps, calendar helpers, epoch ms, Iso8601, parse_owned, serde modules (added serde-well-known feature). Ran 3x ok.
- criterion_proptest_insta_testing: flat_map/Index/Abort, ValueTree shrinking, real regression file in temp dir, insta filters (feature added), assert_cmd stdin/env/cwd, predicates. Ran 3x ok; bench --quick ran.
- tracing_spans_subscriber_layers: broken enter-across-await now RUN deterministically, spawn context loss, parents/follows_from, filter pitfalls, reload. Ran 3x ok.
- tempfile_walkdir_glob_ignore: 0600 persist pitfall + fix, TempPath/make_in, root filter_entry pitfall, escape, ignore types/parallel/parents pitfall. Ran 3x ok.
- reqwest_axum_http_roundtrip: middleware order, route_layer, nest/fallback, custom extractor + JsonRejection, tower oneshot (tower dep added), form/try_clone/chunk/without_url. Ran 3x ok.
- serde_formats_json_toml_yaml_bincode: u64-as-string, duplicate keys/recursion limit, serde_bytes (dep added), YAML multi-doc/merge, postcard COBS, CSV header pitfalls. Ran 3x ok.
- sqlx_sqlite_queries_transactions: derives/FromRow attrs, IN lists, LIKE escape, SQLITE_BUSY_SNAPSHOT upgrade + BEGIN IMMEDIATE. 40 runs ok.

- final pass: added url host allow-list (trailing-dot pitfall) and time parse_with_defaults/truncate_to_*; METHODS headers and README topic/crate columns synced.
  Verified: build of examples + benches, 0 warnings; all 18 examples exit 0 three times; cargo test --release -p cb-crate-tour = 20 passed; smoke binary 60/60.

## In progress
- nothing

## Still missing / not verified
- color-eyre, miette graphical ("fancy") renderer: not covered, reason in the 1111 header.
- sqlx query!/Postgres: described only (allowed by the brief).
- Existing "NOT COVERED" notes in chrono, serde attributes and time remain; those two chrono/serde files were not audited in this pass.
- Debug-profile runs and non-macOS platforms were not tried.
