// Copyright 2026 Coralogix Ltd.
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

package dataplans

import (
	"math/big"
	"testing"
)

func quotaRule(entityType string, allocation float64, allocationType string) quotaRuleConfig {
	return quotaRuleConfig{entityType: entityType, allocation: big.NewFloat(allocation), allocationType: allocationType}
}

func TestValidateQuotaAllocationRulesPercentageAllocationMaximum(t *testing.T) {
	for _, allocationType := range []string{"", "percentage", "unspecified"} {
		if !validateQuotaAllocationRules([]quotaRuleConfig{quotaRule("logs", 101, allocationType)}).HasError() {
			t.Fatalf("expected percentage allocation diagnostic for allocation_type %q", allocationType)
		}
	}
}

func TestValidateQuotaAllocationRulesAllowsLockedUnitsAbovePercentageMaximum(t *testing.T) {
	if diags := validateQuotaAllocationRules([]quotaRuleConfig{quotaRule("logs", 101, "locked_units")}); diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
}

func TestValidateQuotaAllocationRulesSkipsValuesThatAreNotKnown(t *testing.T) {
	diags := validateQuotaAllocationRules([]quotaRuleConfig{{entityType: "logs"}, {allocation: big.NewFloat(50)}})
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
}

func TestValidateQuotaAllocationRulesDefersPercentageMaximumForUnknownAllocationType(t *testing.T) {
	rule := quotaRule("logs", 500, "")
	rule.allocationTypeUnknown = true
	if diags := validateQuotaAllocationRules([]quotaRuleConfig{rule}); diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
}
