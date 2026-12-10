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

resource "coralogix_preset" "generic_https_example" {
  id                = "generic_https_example"
  name              = "generic_https example"
  description       = "generic_https preset example"
  entity_type       = "alerts"
  connector_type    = "generic_https"
  parent_id         = "preset_system_generic_https_alerts_empty"
  attachment_config = "ENABLED"
  config_overrides = [
    {
      condition_type = {
        match_entity_type_and_sub_type = {
          entity_sub_type = "logsImmediateResolved"
        }
      }
      message_config = {
        fields = [
          {
            field_name = "headers"
            template   = "{}"
          },
          {
            field_name = "body"
            template   = "{ \"groupingKey\": \"{{alert.groupingKey}}\", \"status\": \"{{alert.status}}\", \"groups\": \"{{alert.groups}}\" }"
          }
        ]
      }
    }
  ]
}

# A template that holds a credential goes in config_overrides_templates_wo, keyed by
# "<index>.<field_name>". Terraform sends it and never writes it to state. Requires Terraform 1.11.
# The secret comes in through a variable that is both sensitive and ephemeral. Set it with the
# environment variable TF_VAR_preset_headers.
variable "preset_headers" {
  type      = string
  sensitive = true
  ephemeral = true
}

resource "coralogix_preset" "generic_https_secret_headers_example" {
  name           = "generic_https secret headers example"
  entity_type    = "alerts"
  connector_type = "generic_https"
  parent_id      = "preset_system_generic_https_alerts_empty"
  config_overrides = [
    {
      condition_type = {
        match_entity_type = {}
      }
      message_config = {
        fields = [
          {
            field_name = "body"
            template   = "{ \"status\": \"{{alert.status}}\" }"
          }
        ]
      }
    }
  ]
  config_overrides_templates_wo = {
    "0.headers" = var.preset_headers
  }
  config_overrides_templates_wo_versions = {
    "0.headers" = 1 # increment to send a new value
  }
}

resource "coralogix_preset" "slack_example" {
  id             = "slack_example"
  name           = "slack example"
  description    = "slack preset example"
  entity_type    = "alerts"
  connector_type = "slack"
  parent_id      = "preset_system_slack_alerts_basic"
  config_overrides = [
    {
      condition_type = {
        match_entity_type_and_sub_type = {
          entity_sub_type = "logsImmediateResolved"
        }
      }
      message_config = {
        fields = [
          {
            field_name = "title"
            template   = "{{alert.status}} {{alertDef.priority}} - {{alertDef.name}}"
          },
          {
            field_name = "description"
            template   = "{{alertDef.description}}"
          }
        ]
      }
    }
  ]
}

resource "coralogix_preset" "pagerduty_example" {
  id             = "pagerduty_example"
  name           = "pagerduty example"
  description    = "pagerduty preset example"
  entity_type    = "alerts"
  connector_type = "pagerduty"
  parent_id      = "preset_system_pagerduty_alerts_basic"
  config_overrides = [
    {
      condition_type = {
        match_entity_type = {
        }
      }
      message_config = {
        fields = [
          {
            field_name = "summary"
            template   = "{{ alertDef.description }}"
          },
          {
            field_name = "severity"
            template   = <<EOF
            {% if alert.highestPriority | default(value = alertDef.priority) == 'P1' %}
            critical
            {% elif alert.highestPriority | default(value = alertDef.priority) == 'P2' %}
            error
            {% elif alert.highestPriority | default(value = alertDef.priority) == 'P3' %}
            warning
            {% elif alert.highestPriority | default(value = alertDef.priority) == 'P4' or alert.highestPriority | default(value = alertDef.priority)  == 'P5' %}
            info
            {% else %}
            info
            {% endif %}
            EOF
          },
          {
            field_name = "timestamp"
            template   = "{{ alert.timestamp }}"
          }
        ]
      }
    }
  ]
}

resource "coralogix_preset" "email_example" {
  id             = "email_example"
  name           = "email example"
  description    = "email preset example"
  entity_type    = "alerts"
  connector_type = "email"
  parent_id      = "preset_system_email_alerts"
  config_overrides = [
    {
      payload_type = "email_default"
      condition_type = {
        match_entity_type = {}
      }
      message_config = {
        fields = [
          {
            field_name = "customSubject"
            template   = "{{ alertDef.name }}"
          },
          {
            field_name = "customContent"
            template   = "<div>content-example</div>"
          }
        ]
      }
    }
  ]
}