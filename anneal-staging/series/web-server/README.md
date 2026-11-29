# Series one: From threads to a web server (staged, not integrated)

21 preparation parts (6 existing problems, 15 new) and a 10-step capstone, waiting for the owner's review. Nothing here
is in the anneal repository, and nothing existing is edited, renamed or removed.

| Path | What it is |
|---|---|
| `b7-web-server-from-scratch/` | new track `B7`: the 15 new preparation problems |
| `b8-web-server-capstone/` | new track `B8`: the 10 capstone steps |
| `series.toml` | the series: order, links, cookbook references, source of adapted code |
| `authoring/` | the generators and sources the two track folders are made from. **Do not copy into `content/`.** |

All times are estimates. Nobody has been timed. Preparation: about 24 hours. Capstone: about 13 hours.

New ids were checked against every id in `content/tracks`, `content/retired.txt` and the folders of the two other staged
batches in `anneal-staging/`. Track codes B7 and B8 are not used by `docs/CURRICULUM.md` (which uses B1 to B6).

## The parts

| # | Part | Id | Min | The one new idea |
|---|---|---|---|---|
| | **Hand work to workers** | | | |
| 1 | A bounded blocking queue | `c1-blocking-queue` (exists) | 60 | wait for a condition; wake waiters when work ends |
| 2 | A channel with disconnect | `c2-bounded-channel` (exists) | 75 | "the other side is gone" is a count reaching zero |
| 3 | A thread pool | `c2-thread-pool` (exists) | 90 | fixed workers; survive failing jobs; drain, then stop |
| 4 | Say no when you are full | `b7-turn-work-away` | 60 | refuse work when the waiting room is full |
| | **Read requests, answer them** | | | |
| 5 | Length-prefixed frames | `b4-length-prefixed-codec` (exists) | 45 | "need more"; consume only whole messages |
| 6 | Requests that arrive in pieces | `b7-requests-in-pieces` | 60 | text head, then a body of announced length; pipelining |
| 7 | Refuse bad and oversized requests | `b7-bad-and-oversized-requests` | 75 | limits that fire early; refuse ambiguity |
| 8 | A body that arrives in chunks | `b7-bodies-in-chunks` | 75 | bound every part the sender controls |
| 9 | Send a complete answer | `b7-send-a-complete-answer` | 60 | framing what you write, streamed too |
| 10 | Which route is this? | `b7-route-table` | 75 | pattern matching with three outcomes |
| 11 | Wrap every handler in the same steps | `b7-shared-steps` | 75 | chained closures with a panic boundary |
| 12 | Stay inside the folder | `b7-stay-inside-the-folder` | 60 | judge a name after decoding and after links |
| 13 | Send only what the client needs | `b7-only-what-the-client-needs` | 60 | precedence of 304 and ranges; edge numbers |
| | **Run it for real** | | | |
| 14 | An RAII span guard | `l1-raii-span-guard` (exists) | 45 | undo in `Drop`, on every exit path |
| 15 | Lock-free statistics counters | `c3-atomic-stats` (exists) | 45 | count from many threads |
| 16 | How long do requests take? | `b7-how-long-requests-take` | 90 | percentiles and a report in fixed memory |
| 17 | Talk to clients over the network | `b7-talk-over-a-connection` | 90 | a socket is a stream; close without losing the reply |
| 18 | Many requests on one connection | `b7-many-requests-one-connection` | 75 | one loop, many requests, when to stop |
| 19 | Clients that go quiet, or drip | `b7-clients-that-go-quiet` | 75 | deadlines checked on every turn (simulated clock) |
| 20 | Stop a server that is waiting | `b7-stop-a-listening-server` | 90 | unblock every thread, then join it |
| 21 | Take the luck out of a test | `b7-tests-without-luck` | 75 | the test controls timing and input |

What each part reuses, where it returns, real-project uses, planned revisits, required links (never more than two),
helpful links (with `reveals_method`) and cookbook references are in `series.toml`.

The B7 track page lists its problems in a different order (all medium ones, then all hard ones), because the loader
requires stage bands to rise. **The series order is the one in `series.toml`.**

### Planned revisits

Re-solve from a blank starter: part 1 after part 3; part 4 after part 9; part 3 before capstone step 6. The capstone
itself is the revisit for parts 6 to 21.

## Capstone

| Step | Id | Min | Prepared by parts |
|---|---|---|---|
| 1 Read one request | `b8-read-one-request` | 60 | 6, 7 |
| 2 Handle pieces and limits | `b8-pieces-and-limits` | 90 | 7, 8 |
| 3 Write responses | `b8-write-responses` | 60 | 9 |
| 4 Routes and shared steps | `b8-routes-and-shared-steps` | 75 | 10, 11 |
| 5 Serve one client | `b8-serve-one-client` | 90 | 17 |
| 6 Many clients, and say when full | `b8-many-clients-and-overload` | 75 | 4, 17 |
| 7 Keep connections open, with time limits | `b8-keep-connections-open` | 105 | 18, 19 |
| 8 Serve files | `b8-serve-files` | 75 | 12, 13 |
| 9 Report what is happening | `b8-report-what-is-happening` | 90 | 16, 14 |
| 10 Shut down cleanly (whole core) | `b8-shut-down-cleanly` | 75 | 20, 4 |

- The code is one cumulative `lib.rs`. The starter of step N is the reference of step N-1 plus `todo!()` signatures for
  step N, under a comment saying it is a stand-in and a spoiler. So **each starter from step 2 on shows the solutions of
  earlier steps and much of preparation parts 4, 6 to 13 and 16 to 20.** Preparation starters contain none of it.
- Public names only grow from step to step (`Config` gains fields; tests use `..Config::default()`), and the tests of
  earlier steps were written to stay true later. Step 10 runs all 172 tests of the ten steps (each step's visible tests
  are in a `stepNN` module of one file, hidden likewise).
- Steps 2 and 7 change the body of an earlier function (`parse_request`, `serve_connection`); step 2's starter therefore
  passes step 1's behaviour and fails only the new tests.

**Left out of the core**, compared with the Cookbook file: the access-log ring and `Server-Timing` header, the
handler-panic and byte counters, thread-per-connection mode, the test client and scenario script, the load generator and
the tokio server. The last three are named as optional at the end of step 10; none is written as a graded problem.

**Where the core differs from the Cookbook on purpose:** the ten Cookbook defects listed below are fixed in the
reference, and tests check most of those fixes (not the 2^40 case for the Cookbook's own table size, which the u64 tests
cover). The metrics report has no `# HELP` lines.

## Readiness: what the core capstone needs, and where it is taught

"Step N" in the right column means the capstone statement or a hint explains it directly, because it is a small fact or
call and not worth a part. "Given" means the starter contains it.

| Concept or std API | Needed in step | Taught by |
|---|---|---|
| **Threads and sharing** | | |
| `thread::spawn`, `JoinHandle::join`, draining a `Vec` of handles | 5, 6, 10 | 3, 20 |
| `thread::Builder` with a name | reference only | not needed to pass |
| `Arc`, `Mutex`, `Box<dyn Fn.. + Send + Sync>` | 4, 6 | 1, 3, 4, 11 |
| `sync_channel`, `try_send`, `TrySendError::Full`, dropping the sender ends `recv` | 6, 10 | 4 (idea first built by hand in 2) |
| one receiver shared as `Arc<Mutex<Receiver>>`; how long the guard lives | 6 | 4 |
| `catch_unwind`, `AssertUnwindSafe` | 4, 5, 6 | 3, 11 |
| `AtomicU64`, `fetch_add`, `fetch_max`, `fetch_update` | 4, 9 | 15, used again in 16 |
| `AtomicBool` stop flag | 10 | 20 |
| a gauge up and down (`AtomicI64`) through a guard with `Drop` | 9 | 14 (the guard), 4 (count before hand-over) |
| **Parsing** | | |
| byte search with `windows().position`, `from_utf8`, `split`, `split_once`, slice patterns | 1 | 6, 7 |
| `to_ascii_lowercase`, `eq_ignore_ascii_case`, `trim_matches`, digit checks before `parse` | 1, 2, 7 | 6, 7, 18 |
| incomplete, done with bytes used, or invalid, as an enum | 1, 2 | 5, 6 |
| limits on partial input; smuggling rules | 2 | 7 |
| chunked decoding: hex sizes, trailers, bounds | 2 | 8 |
| reporting `Expect: 100-continue` from the parser | 2 | step 2 (a flag; 7 shows the head-complete state it depends on) |
| the "once refused, always refused" invariant | 2 | 7, 8 |
| **Writing** | | |
| `io::Write`, `write!` into a `Vec`, `write_all`, `flush`, `io::Result` | 3 | 9 |
| chunked encoding, HEAD, bodyless statuses | 3 | 9 |
| `Box<dyn Iterator + Send>`; builder methods taking `self` | 3 | 9 (boxed iterator); signatures given |
| reason phrases | 3 | given (`reason`) |
| **Routing** | | |
| patterns, captures, 404 against 405, `Allow`, HEAD through GET | 4 | 10 |
| a chain of boxed closures with a borrowed `Next<'_>`; recursion over a slice | 4 | 11 |
| validating and generating request ids | 4 | step 4 |
| **Network** | | |
| `TcpListener::bind` on port 0, `local_addr`, `incoming`, `TcpStream` | 5 | 17 |
| `read` returning 0, partial reads, `ErrorKind::Interrupted` | 5 | 17, 18 |
| `shutdown(Shutdown::Write)`, draining before drop, why a reset loses data | 5, 6 | 17 |
| `set_read_timeout`, `WouldBlock` against `TimedOut`, zero duration is an error | 5, 7, 10 | 17 and 20 use it; 19 teaches both error kinds; step 7 hint |
| `set_write_timeout`, `set_nodelay` | reference only | not needed to pass |
| waking `accept` with `TcpStream::connect_timeout` | 10 | 20 |
| keep-alive rules, pipelining, max requests, sending `100 Continue` once | 7 | 18 |
| `Instant`, `Duration`, deadlines, `saturating_duration_since` | 7 | 1 (one deadline), 19 |
| HTTP/1.0 clients cannot read chunks | 5 | step 5 |
| **Files** | | |
| percent decoding, `to_digit` | 8 | 12 |
| `fs::canonicalize`, `Path::starts_with`, `join` | 8 | 12 |
| `fs::read`, `fs::metadata`, `modified`, `UNIX_EPOCH`, `Path::extension` | 8 | step 8 (statement and hint) |
| HTTP date from a `SystemTime` | 8 | given (`http_date`): calendar arithmetic, not a server concept |
| ETag, If-None-Match, If-Modified-Since, 304 | 8 | 13 |
| byte ranges, 206, 416, `checked_sub` | 8 | 13 |
| **Metrics** | | |
| log-scaled histogram with `leading_zeros`; nearest-rank quantiles | 9 | 16 |
| cumulative Prometheus buckets, `le` inclusive | 9 | 16 |
| counter and gauge lines, status classes, counting before writing | 9 | step 9 |
| **Testing** (the learner does not write capstone tests) | | |
| gate, scripted stream, waiting with a deadline | to read the tests, and for your own | 21; 18 and 19 use scripted streams |

## Differences from the mockup (`docs/mockups/series.html`)

1. **Two existing problems were missed.** `b4-length-prefixed-codec` teaches "need more bytes" directly and is now part
   5. `b4-http1-request-parser` already is a whole strict parser with limits and chunked bodies; the mockup listed that
   as unwritten. It is one hard problem, so the series builds it in three small parts (6 to 8) and offers it afterwards
   as an optional rebuild.
2. **Two "existing" parts teach less than their place suggested.** I read statements and tests:
   - `l3-cursor-over-str` practises a struct that borrows its input and returns `&'a str`, plus "move the position only
     on success". The server's `Request` owns its data. Now optional.
   - `l3-binary-frame-parser` practises zero-copy slicing with `Option` checks. It returns `None` both for a truncated
     and for a bad frame, which is exactly what the server must tell apart. Now optional.
   - `c1-blocking-queue`: condition loop, two condvars, close, one total timeout. Matches.
   - `c2-bounded-channel`: disconnect by counting handles. The server uses std's channel, not this one; it explains
     what `try_send` and a dropped sender mean.
   - `c2-thread-pool`: workers, panic isolation, results, drain on shutdown. Its queue is unbounded and never refuses,
     so overload needed part 4.
   - `c3-atomic-stats`: relaxed counters, `fetch_min`/`max`, saturating compare-exchange. No histogram, no gauges.
3. **No part taught chunked request bodies** (now 8) **or refusing when full** (now 4).
4. **Four planned parts held two ideas each** and are split: routes / shared steps (10, 11); files into safe paths /
   conditional and partial replies (12, 13); "talk over the network" / stopping a listener (17, 20); "slow and idle
   connections" into the request loop / time limits (18, 19).
5. **One gap only the readiness table showed:** the guard behind the gauges (14, existing).
6. 15 parts become 21. The "ready for the capstone" and "how ideas connect" boxes need regenerating from the tables
   above. "Handling incomplete input: learn part 5" is now parts 5, 6, 8.
7. The mockup's two caveats hold: carrying code between steps needs a new app feature, and the network tests have not run
   in the Docker runner (see below).

## Cross-check with `docs/rust-practice/BUILD_YOUR_OWN.md` (`cap-httpserver`)

I read the whole Cookbook file and wrote this list first, then compared. That document maps 24 preparation parts (5
existing, 19 unwritten, 5 of those marked *prep*) and 15 core plus 5 optional milestones. Here: 21 parts (6 existing, 15
new) and 10 core steps. Neither number was aimed for.

**Parts**

| Theirs | Here | Why they differ |
|---|---|---|
| `http-request` (= `b4-http1-request-parser`) as the preparation for parsing | 6, 7, 8; theirs is the optional rebuild | one 120-minute hard problem against small chunks |
| `length-codec`, `blocking-queue`, `thread-pool`, `atomic-counters` | 5, 1, 3, 15 | the same existing problems |
| `http-response-framing` | 9 | same subject |
| `router` | 10 | same |
| `fn-pipeline` + `panic-boundary` | 11 (and 3) | the owner asked for routes and middleware with panic isolation; the pool already practises a panic boundary |
| `mon-flight-recorder` | none | the access-log ring is not in this core |
| `log-linear-histogram` + `mon-metrics` | 16, then step 9 | the text report is small once the histogram exists |
| `base64` (for percent decoding), `sec-safe-path` | 12 | one-line decoding does not need a codec part |
| `datetime-parse` | `http_date` given | worth its own exercise elsewhere; it teaches nothing about servers |
| `http-cache` (needs their LRU first), `http-range` | 13 | the server needs validators, not a cache |
| `tcp-echo-framed`, `tcp-lingering-close` | 17 | the reason for a lingering close only shows on a real socket, in the same exercise |
| `raii-pool` | 14 (`l1-raii-span-guard`) | an existing problem already teaches the guard |
| `http-server` (a small server as preparation) | 4 (admission with threads only) | its network half would repeat capstone steps 5 and 6 |
| `barrier-latch`, `bench-harness`, `tokio-tcp-server` | none | only their optional milestones need them |
| `blocking-queue` for the gate | 1 and 21 | |
| no counterpart | 2, 7, 8, 18, 19, 20, 21 | 2 explains disconnect before std's channel; 7 and 8 come from splitting their parser; 18 to 20 split the connection and shutdown work; 21 is the testing part the owner listed |

**Milestones**

| Their core | Step here | Their minutes |
|---|---|---|
| m1, m2, m3 (line and headers; framing; chunked) | 1, 2 (cut as the owner listed them: one request; then pieces and limits, chunked included) | 180 |
| m4 serialiser | 3 | 60 |
| m5 router, m6 middleware | 4 | 120 |
| m7 histogram, m8 registry and middleware | 9 (timing is recorded by the server, not by a middleware) | 105 |
| m9 files, m10 validators, m11 ranges | 8 (parts 12 and 13 already teach the two halves) | 150 |
| m12 one connection with keep-alive | 5, 7 | 90 |
| m13 timeouts | 7 | 60 |
| m14 pool and shedding | 6 | 90 |
| m15 shutdown | 10 | 60 |
| optional m16 to m20 | "optional afterwards", not written | |

Their core totals 915 minutes against 795 here. **Their finer cut is a fair alternative for step 8** (three ideas) **and
step 7** (two); if the owner finds either too big, split there first. I kept the ten steps the owner listed.

**Their "suspected bugs (all unverified)"**: I reproduced those marked in the next section. Not tried here: duplicate
`Host` accepted, `Transfer-Encoding` on HTTP/1.0, control bytes in values, the quadratic rescan, CR/LF in response
header values, the check-to-use window, the report reading buckets and count separately, and the wall-clock assertion.
One note for that document: its "Runner lacks: loopback sockets unverified" is still unverified in a container; see
below.

## Cookbook defects (`examples/capstones/mini_http_server_thread_pool.rs`), reproduced

Harness: `authoring/repro/` builds the unchanged file (tokio section and `main` cut out) plus a new `main`. Run on macOS,
2026-11-26. Line numbers are those of the file read that day. The file was not changed.

| # | Defect | Reproduction and output |
|---|---|---|
| 1 | A request line of exactly 2048 bytes is 414 when a read ends between its CR and LF (206-212). | whole: `Done`; prefix ending in CR: `Bad(UriTooLong)` |
| 2 | The 40-byte chunk-line cap applies only while CRLF is missing (339-344). | 100-byte extension: accepted whole, 400 when cut |
| 3 | Trailers are unbounded (354-364). | 4 MB of trailers with a 64 KB body limit: still `Incomplete` |
| 4 | Only the first `Transfer-Encoding` is read (288). | `chunked` then `gzip`: accepted |
| 5 | `pct_decode` accepts a sign (395-396). | `a%+5` decodes to `a\u{5}` |
| 6 | `le` buckets omit values equal to the bound (122-127). | after `record(100)`: `le="100"` is 0 |
| 7 | Above 2^40 a quantile is below the value (68; the comment states the range). | p50 of [2^50, u64::MAX] is 2^40 - 1 |
| 8 | `Range` is honoured on HEAD (932); RFC 9110 14.2 defines range handling for GET only. | HEAD with Range: 206 |
| 9 | A streamed body goes out chunked to an HTTP/1.0 client (489-505). | response to `GET /stream/2 HTTP/1.0` has `Transfer-Encoding: chunked` |
| 10 | **`request_timeout` is only checked after a silent read (1405-1423).** A byte every 10 ms never gets 408, **and `shutdown` does not return.** | 4 s with a 300 ms timeout: no response bytes; `shutdown()` called at 0.5 s had not returned |
| 11 | `reject_503` reads once without waiting (1300-1311): a request sent after it closes draws a reset. | 20 of 20 late senders got `ConnectionReset` (the 503 bytes did arrive first on macOS) |

By reading only, not run: `lingering_close` (1326-1337) limits bytes but not total time, so a trickling peer can hold it
for a very long time. In `examples/web/http_caching_conditional.rs`, `parse_range` computes `total - 1` for a suffix
range and would underflow for an empty body (the program never calls it with one), and `bytes=500-x` past the end gives
416 although it is malformed.

My own step 6 has a limit of the same family as defect 11: its refusal path drains for a bounded time, so bytes sent
long after the refusal can still draw a reset. The statement says so, and the tests send late bytes at once.

## What the runner supports (read from `crates/runner`, `docker/`; no container was run)

| Need | Finding |
|---|---|
| Loopback sockets | Runs use `--network none`. Docker's documentation says: "Within the container, only the loopback device is created." (https://docs.docker.com/engine/network/drivers/none/). So `127.0.0.1:0` should work. **Not tried in the sandbox.** |
| Temporary files and symlinks | Root is read-only; `/tmp` is a tmpfs (`rw,exec`, 512 MB, counted within memory). `std::env::temp_dir()` is `/tmp` as long as `TMPDIR` is unset (the image sets none). `/work` and `/target` are mounted. |
| Threads | `--pids-limit 256` counts threads, cargo's included. Tests that leave servers running (capstone steps 5 to 9) accumulate a few dozen threads per test binary; **the peak was not measured.** |
| CPU and memory | 2 CPUs, 1 GB, no swap. libtest chooses its thread count from the CPUs it sees; I imitated 2 with `RUST_TEST_THREADS=2` on a 12-core host. |
| Time | compile 90 s per cargo step; **15 s for the whole test run, both suites**. Slowest reference run here: see "Verification". |
| Clippy | On in the app's runs; `anneal verify` turns it off. Both were run. |
| Dependencies | None of the new problems uses a crate. `b7-how-long-requests-take` uses `[perf] count_allocs = true`. |
| Several files, or code carried between problems | Not supported: one `lib.rs` per problem. |

If loopback failed in the sandbox, parts 17 and 20 and capstone steps 5 to 7, 9 and 10 could not run there. Parts 18,
19 and 21 already use in-memory streams. The app change would be to run those problems with a network namespace that has
loopback (which `--network none` is documented to give), not to rewrite them: their subject is sockets.

## Integration

1. `cp -R b7-web-server-from-scratch b8-web-server-capstone <anneal>/content/tracks/`. No existing content changes;
   nothing goes in `retired.txt`.
2. `cargo run -q -p anneal-cli -- validate`, then `verify B7` and `verify B8`.
3. **Run in Docker before trusting the networked ones:** `anneal run <id> --solution --submit --docker` for parts 17 and
   20 and capstone steps 6, 7, 9 and 10, several times each. Watch the 15 s limit and the thread limit.
4. Section B is not wired into the web app (same gap the first staged batch found): `Section` in `web/src/api.ts`,
   `SECTION_NAMES` and `NAV_SECTIONS` in `web/src/curriculum.ts`, `PLANNED` entries for B7 and B8, and the `rust` area
   in `crates/api/src/progress.rs`. Check again, the web app was changing.
5. The series page needs: a loader and API for `series.toml` (nothing reads it, and `ProblemFile` rejects unknown
   fields, so it is a separate file); a check that every id and cookbook page in it exists; helpful links closed by
   default, with a warning on those with `reveals_method`; per-series progress. This is a UI change: update the mockup
   and get it approved first.
6. **Carrying the learner's code between capstone steps is a new feature.** Until then each starter has the reference
   stand-in. When it is built: start step N from the learner's solved step N-1 plus the new stubs, keep the stand-in as a
   choice, never overwrite a saved draft, and store it additively (the progress-safety rules).
7. Spoilers in the app: `teaches`, tags and the follow-up are shown before solving today (RUST_PRACTICE W1). The new
   statements do not name their technique; those fields do.
8. B7 and B8 count toward section readiness once listed. Decide whether the capstone should.

## Verification (2026-11-26, host runner, rustc 1.98.1, 12-core macOS)

On a copy of `content/` with the two staged folders added, using an `anneal` CLI built from a clean export of the
repository's `HEAD` (the working tree had another session's uncommitted changes to `crates/`, which were not used).

| Check | Result |
|---|---|
| `validate` | 49 tracks, 1250 problems, 0 issues |
| `verify B7` | 15 verified, 0 failed |
| `verify B8` | 10 verified, 0 failed |
| References, Submit with clippy on | 25 of 25 pass; no warning in a reference or its tests |
| Starters | 25 of 25 compile and fail Submit |
| Wrong solutions | 141 of 141 rejected (91 preparation, 50 capstone), none by the compiler |
| Repeat runs | 13 threaded, network or file-system references, 20 runs each (half with 2 test threads): 260 of 260 pass |
| Slowest reference run seen | 5.2 s total (step 10, 172 tests), including cargo; the sandbox limit for the tests alone is 15 s |

Tests: B7 has 83 visible and 179 hidden. The capstone steps have 172 distinct tests (56 visible, 116 hidden); step 10
repeats those of steps 1 to 9.

- `verify` and the repeat runs use the host. The repeat runs had clippy off. Code did not change after the clippy,
  wrong-solution and repeat runs (afterwards: wording in one statement and one hint, the sidecar and this file); the two
  `verify` runs came last.
- The wrong-solution run recorded which tests failed for each. Two are caught only because the run hits the 15 s limit
  (`b7-stop-a-listening-server/flag_without_a_wake_up`, `b8-shut-down-cleanly/never_wakes_accept`), and a third also
  times out (`b7-turn-work-away/offer_waits_for_room`): each is a server or caller that hangs.
- Some rejections rest on one test. Three rest on a race: `load_then_store` and `counted_after_the_hand_over` (a
  concurrent test must hit the window; both were rejected in every run that included them; their hit rate was not measured) and
  `counts_after_writing` (the wrong solution widens its own window with a 3 ms sleep).
- Two preparation starters pass one hidden or visible test each, the one that expects a panic.
- Capstone starters pass earlier behaviour by design: step 2 4 of 20, step 6 5 of 14, step 7 6 of 20, step 10 159 of 172
  (all 13 shutdown tests fail).

**Timing in the tests.** No test sleeps to make a correct solution pass, with two kinds of exception to know about.
(a) Tests that something has *not* happened yet (a second consumer still blocked, `stop` not returned while a line is
held) wait 100 to 150 ms: a correct solution can never fail them, a wrong one could slip past on a very loaded machine.
(b) Real-socket tests of timeouts and shutdown depend on real time with wide margins: they send pieces after a pause of
at most 650 ms against limits of 200 ms to 5 s, bound a dripping client at about 1 to 3 s against a 300 to 400 ms
timeout, and check that a short sleep shows up in a duration histogram. Three more are generous upper bounds: 20 trivial
handlers each finish within 100 ms (step 9), a waiting client is served within 3 s of a 250 ms idle timeout (step 7),
and part 21's wait for a 50 ms arrival returns within 4 s. Part 19 uses a simulated clock and has none of this.

**Not verified:** anything in Docker (loopback, tmpfs, symlinks, the thread and time limits, 2 real CPUs); Linux
behaviour of the reset-on-close tests (they were shown to catch the wrong solutions on macOS only); peak thread counts;
the web app, rust-analyzer and the series page; the time estimates; behaviour under heavy load. Cookbook pages marked
"chosen by title" or "by summary" in `series.toml` were not read. The Rust Book and RFC links in the Cookbook file were
not checked; the one outside link cited here (Docker's none driver) was fetched.

## Where the code came from

Each `[[part]]` and `[[capstone]]` in `series.toml` with adapted code has `adapted_from`. The capstone reference follows
the shape of the Cookbook server section by section; its rules, public names and fixes differ, so no reference is
labelled "exact". `http_date` is copied from it. Everything else without `adapted_from` was written for this batch.

## Rebuilding

```sh
cd authoring
python3 build_prep.py <content>/tracks
python3 build_capstone.py <content>/tracks
```

`server.rs.tmpl` holds the whole capstone with `//@region` / `//@from N` / `//@stub N` markers (`render.py`).
Wrong solutions are text replacements on the reference (`prep_meta.py`, `capstone_steps.py`); a build fails if the text
to replace is gone.
