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

resource "google_artifact_registry_repository" "images" {
  project                = var.project_id
  location               = var.region
  repository_id          = var.ar_repository
  description            = "Container image for simple-server"
  cleanup_policy_dry_run = true
  format                 = "DOCKER"

  cleanup_policies {
    action = "DELETE"
    id     = "simple-webser-cleanup-policy"

    condition {
      older_than = "1296000s"
      tag_state  = "ANY"
    }
  }

  docker_config {
    immutable_tags = false
  }

  depends_on = [google_project_service.enabled_apis]
}

locals {
  image_registry = format(
    "%s-docker.pkg.dev/%s/%s",
    var.region,
    var.project_id,
    google_artifact_registry_repository.images.repository_id
  )

  credential_address = format(
    "%s:443",
    trimprefix(google_cloud_run_v2_service.credential.uri, "https://")
  )

  runtime_secret_access = {
    credential_connection_string = {
      secret_id             = "connection-string"
      service_account_email = var.credential_runtime_sa_email
    }
    registration_jwt = {
      secret_id             = "jwt-secret"
      service_account_email = var.registration_runtime_sa_email
    }
    registration_temporal_api_key = {
      secret_id             = "temporal-api-key"
      service_account_email = var.registration_runtime_sa_email
    }
    registration_temporal_address = {
      secret_id             = "temporal-address"
      service_account_email = var.registration_runtime_sa_email
    }
    registration_temporal_namespace = {
      secret_id             = "temporal-namespace"
      service_account_email = var.registration_runtime_sa_email
    }
    worker_temporal_api_key = {
      secret_id             = "temporal-api-key"
      service_account_email = var.worker_runtime_sa_email
    }
    worker_temporal_address = {
      secret_id             = "temporal-address"
      service_account_email = var.worker_runtime_sa_email
    }
    worker_temporal_namespace = {
      secret_id             = "temporal-namespace"
      service_account_email = var.worker_runtime_sa_email
    }
  }
}

resource "google_secret_manager_secret_iam_member" "runtime_access" {
  for_each = local.runtime_secret_access

  project   = var.project_id
  secret_id = "projects/${var.project_id}/secrets/${each.value.secret_id}"
  role      = "roles/secretmanager.secretAccessor"
  member    = "serviceAccount:${each.value.service_account_email}"
}

resource "google_cloud_run_v2_service" "credential" {
  client              = "gcloud"
  name                = var.credential_service_name
  location            = var.region
  ingress             = "INGRESS_TRAFFIC_INTERNAL_ONLY"
  deletion_protection = true

  scaling {
    manual_instance_count = 0
    min_instance_count    = 0
  }

  template {
    service_account = var.credential_runtime_sa_email

    containers {
      image = "${local.image_registry}/credential:${var.image_tag}"
      name  = "credential-1"

      ports {
        name           = "h2c"
        container_port = 50051
      }

      env {
        name = "CONNECTION_STRING"

        value_source {
          secret_key_ref {
            secret  = "connection-string"
            version = "latest"
          }
        }
      }

      env {
        name  = "CREDENTIAL_TLS"
        value = "true"
      }
      env {
        name = "JWT_SECRET"
        value_source {
          secret_key_ref {
            secret  = "jwt-secret"
            version = "latest"
          }
        }
      }
      env {
        name  = "TEMPORAL_ADDRESS"
        value = "quickstart-pchubo88-b71491e0.mzyjz.tmprl.cloud:7233"
      }
      env {
        name = "TEMPORAL_API_KEY"
        value_source {
          secret_key_ref {
            secret  = "temporal-api-key"
            version = "latest"
          }
        }
      }
      env {
        name  = "TEMPORAL_NAMESPACE"
        value = "quickstart-pchubo88-b71491e0.mzyjz"
      }

      volume_mounts {
        mount_path = "/cloudsql"
        name       = "cloudsql"
      }

    }

    volumes {
      name = "cloudsql"

      cloud_sql_instance {
        instances = [
          var.sql_instance
        ]
      }
    }
  }
  depends_on = [
    google_project_service.project_service,
    google_project_service.enabled_apis,
    google_secret_manager_secret_iam_member.runtime_access
  ]
}


resource "google_cloud_run_v2_service" "registration" {
  client               = "gcloud"
  name                 = var.registration_service_name
  location             = var.region
  ingress              = "INGRESS_TRAFFIC_ALL"
  deletion_protection  = false
  invoker_iam_disabled = true

  scaling {
    manual_instance_count = 1
    min_instance_count    = 0
    scaling_mode          = "MANUAL"
  }

  template {
    service_account = var.registration_runtime_sa_email

    containers {
      image = "${local.image_registry}/registration:${var.image_tag}"
      name  = "registration-1"

      ports {
        container_port = 8080
      }

      env {
        name  = "CREDENTIAL_TLS"
        value = "true"
      }

      env {
        name  = "CREDENTIAL_ADDRESS"
        value = local.credential_address
      }


      env {
        name = "JWT_SECRET"

        value_source {
          secret_key_ref {
            secret  = "jwt-secret"
            version = "latest"
          }
        }
      }

      env {
        name = "TEMPORAL_API_KEY"

        value_source {
          secret_key_ref {
            secret  = "temporal-api-key"
            version = "latest"
          }
        }
      }

      env {
        name = "TEMPORAL_ADDRESS"

        value_source {
          secret_key_ref {
            secret  = "temporal-address"
            version = "latest"
          }
        }
      }

      env {
        name = "TEMPORAL_NAMESPACE"

        value_source {
          secret_key_ref {
            secret  = "temporal-namespace"
            version = "latest"
          }
        }
      }
    }
  }

  depends_on = [
    google_project_service.enabled_apis,
    google_project_service.project_service,
    google_secret_manager_secret_iam_member.runtime_access
  ]
}

resource "google_cloud_run_v2_service_iam_member" "registration_public" {
  project  = var.project_id
  location = var.region
  name     = google_cloud_run_v2_service.registration.name
  role     = "roles/run.invoker"
  member   = "allUsers"
}

resource "google_cloud_run_v2_service_iam_member" "credential_registration_invoker" {
  project  = var.project_id
  location = var.region
  name     = google_cloud_run_v2_service.credential.name
  role     = "roles/run.invoker"
  member   = "serviceAccount:${var.registration_runtime_sa_email}"
}

resource "google_cloud_run_v2_service_iam_member" "credential_worker_invoker" {
  project  = var.project_id
  location = var.region
  name     = google_cloud_run_v2_service.credential.name
  role     = "roles/run.invoker"
  member   = "serviceAccount:${var.worker_runtime_sa_email}"
}

resource "google_cloud_run_v2_worker_pool" "temporal" {
  name                = var.worker_pool_name
  location            = var.region
  launch_stage        = "GA"
  deletion_protection = false
  client              = "gcloud"

  scaling {
    scaling_mode          = "MANUAL"
    manual_instance_count = var.worker_instances
  }

  template {
    service_account = var.worker_runtime_sa_email

    containers {
      image = "${local.image_registry}/worker:${var.image_tag}"
      name  = "worker-1"

      env {
        name  = "CREDENTIAL_ADDRESS"
        value = local.credential_address
      }

      env {
        name  = "CREDENTIAL_TLS"
        value = "true"
      }

      env {
        name = "TEMPORAL_API_KEY"

        value_source {
          secret_key_ref {
            secret  = "temporal-api-key"
            version = "latest"
          }
        }
      }

      env {
        name = "TEMPORAL_ADDRESS"

        value_source {
          secret_key_ref {
            secret  = "temporal-address"
            version = "latest"
          }
        }
      }

      env {
        name = "TEMPORAL_NAMESPACE"

        value_source {
          secret_key_ref {
            secret  = "temporal-namespace"
            version = "latest"
          }
        }
      }
    }
  }

  depends_on = [
    google_project_service.project_service,
    google_project_service.enabled_apis,
    google_secret_manager_secret_iam_member.runtime_access,
  ]
}

