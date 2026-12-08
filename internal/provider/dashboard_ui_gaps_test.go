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

// The API gives a dashboard that the configuration names no slug none. The provider plans that
// absence as null on every change, sends a configured slug, and keeps the last one when the
// attribute is removed.
func TestDashboardSlugName(t *testing.T) {
	h := newDashboardHarness(t)

	state := h.Apply("create without a slug", h.null(), dashboardWithWidget(nil, nil))
	lastStep(t, h)
	id, _ := attrOf(t, toJSON(state), "id").(string)
	if got := attrOf(t, toJSON(state), "slug_name"); got != nil {
		t.Fatalf("slug_name = %v, want null", got)
	}

	// A change elsewhere must not plan the absent slug as unknown: the apply would read null again,
	// and the plan would never be empty.
	h.Plan("plan a rename", state, dashboardWithWidget(j{"name": "renamed"}, nil))
	if got := attrOf(t, h.steps[len(h.steps)-1].Plan, "slug_name"); got != nil {
		t.Fatalf("a rename plans slug_name %v, want null", got)
	}
	state = h.Apply("rename", state, dashboardWithWidget(j{"name": "renamed"}, nil))
	lastStep(t, h)
	if got, ok := storedDashboard(t, h, id)["slugName"]; ok && got != "" {
		t.Fatalf("a rename sent slugName %v, want none", got)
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

	h.Plan("rename after removing the slug", state, dashboardWithWidget(j{"name": "renamed again"}, nil))
	if got := attrOf(t, h.steps[len(h.steps)-1].Plan, "slug_name"); got != "team_overview_2" {
		t.Fatalf("a rename after removing slug_name plans %v, want the kept slug", got)
	}

	if diags := h.validate(h.config(dashboardWithWidget(j{"slug_name": "Not A Slug"}, nil))); !hasError(diags) {
		t.Fatal("an invalid slug_name passes validation")
	}

	imported := h.Import("import", id)
	if got := attrOf(t, toJSON(imported), "slug_name"); got != "team_overview_2" {
		t.Fatalf("imported slug_name = %v", got)
	}
}

// content_json manages every attribute that it does not exclude, so the read leaves slug_name null.
// A change of another attribute must plan it null too, or the plan is never empty.
func TestDashboardSlugNameContentJSON(t *testing.T) {
	h := newDashboardHarness(t)
	content := `{"name":"json dashboard","layout":{"sections":[]}}`
	state := h.Apply("create from json", h.null(), j{"content_json": content})
	lastStep(t, h)
	if got := attrOf(t, toJSON(state), "slug_name"); got != nil {
		t.Fatalf("slug_name = %v, want null", got)
	}
	h.Plan("change access_policy", state, j{"content_json": content, "access_policy": `{"version":"2025-01-01","default":{"permissions":{}},"rules":[]}`})
	step := h.steps[len(h.steps)-1]
	if step.Plan == nil {
		t.Fatalf("plan failed: %v %v", step.ValidateDiags, step.PlanDiags)
	}
	if got := attrOf(t, step.Plan, "slug_name"); got != nil {
		t.Fatalf("slug_name plans %v, want null", got)
	}
}

// A typed dashboard with a slug that switches to content_json plans slug_name null: the read leaves
// it null, so a planned slug from the state would fail the apply with an inconsistent result.
func TestDashboardSlugNameSwitchToContentJSON(t *testing.T) {
	h := newDashboardHarness(t)
	state := h.Apply("create with a slug", h.null(), dashboardWithWidget(j{"slug_name": "team-overview"}, nil))
	lastStep(t, h)
	content := `{"name":"json dashboard","layout":{"sections":[]}}`
	h.Plan("plan the switch", state, j{"content_json": content})
	if got := attrOf(t, h.steps[len(h.steps)-1].Plan, "slug_name"); got != nil {
		t.Fatalf("the switch plans slug_name %v, want null", got)
	}
	state = h.Apply("switch to content_json", state, j{"content_json": content})
	lastStep(t, h)
	if got := attrOf(t, toJSON(state), "slug_name"); got != nil {
		t.Fatalf("slug_name = %v after the switch, want null", got)
	}
	h.RefreshPlan("plan again", state)
	if step := h.steps[len(h.steps)-1]; step.ReplanEmpty == nil || !*step.ReplanEmpty {
		t.Fatalf("the plan after the switch is not empty: %v", step.ReplanDiff)
	}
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
