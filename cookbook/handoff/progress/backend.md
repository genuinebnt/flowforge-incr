# cb-backend-reference progress (resumed 2026-11-26)

Brief: handoff/agents/a64051c9_*.md. Verify:
`CARGO_TARGET_DIR=/tmp/cb_target_shared cargo test -q --release -p cb-backend-reference`

## Done
- [x] step 1: lib.rs wires config/db/error/objstore/ports/query; 48 tests pass
      (before this, lib.rs was empty so NOTHING had ever been compiled)

## Todo
- [x] step 1b: fix bugs found by reading (disk .part collision, env type coercion, project cursor)
- [x] step 2: auth (password, token, policy, throttle, service)
- [x] step 3: ratelimit, cache, metrics
- [x] step 4: jobs (queue, worker, relay, schedule, webhook)
- [x] step 5: state + http (routes, middleware, idempotency, uploads, sse, openapi)
- [x] step 6: server/shutdown, testkit, integration tests, demo bin
- [x] step 7: docs, scripts/ci.sh, Dockerfile, compose
- [x] step 8: planted-bug checks, 3x test runs, no warnings

93 unit tests passing after step 4. auth/service.rs is part of step 5.

151 tests pass (102 unit + 49 integration), demo runs, `serve`/`healthcheck` smoke-tested, clippy+fmt clean.
Next: planted-bug run (step 8 part 1), then docs/scripts/Docker.
docs/, scripts/ci.sh, Dockerfile(+ignore), compose written (container NOT built).
Planted-bug run uses a mktemp dir scratchpad/backend-mut.* (scratchpad/mut belongs to another agent).

## Final state (COMPLETE)
153 tests (104 unit + 49 integration), 0 warnings, 3x pass, soak 25x before final feature restore, ci.sh ok, demo ok.
Planted bugs: 37 distinct mutants, all caught (one first SURVIVED: attachment tenant filter; test added).
New deterministic tests added for task optimistic lock and BEGIN IMMEDIATE.
Not done: Docker/compose never built or run; WebSocket not implemented; see docs/PRODUCTION_CHECKLIST.md "Known gaps".
Scratch: scratchpad/backend-mut.TchyNG (safe to delete).
