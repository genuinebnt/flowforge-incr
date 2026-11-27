# FlowForge, one branch at a time

FlowForge grows here the way one developer would grow it: one small, working
feature per branch. Each `step/NN-name` branch is merged into `master` and kept.

## How to follow it

```sh
git switch step/05-cycle-detection            # the program as of that step
git diff step/04-references step/05-cycle-detection   # only what the step added
```

Read `docs/steps/NN-name.md` first, then the diff.

## Porting to Rust

Work through the branches in order. The tests in `e2e/` run the compiled program
and import none of its code, so they can check your version too:

```sh
FLOWFORGE_BIN=/path/to/your/flowforge go test -count=1 ./e2e/
```

Check out the step branch first, so you run exactly that step's tests.

From step 10 also set `FLOWFORGE_SERVER_BIN`. Later tests build other services
too, and accept `FLOWFORGE_WORKER_BIN`, `FLOWFORGE_AUDIT_BIN` and
`FLOWFORGE_GATEWAY_BIN`. Tests that need PostgreSQL are **skipped** unless
`FLOWFORGE_TEST_DATABASE_URL` is set (see the `Makefile`). Some tests read
database tables or log text, so your port must match those too. Comments
starting with `Port note:` mark places where Go does something in its own way and
your version will need a different approach.

## Things to know

- **Fix branches.** `fix/audit-redelivery-wait` was merged between steps 35 and
  36. The branches `step/34` and `step/35` still have the unfixed test, which can
  fail about half the time by waiting too briefly. When porting those two steps,
  take `e2e/s34_audit_test.go`, `internal/broker` and `cmd/flowforge-audit`
  from `step/36`.
- **A missing file.** `compose.observability.yaml` belongs to step 45 but was left
  out of that commit. It was added later, so branches `step/45` to `step/52` lack
  it. Take it from `master`:
  `git show master:compose.observability.yaml`.
- **Cloud files.** The Terraform was fixed after step 47. To deploy from any
  step, use `deploy/` from `master` and read `deploy/README.md` there.
  Steps 53 to 57 mostly change deployment files. The exception is step 56, which
  fixes how the server reads the caller's address: port that too.
- **This file on older branches.** From step 29 to 52, each branch's copy lists
  later steps under a "Planned" heading by mistake. This copy is correct.

## Steps

### Phase 1: the local engine

| Step | Adds |
|---|---|
| 01-parse-and-count | Read a JSON workflow and count its tasks |
| 02-clean-errors | Typed errors, exit codes, stdout kept clean |
| 03-strict-schema | Required fields, no unknown fields, safe names |
| 04-references | Duplicate and unknown ids; a type that proves validity |
| 05-cycle-detection | Graph package, Kahn's algorithm, a concrete cycle path |
| 06-order-command | The order command, tie-breaking, scale, fuzzing |
| 07-sequential-executor | Run tasks in order, in memory; handle signals |
| 08-postgres-persistence | Definitions and execution state in PostgreSQL |
| 09-ownership-recovery | Single owner, crash recovery, resume (end of Phase 1) |

### Phase 2: API and command line

| Step | Adds |
|---|---|
| 10-http-server | REST for workflows, one error format, health checks |
| 11-executions-dispatcher | Execution endpoints; background dispatcher; automatic recovery |
| 12-cli-client | The CLI talks only to the API |
| 13-versioning-pagination | If-Match updates, cursor pagination, filters |
| 14-idempotency-keys | Idempotency-Key for safe retries |
| 15-cancellation | Cancel a run through any server |
| 16-authentication | Bearer tokens, viewer and operator roles, fail closed |
| 17-request-middleware | Request ids, access logs, timeouts, panic recovery |
| 18-rate-limiting | Token bucket per caller; throttle token guessing |
| 19-openapi | OpenAPI description checked against routes (end of Phase 2) |

### Phase 3: concurrency

| Step | Adds |
|---|---|
| 20-concurrent-tasks | Coordinator and workers; per-execution limit |
| 21-worker-pool | A server-wide worker pool with backpressure |
| 22-task-timeouts | Per-task time limits |
| 23-graceful-shutdown | Drain, then cancel (end of Phase 3) |

### Phase 4: scheduling and graphs

| Step | Adds |
|---|---|
| 24-critical-path | Earliest and latest times, slack, critical path |
| 25-priority-policies | Pluggable policies; critical path first |
| 26-explain | Why a task is ready, blocked or prioritised |
| 27-impact-analysis | Downstream reachability and the cost of a delay |
| 28-resource-weights | Task weights, backfilling without starvation (end of Phase 4) |

### Phase 5: events

| Step | Adds |
|---|---|
| 29-retries | Retries with exponential backoff and jitter |
| 30-event-log | A transactional, gapless event log per execution |
| 31-sse-stream | Live event stream with replay; watch command |
| 32-outbox | Transactional outbox and a single-leader relay |
| 33-pubsub | Publish events to Google Cloud Pub/Sub |
| 34-idempotent-consumer | Audit consumer with an inbox and dead letters (end of Phase 5) |

### Phase 6: distribution

| Step | Adds |
|---|---|
| 35-job-leases | A job queue with leases, heartbeats and fencing |
| 36-worker-service | Separate worker processes over an internal API |
| 37-service-auth | Short-lived signed tokens between services |
| 38-api-gateway | A gateway: load balancing, health checks, safe retries |
| 39-circuit-breaker | Circuit breakers, retry budget, load shedding |
| 40-distributed-rate-limit | A rate limit shared by all servers |
| 41-containers | Docker image, full-system compose and a smoke test |
| 42-cloud-tasks | Park long waits; wake with Cloud Tasks (end of Phase 6) |

### Phase 7: production

| Step | Adds |
|---|---|
| 43-metrics | Prometheus metrics for requests, tasks and backlogs |
| 44-tracing | One trace from API request to worker |
| 45-dashboards-alerts | Prometheus alerts with tests, Grafana dashboard, Jaeger |
| 46-load-and-faults | Open-loop load generator and randomized fault test |
| 47-terraform-ci | Terraform for Google Cloud and a CI workflow |
| 48-runbooks-adrs | Runbooks and ten decision records (end of Phase 7) |

### The workflow language

| Step | Adds |
|---|---|
| 49-dsl-treewalk | DSL 1: lexer, Pratt parser, tree-walking interpreter |
| 50-dsl-bytecode | DSL 2: compiler, stack VM, disassembler, differential tests |
| 51-dsl-features | DSL 3: control flow, functions, durations, task options, fuel |
| 52-dsl-static-types | DSL 4: bidirectional type checker, soundness tests (end) |

### Google Cloud

These change deployment files, not the programs. Each one is optional.

| Step | Adds |
|---|---|
| 53-cloud-observability | Collector sidecar, Cloud Monitoring dashboard and alerts, Cloud Trace |
| 54-cloud-tasks | A Cloud Tasks queue with its identities, to wake parked work |
| 55-cloud-build | Cloud Build, and GitHub Actions sign-in without stored keys |
| 56-load-balancer-armor | HTTPS load balancer and Cloud Armor; fixes reading the caller's address |
| 57-gke | Kubernetes manifests, tested locally with kind, and a GKE cluster |
