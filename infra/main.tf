module "vpc" {
  source       = "./modules/vpc"
  cluster_name = var.cluster_name
  gcp_region   = var.gcp_region
}

module "gke" {
  source               = "./modules/gke"
  cluster_name         = var.cluster_name
  gcp_project          = var.gcp_project
  gcp_region           = var.gcp_region
  network_name         = module.vpc.network_name
  subnetwork_name      = module.vpc.subnetwork_name
  pods_range_name      = module.vpc.pods_range_name
  services_range_name  = module.vpc.services_range_name
  node_machine_type     = var.node_machine_type
  node_desired_count    = var.node_desired_count
  node_min_count        = var.node_min_count
  node_max_count        = var.node_max_count
}

module "artifact_registry" {
  source       = "./modules/artifact-registry"
  cluster_name = var.cluster_name
  gcp_project  = var.gcp_project
  gcp_region   = var.gcp_region
}
