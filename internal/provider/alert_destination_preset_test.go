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
	"strings"
	"testing"
)

// A notification destination can leave out preset_id: the request sends no presetId, the state
// keeps it null, and the next plan is empty. A preset can then be set and removed again, and an
// import of the alert reads the destination without a preset.
func TestAlertDestinationWithoutPreset(t *testing.T) {
	h := newAlertHarness(t)
	destination := func(preset string) j {
		out := j{"connector_id": "connector-1"}
		if preset != "" {
			out["preset_id"] = preset
		}
		return out
	}
	config := func(preset string) j {
		return alertLogsImmediate("tf destination preset", j{
			"notification_group": j{"destinations": []any{destination(preset)}},
		})
	}
	presetOf := func(state any) any {
		t.Helper()
		group, _ := attrOf(t, state, "notification_group").(map[string]any)
		destinations, _ := group["destinations"].([]any)
		if len(destinations) != 1 {
			t.Fatalf("notification_group.destinations = %v, want one destination", group["destinations"])
		}
		return destinations[0].(map[string]any)["preset_id"]
	}

	state := h.Apply("create without a preset", h.null(), config(""))
	step := lastStep(t, h)
	if body := alertWriteBody(t, step); strings.Contains(body, `"presetId"`) {
		t.Fatalf("create sent a preset: %s", body)
	}
	if got := presetOf(toJSON(state)); got != nil {
		t.Fatalf("preset_id = %v, want null", got)
	}
	id, _ := attrOf(t, toJSON(state), "id").(string)

	state = h.Refresh("refresh without a preset", state)
	if got := h.steps[len(h.steps)-1].Drift; len(got) != 0 {
		t.Fatalf("refresh drift = %v", got)
	}

	state = h.Apply("set a preset", state, config("preset-1"))
	step = lastStep(t, h)
	if body := alertWriteBody(t, step); !strings.Contains(body, `"presetId":"preset-1"`) {
		t.Fatalf("the update sent %s", body)
	}
	if got := presetOf(toJSON(state)); got != "preset-1" {
		t.Fatalf("preset_id = %v, want preset-1", got)
	}

	state = h.Apply("remove the preset", state, config(""))
	step = lastStep(t, h)
	if body := alertWriteBody(t, step); strings.Contains(body, `"presetId"`) {
		t.Fatalf("the update still sent a preset: %s", body)
	}
	if got := presetOf(toJSON(state)); got != nil {
		t.Fatalf("preset_id = %v, want null", got)
	}

	imported := h.Import("import without a preset", id)
	if got := presetOf(toJSON(imported)); got != nil {
		t.Fatalf("imported preset_id = %v, want null", got)
	}
	h.Apply("plan after import", imported, config(""))
	if step := lastStep(t, h); !step.NoChange {
		t.Fatalf("the plan after import changes the alert: %v", step.Plan)
	}
}

// A destination of an additional notification group can leave out preset_id too.
func TestAlertExcessDestinationWithoutPreset(t *testing.T) {
	h := newAlertHarness(t)
	config := alertLogsImmediate("tf excess destination preset", j{
		"notification_group_excess": []any{j{"destinations": []any{j{"connector_id": "connector-1"}}}},
	})
	state := h.Apply("create without a preset", h.null(), config)
	step := excessStep(t, h)
	if step.ReplanEmpty == nil || !*step.ReplanEmpty {
		t.Fatalf("the next plan changes %v", step.ReplanDiff)
	}
	if len(step.Inconsistent) != 0 {
		t.Fatalf("inconsistent result at %v", step.Inconsistent)
	}
	if body := alertWriteBody(t, step); strings.Contains(body, `"presetId"`) {
		t.Fatalf("create sent a preset: %s", body)
	}
	groups, _ := attrOf(t, toJSON(state), "notification_group_excess").([]any)
	if len(groups) != 1 {
		t.Fatalf("notification_group_excess = %v, want one group", groups)
	}
	destinations, _ := groups[0].(map[string]any)["destinations"].([]any)
	if len(destinations) != 1 || destinations[0].(map[string]any)["preset_id"] != nil {
		t.Fatalf("destinations = %v, want one destination without a preset", destinations)
	}
}
