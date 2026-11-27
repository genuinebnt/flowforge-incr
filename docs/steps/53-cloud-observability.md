# 53: Cloud Monitoring and Cloud Trace

**Goal:** see the system running in Google Cloud, without changing the programs.

## The idea: a sidecar

Steps 43 and 44 used two open standards: Prometheus metrics and OTLP traces.
Here a second container, the OpenTelemetry Collector, runs in the same Cloud Run
instance. It scrapes the metrics, receives the traces and sends both to Google.

```text
┌ one Cloud Run instance ─────────────────────────┐
│ flowforge-server ──traces──▶ collector ─────────┼──▶ Telemetry API
│        ▲ :9091 ◀──scrape──── collector          │      ├─ Cloud Monitoring
└─────────────────────────────────────────────────┘      └─ Cloud Trace
```

The program only needs to know that something listens on `localhost`. This is
the main reason to prefer open standards over a cloud's own libraries.

## What is here

- `deploy/terraform/collector/`: the collector's settings, for servers (metrics
  and traces) and workers (traces).
- `deploy/terraform/observability.tf`: permissions, a dashboard, an email channel
  and four alert policies that reuse the PromQL from step 45.
- `deploy/terraform/tests/`: tests that plan the setup with a fake provider.
- `scripts/terraform-check.sh`: format, validate and test, with no account.

Turn it on with `enable_observability = true`. **It costs more while running.**

## Porting notes

Your Rust port needs only what steps 43 and 44 needed: serve metrics on
`FLOWFORGE_ADMIN_LISTEN`, and send OTLP over HTTP to
`OTEL_EXPORTER_OTLP_ENDPOINT`. Keep the metric names, or the charts stay empty.

## Try it

1. Open the **FlowForge** dashboard. Run a few workflows.
2. In Trace Explorer, open a trace. Find the request and the task spans under it.
3. Scale the workers to zero (`worker_instances = 0`), start a run, and wait for
   `JobsNotBeingTaken`. Then scale back. Read `docs/runbooks.md` as you go.
4. In Logs Explorer, filter by the `execution_id` of one run.

## Checked and not checked

- **Checked locally:** Google's collector accepts both settings files. Beside a
  real server, with output printed instead of sent, it received the FlowForge
  metrics and the task traces.
- **Not checked:** anything that needs Google: permissions, delivery, the metric
  names as Cloud Monitoring stores them, the dashboard, the alerts, and whether
  Cloud Run accepts the sidecar's CPU setting.
