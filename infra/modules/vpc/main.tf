resource "google_compute_network" "eventmesh" {
  name                    = "${var.cluster_name}-vpc"
  auto_create_subnetworks = false
}

resource "google_compute_subnetwork" "eventmesh" {
  name          = "${var.cluster_name}-subnet"
  network       = google_compute_network.eventmesh.id
  region        = var.gcp_region
  ip_cidr_range = "10.0.0.0/20"

  private_ip_google_access = true

  # secondary ranges required for a VPC-native (alias IP) GKE cluster
  secondary_ip_range {
    range_name    = "pods"
    ip_cidr_range = "10.4.0.0/14"
  }

  secondary_ip_range {
    range_name    = "services"
    ip_cidr_range = "10.8.0.0/20"
  }
}

# nodes have no public IPs; Cloud NAT gives them outbound internet access
resource "google_compute_router" "eventmesh" {
  name    = "${var.cluster_name}-router"
  network = google_compute_network.eventmesh.id
  region  = var.gcp_region
}

resource "google_compute_router_nat" "eventmesh" {
  name                               = "${var.cluster_name}-nat"
  router                             = google_compute_router.eventmesh.name
  region                             = var.gcp_region
  nat_ip_allocate_option             = "AUTO_ONLY"
  source_subnetwork_ip_ranges_to_nat = "ALL_SUBNETWORKS_ALL_IP_RANGES"
}
