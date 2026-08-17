locals {
  services = [
    "gateway",
    "schema-registry",
    "orders-service",
    "users-service",
    "analytics-consumer",
    "audit-consumer",
    "dlq-consumer",
  ]
}

resource "google_artifact_registry_repository" "eventmesh" {
  for_each = toset(local.services)

  location      = var.gcp_region
  repository_id = "eventmesh-${each.key}"
  format        = "DOCKER"

  cleanup_policies {
    id     = "keep-last-10"
    action = "KEEP"

    most_recent_versions {
      keep_count = 10
    }
  }
}
