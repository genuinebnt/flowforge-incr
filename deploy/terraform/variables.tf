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
