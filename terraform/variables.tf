variable "project_id" {
  description = "Goodle Cloud project ID"
  type        = string
}

variable "region" {
  description = "Google Cloud region for recources"
  type        = string
  default     = "us-central1"
}

variable "gcp_services" {
  type = list(string)
  default = [
    "artifactregistry.googleapis.com",
    "sqladmin.googleapis.com",
    "compute.googleapis.com",
    "secretmanager.googleapis.com",
    "iam.googleapis.com",
  ]
}