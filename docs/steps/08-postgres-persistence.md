# 08: Persistence in PostgreSQL

**Goal:** workflow definitions and execution state are saved as they change.

## Why now

The in-memory executor forgets everything when it stops. Saving each transition
is what makes later recovery, an API and monitoring possible.

## Contract

- `workflow create <file>`, `workflow list`
- `run <name>` now runs a stored workflow
- `execution list`, `execution get <id>`
- The database URL comes from `FLOWFORGE_DATABASE_URL`.

## Design

- **Versions are immutable.** An execution stays on the version it started with.
- **The order is stored** with the execution, so a later release cannot reorder
  work in progress.
- **Guarded updates.** Each `UPDATE` names the status it expects.
- **Transactions.** A failure marks the task, skips the rest and fails the
  execution all at once.
- **Save first, then announce.** And a known outcome is saved even when the
  caller has just cancelled.
- **Migrations** run at startup under an advisory lock, so two processes that
  start together do not collide.

## Try it

```sh
make db build
export FLOWFORGE_DATABASE_URL='postgres://flowforge:flowforge@127.0.0.1:55440/flowforge?sslmode=disable'
bin/flowforge workflow create examples/video-processing.json
bin/flowforge run video-processing
```

## What is still broken

Kill the process during a run and the execution stays `running` forever. Nobody
may safely continue it, because nobody can tell whether its owner is dead or
just slow. Step 09 solves exactly that.
