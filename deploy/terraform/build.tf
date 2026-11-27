# ---- Cloud Build, and GitHub sign-in without keys (step 55)
#
# Two ways to build the image somewhere other than your laptop. Both push to the
# repository in main.tf. Neither deploys: you still run "terraform apply".
#
# Everything here stays through a pause. It costs nothing much while unused.

# ---- Cloud Build: run from your machine, builds in Google Cloud

# Its own identity, with three permissions. Do not use a default account.
resource "google_service_account" "build" {
  count      = var.enable_cloud_build ? 1 : 0
  account_id = "flowforge-build"
  depends_on = [google_project_service.enabled]
}

# Where "gcloud builds submit" uploads the source. A bucket of its own, because
# the right to read it must not extend to the bucket holding Terraform's state,
# which contains passwords.
resource "google_storage_bucket" "build_source" {
  count    = var.enable_cloud_build ? 1 : 0
  name     = "${var.project}-flowforge-build-source"
  location = var.region

  uniform_bucket_level_access = true
  public_access_prevention    = "enforced"
  force_destroy               = true # only uploads that can be made again

  lifecycle_rule {
    condition {
      age = 7
    }
    action {
      type = "Delete"
    }
  }

  depends_on = [google_project_service.enabled]
}

resource "google_storage_bucket_iam_member" "build_reads_source" {
  count  = var.enable_cloud_build ? 1 : 0
  bucket = google_storage_bucket.build_source[0].name
  role   = "roles/storage.objectViewer"
  member = "serviceAccount:${google_service_account.build[0].email}"
}

resource "google_artifact_registry_repository_iam_member" "build_pushes" {
  count      = var.enable_cloud_build ? 1 : 0
  repository = google_artifact_registry_repository.images.name
  location   = var.region
  role       = "roles/artifactregistry.writer"
  member     = "serviceAccount:${google_service_account.build[0].email}"
}

resource "google_project_iam_member" "build_logs" {
  count   = var.enable_cloud_build ? 1 : 0
  project = var.project
  role    = "roles/logging.logWriter"
  member  = "serviceAccount:${google_service_account.build[0].email}"
}

# ---- Workload Identity Federation: GitHub Actions without a stored key
#
# A downloaded service account key is a password that never expires. Instead,
# GitHub signs a short-lived token saying which repository and branch a workflow
# runs for. Google checks the signature and the claims, then lends the workflow
# an account for a few minutes.
#
# Note: a deleted pool keeps its name reserved for 30 days.

locals {
  github = var.github_repository != ""
}

resource "google_iam_workload_identity_pool" "github" {
  count                     = local.github ? 1 : 0
  workload_identity_pool_id = "flowforge-github"
  depends_on                = [google_project_service.enabled]
}

resource "google_iam_workload_identity_pool_provider" "github" {
  count                              = local.github ? 1 : 0
  workload_identity_pool_id          = google_iam_workload_identity_pool.github[0].workload_identity_pool_id
  workload_identity_pool_provider_id = "github"

  oidc {
    issuer_uri = "https://token.actions.githubusercontent.com"
  }

  attribute_mapping = {
    "google.subject"          = "assertion.sub"
    "attribute.repository_id" = "assertion.repository_id"
    "attribute.ref"           = "assertion.ref"
  }

  # THE IMPORTANT LINE. Every repository on GitHub gets tokens from this same
  # issuer. Without a condition, any of them could ask. The numeric id is used
  # because a name can be given up and taken by someone else.
  attribute_condition = "assertion.repository_id == '${var.github_repository_id}' && assertion.ref == 'refs/heads/master'"

  lifecycle {
    precondition {
      condition     = can(regex("^[0-9]+$", var.github_repository_id))
      error_message = "Set github_repository_id to the repository's numeric id."
    }
  }
}

# This account can push images and nothing else.
resource "google_service_account" "ci" {
  count      = local.github ? 1 : 0
  account_id = "flowforge-ci"
  depends_on = [google_project_service.enabled]
}

resource "google_artifact_registry_repository_iam_member" "ci_pushes" {
  count      = local.github ? 1 : 0
  repository = google_artifact_registry_repository.images.name
  location   = var.region
  role       = "roles/artifactregistry.writer"
  member     = "serviceAccount:${google_service_account.ci[0].email}"
}

resource "google_service_account_iam_member" "github_acts_as_ci" {
  count              = local.github ? 1 : 0
  service_account_id = google_service_account.ci[0].name
  role               = "roles/iam.workloadIdentityUser"
  member             = "principalSet://iam.googleapis.com/${google_iam_workload_identity_pool.github[0].name}/attribute.repository_id/${var.github_repository_id}"
}

output "build_service_account" {
  value = one(google_service_account.build[*].id)
}

output "build_source_bucket" {
  value = one(google_storage_bucket.build_source[*].name)
}

# The two values the GitHub workflow needs. Neither is a secret.
output "github_workload_identity_provider" {
  value = one(google_iam_workload_identity_pool_provider.github[*].name)
}

output "github_service_account" {
  value = one(google_service_account.ci[*].email)
}
