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

// sentDigests returns the digests of the write request of a step as "type=on" or "type=off", sorted.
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

// stateDigests returns slack.digests of a state as "type=on" or "type=off", sorted, or nil when
// the attribute is null.
func stateDigests(t *testing.T, state tftypes.Value) []string {
	t.Helper()
	value := armState(t, state, "slack")["digests"]
	if value == nil {
		return nil
	}
	out := []string{}
	for name, item := range value.(map[string]any) {
		digest, _ := item.(map[string]any)
		if digest == nil {
			continue
		}
		if active, _ := digest["is_active"].(bool); active {
			out = append(out, name+"=on")
		} else {
			out = append(out, name+"=off")
		}
	}
	sort.Strings(out)
	return out
}

func wantStateDigests(t *testing.T, state tftypes.Value, want ...string) {
	t.Helper()
	got := stateDigests(t, state)
	sort.Strings(want)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("slack.digests = %v, want %v", got, want)
	}
}

func wantNotifyOn(t *testing.T, state tftypes.Value, want ...string) {
	t.Helper()
	value := armState(t, state, "slack")["notify_on"]
	if value == nil {
		if want == nil {
			return
		}
		t.Fatalf("slack.notify_on is null, want %v", want)
	}
	if want == nil {
		t.Fatalf("slack.notify_on = %v, want null", value)
	}
	got := []string{}
	for _, item := range value.([]any) {
		got = append(got, item.(string))
	}
	sort.Strings(got)
	sort.Strings(want)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("slack.notify_on = %v, want %v", got, want)
	}
}

func wantNoChange(t *testing.T, h *grHarness) {
	t.Helper()
	step := h.steps[len(h.steps)-1]
	if !step.NoChange {
		t.Fatalf("%s: the plan changes the webhook: diags=%v plan=%v", step.Step, step.PlanDiags, step.Plan)
	}
}

func uiDigests() []any {
	return []any{
		map[string]any{"type": "DATA_USAGE", "isActive": true},
		// The API leaves a false isActive out of the response.
		map[string]any{"type": "FLOW_ANOMALIES"},
	}
}

// A Slack webhook made in the UI with a switched-off notification imports with it in digests.
// A configuration that states the digests, and one that leaves them out, plan no change, and an
// update of another attribute keeps the switched-off notification.
func TestWebhookSlackDigestsImport(t *testing.T) {
	h := newWebhookHarness(t)
	seedSlackDigests(h, "slack-1", uiDigests())
	state := h.Import("import", "slack-1")
	wantStateDigests(t, state, "data_usage=on", "flow_anomalies=off")
	wantNotifyOn(t, state)

	digests := j{"data_usage": j{"is_active": true}, "flow_anomalies": j{"is_active": false}}
	h.Apply("plan with digests", state, slackConfig("ui slack", j{"digests": digests}))
	wantNoChange(t, h)
	h.Apply("plan without digests", state, slackConfig("ui slack", j{}))
	wantNoChange(t, h)

	state = h.Apply("rename", state, slackConfig("renamed", j{}))
	wantDigests(t, lastStep(t, h), "DATA_USAGE=on", "FLOW_ANOMALIES=off")
	wantStateDigests(t, state, "data_usage=on", "flow_anomalies=off")

	h.ReadDataSource("data source", j{"id": "slack-1"})
	read := lastStep(t, h)
	if got := attrOf(t, read.State, "slack", "digests", "data_usage", "is_active"); got != true {
		t.Fatalf("the data source reads digests.data_usage.is_active %v", got)
	}
	if got := attrOf(t, read.State, "slack", "notify_on"); !reflect.DeepEqual(got, []any{"data_usage"}) {
		t.Fatalf("the data source reads notify_on %v", got)
	}
}

// digests can be set, switched on and off, and changed. Each apply plans no change afterwards.
func TestWebhookSlackDigestsLifecycle(t *testing.T) {
	h := newWebhookHarness(t)

	state := h.Apply("create", h.null(), slackConfig("slack", j{"digests": j{"data_usage": j{"is_active": true}, "flow_anomalies": j{"is_active": false}}}))
	wantDigests(t, lastStep(t, h), "DATA_USAGE=on", "FLOW_ANOMALIES=off")
	wantStateDigests(t, state, "data_usage=on", "flow_anomalies=off")
	wantNotifyOn(t, state)
	h.Apply("plan after create", state, slackConfig("slack", j{"digests": j{"data_usage": j{"is_active": true}, "flow_anomalies": j{}}}))
	wantNoChange(t, h)

	state = h.Apply("switch", state, slackConfig("slack", j{"digests": j{"data_usage": j{"is_active": false}, "flow_anomalies": j{"is_active": true}}}))
	wantDigests(t, lastStep(t, h), "DATA_USAGE=off", "FLOW_ANOMALIES=on")
	wantStateDigests(t, state, "data_usage=off", "flow_anomalies=on")

	state = h.Apply("rename without digests", state, slackConfig("slack renamed", j{}))
	wantDigests(t, lastStep(t, h), "DATA_USAGE=off", "FLOW_ANOMALIES=on")
	h.Apply("plan after rename", state, slackConfig("slack renamed", j{}))
	wantNoChange(t, h)
}

// The deprecated notify_on keeps its released behavior: it sends only the notifications it
// names, switched on, and reads digests as null. A configuration can move from notify_on to
// digests and back.
func TestWebhookSlackNotifyOn(t *testing.T) {
	h := newWebhookHarness(t)
	state := h.Apply("create as released", h.null(), slackConfig("slack", j{"notify_on": []any{"data_usage"}}))
	wantDigests(t, lastStep(t, h), "DATA_USAGE=on")
	wantNotifyOn(t, state, "data_usage")
	wantStateDigests(t, state)
	h.Apply("plan after create", state, slackConfig("slack", j{"notify_on": []any{"data_usage"}}))
	wantNoChange(t, h)

	state = h.Apply("change", state, slackConfig("slack", j{"notify_on": []any{"spike_anomalies"}}))
	wantDigests(t, lastStep(t, h), "SPIKE_ANOMALIES=on")
	wantNotifyOn(t, state, "spike_anomalies")

	state = h.Apply("move to digests", state, slackConfig("slack", j{"digests": j{"spike_anomalies": j{"is_active": true}, "data_usage": j{"is_active": false}}}))
	wantDigests(t, lastStep(t, h), "DATA_USAGE=off", "SPIKE_ANOMALIES=on")
	wantNotifyOn(t, state)
	wantStateDigests(t, state, "data_usage=off", "spike_anomalies=on")

	state = h.Apply("move back to notify_on", state, slackConfig("slack", j{"notify_on": []any{"flow_anomalies"}}))
	wantDigests(t, lastStep(t, h), "FLOW_ANOMALIES=on")
	wantNotifyOn(t, state, "flow_anomalies")
	wantStateDigests(t, state)
	h.Apply("plan after the move back", state, slackConfig("slack", j{"notify_on": []any{"flow_anomalies"}}))
	wantNoChange(t, h)
}

// State that the released provider wrote has no digests. A refresh keeps notify_on, and the
// released configuration plans no change, also when the UI switched a notification off meanwhile.
func TestWebhookSlackDigestsUpgrade(t *testing.T) {
	h := newWebhookHarness(t)
	seedSlackDigests(h, "slack-1", uiDigests())
	released := `{"id":"slack-1","name":"ui slack","external_id":"1","slack":{"url":"` + slackDigestURL +
		`","notify_on":["data_usage"],"attachments":null,"url_wo":null,"url_wo_version":null}}`
	state := h.UpgradeFrom("released state", 0, released)
	if step := h.steps[len(h.steps)-1]; len(step.ApplyDiags) != 0 {
		t.Fatalf("upgrade: %v", step.ApplyDiags)
	}

	config := slackConfig("ui slack", j{"notify_on": []any{"data_usage"}})
	h.Apply("plan without refresh", state, config)
	wantNoChange(t, h)

	state = h.Refresh("refresh", state)
	wantNotifyOn(t, state, "data_usage")
	wantStateDigests(t, state)
	h.Apply("plan after refresh", state, config)
	wantNoChange(t, h)
}

func TestWebhookSlackDigestsValidation(t *testing.T) {
	h := newWebhookHarness(t)
	h.Validate("both", slackConfig("slack", j{"notify_on": []any{"data_usage"}, "digests": j{"flow_anomalies": j{}}}))
	if diags := strings.Join(h.steps[len(h.steps)-1].ValidateDiags, "\n"); !strings.Contains(diags, "digests") {
		t.Fatalf("validate = %s", diags)
	}
	h.Plan("unknown notify_on", h.null(), slackConfig("slack", j{"notify_on": unknownJSON{}}))
	if step := h.steps[len(h.steps)-1]; len(step.ValidateDiags) != 0 || len(step.PlanDiags) != 0 {
		t.Fatalf("unknown notify_on: validate=%v plan=%v", step.ValidateDiags, step.PlanDiags)
	}
}
