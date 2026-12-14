resource "google_project_service" "project_service" {
  project            = var.project_id
  service            = "run.googleapis.com"
  disable_on_destroy = false
}

resource "google_project_service" "enabled_apis" {
  for_each           = toset(var.gcp_services)
  project            = var.project_id
  service            = each.value
  disable_on_destroy = false
}