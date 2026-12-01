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

resource "coralogix_case_settings" "example" {
  name = "Production cases"

  global_indicator_settings = {
    enabled = true
    filtering_conditions = [
      {
        enabled    = true
        priorities = ["INDICATOR_PRIORITY_P1", "INDICATOR_PRIORITY_P2"]
        entity_labels = [
          { key = "environment", value = "production" }
        ]
      }
    ]
  }

  case_lifecycle = {
    suppression_period         = "10m"
    resolution_snooze_period   = "10m"
    alert_suppression_strategy = "ALERT_SUPPRESSION_STRATEGY_IGNORE"
    auto_resolve = {
      enabled         = true
      inactive_period = "24h"
    }
    auto_close = {
      post_resolution_period = "168h"
    }
    kpi = {
      thresholds = [
        {
          enabled   = true
          priority  = "CASE_PRIORITY_P1"
          type      = "KPI_TYPE_TIME_TO_ACKNOWLEDGE"
          threshold = "15m"
        },
        {
          enabled   = true
          priority  = "CASE_PRIORITY_P1"
          type      = "KPI_TYPE_TIME_TO_RESOLVE"
          threshold = "4h"
        }
      ]
    }
  }
}
