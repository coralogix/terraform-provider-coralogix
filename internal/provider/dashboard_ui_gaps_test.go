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
	"os"
	"strings"
	"testing"
)

// dashboardWithWidget returns a dashboard configuration with one markdown widget and the given
// top-level and widget attributes.
func dashboardWithWidget(top, widget j) j {
	w := j{"title": "notes", "definition": j{"markdown": j{"markdown_text": "hello"}}}
	for k, v := range widget {
		w[k] = v
	}
	out := j{"name": "ui gaps", "layout": j{"sections": []any{j{"rows": []any{j{"height": float64(19), "widgets": []any{w}}}}}}}
	for k, v := range top {
		out[k] = v
	}
	return out
}

func storedDashboard(t *testing.T, h *grHarness, id string) map[string]any {
	t.Helper()
	f := h.api.(*dashboardFake)
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.dashboards[id]
}

// The server names a dashboard that the configuration gives no slug. The provider keeps that name,
// sends a configured one, and keeps the last one when the attribute is removed.
func TestDashboardSlugName(t *testing.T) {
	h := newDashboardHarness(t)

	state := h.Apply("create without a slug", h.null(), dashboardWithWidget(nil, nil))
	lastStep(t, h)
	id, _ := attrOf(t, toJSON(state), "id").(string)
	if got := attrOf(t, toJSON(state), "slug_name"); got != "generated-"+id {
		t.Fatalf("slug_name = %v, want the server's", got)
	}

	state = h.Apply("rename", state, dashboardWithWidget(j{"name": "renamed"}, nil))
	lastStep(t, h)
	if got := storedDashboard(t, h, id)["slugName"]; got != "generated-"+id {
		t.Fatalf("an update that leaves slug_name out sent %v, want the state value", got)
	}

	state = h.Apply("set a slug", state, dashboardWithWidget(j{"slug_name": "team-overview"}, nil))
	lastStep(t, h)
	if got := storedDashboard(t, h, id)["slugName"]; got != "team-overview" {
		t.Fatalf("stored slugName = %v, want team-overview", got)
	}

	state = h.Apply("change the slug", state, dashboardWithWidget(j{"slug_name": "team_overview_2"}, nil))
	lastStep(t, h)
	if got := attrOf(t, toJSON(state), "slug_name"); got != "team_overview_2" {
		t.Fatalf("slug_name = %v, want team_overview_2", got)
	}

	state = h.Apply("remove the slug", state, dashboardWithWidget(nil, nil))
	if step := h.steps[len(h.steps)-1]; !step.NoChange {
		t.Fatalf("removing slug_name plans a change: %v %v", step.PlanDiags, step.Plan)
	}

	if diags := h.validate(h.config(dashboardWithWidget(j{"slug_name": "Not A Slug"}, nil))); !hasError(diags) {
		t.Fatal("an invalid slug_name passes validation")
	}

	imported := h.Import("import", id)
	if got := attrOf(t, toJSON(imported), "slug_name"); got != "team_overview_2" {
		t.Fatalf("imported slug_name = %v", got)
	}
	_ = state
}

// A widget action opens a URL or another dashboard.
func TestDashboardGoToDashboardAction(t *testing.T) {
	h := newDashboardHarness(t)
	goTo := []any{j{"name": "open", "data_source": "logs", "go_to_dashboard_action": j{"dashboard_id": "other-dashboard"}}}
	url := []any{j{"name": "open", "data_source": "logs", "url": "https://example.com/{{x}}"}}

	state := h.Apply("create with a dashboard action", h.null(), dashboardWithWidget(nil, j{"custom_actions": goTo}))
	lastStep(t, h)
	id, _ := attrOf(t, toJSON(state), "id").(string)
	stored, _ := json.Marshal(storedDashboard(t, h, id))
	if !strings.Contains(string(stored), `"goToDashboardAction":{"dashboardId":"other-dashboard"}`) || strings.Contains(string(stored), "customAction") {
		t.Fatalf("stored dashboard = %s, want the dashboard action alone", stored)
	}

	h.Apply("switch to a URL", state, dashboardWithWidget(nil, j{"custom_actions": url}))
	lastStep(t, h)
	stored, _ = json.Marshal(storedDashboard(t, h, id))
	if strings.Contains(string(stored), "goToDashboardAction") || !strings.Contains(string(stored), `"customAction":{"url":`) {
		t.Fatalf("stored dashboard = %s, want the URL alone", stored)
	}

	both := []any{j{"name": "open", "data_source": "logs", "url": "https://example.com", "go_to_dashboard_action": j{"dashboard_id": "x"}}}
	if diags := h.validate(h.config(dashboardWithWidget(nil, j{"custom_actions": both}))); !hasError(diags) {
		t.Fatal("an action with a URL and a dashboard passes validation")
	}
	neither := []any{j{"name": "open", "data_source": "logs"}}
	if diags := h.validate(h.config(dashboardWithWidget(nil, j{"custom_actions": neither}))); !hasError(diags) {
		t.Fatal("an action with neither a URL nor a dashboard passes validation")
	}
}

// A dashboard made in the UI whose dynamic widget holds the deprecated top-level query imports.
func TestDashboardDynamicLegacyQueryImports(t *testing.T) {
	h := newDashboardHarness(t)
	content, err := os.ReadFile("testdata/dashboards/content_json_dynamic_legacy_query.json")
	if err != nil {
		t.Fatal(err)
	}
	var dashboard map[string]any
	if err := json.Unmarshal(content, &dashboard); err != nil {
		t.Fatal(err)
	}
	h.api.(*dashboardFake).seed("legacydashboard000001", dashboard)

	state := h.Import("import", "legacydashboard000001")
	if step := h.steps[len(h.steps)-1]; len(step.ApplyDiags) != 0 || len(step.PlanDiags) != 0 {
		t.Fatalf("import diagnostics: %v %v", step.PlanDiags, step.ApplyDiags)
	}
	layout, _ := json.Marshal(attrOf(t, toJSON(state), "layout"))
	if !strings.Contains(string(layout), `"query":{"data_prime":null,"logs":{`) || !strings.Contains(string(layout), `"query_definitions":null`) {
		t.Fatalf("imported layout = %s, want the logs query and no query definitions", layout)
	}
}
