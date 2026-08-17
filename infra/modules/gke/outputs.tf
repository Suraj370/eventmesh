output "cluster_name" {
  value = google_container_cluster.eventmesh.name
}

output "cluster_endpoint" {
  value = google_container_cluster.eventmesh.endpoint
}

output "cluster_ca_certificate" {
  value     = google_container_cluster.eventmesh.master_auth[0].cluster_ca_certificate
  sensitive = true
}

output "kubeconfig_command" {
  value = "gcloud container clusters get-credentials ${google_container_cluster.eventmesh.name} --region ${var.gcp_region} --project ${var.gcp_project}"
}
