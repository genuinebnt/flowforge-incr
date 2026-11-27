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
    condition     = length(google_cloud_run_v2_worker_pool.worker[0].template[0].containers) == 2
    error_message = "Workers need the sidecar for traces."
  }
  assert {
    condition     = length(google_cloud_run_v2_worker_pool.audit[0].template[0].containers) == 1
    error_message = "The audit consumer has no telemetry."
  }
  assert {
    condition     = length(google_monitoring_alert_policy.flowforge) == 4 && length(google_monitoring_notification_channel.email) == 1
    error_message = "Four alerts and an email channel."
  }
}

run "cloud_tasks" {
  command = plan
  variables {
    enable_cloud_tasks = true
  }

  assert {
    condition     = length(google_cloud_tasks_queue.wake) == 1 && length(google_secret_manager_secret.secret) == 4
    error_message = "A queue and a fourth secret."
  }
  assert {
    condition = alltrue([for s in google_cloud_run_v2_service.server :
      length(setintersection(
        [for e in s.template[0].containers[0].env : e.name],
        ["FLOWFORGE_PARK_AFTER", "FLOWFORGE_CLOUD_TASKS_QUEUE", "FLOWFORGE_WAKE_URL", "FLOWFORGE_WAKE_TOKEN"],
    )) == 4])
    error_message = "The servers need the Cloud Tasks settings."
  }
}

run "everything" {
  command = plan
  variables {
    enable_observability = true
    enable_cloud_tasks   = true
    enable_cloud_build   = true
    enable_load_balancer = true
    domain               = "flowforge.example.com"
  }
}

run "build_and_github" {
  command = plan
  variables {
    enable_cloud_build   = true
    github_repository    = "someone/flowforge"
    github_repository_id = "123456789"
  }

  assert {
    condition     = strcontains(google_iam_workload_identity_pool_provider.github[0].attribute_condition, "assertion.repository_id == '123456789'")
    error_message = "Only the named repository may sign in."
  }
  assert {
    condition     = length(google_storage_bucket.build_source) == 1
    error_message = "Cloud Build needs its own source bucket."
  }
}

# Leaving out the id must fail, not produce a condition that matches nothing or too much.
run "github_without_id_is_refused" {
  command = plan
  variables {
    github_repository = "someone/flowforge"
  }
  expect_failures = [google_iam_workload_identity_pool_provider.github]
}

run "load_balancer" {
  command = plan
  variables {
    enable_load_balancer = true
    domain               = "flowforge.example.com"
  }

  assert {
    condition     = google_cloud_run_v2_service.server["api"].ingress == "INGRESS_TRAFFIC_INTERNAL_LOAD_BALANCER"
    error_message = "The run.app address must not offer a way around Cloud Armor."
  }
  assert {
    condition     = google_cloud_run_v2_service.server["scheduler"].ingress == "INGRESS_TRAFFIC_INTERNAL_ONLY"
    error_message = "The scheduler stays private."
  }
  assert {
    condition     = google_compute_global_forwarding_rule.https[0].port_range == "443"
    error_message = "HTTPS only."
  }
}

run "load_balancer_without_domain_is_refused" {
  command = plan
  variables {
    enable_load_balancer = true
  }
  expect_failures = [google_compute_managed_ssl_certificate.lb]
}

run "gke_instead_of_cloud_run" {
  command = plan
  variables {
    enable_cloud_run = false
    enable_gke       = true
  }

  assert {
    condition     = length(google_cloud_run_v2_service.server) == 0 && length(google_cloud_run_v2_worker_pool.worker) == 0
    error_message = "Nothing should run on Cloud Run as well."
  }
  assert {
    condition     = google_container_cluster.main[0].datapath_provider == "ADVANCED_DATAPATH"
    error_message = "Without it the network policies do nothing."
  }
  assert {
    condition     = google_container_node_pool.spot[0].node_config[0].spot
    error_message = "Learning nodes should be Spot machines."
  }
  assert {
    condition     = length(google_service_account_iam_member.gke_workload) == 2
    error_message = "Server and audit need Google identities; workers do not."
  }
}

run "load_balancer_without_cloud_run_is_refused" {
  command = plan
  variables {
    enable_cloud_run     = false
    enable_load_balancer = true
    domain               = "flowforge.example.com"
  }
  expect_failures = [var.enable_load_balancer]
}
