# 11: Executions over HTTP, run by a dispatcher

**Goal:** start an execution with one request, and let the server run it.

## Contract

- `POST /v1/workflows/{id}/executions` answers **202** at once, with a
  `Location` header.
- `GET /v1/executions`, `/v1/executions/{id}`, `/v1/executions/{id}/tasks`
- A restarted server finishes what it was doing, with no command needed.
- `FLOWFORGE_MAX_EXECUTIONS` limits how many run at once (default 8).

## Design

- **The database is the queue.** The dispatcher polls it. It keeps nothing that
  would be lost in a crash.
- **Waking is an optimisation.** Creating an execution nudges the dispatcher, but
  polling alone would still be correct.
- **Backpressure.** Work beyond the limit stays in the database until there is
  room.
- **Several servers** can share a database. The claim from step 09 is what makes
  that safe. This is your first multi-worker setup.
- The connection pool is sized for claims plus requests.

## Think about

Polling cost grows with the number of servers and the length of the queue. What
could replace it, and what would you still need if a notification were lost?
