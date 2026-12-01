// Copyright 2024 Coralogix Ltd.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package provider

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const caseSettingsResourceName = "coralogix_case_settings.test"

func TestAccCoralogixResourceCaseSettings(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckCaseSettingsDestroy,
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccCaseSettingsMinimalConfig(),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr(caseSettingsResourceName, "case_lifecycle.kpi"),
					resource.TestCheckResourceAttrSet(caseSettingsResourceName, "case_lifecycle.auto_close.post_resolution_period"),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				Config: testAccCaseSettingsConfig("24h", "INDICATOR_PRIORITY_P1"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(caseSettingsResourceName, "id"),
					resource.TestCheckResourceAttrSet(caseSettingsResourceName, "create_time"),
					resource.TestCheckResourceAttr(caseSettingsResourceName, "name", "terraform acceptance case settings"),
					resource.TestCheckResourceAttr(caseSettingsResourceName, "global_indicator_settings.enabled", "true"),
					resource.TestCheckResourceAttr(caseSettingsResourceName, "global_indicator_settings.filtering_conditions.#", "1"),
					resource.TestCheckResourceAttr(caseSettingsResourceName, "global_indicator_settings.filtering_conditions.0.priorities.#", "1"),
					resource.TestCheckTypeSetElemAttr(caseSettingsResourceName, "global_indicator_settings.filtering_conditions.0.priorities.*", "INDICATOR_PRIORITY_P1"),
					resource.TestCheckResourceAttr(caseSettingsResourceName, "case_lifecycle.alert_suppression_strategy", "ALERT_SUPPRESSION_STRATEGY_IGNORE"),
					resource.TestCheckResourceAttr(caseSettingsResourceName, "case_lifecycle.auto_resolve.enabled", "true"),
					resource.TestCheckResourceAttr(caseSettingsResourceName, "case_lifecycle.auto_resolve.inactive_period", "24h"),
					resource.TestCheckResourceAttr(caseSettingsResourceName, "case_lifecycle.suppression_period", "10m"),
					resource.TestCheckResourceAttr(caseSettingsResourceName, "case_lifecycle.kpi.thresholds.#", "2"),
					resource.TestCheckResourceAttr(caseSettingsResourceName, "case_lifecycle.kpi.thresholds.0.type", "KPI_TYPE_TIME_TO_RESOLVE"),
					resource.TestCheckResourceAttr(caseSettingsResourceName, "case_lifecycle.kpi.thresholds.1.type", "KPI_TYPE_TIME_TO_ACKNOWLEDGE"),
					resource.TestCheckResourceAttrPair("data.coralogix_case_settings.test", "id", caseSettingsResourceName, "id"),
					resource.TestCheckResourceAttr("data.coralogix_case_settings.test", "case_lifecycle.auto_resolve.inactive_period", "86400s"),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				Config: testAccCaseSettingsConfig("48h", "INDICATOR_PRIORITY_P2"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(caseSettingsResourceName, "case_lifecycle.auto_resolve.inactive_period", "48h"),
					resource.TestCheckTypeSetElemAttr(caseSettingsResourceName, "global_indicator_settings.filtering_conditions.0.priorities.*", "INDICATOR_PRIORITY_P2"),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply:             []plancheck.PlanCheck{plancheck.ExpectResourceAction(caseSettingsResourceName, plancheck.ResourceActionUpdate)},
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				Config: testAccCaseSettingsMinimalConfig(),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(caseSettingsResourceName, "case_lifecycle.auto_resolve.enabled", "false"),
					resource.TestCheckResourceAttr(caseSettingsResourceName, "case_lifecycle.auto_resolve.inactive_period", "1h"),
					resource.TestCheckResourceAttrSet(caseSettingsResourceName, "case_lifecycle.auto_close.post_resolution_period"),
					resource.TestCheckResourceAttr(caseSettingsResourceName, "case_lifecycle.suppression_period", "1h"),
					resource.TestCheckResourceAttr(caseSettingsResourceName, "case_lifecycle.resolution_snooze_period", "5m"),
					resource.TestCheckResourceAttr(caseSettingsResourceName, "case_lifecycle.alert_suppression_strategy", "ALERT_SUPPRESSION_STRATEGY_CREATE_CASE"),
					resource.TestCheckNoResourceAttr(caseSettingsResourceName, "case_lifecycle.kpi"),
					resource.TestCheckNoResourceAttr(caseSettingsResourceName, "global_indicator_settings.filtering_conditions"),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply:             []plancheck.PlanCheck{plancheck.ExpectResourceAction(caseSettingsResourceName, plancheck.ResourceActionUpdate)},
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				Config: testAccCaseSettingsConfig("48h", "INDICATOR_PRIORITY_P2"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				ResourceName:      caseSettingsResourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"case_lifecycle.auto_resolve.inactive_period",
					"case_lifecycle.suppression_period",
					"case_lifecycle.auto_close.post_resolution_period",
					"case_lifecycle.kpi.thresholds.0.threshold",
					"case_lifecycle.kpi.thresholds.1.threshold",
				},
			},
		},
	})
}

func testAccCheckCaseSettingsDestroy(s *terraform.State) error {
	clients, err := testAccNewClientSet()
	if err != nil {
		return err
	}
	client := clients.CaseSettings()
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "coralogix_case_settings" {
			continue
		}
		_, httpResponse, err := client.CaseSettingsServiceGetCaseSettings(context.TODO(), rs.Primary.ID).Execute()
		if err == nil {
			return fmt.Errorf("case settings %s still exists", rs.Primary.ID)
		}
		if httpResponse == nil || httpResponse.StatusCode != http.StatusNotFound {
			return fmt.Errorf("checking case settings %s: %w", rs.Primary.ID, err)
		}
	}
	return nil
}

func testAccCaseSettingsConfig(inactivePeriod, priority string) string {
	return fmt.Sprintf(`
resource "coralogix_case_settings" "test" {
  name = "terraform acceptance case settings"
  global_indicator_settings = {
    enabled = true
    filtering_conditions = [
      {
        enabled    = true
        priorities = ["%[2]s"]
        entity_labels = [
          { key = "environment", value = "terraform-acceptance" }
        ]
      }
    ]
  }
  case_lifecycle = {
    suppression_period         = "10m"
    resolution_snooze_period   = "600s"
    alert_suppression_strategy = "ALERT_SUPPRESSION_STRATEGY_IGNORE"
    auto_resolve = {
      enabled         = true
      inactive_period = "%[1]s"
    }
    auto_close = {
      post_resolution_period = "168h"
    }
    kpi = {
      thresholds = [
        {
          enabled   = true
          priority  = "CASE_PRIORITY_P2"
          type      = "KPI_TYPE_TIME_TO_RESOLVE"
          threshold = "4h"
        },
        {
          enabled   = true
          priority  = "CASE_PRIORITY_P1"
          type      = "KPI_TYPE_TIME_TO_ACKNOWLEDGE"
          threshold = "5m"
        }
      ]
    }
  }
}

data "coralogix_case_settings" "test" {
  id = coralogix_case_settings.test.id
}
`, inactivePeriod, priority)
}

func testAccCaseSettingsMinimalConfig() string {
	return `
resource "coralogix_case_settings" "test" {
  name = "terraform acceptance case settings"
  global_indicator_settings = {
    enabled = true
  }
  case_lifecycle = {
    suppression_period         = "1h"
    resolution_snooze_period   = "5m"
    alert_suppression_strategy = "ALERT_SUPPRESSION_STRATEGY_CREATE_CASE"
    auto_resolve = {
      inactive_period = "1h"
    }
  }
}
`
}
