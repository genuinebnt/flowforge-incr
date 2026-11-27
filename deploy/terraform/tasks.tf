# ---- Cloud Tasks (step 54, using the code from step 42)
#
# A long wait before a retry "parks" the execution: nothing holds it. The server
# also asks Cloud Tasks to call it back when the wait is over.
#
#   server --create task, due at T--> queue ......T......> POST /hooks/wake
#
# Here the servers are always running and would find the work by polling, so the
# wake-up changes nothing you would notice. It matters for a platform that stops
# idle servers. It is set up here to learn the service, and costs little.

resource "random_password" "wake_token" {
  count   = var.enable_cloud_tasks ? 1 : 0
  length  = 32
  special = false
}

# Note: after a queue is deleted, its name cannot be used again for a while. The
# queue does not depend on the database, so a pause leaves it alone.
resource "google_cloud_tasks_queue" "wake" {
  count    = var.enable_cloud_tasks ? 1 : 0
  name     = "flowforge-wake"
  location = var.region

  rate_limits {
    max_dispatches_per_second = 5
    max_concurrent_dispatches = 5
  }
  # A task is retried until the endpoint answers with success. Give up soon:
  # polling would have found the work anyway.
  retry_config {
    max_attempts = 5
    min_backoff  = "5s"
    max_backoff  = "60s"
  }

  depends_on = [google_project_service.enabled]
}

# The identity Cloud Tasks presents when it calls.
resource "google_service_account" "wake" {
  count      = var.enable_cloud_tasks ? 1 : 0
  account_id = "flowforge-wake"
  depends_on = [google_project_service.enabled]
}

# The server may add tasks to this queue...
resource "google_cloud_tasks_queue_iam_member" "server_enqueues" {
  count    = var.enable_cloud_tasks ? 1 : 0
  name     = google_cloud_tasks_queue.wake[0].name
  location = var.region
  role     = "roles/cloudtasks.enqueuer"
  member   = "serviceAccount:${google_service_account.service["server"].email}"
}

# ...and may put the wake identity on them. Without this, anyone able to create
# tasks could borrow any identity, so Google asks for it separately.
resource "google_service_account_iam_member" "server_acts_as_wake" {
  count              = var.enable_cloud_tasks ? 1 : 0
  service_account_id = google_service_account.wake[0].name
  role               = "roles/iam.serviceAccountUser"
  member             = "serviceAccount:${google_service_account.service["server"].email}"
}

resource "google_cloud_run_v2_service_iam_member" "wake_invokes_api" {
  count    = var.enable_cloud_tasks ? 1 : 0
  name     = google_cloud_run_v2_service.server["api"].name
  location = var.region
  role     = "roles/run.invoker"
  member   = "serviceAccount:${google_service_account.wake[0].email}"
}

locals {
  # The API's address is needed in the API's own settings, so it cannot be read
  # from the service. Cloud Run also gives each service this predictable one.
  wake_url = "https://flowforge-api-${data.google_project.this.number}.${var.region}.run.app/hooks/wake"

  tasks_env = var.enable_cloud_tasks ? {
    FLOWFORGE_PARK_AFTER           = var.park_after
    FLOWFORGE_CLOUD_TASKS_QUEUE    = google_cloud_tasks_queue.wake[0].id
    FLOWFORGE_WAKE_URL             = local.wake_url
    FLOWFORGE_WAKE_SERVICE_ACCOUNT = google_service_account.wake[0].email
  } : {}
  tasks_secrets       = var.enable_cloud_tasks ? { FLOWFORGE_WAKE_TOKEN = "wake-token" } : {}
  tasks_secret_values = var.enable_cloud_tasks ? { wake-token = random_password.wake_token[0].result } : {}
}
