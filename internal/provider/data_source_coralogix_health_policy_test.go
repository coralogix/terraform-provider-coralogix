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
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

const (
	healthPolicyDataSourceName = "data.coralogix_health_policy.test"
	healthPolicyResourceType   = "k8s_cluster_name:k8s_deployment_name:k8s_namespace_name"
)

// The policy is built in, so the test creates nothing: every account has it, under another ID.
func TestAccCoralogixDataSourceHealthPolicy(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testHealthPolicyDataSource("Pod CPU utilization high"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestMatchResourceAttr(healthPolicyDataSourceName, "id",
						regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)),
					resource.TestCheckResourceAttr(healthPolicyDataSourceName, "name", "Pod CPU utilization high"),
					resource.TestCheckResourceAttr(healthPolicyDataSourceName, "resource_type", healthPolicyResourceType),
					resource.TestCheckResourceAttr(healthPolicyDataSourceName, "semantic_key", "cpu_utilization_threshold"),
					resource.TestCheckResourceAttr(healthPolicyDataSourceName, "threshold_unit", "THRESHOLD_UNIT_RATIO"),
				),
			},
			{
				Config:      testHealthPolicyDataSource("No such built-in policy"),
				ExpectError: regexp.MustCompile(`no built-in health policy has the name`),
			},
		},
	})
}

func testHealthPolicyDataSource(name string) string {
	return `
data "coralogix_health_policy" "test" {
  name          = "` + name + `"
  resource_type = "` + healthPolicyResourceType + `"
}
`
}
