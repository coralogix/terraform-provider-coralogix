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

package health_rules

import (
	"strings"
	"testing"

	healthRules "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/infrastructure_health_rules_service"
)

const (
	deploymentType = "k8s_cluster_name:k8s_deployment_name:k8s_namespace_name"
	podType        = "k8s_cluster_name:k8s_namespace_name:k8s_pod_name"
)

func TestFindHealthPolicy(t *testing.T) {
	policies := []healthRules.BuiltInHealthPolicy{
		{Id: "1", Name: "Pod CPU utilization high", ResourceType: deploymentType},
		{Id: "2", Name: "Deployment missing pods", ResourceType: deploymentType},
		// The same name on another resource type is another policy.
		{Id: "3", Name: "Pod CPU utilization high", ResourceType: podType},
		{Id: "4", Name: "Twice", ResourceType: deploymentType},
		{Id: "5", Name: "Twice", ResourceType: deploymentType},
	}

	policy, err := findHealthPolicy(policies, "Pod CPU utilization high", deploymentType)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if policy.Id != "1" {
		t.Errorf("got policy %q, want 1", policy.Id)
	}

	for name, tc := range map[string]struct{ policyName, resourceType, want string }{
		"unknown name":           {"No such policy", deploymentType, "no built-in health policy"},
		"name is case sensitive": {"pod cpu utilization high", deploymentType, "no built-in health policy"},
		"unknown resource type":  {"Deployment missing pods", podType, "no built-in health policy"},
		"two matches":            {"Twice", deploymentType, "2 built-in health policies"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := findHealthPolicy(policies, tc.policyName, tc.resourceType)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("got error %v, want one that contains %q", err, tc.want)
			}
		})
	}
}

func TestFlattenHealthPolicy(t *testing.T) {
	threshold, key, unit := 0.8, "cpu_utilization_threshold", healthRules.THRESHOLDUNIT_THRESHOLD_UNIT_RATIO
	withThreshold := flattenHealthPolicy(&healthRules.BuiltInHealthPolicy{
		Id: "1", Name: "Pod CPU utilization high", ResourceType: deploymentType, Enabled: true,
		Threshold: &threshold, SemanticKey: &key, ThresholdUnit: &unit,
	})
	if withThreshold.Threshold.ValueFloat64() != 0.8 || withThreshold.SemanticKey.ValueString() != key ||
		withThreshold.ThresholdUnit.ValueString() != "THRESHOLD_UNIT_RATIO" || !withThreshold.Enabled.ValueBool() {
		t.Errorf("unexpected model: %+v", withThreshold)
	}

	// A policy with no threshold to override has no threshold and no key.
	plain := flattenHealthPolicy(&healthRules.BuiltInHealthPolicy{Id: "2", Name: "Deployment missing pods", ResourceType: deploymentType})
	if !plain.Threshold.IsNull() || !plain.SemanticKey.IsNull() || !plain.ThresholdUnit.IsNull() || !plain.Description.IsNull() {
		t.Errorf("unexpected model: %+v", plain)
	}
}
