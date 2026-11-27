# ---- global load balancer and Cloud Armor (step 56)
#
#   caller ─HTTPS─▶ forwarding rule ─▶ proxy ─▶ URL map ─▶ backend service ─▶ NEG ─▶ Cloud Run "api"
#                   (public address)   (TLS)    (routes)    + Cloud Armor      (serverless)
#
# THIS COSTS MONEY BY THE HOUR, used or not. Switch it on for a session in which
# you study it. Everything billed here depends on the Cloud Run service, so the
# pause command removes it too. The price of that: the address changes next
# time, so your DNS record and the certificate must catch up again.
#
# While it is on, the API accepts traffic only through it. Otherwise anyone
# could skip Cloud Armor by calling the run.app address.

locals {
  lb = var.enable_load_balancer ? 1 : 0
}

resource "google_compute_global_address" "lb" {
  count = local.lb
  name  = "flowforge-lb"
  # Creating it does not need the database. Saying so makes the pause command,
  # which removes what depends on the database, remove the address too: a
  # reserved address that nothing uses is still billed. (It cannot depend on the
  # Cloud Run service, which needs this address in its settings.)
  depends_on = [google_project_service.enabled, google_sql_database_instance.main]
}

# A certificate needs a name you control, with an A record on the address above.
# Google issues it only after that record resolves, which can take a long while.
resource "google_compute_managed_ssl_certificate" "lb" {
  count = local.lb
  name  = "flowforge"
  managed {
    domains = [var.domain]
  }

  lifecycle {
    precondition {
      condition     = var.domain != ""
      error_message = "The load balancer needs var.domain: tokens must not travel over plain HTTP."
    }
  }
  depends_on = [google_project_service.enabled]
}

# A "serverless network endpoint group" lets a load balancer point at Cloud Run.
resource "google_compute_region_network_endpoint_group" "api" {
  count                 = local.lb
  name                  = "flowforge-api"
  region                = var.region
  network_endpoint_type = "SERVERLESS"
  cloud_run {
    service = google_cloud_run_v2_service.server["api"].name
  }
}

# Cloud Armor judges each request at Google's edge, before it reaches a server.
resource "google_compute_security_policy" "api" {
  count = local.lb
  name  = "flowforge-api"

  # Rules are tried from the lowest priority number. The first match decides.

  # One address sending too much is shut out for a while. This is coarser than
  # the application's limit (steps 18 and 40), which knows who the caller is.
  # This one protects the servers from the traffic itself.
  rule {
    priority = 1000
    action   = "rate_based_ban"
    match {
      versioned_expr = "SRC_IPS_V1"
      config {
        src_ip_ranges = ["*"]
      }
    }
    rate_limit_options {
      conform_action = "allow"
      exceed_action  = "deny(429)"
      enforce_on_key = "IP"
      rate_limit_threshold {
        count        = var.armor_requests_per_minute
        interval_sec = 60
      }
      ban_duration_sec = 60
    }
  }

  # A prepared rule against SQL injection, in preview: it only logs what it
  # would block. Such rules have false alarms, so watch before enforcing.
  rule {
    priority = 2000
    action   = "deny(403)"
    preview  = true
    match {
      expr {
        expression = "evaluatePreconfiguredWaf('sqli-v33-stable', {'sensitivity': 1})"
      }
    }
  }

  # Every policy needs this last rule.
  rule {
    priority = 2147483647
    action   = "allow"
    match {
      versioned_expr = "SRC_IPS_V1"
      config {
        src_ip_ranges = ["*"]
      }
    }
  }

  depends_on = [google_project_service.enabled, google_cloud_run_v2_service.server]
}

resource "google_compute_backend_service" "api" {
  count                 = local.lb
  name                  = "flowforge-api"
  load_balancing_scheme = "EXTERNAL_MANAGED"
  protocol              = "HTTPS"
  security_policy       = google_compute_security_policy.api[0].id

  backend {
    group = google_compute_region_network_endpoint_group.api[0].id
  }

  log_config {
    enable      = true
    sample_rate = 1 # every request: useful for learning, too much for real traffic
  }
}

resource "google_compute_url_map" "api" {
  count           = local.lb
  name            = "flowforge"
  default_service = google_compute_backend_service.api[0].id
}

resource "google_compute_target_https_proxy" "api" {
  count            = local.lb
  name             = "flowforge"
  url_map          = google_compute_url_map.api[0].id
  ssl_certificates = [google_compute_managed_ssl_certificate.lb[0].id]
}

# Port 443 only. There is deliberately no plain HTTP listener.
resource "google_compute_global_forwarding_rule" "https" {
  count                 = local.lb
  name                  = "flowforge-https"
  load_balancing_scheme = "EXTERNAL_MANAGED"
  ip_address            = google_compute_global_address.lb[0].id
  port_range            = "443"
  target                = google_compute_target_https_proxy.api[0].id
}

output "load_balancer_ip" {
  description = "Point your domain's A record here."
  value       = one(google_compute_global_address.lb[*].address)
}
