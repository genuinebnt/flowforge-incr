terraform {
  required_version = ">= 1.9"
  required_providers {
    google = {
      source  = "hashicorp/google"
      version = "~> 7.0"
    }
    random = {
      source  = "hashicorp/random"
      version = "~> 3.6"
    }
  }
  # Real use needs a remote state backend with locking, for example a GCS
  # bucket. State holds secrets in clear text, so restrict who can read it.
}

provider "google" {
  project = var.project
  region  = var.region
}
