# 45: Dashboards and alerts

**Goal:** be told when something is wrong, and see where.

## Try it

```sh
docker compose -f compose.full.yaml -f compose.observability.yaml up -d --build
```

Prometheus is on :9090, Grafana on :3001 and Jaeger on :16686.

## Choosing alerts

- Alert on **symptoms**: failing requests, work that has stopped moving. Not on
  CPU use.
- Page only for what needs a person now. The rest is a ticket.
- `for:` keeps a short blip quiet.
- Shared figures use `max`.

## Test your alerts

```sh
docker run --rm -v "$PWD/deploy/observability:/o:ro" -w /o --entrypoint promtool \
  prom/prometheus:latest test rules alerts_test.yml
```

An alert that has never fired in a test may be unable to fire. A Go test also
checks that every metric named in a rule or dashboard really exists.

The thresholds are starting guesses, not measured targets.
