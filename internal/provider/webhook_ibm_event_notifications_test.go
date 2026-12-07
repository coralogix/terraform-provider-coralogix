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

import "testing"

// An IBM Event Notifications webhook can be created, changed, and read back. The request names the
// type, and an omitted endpoint type reads as the default.
func TestWebhookIBMEventNotificationsLifecycle(t *testing.T) {
	h := newWebhookHarness(t)
	ibm := j{"event_notifications_instance_id": "instance-1", "region_id": "us-south", "source_id": "source-1", "source_name": "coralogix"}

	state := h.Apply("create", h.null(), j{"name": "ibm", "ibm_event_notifications": ibm})
	step := lastStep(t, h)
	data := webhookRequestData(t, step)
	if data["type"] != "IBM_EVENT_NOTIFICATIONS" {
		t.Fatalf("create sent the type %v, want IBM_EVENT_NOTIFICATIONS", data["type"])
	}
	sent, _ := data["ibmEventNotifications"].(map[string]any)
	if sent["endpointType"] != "ENDPOINT_TYPE_DEFAULT_OR_PUBLIC" || sent["sourceName"] != "coralogix" {
		t.Fatalf("create sent %v", sent)
	}
	if got := attrOf(t, toJSON(state), "ibm_event_notifications", "endpoint_type"); got != "default_or_public" {
		t.Fatalf("endpoint_type = %v, want default_or_public", got)
	}

	changed := j{"event_notifications_instance_id": "instance-2", "region_id": "eu-de", "source_id": "source-1", "endpoint_type": "private"}
	state = h.Apply("change and remove source_name", state, j{"name": "ibm", "ibm_event_notifications": changed})
	sent, _ = webhookRequestData(t, lastStep(t, h))["ibmEventNotifications"].(map[string]any)
	if sent["endpointType"] != "ENDPOINT_TYPE_PRIVATE" || sent["regionId"] != "eu-de" {
		t.Fatalf("update sent %v", sent)
	}
	if _, found := sent["sourceName"]; found {
		t.Fatalf("update sent the removed source_name: %v", sent)
	}
	if got := attrOf(t, toJSON(state), "ibm_event_notifications", "source_name"); got != nil {
		t.Fatalf("source_name = %v, want null", got)
	}
}

// A webhook made in the Coralogix UI, which leaves the endpoint type out, imports and plans no change.
func TestWebhookIBMEventNotificationsImport(t *testing.T) {
	h := newWebhookHarness(t)
	fake := h.api.(*webhookFake)
	fake.mu.Lock()
	fake.seq++
	fake.webhooks["ibm-1"] = fake.record("ibm-1", fake.seq, map[string]any{
		"name": "ui ibm", "type": "IBM_EVENT_NOTIFICATIONS",
		"ibmEventNotifications": map[string]any{"eventNotificationsInstanceId": "instance-1", "regionId": "us-south"},
	})
	fake.mu.Unlock()

	state := h.Import("import", "ibm-1")
	ibm, _ := attrOf(t, toJSON(state), "ibm_event_notifications").(map[string]any)
	if ibm["endpoint_type"] != "default_or_public" || ibm["region_id"] != "us-south" || ibm["source_id"] != nil {
		t.Fatalf("imported ibm_event_notifications = %v", ibm)
	}
	h.Apply("plan the imported webhook", state, j{"name": "ui ibm", "ibm_event_notifications": j{"event_notifications_instance_id": "instance-1", "region_id": "us-south"}})
	if step := h.steps[len(h.steps)-1]; !step.NoChange {
		t.Fatalf("the plan after import changes the webhook: %v %v", step.PlanDiags, step.Plan)
	}
}

// webhookRequestData returns the data of the one write request of the step.
func webhookRequestData(t *testing.T, step grStep) map[string]any {
	t.Helper()
	for _, request := range step.Requests {
		if request.Method != "POST" && request.Method != "PUT" {
			continue
		}
		body, _ := request.Body.(map[string]any)
		data, _ := body["data"].(map[string]any)
		return data
	}
	t.Fatalf("%s sent no write request: %v", step.Step, step.Requests)
	return nil
}
