# ---- Google Kubernetes Engine (step 57)
#
# The same system on Kubernetes instead of Cloud Run, sharing the database,
# Pub/Sub, secrets and service accounts. The manifests are in deploy/k8s.
#
# Run one platform at a time (enable_cloud_run = false), or you pay for both.
# The cluster depends on the database, so the pause command removes it too.
#
# This is a STANDARD cluster, where you can see and size the nodes. Autopilot
# manages nodes for you, and is the other thing to try.

locals {
  gke = var.enable_gke ? 1 : 0

  node_roles = [
    "roles/container.defaultNodeServiceAccount", # logs, metrics and the like
  ]
  # Kubernetes service accounts that may act as a Google one.
  gke_identities = var.enable_gke ? toset(["server", "audit"]) : toset([])
}

# Nodes get their own account with little in it. Pods do not use it: they get
# their own identity through Workload Identity, below.
resource "google_service_account" "gke_node" {
  count      = local.gke
  account_id = "flowforge-gke-node"
  depends_on = [google_project_service.enabled]
}

resource "google_project_iam_member" "gke_node" {
  for_each = var.enable_gke ? toset(local.node_roles) : toset([])
  project  = var.project
  role     = each.value
  member   = "serviceAccount:${google_service_account.gke_node[0].email}"
}

resource "google_artifact_registry_repository_iam_member" "gke_node_pulls" {
  count      = local.gke
  repository = google_artifact_registry_repository.images.name
  location   = var.region
  role       = "roles/artifactregistry.reader"
  member     = "serviceAccount:${google_service_account.gke_node[0].email}"
}

resource "google_container_cluster" "main" {
  count = local.gke
  name  = "flowforge"
  # One zone: cheapest, and covered by the free-tier credit for the management
  # fee at the time of writing. A regional cluster survives losing a zone.
  location            = var.gke_zone
  deletion_protection = var.deletion_protection

  network    = google_compute_network.main.id
  subnetwork = google_compute_subnetwork.main.id

  # Pods get addresses from the VPC, so they can reach the database directly.
  networking_mode = "VPC_NATIVE"
  ip_allocation_policy {}

  # Dataplane V2 (eBPF). It is what makes NetworkPolicy rules take effect.
  datapath_provider = "ADVANCED_DATAPATH"

  # Nodes have no public address. They reach Google's services, including the
  # image repository, by Private Google Access. They cannot reach the rest of
  # the internet; that would need Cloud NAT. The control plane keeps a public
  # address so that kubectl works from your machine; Google's IAM guards it.
  private_cluster_config {
    enable_private_nodes    = true
    enable_private_endpoint = false
    master_ipv4_cidr_block  = "172.16.0.0/28"
  }

  workload_identity_config {
    workload_pool = "${var.project}.svc.id.goog"
  }

  release_channel {
    channel = "REGULAR"
  }

  # Google's managed Prometheus. A PodMonitoring object says what to scrape.
  monitoring_config {
    enable_components = ["SYSTEM_COMPONENTS"]
    managed_prometheus {
      enabled = true
    }
  }

  # Terraform wants the pool described separately, so remove the starter one.
  remove_default_node_pool = true
  initial_node_count       = 1

  depends_on = [google_project_service.enabled, google_sql_database_instance.main]
}

resource "google_container_node_pool" "spot" {
  count    = local.gke
  name     = "spot"
  cluster  = google_container_cluster.main[0].id
  location = var.gke_zone

  initial_node_count = 1
  # The cluster autoscaler adds a node when pods do not fit, and removes it
  # when they do again.
  autoscaling {
    min_node_count = 1
    max_node_count = var.gke_max_nodes
  }

  node_config {
    # Spot machines cost far less, and Google may take one back at any moment.
    # That suits a system built to survive losing a process.
    spot            = true
    machine_type    = var.gke_machine_type
    disk_type       = "pd-standard"
    disk_size_gb    = 30
    service_account = google_service_account.gke_node[0].email
    oauth_scopes    = ["https://www.googleapis.com/auth/cloud-platform"]

    # Pods see Workload Identity, not the node's own credentials.
    workload_metadata_config {
      mode = "GKE_METADATA"
    }
    shielded_instance_config {
      enable_secure_boot = true
    }
  }

  depends_on = [google_project_iam_member.gke_node, google_artifact_registry_repository_iam_member.gke_node_pulls]
}

# Workload Identity: "the Kubernetes account flowforge/server may act as the
# Google account flowforge-server". No key exists anywhere.
resource "google_service_account_iam_member" "gke_workload" {
  for_each           = local.gke_identities
  service_account_id = google_service_account.service[each.key].name
  role               = "roles/iam.workloadIdentityUser"
  member             = "serviceAccount:${var.project}.svc.id.goog[flowforge/${each.key}]"
  # The identity pool exists only once a cluster does.
  depends_on = [google_container_cluster.main]
}
