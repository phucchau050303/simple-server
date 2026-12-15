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


variable "ar_repository" {
  type = string
}

variable "image_tag" {
  description = "Image tag already pushed to Artifact Registry, usually the Git commit SHA"
  type        = string
}

variable "credential_service_name" {
  type = string
}

variable "registration_service_name" {
  type = string
}

variable "worker_pool_name" {
  type = string
}

variable "credential_runtime_sa_email" {
  type = string
}

variable "registration_runtime_sa_email" {
  type = string
}

variable "worker_runtime_sa_email" {
  type = string
}

variable "worker_instances" {
  type    = number
  default = 1
}

variable "sql_instance" {
  type = string
}