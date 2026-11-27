# Plans the configuration with a stand-in for Google, so no account is needed.
# This catches mistakes in how the optional parts connect. It cannot tell
# whether Google would accept the result.

mock_provider "google" {}
mock_provider "random" {}

variables {
  project    = "test-project"
  image      = "europe-west1-docker.pkg.dev/test-project/flowforge/flowforge@sha256:0000"
  api_tokens = "test:operator:0123456789abcdef0123"
}

run "defaults" {
  command = plan

  assert {
    condition     = length(google_cloud_run_v2_service.server["api"].template[0].containers) == 1
    error_message = "By default nothing extra should run."
  }
  assert {
    condition     = length(google_monitoring_alert_policy.flowforge) == 0 && length(google_project_iam_member.telemetry) == 0
    error_message = "Observability is off by default."
  }
  assert {
    condition     = google_sql_database_instance.main.settings[0].edition == "ENTERPRISE"
    error_message = "The edition must be set: see data.tf."
  }
}

run "observability" {
  command = plan
  variables {
    enable_observability = true
    alert_email          = "someone@example.com"
  }

  assert {
    condition = alltrue([for s in google_cloud_run_v2_service.server :
    [for c in s.template[0].containers : c.name] == ["app", "collector"]])
    error_message = "Both server services need the sidecar."
  }
  assert {
    condition     = length(google_cloud_run_v2_worker_pool.worker.template[0].containers) == 2
    error_message = "Workers need the sidecar for traces."
  }
  assert {
    condition     = length(google_cloud_run_v2_worker_pool.audit.template[0].containers) == 1
    error_message = "The audit consumer has no telemetry."
  }
  assert {
    condition     = length(google_monitoring_alert_policy.flowforge) == 4 && length(google_monitoring_notification_channel.email) == 1
    error_message = "Four alerts and an email channel."
  }
}
