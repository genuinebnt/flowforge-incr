# DB production recipes: CDC, schema change, simulation testing, codegen

- Agent ID: `aa05081490d2d9bd3` (type `general-purpose`, spawn depth 1)
- Ran 2026-11-26T02:46:41 to 2026-11-26T03:08:55 UTC. Cut off by the 5-hour usage limit. It never sent a final report.
- Full transcript: `/Users/genuinebasilnt/.claude/projects/-Users-genuinebasilnt-projects-flowforge/46de2e77-65d5-447d-a9c3-c8a64f095d49/subagents/agent-aa05081490d2d9bd3.jsonl`

## Verified state after reboot (2026-11-26)

- `examples/microservices/transactional_outbox_inbox_sqlite.rs`: runs ok
- `examples/database/cdc_logical_replication_log.rs`: runs ok
- `examples/database/online_schema_change.rs`: runs ok
- `examples/distributed/deterministic_simulation_testing.rs`: FAILS exit 101:  thread 'main' (108187) panicked at examples/distributed/deterministic_simulation_testing.rs:1077:9: seed 589: cluster did not recover and converge after healing note: run with `RUST_BACKTRACE=1` environment variable to display a backtrace 

"runs ok" means the binary exited 0 once. It does NOT mean the brief is complete.

## How to continue

1. Read the original brief below. It is the definition of done.
2. Compare each deliverable in it against the files on disk. Do not rewrite files that already satisfy it.
3. Fix the failures listed above first. A failing assertion may be a real bug: do not weaken it just to pass.
4. Write whatever is still missing, then run `./check.sh <name-prefix>` and report results truthfully.

### Names in the brief with no matching example file (automatic guess: may include function or crate names)

`buffer_management_vmcache_swizzling`, `hybrid_logical_clock_snapshots_percolator`, `query_compilation_data_centric_codegen`

## Original brief and any follow-up messages (verbatim)

````text
First read /private/tmp/claude-501/-Users-genuinebasilnt-projects-flowforge/46de2e77-65d5-447d-a9c3-c8a64f095d49/scratchpad/BRIEF.md and follow it exactly. Also read examples/database/aries_recovery.rs, examples/distributed/saga_orchestrator.rs, examples/capstones/mini_kv_store.rs and the Cargo.toml dev/regular deps (rusqlite is available) for style. Topic: PRODUCTION database engineering patterns the cookbook has not covered.

YOUR FILES (RECIPE numbers 850-856; 500-1100 lines each):
1. examples/microservices/transactional_outbox_inbox_sqlite.rs (850, intermediate): the transactional OUTBOX + INBOX pattern on SQLite via rusqlite (in-memory or a temp file): a service writes business state and an outbox row in ONE transaction; a relay polls/claims rows (SELECT ... FOR-UPDATE-like claim via UPDATE ... WHERE claimed_by IS NULL ... RETURNING or a lease column with expiry), publishes to a simulated broker with at-least-once semantics (duplicates, reordering, lost acks, broker outage), and a consumer uses an INBOX table with unique message ids for idempotent processing; also ordering per aggregate key with a sequence number, retry with backoff and a dead-letter table, polling vs a change-tail approach, and cleanup. Crash injection at EVERY step boundary (before commit, after commit before publish, after publish before mark-sent, after consume before inbox commit) over 3000 random schedules with multiple relay instances: assert no business effect is lost, every effect is applied exactly once in the consumer's state despite at-least-once delivery, per-key order is preserved, and the outbox drains to empty. Also a short comparison section with the 'listen to yourself' and CDC variants described.
2. examples/database/cdc_logical_replication_log.rs (851, advanced): change data capture and logical replication: a primary table engine with a WAL of row-level changes (insert/update/delete with before/after images, LSNs, transaction boundaries), a logical decoding step that emits changes in commit order (reassembling interleaved transactions, dropping aborted ones), a replication slot with confirmed-flush LSN and retention, snapshot + stream bootstrap of a new replica without gaps or duplicates (the consistent-snapshot-then-catch-up algorithm: snapshot LSN, buffered changes, dedupe by LSN), schema change messages mid-stream, a downstream sink that applies changes idempotently (upsert by key + LSN fence), and the Debezium-style event envelope (before, after, op, source, ts). Verify with 2000 random workloads including crashes of the consumer and restarts from the slot's confirmed position: the replica's final state equals the primary's, no change is applied twice out of order, and bootstrap during concurrent writes is gap-free.
3. examples/database/online_schema_change.rs (852, advanced): online schema migration without locking: the expand/contract (parallel change) pattern, gh-ost/pt-osc style shadow-table copy: create shadow table, copy rows in chunks while capturing concurrent writes from a change log, apply the log idempotently, verify checksums chunk-by-chunk, cut over by an atomic rename with a short lock, throttling by replication lag; plus add-column default backfill in batches, dual writes/dual reads and a versioned-schema reader that tolerates old and new row shapes. Verify with 1500 random workloads (concurrent inserts/updates/deletes during the copy, failures and resumes mid-copy): the final table equals the oracle (original table with the transformation applied to the final state), no write lost, and the cut-over never exposes a mixed state; print the lock-held duration in simulated steps vs a naive blocking ALTER.
4. examples/distributed/deterministic_simulation_testing.rs (853, advanced): FoundationDB/TigerBeetle-style deterministic simulation testing: run a small replicated key-value service (leader with log replication, 3 nodes) entirely inside ONE thread with a simulated clock, a simulated network (delay, drop, duplicate, reorder, partition) and a simulated disk (torn writes, fsync failures, lost unsynced data on crash), all driven by a single seeded RNG, so a failing seed replays exactly; a fault-injection scheduler ('buggify'), a linearizability checker over the recorded history (reuse ideas from examples/distributed/linearizability_checker.rs but stay standalone), invariants (no committed entry lost, log matching), and an INJECTED real bug (e.g. acknowledging before fsync, or a stale-leader read) which the simulator must find within N seeds, print the minimal failing seed, and the shrinker reduces the event schedule; assert the same seed gives byte-identical traces twice, the correct system passes 2000 seeds, and the buggy variants are caught.
5. examples/database/query_compilation_data_centric_codegen.rs (854, advanced): query compilation: HyPer-style data-centric code generation (produce/consume operator model, pipelines fused into tight loops with no materialisation between operators), compared with the Volcano interpreter and vectorised execution on the same plans; since JIT is not available, generate (a) a closure-compiled pipeline (operators composed into one Rust closure tree 'closure compilation'), (b) a register-bytecode program for a small expression/pipeline VM, and (c) emit the text of the Rust code that a compiler would generate (printed and structurally checked, not compiled); include expression compilation with constant folding, predicate short-circuit ordering by selectivity, and null handling. Verify all engines return identical results on 500 random queries (filter-project-aggregate, hash join pipelines) and print rows/second and the number of virtual calls per tuple for each model (timings printed only).
6. examples/database/buffer_management_vmcache_swizzling.rs (855, advanced): modern buffer management as in LeanStore/Umbra/vmcache: POINTER SWIZZLING (page ids vs in-memory pointers/indices in B-tree nodes, swizzled/unswizzled states, the restriction that a page has one parent), the cooling stage / second-chance FIFO for eviction approximating LRU without a global lock, optimistic latches with version counters, and the vmcache idea (virtual memory-assisted buffer manager with a page-state array of atomics: evicted/locked/marked/unlocked-with-version) simulated with arrays; compare the hash-table page-table lookup cost against swizzled access in a B-tree-like structure on a simulated out-of-memory workload (count lookups, misses, evictions); verify 8-thread stress with no lost updates, no page evicted while pinned/locked, and content integrity checks (per-page checksums) over 5 runs.
7. examples/database/hybrid_logical_clock_snapshots_percolator.rs (856, advanced): Percolator (Google's incremental processing) and Calvin transactions as alternatives to 2PC: PERCOLATOR: a table with data/lock/write columns, snapshot isolation via start_ts/commit_ts from a timestamp oracle, primary lock + secondary locks, two-phase client-driven commit, and crash recovery by rolling back or forward stale locks based on the primary's state; CALVIN: deterministic ordered transaction batches (sequencer) with a deterministic lock manager so replicas execute the same order without a commit protocol. Verify with 2000 random schedules including client crashes at every point of the Percolator protocol: snapshot reads see consistent states, bank-transfer total balance conserved, no stranded locks after recovery, Calvin replicas produce identical state; print abort/conflict rates. Cite (confirm URLs): Peng-Dabek 'Large-scale Incremental Processing Using Distributed Transactions and Notifications', Thomson et al. 'Calvin', Leis et al. 'LeanStore', Neumann-Freitag 'Umbra', Neumann 'Efficiently Compiling Efficient Query Plans for Modern Hardware', Debezium docs, gh-ost docs, FoundationDB testing paper/talk (cite by title if no URL confirmed).
````

## Its own notes (last 8)

> Now file 1.

> Remove the debug eprintln and finish.


## Last 10 tool calls with results

**Bash**
````text
{"command": "python3 - <<'E'\np='examples/distributed/deterministic_simulation_testing.rs'\ns=open(p).read()\na=s.index('        if std::env::var(\"DBG\")'); b=s.index('        probe_ok && up && same')\ns=s[:a]+s[b:]\nold='''                    Res::NotLeader(h) => {\n                        c.attempt += 1;\n                        if c.attempt >= 6 {\n                            c.gave_up = true;\n                            c.done = true;\n                            return;\n                        }\n                        self.client_send(op, h);\n                    }'''\nnew='''                    Res::NotLeader(_) => {\n                        // back off a little (a hint can be stale, and hammering a follower burns the retry budget)\n                        c.attempt += 1;\n                        if c.attempt >= 14 {\n                            c.gave_up = true;\n             …[clipped]
--- result ---
803:                if c.attempt >= 14 {
819:                        if c.attempt >= 14 {
    Blocking waiting for file lock on build directory
    Finished `release` profile [optimized] target(s) in 28.59s
     Running `/tmp/cb_target_shared/release/examples/deterministic_simulation_testing`
determinism: seed 77 replayed identically (1537 trace lines, hash 4885a4b4cdca8969); 23 ops completed, 9 indeterminate, 29 entries committed

thread 'main' (73834264) panicked at examples/distributed/deterministic_simulation_testing.rs:1067:9:
seed 21: cluster did not recover and converge after healing
note: run with `RUST_BACKTRACE=1` environment variable to display a backtrace
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook && python3 - <<'E'\np='examples/distributed/deterministic_simulation_testing.rs'\ns=open(p).read()\na=s.index('        if std::env::var(\"DBG\")'); b=s.index('        probe_ok && up && same')\ns=s[:a]+s[b:]\nold='''                    Res::NotLeader(h) => {\n                        c.attempt += 1;\n                        if c.attempt >= 6 {\n                            c.gave_up = true;\n                            c.done = true;\n                            return;\n                        }\n                        self.client_send(op, h);\n                    }'''\nnew='''                    Res::NotLeader(_) => {\n                        // back off a little (a hint can be stale, and hammering a follower burns the retry budget)\n                        c.attempt += 1;\n                        if c.attempt >= 14 {\n    …[clipped]
--- result ---
803:                if c.attempt >= 14 {
819:                        if c.attempt >= 14 {
    Blocking waiting for file lock on build directory
    Finished `release` profile [optimized] target(s) in 28.59s
     Running `/tmp/cb_target_shared/release/examples/deterministic_simulation_testing`
determinism: seed 77 replayed identically (1537 trace lines, hash 4885a4b4cdca8969); 23 ops completed, 9 indeterminate, 29 entries committed

thread 'main' (73834264) panicked at examples/distributed/deterministic_simulation_testing.rs:1067:9:
seed 21: cluster did not recover and converge after healing
note: run with `RUST_BACKTRACE=1` environment variable to display a backtrace
````

**Bash**
````text
{"command": "python3 - <<'E'\np='examples/distributed/deterministic_simulation_testing.rs'\ns=open(p).read()\ns=s.replace('''        probe_ok && up && same\n''','''        if std::env::var(\"DBG\").is_ok() && !(probe_ok && up && same) { eprintln!(\"probe_ok={probe_ok} up={up} same={same} commits={:?} terms={:?} roles={:?} loglens={:?} hist={:?} cl={:?} kv={:?} disklen={:?} votes={:?}\", self.nodes.iter().map(|n|n.commit).collect::<Vec<_>>(), self.nodes.iter().map(|n|n.term).collect::<Vec<_>>(), self.nodes.iter().map(|n|n.role).collect::<Vec<_>>(), self.nodes.iter().map(|n|n.log.len()).collect::<Vec<_>>(), self.history.get(&9999), self.clients.get(&9999).map(|c|(c.attempt,c.done,c.gave_up)), self.nodes.iter().map(|n|n.kv.clone()).collect::<Vec<_>>(), self.nodes.iter().map(|n|n.disk.log.len()).collect::<Vec<_>>(), self.nodes.iter().map(|n|n.voted).collect::<Vec<_>>()); }\n        probe_ok  …[clipped]
--- result ---
probe_ok=false up=true same=true commits=[43, 43, 43] terms=[4, 4, 4] roles=[Follower, Follower, Leader] loglens=[43, 43, 43] hist=Some(HOp { key: 0, put: Some(9999), invoke: 750, ret: None, got: None }) cl=Some((14, true, true)) kv=[{0: 31, 1: 12, 2: 8}, {0: 31, 1: 12, 2: 8}, {0: 31, 1: 12, 2: 8}] disklen=[43, 43, 43] votes=[Some(2), None, Some(2)]
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook && python3 - <<'E'\np='examples/distributed/deterministic_simulation_testing.rs'\ns=open(p).read()\ns=s.replace('''        probe_ok && up && same\n''','''        if std::env::var(\"DBG\").is_ok() && !(probe_ok && up && same) { eprintln!(\"probe_ok={probe_ok} up={up} same={same} commits={:?} terms={:?} roles={:?} loglens={:?} hist={:?} cl={:?} kv={:?} disklen={:?} votes={:?}\", self.nodes.iter().map(|n|n.commit).collect::<Vec<_>>(), self.nodes.iter().map(|n|n.term).collect::<Vec<_>>(), self.nodes.iter().map(|n|n.role).collect::<Vec<_>>(), self.nodes.iter().map(|n|n.log.len()).collect::<Vec<_>>(), self.history.get(&9999), self.clients.get(&9999).map(|c|(c.attempt,c.done,c.gave_up)), self.nodes.iter().map(|n|n.kv.clone()).collect::<Vec<_>>(), self.nodes.iter().map(|n|n.disk.log.len()).collect::<Vec<_>>(), self.nodes.iter().ma …[clipped]
--- result ---
probe_ok=false up=true same=true commits=[43, 43, 43] terms=[4, 4, 4] roles=[Follower, Follower, Leader] loglens=[43, 43, 43] hist=Some(HOp { key: 0, put: Some(9999), invoke: 750, ret: None, got: None }) cl=Some((14, true, true)) kv=[{0: 31, 1: 12, 2: 8}, {0: 31, 1: 12, 2: 8}, {0: 31, 1: 12, 2: 8}] disklen=[43, 43, 43] votes=[Some(2), None, Some(2)]
````

**Bash**
````text
{"command": "python3 - <<'E'\np='examples/distributed/deterministic_simulation_testing.rs'\ns=open(p).read()\na=s.index('        if std::env::var(\"DBG\")'); b=s.index('        probe_ok && up && same')\ns=s[:a]+s[b:]\ns=s.replace(\"struct Client {\\n    attempt: u32,\",\"struct Client {\\n    hint: usize,\\n    attempt: u32,\")\ns=s.replace(\"Client { attempt: 0, done: false, gave_up: false }\",\"Client { hint: NONE, attempt: 0, done: false, gave_up: false }\")\ns=s.replace(\"        let to = if target == NONE { self.rng.below(N as u64) as usize } else { target };\",\n\"\"\"        let hint = self.clients[&op].hint;\n        let to = if target != NONE {\n            target\n        } else if hint != NONE && self.rng.pm(800) {\n            hint // follow the last leader hint most of the time, probe a random node otherwise\n        } else {\n            self.rng.below(N as u64) as usize\n  …[clipped]
--- result ---
    Blocking waiting for file lock on build directory
    Finished `release` profile [optimized] target(s) in 30.36s
     Running `/tmp/cb_target_shared/release/examples/deterministic_simulation_testing`
determinism: seed 77 replayed identically (1369 trace lines, hash eb46df171a6b79b5); 19 ops completed, 13 indeterminate, 22 entries committed

thread 'main' (74256773) panicked at examples/distributed/deterministic_simulation_testing.rs:1076:9:
seed 589: cluster did not recover and converge after healing
note: run with `RUST_BACKTRACE=1` environment variable to display a backtrace
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook && python3 - <<'E'\np='examples/distributed/deterministic_simulation_testing.rs'\ns=open(p).read()\na=s.index('        if std::env::var(\"DBG\")'); b=s.index('        probe_ok && up && same')\ns=s[:a]+s[b:]\ns=s.replace(\"struct Client {\\n    attempt: u32,\",\"struct Client {\\n    hint: usize,\\n    attempt: u32,\")\ns=s.replace(\"Client { attempt: 0, done: false, gave_up: false }\",\"Client { hint: NONE, attempt: 0, done: false, gave_up: false }\")\ns=s.replace(\"        let to = if target == NONE { self.rng.below(N as u64) as usize } else { target };\",\n\"\"\"        let hint = self.clients[&op].hint;\n        let to = if target != NONE {\n            target\n        } else if hint != NONE && self.rng.pm(800) {\n            hint // follow the last leader hint most of the time, probe a random node otherwise\n        }  …[clipped]
--- result ---
    Blocking waiting for file lock on build directory
    Finished `release` profile [optimized] target(s) in 30.36s
     Running `/tmp/cb_target_shared/release/examples/deterministic_simulation_testing`
determinism: seed 77 replayed identically (1369 trace lines, hash eb46df171a6b79b5); 19 ops completed, 13 indeterminate, 22 entries committed

thread 'main' (74256773) panicked at examples/distributed/deterministic_simulation_testing.rs:1076:9:
seed 589: cluster did not recover and converge after healing
note: run with `RUST_BACKTRACE=1` environment variable to display a backtrace
````

**Bash**
````text
{"command": "python3 - <<'E'\np='examples/distributed/deterministic_simulation_testing.rs'\ns=open(p).read()\ns=s.replace('''        probe_ok && up && same\n''','''        if std::env::var(\"DBG\").is_ok() && !(probe_ok && up && same) { eprintln!(\"probe_ok={probe_ok} up={up} same={same} commits={:?} terms={:?} roles={:?} loglens={:?} hist={:?} cl={:?} hints={:?} now={}\", self.nodes.iter().map(|n|n.commit).collect::<Vec<_>>(), self.nodes.iter().map(|n|n.term).collect::<Vec<_>>(), self.nodes.iter().map(|n|n.role).collect::<Vec<_>>(), self.nodes.iter().map(|n|n.log.len()).collect::<Vec<_>>(), self.history.get(&9999), self.clients.get(&9999).map(|c|(c.attempt,c.done,c.gave_up,c.hint)), self.nodes.iter().map(|n|n.leader_hint).collect::<Vec<_>>(), self.now); }\n        probe_ok && up && same\n''')\nopen(p,'w').write(s)\nE\nCARGO_TARGET_DIR=/tmp/cb_target_shared DBG=1 cargo run --release --ex …[clipped]
--- result ---
probe_ok=false up=true same=true commits=[34, 34, 34] terms=[6, 6, 6] roles=[Follower, Follower, Leader] loglens=[34, 34, 34] hist=Some(HOp { key: 0, put: Some(9999), invoke: 750, ret: None, got: None }) cl=Some((14, true, true, 0)) hints=[2, 2, 2] now=1400
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook && python3 - <<'E'\np='examples/distributed/deterministic_simulation_testing.rs'\ns=open(p).read()\ns=s.replace('''        probe_ok && up && same\n''','''        if std::env::var(\"DBG\").is_ok() && !(probe_ok && up && same) { eprintln!(\"probe_ok={probe_ok} up={up} same={same} commits={:?} terms={:?} roles={:?} loglens={:?} hist={:?} cl={:?} hints={:?} now={}\", self.nodes.iter().map(|n|n.commit).collect::<Vec<_>>(), self.nodes.iter().map(|n|n.term).collect::<Vec<_>>(), self.nodes.iter().map(|n|n.role).collect::<Vec<_>>(), self.nodes.iter().map(|n|n.log.len()).collect::<Vec<_>>(), self.history.get(&9999), self.clients.get(&9999).map(|c|(c.attempt,c.done,c.gave_up,c.hint)), self.nodes.iter().map(|n|n.leader_hint).collect::<Vec<_>>(), self.now); }\n        probe_ok && up && same\n''')\nopen(p,'w').write(s)\nE\nCARGO_TARGET_ …[clipped]
--- result ---
probe_ok=false up=true same=true commits=[34, 34, 34] terms=[6, 6, 6] roles=[Follower, Follower, Leader] loglens=[34, 34, 34] hist=Some(HOp { key: 0, put: Some(9999), invoke: 750, ret: None, got: None }) cl=Some((14, true, true, 0)) hints=[2, 2, 2] now=1400
````

**Bash**
````text
{"command": "python3 - <<'E'\np='examples/distributed/deterministic_simulation_testing.rs'\ns=open(p).read()\na=s.index('        if std::env::var(\"DBG\")'); b=s.index('        probe_ok && up && same')\ns=s[:a]+s[b:]\ns=s.replace('''        if nd.role != Role::Follower {\n            nd.pending.clear();\n        }''','''        if nd.role != Role::Follower {\n            nd.pending.clear();\n            nd.leader_hint = NONE; // a deposed leader must not keep pointing clients at itself\n        }''')\nopen(p,'w').write(s)\nE\nCARGO_TARGET_DIR=/tmp/cb_target_shared cargo run --release --example deterministic_simulation_testing 2>&1 | grep -v Compiling | tail -12", "timeout": 600000}
--- result ---
    Blocking waiting for file lock on build directory
    Finished `release` profile [optimized] target(s) in 13.34s
     Running `/tmp/cb_target_shared/release/examples/deterministic_simulation_testing`
determinism: seed 77 replayed identically (1433 trace lines, hash 4ffd67f2eba3af2c); 21 ops completed, 11 indeterminate, 24 entries committed

thread 'main' (74280490) panicked at examples/distributed/deterministic_simulation_testing.rs:1077:9:
seed 589: cluster did not recover and converge after healing
note: run with `RUST_BACKTRACE=1` environment variable to display a backtrace
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook && python3 - <<'E'\np='examples/distributed/deterministic_simulation_testing.rs'\ns=open(p).read()\na=s.index('        if std::env::var(\"DBG\")'); b=s.index('        probe_ok && up && same')\ns=s[:a]+s[b:]\ns=s.replace('''        if nd.role != Role::Follower {\n            nd.pending.clear();\n        }''','''        if nd.role != Role::Follower {\n            nd.pending.clear();\n            nd.leader_hint = NONE; // a deposed leader must not keep pointing clients at itself\n        }''')\nopen(p,'w').write(s)\nE\nCARGO_TARGET_DIR=/tmp/cb_target_shared cargo run --release --example deterministic_simulation_testing 2>&1 | grep -v Compiling | tail -12", "timeout": 600000}
--- result ---
    Blocking waiting for file lock on build directory
    Finished `release` profile [optimized] target(s) in 13.34s
     Running `/tmp/cb_target_shared/release/examples/deterministic_simulation_testing`
determinism: seed 77 replayed identically (1433 trace lines, hash 4ffd67f2eba3af2c); 21 ops completed, 11 indeterminate, 24 entries committed

thread 'main' (74280490) panicked at examples/distributed/deterministic_simulation_testing.rs:1077:9:
seed 589: cluster did not recover and converge after healing
note: run with `RUST_BACKTRACE=1` environment variable to display a backtrace
````

