locals {
  services = [
    "run.googleapis.com", "sqladmin.googleapis.com", "pubsub.googleapis.com",
    "secretmanager.googleapis.com", "artifactregistry.googleapis.com",
    "servicenetworking.googleapis.com",
    "compute.googleapis.com", "vpcaccess.googleapis.com",
    "iam.googleapis.com", "cloudresourcemanager.googleapis.com",
    "monitoring.googleapis.com", "cloudtrace.googleapis.com",
    "telemetry.googleapis.com", "logging.googleapis.com",
    "cloudtasks.googleapis.com",
    "cloudbuild.googleapis.com", "storage.googleapis.com",
    "iamcredentials.googleapis.com", "sts.googleapis.com",
    "container.googleapis.com",
  ]
}

resource "google_project_service" "enabled" {
  for_each           = toset(local.services)
  service            = each.value
  disable_on_destroy = false
}

resource "google_artifact_registry_repository" "images" {
  repository_id = "flowforge"
  format        = "DOCKER"
  location      = var.region
  depends_on    = [google_project_service.enabled]
}

# ---- network: the database and the workers' API are private

resource "google_compute_network" "main" {
  name                    = "flowforge"
  auto_create_subnetworks = false
  depends_on              = [google_project_service.enabled]
}

resource "google_compute_subnetwork" "main" {
  name                     = "flowforge"
  network                  = google_compute_network.main.id
  ip_cidr_range            = "10.10.0.0/24"
  region                   = var.region
  private_ip_google_access = true
}

resource "google_compute_global_address" "database_range" {
  name          = "flowforge-database"
  purpose       = "VPC_PEERING"
  address_type  = "INTERNAL"
  prefix_length = 16
  network       = google_compute_network.main.id
}

resource "google_service_networking_connection" "database" {
  network                 = google_compute_network.main.id
  service                 = "servicenetworking.googleapis.com"
  reserved_peering_ranges = [google_compute_global_address.database_range.name]
}
