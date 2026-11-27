# FlowForge

A workflow orchestration engine, written in Go. The full plan is in `flowforge.md`.
This is **Phase 1, the local core engine**: it validates workflow graphs, runs them
one task at a time, and keeps their state in PostgreSQL so that it survives a restart.

## Quick start

You need Go 1.27 and Docker.

```sh
make db       # PostgreSQL on 127.0.0.1:55440
make build    # bin/flowforge
export FLOWFORGE_DATABASE_URL='postgres://flowforge:flowforge@127.0.0.1:55440/flowforge?sslmode=disable'

bin/flowforge validate examples/video-processing.json
bin/flowforge order examples/video-processing.json
bin/flowforge workflow create examples/video-processing.json
bin/flowforge run video-processing
bin/flowforge execution list
```

To see recovery, press Ctrl-C (or `kill -9` the process) during `run`. Then use
`bin/flowforge execution resume <id>`, or `bin/flowforge recover` to continue
every unfinished execution. Run `bin/flowforge` with no arguments to list all commands.

The database schema is created and migrated automatically. Commands exit 0 on
success and 1 otherwise, including when an execution fails or is interrupted.

## Workflow format

```json
{ "name": "w", "tasks": [ { "id": "a", "duration_ms": 100, "depends_on": [] } ] }
```

`depends_on` is optional. Parsing is strict: unknown, repeated or wrongly cased
fields are errors, so a typo such as `depend_on` cannot silently drop a dependency.
Names and ids are 1 to 200 bytes, on one line, without surrounding whitespace.

In Phase 1 a task is simulated by sleeping for `duration_ms`.

## Layout

| Path | What it holds |
|---|---|
| `internal/dag` | Topological sort and cycle finding over integer nodes |
| `internal/workflow` | Schema, parsing, validation. A `*Workflow` is always valid |
| `internal/engine` | States, the sequential executor, the `Store` and `Runner` interfaces |
| `internal/store/postgres` | Migrations, definitions, executions, ownership |
| `internal/cli`, `cmd/flowforge` | The command line |
| `e2e` | Black-box tests of the compiled binary, including killing it mid-run |

## Testing

```sh
make test         # everything, with the race detector (starts PostgreSQL)
make test-short   # no Docker; database tests are skipped
make lint
make fuzz         # 30 seconds on the parser
make bench
```

Database tests create a temporary schema each and drop it afterwards. They read
only `FLOWFORGE_TEST_DATABASE_URL`, never a generic `DATABASE_URL`.

## Design decisions

**Deterministic order.** Among ready tasks, the smallest id runs first. Each
execution stores its order when created, so a later change to this rule cannot
reorder work in progress.

**Immutable versions.** Saving a changed definition adds a version. An execution
stays on the version it started with. Saving an identical definition does nothing.
Reordering tasks or dependencies counts as a change.

**States.** Executions go `pending → running → succeeded | failed`. Tasks do the
same, and pending tasks can also be `skipped`. Finished states never change. Each
update names the state it expects, so an illegal change is rejected.

**Failure.** The first failed task fails the execution, and all pending tasks are
skipped, in one transaction. There are no retries yet.

**One owner per execution.** The owner holds a PostgreSQL session advisory lock
and writes only through the connection that holds it. If the process or connection
dies, the lock is released, and the old owner can no longer write.

**At-least-once tasks.** A task interrupted before its success was saved runs
again on resume, and its `attempts` count shows this. Saved successes never rerun.
Real task types will therefore need idempotent effects.

## Known limits, to revisit in later phases

- Ownership needs one real database session per execution. It does not work behind
  a transaction-mode pooler, and concurrent runs are bounded by the pool size.
- If an owner loses its database connection during a task, it only notices at its
  next write. Another process can start the same task meanwhile. The stored state
  stays correct, but the task's effect may happen twice, or overlap.
- If a whole machine vanishes, PostgreSQL frees the lock only after it detects the
  dead TCP connection. Distributed workers (Phase 5 onward) should use leases.
- A simulated task cannot fail from the command line. Failure handling is covered
  by the executor and database tests.
