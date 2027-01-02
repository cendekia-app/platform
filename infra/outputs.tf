output "api_url" {
  description = "Cloud Run URL of the api service, behind the environment's API domain (api-staging.cendekia.app, api.cendekia.app)."
  value       = google_cloud_run_v2_service.api.uri
}

output "image_repository" {
  description = "Artifact Registry repository for the backend image."
  value       = google_artifact_registry_repository.backend.id
}

output "neon_project_id" {
  description = "Neon project ID."
  value       = neon_project.main.id
}

output "migrate_job" {
  description = "Cloud Run job that runs /job migrate before each deploy."
  value       = google_cloud_run_v2_job.migrate.name
}
