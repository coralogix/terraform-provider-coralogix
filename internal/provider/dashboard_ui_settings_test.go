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
	"net/http"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// settledStep returns the last step and fails the test on an error, an inconsistent result, or a next
// plan that is not empty. Unlike lastStep, it allows warnings, such as the deprecation of the legacy
// variables.
func settledStep(t *testing.T, h *grHarness) grStep {
	t.Helper()
	step := h.steps[len(h.steps)-1]
	for _, d := range append(append(append([]string{}, step.ValidateDiags...), step.PlanDiags...), step.ApplyDiags...) {
		if strings.HasPrefix(d, "error") {
			t.Fatalf("%s: %s", step.Step, d)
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

// planIsEmpty plans a configuration on a state and reports whether the plan changes nothing.
func planIsEmpty(t *testing.T, h *grHarness, state any, cfg j) {
	t.Helper()
	prior := fromJSON(t, h.typ, state)
	planned, _, diags := h.plan(prior, h.config(cfg))
	if hasError(diags) {
		t.Fatalf("plan: %v", diagStrings(diags))
	}
	if !planned.Equal(prior) {
		t.Fatalf("the plan changes %v", diffPaths(prior, planned))
	}
}

// requestBody returns the body of the request with the given method in a step.
func requestBody(t *testing.T, step grStep, method string) map[string]any {
	t.Helper()
	for _, r := range step.Requests {
		if r.Method == method {
			body, _ := r.Body.(map[string]any)
			return body
		}
	}
	t.Fatalf("%s: no %s request in %v", step.Step, method, methods(step.Requests))
	return nil
}

// editStored changes the stored dashboard as an edit in the UI does.
func editStored(h *grHarness, id string, edit func(dashboard map[string]any)) {
	f := h.api.(*dashboardFake)
	f.mu.Lock()
	defer f.mu.Unlock()
	edit(f.dashboards[id])
}

// firstWidget returns the first widget of a stored dashboard.
func firstWidget(dashboard map[string]any) map[string]any {
	sections, _ := dashboard["layout"].(map[string]any)["sections"].([]any)
	rows, _ := sections[0].(map[string]any)["rows"].([]any)
	widgets, _ := rows[0].(map[string]any)["widgets"].([]any)
	return widgets[0].(map[string]any)
}

// The lock is a field of the requests and the Get response beside the dashboard. A Replace without it
// unlocks the dashboard, so the update sends the lock of the state when the configuration has none.
func TestDashboardIsLocked(t *testing.T) {
	h := newDashboardHarness(t)
	f := h.api.(*dashboardFake)
	config := dashboardWithWidget(nil, nil)

	state := h.Apply("create without a lock", h.null(), config)
	step := lastStep(t, h)
	if _, sent := requestBody(t, step, http.MethodPost)["isLocked"]; sent {
		t.Fatalf("create sent isLocked: %v", step.Requests[0].Body)
	}
	// The API leaves isLocked out for an unlocked dashboard: that reads as false.
	requireIsLocked(t, state, false)
	id, _ := attrOf(t, toJSON(state), "id").(string)

	// A lock set in the UI by the user of the API key is kept by an update that does not configure it.
	f.lock(id, dashboardFakeCaller)
	state = h.RefreshPlan("refresh the UI lock", state)
	settledStep(t, h)
	requireIsLocked(t, state, true)
	renamed := dashboardWithWidget(j{"name": "renamed"}, nil)
	state = h.Apply("rename a locked dashboard", state, renamed)
	step = lastStep(t, h)
	requireSentLock(t, step, true)
	if _, locked := f.lockedBy[id]; !locked {
		t.Fatal("the update unlocked the dashboard")
	}

	state = h.Apply("unlock", state, dashboardWithWidget(j{"name": "renamed", "is_locked": false}, nil))
	step = lastStep(t, h)
	requireSentLock(t, step, false)
	state = h.Apply("lock", state, dashboardWithWidget(j{"name": "renamed", "is_locked": true}, nil))
	lastStep(t, h)
	requireIsLocked(t, state, true)
	state = h.Apply("remove the attribute", state, renamed)
	if step := h.steps[len(h.steps)-1]; !step.NoChange {
		t.Fatalf("removing is_locked plans a change: %v %v", step.PlanDiags, step.Plan)
	}

	// Another user locks it in the UI: the update and the delete fail with an error that says why.
	f.lock(id, "Jane Doe")
	state = h.RefreshPlan("refresh the lock of another user", state)
	settledStep(t, h)
	h.Apply("rename while another user holds the lock", state, dashboardWithWidget(j{"name": "again"}, nil))
	requireLockedError(t, h, "Jane Doe", "403")
	h.Destroy("delete while another user holds the lock", state)
	requireLockedError(t, h, "unlock it in the Coralogix UI")

	// An import reads the lock of the UI, and a configuration without the attribute plans no change.
	imported := h.Import("import the locked dashboard", id)
	requireIsLocked(t, imported, true)
	planIsEmpty(t, h, toJSON(imported), renamed)

	h.ReadDataSource("data source", j{"id": id})
	if got := attrOf(t, h.steps[len(h.steps)-1].State, "is_locked"); got != true {
		t.Fatalf("data source is_locked = %v, want true", got)
	}

	f.lock(id, "")
	h.Destroy("delete after the unlock", imported)
	if step := h.steps[len(h.steps)-1]; len(step.ApplyDiags) != 0 {
		t.Fatalf("delete diagnostics = %v", step.ApplyDiags)
	}
}

func requireIsLocked(t *testing.T, state tftypes.Value, want bool) {
	t.Helper()
	if got := attrOf(t, toJSON(state), "is_locked"); got != want {
		t.Fatalf("is_locked = %v, want %v", got, want)
	}
}

func requireSentLock(t *testing.T, step grStep, want bool) {
	t.Helper()
	if got := requestBody(t, step, http.MethodPut)["isLocked"]; got != want {
		t.Fatalf("the update sent isLocked %v, want %v", got, want)
	}
}

// requireLockedError checks that the last step failed with the locked error and its details.
func requireLockedError(t *testing.T, h *grHarness, details ...string) {
	t.Helper()
	diags := h.steps[len(h.steps)-1].ApplyDiags
	if len(diags) != 1 || !strings.Contains(diags[0], "Dashboard is locked") {
		t.Fatalf("diagnostics = %v, want the locked error", diags)
	}
	for _, d := range details {
		if !strings.Contains(diags[0], d) {
			t.Fatalf("diagnostics = %v, want %q", diags, d)
		}
	}
}

// A 403 that no lock causes keeps the error of the API.
func TestDashboardForbiddenWithoutLockKeepsAPIError(t *testing.T) {
	diags := explainLockedForTest(t)
	if len(diags) != 1 || strings.Contains(diags[0], "Dashboard is locked") || !strings.Contains(diags[0], "403") {
		t.Fatalf("diagnostics = %v, want the API error", diags)
	}
}

// explainLockedForTest makes the fake API refuse a delete of an unlocked dashboard with 403, as it does
// for a caller without the permission, and returns the diagnostics of the delete.
func explainLockedForTest(t *testing.T) []string {
	t.Helper()
	h := newDashboardHarness(t)
	state := h.Apply("create", h.null(), dashboardWithWidget(nil, nil))
	lastStep(t, h)
	id, _ := attrOf(t, toJSON(state), "id").(string)
	f := h.api.(*dashboardFake)
	f.mu.Lock()
	f.forbidden = true
	f.mu.Unlock()
	h.Destroy("delete", state)
	if _, found := f.dashboards[id]; !found {
		t.Fatal("the fake deleted the dashboard")
	}
	return h.steps[len(h.steps)-1].ApplyDiags
}

// Under content_json the lock stays a typed attribute: the document holds no lock.
func TestDashboardIsLockedContentJSON(t *testing.T) {
	h := newDashboardHarness(t)
	content := `{"name":"json dashboard","layout":{"sections":[]}}`
	state := h.Apply("create locked from json", h.null(), j{"content_json": content, "is_locked": true})
	step := lastStep(t, h)
	if got := requestBody(t, step, http.MethodPost)["isLocked"]; got != true {
		t.Fatalf("create sent isLocked %v, want true", got)
	}
	if got := attrOf(t, toJSON(state), "is_locked"); got != true {
		t.Fatalf("is_locked = %v, want true", got)
	}
	state = h.Apply("change the document", state, j{"content_json": `{"name":"json dashboard 2","layout":{"sections":[]}}`})
	step = lastStep(t, h)
	if got := requestBody(t, step, http.MethodPut)["isLocked"]; got != true {
		t.Fatalf("the update sent isLocked %v, want true", got)
	}
	if got := attrOf(t, toJSON(state), "is_locked"); got != true {
		t.Fatalf("is_locked = %v, want true", got)
	}
}

// layout_columns is the width of a widget that the API uses. The deprecated appearance width stays
// as it was.
func TestDashboardWidgetLayoutColumns(t *testing.T) {
	h := newDashboardHarness(t)
	state := h.Apply("create without layout columns", h.null(), dashboardWithWidget(nil, nil))
	lastStep(t, h)
	id, _ := attrOf(t, toJSON(state), "id").(string)
	widget := func(state any) map[string]any {
		layout := attrOf(t, state, "layout").(map[string]any)
		rows := layout["sections"].([]any)[0].(map[string]any)["rows"].([]any)
		return rows[0].(map[string]any)["widgets"].([]any)[0].(map[string]any)
	}
	if got := widget(toJSON(state))["layout_columns"]; got != nil {
		t.Fatalf("layout_columns = %v, want null", got)
	}
	if _, sent := firstWidget(storedDashboard(t, h, id))["layoutColumns"]; sent {
		t.Fatal("create sent layoutColumns")
	}

	// A change elsewhere keeps the absent value null: it does not plan unknown.
	h.Plan("plan a rename", state, dashboardWithWidget(j{"name": "renamed"}, nil))
	if got := widget(h.steps[len(h.steps)-1].Plan)["layout_columns"]; got != nil {
		t.Fatalf("a rename plans layout_columns %v, want null", got)
	}

	state = h.Apply("set", state, dashboardWithWidget(nil, j{"layout_columns": float64(6)}))
	lastStep(t, h)
	if got := firstWidget(storedDashboard(t, h, id))["layoutColumns"]; got != float64(6) {
		t.Fatalf("stored layoutColumns = %v, want 6", got)
	}
	state = h.Apply("change", state, dashboardWithWidget(nil, j{"layout_columns": float64(12)}))
	lastStep(t, h)
	if got := firstWidget(storedDashboard(t, h, id))["layoutColumns"]; got != float64(12) {
		t.Fatalf("stored layoutColumns = %v, want 12", got)
	}
	state = h.Apply("remove", state, dashboardWithWidget(nil, nil))
	if step := h.steps[len(h.steps)-1]; !step.NoChange {
		t.Fatalf("removing layout_columns plans a change: %v %v", step.PlanDiags, step.Plan)
	}
	h.Apply("rename after the removal", state, dashboardWithWidget(j{"name": "renamed"}, nil))
	lastStep(t, h)
	if got := firstWidget(storedDashboard(t, h, id))["layoutColumns"]; got != float64(12) {
		t.Fatalf("the rename sent layoutColumns %v, want the kept 12", got)
	}

	// A widget resized in the UI imports with its width, and a configuration without it plans no change.
	editStored(h, id, func(d map[string]any) { firstWidget(d)["layoutColumns"] = float64(4) })
	imported := h.Import("import", id)
	if got := widget(toJSON(imported))["layout_columns"]; got != float64(4) {
		t.Fatalf("imported layout_columns = %v, want 4", got)
	}
	planIsEmpty(t, h, toJSON(imported), dashboardWithWidget(j{"name": "renamed"}, nil))
}

// sortedDashboard is a dashboard with a data table ordered by a field, a dynamic bar chart with a
// legend and a sort order, and a legacy variable with an order of its values. An empty direction or
// column leaves the attribute out.
func sortedDashboard(tableDirection, barsDirection, legendColumn, variableDirection string) j {
	orderBy := j{"field": "timestamp"}
	if tableDirection != "" {
		orderBy["order_direction"] = tableDirection
	}
	sortOrder := j{"strategy": j{"category": true}}
	if barsDirection != "" {
		sortOrder["order_direction"] = barsDirection
	}
	legend := j{"is_visible": true}
	if legendColumn != "" {
		legend["columns"] = []any{legendColumn}
	}
	table := j{"title": "table", "definition": j{"data_table": j{
		"query":            j{"data_prime": j{"query": "source logs | limit 10"}},
		"results_per_page": float64(10),
		"row_style":        "one_line",
		"order_by":         orderBy,
	}}}
	bars := j{"title": "bars", "definition": j{"dynamic": j{
		"query_definitions": []any{j{
			"id":   "9d1b7a4e-0000-4000-8000-00000000ba01",
			"name": "errors",
			"query": j{"logs": j{
				"lucene_query": "level:error",
				"aggregations": []any{j{"type": "count"}},
			}},
		}},
		"visualization": j{"vertical_bars_multi": j{"sort_order": sortOrder, "legend": legend}},
	}}}
	return j{
		"name":   "sorted",
		"layout": j{"sections": []any{j{"rows": []any{j{"height": float64(19), "widgets": []any{table, bars}}}}}},
		"variables": []any{j{"name": "service", "display_name": "Service", "definition": j{"multi_select": j{
			"source":                 j{"constant_list": []any{"api", "web"}},
			"selected_values":        []any{"api"},
			"values_order_direction": variableDirection,
		}}}},
	}
}

// storedOrders returns the stored order directions of the table, the bars and the variable, and the
// stored legend columns.
func storedOrders(t *testing.T, h *grHarness, id string) (table, bars, variable any, columns any) {
	t.Helper()
	d := storedDashboard(t, h, id)
	sections := d["layout"].(map[string]any)["sections"].([]any)
	widgets := sections[0].(map[string]any)["rows"].([]any)[0].(map[string]any)["widgets"].([]any)
	tableDef := widgets[0].(map[string]any)["definition"].(map[string]any)["dataTable"].(map[string]any)
	barsDef := widgets[1].(map[string]any)["definition"].(map[string]any)["dynamic"].(map[string]any)["visualization"].(map[string]any)["verticalBarsMulti"].(map[string]any)
	variable = d["variables"].([]any)[0].(map[string]any)["definition"].(map[string]any)["multiSelect"].(map[string]any)["valuesOrderDirection"]
	return tableDef["orderBy"].(map[string]any)["orderDirection"],
		barsDef["sortOrder"].(map[string]any)["orderDirection"],
		variable,
		barsDef["legend"].(map[string]any)["columns"]
}

// "none" is an order direction of the data table, the bar sort, and the legacy variable, and
// "simple_value" a legend column. Both are set in the UI, and both read back as themselves.
func TestDashboardSortNoneAndSimpleValueLegend(t *testing.T) {
	h := newDashboardHarness(t)

	// A user who never set a direction keeps unspecified: no "none" appears in the state.
	state := h.Apply("create without directions", h.null(), sortedDashboard("", "", "", "asc"))
	settledStep(t, h)
	id, _ := attrOf(t, toJSON(state), "id").(string)
	if table, bars, _, _ := storedOrders(t, h, id); table != "ORDER_DIRECTION_UNSPECIFIED" || bars != "ORDER_DIRECTION_UNSPECIFIED" {
		t.Fatalf("stored directions = %v %v, want unspecified", table, bars)
	}
	if body, _ := json.Marshal(toJSON(state)); strings.Contains(string(body), `"none"`) || strings.Contains(string(body), "simple_value") {
		t.Fatalf("the state of a user who set nothing holds none or simple_value: %s", body)
	}

	state = h.Apply("set none and simple_value", state, sortedDashboard("none", "none", "simple_value", "none"))
	settledStep(t, h)
	table, bars, variable, columns := storedOrders(t, h, id)
	if table != "ORDER_DIRECTION_NONE" || bars != "ORDER_DIRECTION_NONE" || variable != "ORDER_DIRECTION_NONE" {
		t.Fatalf("stored directions = %v %v %v, want none", table, bars, variable)
	}
	if got, _ := json.Marshal(columns); string(got) != `["LEGEND_COLUMN_SIMPLE_VALUE"]` {
		t.Fatalf("stored legend columns = %s", got)
	}

	state = h.Apply("change", state, sortedDashboard("desc", "asc", "max", "desc"))
	settledStep(t, h)
	if table, bars, variable, _ := storedOrders(t, h, id); table != "ORDER_DIRECTION_DESC" || bars != "ORDER_DIRECTION_ASC" || variable != "ORDER_DIRECTION_DESC" {
		t.Fatalf("stored directions = %v %v %v", table, bars, variable)
	}

	h.Apply("remove", state, sortedDashboard("", "", "", "asc"))
	settledStep(t, h)
	if table, bars, _, _ := storedOrders(t, h, id); table != "ORDER_DIRECTION_UNSPECIFIED" || bars != "ORDER_DIRECTION_UNSPECIFIED" {
		t.Fatalf("stored directions after the removal = %v %v, want unspecified", table, bars)
	}

	importUISortNone(t, h, id)
}

// importUISortNone sets none and simple_value as the UI does, imports the dashboard, and checks that
// they read back and that the matching configuration plans no change.
func importUISortNone(t *testing.T, h *grHarness, id string) {
	t.Helper()
	editStored(h, id, func(d map[string]any) {
		sections := d["layout"].(map[string]any)["sections"].([]any)
		widgets := sections[0].(map[string]any)["rows"].([]any)[0].(map[string]any)["widgets"].([]any)
		widgets[0].(map[string]any)["definition"].(map[string]any)["dataTable"].(map[string]any)["orderBy"].(map[string]any)["orderDirection"] = "ORDER_DIRECTION_NONE"
		multi := widgets[1].(map[string]any)["definition"].(map[string]any)["dynamic"].(map[string]any)["visualization"].(map[string]any)["verticalBarsMulti"].(map[string]any)
		multi["sortOrder"].(map[string]any)["orderDirection"] = "ORDER_DIRECTION_NONE"
		multi["legend"].(map[string]any)["columns"] = []any{"LEGEND_COLUMN_SIMPLE_VALUE"}
		d["variables"].([]any)[0].(map[string]any)["definition"].(map[string]any)["multiSelect"].(map[string]any)["valuesOrderDirection"] = "ORDER_DIRECTION_NONE"
	})
	imported := h.Import("import", id)
	body, _ := json.Marshal(toJSON(imported))
	if strings.Count(string(body), `"order_direction":"none"`) != 2 || !strings.Contains(string(body), `"values_order_direction":"none"`) || !strings.Contains(string(body), `"columns":["simple_value"]`) {
		t.Fatalf("imported state = %s, want none and simple_value", body)
	}
	planIsEmpty(t, h, toJSON(imported), sortedDashboard("none", "none", "simple_value", "none"))
}

// A state of a release without is_locked and layout_columns loads, the refresh reads both from the
// API, and the released configuration plans no change: a lock and a width set in the UI are kept.
func TestDashboardStateWithoutLockAndLayoutColumns(t *testing.T) {
	h := newDashboardHarness(t)
	config := dashboardWithWidget(nil, nil)
	created := h.Apply("create", h.null(), config)
	lastStep(t, h)
	id, _ := attrOf(t, toJSON(created), "id").(string)

	released, _ := toJSON(created).(map[string]any)
	delete(released, "is_locked")
	widget := released["layout"].(map[string]any)["sections"].([]any)[0].(map[string]any)["rows"].([]any)[0].(map[string]any)["widgets"].([]any)[0].(map[string]any)
	delete(widget, "layout_columns")
	raw, err := json.Marshal(released)
	if err != nil {
		t.Fatal(err)
	}

	h.api.(*dashboardFake).lock(id, "Jane Doe")
	editStored(h, id, func(d map[string]any) { firstWidget(d)["layoutColumns"] = float64(4) })
	state := h.UpgradeFrom("load the released state", 4, string(raw))
	if state.IsNull() {
		t.Fatalf("the state did not load: %v", h.steps[len(h.steps)-1].ApplyDiags)
	}
	state = h.Refresh("refresh", state)
	if got := attrOf(t, toJSON(state), "is_locked"); got != true {
		t.Fatalf("is_locked = %v, want true", got)
	}
	planIsEmpty(t, h, toJSON(state), config)
}
