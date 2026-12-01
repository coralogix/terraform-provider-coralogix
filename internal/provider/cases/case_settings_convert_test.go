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

package cases

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	cs "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/case_settings_service"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestCaseSettingsSchemasAreValid(t *testing.T) {
	ctx := context.Background()
	var rs resource.SchemaResponse
	NewCaseSettingsResource().Schema(ctx, resource.SchemaRequest{}, &rs)
	if rs.Diagnostics.HasError() {
		t.Fatalf("resource schema: %v", rs.Diagnostics)
	}
	if diags := rs.Schema.ValidateImplementation(ctx); diags.HasError() {
		t.Fatalf("resource schema: %v", diags)
	}
	var ds datasource.SchemaResponse
	NewCaseSettingsDataSource().Schema(ctx, datasource.SchemaRequest{}, &ds)
	if diags := ds.Schema.ValidateImplementation(ctx); diags.HasError() {
		t.Fatalf("data source schema: %v", diags)
	}
}

func TestExpandDurationSendsSeconds(t *testing.T) {
	cases := map[string]string{"10m": "600s", "24h": "86400s", "600s": "600s", "1.5s": "1.5s", "0s": "0s"}
	for in, want := range cases {
		var diags diag.Diagnostics
		got := expandDuration(timetypes.NewGoDurationValueFromStringMust(in), &diags)
		if diags.HasError() || got == nil || *got != want {
			t.Errorf("expandDuration(%q) = %v, %v; want %q", in, got, diags, want)
		}
	}
}

func TestCaseSettingsRoundTrip(t *testing.T) {
	model := &CaseSettingsModel{
		Name: types.StringValue("example"),
		GlobalIndicatorSettings: &GlobalIndicatorSettingsModel{
			Enabled: types.BoolValue(true),
			FilteringConditions: []FilteringConditionModel{
				{
					Enabled:    types.BoolValue(true),
					Priorities: []types.String{types.StringValue("INDICATOR_PRIORITY_P1")},
					EntityLabels: []EntityLabelModel{
						{Key: types.StringValue("env"), Value: types.StringValue("prod")},
					},
				},
				{Enabled: types.BoolValue(false)},
			},
		},
		CaseLifecycle: &CaseLifecycleModel{
			SuppressionPeriod:        timetypes.NewGoDurationValueFromStringMust("1h"),
			ResolutionSnoozePeriod:   timetypes.NewGoDurationNull(),
			AlertSuppressionStrategy: types.StringValue("ALERT_SUPPRESSION_STRATEGY_IGNORE"),
			AutoResolve: &AutoResolveModel{
				Enabled:        types.BoolValue(true),
				InactivePeriod: timetypes.NewGoDurationValueFromStringMust("24h"),
			},
			AutoClose: types.ObjectValueMust(autoCloseAttrTypes, map[string]attr.Value{
				"post_resolution_period": timetypes.NewGoDurationValueFromStringMust("168h"),
			}),
			Kpi: &KpiModel{Thresholds: []KpiThresholdModel{{
				Enabled:   types.BoolValue(true),
				Priority:  types.StringValue("CASE_PRIORITY_P1"),
				Type:      types.StringValue("KPI_TYPE_TIME_TO_ACKNOWLEDGE"),
				Threshold: timetypes.NewGoDurationValueFromStringMust("5m"),
			}}},
		},
	}

	req, diags := expandCreateRequest(model)
	if diags.HasError() {
		t.Fatalf("expand: %v", diags)
	}
	raw, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var wire map[string]any
	if err := json.Unmarshal(raw, &wire); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	cl := wire["caseLifecycle"].(map[string]any)
	if cl["suppressionPeriod"] != "3600s" || cl["autoResolve"].(map[string]any)["inactivePeriod"] != "86400s" {
		t.Fatalf("unexpected durations on the wire: %s", raw)
	}
	if _, ok := cl["resolutionSnoozePeriod"]; ok {
		t.Fatalf("null duration was sent: %s", raw)
	}
	second := wire["globalIndicatorSettings"].(map[string]any)["filteringConditions"].([]any)[1].(map[string]any)
	if _, ok := second["priorities"].(map[string]any)["all"]; !ok {
		t.Fatalf("omitted priorities must send all: %s", raw)
	}

	var echoed cs.CreateCaseSettingsRequest
	if err := json.Unmarshal(raw, &echoed); err != nil {
		t.Fatalf("unmarshal into request: %v", err)
	}
	got, diags := flattenCaseSettings(&cs.CaseSettings{
		Id:                      "3f166e9f-3c88-4af2-b52e-138f339dab3e",
		Name:                    echoed.Name,
		GlobalIndicatorSettings: echoed.GlobalIndicatorSettings,
		CaseLifecycle:           echoed.CaseLifecycle,
		CreateTime:              time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		UpdateTime:              time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
	})
	if diags.HasError() {
		t.Fatalf("flatten: %v", diags)
	}

	ctx := context.Background()
	equal := func(a, b timetypes.GoDuration) bool {
		if a.IsNull() || b.IsNull() {
			return a.IsNull() == b.IsNull()
		}
		ok, d := a.StringSemanticEquals(ctx, b)
		return ok && !d.HasError()
	}
	gis := got.GlobalIndicatorSettings
	gcl := got.CaseLifecycle
	checks := map[string]bool{
		"name":                     got.Name.ValueString() == "example",
		"indicator enabled":        gis.Enabled.ValueBool(),
		"two conditions":           len(gis.FilteringConditions) == 2,
		"all priorities read null": gis.FilteringConditions[1].Priorities == nil,
		"all labels read null":     gis.FilteringConditions[1].EntityLabels == nil,
		"condition enabled false":  !gis.FilteringConditions[1].Enabled.ValueBool(),
		"label value":              gis.FilteringConditions[0].EntityLabels[0].Value.ValueString() == "prod",
		"suppression strategy":     gcl.AlertSuppressionStrategy.ValueString() == "ALERT_SUPPRESSION_STRATEGY_IGNORE",
		"suppression period":       equal(gcl.SuppressionPeriod, model.CaseLifecycle.SuppressionPeriod),
		"snooze period null":       gcl.ResolutionSnoozePeriod.IsNull(),
		"inactive period":          equal(gcl.AutoResolve.InactivePeriod, model.CaseLifecycle.AutoResolve.InactivePeriod),
		"post resolution period":   equal(gcl.AutoClose.Attributes()["post_resolution_period"].(timetypes.GoDuration), timetypes.NewGoDurationValueFromStringMust("168h")),
		"kpi threshold":            equal(gcl.Kpi.Thresholds[0].Threshold, model.CaseLifecycle.Kpi.Thresholds[0].Threshold),
		"kpi type":                 gcl.Kpi.Thresholds[0].Type.ValueString() == "KPI_TYPE_TIME_TO_ACKNOWLEDGE",
	}
	for name, ok := range checks {
		if !ok {
			t.Errorf("round trip changed %s: %+v", name, got)
		}
	}
}

func TestFlattenEmptyLifecycleIsAllNull(t *testing.T) {
	got, diags := flattenCaseSettings(&cs.CaseSettings{Id: "x"})
	if diags.HasError() {
		t.Fatal(diags)
	}
	cl := got.CaseLifecycle
	if cl == nil || cl.AutoResolve != nil || !cl.AutoClose.IsNull() || cl.Kpi != nil ||
		!cl.AlertSuppressionStrategy.IsNull() || !cl.SuppressionPeriod.IsNull() || !cl.ResolutionSnoozePeriod.IsNull() {
		t.Fatalf("empty lifecycle must flatten to nulls: %+v", cl)
	}
	if got.GlobalIndicatorSettings.FilteringConditions != nil || got.GlobalIndicatorSettings.Enabled.ValueBool() {
		t.Fatalf("empty indicator settings must flatten to defaults: %+v", got.GlobalIndicatorSettings)
	}
	if !got.Name.IsNull() || !got.CreateTime.IsNull() {
		t.Fatalf("absent name and time must be null: %+v", got)
	}
}
