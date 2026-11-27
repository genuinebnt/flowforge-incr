# FlowForge

A workflow orchestration engine, written in Go and grown one small branch at a
time. The full plan is in `flowforge.md`. **Phases 1 to 4 are built** (steps 01
to 28). `PROGRESSION.md` lists the steps and how to follow them.

## Quick start

You need Go 1.27 and Docker.

```sh
make db build
FLOWFORGE_DATABASE_URL='postgres://flowforge:flowforge@127.0.0.1:55440/flowforge?sslmode=disable' \
  FLOWFORGE_AUTH=disabled bin/flowforge-server
```

In a second terminal:

```sh
bin/flowforge workflow create examples/video-processing.json
bin/flowforge run video-processing --wait
bin/flowforge workflow analyze video-processing
bin/flowforge execution list
```

Run `bin/flowforge` with no arguments to list every command. `validate` and
`order` need no server. Tasks are simulated by sleeping for `duration_ms`.

`FLOWFORGE_AUTH=disabled` is for local use only. Otherwise set
`FLOWFORGE_API_TOKENS=name:role:token,...` (roles `viewer` and `operator`; tokens
of 16 characters or more) and give the command line `FLOWFORGE_TOKEN`.

## Server settings

| Variable | Default | Meaning |
|---|---|---|
| `FLOWFORGE_DATABASE_URL` | required | PostgreSQL |
| `FLOWFORGE_LISTEN` | `127.0.0.1:8080` | address to serve on |
| `FLOWFORGE_MAX_EXECUTIONS` | 8 | executions this server runs at once |
| `FLOWFORGE_MAX_PARALLEL_TASKS` | 4 | tasks of one execution at once |
| `FLOWFORGE_EXECUTION_CAPACITY` | 8 | total task weight of one execution |
| `FLOWFORGE_WORKERS` | 16 | tasks in the whole server |
| `FLOWFORGE_SCHEDULING_POLICY` | `critical-path` | or `in-order`, `shortest-first` |
| `FLOWFORGE_RATE_LIMIT` | `50:100` | `rate:burst` per caller, or `off` |
| `FLOWFORGE_DRAIN_TIMEOUT` | `20s` | time given to running tasks on shutdown |

## Testing

```sh
make test         # everything, with the race detector (starts PostgreSQL)
make test-short   # no Docker; database tests are skipped
make lint fuzz bench
```

Database tests create a temporary schema each. They read only
`FLOWFORGE_TEST_DATABASE_URL`, never a generic `DATABASE_URL`.

## Known limits

- Tasks run **at least once**. A crash between the work and saving its result
  repeats the task.
- An owner that loses its database connection notices only at its next write.
  Another server can start the same task meanwhile, so effects can overlap.
- Ownership needs a real database session per execution. It does not work behind
  a transaction-mode connection pooler.
- Cancellation and timeouts are cooperative.
- Rate limits apply per server, not across servers.
- There are no retries yet.
