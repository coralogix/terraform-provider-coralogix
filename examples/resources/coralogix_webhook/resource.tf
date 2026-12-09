terraform {
  required_providers {
    coralogix = {
      version = "~> 3.0"
      source  = "coralogix/coralogix"
    }
  }
}

provider "coralogix" {
  #api_key = "<add your api key here or add env variable CORALOGIX_API_KEY>"
  #env = "<add the environment you want to work at or add env variable CORALOGIX_ENV>"
}

# A secret comes in through a variable that is both sensitive and ephemeral.
# sensitive hides the value in the plan and apply output.
# ephemeral keeps it out of the state and out of the saved plan file.
# Terraform lets an ephemeral value feed a write-only attribute only, such as headers_wo.
# Set the value with the environment variable TF_VAR_<name>.
variable "custom_webhook_token" {
  type      = string
  sensitive = true
  ephemeral = true
}

variable "pagerduty_service_key" {
  type      = string
  sensitive = true
  ephemeral = true
}

variable "slack_webhook_url" {
  type      = string
  sensitive = true
  ephemeral = true
}

variable "jira_api_token" {
  type      = string
  sensitive = true
  ephemeral = true
}

resource "coralogix_webhook" "slack_webhook" {
  name = "slack-webhook"
  slack = {
    digests = {
      flow_anomalies = { is_active = true }
      # Kept but switched off, as the Coralogix UI can store it.
      data_usage = { is_active = false }
    }
    url = "https://join.slack.com/example"
    attachments = [{
      type   = "metric_snapshot"
      active = true
    }]
  }
}

resource "coralogix_webhook" "slack_webhook_secret_url" {
  name = "slack-webhook-secret-url"
  slack = {
    digests = {
      flow_anomalies = { is_active = true }
    }
    # A URL that carries a secret goes in url_wo rather than url: Terraform sends it
    # to Coralogix and never writes it to state.
    # Increment url_wo_version to send a rotated URL.
    url_wo         = var.slack_webhook_url
    url_wo_version = 1
  }
}

resource "coralogix_webhook" "custom_webhook" {
  name = "custom-webhook"
  custom = {
    method  = "post"
    headers = { "Content-Type" : "application/json" }
    url     = "https://example-url.com/"
    # A header carrying a secret goes here rather than in headers: Terraform
    # sends these values to Coralogix and never writes them to state.
    # Increment the matching version to send a rotated secret.
    headers_wo          = { "Authorization" : "Bearer ${var.custom_webhook_token}" }
    headers_wo_versions = { "Authorization" : 1 }
  }
}

resource "coralogix_webhook" "pager_duty_webhook" {
  name = "pagerduty-webhook"
  pager_duty = {
    service_key_wo         = var.pagerduty_service_key
    service_key_wo_version = 1
  }
}

resource "coralogix_webhook" "email_group_webhook" {
  name = "email-group-webhook"
  email_group = {
    emails = ["user@example.com"]
  }
}

resource "coralogix_webhook" "microsoft_teams_webhook" {
  name = "microsoft-teams-webhook"
  microsoft_teams_workflow = {
    url = "https://example-url.com/"
  }
}

resource "coralogix_webhook" "jira_webhook" {
  name = "jira-webhook"
  jira = {
    api_token_wo         = var.jira_api_token
    api_token_wo_version = 1
    email                = "example@coralogix.com"
    project_key          = "project-key"
    url                  = "https://coralogix.atlassian.net/jira/your-work"
  }
}

resource "coralogix_webhook" "opsgenie_webhook" {
  name = "opsgenie-webhook"
  opsgenie = {
    url = "https://example-url.com/"
  }
}

resource "coralogix_webhook" "demisto_webhook" {
  name = "demisto-webhook"
  demisto = {
    url = "https://example-url.com/"
  }
}

resource "coralogix_webhook" "sendlog_webhook" {
  name    = "sendlog-webhook"
  sendlog = {}
}

resource "coralogix_webhook" "event_bridge_webhook" {
  name = "event_bridge_webhook"
  event_bridge = {
    event_bus_arn = "arn:aws:events:us-east-1:123456789012:event-bus/default"
    detail        = "example_detail"
    detail_type   = "example_detail_type"
    source        = "example_source"
    role_name     = "example_role_name"
  }
}

resource "coralogix_webhook" "ibm_event_notifications_webhook" {
  name = "ibm_event_notifications_webhook"
  ibm_event_notifications = {
    event_notifications_instance_id = "00000000-0000-0000-0000-000000000000"
    region_id                       = "us-south"
    source_id                       = "example_source_id"
    source_name                     = "coralogix"
    endpoint_type                   = "default_or_public"
  }
}

//example of how to use webhooks that was created via terraform
resource "coralogix_alert" "alert_with_webhook" {
  name        = "alert example with webhook"
  description = "Example of logs_immediate alert from terraform"
  priority    = "P2"

  notification_group {
    webhooks_settings {
      integration_id = coralogix_webhook.slack_webhook.external_id
    }
  }

  type_definition = {
    logs_immediate = {
      logs_filter = {
        simple_filter = {
          lucene_query = "message:\"error\""
        }
      }
    }
  }
}
