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
	"reflect"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"

	alertapi "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/alert_definitions_service"
	"github.com/coralogix/terraform-provider-coralogix/internal/provider/generated/alert"
)

// beforeFlattenAlert gives the values that the API leaves out the released form, and reads a case setting that the API leaves out, or returns as UNSPECIFIED, as the
// value that the schema defaults to: auto resolve is enabled, and an enrichment query is DataPrime.
func beforeFlattenAlert(_ context.Context, v *alertapi.AlertDef) diag.Diagnostics {
	if v == nil || v.AlertDefProperties == nil {
		return nil
	}
	fillReleasedReads(reflect.ValueOf(v.AlertDefProperties))
	if v.AlertDefProperties.CaseSettings == nil {
		return nil
	}
	settings := v.AlertDefProperties.CaseSettings
	if settings.AutoResolveMode == nil || *settings.AutoResolveMode == alertapi.ALERTDEFCASEAUTORESOLVEMODE_ALERT_DEF_CASE_AUTO_RESOLVE_MODE_UNSPECIFIED {
		enabled := alertapi.ALERTDEFCASEAUTORESOLVEMODE_ALERT_DEF_CASE_AUTO_RESOLVE_MODE_ENABLED
		settings.AutoResolveMode = &enabled
	}
	for i := range settings.EnrichmentQueries {
		query := &settings.EnrichmentQueries[i]
		if query.Type == nil || *query.Type == alertapi.ALERTDEFCASEENRICHMENTQUERYTYPE_ALERT_DEF_CASE_ENRICHMENT_QUERY_TYPE_UNSPECIFIED {
			dataprime := alertapi.ALERTDEFCASEENRICHMENTQUERYTYPE_ALERT_DEF_CASE_ENRICHMENT_QUERY_TYPE_DATAPRIME
			query.Type = &dataprime
		}
	}
	return nil
}

// afterFlattenAlert gives an empty group_by and an empty labels map the form that the plan has, and shows
// the schedule in the UTC offset of the model.
func afterFlattenAlert(_ context.Context, m *alert.AlertDefModel, v *alertapi.AlertDef) diag.Diagnostics {
	m.GroupByKeys = emptyGroupByForm(m.GroupByKeys, v)
	// The schema rejects an empty labels map, so the one that the API returns for an alert without labels is null.
	if !m.EntityLabels.IsUnknown() && len(m.EntityLabels.Elements()) == 0 {
		m.EntityLabels = types.MapNull(types.StringType)
	}
	if v == nil || v.AlertDefProperties == nil {
		return nil
	}
	return scheduleFromUTC(m.Schedule, v.AlertDefProperties.ActiveOn)
}

// armsReadingEmptyGroupByAsList are the alert types whose empty group_by the released resource read as the
// empty list, not as null. The read keeps that form so that no state changes.
var armsReadingEmptyGroupByAsList = []string{"slo_threshold", "tracing_threshold", "flow"}

// emptyGroupByForm gives an empty group_by the form that the released resource read: the empty list for an
// alert type of armsReadingEmptyGroupByAsList, null for any other.
func emptyGroupByForm(groupBy types.List, v *alertapi.AlertDef) types.List {
	if len(groupBy.Elements()) > 0 || groupBy.IsUnknown() {
		return groupBy
	}
	if v != nil && v.AlertDefProperties != nil {
		for _, arm := range armsReadingEmptyGroupByAsList {
			if apiArmIsSet(v.AlertDefProperties, arm) {
				return types.ListValueMust(types.StringType, []attr.Value{})
			}
		}
	}
	return types.ListNull(types.StringType)
}

// apiArmIsSet reports whether the API alert sets the arm of type_definition. The field of the API alert
// has the name of the arm in Go case; an arm without one is not set.
func apiArmIsSet(p *alertapi.AlertDefProperties, arm string) bool {
	field := reflect.ValueOf(p).Elem().FieldByName(goFieldName(arm))
	return field.IsValid() && field.Kind() == reflect.Pointer && !field.IsNil()
}

// goFieldName returns the Go name of an arm: slo_threshold is SloThreshold.
func goFieldName(arm string) string {
	parts := strings.Split(arm, "_")
	for i, part := range parts {
		if part != "" {
			parts[i] = strings.ToUpper(part[:1]) + part[1:]
		}
	}
	return strings.Join(parts, "")
}

var destinationsPath = path.Root("notification_group").AtName("destinations")

// afterReadAlert reads an empty description as null (keepDescriptionUnset) and keeps retriggering_period_minutes of a destination null where the plan or the prior
// state has none. The API gives a destination without a period the cadence of the incident and returns
// it: writing that value to the state would fail the apply and pin the inherited value on the next
// update. A state upgrade has no prior value, and a prior schema could not set the period, so every
// returned value is the inherited one.
func afterReadAlert(ctx context.Context, state *tfsdk.State, prior any) diag.Diagnostics {
	diags := keepDescriptionUnset(ctx, state, prior)
	if diags.HasError() {
		return diags
	}
	diags = append(diags, keepPlannedEmptyAccessPolicy(ctx, state, prior)...)
	if diags.HasError() {
		return diags
	}
	diags = append(diags, keepDestinationPeriodsUnset(ctx, state, prior)...)
	if diags.HasError() {
		return diags
	}
	return append(diags, keepConfiguredRowsAsPermutations(ctx, state, prior)...)
}

// keepConfiguredRowsAsPermutations keeps the use_rows_as_permutations of an analytics_threshold alert that
// the plan or the prior state holds, when the API returns another value. The API derives the value from the
// DataPrime query (true when the query has group-by keys), so a configured value that disagrees reads back as
// the derived one, and the apply would fail with an inconsistent result. The attribute is deprecated, and the
// derived value is ignored. An omitted value is unknown in the plan, so the API value stays; an import and a
// state upgrade have no prior value and read the API value.
func keepConfiguredRowsAsPermutations(ctx context.Context, state *tfsdk.State, prior any) diag.Diagnostics {
	data, ok := prior.(priorData)
	if !ok || data == nil {
		return nil
	}
	var kept, read types.Bool
	if diags := data.GetAttribute(ctx, rowsAsPermutationsPath, &kept); diags.HasError() || kept.IsNull() || kept.IsUnknown() {
		return diags
	}
	// An alert that is not an analytics_threshold in the response has no such attribute to keep: setting it
	// would create the arm.
	var arm types.Object
	if diags := state.GetAttribute(ctx, rowsAsPermutationsPath.ParentPath(), &arm); diags.HasError() || arm.IsNull() || arm.IsUnknown() {
		return diags
	}
	if diags := state.GetAttribute(ctx, rowsAsPermutationsPath, &read); diags.HasError() || read.Equal(kept) {
		return diags
	}
	return state.SetAttribute(ctx, rowsAsPermutationsPath, kept)
}

// keepPlannedEmptyAccessPolicy keeps a planned "" in access_policy after a write. The "" says that the
// alert has no policy: Update sends a delete, and the read after the write finds none, which a Read folds
// to null. The result of an apply must hold the planned value, so a write keeps the "". The next Read folds
// it as before. A Create with "" sends no delete: a policy that Coralogix writes by default shows on the
// next Read, and the next apply deletes it.
func keepPlannedEmptyAccessPolicy(ctx context.Context, state *tfsdk.State, prior any) diag.Diagnostics {
	plan, ok := prior.(tfsdk.Plan)
	if !ok {
		return nil
	}
	var planned types.String
	if diags := plan.GetAttribute(ctx, accessPolicyPath, &planned); diags.HasError() || planned.IsNull() || planned.IsUnknown() || planned.ValueString() != "" {
		return diags
	}
	return state.SetAttribute(ctx, accessPolicyPath, planned)
}

var descriptionAttrPath = path.Root("description")

// keepDescriptionUnset reads the "" that the API returns for a cleared description as null, unless the
// plan or the prior state holds a configured "". The API returns no description for an alert that never
// had one, so an empty one only follows a Replace that cleared it. An import and a state upgrade have no
// prior value, so they read null.
func keepDescriptionUnset(ctx context.Context, state *tfsdk.State, prior any) diag.Diagnostics {
	var description types.String
	if diags := state.GetAttribute(ctx, descriptionAttrPath, &description); diags.HasError() || description.IsNull() || description.IsUnknown() || description.ValueString() != "" {
		return diags
	}
	if data, ok := prior.(priorData); ok && data != nil {
		var kept types.String
		if diags := data.GetAttribute(ctx, descriptionAttrPath, &kept); diags.HasError() {
			return diags
		}
		if !kept.IsNull() && !kept.IsUnknown() && kept.ValueString() == "" {
			return nil
		}
	}
	return state.SetAttribute(ctx, descriptionAttrPath, types.StringNull())
}

// excessGroupsPath holds the additional notification groups, whose destinations behave as those of
// notification_group.
var excessGroupsPath = path.Root("notification_group_excess")

// keepDestinationPeriodsUnset clears retriggering_period_minutes where the plan or prior state has none,
// in notification_group and in each item of notification_group_excess.
func keepDestinationPeriodsUnset(ctx context.Context, state *tfsdk.State, prior any) diag.Diagnostics {
	diags := keepDestinationPeriodsUnsetAt(ctx, state, prior, destinationsPath)
	if diags.HasError() {
		return diags
	}
	var groups types.List
	if groupDiags := state.GetAttribute(ctx, excessGroupsPath, &groups); groupDiags.HasError() || groups.IsNull() || groups.IsUnknown() {
		return append(diags, groupDiags...)
	}
	for i := range groups.Elements() {
		diags.Append(keepDestinationPeriodsUnsetAt(ctx, state, prior, excessGroupsPath.AtListIndex(i).AtName("destinations"))...)
		if diags.HasError() {
			return diags
		}
	}
	return diags
}

// keepDestinationPeriodsUnsetAt clears retriggering_period_minutes of the destinations at destinationsPath
// where the plan or prior state has none.
func keepDestinationPeriodsUnsetAt(ctx context.Context, state *tfsdk.State, prior any, destinationsPath path.Path) diag.Diagnostics {
	var destinations types.List
	if diags := state.GetAttribute(ctx, destinationsPath, &destinations); diags.HasError() || destinations.IsNull() || destinations.IsUnknown() {
		return diags
	}
	keep := func(int) bool { return true }
	if data, ok := prior.(priorData); ok && data != nil {
		var kept types.List
		if diags := data.GetAttribute(ctx, destinationsPath, &kept); diags.HasError() || kept.IsNull() || kept.IsUnknown() {
			return nil
		}
		keep = func(i int) bool { return i < len(kept.Elements()) && periodIsUnset(kept.Elements()[i]) }
	}
	cleared, diags := clearDestinationPeriods(destinations, keep)
	if diags.HasError() {
		return diags
	}
	return state.SetAttribute(ctx, destinationsPath, cleared)
}

// periodIsUnset reports whether a destination has no retriggering_period_minutes value.
func periodIsUnset(destination attr.Value) bool {
	object, ok := destination.(types.Object)
	if !ok || object.IsNull() || object.IsUnknown() {
		return false
	}
	period, found := object.Attributes()["retriggering_period_minutes"]
	return !found || period.IsNull() || period.IsUnknown()
}

// clearDestinationPeriods sets retriggering_period_minutes to null on each destination that clear
// selects by its index.
func clearDestinationPeriods(destinations types.List, clear func(int) bool) (types.List, diag.Diagnostics) {
	elements := destinations.Elements()
	out := make([]attr.Value, len(elements))
	for i, element := range elements {
		object, ok := element.(types.Object)
		if !ok || object.IsNull() || object.IsUnknown() || !clear(i) {
			out[i] = element
			continue
		}
		attrs := object.Attributes()
		if _, found := attrs["retriggering_period_minutes"]; !found {
			out[i] = element
			continue
		}
		attrs["retriggering_period_minutes"] = types.Int64Null()
		cleared, diags := types.ObjectValue(object.AttributeTypes(context.Background()), attrs)
		if diags.HasError() {
			return destinations, diags
		}
		out[i] = cleared
	}
	return types.ListValue(destinations.ElementType(context.Background()), out)
}
