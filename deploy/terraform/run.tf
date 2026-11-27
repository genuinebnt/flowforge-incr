# min_instance_count = 1 keeps a dispatcher polling, so parked work needs no
# outside timer. tasks.tf adds Cloud Tasks anyway, as an option, to learn it.

# Cloud Run sends traffic to ONE port per service. The server has two APIs, so
# it is deployed twice from the same image:
#   api        public traffic, port 8080
#   scheduler  the workers' API, port 8081, reachable only inside the network
# Both run the dispatcher. That is safe: executions are claimed (step 09).

locals {
  server_env = {
    FLOWFORGE_LISTEN           = "0.0.0.0:8080"
    FLOWFORGE_INTERNAL_LISTEN  = "0.0.0.0:8081"
    FLOWFORGE_RUNNER           = "queue"
    FLOWFORGE_RATE_LIMIT_STORE = "shared"
    FLOWFORGE_PUBLISHER        = "pubsub"
    FLOWFORGE_PUBSUB_PROJECT   = var.project
    FLOWFORGE_PUBSUB_TOPIC     = google_pubsub_topic.events.name
    FLOWFORGE_DRAIN_TIMEOUT    = "8s" # Cloud Run allows 10s after SIGTERM
  }
  server_secrets = {
    FLOWFORGE_DATABASE_URL = "database-url"
    FLOWFORGE_API_TOKENS   = "api-tokens"
    FLOWFORGE_SERVICE_KEYS = "service-key"
  }
  # Which proxies to believe about the caller's address. See the warning on
  # var.trusted_proxies. Behind the load balancer, its own address must be
  # listed too, or every caller appears to be the load balancer.
  proxy_env = {
    FLOWFORGE_TRUSTED_PROXIES = join(",", compact(concat(
      [var.trusted_proxies],
      [for ip in google_compute_global_address.lb[*].address : "${ip}/32"],
    )))
  }
  servers = {
    api = {
      port    = 8080
      ingress = var.enable_load_balancer ? "INGRESS_TRAFFIC_INTERNAL_LOAD_BALANCER" : "INGRESS_TRAFFIC_ALL"
    }
    scheduler = { port = 8081, ingress = "INGRESS_TRAFFIC_INTERNAL_ONLY" }
  }
}

resource "google_cloud_run_v2_service" "server" {
  for_each = var.enable_cloud_run ? local.servers : {}
  name     = "flowforge-${each.key}"
  location = var.region
  ingress  = each.value.ingress

  deletion_protection = var.deletion_protection

  template {
    service_account = google_service_account.service["server"].email
    timeout         = "3600s" # event streams stay open

    scaling {
      # The dispatcher works between requests, so an instance must always exist
      # and keep its CPU.
      min_instance_count = 1
      # Mind the database's connection limit. Each instance opens up to 16
      # connections and there are two server services: 2 x 2 x 16 = 64, plus
      # the audit service, under the 100 that a 3.75 GB instance allows by
      # default. A rollout runs old and new instances together, so it can
      # briefly need more. Raise this only together with the database size.
      max_instance_count = var.max_server_instances
    }

    vpc_access {
      network_interfaces {
        network    = google_compute_network.main.id
        subnetwork = google_compute_subnetwork.main.id
      }
      egress = "PRIVATE_RANGES_ONLY"
    }

    containers {
      name       = "app"
      image      = var.image
      command    = ["flowforge-server"]
      depends_on = var.enable_observability ? ["collector"] : null

      ports {
        container_port = each.value.port
      }

      resources {
        cpu_idle = false
        limits   = { cpu = "1", memory = "512Mi" }
      }

      startup_probe {
        tcp_socket {
          port = each.value.port
        }
      }

      dynamic "env" {
        for_each = merge(local.server_env, local.tracing_env, local.metrics_env, local.tasks_env, local.proxy_env)
        content {
          name  = env.key
          value = env.value
        }
      }

      dynamic "env" {
        for_each = merge(local.server_secrets, local.tasks_secrets)
        content {
          name = env.key
          value_source {
            secret_key_ref {
              secret  = google_secret_manager_secret.secret[env.value].secret_id
              version = "latest"
            }
          }
        }
      }
    }

    # The sidecar, only when observability is on.
    dynamic "containers" {
      for_each = local.server_collector
      content {
        name  = "collector"
        image = var.collector_image
        args  = ["--config=env:COLLECTOR_CONFIG"] # the config is in a variable
        resources {
          cpu_idle = false # it sends data between requests too
          limits   = { cpu = var.collector_cpu, memory = "256Mi" }
        }
        startup_probe {
          http_get {
            path = "/"
            port = 13133
          }
          period_seconds    = 5
          failure_threshold = 24
        }
        env {
          name  = "COLLECTOR_CONFIG"
          value = containers.value
        }
        env {
          name  = "GOOGLE_CLOUD_PROJECT"
          value = var.project
        }
      }
    }
  }

  # The database and user must exist before a server starts: the secret only
  # needs the instance's address, so Terraform cannot infer this.
  depends_on = [
    google_secret_manager_secret_version.secret, google_secret_manager_secret_iam_member.access,
    google_sql_database.flowforge, google_sql_user.flowforge,
  ]
}

# The API checks its own bearer tokens, so the platform lets requests through.
resource "google_cloud_run_v2_service_iam_member" "api_public" {
  count    = var.enable_cloud_run ? 1 : 0
  name     = google_cloud_run_v2_service.server["api"].name
  location = var.region
  role     = "roles/run.invoker"
  member   = "allUsers"
}

# Network isolation plus the application's signed tokens protect the scheduler.
resource "google_cloud_run_v2_service_iam_member" "scheduler_invoker" {
  count    = var.enable_cloud_run ? 1 : 0
  name     = google_cloud_run_v2_service.server["scheduler"].name
  location = var.region
  role     = "roles/run.invoker"
  member   = "allUsers"
}

# Workers pull work and serve no requests, which is what a worker pool is for.
resource "google_cloud_run_v2_worker_pool" "worker" {
  count    = var.enable_cloud_run ? 1 : 0
  name     = "flowforge-worker"
  location = var.region

  deletion_protection = var.deletion_protection

  scaling {
    manual_instance_count = var.worker_instances
  }

  template {
    service_account = google_service_account.service["worker"].email

    vpc_access {
      network_interfaces {
        network    = google_compute_network.main.id
        subnetwork = google_compute_subnetwork.main.id
      }
      egress = "ALL_TRAFFIC" # so that calls to the scheduler count as internal
    }

    containers {
      name       = "app"
      image      = var.image
      command    = ["flowforge-worker"]
      depends_on = var.enable_observability ? ["collector"] : null

      dynamic "env" {
        for_each = local.tracing_env
        content {
          name  = env.key
          value = env.value
        }
      }

      env {
        name  = "FLOWFORGE_SCHEDULER_URL"
        value = google_cloud_run_v2_service.server["scheduler"].uri
      }
      env {
        name = "FLOWFORGE_SERVICE_KEYS"
        value_source {
          secret_key_ref {
            secret  = google_secret_manager_secret.secret["service-key"].secret_id
            version = "latest"
          }
        }
      }
    }

    # The sidecar, only when observability is on.
    dynamic "containers" {
      for_each = local.worker_collector
      content {
        name  = "collector"
        image = var.collector_image
        args  = ["--config=env:COLLECTOR_CONFIG"] # the config is in a variable
        resources {
          limits = { cpu = var.collector_cpu, memory = "256Mi" }
        }
        startup_probe {
          http_get {
            path = "/"
            port = 13133
          }
          period_seconds    = 5
          failure_threshold = 24
        }
        env {
          name  = "COLLECTOR_CONFIG"
          value = containers.value
        }
        env {
          name  = "GOOGLE_CLOUD_PROJECT"
          value = var.project
        }
      }
    }
  }

  depends_on = [google_secret_manager_secret_version.secret, google_secret_manager_secret_iam_member.access]
}

resource "google_cloud_run_v2_worker_pool" "audit" {
  count    = var.enable_cloud_run ? 1 : 0
  name     = "flowforge-audit"
  location = var.region

  deletion_protection = var.deletion_protection

  scaling {
    manual_instance_count = 1
  }

  template {
    service_account = google_service_account.service["audit"].email

    vpc_access {
      network_interfaces {
        network    = google_compute_network.main.id
        subnetwork = google_compute_subnetwork.main.id
      }
      egress = "PRIVATE_RANGES_ONLY"
    }

    containers {
      image   = var.image
      command = ["flowforge-audit"]

      env {
        name  = "FLOWFORGE_PUBSUB_PROJECT"
        value = var.project
      }
      env {
        name  = "FLOWFORGE_PUBSUB_SUBSCRIPTION"
        value = google_pubsub_subscription.audit.name
      }
      env {
        name = "FLOWFORGE_DATABASE_URL"
        value_source {
          secret_key_ref {
            secret  = google_secret_manager_secret.secret["database-url"].secret_id
            version = "latest"
          }
        }
      }
    }
  }

  depends_on = [
    google_secret_manager_secret_version.secret, google_secret_manager_secret_iam_member.access,
    google_sql_database.flowforge, google_sql_user.flowforge,
  ]
}

output "api_url" {
  value = try(google_cloud_run_v2_service.server["api"].uri, null)
}
