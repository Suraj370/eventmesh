output "gke_cluster_name" {
  value = module.gke.cluster_name
}

output "gke_cluster_endpoint" {
  value = module.gke.cluster_endpoint
}

output "kubeconfig_command" {
  value = module.gke.kubeconfig_command
}

output "artifact_registry_repository_urls" {
  value = module.artifact_registry.repository_urls
}

output "network_id" {
  value = module.vpc.network_id
}
