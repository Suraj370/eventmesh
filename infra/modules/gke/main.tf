resource "google_container_cluster" "eventmesh" {
  name     = var.cluster_name
  location = var.gcp_region

  network    = var.network_name
  subnetwork = var.subnetwork_name

  networking_mode = "VPC_NATIVE"
  ip_allocation_policy {
    cluster_secondary_range_name  = var.pods_range_name
    services_secondary_range_name = var.services_range_name
  }

  release_channel {
    channel = "REGULAR"
  }

  workload_identity_config {
    workload_pool = "${var.gcp_project}.svc.id.goog"
  }

  # nodes get no public IPs; reachable via Cloud NAT (created by the vpc module)
  private_cluster_config {
    enable_private_nodes    = true
    enable_private_endpoint = false
    master_ipv4_cidr_block  = "172.16.0.0/28"
  }

  # nodes are managed entirely by the node pool below
  remove_default_node_pool = true
  initial_node_count       = 1

  deletion_protection = false
}

resource "google_container_node_pool" "eventmesh" {
  name     = "${var.cluster_name}-pool"
  cluster  = google_container_cluster.eventmesh.name
  location = var.gcp_region

  node_count = var.node_desired_count

  autoscaling {
    min_node_count = var.node_min_count
    max_node_count = var.node_max_count
  }

  node_config {
    machine_type = var.node_machine_type
    disk_size_gb = 20

    oauth_scopes = [
      "https://www.googleapis.com/auth/cloud-platform",
    ]

    workload_metadata_config {
      mode = "GKE_METADATA"
    }

    labels = {
      project = "eventmesh"
    }

    tags = ["eventmesh"]
  }
}
