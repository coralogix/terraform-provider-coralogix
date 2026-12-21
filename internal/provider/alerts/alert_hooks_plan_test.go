// Copyright 2026 Coralogix Ltd.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package alerts

import (
	"context"
	"maps"
	"slices"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/coralogix/terraform-provider-coralogix/internal/provider/generated/alert"
)

// The API returns neither notify_on nor retriggering_period for a webhook without Advanced Notification, so
// the state holds null for both. A plan that leaves both out must keep that, not make them unknown.
func TestWithStateAdvancedNotification(t *testing.T) {
	ctx := context.Background()
	webhookType := attributeType(alert.Schema().Type().TerraformType(ctx), "notification_group", "webhooks_settings").(tftypes.Set).ElementType
	periodType := attributeType(webhookType, "retriggering_period")
	period := func(minutes int64) tftypes.Value {
		return tftypes.NewValue(periodType, map[string]tftypes.Value{"minutes": tftypes.NewValue(tftypes.Number, minutes)})
	}
	unknownString := tftypes.NewValue(tftypes.String, tftypes.UnknownValue)
	unknownPeriod := tftypes.NewValue(periodType, tftypes.UnknownValue)
	webhook := func(integration string, notify, retriggering tftypes.Value) tftypes.Value {
		return nullObject(webhookType, map[string]tftypes.Value{
			"integration_id": stringValue(integration), "notify_on": notify, "retriggering_period": retriggering,
		})
	}
	nullString := tftypes.NewValue(tftypes.String, nil)
	nullPeriod := tftypes.NewValue(periodType, nil)
	cases := []struct {
		name    string
		config  tftypes.Value
		planned tftypes.Value
		state   []tftypes.Value
		want    tftypes.Value
	}{
		{"both omitted, state has neither: null is kept", webhook("1", nullString, nullPeriod),
			webhook("1", unknownString, unknownPeriod), []tftypes.Value{webhook("1", nullString, nullPeriod)}, webhook("1", nullString, nullPeriod)},
		{"both omitted, state has both: both are kept", webhook("1", nullString, nullPeriod),
			webhook("1", unknownString, unknownPeriod), []tftypes.Value{webhook("1", stringValue("Triggered Only"), period(10))}, webhook("1", stringValue("Triggered Only"), period(10))},
		{"both omitted, state has only the period: each is kept as it is", webhook("1", nullString, nullPeriod),
			webhook("1", unknownString, unknownPeriod), []tftypes.Value{webhook("1", nullString, period(10))}, webhook("1", nullString, period(10))},
		{"notify_on set, period omitted, state has neither: the period stays unknown", webhook("1", stringValue("Triggered Only"), nullPeriod),
			webhook("1", stringValue("Triggered Only"), unknownPeriod), []tftypes.Value{webhook("1", nullString, nullPeriod)}, webhook("1", stringValue("Triggered Only"), unknownPeriod)},
		{"period set, notify_on omitted, state has neither: notify_on stays unknown", webhook("1", nullString, period(5)),
			webhook("1", unknownString, period(5)), []tftypes.Value{webhook("1", nullString, nullPeriod)}, webhook("1", unknownString, period(5))},
		{"period set, notify_on omitted, state has notify_on: it is kept", webhook("1", nullString, period(5)),
			webhook("1", unknownString, period(5)), []tftypes.Value{webhook("1", stringValue("Triggered Only"), period(10))}, webhook("1", stringValue("Triggered Only"), period(5))},
		{"both set: nothing changes", webhook("1", stringValue("Triggered Only"), period(5)),
			webhook("1", stringValue("Triggered Only"), period(5)), []tftypes.Value{webhook("1", nullString, nullPeriod)}, webhook("1", stringValue("Triggered Only"), period(5))},
		{"no state webhook matches: both stay unknown", webhook("2", nullString, nullPeriod),
			webhook("2", unknownString, unknownPeriod), []tftypes.Value{webhook("1", nullString, nullPeriod)}, webhook("2", unknownString, unknownPeriod)},
		{"the matching state webhook is picked, not the first one", webhook("2", nullString, nullPeriod),
			webhook("2", unknownString, unknownPeriod),
			[]tftypes.Value{webhook("1", stringValue("Triggered Only"), period(10)), webhook("2", nullString, nullPeriod)},
			webhook("2", nullString, nullPeriod)},
		{"recipients match", nullObject(webhookType, map[string]tftypes.Value{"recipients": tftypes.NewValue(tftypes.Set{ElementType: tftypes.String}, []tftypes.Value{stringValue("a@b.c")})}),
			nullObject(webhookType, map[string]tftypes.Value{"recipients": tftypes.NewValue(tftypes.Set{ElementType: tftypes.String}, []tftypes.Value{stringValue("a@b.c")}), "notify_on": unknownString, "retriggering_period": unknownPeriod}),
			[]tftypes.Value{nullObject(webhookType, map[string]tftypes.Value{"recipients": tftypes.NewValue(tftypes.Set{ElementType: tftypes.String}, []tftypes.Value{stringValue("a@b.c")})})},
			nullObject(webhookType, map[string]tftypes.Value{"recipients": tftypes.NewValue(tftypes.Set{ElementType: tftypes.String}, []tftypes.Value{stringValue("a@b.c")})})},
		{"notify_on is an expression unknown until apply, period omitted, state has neither: both stay unknown",
			webhook("1", unknownString, nullPeriod),
			webhook("1", unknownString, unknownPeriod), []tftypes.Value{webhook("1", nullString, nullPeriod)}, webhook("1", unknownString, unknownPeriod)},
		{"notify_on is an expression unknown until apply, state has both: notify_on stays unknown, the omitted period is kept",
			webhook("1", unknownString, nullPeriod),
			webhook("1", unknownString, unknownPeriod), []tftypes.Value{webhook("1", stringValue("Triggered Only"), period(10))}, webhook("1", unknownString, period(10))},
		{"no configuration webhook matches: both stay unknown",
			webhook("2", nullString, nullPeriod),
			webhook("1", unknownString, unknownPeriod), []tftypes.Value{webhook("1", nullString, nullPeriod)}, webhook("1", unknownString, unknownPeriod)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := withStateAdvancedNotification(tc.planned, tc.state, []tftypes.Value{tc.config}); !got.Equal(tc.want) {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

// The API infers the group_by of a dataprime_threshold alert from its DataPrime query on every create and
// update that sends none, so it is planned unknown when the alert changes and kept when it does not. A
// configured value is planned as configured.
func TestPlanDataprimeThresholdGroupBy(t *testing.T) {
	ctx := context.Background()
	s := alert.Schema()
	rootType := s.Type().TerraformType(ctx)
	armType := attributeType(rootType, "type_definition", "dataprime_threshold")
	queryType := attributeType(armType, "dataprime_query")
	listType := tftypes.List{ElementType: tftypes.String}
	unknownList := tftypes.NewValue(listType, tftypes.UnknownValue)
	nullList := tftypes.NewValue(listType, nil)
	keys := tftypes.NewValue(listType, []tftypes.Value{stringValue("app")})
	alertOf := func(name, query string, groupBy tftypes.Value) tftypes.Value {
		arm := nullObject(armType, map[string]tftypes.Value{
			"dataprime_query": nullObject(queryType, map[string]tftypes.Value{"query": stringValue(query)}),
		})
		td := nullObject(attributeType(rootType, "type_definition"), map[string]tftypes.Value{"dataprime_threshold": arm})
		return nullObject(rootType, map[string]tftypes.Value{"name": stringValue(name), "type_definition": td, "group_by": groupBy})
	}
	const grouped = "source logs | groupby $l.applicationname as app aggregate count() as cnt"
	const other = "source logs | groupby $l.subsystemname as sub aggregate count() as cnt"
	state := alertOf("a", grouped, keys)
	cases := []struct {
		name          string
		config, state tftypes.Value
		// plan is the plan of the framework: an unconfigured computed attribute of a changed alert is unknown.
		plan      tftypes.Value
		wantGroup tftypes.Value
	}{
		{
			name:   "new alert",
			config: alertOf("a", grouped, nullList), state: tftypes.NewValue(rootType, nil),
			plan:      alertOf("a", grouped, unknownList),
			wantGroup: unknownList,
		},
		{
			name:   "changed query",
			config: alertOf("a", other, nullList), state: state,
			plan:      alertOf("a", other, unknownList),
			wantGroup: unknownList,
		},
		{
			name:   "a change of another attribute",
			config: alertOf("b", grouped, nullList), state: state,
			plan:      alertOf("b", grouped, unknownList),
			wantGroup: unknownList,
		},
		{
			name:   "no change keeps the state",
			config: alertOf("a", grouped, nullList), state: state,
			plan:      alertOf("a", grouped, keys),
			wantGroup: keys,
		},
		{
			// The framework plans unconfigured computed values unknown also for a difference that a plan
			// step undoes before the hook, so an alert without a change can arrive with group_by unknown.
			name:   "no change that the framework planned unknown keeps the state",
			config: alertOf("a", grouped, nullList), state: state,
			plan:      alertOf("a", grouped, unknownList),
			wantGroup: keys,
		},
		{
			name:   "configured group_by",
			config: alertOf("a", other, keys), state: state,
			plan:      alertOf("a", other, keys),
			wantGroup: keys,
		},
		{
			name:   "an update of an alert saved before the API read its query shape",
			config: alertOf("b", grouped, nullList), state: alertOf("a", grouped, nullList),
			plan:      alertOf("b", grouped, unknownList),
			wantGroup: unknownList,
		},
		{
			name:   "no change of an alert saved before the API read its query shape",
			config: alertOf("a", grouped, nullList), state: alertOf("a", grouped, nullList),
			plan:      alertOf("a", grouped, unknownList),
			wantGroup: nullList,
		},
		{
			name:   "a changed group_by of an alert saved before the API read its query shape",
			config: alertOf("a", grouped, keys), state: alertOf("a", grouped, nullList),
			plan:      alertOf("a", grouped, keys),
			wantGroup: keys,
		},
	}
	groupByPath := tftypes.NewAttributePath().WithAttributeName("group_by")
	for _, tc := range cases {
		req := resource.ModifyPlanRequest{
			Config: tfsdk.Config{Schema: s, Raw: tc.config},
			State:  tfsdk.State{Schema: s, Raw: tc.state},
			Plan:   tfsdk.Plan{Schema: s, Raw: tc.plan},
		}
		resp := &resource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: s, Raw: tc.plan}}
		modifyAlertPlan(ctx, req, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("%s: %v", tc.name, resp.Diagnostics)
		}
		got, _, err := tftypes.WalkAttributePath(resp.Plan.Raw, groupByPath)
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if !got.(tftypes.Value).Equal(tc.wantGroup) {
			t.Errorf("%s: planned %s = %s, want %s", tc.name, groupByPath, got, tc.wantGroup)
		}
	}
}

// The API sets effective_evaluation_period_minutes on every read. The framework plans it unknown for any
// difference, also one that a plan step undoes, so an alert without a change must keep the state value,
// and group_by must not turn unknown because of it.
func TestPlanEffectiveEvaluationPeriod(t *testing.T) {
	ctx := context.Background()
	s := alert.Schema()
	rootType := s.Type().TerraformType(ctx)
	listType := tftypes.List{ElementType: tftypes.String}
	unknownList := tftypes.NewValue(listType, tftypes.UnknownValue)
	keys := tftypes.NewValue(listType, []tftypes.Value{stringValue("app")})
	unknownPeriod := tftypes.NewValue(tftypes.Number, tftypes.UnknownValue)
	ten := tftypes.NewValue(tftypes.Number, 10)
	for _, arm := range []string{"dataprime_result_count", "dataprime_threshold"} {
		armType := attributeType(rootType, "type_definition", arm)
		queryType := attributeType(armType, "dataprime_query")
		alertOf := func(name string, period, groupBy tftypes.Value) tftypes.Value {
			a := nullObject(armType, map[string]tftypes.Value{
				"dataprime_query":                     nullObject(queryType, map[string]tftypes.Value{"query": stringValue("source logs | count")}),
				"effective_evaluation_period_minutes": period,
			})
			td := nullObject(attributeType(rootType, "type_definition"), map[string]tftypes.Value{arm: a})
			return nullObject(rootType, map[string]tftypes.Value{"name": stringValue(name), "type_definition": td, "group_by": groupBy})
		}
		nullPeriod := tftypes.NewValue(tftypes.Number, nil)
		// The API fills in the group_by of a dataprime_threshold alert. The group_by of a
		// dataprime_result_count alert is what the configuration says, so the plan holds it.
		groupBy, configGroupBy, plannedGroupBy := keys, tftypes.NewValue(listType, nil), unknownList
		if arm == "dataprime_result_count" {
			configGroupBy, plannedGroupBy = keys, keys
		}
		state := alertOf("a", ten, groupBy)
		cases := []struct {
			name             string
			config, plan     tftypes.Value
			wantPeriod, want tftypes.Value
		}{
			{
				name:   "no change that the framework planned unknown keeps the state",
				config: alertOf("a", nullPeriod, configGroupBy), plan: alertOf("a", unknownPeriod, plannedGroupBy),
				wantPeriod: ten, want: groupBy,
			},
			{
				name:   "a change of another attribute",
				config: alertOf("b", nullPeriod, configGroupBy), plan: alertOf("b", unknownPeriod, plannedGroupBy),
				wantPeriod: unknownPeriod,
			},
		}
		for _, tc := range cases {
			req := resource.ModifyPlanRequest{
				Config: tfsdk.Config{Schema: s, Raw: tc.config},
				State:  tfsdk.State{Schema: s, Raw: state},
				Plan:   tfsdk.Plan{Schema: s, Raw: tc.plan},
			}
			resp := &resource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: s, Raw: tc.plan}}
			modifyAlertPlan(ctx, req, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("%s %s: %v", arm, tc.name, resp.Diagnostics)
			}
			periodPath := tftypes.NewAttributePath().WithAttributeName("type_definition").WithAttributeName(arm).WithAttributeName("effective_evaluation_period_minutes")
			got, _, err := tftypes.WalkAttributePath(resp.Plan.Raw, periodPath)
			if err != nil {
				t.Fatalf("%s %s: %v", arm, tc.name, err)
			}
			if !got.(tftypes.Value).Equal(tc.wantPeriod) {
				t.Errorf("%s %s: planned period = %s, want %s", arm, tc.name, got, tc.wantPeriod)
			}
			if tc.want.Type() == nil {
				continue
			}
			gotGroupBy, _, err := tftypes.WalkAttributePath(resp.Plan.Raw, tftypes.NewAttributePath().WithAttributeName("group_by"))
			if err != nil {
				t.Fatalf("%s %s: %v", arm, tc.name, err)
			}
			if !gotGroupBy.(tftypes.Value).Equal(tc.want) {
				t.Errorf("%s %s: planned group_by = %s, want %s", arm, tc.name, gotGroupBy, tc.want)
			}
		}
	}
}

// The API infers the group_by of a metric_threshold or metric_anomaly alert from its PromQL on every create
// and update that sends none, also for an alert that was saved before the API read the shape of its query.
// A state that holds null therefore gets the keys on the first update, and the plan must not pin it to null.
func TestPlanMetricGroupByIsInferredOnUpdate(t *testing.T) {
	ctx := context.Background()
	s := alert.Schema()
	rootType := s.Type().TerraformType(ctx)
	listType := tftypes.List{ElementType: tftypes.String}
	unknownList := tftypes.NewValue(listType, tftypes.UnknownValue)
	nullList := tftypes.NewValue(listType, nil)
	keys := tftypes.NewValue(listType, []tftypes.Value{stringValue("service_name")})
	for _, arm := range []string{"metric_threshold", "metric_anomaly"} {
		armType := attributeType(rootType, "type_definition", arm)
		filterType := attributeType(armType, "metric_filter")
		alertOf := func(name, promql string, groupBy tftypes.Value) tftypes.Value {
			a := nullObject(armType, map[string]tftypes.Value{
				"metric_filter": nullObject(filterType, map[string]tftypes.Value{"promql": stringValue(promql)}),
			})
			td := nullObject(attributeType(rootType, "type_definition"), map[string]tftypes.Value{arm: a})
			return nullObject(rootType, map[string]tftypes.Value{"name": stringValue(name), "type_definition": td, "group_by": groupBy})
		}
		const query = "sum by (service_name) (up) or on() vector(0)"
		const other = "sum by (job) (up)"
		cases := []struct {
			name                string
			config, state, plan tftypes.Value
			want                tftypes.Value
		}{
			{
				name:   "new alert",
				config: alertOf("a", query, nullList), state: tftypes.NewValue(rootType, nil),
				plan: alertOf("a", query, unknownList), want: unknownList,
			},
			{
				name:   "changed query",
				config: alertOf("a", other, nullList), state: alertOf("a", query, keys),
				plan: alertOf("a", other, unknownList), want: unknownList,
			},
			{
				// The case of the customer: the PromQL is as before and the state holds null, but the API
				// infers the keys when the alert is saved.
				name:   "a change of another attribute of an alert whose state holds null",
				config: alertOf("b", query, nullList), state: alertOf("a", query, nullList),
				plan: alertOf("b", query, unknownList), want: unknownList,
			},
			{
				name:   "a change of another attribute of an alert whose state holds the keys",
				config: alertOf("b", query, nullList), state: alertOf("a", query, keys),
				plan: alertOf("b", query, unknownList), want: unknownList,
			},
			{
				name:   "no change keeps the keys",
				config: alertOf("a", query, nullList), state: alertOf("a", query, keys),
				plan: alertOf("a", query, unknownList), want: keys,
			},
			{
				name:   "no change keeps null",
				config: alertOf("a", query, nullList), state: alertOf("a", query, nullList),
				plan: alertOf("a", query, unknownList), want: nullList,
			},
			{
				name:   "configured group_by",
				config: alertOf("b", query, keys), state: alertOf("a", query, nullList),
				plan: alertOf("b", query, keys), want: keys,
			},
		}
		groupByPath := tftypes.NewAttributePath().WithAttributeName("group_by")
		for _, tc := range cases {
			req := resource.ModifyPlanRequest{
				Config: tfsdk.Config{Schema: s, Raw: tc.config},
				State:  tfsdk.State{Schema: s, Raw: tc.state},
				Plan:   tfsdk.Plan{Schema: s, Raw: tc.plan},
			}
			resp := &resource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: s, Raw: tc.plan}}
			modifyAlertPlan(ctx, req, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("%s, %s: %v", arm, tc.name, resp.Diagnostics)
			}
			got, _, err := tftypes.WalkAttributePath(resp.Plan.Raw, groupByPath)
			if err != nil {
				t.Fatalf("%s, %s: %v", arm, tc.name, err)
			}
			if !got.(tftypes.Value).Equal(tc.want) {
				t.Errorf("%s, %s: planned group_by = %s, want %s", arm, tc.name, got, tc.want)
			}
		}
	}
}

// group_by is planned from the alert type only for the types of armsWithConfiguredGroupBy, where the API never
// fills it in and the plan is the configuration, so removing group_by clears it. For every other type the plan
// is the same, with no table: unknown when the alert changes, the state value when it does not, and the
// configured value when there is one.
func TestPlanGroupByPerAlertType(t *testing.T) {
	ctx := context.Background()
	s := alert.Schema()
	rootType := s.Type().TerraformType(ctx)
	listType := tftypes.List{ElementType: tftypes.String}
	unknownList := tftypes.NewValue(listType, tftypes.UnknownValue)
	nullList := tftypes.NewValue(listType, nil)
	keys := tftypes.NewValue(listType, []tftypes.Value{stringValue("a")})
	groupByPath := tftypes.NewAttributePath().WithAttributeName("group_by")
	for _, arm := range slices.Sorted(maps.Keys(schemaArms(t))) {
		alertOf := func(name string, groupBy tftypes.Value) tftypes.Value {
			return nullObject(rootType, map[string]tftypes.Value{
				"name": stringValue(name), "group_by": groupBy, "type_definition": typeDefinitionOf(ctx, map[string]map[string]tftypes.Value{arm: nil}),
			})
		}
		type planCase struct {
			name                string
			config, state, plan tftypes.Value
			want                tftypes.Value
		}
		cases := []planCase{
			{"new alert", alertOf("a", nullList), tftypes.NewValue(rootType, nil), alertOf("a", unknownList), unknownList},
			{"change keeps nothing", alertOf("b", nullList), alertOf("a", keys), alertOf("b", unknownList), unknownList},
			{"change of an alert whose state holds null", alertOf("b", nullList), alertOf("a", nullList), alertOf("b", unknownList), unknownList},
			{"no change keeps the keys", alertOf("a", nullList), alertOf("a", keys), alertOf("a", unknownList), keys},
			{"no change keeps null", alertOf("a", nullList), alertOf("a", nullList), alertOf("a", unknownList), nullList},
			{"configured", alertOf("b", keys), alertOf("a", nullList), alertOf("b", keys), keys},
		}
		if slices.Contains(armsWithConfiguredGroupBy, arm) {
			// The API fills nothing in, so the plan is the configuration: removing group_by clears it.
			cases = []planCase{
				{"new alert", alertOf("a", nullList), tftypes.NewValue(rootType, nil), alertOf("a", unknownList), nullList},
				{"change", alertOf("b", nullList), alertOf("a", keys), alertOf("b", unknownList), nullList},
				{"group_by removed from an unchanged alert", alertOf("a", nullList), alertOf("a", keys), alertOf("a", unknownList), nullList},
				{"no change", alertOf("a", nullList), alertOf("a", nullList), alertOf("a", unknownList), nullList},
				{"configured", alertOf("b", keys), alertOf("a", nullList), alertOf("b", keys), keys},
			}
		}
		for _, tc := range cases {
			req := resource.ModifyPlanRequest{
				Config: tfsdk.Config{Schema: s, Raw: tc.config},
				State:  tfsdk.State{Schema: s, Raw: tc.state},
				Plan:   tfsdk.Plan{Schema: s, Raw: tc.plan},
			}
			resp := &resource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: s, Raw: tc.plan}}
			if diags := planGroupBy(ctx, req, resp); diags.HasError() {
				t.Fatalf("%s, %s: %v", arm, tc.name, diags)
			}
			got, _, err := tftypes.WalkAttributePath(resp.Plan.Raw, groupByPath)
			if err != nil {
				t.Fatalf("%s, %s: %v", arm, tc.name, err)
			}
			if !got.(tftypes.Value).Equal(tc.want) {
				t.Errorf("%s, %s: planned group_by = %s, want %s", arm, tc.name, got, tc.want)
			}
		}
	}
}
