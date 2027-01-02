# The api service (binary /api). The scheduled jobs (/job backup, reconcile,
# restore-drill) run from the same image as Cloud Run Jobs; they are added with
# Cloud Scheduler in phase 4 of the implementation order.
resource "google_cloud_run_v2_service" "api" {
  name                = "${local.name}-api"
  location            = var.region
  ingress             = "INGRESS_TRAFFIC_ALL"
  deletion_protection = var.environment == "production"
  labels              = merge(local.labels, { unit = "api" })

  # Browsers call the api with a Clerk token, not a Google identity, so Cloud Run's own IAM check would answer every
  # request with 403. The api authenticates and authorises requests itself.
  invoker_iam_disabled = true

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

      env {
        name  = "CORS_ORIGINS"
        value = join(",", var.cors_origins)
      }
      env {
        name  = "R2_ACCOUNT_ID"
        value = var.cloudflare_account_id
      }
      env {
        name  = "R2_FILES_BUCKET"
        value = cloudflare_r2_bucket.files.name
      }
      dynamic "env" {
        for_each = google_secret_manager_secret.api
        content {
          name = env.key
          value_source {
            secret_key_ref {
              secret  = env.value.secret_id
              version = "latest"
            }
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

  # infra/scripts/deploy.sh rolls out each image, sets APP_VERSION and moves traffic; OpenTofu creates the service and
  # owns its configuration. Apply OpenTofu before a deploy, not after: an apply makes a revision without APP_VERSION.
  lifecycle {
    ignore_changes = [template[0].containers[0].image, template[0].revision, traffic, client, client_version]
  }

  depends_on = [
    google_secret_manager_secret_iam_member.backend_reads_database_url,
    google_secret_manager_secret_iam_member.backend_reads_api,
  ]
}

# `/job migrate` from the same image, run before each new api revision takes traffic. It connects as the Neon owner,
# which creates every schema and group role; the api connects as cendekia_api (infra/sql/login-roles.sql).
resource "google_cloud_run_v2_job" "migrate" {
  name                = "${local.name}-migrate"
  location            = var.region
  deletion_protection = var.environment == "production"
  labels              = merge(local.labels, { unit = "migrate" })

  template {
    task_count = 1
    template {
      service_account = google_service_account.migrate.email
      timeout         = "900s"
      max_retries     = 0

      containers {
        image   = local.image
        command = ["/job"]
        args    = ["migrate"]

        resources {
          limits = { cpu = "1", memory = "512Mi" }
        }

        env {
          name  = "APP_ENV"
          value = var.environment
        }
        env {
          name = "DATABASE_URL"
          value_source {
            secret_key_ref {
              secret  = google_secret_manager_secret.owner_database_url.secret_id
              version = "latest"
            }
          }
        }
        env {
          name  = "CORS_ORIGINS"
          value = join(",", var.cors_origins)
        }
        # Not CONSOLE_DATABASE_URL: its login role exists only after the first migration (sql/login-roles.sql), so the
        # secret is still empty when this job first runs, and migrating never uses it.
        dynamic "env" {
          for_each = { for name, secret in google_secret_manager_secret.api : name => secret if name != "CONSOLE_DATABASE_URL" }
          content {
            name = env.key
            value_source {
              secret_key_ref {
                secret  = env.value.secret_id
                version = "latest"
              }
            }
          }
        }
      }
    }
  }

  # infra/scripts/deploy.sh points the job at each new image before it runs.
  lifecycle {
    ignore_changes = [template[0].template[0].containers[0].image, client, client_version]
  }

  depends_on = [
    google_secret_manager_secret_iam_member.migrate_reads_owner_database_url,
    google_secret_manager_secret_iam_member.migrate_reads_api,
  ]
}
