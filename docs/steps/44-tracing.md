# 44: Distributed tracing

**Goal:** follow one request through every process that works on it.

## Contract

Set `OTEL_EXPORTER_OTLP_ENDPOINT` on the server and workers. A `traceparent`
sent by a client is continued.

## The hard part

Headers carry context between HTTP services. Here, work happens **later**, after
it has passed through a database. So the context is stored:

```
request ──> executions.trace_parent ──> job.trace_parent ──> worker
```

## Logs, metrics, traces

| | Answers | Ids allowed |
|---|---|---|
| Metrics | how much, how often | no |
| Logs | what happened here | yes |
| Traces | where the time went, across processes | yes |

## Not traced

Database calls, the gateway, and events through Pub/Sub. Adding the last means
carrying a traceparent through the outbox.
