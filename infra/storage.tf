# Uploaded files (photos, documents, Excel imports) and backups on Cloudflare R2.
resource "cloudflare_r2_bucket" "files" {
  account_id = var.cloudflare_account_id
  name       = "${local.name}-files"
  location   = "apac"
}

resource "cloudflare_r2_bucket" "backup" {
  account_id = var.cloudflare_account_id
  name       = "${local.name}-backup"
  location   = "apac"
}
