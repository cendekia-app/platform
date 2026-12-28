variable "environment" {
  description = "Environment name: development, staging or production. It also picks the Google Cloud project (main.tf)."
  type        = string
  validation {
    condition     = contains(["development", "staging", "production"], var.environment)
    error_message = "environment must be development, staging or production."
  }
}

variable "region" {
  description = "Cloud Run and Artifact Registry region (Singapore, close to Indonesia)."
  type        = string
  default     = "asia-southeast1"
}

variable "image_tag" {
  description = "Backend image tag to deploy (usually the commit SHA)."
  type        = string
  default     = "latest"
}

variable "cloudflare_account_id" {
  description = "Cloudflare account ID for R2."
  type        = string
}

variable "state_passphrase" {
  description = "OpenTofu state encryption passphrase (at least 16 characters)."
  type        = string
  sensitive   = true
}

variable "neon_history_retention_seconds" {
  description = "Neon point-in-time restore window. Neon Free allows at most 6 hours (21600)."
  type        = number
  default     = 21600
}

variable "api" {
  description = "Sizing of the api Cloud Run service. Validate with k6 before go-live."
  type = object({
    cpu           = string
    memory        = string
    concurrency   = number
    max_instances = number
  })
  default = { cpu = "1", memory = "1Gi", concurrency = 40, max_instances = 5 }
}

variable "cors_origins" {
  description = "Web origins allowed to call the api (CORS_ORIGINS), for example [\"https://cendekia.app\"]. Production needs https."
  type        = list(string)
}
