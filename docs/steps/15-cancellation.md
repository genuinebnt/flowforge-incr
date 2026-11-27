# 15: Cancellation

**Goal:** any client can stop a run, through any server.

## Contract

- `POST /v1/executions/{id}/cancel` answers 202. Asking again is fine.
- A run that already succeeded or failed gives 409.
- Running tasks become `cancelled` and the rest `skipped`.

## Design

- **A request is not a state change.** The API only records
  `cancel_requested_at`. The owner of the execution makes the change, so status
  keeps one writer.
- The owner learns of it through the database, so the request may arrive at any
  server, and survives restarts.
- **Cancellation causes.** The same context mechanism stops a task for two
  reasons: "cancel this run" and "this server is stopping". The cause tells them
  apart. Only the first one marks anything cancelled.
- `StartTask` locks the execution row, so a task cannot start just after a
  cancellation was accepted.

## Port note

How will your executor tell these two reasons apart? Decide that before you
write the signature.
