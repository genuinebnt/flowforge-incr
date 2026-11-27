# 07: A sequential executor

**Goal:** `flowforge run <file>` runs the tasks one at a time and reports each
status change.

## Why now

Execution is the point of the project. Doing it in memory and one task at a time
keeps the state machine visible before storage or concurrency complicate it.

## Contract

- A line per change: `task <id> running`, then `succeeded` or `failed`.
- It ends with `workflow <name> succeeded` and exit 0.
- Ctrl-C or SIGTERM stops promptly: `interrupted` on stderr, exit 1.

## Design

- `Runner` is the work, `Observe` is the reporting. The engine owns neither.
- Failure is data (`Report.Status`). An error means the engine could not finish.
- The first failure skips everything that has not started.

A real task is simulated by sleeping for `duration_ms`.

## What is missing

Stop the process and all progress is lost. That is the next step.
