# Backend building-block recipes (gap fillers in web chapter)

- Agent ID: `a6e61dcf875c37bec` (type `general-purpose`, spawn depth 1)
- Ran 2026-11-26T02:59:29 to 2026-11-26T03:08:59 UTC. Cut off by the 5-hour usage limit. It never sent a final report.
- Full transcript: `/Users/genuinebasilnt/.claude/projects/-Users-genuinebasilnt-projects-flowforge/46de2e77-65d5-447d-a9c3-c8a64f095d49/subagents/agent-a6e61dcf875c37bec.jsonl`

## Verified state after reboot (2026-11-26)

- `examples/web/backend_request_validation_extractors.rs`: runs ok
- `examples/web/backend_authz_rbac_abac_policies.rs`: runs ok
- `examples/web/backend_password_accounts_totp_mfa.rs`: runs ok

"runs ok" means the binary exited 0 once. It does NOT mean the brief is complete.

## How to continue

1. Read the original brief below. It is the definition of done.
2. Compare each deliverable in it against the files on disk. Do not rewrite files that already satisfy it.
3. Fix the failures listed above first. A failing assertion may be a real bug: do not weaken it just to pass.
4. Write whatever is still missing, then run `./check.sh <name-prefix>` and report results truthfully.

### Names in the brief with no matching example file (automatic guess: may include function or crate names)

`backend_api_keys_tokens_rotation`, `backend_architecture_layers_hexagonal`, `backend_caching_patterns_singleflight`, `backend_email_notification_pipeline`, `backend_feature_flags_config_reload`, `backend_file_uploads_object_storage`, `backend_graphql_grpc_rpc_choices`, `backend_health_shutdown_lifecycle`, `backend_http_api_client_sdk_patterns`, `backend_job_queue_scheduler_cron`, `backend_multi_tenancy_patterns`, `backend_openapi_json_schema_docs`, `backend_optimistic_locking_audit_soft_delete`, `backend_pagination_filtering_sorting`, `backend_rate_limit_quota_middleware`, `backend_request_context_observability`, `backend_search_fts_sqlite`, `backend_transactions_repository_unit_of_work`, `backend_websocket_pubsub_hub`

## Original brief and any follow-up messages (verbatim)

````text
First read /private/tmp/claude-501/-Users-genuinebasilnt-projects-flowforge/46de2e77-65d5-447d-a9c3-c8a64f095d49/scratchpad/BRIEF.md (conventions incl. TRY NEXT) and the 'ADDED REQUIREMENT' at the end of /private/tmp/claude-501/-Users-genuinebasilnt-projects-flowforge/46de2e77-65d5-447d-a9c3-c8a64f095d49/scratchpad/STD_BRIEF.md (everyday-first ordering, cheat sheet, production tips) and apply both. Goal from the user: 'one section covering ALL the building blocks needed for developing all kinds of backend web apps'. Existing recipes you must READ first and NOT duplicate (link to them in headers, extend beyond): everything in examples/web/ (axum_router_state, axum_errors, axum_middleware, axum_idempotency, axum_sse_replay, auth_basic_bearer_jwt, cookies_sessions_csrf, cors_security_headers, oauth2_pkce_flow, http_caching_conditional, http_client_resilience, multipart_forms_uploads, rest_api_patterns, webhooks_signatures, reverse_proxy_load_balancer, jsonrpc_graphql_dataloader), examples/microservices/*, examples/distributed/token_bucket.rs, saga_orchestrator.rs, and examples/capstones/job_service_axum.rs, rate_limiter_lab.rs. Dependencies available at the root: axum 0.8, tower, tower-http, tokio, reqwest, serde, serde_json, thiserror, anyhow, tracing, rusqlite (bundled), bytes, parking_lot. For crates not in the root manifest (sqlx, argon2, jsonwebtoken, validator, etc.) DO NOT add them to the root: write the file with std + rusqlite + hand-rolled pieces (educational from-scratch versions are valuable: TOTP, HMAC, cron parser) and mention the production crate in comments; another agent builds the crates-based reference app in crates/cb-backend-reference. All files go in examples/web/ with the `backend_` prefix; each runs fully in-process (axum Router driven with tower::ServiceExt::oneshot, or a loopback server on port 0), deterministic, asserted, with a Production tips section.
RECIPE numbers 1200-1221. YOUR FILES: (1) backend_request_validation_extractors (1200): typed extractors, custom FromRequestParts/FromRequest, validation rules as composable validators returning field-keyed errors (RFC 9457 problem+json with an `errors` map), normalisation (trim, case-fold), size/rate limits on bodies, content negotiation, query-string arrays and enums, defaulting, unknown-field policy, i18n-ready error codes; (2) backend_authz_rbac_abac_policies (1201): authentication vs authorisation, roles/permissions (RBAC), attribute rules (ABAC), resource ownership checks, policy objects tested as pure functions with a truth-table test, tenant scoping, hierarchical roles, deny-overrides, audit of decisions, middleware vs handler-level checks, IDOR pitfalls with exploit tests, scopes for API keys; (3) backend_password_accounts_totp_mfa (1202): account lifecycle: registration, email verification token, password reset with single-use expiring tokens (hash tokens at rest, constant-time compare), password hashing choices (explain Argon2id parameters; implement PBKDF2-HMAC-SHA256 from std-only code OR reuse by copying the small SHA-256/HMAC implementation idea standalone), login throttling and lockout, session rotation on login, TOTP/HOTP (RFC 6238/4226 test vectors asserted) from scratch, recovery codes, remember-me; (4) backend_api_keys_tokens_rotation (1203): API key format (prefix + id + secret; store only a hash; show the lookup by id then constant-time compare), scopes, rotation with overlap windows, revocation lists, expiring signed tokens (HMAC) vs opaque tokens, refresh-token rotation with reuse detection (token family revocation), leak scanning prefixes; (5) backend_multi_tenancy_patterns (1204): row-level tenancy with a mandatory tenant_id filter enforced by a repository wrapper that makes unscoped queries unrepresentable (types), schema-per-tenant and database-per-tenant routing, noisy-neighbour quotas, tenant-aware caches and rate limits, tenant-id propagation via request context, leak test that fails if any query lacks the scope, onboarding/offboarding flows with data export and deletion; (6) backend_job_queue_scheduler_cron (1205): a durable job queue on rusqlite: enqueue with idempotency key, claim with lease (visibility timeout) using an atomic UPDATE...RETURNING-style claim, heartbeat, retries with exponential backoff + jitter, dead-letter queue, priorities, delayed jobs, unique jobs, graceful worker shutdown, crash recovery of expired leases, metrics; plus a cron-expression parser (5-field with ranges/steps/lists/names, next-run computation verified against a brute-force minute-by-minute oracle over 3000 random expressions and times, no external time crate: epoch arithmetic) and a scheduler with missed-run policies (skip/catch-up/coalesce) and overlap policies; assert exactly-once-ish effects under worker crashes with at-least-once delivery + idempotent handlers; (7) backend_pagination_filtering_sorting (1206): offset vs keyset (cursor) vs seek pagination with opaque signed cursors, stable sort with tiebreaker, filtering DSL parsed from query strings (field ops: eq/ne/gt/in/contains, AND/OR) compiled to parameterised SQL with an allow-list (injection tests), total counts cost and estimated counts, deep-pagination cost measured via rusqlite EXPLAIN QUERY PLAN / counted rows scanned, Link headers, consistency under concurrent inserts (no duplicates/skips for keyset, demonstrated for offset), GraphQL-style connections shape; (8) backend_search_fts_sqlite (1207): full-text search using SQLite FTS5 via rusqlite (check the bundled build has FTS5; if not, implement an inverted index with BM25 yourself): tokenizers, prefix queries, ranking with bm25(), highlight/snippet, filtering + FTS combination, index maintenance via triggers, reindexing, typo tolerance via trigram fallback described, pagination of results, relevance test set with nDCG computed; (9) backend_file_uploads_object_storage (1208): object-storage abstraction trait (put/get/delete/list with ranges, ETag, content-type, metadata) with local-disk and in-memory backends and a fault-injecting wrapper, streaming uploads with size limits and hash verification, content sniffing vs declared type, safe filenames and path-traversal defence, resumable/multipart uploads (part numbers, complete/abort) , presigned URLs with HMAC and expiry (tamper tests), virus-scan hook, image-variant job described, range requests and conditional GET; (10) backend_caching_patterns_singleflight (1209): cache-aside, read-through, write-through, write-behind, TTL with jitter, negative caching, stampede protection with singleflight (coalescing concurrent loads: assert the loader runs once for 64 concurrent callers), stale-while-revalidate and stale-if-error, cache invalidation strategies (tags, versioned keys, pub/sub), two-level (in-process + shared) cache with consistency pitfalls, hit-ratio accounting, memory bounds with LRU/TinyLFU-lite; 8-thread stress, 5 passes; (11) backend_optimistic_locking_audit_soft_delete (1210): versioned rows with `UPDATE ... WHERE version = ?` (lost-update demo vs fix over 2000 random interleavings), ETag/If-Match on the HTTP layer returning 412/428, soft delete with partial unique indexes and restore, audit log (who/what/when/before/after) written in the same transaction, event table for change feeds, temporal tables (valid-time ranges) query by as-of time, GDPR-style erase (tombstone + payload scrub) keeping referential integrity; (12) backend_rate_limit_quota_middleware (1211): tower middleware applying per-key limits with headers (RateLimit-Limit/Remaining/Reset, Retry-After), token bucket vs sliding window counter vs concurrency limit, tiered plans/quotas with monthly counters, atomic check-and-decrement in SQLite or Mutex<HashMap>, distributed variant via the shared-store trait with a Lua-script-like atomic op described, burst/fairness tests with a virtual clock, bypass for health checks, abuse (IP rotation) notes; (13) backend_openapi_json_schema_docs (1212): generate an OpenAPI 3.1 document and JSON Schema from route metadata by hand (builder API; no macros): paths, params, request/response bodies, schemas with $ref, error responses, security schemes; validate generated documents with a small structural validator you write, serve it at /openapi.json and a minimal HTML docs page, contract tests that every registered route appears in the spec and every example payload validates against its schema, API versioning/deprecation headers (Sunset), changelog diff detecting breaking changes between two spec versions (property: removing a field/required adds => breaking classification asserted); (14) backend_websocket_pubsub_hub (1213): WebSocket-like duplex over axum (use axum's ws feature only if enabled at the root; otherwise implement the hub over in-process channels and an SSE variant) rooms/topics hub with per-connection bounded queues, slow-consumer policy (drop oldest/disconnect), heartbeat/ping timeouts, reconnect with resume tokens and replay from sequence numbers, fan-out cost, presence tracking, auth at connect time, backpressure and ordering guarantees asserted with 200 simulated clients; (15) backend_email_notification_pipeline (1214): templating (simple mustache-like engine with escaping and partials; HTML vs text), notification preferences and channels (email/SMS/push abstractions), a pipeline: event -> rules -> dedupe window -> batching/digests -> rate limits -> provider with retries -> delivery webhooks/bounces handling -> suppression list; provider fakes with failure injection; assert dedupe, ordering, exactly-once visible effect under retries, unsubscribe compliance; (16) backend_feature_flags_config_reload (1215): layered config (defaults < file < env < flags) with typed access, validation at load, secrets handled via a Secret<T> wrapper that never prints, hot reload by atomic Arc swap with last-known-good fallback, feature flags with percentage rollout by stable hashing (assert uniform split within tolerance and stickiness), targeting rules, kill switches, flag evaluation audit, config-change diff logging; (17) backend_health_shutdown_lifecycle (1216): liveness vs readiness vs startup probes, dependency checks with timeouts and caching, graceful shutdown sequence (stop accepting, drain in-flight with deadline, flush logs/metrics, close pools, exit codes), SIGTERM simulation via a shutdown signal channel, request draining test with in-flight slow requests (assert none dropped), connection-draining behind a load balancer (readiness flips first, delay then shutdown), crash-only design notes; (18) backend_request_context_observability (1217): request-id/trace-id propagation (W3C traceparent parse/generate/forward), structured access logs, per-request span with fields, latency histogram by route template (not raw path: cardinality!), error budget counters, panic-catching middleware returning 500 + log, redaction of sensitive fields in logs/headers, sampling, correlation across an outgoing reqwest call to a loopback service; (19) backend_transactions_repository_unit_of_work (1218): repository + unit-of-work patterns on rusqlite: tx scoping, nested savepoints, retry on SQLITE_BUSY with backoff, isolation behaviour in WAL mode, N+1 detection (query counter wrapper asserting on queries per request), batching/dataloader, read replicas routing and read-your-writes (session consistency token), migrations runner with checksums and out-of-order detection, schema-version guard at startup, test fixtures with transaction rollback; (20) backend_http_api_client_sdk_patterns (1219): building a typed API client: builder, auth injection, retries with Retry-After honouring, pagination iterators (impl Stream-free Iterator that fetches pages lazily), rate-limit awareness, idempotency keys on POST retries, timeouts per call, mocking via a local axum server on port 0, error taxonomy (transport/status/decode), tracing of calls, testing against recorded fixtures; (21) backend_graphql_grpc_rpc_choices (1220): decision guide in code: REST vs GraphQL vs gRPC vs JSON-RPC vs WebSocket vs SSE for the same domain operations, implemented minimally side by side (REST axum handler, GraphQL-lite resolver executor with query parsing for a subset + dataloader batching count asserted, a length-prefixed binary RPC over loopback TCP), compared on round trips, payload bytes, caching, evolvability, tooling; (22) backend_architecture_layers_hexagonal (1221): project structure for a real backend: layered/hexagonal architecture (domain, application services, ports/adapters, infrastructure) in ONE file with modules, dependency inversion via traits, constructor injection, testing domain logic with in-memory fakes, error-type layering with From conversions up the stack, DTO vs domain model mapping, transaction boundaries, CQRS-lite read models, event publishing from aggregates, where validation lives, and a table 'what goes where' asserted by a compile-time-ish module dependency test that scans the file's own source (include_str!) to assert domain modules do not mention infrastructure names. Run each with CARGO_TARGET_DIR=/tmp/cb_target_shared. If you run short of room finish in numbered order and report what is left.
````

## Its own notes (last 8)

none

## Last 10 tool calls with results

**Write**
````text
{"file_path": "/Users/genuinebasilnt/projects/flowforge/cookbook/examples/web/backend_authz_rbac_abac_policies.rs", "content": "//! RECIPE 1201 (web-backend): authorisation: RBAC + ABAC + ownership + tenant scoping as a pure, truth-table-tested policy.\n//! LEVEL: advanced\n//! Use in: any multi-user API (who may do WHAT to WHICH resource)   Run: cargo run --release --example backend_authz_rbac_abac_policies\n//! COMMON USES: SaaS admin consoles, document/project tools, internal platforms, API keys with scopes, audit-sensitive systems.\n#![allow(dead_code)]\n//!\n//! Extends: auth_basic_bearer_jwt (that recipe answers \"who are you?\"; this one answers \"what may you do?\"), axum_middleware.\n//!\n//! Model: `decide(&Request) -> Decision` is a PURE function: no I/O, no clock (the hour comes in via context), so it can be\n//! exhaustively tested with a truth table and a differential oracl …[clipped]
--- result ---
File created successfully at: /Users/genuinebasilnt/projects/flowforge/cookbook/examples/web/backend_authz_rbac_abac_policies.rs (file state is current in your context — no need to Read it back)
````

**Bash**
````text
{"command": "python3 gen_manifest.py >/dev/null; CARGO_TARGET_DIR=/tmp/cb_target_shared cargo run --release --example backend_authz_rbac_abac_policies 2>&1 | grep -v \"^\\s*Compiling\\|Blocking\" | tail -40"}
--- result ---
    Finished `release` profile [optimized] target(s) in 1m 19s
     Running `/tmp/cb_target_shared/release/examples/backend_authz_rbac_abac_policies`
== Everyday core: 401/403/404, RBAC hierarchy, ownership, audit
   audit entries so far: 5
== Intermediate: IDOR exploit, spoofed headers, tenant scoping, API-key scopes, after-hours rule
   v0 leaked [2, 3]; v1 visible [1]
== Less known: exhaustive truth table vs independent oracle + properties
   1728 combinations match the oracle; allowed counts (Viewer..Owner, Delete): [0, 0, 4, 12]
   role x action grid (plain case: same tenant, cleared, not owner, 10:00):
     Viewer read/write/delete = Y--
     Editor read/write/delete = YY-
     Admin read/write/delete = YYY
     Owner read/write/delete = YYY
== Production tips and tricks
   12 tips asserted/noted
OK
````

**Write**
````text
{"file_path": "/Users/genuinebasilnt/projects/flowforge/cookbook/examples/web/backend_authz_rbac_abac_policies.rs", "content": "//! RECIPE 1201 (web-backend): authorisation: RBAC + ABAC + ownership + tenant scoping as a pure, truth-table-tested policy.\n//! LEVEL: advanced\n//! Use in: any multi-user API (who may do WHAT to WHICH resource)   Run: cargo run --release --example backend_authz_rbac_abac_policies\n//! COMMON USES: SaaS admin consoles, document/project tools, internal platforms, API keys with scopes, audit-sensitive systems.\n#![allow(dead_code)]\n//!\n//! Extends: auth_basic_bearer_jwt (that recipe answers \"who are you?\"; this one answers \"what may you do?\"), axum_middleware.\n//!\n//! Model: `decide(&Request) -> Decision` is a PURE function: no I/O, no clock (the hour comes in via context), so it can be\n//! exhaustively tested with a truth table and a differential oracl …[clipped]
--- result ---
File created successfully at: /Users/genuinebasilnt/projects/flowforge/cookbook/examples/web/backend_authz_rbac_abac_policies.rs (file state is current in your context — no need to Read it back)
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook && python3 gen_manifest.py >/dev/null; CARGO_TARGET_DIR=/tmp/cb_target_shared cargo run --release --example backend_authz_rbac_abac_policies 2>&1 | grep -v \"^\\s*Compiling\\|Blocking\" | tail -40"}
--- result ---
    Finished `release` profile [optimized] target(s) in 1m 19s
     Running `/tmp/cb_target_shared/release/examples/backend_authz_rbac_abac_policies`
== Everyday core: 401/403/404, RBAC hierarchy, ownership, audit
   audit entries so far: 5
== Intermediate: IDOR exploit, spoofed headers, tenant scoping, API-key scopes, after-hours rule
   v0 leaked [2, 3]; v1 visible [1]
== Less known: exhaustive truth table vs independent oracle + properties
   1728 combinations match the oracle; allowed counts (Viewer..Owner, Delete): [0, 0, 4, 12]
   role x action grid (plain case: same tenant, cleared, not owner, 10:00):
     Viewer read/write/delete = Y--
     Editor read/write/delete = YY-
     Admin read/write/delete = YYY
     Owner read/write/delete = YYY
== Production tips and tricks
   12 tips asserted/noted
OK
````

**Write**
````text
{"file_path": "/Users/genuinebasilnt/projects/flowforge/cookbook/examples/web/backend_password_accounts_totp_mfa.rs", "content": "//! RECIPE 1202 (web-backend): account lifecycle: password hashing (PBKDF2 from scratch), email verify, reset, lockout, sessions, TOTP + recovery codes.\n//! LEVEL: advanced\n//! Use in: any app with its own accounts (login, signup, password reset, 2FA)   Run: cargo run --release --example backend_password_accounts_totp_mfa\n//! COMMON USES: SaaS signup/login, admin consoles with 2FA, \"forgot password\" flows, remember-me cookies, authenticator-app MFA.\n#![allow(dead_code)]\n//!\n//! Extends: auth_basic_bearer_jwt (credentials -> token), cookies_sessions_csrf (cookie sessions), oauth2_pkce_flow (delegated login).\n//!\n//! Everything cryptographic is implemented from scratch with std only so you can SEE it, and checked against published test vectors:\n//! SH …[clipped]
--- result ---
File created successfully at: /Users/genuinebasilnt/projects/flowforge/cookbook/examples/web/backend_password_accounts_totp_mfa.rs (file state is current in your context — no need to Read it back)
````

**Bash**
````text
{"command": "python3 gen_manifest.py >/dev/null; CARGO_TARGET_DIR=/tmp/cb_target_shared cargo run --release --example backend_password_accounts_totp_mfa 2>&1 | grep -v \"^\\s*Compiling\\|Blocking\" | tail -40"}
--- result ---
    Finished `release` profile [optimized] target(s) in 21.82s
     Running `/tmp/cb_target_shared/release/examples/backend_password_accounts_totp_mfa`
== Test vectors (published RFC values)
   SHA-1/256, HMAC, PBKDF2 (1 and 4096 iters), HOTP x10, TOTP x6 (RFC 6238), base32: all match
== Everyday core: register -> verify -> login, uniform errors, lockout, reset
   lifecycle ok; unknown-email path costs 1 hash call(s), same as wrong password
== Intermediate: session rotation, remember-me theft detection, hash upgrade, TOTP + recovery codes

thread 'main' (74260812) panicked at examples/web/backend_password_accounts_totp_mfa.rs:559:5:
theft revokes the whole family
note: run with `RUST_BACKTRACE=1` environment variable to display a backtrace
````

**Write**
````text
{"file_path": "/Users/genuinebasilnt/projects/flowforge/cookbook/examples/web/backend_password_accounts_totp_mfa.rs", "content": "//! RECIPE 1202 (web-backend): account lifecycle: password hashing (PBKDF2 from scratch), email verify, reset, lockout, sessions, TOTP + recovery codes.\n//! LEVEL: advanced\n//! Use in: any app with its own accounts (login, signup, password reset, 2FA)   Run: cargo run --release --example backend_password_accounts_totp_mfa\n//! COMMON USES: SaaS signup/login, admin consoles with 2FA, \"forgot password\" flows, remember-me cookies, authenticator-app MFA.\n#![allow(dead_code)]\n//!\n//! Extends: auth_basic_bearer_jwt (credentials -> token), cookies_sessions_csrf (cookie sessions), oauth2_pkce_flow (delegated login).\n//!\n//! Everything cryptographic is implemented from scratch with std only so you can SEE it, and checked against published test vectors:\n//! SH …[clipped]
--- result ---
File created successfully at: /Users/genuinebasilnt/projects/flowforge/cookbook/examples/web/backend_password_accounts_totp_mfa.rs (file state is current in your context — no need to Read it back)
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook && python3 gen_manifest.py >/dev/null; CARGO_TARGET_DIR=/tmp/cb_target_shared cargo run --release --example backend_password_accounts_totp_mfa 2>&1 | grep -v \"^\\s*Compiling\\|Blocking\" | tail -40"}
--- result ---
    Finished `release` profile [optimized] target(s) in 21.82s
     Running `/tmp/cb_target_shared/release/examples/backend_password_accounts_totp_mfa`
== Test vectors (published RFC values)
   SHA-1/256, HMAC, PBKDF2 (1 and 4096 iters), HOTP x10, TOTP x6 (RFC 6238), base32: all match
== Everyday core: register -> verify -> login, uniform errors, lockout, reset
   lifecycle ok; unknown-email path costs 1 hash call(s), same as wrong password
== Intermediate: session rotation, remember-me theft detection, hash upgrade, TOTP + recovery codes

thread 'main' (74260812) panicked at examples/web/backend_password_accounts_totp_mfa.rs:559:5:
theft revokes the whole family
note: run with `RUST_BACKTRACE=1` environment variable to display a backtrace
````

**Bash**
````text
{"command": "python3 - <<'EOF'\np='examples/web/backend_password_accounts_totp_mfa.rs'\ns=open(p).read()\nold=\"\"\"        c.execute(\"DELETE FROM remember WHERE selector=?\", [sel]).unwrap(); // single use: rotate\n        Ok(self.new_session(&c, uid, true))\"\"\"\nnew=\"\"\"        // rotate the VALIDATOR, keep the selector: a replay of the old cookie now matches the selector but not the validator = theft signal\n        let newval = hex(&self.rand_bytes(16));\n        c.execute(\"UPDATE remember SET vhash=?, expires=? WHERE selector=?\", params![hex(&sha256(newval.as_bytes())), (self.now() + REMEMBER_TTL) as i64, sel]).unwrap();\n        let mut s = self.new_session(&c, uid, false);\n        s.remember = Some(format!(\"{sel}:{newval}\"));\n        Ok(s)\"\"\"\nassert old in s\ns=s.replace(old,new)\nold2=\"\"\"    let sel = c1.split(':').next().unwrap();\n    assert!(s.login_remembere …[clipped]
--- result ---
    Finished `release` profile [optimized] target(s) in 21.79s
     Running `/tmp/cb_target_shared/release/examples/backend_password_accounts_totp_mfa`
== Test vectors (published RFC values)
   SHA-1/256, HMAC, PBKDF2 (1 and 4096 iters), HOTP x10, TOTP x6 (RFC 6238), base32: all match
== Everyday core: register -> verify -> login, uniform errors, lockout, reset
   lifecycle ok; unknown-email path costs 1 hash call(s), same as wrong password
== Intermediate: session rotation, remember-me theft detection, hash upgrade, TOTP + recovery codes
   fixation, remember-me rotation, hash upgrade, TOTP replay + recovery code: ok
== Less known: HTTP mapping (401 uniform, 423 + Retry-After), pre-hash cost timing
   100k PBKDF2 iterations took 5.482232292s on this machine (printed, not asserted)
== Production tips and tricks
   13 tips asserted/noted
OK
````

**Bash**
````text
{"command": "cd /Users/genuinebasilnt/projects/flowforge/cookbook && python3 - <<'EOF'\np='examples/web/backend_password_accounts_totp_mfa.rs'\ns=open(p).read()\nold=\"\"\"        c.execute(\"DELETE FROM remember WHERE selector=?\", [sel]).unwrap(); // single use: rotate\n        Ok(self.new_session(&c, uid, true))\"\"\"\nnew=\"\"\"        // rotate the VALIDATOR, keep the selector: a replay of the old cookie now matches the selector but not the validator = theft signal\n        let newval = hex(&self.rand_bytes(16));\n        c.execute(\"UPDATE remember SET vhash=?, expires=? WHERE selector=?\", params![hex(&sha256(newval.as_bytes())), (self.now() + REMEMBER_TTL) as i64, sel]).unwrap();\n        let mut s = self.new_session(&c, uid, false);\n        s.remember = Some(format!(\"{sel}:{newval}\"));\n        Ok(s)\"\"\"\nassert old in s\ns=s.replace(old,new)\nold2=\"\"\"    let sel = c1.sp …[clipped]
--- result ---
    Finished `release` profile [optimized] target(s) in 21.79s
     Running `/tmp/cb_target_shared/release/examples/backend_password_accounts_totp_mfa`
== Test vectors (published RFC values)
   SHA-1/256, HMAC, PBKDF2 (1 and 4096 iters), HOTP x10, TOTP x6 (RFC 6238), base32: all match
== Everyday core: register -> verify -> login, uniform errors, lockout, reset
   lifecycle ok; unknown-email path costs 1 hash call(s), same as wrong password
== Intermediate: session rotation, remember-me theft detection, hash upgrade, TOTP + recovery codes
   fixation, remember-me rotation, hash upgrade, TOTP replay + recovery code: ok
== Less known: HTTP mapping (401 uniform, 423 + Retry-After), pre-hash cost timing
   100k PBKDF2 iterations took 5.482232292s on this machine (printed, not asserted)
== Production tips and tricks
   13 tips asserted/noted
OK
````

