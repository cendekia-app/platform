# The api service (binary /api). The scheduled jobs (/job backup, reconcile,
# restore-drill) run from the same image as Cloud Run Jobs; they are added with
# Cloud Scheduler in phase 4 of the implementation order.
resource "google_cloud_run_v2_service" "api" {
  name                = "${local.name}-api"
  location            = var.region
  ingress             = "INGRESS_TRAFFIC_ALL"
  deletion_protection = var.environment == "production"
  labels              = merge(local.labels, { unit = "api" })

  template {
    service_account = google_service_account.backend.email
    timeout         = "30s"

    # Request-based billing: CPU only while a request is in flight.
    max_instance_request_concurrency = var.api.concurrency
    scaling {
      min_instance_count = 0
      max_instance_count = var.api.max_instances
    }

    containers {
      image   = local.image
      command = ["/api"]

      resources {
        limits            = { cpu = var.api.cpu, memory = var.api.memory }
        cpu_idle          = true
        startup_cpu_boost = true
      }

      env {
        name  = "APP_ENV"
        value = var.environment
      }
      env {
        name = "DATABASE_URL"
        value_source {
          secret_key_ref {
            secret  = google_secret_manager_secret.database_url.secret_id
            version = "latest"
          }
        }
      }

      startup_probe {
        http_get {
          path = "/health"
        }
        initial_delay_seconds = 1
        period_seconds        = 2
        failure_threshold     = 10
      }
      liveness_probe {
        http_get {
          path = "/health"
        }
        period_seconds = 30
      }
    }
  }

  depends_on = [google_secret_manager_secret_iam_member.backend_reads_database_url]
}
