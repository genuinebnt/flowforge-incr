# Reference backend crate assembling all building blocks

- Agent ID: `a64051c9b15bfc5bf` (type `general-purpose`, spawn depth 1)
- Ran 2026-11-26T02:59:29 to 2026-11-26T03:08:49 UTC. Cut off by the 5-hour usage limit. It never sent a final report.
- Full transcript: `/Users/genuinebasilnt/.claude/projects/-Users-genuinebasilnt-projects-flowforge/46de2e77-65d5-447d-a9c3-c8a64f095d49/subagents/agent-a64051c9b15bfc5bf.jsonl`

## Verified state after reboot (2026-11-26)

- `crates/cb-backend-reference/migrations/0001_init.sql`: covered by crate check below

crate cb-backend-reference: compiles, but has ZERO tests. Clearly incomplete.

"runs ok" means the binary exited 0 once. It does NOT mean the brief is complete.

## How to continue

1. Read the original brief below. It is the definition of done.
2. Compare each deliverable in it against the files on disk. Do not rewrite files that already satisfy it.
3. Fix the failures listed above first. A failing assertion may be a real bug: do not weaken it just to pass.
4. Write whatever is still missing, then run `./check.sh <name-prefix>` and report results truthfully.

### Names in the brief with no matching example file (automatic guess: may include function or crate names)

none

## Original brief and any follow-up messages (verbatim)

````text
Read /private/tmp/claude-501/-Users-genuinebasilnt-projects-flowforge/46de2e77-65d5-447d-a9c3-c8a64f095d49/scratchpad/BRIEF.md (conventions: honesty, no `gen` identifiers, verify with cargo, no mentor-scope violations; never touch ../src ../tests ../tasks ../ff or the cookbook root Cargo.toml/README/INDEX/check.sh/index.py/layout.py/courses.py/paths.py). TASK: build the REFERENCE BACKEND, a multi-file workspace crate crates/cb-backend-reference (package `cb-backend-reference`, edition 2024, publish = false; lib + bin `backend-demo`) that assembles every building block of a real backend web app so a learner can read ONE coherent codebase. crates.io is reachable: use real production crates in this crate's own [dependencies]: axum 0.8, tokio, tower, tower-http, sqlx (sqlite, runtime-tokio, migrate; in-memory/tempfile databases), serde/serde_json, thiserror, anyhow, tracing + tracing-subscriber, uuid (v7), chrono or time (pick one, say why), argon2 (password hashing), jsonwebtoken or hand-rolled HMAC tokens (pick, say why), validator or hand-written validation, reqwest (for the webhook sender + tests), tokio-util, bytes, mime. Another agent writes standalone from-scratch building-block recipes in examples/web/backend_*.rs: do not touch those; link to them from your docs. Verification: `cd /Users/genuinebasilnt/projects/flowforge/cookbook && CARGO_TARGET_DIR=/tmp/cb_target_shared cargo test -q --release -p cb-backend-reference` must pass with no warnings in under ~120 s (the root check script runs exactly this); also `cargo run --release -p cb-backend-reference --bin backend-demo` runs a scripted end-to-end session against an in-process server on 127.0.0.1:0 and prints the transcript.
DOMAIN: a multi-tenant 'projects and tasks' SaaS (organisations, users, projects, tasks with comments and attachments) because it exercises everything. BUILDING BLOCKS TO IMPLEMENT (each in its own module with unit tests, wired through the app, and described in docs/BLOCKS.md as a table 'block -> module -> production crate/alternative -> pitfalls'): (1) config: layered (defaults < file < env), typed, validated, secrets redacted; (2) app state & dependency injection via traits (repositories, clock, id generator, mailer, object store) with in-memory fakes for tests; (3) HTTP layer: routing with nesting/versioning (/v1), typed extractors, validation errors as RFC 9457 problem+json, content negotiation, body limits, timeouts, compression, CORS, security headers; (4) auth: registration, email verification token flow with a fake mailer, login with Argon2id, access tokens + rotating refresh tokens with reuse detection, API keys (hashed), RBAC + resource ownership + tenant scoping, login throttling; (5) database: sqlx migrations, repository per aggregate, unit-of-work transactions, optimistic locking (version column + ETag/If-Match), soft delete, audit log in the same transaction, keyset pagination with opaque cursors, filtering/sorting allow-list, FTS5 search for tasks; (6) idempotency keys on POST (replay stored response, conflict on fingerprint mismatch); (7) rate limiting per API key/user with headers and a virtual clock in tests; (8) caching: ETag/conditional GET and an in-process cache with singleflight and tag invalidation; (9) background jobs: durable queue in sqlx with lease/retry/DLQ, worker pool, transactional OUTBOX relay for domain events, scheduled jobs (a minimal interval + cron-lite scheduler), email sending job, webhook delivery job with HMAC signatures and exponential backoff to a local receiver; (10) file uploads: streaming multipart with limits, object-store trait (local disk + in-memory), content-type sniffing, presigned download URLs with expiry; (11) realtime: SSE (and WebSocket if axum ws feature is enabled) event stream per tenant with Last-Event-ID resume; (12) observability: tracing spans with request id, JSON logs, Prometheus-style /metrics (hand-rolled counters and histograms by route template), health/readiness endpoints; (13) graceful shutdown with request draining and worker drain, tested; (14) OpenAPI document generated or hand-built and served at /openapi.json with a contract test that every route is documented; (15) testing pyramid: unit tests for pure logic (policies, cursors, validators), repository tests on in-memory SQLite, API tests with tower::ServiceExt::oneshot, full-stack tests over loopback with reqwest, a concurrency test (lost-update prevention, idempotent retries under parallel duplicate requests), a fault-injection test (mailer/webhook endpoint failing, DB busy), property tests for cursor encode/decode and filter parsing (seeded loops, no proptest dependency needed); (16) CI-style check script `scripts/ci.sh` running fmt --check/clippy (if installed; do not install)/tests and a Dockerfile (multi-stage, non-root, healthcheck) plus a docker-compose.yml describing app+db (not run). Docs: README.md (architecture diagram in ASCII, request lifecycle walk-through, reading order), docs/BLOCKS.md, docs/PRODUCTION_CHECKLIST.md (config, secrets, migrations rollout expand/contract, observability, SLOs, backups, security review list mapping each item to where the crate does it), docs/EXTEND.md (graded exercises: add a new aggregate end to end, add an auth provider, add multi-region read replicas, etc.). Size target: 6000-9000 lines. Quality: idiomatic, small functions, comments explaining WHY, #[must_use]/#[non_exhaustive] where apt, no unsafe. If you run short of room, finish and verify blocks in the numbered order and say clearly which are not done. FINAL REPLY (max 8 lines): blocks done/not done, tests count, crate versions that were troublesome, anything unverified.
````

## Its own notes (last 8)

> `ls` is aliased; use `command ls`.


## Last 10 tool calls with results

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook/crates/cb-backend-reference/src && cat > ports.rs <<'EOF'\n//! BLOCK 2: the \"ports\" of the app. Anything non-deterministic or external (time, randomness, email,\n//! blob storage) is reached through a small trait so tests can substitute a fake.\n//!\n//! WHY traits instead of generics everywhere: `Arc<dyn Trait>` keeps `AppState` a single concrete type\n//! (no generic parameter infecting every handler signature). The vtable call is irrelevant next to a DB hit.\n//! Repositories are intentionally NOT traits here: the faithful fake for SQL is in-memory SQLite\n//! (see `db::Db::memory`), because a hand-written fake repository cannot reproduce constraint,\n//! collation or transaction behaviour, which is where repository bugs actually live.\n\nuse std::sync::Mutex;\nuse std::sync::atomic::{AtomicI64, AtomicU64, Ordering};\ …[clipped]
--- result ---
(Bash completed with no output)
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook/crates/cb-backend-reference/src && cat > objstore.rs <<'EOF'\n//! BLOCK 10: object storage port (local disk + in-memory), content sniffing, presigned download URLs.\n//!\n//! Production alternatives: `object_store` crate (S3/GCS/Azure/local behind one trait), `aws-sdk-s3`.\n//! Pitfalls handled here:\n//! * path traversal: keys are validated, never joined blindly (`../../etc/passwd`);\n//! * torn files: the disk writer writes to `*.part` and renames on `finish`, so readers never see half a file;\n//! * trusting `Content-Type`: the client declares it, we sniff magic bytes and store what we SAW;\n//! * download links: HMAC-signed `key + expiry`, constant-time verified, no DB lookup needed.\n\nuse std::collections::HashMap;\nuse std::path::PathBuf;\nuse std::sync::{Arc, Mutex};\n\nuse async_trait::async_trait;\nuse bytes::Byt …[clipped]
--- result ---
34384
54703
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook/crates/cb-backend-reference/src && cat > error.rs <<'EOF'\n//! BLOCK 3 (part): one error type for the whole app, rendered as RFC 9457 `application/problem+json`.\n//!\n//! Design: handlers return `Result<T, AppError>`; `?` converts lower-level errors; `IntoResponse` is the\n//! ONLY place that decides status codes and bodies, so clients get one consistent error shape.\n//! Pitfalls: (1) never put SQL/driver text in `detail` (information leak): internal errors are logged with\n//! the request id and answered with a generic message; (2) 401 must carry `WWW-Authenticate`;\n//! (3) 429/503 should carry `Retry-After`; (4) validation errors list EVERY bad field, not just the first.\n\nuse axum::http::{HeaderValue, StatusCode, header};\nuse axum::response::{IntoResponse, Response};\nuse serde::Serialize;\nuse serde_json::json;\n\ …[clipped]
--- result ---
name = "sqlx"
version = "0.8.6"
````

**Bash**
````text
{"command": "cd ~/.cargo/registry/src/*/sqlx-core-0.8.6 && grep -rn \"fn begin_with\" src | head; cat /tmp/cb_ref_check1.txt | head"}
--- result ---
src/connection.rs:59:    fn begin_with(
src/any/connection/mod.rs:94:    fn begin_with(
src/pool/mod.rs:391:    pub async fn begin_with(
````

**Bash**
````text
{"command": "cd ~/.cargo/registry/src/*/sqlx-core-0.8.6 && sed -n 380,405p src/pool/mod.rs; grep -n \"begin_with\" -B3 -A15 ../sqlx-sqlite-0.8.6/src/connection/mod.rs | head -40"}
--- result ---
    pub async fn try_begin(&self) -> Result<Option<Transaction<'static, DB>>, Error> {
        match self.try_acquire() {
            Some(conn) => Transaction::begin(MaybePoolConnection::PoolConnection(conn), None)
                .await
                .map(Some),

            None => Ok(None),
        }
    }

    /// Retrieves a connection and immediately begins a new transaction using `statement`.
    pub async fn begin_with(
        &self,
        statement: impl Into<Cow<'static, str>>,
    ) -> Result<Transaction<'static, DB>, Error> {
        Transaction::begin(
            MaybePoolConnection::PoolConnection(self.acquire().await?),
            Some(statement.into()),
        )
        .await
    }

    /// Attempts to retrieve a connection and, if successful, immediately begins a new
    /// transaction using `statement`.
    pub async fn try_begin_with(
        &self,
254-     …[clipped]
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook/crates/cb-backend-reference/src && mkdir -p db auth http jobs && cat > db/mod.rs <<'EOF'\n//! BLOCK 5: database access. Pool + migrations + unit-of-work transactions + audit + outbox helpers.\n//!\n//! Style: repositories are free functions taking `&mut SqliteConnection`. A `Tx` derefs to a connection, so\n//! the same function works standalone or inside a unit of work; the CALLER decides the transaction boundary\n//! (the service/handler), which is what makes \"domain write + audit row + outbox row\" atomic.\n//! Production alternatives: `diesel`, `sea-orm`, plain `tokio-postgres`; Postgres in real deployments.\n//! Pitfalls: SQLite upgrades a deferred read transaction to a write lazily and can fail with SQLITE_BUSY\n//! mid-transaction, so every `Tx` starts `BEGIN IMMEDIATE` (take the write lock up front, wait via busy_t …[clipped]
--- result ---
(Bash completed with no output)
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook/crates/cb-backend-reference/src && cat > db/accounts.rs <<'EOF'\n//! Repositories for the identity aggregate: orgs, users, one-time tokens, refresh tokens, API keys, webhooks.\n\nuse serde::Serialize;\nuse sqlx::SqliteConnection;\n\n#[derive(Debug, Clone, sqlx::FromRow, Serialize)]\npub struct User {\n    pub id: String,\n    pub org_id: String,\n    pub email: String,\n    #[serde(skip)]\n    pub password_hash: String,\n    pub role: String,\n    pub verified_at: Option<i64>,\n    pub created_at: i64,\n}\n\n#[derive(Debug, Clone, sqlx::FromRow)]\npub struct RefreshRow {\n    pub id: String,\n    pub family_id: String,\n    pub user_id: String,\n    pub expires_at: i64,\n    pub rotated_at: Option<i64>,\n    pub revoked_at: Option<i64>,\n}\n\n#[derive(Debug, Clone, sqlx::FromRow, Serialize)]\npub struct ApiKeyRow {\n    pu …[clipped]
--- result ---
(Bash completed with no output)
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook/crates/cb-backend-reference/src && cat > query.rs <<'EOF'\n//! BLOCK 5 (part): keyset pagination with opaque cursors, and the filter/sort allow-list.\n//!\n//! Why keyset (a.k.a. seek) instead of OFFSET: `OFFSET n` makes the DB walk and discard n rows\n//! (O(n) per page) and shifts under concurrent inserts (duplicates or skips). Keyset says\n//! \"rows strictly after (sort_value, id)\", which an index answers in O(log n) and is stable.\n//! The id is the tie-breaker so the order is total even when many rows share a sort value.\n//! Pitfalls: cursors are opaque to clients but NOT trusted (decode errors are 400s, SQL stays parameterised,\n//! tenant scoping is applied independently); the cursor records the sort spec so a cursor from one\n//! ordering cannot be replayed against another. Column names come from the allow-list, …[clipped]
--- result ---
(Bash completed with no output)
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook/crates/cb-backend-reference/src && python3 - <<'EOF'\np='db/mod.rs'\ns=open(p).read()\ns=s.replace(\"pub type Tx = sqlx::Transaction<'static, Sqlite>;\",\"\"\"pub type Tx = sqlx::Transaction<'static, Sqlite>;\n\n/// Result of an optimistic-locking write. Distinguishing `Stale` (412) from `NotFound` (404)\n/// matters: a client that gets 412 should re-fetch and retry, one that gets 404 should stop.\n#[derive(Debug, PartialEq, Eq)]\n#[must_use]\npub enum Write<T> {\n    Done(T),\n    NotFound,\n    Stale,\n}\"\"\")\nopen(p,'w').write(s)\nEOF\ncat > db/projects.rs <<'EOF'\n//! Project aggregate repository. Every query is scoped by `org_id` (tenant isolation) and hides\n//! soft-deleted rows. Writes use optimistic locking: `WHERE version = ?` + `version = version + 1`.\n\nuse serde::Serialize;\nuse sqlx::SqliteConnection;\n\nu …[clipped]
--- result ---
(Bash completed with no output)
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook/crates/cb-backend-reference/src && cat > db/tasks.rs <<'EOF'\n//! Task aggregate repository (+ its children: comments, attachments) and FTS5 search.\n//!\n//! The FTS index is a separate table, so it is maintained here, in the SAME connection/transaction as the\n//! row write. Pitfall: an FTS row written outside the transaction can outlive a rolled-back task.\n\nuse serde::Serialize;\nuse sqlx::{QueryBuilder, Sqlite, SqliteConnection};\n\nuse super::Write;\nuse crate::error::{AppError, AppResult};\nuse crate::query::{Cursor, Page, SortField, SortValue, TaskFilter, fts_query};\n\n#[derive(Debug, Clone, sqlx::FromRow, Serialize, PartialEq, Eq)]\npub struct Task {\n    pub id: String,\n    pub org_id: String,\n    pub project_id: String,\n    pub title: String,\n    pub body: String,\n    pub status: String,\n    pub priority …[clipped]
--- result ---
34384
````

