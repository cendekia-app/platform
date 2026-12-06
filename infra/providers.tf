provider "google" {
  project = local.gcp_project
  region  = var.region
}

# Tokens come from the environment: NEON_API_KEY and CLOUDFLARE_API_TOKEN.
provider "neon" {}

provider "cloudflare" {}
