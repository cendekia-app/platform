locals {
  # development and staging share the cendekia-dev project; production has
  # cendekia-prod to itself, so no IAM grant or quota in dev can touch it.
  gcp_projects = {
    development = "cendekia-dev"
    staging     = "cendekia-dev"
    production  = "cendekia-prod"
  }
  gcp_project = local.gcp_projects[var.environment]

  name   = "cendekia-${var.environment}"
  image  = "${var.region}-docker.pkg.dev/${local.gcp_project}/${google_artifact_registry_repository.backend.repository_id}/backend:${var.image_tag}"
  labels = { app = "cendekia", environment = var.environment, managed_by = "opentofu" }
}

resource "google_artifact_registry_repository" "backend" {
  # One repository per environment, since development and staging share a
  # project. CI builds an image once and promotes the same digest onwards.
  repository_id = local.name
  location      = var.region
  format        = "DOCKER"
  labels        = local.labels

  cleanup_policies {
    id     = "keep-recent"
    action = "KEEP"
    most_recent_versions {
      keep_count = 20
    }
  }
}

resource "google_service_account" "backend" {
  account_id   = "${local.name}-backend"
  display_name = "Cendekia backend (${var.environment})"
}

resource "google_secret_manager_secret" "database_url" {
  secret_id = "${local.name}-database-url"
  labels    = local.labels
  replication {
    auto {}
  }
}

resource "google_secret_manager_secret_iam_member" "backend_reads_database_url" {
  secret_id = google_secret_manager_secret.database_url.id
  role      = "roles/secretmanager.secretAccessor"
  member    = "serviceAccount:${google_service_account.backend.email}"
}
