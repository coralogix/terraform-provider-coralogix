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
	"fmt"
	"strconv"
	"time"

	cs "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/case_settings_service"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type CaseSettingsModel struct {
	ID                      types.String                  `tfsdk:"id"`
	Name                    types.String                  `tfsdk:"name"`
	GlobalIndicatorSettings *GlobalIndicatorSettingsModel `tfsdk:"global_indicator_settings"`
	CaseLifecycle           *CaseLifecycleModel           `tfsdk:"case_lifecycle"`
	CreateTime              types.String                  `tfsdk:"create_time"`
	UpdateTime              types.String                  `tfsdk:"update_time"`
}

type GlobalIndicatorSettingsModel struct {
	Enabled             types.Bool                `tfsdk:"enabled"`
	FilteringConditions []FilteringConditionModel `tfsdk:"filtering_conditions"`
}

type FilteringConditionModel struct {
	Enabled      types.Bool         `tfsdk:"enabled"`
	Priorities   []types.String     `tfsdk:"priorities"`
	EntityLabels []EntityLabelModel `tfsdk:"entity_labels"`
}

type EntityLabelModel struct {
	Key   types.String `tfsdk:"key"`
	Value types.String `tfsdk:"value"`
}

type CaseLifecycleModel struct {
	SuppressionPeriod        timetypes.GoDuration `tfsdk:"suppression_period"`
	ResolutionSnoozePeriod   timetypes.GoDuration `tfsdk:"resolution_snooze_period"`
	AlertSuppressionStrategy types.String         `tfsdk:"alert_suppression_strategy"`
	AutoResolve              *AutoResolveModel    `tfsdk:"auto_resolve"`
	AutoClose                types.Object         `tfsdk:"auto_close"`
	Kpi                      *KpiModel            `tfsdk:"kpi"`
}

type AutoResolveModel struct {
	Enabled        types.Bool           `tfsdk:"enabled"`
	InactivePeriod timetypes.GoDuration `tfsdk:"inactive_period"`
}

var autoCloseAttrTypes = map[string]attr.Type{
	"post_resolution_period": timetypes.GoDurationType{},
}

type KpiModel struct {
	Thresholds []KpiThresholdModel `tfsdk:"thresholds"`
}

type KpiThresholdModel struct {
	Enabled   types.Bool           `tfsdk:"enabled"`
	Priority  types.String         `tfsdk:"priority"`
	Type      types.String         `tfsdk:"type"`
	Threshold timetypes.GoDuration `tfsdk:"threshold"`
}

func expandCreateRequest(m *CaseSettingsModel) (*cs.CreateCaseSettingsRequest, diag.Diagnostics) {
	gis, diags := expandGlobalIndicatorSettings(m.GlobalIndicatorSettings)
	cl, d := expandCaseLifecycle(m.CaseLifecycle)
	diags.Append(d...)
	if diags.HasError() {
		return nil, diags
	}
	return &cs.CreateCaseSettingsRequest{
		Name:                    stringPointer(m.Name),
		GlobalIndicatorSettings: *gis,
		CaseLifecycle:           *cl,
	}, diags
}

func expandUpdateRequest(m *CaseSettingsModel) (*cs.UpdateCaseSettingsRequest, diag.Diagnostics) {
	gis, diags := expandGlobalIndicatorSettings(m.GlobalIndicatorSettings)
	cl, d := expandCaseLifecycle(m.CaseLifecycle)
	diags.Append(d...)
	if diags.HasError() {
		return nil, diags
	}
	return &cs.UpdateCaseSettingsRequest{
		Name:                    stringPointer(m.Name),
		GlobalIndicatorSettings: gis,
		CaseLifecycle:           cl,
	}, diags
}

func expandGlobalIndicatorSettings(m *GlobalIndicatorSettingsModel) (*cs.GlobalIndicatorSettings, diag.Diagnostics) {
	out := &cs.GlobalIndicatorSettings{}
	if m == nil {
		return out, nil
	}
	out.Enabled = boolPointer(m.Enabled)
	if m.FilteringConditions == nil {
		return out, nil
	}
	out.FilteringConditions = make([]cs.IndicatorFilter, 0, len(m.FilteringConditions))
	for _, fc := range m.FilteringConditions {
		out.FilteringConditions = append(out.FilteringConditions, expandFilteringCondition(fc))
	}
	return out, nil
}

func expandFilteringCondition(m FilteringConditionModel) cs.IndicatorFilter {
	out := cs.IndicatorFilter{Enabled: boolPointer(m.Enabled)}

	priorities := cs.IndicatorPriorityFilter{}
	if m.Priorities == nil {
		priorities.All = map[string]interface{}{}
	} else {
		items := make([]cs.IndicatorPriority, 0, len(m.Priorities))
		for _, p := range m.Priorities {
			items = append(items, cs.IndicatorPriority(p.ValueString()))
		}
		priorities.Values = &cs.IndicatorPriorityFilterValues{Items: items}
	}
	out.Priorities = &priorities

	labels := cs.EntityLabelFilter{}
	if m.EntityLabels == nil {
		labels.All = map[string]interface{}{}
	} else {
		items := make([]cs.V1KeyValue, 0, len(m.EntityLabels))
		for _, l := range m.EntityLabels {
			items = append(items, cs.V1KeyValue{Key: l.Key.ValueString(), Value: l.Value.ValueString()})
		}
		labels.Values = &cs.EntityLabelFilterValues{Items: items}
	}
	out.EntityLabels = &labels
	return out
}

func expandCaseLifecycle(m *CaseLifecycleModel) (*cs.CaseLifecycle, diag.Diagnostics) {
	out := &cs.CaseLifecycle{}
	if m == nil {
		return out, nil
	}
	var diags diag.Diagnostics
	out.SuppressionPeriod = expandDuration(m.SuppressionPeriod, &diags)
	out.ResolutionSnoozePeriod = expandDuration(m.ResolutionSnoozePeriod, &diags)
	if !m.AlertSuppressionStrategy.IsNull() && !m.AlertSuppressionStrategy.IsUnknown() {
		s := cs.AlertSuppressionStrategy(m.AlertSuppressionStrategy.ValueString())
		out.AlertSuppressionStrategy = &s
	}
	if m.AutoResolve != nil {
		out.AutoResolve = &cs.AutoResolveConfig{
			Enabled:        boolPointer(m.AutoResolve.Enabled),
			InactivePeriod: expandDuration(m.AutoResolve.InactivePeriod, &diags),
		}
	}
	if !m.AutoClose.IsNull() && !m.AutoClose.IsUnknown() {
		if period, ok := m.AutoClose.Attributes()["post_resolution_period"].(timetypes.GoDuration); ok {
			if p := expandDuration(period, &diags); p != nil {
				out.AutoClose = &cs.AutoCloseConfig{PostResolutionPeriod: *p}
			}
		}
	}
	if m.Kpi != nil {
		out.Kpi = &cs.CaseKPIs{Thresholds: expandKpiThresholds(m.Kpi.Thresholds, &diags)}
	}
	return out, diags
}

func expandKpiThresholds(thresholds []KpiThresholdModel, diags *diag.Diagnostics) []cs.KPISettings {
	out := make([]cs.KPISettings, 0, len(thresholds))
	for _, t := range thresholds {
		priority := cs.CasePriority(t.Priority.ValueString())
		kpiType := cs.KPIType(t.Type.ValueString())
		out = append(out, cs.KPISettings{
			Enabled:   boolPointer(t.Enabled),
			Priority:  &priority,
			Type:      &kpiType,
			Threshold: expandDuration(t.Threshold, diags),
		})
	}
	return out
}

func expandDuration(v timetypes.GoDuration, diags *diag.Diagnostics) *string {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	d, ds := v.ValueGoDuration()
	diags.Append(ds...)
	if ds.HasError() {
		return nil
	}
	s := strconv.FormatFloat(d.Seconds(), 'f', -1, 64) + "s"
	return &s
}

func flattenCaseSettings(in *cs.CaseSettings) (*CaseSettingsModel, diag.Diagnostics) {
	var diags diag.Diagnostics
	cl := flattenCaseLifecycle(&in.CaseLifecycle, &diags)
	if diags.HasError() {
		return nil, diags
	}
	return &CaseSettingsModel{
		ID:                      types.StringValue(in.Id),
		Name:                    types.StringPointerValue(in.Name),
		GlobalIndicatorSettings: flattenGlobalIndicatorSettings(&in.GlobalIndicatorSettings),
		CaseLifecycle:           cl,
		CreateTime:              flattenTime(in.CreateTime),
		UpdateTime:              flattenTime(in.UpdateTime),
	}, diags
}

func flattenGlobalIndicatorSettings(in *cs.GlobalIndicatorSettings) *GlobalIndicatorSettingsModel {
	out := &GlobalIndicatorSettingsModel{Enabled: flattenBool(in.Enabled)}
	if len(in.FilteringConditions) == 0 {
		return out
	}
	out.FilteringConditions = make([]FilteringConditionModel, 0, len(in.FilteringConditions))
	for _, fc := range in.FilteringConditions {
		out.FilteringConditions = append(out.FilteringConditions, flattenFilteringCondition(fc))
	}
	return out
}

func flattenFilteringCondition(in cs.IndicatorFilter) FilteringConditionModel {
	out := FilteringConditionModel{Enabled: flattenBool(in.Enabled)}
	if in.Priorities != nil && in.Priorities.Values != nil && len(in.Priorities.Values.Items) > 0 {
		out.Priorities = make([]types.String, 0, len(in.Priorities.Values.Items))
		for _, p := range in.Priorities.Values.Items {
			out.Priorities = append(out.Priorities, types.StringValue(string(p)))
		}
	}
	if in.EntityLabels != nil && in.EntityLabels.Values != nil && len(in.EntityLabels.Values.Items) > 0 {
		out.EntityLabels = make([]EntityLabelModel, 0, len(in.EntityLabels.Values.Items))
		for _, l := range in.EntityLabels.Values.Items {
			out.EntityLabels = append(out.EntityLabels, EntityLabelModel{Key: types.StringValue(l.Key), Value: types.StringValue(l.Value)})
		}
	}
	return out
}

func flattenCaseLifecycle(in *cs.CaseLifecycle, diags *diag.Diagnostics) *CaseLifecycleModel {
	out := &CaseLifecycleModel{
		AutoClose:                types.ObjectNull(autoCloseAttrTypes),
		SuppressionPeriod:        flattenDuration(in.SuppressionPeriod, diags),
		ResolutionSnoozePeriod:   flattenDuration(in.ResolutionSnoozePeriod, diags),
		AlertSuppressionStrategy: types.StringNull(),
	}
	if in.AlertSuppressionStrategy != nil && *in.AlertSuppressionStrategy != cs.ALERTSUPPRESSIONSTRATEGY_ALERT_SUPPRESSION_STRATEGY_UNSPECIFIED {
		out.AlertSuppressionStrategy = types.StringValue(string(*in.AlertSuppressionStrategy))
	}
	if in.AutoResolve != nil {
		out.AutoResolve = &AutoResolveModel{
			Enabled:        flattenBool(in.AutoResolve.Enabled),
			InactivePeriod: flattenDuration(in.AutoResolve.InactivePeriod, diags),
		}
	}
	if in.AutoClose != nil && in.AutoClose.PostResolutionPeriod != "" {
		autoClose, d := types.ObjectValue(autoCloseAttrTypes, map[string]attr.Value{
			"post_resolution_period": flattenDuration(&in.AutoClose.PostResolutionPeriod, diags),
		})
		diags.Append(d...)
		out.AutoClose = autoClose
	}
	if in.Kpi != nil && len(in.Kpi.Thresholds) > 0 {
		out.Kpi = &KpiModel{Thresholds: flattenKpiThresholds(in.Kpi.Thresholds, diags)}
	}
	return out
}

func flattenKpiThresholds(in []cs.KPISettings, diags *diag.Diagnostics) []KpiThresholdModel {
	out := make([]KpiThresholdModel, 0, len(in))
	for _, t := range in {
		m := KpiThresholdModel{
			Enabled:   flattenBool(t.Enabled),
			Priority:  types.StringNull(),
			Type:      types.StringNull(),
			Threshold: flattenDuration(t.Threshold, diags),
		}
		if t.Priority != nil && *t.Priority != cs.CASEPRIORITY_CASE_PRIORITY_UNSPECIFIED {
			m.Priority = types.StringValue(string(*t.Priority))
		}
		if t.Type != nil && *t.Type != cs.KPITYPE_KPI_TYPE_UNSPECIFIED {
			m.Type = types.StringValue(string(*t.Type))
		}
		out = append(out, m)
	}
	return out
}

func flattenDuration(v *string, diags *diag.Diagnostics) timetypes.GoDuration {
	if v == nil || *v == "" {
		return timetypes.NewGoDurationNull()
	}
	if _, err := time.ParseDuration(*v); err != nil {
		diags.AddError("Invalid duration in Case settings response", fmt.Sprintf("The API returned the duration %q, which is not a valid duration: %s", *v, err))
		return timetypes.NewGoDurationNull()
	}
	return timetypes.NewGoDurationValueFromStringMust(*v)
}

func flattenTime(t time.Time) types.String {
	if t.IsZero() {
		return types.StringNull()
	}
	return types.StringValue(t.UTC().Format(time.RFC3339Nano))
}

func flattenBool(v *bool) types.Bool {
	return types.BoolValue(v != nil && *v)
}

func boolPointer(v types.Bool) *bool {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	b := v.ValueBool()
	return &b
}

func stringPointer(v types.String) *string {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	s := v.ValueString()
	return &s
}
