# FlowForge

A workflow orchestration engine in Go, with its own statically typed workflow
language, grown one small branch at a time. The original plan is in
`flowforge.md` (written for Rust). `PROGRESSION.md` lists the 57 steps and how
to follow or port them.

## Quick start

You need Go 1.27 and Docker.

### One server

```sh
make db build
FLOWFORGE_DATABASE_URL='postgres://flowforge:flowforge@127.0.0.1:55440/flowforge?sslmode=disable' \
  FLOWFORGE_AUTH=disabled bin/flowforge-server
```

In a second terminal:

```sh
bin/flowforge workflow create examples/deploy.flow
bin/flowforge run deploy --wait
bin/flowforge workflow analyze deploy
```

`FLOWFORGE_AUTH=disabled` is for local use only. Run `bin/flowforge` with no
arguments to list every command.

### The whole system

Gateway, two servers, three workers, Pub/Sub stand-in and audit consumer:

```sh
make up       # gateway on http://127.0.0.1:8088, token local-dev-token-not-a-secret
make smoke    # start it, kill things while work runs, check the results
make down
```

Add `-f compose.observability.yaml` to `docker compose -f compose.full.yaml` for
Prometheus, Grafana and Jaeger. Every secret in these files is public.

## Programs

| Program | Does |
|---|---|
| `flowforge` | command line, and compiler for `.flow` files |
| `flowforge-server` | API and scheduler |
| `flowforge-worker` | runs tasks |
| `flowforge-gateway` | load balancing in front of the servers |
| `flowforge-audit` | consumes events |
| `flowforge-loadgen` | load testing |
| `flowforge-pubsub-dev` | in-memory Pub/Sub for local use only |

Each step page in `docs/steps/` lists the settings it added.

## Documentation

- `docs/dsl.md`: the workflow language
- `deploy/README.md`: learning Google Cloud with this project
- `docs/adr/`: architecture decisions
- `docs/runbooks.md`: what to do when an alert fires

## Kubernetes, free

With [kind](https://kind.sigs.k8s.io) installed: `make k8s-up k8s-test`, then
`make k8s-down`. See `docs/steps/57-gke.md`.

## Testing

```sh
make test         # everything, with the race detector (starts PostgreSQL)
make test-short   # no Docker; database tests are skipped
make lint fuzz bench
make smoke
make cloud-check   # Terraform, with no Google account
```

Database tests create a temporary schema each. They read only
`FLOWFORGE_TEST_DATABASE_URL`, never a generic `DATABASE_URL`.

## What has not been verified

- **Nothing has run on Google Cloud.** Terraform passes `validate` and tests with a
  fake provider only. No GKE cluster has been created. Pub/Sub
  was tested against Google's in-memory fake, Cloud Tasks against a hand-written
  one. See the warning on `trusted_proxies` in `deploy/terraform/variables.tf`.
- The CI workflow passes `actionlint` and has never run: there is no remote.
- Load figures are single local runs. Runbooks were not exercised in an incident.
- Faults not tested: database restarts, network partitions, clock jumps.

## Known limits

- Tasks are simulated by sleeping.
- Tasks run **at least once**, and can overlap if an owner is cut off.
- Ownership needs real database sessions, so no transaction-mode pooler.
- API tokens are static. Services share one HMAC key.
- Old rows (events, outbox, inbox, jobs, idempotency keys) are never deleted.
- Workers, gateway and audit export no metrics.
- Migrations were not tested with old and new servers running together.
