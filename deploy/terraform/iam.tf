# One identity per service, each with only what it needs.

resource "google_service_account" "service" {
  for_each   = toset(["server", "worker", "audit"])
  account_id = "flowforge-${each.key}"
  depends_on = [google_project_service.enabled]
}

locals {
  secret_access = {
    server = concat(["database-url", "api-tokens", "service-key"],
    var.enable_cloud_tasks ? ["wake-token"] : [])
    worker = ["service-key"] # no database access at all
    audit  = ["database-url"]
  }
  secret_grants = merge([
    for service, names in local.secret_access : {
      for name in names : "${service}/${name}" => { service = service, secret = name }
    }
  ]...)
}

resource "google_secret_manager_secret_iam_member" "access" {
  for_each  = local.secret_grants
  secret_id = google_secret_manager_secret.secret[each.value.secret].id
  role      = "roles/secretmanager.secretAccessor"
  member    = "serviceAccount:${google_service_account.service[each.value.service].email}"
}

resource "google_pubsub_topic_iam_member" "server_publishes" {
  topic  = google_pubsub_topic.events.id
  role   = "roles/pubsub.publisher"
  member = "serviceAccount:${google_service_account.service["server"].email}"
}

resource "google_pubsub_subscription_iam_member" "audit_subscribes" {
  subscription = google_pubsub_subscription.audit.id
  role         = "roles/pubsub.subscriber"
  member       = "serviceAccount:${google_service_account.service["audit"].email}"
}

# Pub/Sub itself moves messages to the dead-letter topic.
data "google_project" "this" {}

locals {
  pubsub_agent = "serviceAccount:service-${data.google_project.this.number}@gcp-sa-pubsub.iam.gserviceaccount.com"
}

resource "google_pubsub_topic_iam_member" "agent_publishes_dead_letters" {
  topic  = google_pubsub_topic.dead_letters.id
  role   = "roles/pubsub.publisher"
  member = local.pubsub_agent
}

resource "google_pubsub_subscription_iam_member" "agent_acks" {
  subscription = google_pubsub_subscription.audit.id
  role         = "roles/pubsub.subscriber"
  member       = local.pubsub_agent
}
