# Neon Postgres in Singapore, one Neon project per environment so each has its own Free quota and no branch of
# production data ever sits next to development. One database, one schema per module (created by `backend migrate`).
resource "neon_project" "main" {
  name                      = local.name
  region_id                 = "aws-ap-southeast-1"
  pg_version                = 18
  history_retention_seconds = var.neon_history_retention_seconds

  branch {
    name          = "main"
    database_name = "cendekia"
    role_name     = "cendekia_owner"
  }
}
