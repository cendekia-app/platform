# Uploaded files (photos, documents, Excel imports) and backups on Cloudflare R2.
resource "cloudflare_r2_bucket" "files" {
  account_id = var.cloudflare_account_id
  name       = "${local.name}-files"
  location   = "apac"
}

# The web app and console upload straight to the files bucket with a presigned PUT, which the browser preflights.
resource "cloudflare_r2_bucket_cors" "files" {
  account_id  = var.cloudflare_account_id
  bucket_name = cloudflare_r2_bucket.files.name
  rules = [{
    allowed = {
      origins = var.cors_origins
      methods = ["GET", "PUT"]
      headers = ["content-type"]
    }
    max_age_seconds = 3600
  }]
}

resource "cloudflare_r2_bucket" "backup" {
  account_id = var.cloudflare_account_id
  name       = "${local.name}-backup"
  location   = "apac"
}
