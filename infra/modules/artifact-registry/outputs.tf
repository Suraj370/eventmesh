output "repository_urls" {
  value = {
    for service, repo in google_artifact_registry_repository.eventmesh :
    service => "${repo.location}-docker.pkg.dev/${var.gcp_project}/${repo.repository_id}"
  }
}
