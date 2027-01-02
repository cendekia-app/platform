# Staging's image is built by Cloud Build: pushing from Cloud Shell's Docker is refused. The build runs as its own
# account, which can read the uploaded source and write to staging's Artifact Registry repository, and nothing else.
# Only staging for now: development and production still build with Docker (scripts/deploy.sh).
locals {
  cloud_build_count = var.environment == "staging" ? 1 : 0
}

resource "google_service_account" "build" {
  count        = local.cloud_build_count
  account_id   = "${local.name}-build"
  display_name = "Cendekia image builds (${var.environment})"
}

# Holds the source archive of each build, which is a copy of committed files and safe to lose.
resource "google_storage_bucket" "build" {
  count                       = local.cloud_build_count
  name                        = "${local.name}-build"
  location                    = var.region
  labels                      = local.labels
  uniform_bucket_level_access = true
  public_access_prevention    = "enforced"
  force_destroy               = true

  lifecycle_rule {
    condition {
      age = 14
    }
    action {
      type = "Delete"
    }
  }
}

resource "google_storage_bucket_iam_member" "build_reads_source" {
  count  = local.cloud_build_count
  bucket = google_storage_bucket.build[0].name
  role   = "roles/storage.objectViewer"
  member = "serviceAccount:${google_service_account.build[0].email}"
}

resource "google_artifact_registry_repository_iam_member" "build_writes_images" {
  count      = local.cloud_build_count
  repository = google_artifact_registry_repository.backend.name
  location   = google_artifact_registry_repository.backend.location
  role       = "roles/artifactregistry.writer"
  member     = "serviceAccount:${google_service_account.build[0].email}"
}
