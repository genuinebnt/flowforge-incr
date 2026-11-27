# ---- Cloud Monitoring and Cloud Trace (step 53)
#
# The cloud version of steps 43 to 45. The programs are unchanged:
#
#   locally                  here
#   Prometheus scrapes       a collector sidecar scrapes, and sends to Google
#   Jaeger receives traces   the sidecar receives them, and sends to Cloud Trace
#   Grafana dashboard        a Cloud Monitoring dashboard
#   alerts.yml               alert policies, using the same PromQL
#
# The sidecars are optional because they use CPU that you pay for. The dashboard
# and alerts are only configuration, and survive a pause.

locals {
  telemetry_roles = [
    "roles/telemetry.writer",                  # send to the Telemetry API
    "roles/serviceusage.serviceUsageConsumer", # use this project's API quota
    "roles/monitoring.metricWriter",
    "roles/cloudtrace.agent",
    "roles/logging.logWriter",
  ]
  telemetry_grants = var.enable_observability ? {
    for pair in setproduct(["server", "worker"], local.telemetry_roles) :
    "${pair[0]}/${pair[1]}" => { service = pair[0], role = pair[1] }
  } : {}

  # Empty when observability is off, so no sidecar is added.
  server_collector = var.enable_observability ? { collector = file("${path.module}/collector/server.yaml") } : {}
  worker_collector = var.enable_observability ? { collector = file("${path.module}/collector/worker.yaml") } : {}

  # What tells a program that there is a collector beside it.
  tracing_env = var.enable_observability ? { OTEL_EXPORTER_OTLP_ENDPOINT = "http://localhost:4318" } : {}
  metrics_env = var.enable_observability ? { FLOWFORGE_ADMIN_LISTEN = "127.0.0.1:9091" } : {}
}

resource "google_project_iam_member" "telemetry" {
  for_each = local.telemetry_grants
  project  = var.project
  role     = each.value.role
  member   = "serviceAccount:${google_service_account.service[each.value.service].email}"
}

# ---- dashboard

locals {
  # title => PromQL
  charts = {
    "API requests per second"          = "sum by (status) (rate(flowforge_http_requests_total[5m]))"
    "API latency, 99th percentile (s)" = "histogram_quantile(0.99, sum by (le) (rate(flowforge_http_request_duration_seconds_bucket[5m])))"
    "Oldest waiting item (s)"          = "max by (queue) (flowforge_backlog_oldest_seconds)"
    "Waiting items"                    = "max by (queue) (flowforge_backlog_items)"
    "Task attempts per second"         = "sum by (outcome) (rate(flowforge_task_attempts_total[5m]))"
    "Tasks running"                    = "sum(flowforge_tasks_running)"
  }
  chart_titles = sort(keys(local.charts))
}

resource "google_monitoring_dashboard" "flowforge" {
  count = var.enable_observability ? 1 : 0
  dashboard_json = jsonencode({
    displayName = "FlowForge"
    mosaicLayout = {
      columns = 12
      tiles = [for i, title in local.chart_titles : {
        xPos = (i % 2) * 6, yPos = floor(i / 2) * 4, width = 6, height = 4
        widget = {
          title = title
          xyChart = {
            dataSets = [{ plotType = "LINE", timeSeriesQuery = { prometheusQuery = local.charts[title] } }]
          }
        }
      }]
    }
  })
  depends_on = [google_project_service.enabled]
}

# ---- alerts: the rules from deploy/observability/alerts.yml
#
# ServerDown is left out: it relies on Prometheus's own "up" series.

locals {
  alerts = {
    ApiErrorRatioHigh = {
      wait  = "300s"
      query = "sum(rate(flowforge_http_requests_total{status=~\"5..\"}[5m])) / sum(rate(flowforge_http_requests_total[5m])) > 0.05"
      help  = "More than 5% of API requests are failing."
    }
    JobsNotBeingTaken = {
      wait  = "120s"
      query = "max(flowforge_backlog_oldest_seconds{queue=\"jobs\"}) > 60"
      help  = "A job has waited over a minute for a worker."
    }
    OutboxStuck = {
      wait  = "120s"
      query = "max(flowforge_backlog_oldest_seconds{queue=\"outbox\"}) > 120"
      help  = "Events have not been published for two minutes."
    }
    TaskFailureRatioHigh = {
      wait  = "900s"
      query = "sum(rate(flowforge_task_attempts_total{outcome=\"failed\"}[15m])) / sum(rate(flowforge_task_attempts_total[15m])) > 0.25"
      help  = "A quarter of task attempts are failing."
    }
  }
}

resource "google_monitoring_notification_channel" "email" {
  count        = var.enable_observability && var.alert_email != "" ? 1 : 0
  display_name = "FlowForge alerts"
  type         = "email"
  labels       = { email_address = var.alert_email }
  depends_on   = [google_project_service.enabled]
}

resource "google_monitoring_alert_policy" "flowforge" {
  for_each     = var.enable_observability ? local.alerts : {}
  display_name = "FlowForge: ${each.key}"
  combiner     = "OR"

  conditions {
    display_name = each.key
    condition_prometheus_query_language {
      query               = each.value.query
      duration            = each.value.wait
      evaluation_interval = "60s"
      # On the first apply no metric has arrived yet, and the check would fail.
      disable_metric_validation = true
    }
  }

  documentation {
    content = "${each.value.help} Runbook: docs/runbooks.md, section ${each.key}."
  }

  notification_channels = google_monitoring_notification_channel.email[*].id
  depends_on            = [google_project_service.enabled]
}
