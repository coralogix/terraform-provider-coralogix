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
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

const slackDigestURL = "https://example.com/slack"

// seedSlackDigests stores a Slack webhook as the Coralogix UI makes it, with the given digests.
func seedSlackDigests(h *grHarness, id string, digests []any) {
	fake := h.api.(*webhookFake)
	fake.mu.Lock()
	defer fake.mu.Unlock()
	fake.seq++
	fake.webhooks[id] = fake.record(id, fake.seq, map[string]any{
		"name": "ui slack", "type": "SLACK", "url": slackDigestURL,
		"slack": map[string]any{"digests": digests},
	})
}

func slackConfig(name string, slack j) j {
	slack["url"] = slackDigestURL
	return j{"name": name, "slack": slack}
}

// sentDigests returns the digests of the write request of a step as "type=active" texts, sorted.
func sentDigests(t *testing.T, step grStep) []string {
	t.Helper()
	slack, _ := webhookRequestData(t, step)["slack"].(map[string]any)
	digests, found := slack["digests"].([]any)
	if !found {
		t.Fatalf("%s sent no digests: %v", step.Step, slack)
	}
	out := []string{}
	for _, item := range digests {
		digest, _ := item.(map[string]any)
		active, _ := digest["isActive"].(bool)
		text := digest["type"].(string) + "=off"
		if active {
			text = digest["type"].(string) + "=on"
		}
		out = append(out, text)
	}
	sort.Strings(out)
	return out
}

func wantSet(t *testing.T, state tftypes.Value, attr string, want ...string) {
	t.Helper()
	got := []string{}
	value := armState(t, state, "slack")[attr]
	if value == nil {
		if want == nil {
			return
		}
		t.Fatalf("slack.%s is null, want %v", attr, want)
	}
	if want == nil {
		t.Fatalf("slack.%s = %v, want null", attr, value)
	}
	for _, item := range value.([]any) {
		got = append(got, item.(string))
	}
	sort.Strings(got)
	sort.Strings(want)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("slack.%s = %v, want %v", attr, got, want)
	}
}

func wantDigests(t *testing.T, step grStep, want ...string) {
	t.Helper()
	got := sentDigests(t, step)
	sort.Strings(want)
	if want == nil {
		want = []string{}
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%s sent digests %v, want %v", step.Step, got, want)
	}
}

func wantNoChange(t *testing.T, h *grHarness) {
	t.Helper()
	step := h.steps[len(h.steps)-1]
	if !step.NoChange {
		t.Fatalf("%s: the plan changes the webhook: diags=%v plan=%v", step.Step, step.PlanDiags, step.Plan)
	}
}

// A Slack webhook made in the UI with a switched-off notification imports with it in
// notify_on_inactive. Both a configuration that names it and one that leaves the attribute out plan
// no change, and an update of another attribute keeps the notification switched off.
func TestWebhookSlackInactiveDigestImport(t *testing.T) {
	h := newWebhookHarness(t)
	seedSlackDigests(h, "slack-1", []any{
		map[string]any{"type": "DATA_USAGE", "isActive": true},
		// proto3 leaves a false isActive out of the response.
		map[string]any{"type": "FLOW_ANOMALIES"},
	})
	state := h.Import("import", "slack-1")
	wantSet(t, state, "notify_on", "data_usage")
	wantSet(t, state, "notify_on_inactive", "flow_anomalies")

	h.Apply("plan without notify_on_inactive", state, slackConfig("ui slack", j{"notify_on": []any{"data_usage"}}))
	wantNoChange(t, h)
	h.Apply("plan with notify_on_inactive", state, slackConfig("ui slack", j{"notify_on": []any{"data_usage"}, "notify_on_inactive": []any{"flow_anomalies"}}))
	wantNoChange(t, h)

	state = h.Apply("rename", state, slackConfig("renamed", j{"notify_on": []any{"data_usage"}}))
	wantDigests(t, lastStep(t, h), "DATA_USAGE=on", "FLOW_ANOMALIES=off")
	wantSet(t, state, "notify_on_inactive", "flow_anomalies")

	h.ReadDataSource("data source", j{"id": "slack-1"})
	read := lastStep(t, h)
	if got := attrOf(t, read.State, "slack", "notify_on_inactive"); !reflect.DeepEqual(got, []any{"flow_anomalies"}) {
		t.Fatalf("the data source reads notify_on_inactive %v", got)
	}

	// A webhook whose only notification is switched off keeps notify_on null, as the released resource read it.
	seedSlackDigests(h, "slack-2", []any{map[string]any{"type": "SPIKE_ANOMALIES", "isActive": false}})
	state = h.Import("import switched off only", "slack-2")
	wantSet(t, state, "notify_on")
	wantSet(t, state, "notify_on_inactive", "spike_anomalies")
	h.Apply("plan switched off only", state, slackConfig("ui slack", j{}))
	wantNoChange(t, h)
}

// notify_on_inactive can be set, changed, moved to notify_on, kept by leaving it out, and cleared
// with []. Each apply plans no change afterwards.
func TestWebhookSlackInactiveDigestLifecycle(t *testing.T) {
	h := newWebhookHarness(t)

	state := h.Apply("create as released", h.null(), slackConfig("slack", j{"notify_on": []any{"data_usage"}}))
	wantDigests(t, lastStep(t, h), "DATA_USAGE=on")
	wantSet(t, state, "notify_on_inactive", []string{}...)

	state = h.Apply("set", state, slackConfig("slack", j{"notify_on": []any{"data_usage"}, "notify_on_inactive": []any{"flow_anomalies"}}))
	wantDigests(t, lastStep(t, h), "DATA_USAGE=on", "FLOW_ANOMALIES=off")
	wantSet(t, state, "notify_on_inactive", "flow_anomalies")

	state = h.Apply("change", state, slackConfig("slack", j{"notify_on": []any{"data_usage"}, "notify_on_inactive": []any{"spike_anomalies", "error_and_critical_logs"}}))
	wantDigests(t, lastStep(t, h), "DATA_USAGE=on", "ERROR_AND_CRITICAL_LOGS=off", "SPIKE_ANOMALIES=off")

	// Left out of the configuration, the switched-off notifications stay, except one that notify_on switches on.
	state = h.Apply("switch one on and leave the attribute out", state, slackConfig("slack", j{"notify_on": []any{"data_usage", "spike_anomalies"}}))
	step := lastStep(t, h)
	wantDigests(t, step, "DATA_USAGE=on", "ERROR_AND_CRITICAL_LOGS=off", "SPIKE_ANOMALIES=on")
	wantSet(t, state, "notify_on_inactive", "error_and_critical_logs")
	if plan := attrOf(t, step.Plan, "slack", "notify_on_inactive"); !reflect.DeepEqual(plan, []any{"error_and_critical_logs"}) {
		t.Fatalf("the plan has notify_on_inactive %v, want the state value without spike_anomalies", plan)
	}

	state = h.Apply("rename keeps them", state, slackConfig("slack renamed", j{"notify_on": []any{"data_usage", "spike_anomalies"}}))
	wantDigests(t, lastStep(t, h), "DATA_USAGE=on", "ERROR_AND_CRITICAL_LOGS=off", "SPIKE_ANOMALIES=on")

	state = h.Apply("clear", state, slackConfig("slack renamed", j{"notify_on": []any{"data_usage", "spike_anomalies"}, "notify_on_inactive": []any{}}))
	wantDigests(t, lastStep(t, h), "DATA_USAGE=on", "SPIKE_ANOMALIES=on")
	wantSet(t, state, "notify_on_inactive", []string{}...)

	h.Apply("plan without the attribute after clearing", state, slackConfig("slack renamed", j{"notify_on": []any{"data_usage", "spike_anomalies"}}))
	wantNoChange(t, h)

	// A new webhook can start with switched-off notifications only.
	state = h.Apply("create switched off", h.null(), slackConfig("slack 2", j{"notify_on_inactive": []any{"flow_anomalies"}}))
	wantDigests(t, lastStep(t, h), "FLOW_ANOMALIES=off")
	wantSet(t, state, "notify_on")
	wantSet(t, state, "notify_on_inactive", "flow_anomalies")
}

// State that the released provider wrote has no notify_on_inactive. A refresh reads it, and the
// released configuration plans no change, also when the UI switched a notification off meanwhile.
func TestWebhookSlackInactiveDigestUpgrade(t *testing.T) {
	h := newWebhookHarness(t)
	seedSlackDigests(h, "slack-1", []any{
		map[string]any{"type": "DATA_USAGE", "isActive": true},
		map[string]any{"type": "FLOW_ANOMALIES", "isActive": false},
	})
	released := `{"id":"slack-1","name":"ui slack","external_id":"1","slack":{"url":"` + slackDigestURL +
		`","notify_on":["data_usage"],"attachments":null,"url_wo":null,"url_wo_version":null}}`
	state := h.UpgradeFrom("released state", 0, released)
	if step := h.steps[len(h.steps)-1]; len(step.ApplyDiags) != 0 {
		t.Fatalf("upgrade: %v", step.ApplyDiags)
	}
	wantSet(t, state, "notify_on_inactive")

	config := slackConfig("ui slack", j{"notify_on": []any{"data_usage"}})
	h.Apply("plan without refresh", state, config)
	wantNoChange(t, h)

	state = h.Refresh("refresh", state)
	wantSet(t, state, "notify_on_inactive", "flow_anomalies")
	h.Apply("plan after refresh", state, config)
	wantNoChange(t, h)
}

func TestWebhookSlackInactiveDigestValidation(t *testing.T) {
	h := newWebhookHarness(t)
	h.Validate("both", slackConfig("slack", j{"notify_on": []any{"data_usage"}, "notify_on_inactive": []any{"data_usage", "flow_anomalies"}}))
	diags := strings.Join(h.steps[len(h.steps)-1].ValidateDiags, "\n")
	if !strings.Contains(diags, "data_usage is in both notify_on and notify_on_inactive") {
		t.Fatalf("validate = %s", diags)
	}
	h.Validate("unknown name", slackConfig("slack", j{"notify_on_inactive": []any{"weekly"}}))
	if diags := h.steps[len(h.steps)-1].ValidateDiags; len(diags) == 0 {
		t.Fatal("an unknown notification validated")
	}
	h.Plan("unknown notify_on", h.null(), slackConfig("slack", j{"notify_on": unknownJSON{}, "notify_on_inactive": []any{"data_usage"}}))
	if step := h.steps[len(h.steps)-1]; len(step.ValidateDiags) != 0 || len(step.PlanDiags) != 0 {
		t.Fatalf("unknown notify_on: validate=%v plan=%v", step.ValidateDiags, step.PlanDiags)
	}
}
