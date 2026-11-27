# Architecture decision records

| # | Decision |
|---|---|
| 0001 | Start as a modular monolith |
| 0002 | REST for commands and queries |
| 0003 | Server-Sent Events for live updates |
| 0004 | Pub/Sub for events, Cloud Tasks only for timers |
| 0005 | How idempotency is represented |
| 0006 | A transactional outbox |
| 0007 | Task ownership and retries |
| 0008 | Cloud Run, not GKE |
| 0009 | How versions affect executions |
| 0010 | What ordering is guaranteed |

A record says why, including what was given up. When a decision changes, add a
new record and mark the old one superseded.
