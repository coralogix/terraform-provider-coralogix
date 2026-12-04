terraform {
  required_providers {
    coralogix = {
      source = "coralogix/coralogix"
    }
  }
}

resource "coralogix_case_settings" "example" {
  case_lifecycle = {
    alert_suppression_strategy = "ALERT_SUPPRESSION_STRATEGY_IGNORE"
    auto_close = {
      post_resolution_period = "3600s"
    }
    auto_resolve = {
      enabled         = true
      inactive_period = "3600s"
    }
    case_reactivation_settings = {
      duration = "86400s"
      enabled  = true
      mode = {
        match_labels = {
          labels = [
            {
              key    = "example-key"
              values = ["example-values"]
            },
          ]
        }
      }
    }
    kpi = {
      thresholds = [
        {
          enabled   = true
          priority  = "CASE_PRIORITY_P1"
          threshold = "300s"
          type      = "KPI_TYPE_TIME_TO_ACKNOWLEDGE"
        },
      ]
    }
    priority_escalation_settings = {
      enabled = true
      rules = [
        {
          from_priority = "CASE_PRIORITY_P2"
          period        = "36000s"
          to_priority   = "CASE_PRIORITY_P1"
        },
      ]
    }
    priority_updates_settings = {
      allowed_updates = ["CASE_PRIORITY_UPDATE_SETTING_ESCALATION"]
    }
    resolution_codes = {
      custom_codes = [
        {
          enabled = true
          label   = "example-label"
          order   = 1
        },
      ]
      default_codes = [
        { enabled = true, kind = "SYSTEM_RESOLUTION_CODE_KIND_FALSE_POSITIVE", order = 0 },
        { enabled = true, kind = "SYSTEM_RESOLUTION_CODE_KIND_THRESHOLD_ADJUSTED", order = 1 },
        { enabled = true, kind = "SYSTEM_RESOLUTION_CODE_KIND_ALERT_RENEWED", order = 2 },
        { enabled = true, kind = "SYSTEM_RESOLUTION_CODE_KIND_ROOT_CAUSE_FIXED", order = 3 },
        { enabled = true, kind = "SYSTEM_RESOLUTION_CODE_KIND_WORKAROUND", order = 4 },
        { enabled = true, kind = "SYSTEM_RESOLUTION_CODE_KIND_AUTO_RESOLVED_INACTIVITY", order = 5 },
        { enabled = true, kind = "SYSTEM_RESOLUTION_CODE_KIND_NOT_REPRODUCIBLE", order = 6 },
        { enabled = true, kind = "SYSTEM_RESOLUTION_CODE_KIND_KNOWN_ISSUE", order = 7 },
        { enabled = true, kind = "SYSTEM_RESOLUTION_CODE_KIND_ALERT_RETIRED", order = 8 },
        { enabled = true, kind = "SYSTEM_RESOLUTION_CODE_KIND_SUPPRESSION_RULE", order = 9 },
      ]
      enforcement = "RESOLUTION_CODE_ENFORCEMENT_OPTIONAL"
    }
    resolution_snooze_period = "600s"
    suppression_period       = "3600s"
  }
  case_linking_options = {
    rules = [
      {
        enabled = true
        match_labels = [
          {
            label_key = "example-label_key"
            values    = ["example-values"]
          },
        ]
        mute_child_cases = true
      },
    ]
  }
  global_indicator_settings = {
    enabled = true
    filtering_conditions = [
      {
        enabled = true
        entity_labels = {
          all = {}
        }
        priorities = {
          all = {}
        }
      },
    ]
  }
  label_overrides = {
    items = [
      {
        case_lifecycle = {
          alert_suppression_strategy = "ALERT_SUPPRESSION_STRATEGY_IGNORE"
          auto_close = {
            post_resolution_period = "3600s"
          }
          auto_resolve = {
            enabled         = true
            inactive_period = "3600s"
          }
          case_reactivation_settings = {
            duration = "86400s"
            enabled  = true
            mode = {
              match_labels = {
                labels = [
                  {
                    key    = "example-key"
                    values = ["example-values"]
                  },
                ]
              }
            }
          }
          kpi = {
            thresholds = [
              {
                enabled   = true
                priority  = "CASE_PRIORITY_P1"
                threshold = "300s"
                type      = "KPI_TYPE_TIME_TO_ACKNOWLEDGE"
              },
            ]
          }
          priority_escalation_settings = {
            enabled = true
            rules = [
              {
                from_priority = "CASE_PRIORITY_P2"
                period        = "36000s"
                to_priority   = "CASE_PRIORITY_P1"
              },
            ]
          }
          priority_updates_settings = {
            allowed_updates = ["CASE_PRIORITY_UPDATE_SETTING_ESCALATION"]
          }
          resolution_code_enforcement = "RESOLUTION_CODE_ENFORCEMENT_OPTIONAL"
          resolution_snooze_period    = "600s"
          suppression_period          = "3600s"
        }
        label = {
          key   = "example-key"
          value = "example-value"
        }
      },
    ]
  }
  name = "tf-acc-case-settings-example"
}
