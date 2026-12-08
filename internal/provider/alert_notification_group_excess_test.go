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

package provider

import (
	"encoding/json"
	"strings"
	"testing"
)

// The additional notification groups of an alert can be set, changed, and removed, and an alert
// without them reads null.
func TestAlertNotificationGroupExcess(t *testing.T) {
	h := newAlertHarness(t)
	group := func(integrations ...string) j {
		webhooks := []any{}
		for _, id := range integrations {
			webhooks = append(webhooks, j{"integration_id": id})
		}
		return j{"webhooks_settings": webhooks}
	}

	state := h.Apply("create without groups", h.null(), alertLogsImmediate("tf excess"))
	excessStep(t, h)
	if got := attrOf(t, toJSON(state), "notification_group_excess"); got != nil {
		t.Fatalf("notification_group_excess = %v, want null", got)
	}

	state = h.Apply("add two groups", state, alertLogsImmediate("tf excess", j{"notification_group_excess": []any{group("17"), group("18")}}))
	step := excessStep(t, h)
	if body := alertWriteBody(t, step); !strings.Contains(body, `"notificationGroupExcess":[`) || !strings.Contains(body, `"integrationId":18`) {
		t.Fatalf("the update sent %s", body)
	}
	if groups, _ := attrOf(t, toJSON(state), "notification_group_excess").([]any); len(groups) != 2 {
		t.Fatalf("notification_group_excess = %v, want two groups", groups)
	}

	state = h.Apply("change one group", state, alertLogsImmediate("tf excess", j{"notification_group_excess": []any{group("17", "18")}}))
	excessStep(t, h)
	if groups, _ := attrOf(t, toJSON(state), "notification_group_excess").([]any); len(groups) != 1 {
		t.Fatalf("notification_group_excess = %v, want one group", groups)
	}

	state = h.Apply("remove the groups", state, alertLogsImmediate("tf excess"))
	step = excessStep(t, h)
	if body := alertWriteBody(t, step); strings.Contains(body, `"notificationGroupExcess":[{`) {
		t.Fatalf("the update still sent groups: %s", body)
	}
	if got := attrOf(t, toJSON(state), "notification_group_excess"); got != nil {
		t.Fatalf("notification_group_excess = %v, want null", got)
	}

	if diags := h.validate(h.config(alertLogsImmediate("tf excess", j{"notification_group_excess": []any{}}))); !hasError(diags) {
		t.Fatal("an empty notification_group_excess passes validation")
	}
}

// excessStep is lastStep that allows the deprecation warning of notification_group_excess.
func excessStep(t *testing.T, h *grHarness) grStep {
	t.Helper()
	step := h.steps[len(h.steps)-1]
	for _, diags := range [][]string{step.ValidateDiags, step.PlanDiags, step.ApplyDiags} {
		for _, d := range diags {
			if !strings.Contains(d, "The Coralogix API deprecates this attribute") {
				t.Fatalf("%s: diagnostic %s", step.Step, d)
			}
		}
	}
	if len(step.Inconsistent) != 0 {
		t.Fatalf("%s: inconsistent result at %v", step.Step, step.Inconsistent)
	}
	if step.ReplanEmpty != nil && !*step.ReplanEmpty {
		t.Fatalf("%s: the next plan changes %v", step.Step, step.ReplanDiff)
	}
	return step
}

// alertWriteBody returns the body of the write request of the step as JSON.
func alertWriteBody(t *testing.T, step grStep) string {
	t.Helper()
	for _, request := range step.Requests {
		if request.Method == "POST" || request.Method == "PUT" {
			raw, _ := json.Marshal(request.Body)
			return string(raw)
		}
	}
	t.Fatalf("%s sent no write request: %v", step.Step, step.Requests)
	return ""
}
