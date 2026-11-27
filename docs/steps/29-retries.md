# 29: Retries with backoff

**Goal:** a passing fault does not fail a whole workflow. This begins Phase 5.

## Contract

- `max_attempts` (default 1) and `retry_backoff_ms` (default 500) per task.
- The delay doubles each time, capped at five minutes, with jitter.
- `fail_attempts` makes the simulated task fail its first N attempts.

## Design

- A retry is a new state change: `running -> pending`, with a time before which
  the task may not start.
- **The time is stored, and the database's clock is used**, so a restart or a
  server with a wrong clock cannot shorten the wait.
- The coordinator gained one more `select` case: a timer for the next retry.
- `Runner` now receives a `Job` with the attempt number.
- Attempts cut short by a crash count too.

## Think about

- Which failures should never be retried? How would a task say so?
- Retries multiply load exactly when something is already struggling. Step 39
  adds a budget.
