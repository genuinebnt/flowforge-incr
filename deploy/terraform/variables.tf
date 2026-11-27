variable "project" {
  type        = string
  description = "Google Cloud project id."
}

variable "region" {
  type    = string
  default = "europe-west1"
}

variable "image" {
  type        = string
  description = "Container image, pinned by digest, such as REGION-docker.pkg.dev/P/flowforge/flowforge@sha256:..."
}

variable "api_tokens" {
  type        = string
  sensitive   = true
  description = "FLOWFORGE_API_TOKENS: name:role:token, comma separated."
}

variable "database_tier" {
  type    = string
  default = "db-custom-1-3840"
}

variable "database_availability" {
  type        = string
  default     = "REGIONAL"
  description = "REGIONAL keeps a standby in another zone. ZONAL does not, and costs less."
  validation {
    condition     = contains(["REGIONAL", "ZONAL"], var.database_availability)
    error_message = "Use REGIONAL or ZONAL."
  }
}

variable "deletion_protection" {
  type        = bool
  default     = true
  description = "Stops Terraform deleting the database and the Cloud Run resources. Turn off only for a throwaway project."
}

variable "max_server_instances" {
  type        = number
  default     = 2
  description = "Per server service. See the note on database connections in run.tf."
}

variable "enable_observability" {
  type        = bool
  default     = false
  description = "Add collector sidecars, a dashboard and alerts. The sidecars add running cost."
}

variable "collector_image" {
  type    = string
  default = "us-docker.pkg.dev/cloud-ops-agents-artifacts/google-cloud-opentelemetry-collector/otelcol-google:0.165.2-r.1"
}

variable "collector_cpu" {
  type        = string
  default     = "0.5"
  description = "CPU for each collector sidecar. If Cloud Run rejects this next to the program's 1 CPU, use \"1\"."
}

variable "alert_email" {
  type        = string
  default     = ""
  description = "Where alerts are sent. Empty means alerts show only in the console."
}

variable "enable_cloud_tasks" {
  type        = bool
  default     = false
  description = "Park long retry waits and have Cloud Tasks call back."
  validation {
    condition     = !var.enable_cloud_tasks || var.enable_cloud_run
    error_message = "It wakes the Cloud Run service, so enable_cloud_run must be true."
  }
}

variable "park_after" {
  type        = string
  default     = "5s"
  description = "Waits longer than this are parked."
}

variable "enable_cloud_build" {
  type        = bool
  default     = false
  description = "Create what Cloud Build needs."
}

variable "github_repository" {
  type        = string
  default     = ""
  description = "owner/name. When set, its master branch may push images without a key."
}

variable "github_repository_id" {
  type        = string
  default     = ""
  description = "The numeric id: gh api repos/OWNER/NAME --jq .id"
}

variable "enable_load_balancer" {
  type        = bool
  default     = false
  description = "Global HTTPS load balancer with Cloud Armor. Billed by the hour."
  validation {
    condition     = !var.enable_load_balancer || var.enable_cloud_run
    error_message = "It points at the Cloud Run service, so enable_cloud_run must be true."
  }
}

variable "domain" {
  type        = string
  default     = ""
  description = "A name you control, such as flowforge.example.com. Needed for the load balancer."
}

variable "armor_requests_per_minute" {
  type    = number
  default = 600
}

variable "enable_cloud_run" {
  type        = bool
  default     = true
  description = "Run the programs on Cloud Run. Turn off when studying GKE."
}

variable "enable_gke" {
  type        = bool
  default     = false
  description = "Create a GKE cluster. Billed while it exists."
}

variable "gke_zone" {
  type    = string
  default = "europe-west1-b"
}

variable "gke_machine_type" {
  type    = string
  default = "e2-standard-2"
}

variable "gke_max_nodes" {
  type    = number
  default = 2
}

variable "worker_instances" {
  type    = number
  default = 2
}

variable "trusted_proxies" {
  type    = string
  default = ""
  # CHECK BEFORE REAL USE. Requests reach the container from Google's front end.
  # While it is not trusted, every caller appears to share its address, so ten
  # failed sign-ins from anyone would throttle everyone. Deploy to a test
  # project, read the peer address from the logs, set that range here, and
  # verify that X-Forwarded-For is then read correctly. This was not verified.
  description = "CIDR ranges whose X-Forwarded-For is believed, comma separated."
}
