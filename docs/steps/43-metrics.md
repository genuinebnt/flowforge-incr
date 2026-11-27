# 43: Metrics

**Goal:** see how the system behaves without reading logs. This begins Phase 7.

## Contract

`FLOWFORGE_ADMIN_LISTEN` serves `/metrics` in Prometheus format.

| Question | Metric |
|---|---|
| Is the API healthy? | requests by status, latency histogram |
| Are tasks working? | attempts by outcome, duration |
| Is work piling up? | backlog size and **oldest age**, per queue |

## Rules this step follows

- **Bounded labels.** Route patterns, never paths. A test hammers the server
  with random URLs and checks none becomes a label.
- **Series exist from the start**, so the first failure is visible to alerts.
- **Shared figures** (backlogs) are reported by every server: use `max`, not
  `sum`.
- **Wrap, don't edit.** The engine has no metrics code.

## Not covered

Metrics from the worker, gateway and audit processes are not exported yet.
