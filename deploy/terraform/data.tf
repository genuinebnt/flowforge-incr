# ---- PostgreSQL
#
# The scheduler holds session advisory locks (step 09). Connect to the instance
# directly: a pooler in transaction mode would break ownership.

resource "random_password" "database" {
  length  = 32
  special = false
}

resource "google_sql_database_instance" "main" {
  name                = "flowforge"
  database_version    = "POSTGRES_18" # the version the tests run against
  region              = var.region
  deletion_protection = var.deletion_protection

  settings {
    # Say it explicitly. From PostgreSQL 16 the default is Enterprise Plus, which
    # does not offer the custom machine sizes that var.database_tier names.
    edition           = "ENTERPRISE"
    tier              = var.database_tier
    availability_type = var.database_availability

    backup_configuration {
      enabled                        = true
      point_in_time_recovery_enabled = true
    }

    ip_configuration {
      ipv4_enabled    = false
      private_network = google_compute_network.main.id
      ssl_mode        = "ENCRYPTED_ONLY"
    }
  }

  depends_on = [google_service_networking_connection.database]
}

resource "google_sql_database" "flowforge" {
  name     = "flowforge"
  instance = google_sql_database_instance.main.name
}

resource "google_sql_user" "flowforge" {
  name     = "flowforge"
  instance = google_sql_database_instance.main.name
  password = random_password.database.result
  # This user owns the tables, so PostgreSQL refuses to drop it. On destroy,
  # Terraform forgets it and deleting the instance removes it.
  deletion_policy = "ABANDON"
}

# ---- Pub/Sub

resource "google_pubsub_topic" "events" {
  name       = "flowforge-events"
  depends_on = [google_project_service.enabled]
}

resource "google_pubsub_topic" "dead_letters" {
  name       = "flowforge-events-dead"
  depends_on = [google_project_service.enabled]
}

# Without a subscription, a topic discards what it receives.
resource "google_pubsub_subscription" "dead_letters" {
  name                       = "flowforge-events-dead"
  topic                      = google_pubsub_topic.dead_letters.id
  message_retention_duration = "604800s"
}

resource "google_pubsub_subscription" "audit" {
  name                    = "flowforge-audit"
  topic                   = google_pubsub_topic.events.id
  enable_message_ordering = true
  ack_deadline_seconds    = 30

  retry_policy {
    minimum_backoff = "5s"
    maximum_backoff = "600s"
  }

  # A backstop. The consumer sets messages aside itself first (step 34).
  dead_letter_policy {
    dead_letter_topic     = google_pubsub_topic.dead_letters.id
    max_delivery_attempts = 20
  }

  expiration_policy {
    ttl = ""
  }
}

# ---- secrets

resource "random_password" "service_key" {
  length  = 48
  special = false
}

locals {
  secrets = merge(local.tasks_secret_values, {
    database-url = "postgres://flowforge:${random_password.database.result}@${google_sql_database_instance.main.private_ip_address}:5432/flowforge?sslmode=require"
    api-tokens   = var.api_tokens
    service-key  = random_password.service_key.result
  })
  # Listed apart from the values: names may drive for_each, secrets may not.
  secret_names = toset(concat(["database-url", "api-tokens", "service-key"],
  var.enable_cloud_tasks ? ["wake-token"] : []))
}

resource "google_secret_manager_secret" "secret" {
  for_each  = local.secret_names
  secret_id = "flowforge-${each.key}"
  replication {
    auto {}
  }
  depends_on = [google_project_service.enabled]
}

resource "google_secret_manager_secret_version" "secret" {
  for_each    = local.secret_names
  secret      = google_secret_manager_secret.secret[each.key].id
  secret_data = local.secrets[each.key]
}
