# 22: Task timeouts

**Goal:** a stuck task cannot hold a worker for ever.

## Contract

- A task may set `timeout_ms`. Leaving it out means no limit; zero is invalid.
- Over the limit, the task fails with `timed out after ...`.

## Design

- The limit is a context deadline with its own **cause**, so a timeout is not
  confused with a cancelled or stopping execution.
- **Cancellation is cooperative.** A task that ignores its context cannot be
  stopped. Running untrusted work needs process isolation.
- Adding a field touched every layer: schema, wire type, validation, migration,
  store, API type and description. Read this diff as a map of the layers.

## Compatibility

`timeout_ms` is omitted from JSON when unset, so old stored definitions still
compare equal and are not given a new version for nothing.
