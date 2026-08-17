terraform {
  required_version = ">= 1.6"
  required_providers {
    google = {
      source  = "hashicorp/google"
      version = "~> 5.0"
    }
  }

  backend "gcs" {
    bucket = "eventmesh-terraform-state-REPLACE_WITH_GCP_PROJECT_ID"
    prefix = "eventmesh/terraform/state"
  }
}

provider "google" {
  project = var.gcp_project
  region  = var.gcp_region
}
