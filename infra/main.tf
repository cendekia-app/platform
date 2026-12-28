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

# The api's other secrets. OpenTofu creates each secret empty; the values are added by hand with
# `gcloud secrets versions add` (docs/runbooks/first-production-deploy.md), so they never sit in the state.
locals {
  api_secrets = {
    CLERK_SECRET_KEY         = "clerk-secret-key"
    CONSOLE_DATABASE_URL     = "console-database-url"
    PEOPLE_DIGEST_KEY        = "people-digest-key"
    PEOPLE_ENCRYPTION_KEY_V1 = "people-encryption-key-v1"
    PEOPLE_PIN_PEPPER_V1     = "people-pin-pepper-v1"
    IMPORTER_DIGEST_KEY      = "importer-digest-key"
    R2_ACCESS_KEY_ID         = "r2-access-key-id"
    R2_SECRET_ACCESS_KEY     = "r2-secret-access-key"
  }
}

resource "google_secret_manager_secret" "api" {
  for_each  = local.api_secrets
  secret_id = "${local.name}-${each.value}"
  labels    = local.labels
  replication {
    auto {}
  }
}

resource "google_secret_manager_secret_iam_member" "backend_reads_api" {
  for_each  = google_secret_manager_secret.api
  secret_id = each.value.id
  role      = "roles/secretmanager.secretAccessor"
  member    = "serviceAccount:${google_service_account.backend.email}"
}

# The migrate job connects as the Neon owner (cendekia_owner); the api never sees this URL.
resource "google_secret_manager_secret" "owner_database_url" {
  secret_id = "${local.name}-owner-database-url"
  labels    = local.labels
  replication {
    auto {}
  }
}

# The migrate job runs as its own service account, so the api's account cannot read the owner URL.
resource "google_service_account" "migrate" {
  account_id   = "${local.name}-migrate"
  display_name = "Cendekia migrations (${var.environment})"
}

resource "google_secret_manager_secret_iam_member" "migrate_reads_owner_database_url" {
  secret_id = google_secret_manager_secret.owner_database_url.id
  role      = "roles/secretmanager.secretAccessor"
  member    = "serviceAccount:${google_service_account.migrate.email}"
}

# The job boots the same configuration as the api (kernel/config), so it reads the api's secrets too.
resource "google_secret_manager_secret_iam_member" "migrate_reads_api" {
  for_each  = google_secret_manager_secret.api
  secret_id = each.value.id
  role      = "roles/secretmanager.secretAccessor"
  member    = "serviceAccount:${google_service_account.migrate.email}"
}
