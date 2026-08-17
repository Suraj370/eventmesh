output "network_id" {
  value = google_compute_network.eventmesh.id
}

output "network_name" {
  value = google_compute_network.eventmesh.name
}

output "subnetwork_name" {
  value = google_compute_subnetwork.eventmesh.name
}

output "pods_range_name" {
  value = "pods"
}

output "services_range_name" {
  value = "services"
}
