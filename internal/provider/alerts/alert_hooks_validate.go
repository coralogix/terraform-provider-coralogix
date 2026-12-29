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
	"fmt"
	"maps"
	"reflect"
	"slices"
	"sync"

	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"

	alertapi "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/alert_definitions_service"
	"github.com/coralogix/terraform-provider-coralogix/internal/provider/generated/alert"
)

const priorityDeprecationMessage = "This field will be removed in the future in favor of the 'override' property where possible."

const noDataPolicyUnspecifiedDeprecationMessage = "`UNSPECIFIED` is a protobuf sentinel, not a UI option. " +
	"Omit `no_data_policy` entirely for the same legacy no-data handling, or set `state` to one of " +
	"`OK`, `ALERTING`, `KEEP_LAST`, or `NO_DATA`. `UNSPECIFIED` will be rejected in a future provider release."

// arms of type_definition that take no group_by. logs_new_value is also in groupByArms: the API derives its
// group_by from the rules, the configuration cannot set it. TestGroupByTablesCoverTheSchemaArms checks that
// each one exists.
var armsWithoutGroupBy = []string{"logs_immediate", "logs_new_value", "tracing_immediate"}

// analyticsArms are the arms of type_definition that have a no_data_policy and are not in
// noDataPolicyReadAsEmpty (alert_hooks_defaults.go). The API returns a missing no_data_policy of these arms as
// null, so the policy must not be empty. The schema gives the list, so a new alert type with a no_data_policy
// joins it with no edit. The list promises only no_data_policy. A new arm can lack every other attribute that
// today's arms share, so a consumer reads any other attribute through armAttribute.
var analyticsArms = sync.OnceValue(func() []string {
	typeDefinition, ok := alert.Schema().Attributes["type_definition"].(schema.SingleNestedAttribute)
	if !ok {
		return []string{}
	}
	return deriveAnalyticsArms(typeDefinition.Attributes, apiArmType)
})

// apiArmType returns the API type of an arm of type_definition, or nil when the API alert has no such arm.
func apiArmType(arm string) reflect.Type {
	field, ok := reflect.TypeOf(alertapi.AlertDefProperties{}).FieldByName(goFieldName(arm))
	if !ok || field.Type.Kind() != reflect.Pointer {
		return nil
	}
	return field.Type.Elem()
}

// deriveAnalyticsArms returns, sorted, the arms that have a no_data_policy and whose API type
// (armType) is not in noDataPolicyReadAsEmpty.
func deriveAnalyticsArms(arms map[string]schema.Attribute, armType func(string) reflect.Type) []string {
	derived := []string{}
	for _, arm := range slices.Sorted(maps.Keys(arms)) {
		if armHasAttribute(arms[arm], "no_data_policy") && !isNoDataPolicyReadAsEmpty(armType(arm)) {
			derived = append(derived, arm)
		}
	}
	return derived
}

// armHasAttribute reports whether the arm has a direct attribute of that name.
func armHasAttribute(arm schema.Attribute, name string) bool {
	object, ok := arm.(schema.SingleNestedAttribute)
	if !ok {
		return false
	}
	_, found := object.Attributes[name]
	return found
}

// validateAlertConfig checks what no attribute validator of the generated schema states.
func validateAlertConfig(ctx context.Context, config tfsdk.Config) diag.Diagnostics {
	var diags diag.Diagnostics
	var typeDefinition types.Object
	diags.Append(config.GetAttribute(ctx, path.Root("type_definition"), &typeDefinition)...)
	if diags.HasError() {
		return diags
	}
	diags.Append(warnPriorityDeprecated(ctx, config, typeDefinition)...)
	diags.Append(checkGroupBy(ctx, config, typeDefinition)...)
	diags.Append(checkGroupByFor(ctx, config, typeDefinition)...)
	diags.Append(warnNoDataPolicyUnspecified(typeDefinition)...)
	diags.Append(checkAnalyticsNoDataPolicy(typeDefinition)...)
	diags.Append(checkAnalyticsRuleCount(ctx, config, typeDefinition)...)
	diags.Append(checkResultCountOperator(typeDefinition)...)
	diags.Append(warnEvaluationPeriodLongerThanTimeframe(ctx, config, typeDefinition)...)
	diags.Append(checkWebhookTargets(ctx, config)...)
	diags.Append(checkFlowAlertDefs(typeDefinition)...)
	return diags
}

// armIsSet reports whether type_definition sets the arm. An arm with an unknown value does not count.
func armIsSet(typeDefinition types.Object, arm string) bool {
	if typeDefinition.IsNull() || typeDefinition.IsUnknown() {
		return false
	}
	value, ok := typeDefinition.Attributes()[arm].(types.Object)
	return ok && !value.IsNull() && !value.IsUnknown()
}

// armAttribute returns the attribute name of the arm of type_definition. It returns false when the arm is not
// set (as in armIsSet) or the arm has no such attribute. A list of arms derived from one attribute promises
// only that attribute, so a consumer of the list reads every other attribute with this function and skips
// the arm when it is missing. A path to a missing attribute fails validate or plan.
func armAttribute(typeDefinition types.Object, arm, name string) (attr.Value, bool) {
	if !armIsSet(typeDefinition, arm) {
		return nil, false
	}
	object, ok := typeDefinition.Attributes()[arm].(types.Object)
	if !ok {
		return nil, false
	}
	value, found := object.Attributes()[name]
	return value, found
}

// anyArmHasOverrideRules reports whether type_definition sets an arm whose rules have an override block
// and sets those rules, so that the top level priority is deprecated for it. The schema states it: no table
// is needed, and a new alert type with such rules is covered. Rules that are null or empty do not count:
// an dataprime_result_count alert without rules fires at the top level priority.
func anyArmHasOverrideRules(ctx context.Context, typeDefinition types.Object) bool {
	if typeDefinition.IsNull() || typeDefinition.IsUnknown() {
		return false
	}
	for arm, value := range typeDefinition.Attributes() {
		if armIsSet(typeDefinition, arm) && typeHasOverrideRules(value.Type(ctx)) && setsRules(value) {
			return true
		}
	}
	return false
}

// setsRules reports whether an object sets a rules collection, directly or in a nested object. An unknown
// collection counts: it may hold rules.
func setsRules(value attr.Value) bool {
	object, ok := value.(types.Object)
	if !ok || object.IsNull() || object.IsUnknown() {
		return false
	}
	for name, child := range object.Attributes() {
		if rules, ok := child.(interface{ Elements() []attr.Value }); ok && name == "rules" && !child.IsNull() && (child.IsUnknown() || len(rules.Elements()) > 0) {
			return true
		}
		if setsRules(child) {
			return true
		}
	}
	return false
}

// typeHasOverrideRules reports whether an arm has a rules collection whose items have an override block,
// directly or in a nested object (the slo_threshold rules sit in error_budget and burn_rate).
func typeHasOverrideRules(t attr.Type) bool {
	object, ok := t.(types.ObjectType)
	if !ok {
		return false
	}
	for name, child := range object.AttrTypes {
		if name == "rules" && rulesTypeHasOverride(child) || typeHasOverrideRules(child) {
			return true
		}
	}
	return false
}

func rulesTypeHasOverride(rules attr.Type) bool {
	var element attr.Type
	switch r := rules.(type) {
	case types.ListType:
		element = r.ElemType
	case types.SetType:
		element = r.ElemType
	default:
		return false
	}
	object, ok := element.(types.ObjectType)
	if !ok {
		return false
	}
	_, ok = object.AttrTypes["override"]
	return ok
}

func anyArmIsSet(typeDefinition types.Object, arms []string) bool {
	for _, arm := range arms {
		if armIsSet(typeDefinition, arm) {
			return true
		}
	}
	return false
}

// warnPriorityDeprecated warns about the top level priority of an alert type that has a rule override.
func warnPriorityDeprecated(ctx context.Context, config tfsdk.Config, typeDefinition types.Object) diag.Diagnostics {
	var priority types.String
	diags := config.GetAttribute(ctx, path.Root("priority"), &priority)
	if diags.HasError() || priority.IsNull() || priority.IsUnknown() {
		return diags
	}
	if anyArmHasOverrideRules(ctx, typeDefinition) {
		diags.AddAttributeWarning(path.Root("priority"), "Deprecated Attribute", priorityDeprecationMessage)
	}
	return diags
}

// checkGroupBy rejects group_by for the alert types that cannot group.
func checkGroupBy(ctx context.Context, config tfsdk.Config, typeDefinition types.Object) diag.Diagnostics {
	var groupBy types.List
	diags := config.GetAttribute(ctx, path.Root("group_by"), &groupBy)
	if diags.HasError() || groupBy.IsNull() || groupBy.IsUnknown() {
		return diags
	}
	if anyArmIsSet(typeDefinition, armsWithoutGroupBy) {
		diags.AddError("group_by", "Group by is not allowed for logs_immediate, logs_new_value, tracing_immediate alert types.")
	}
	return diags
}

// logsRatioGroupByForBoth is the value of group_by_for that the API stores for an alert without group-by keys,
// whatever was sent. The provider reads it back for every such alert, so it is valid without group_by.
const logsRatioGroupByForBoth = "Both"

// checkGroupByFor requires a non-empty group_by when logs_ratio_threshold sets group_by_for to "Numerator Only"
// or "Denominator Only". The API stores "Both" when there are no group-by keys, so these two values could not
// be read back, and "Both" needs no group_by.
func checkGroupByFor(ctx context.Context, config tfsdk.Config, typeDefinition types.Object) diag.Diagnostics {
	if !armIsSet(typeDefinition, "logs_ratio_threshold") {
		return nil
	}
	groupByFor := path.Root("type_definition").AtName("logs_ratio_threshold").AtName("group_by_for")
	var value types.String
	diags := config.GetAttribute(ctx, groupByFor, &value)
	if diags.HasError() || value.IsNull() || value.IsUnknown() || value.ValueString() == logsRatioGroupByForBoth {
		return diags
	}
	var groupBy types.List
	diags.Append(config.GetAttribute(ctx, path.Root("group_by"), &groupBy)...)
	if diags.HasError() || groupBy.IsUnknown() {
		return diags
	}
	if len(groupBy.Elements()) == 0 {
		diags.AddAttributeError(groupByFor, "Missing Attribute Configuration",
			fmt.Sprintf("Attribute \"group_by\" must be a non-empty list when %q is %q: the API stores %q for an alert without group-by keys.",
				"group_by_for", value.ValueString(), logsRatioGroupByForBoth))
	}
	return diags
}

// noDataPolicyState is the configured state of the no_data_policy of an arm.
type noDataPolicyState struct {
	path  path.Path
	state types.String
}

// noDataPolicyStates returns the configured no_data_policy.state of every arm that has a no_data_policy.
func noDataPolicyStates(typeDefinition types.Object) []noDataPolicyState {
	if typeDefinition.IsNull() || typeDefinition.IsUnknown() {
		return nil
	}
	var out []noDataPolicyState
	attrs := typeDefinition.Attributes()
	for _, arm := range slices.Sorted(maps.Keys(attrs)) {
		armObject, ok := attrs[arm].(types.Object)
		if !ok || armObject.IsNull() || armObject.IsUnknown() {
			continue
		}
		policy, ok := armObject.Attributes()["no_data_policy"].(types.Object)
		if !ok || policy.IsNull() || policy.IsUnknown() {
			continue
		}
		if state, ok := policy.Attributes()["state"].(types.String); ok {
			statePath := path.Root("type_definition").AtName(arm).AtName("no_data_policy").AtName("state")
			out = append(out, noDataPolicyState{path: statePath, state: state})
		}
	}
	return out
}

// warnNoDataPolicyUnspecified warns about the deprecated UNSPECIFIED sentinel as a no-data state.
func warnNoDataPolicyUnspecified(typeDefinition types.Object) diag.Diagnostics {
	var diags diag.Diagnostics
	for _, policy := range noDataPolicyStates(typeDefinition) {
		if !policy.state.IsNull() && !policy.state.IsUnknown() && policy.state.ValueString() == "UNSPECIFIED" {
			diags.AddAttributeWarning(policy.path, "Deprecated Attribute", noDataPolicyUnspecifiedDeprecationMessage)
		}
	}
	return diags
}

// checkAnalyticsNoDataPolicy rejects a no_data_policy block of an analytics alert that sets none of its
// attributes. The block would read back as null and fail the apply. Removing the block leaves the policy
// unset. An unknown attribute is not null, so only a block whose attributes are all absent fails.
func checkAnalyticsNoDataPolicy(typeDefinition types.Object) diag.Diagnostics {
	var diags diag.Diagnostics
	for _, arm := range analyticsArms() {
		value, _ := armAttribute(typeDefinition, arm, "no_data_policy")
		policy, ok := value.(types.Object)
		if !ok || policy.IsNull() || policy.IsUnknown() || !allNull(policy.Attributes()) {
			continue
		}
		diags.AddAttributeError(
			path.Root("type_definition").AtName(arm).AtName("no_data_policy"),
			"Empty no_data_policy",
			"no_data_policy must set at least one of state or auto_retire_seconds; remove the block to leave the policy unset.",
		)
	}
	return diags
}

func allNull(attrs map[string]attr.Value) bool {
	for _, value := range attrs {
		if !value.IsNull() {
			return false
		}
	}
	return true
}

// maxAnalyticsRules is the number of rules that an analytics alert takes.
const maxAnalyticsRules = 5

// checkAnalyticsRuleCount rejects more rules than the API takes. The generated schema checks the minimum.
func checkAnalyticsRuleCount(ctx context.Context, config tfsdk.Config, typeDefinition types.Object) diag.Diagnostics {
	var diags diag.Diagnostics
	for _, arm := range analyticsArms() {
		value, _ := armAttribute(typeDefinition, arm, "rules")
		rules, ok := value.(types.List)
		if !ok || rules.IsNull() || rules.IsUnknown() || len(rules.Elements()) <= maxAnalyticsRules {
			continue
		}
		rulesPath := path.Root("type_definition").AtName(arm).AtName("rules")
		request := validator.ListRequest{Config: config, ConfigValue: rules, Path: rulesPath, PathExpression: rulesPath.Expression()}
		response := &validator.ListResponse{}
		listvalidator.SizeBetween(1, maxAnalyticsRules).ValidateList(ctx, request, response)
		diags.Append(response.Diagnostics...)
	}
	return diags
}

// checkResultCountOperator requires operator when an dataprime_result_count alert sets rules, so the
// comparison is chosen rather than inherited from the MORE_THAN default that an alert without rules uses.
func checkResultCountOperator(typeDefinition types.Object) diag.Diagnostics {
	var diags diag.Diagnostics
	if !armIsSet(typeDefinition, "dataprime_result_count") {
		return diags
	}
	attrs := typeDefinition.Attributes()["dataprime_result_count"].(types.Object).Attributes()
	rules, ok := attrs["rules"].(types.List)
	if !ok || rules.IsNull() || rules.IsUnknown() || len(rules.Elements()) == 0 {
		return diags
	}
	if operator, ok := attrs["operator"].(types.String); ok && operator.IsNull() {
		diags.AddAttributeError(path.Root("type_definition").AtName("dataprime_result_count").AtName("operator"),
			"Missing operator", "operator is required when rules are set. Set MORE_THAN for the default comparison.")
	}
	return diags
}

// warnEvaluationPeriodLongerThanTimeframe warns when a DataPrime alert evaluates less often than its time
// window covers. The API accepts it, but data between two evaluations is in no window. The period is the
// alert's evaluation_schedule; an omitted one defaults to at most the timeframe on the server, so only two
// known values are compared.
func warnEvaluationPeriodLongerThanTimeframe(ctx context.Context, config tfsdk.Config, typeDefinition types.Object) diag.Diagnostics {
	periodPath := path.Root("evaluation_schedule").AtName("periodic").AtName("evaluation_period_minutes")
	var period types.Int32
	if diags := config.GetAttribute(ctx, periodPath, &period); diags.HasError() || period.IsNull() || period.IsUnknown() {
		return nil
	}
	var diags diag.Diagnostics
	for _, arm := range analyticsArms() {
		value, _ := armAttribute(typeDefinition, arm, "timeframe_minutes")
		timeframe, ok := value.(types.Int32)
		if !ok || timeframe.IsNull() || timeframe.IsUnknown() || period.ValueInt32() <= timeframe.ValueInt32() {
			continue
		}
		diags.AddAttributeWarning(
			periodPath,
			"Evaluation Period Longer Than Timeframe",
			fmt.Sprintf("evaluation_period_minutes (%d) is longer than timeframe_minutes (%d): data between evaluations "+
				"is not covered by any evaluation, so events can be missed.", period.ValueInt32(), timeframe.ValueInt32()),
		)
	}
	return diags
}

// checkWebhookTargets requires each webhook to name an integration or recipients, in notification_group and
// in each item of notification_group_excess. The generated schema rejects both together, and this rejects
// neither.
func checkWebhookTargets(ctx context.Context, config tfsdk.Config) diag.Diagnostics {
	diags := checkWebhookTargetsAt(ctx, config, path.Root("notification_group").AtName("webhooks_settings"))
	var groups types.List
	excess := path.Root("notification_group_excess")
	if groupDiags := config.GetAttribute(ctx, excess, &groups); groupDiags.HasError() || groups.IsNull() || groups.IsUnknown() {
		return append(diags, groupDiags...)
	}
	for i := range groups.Elements() {
		diags.Append(checkWebhookTargetsAt(ctx, config, excess.AtListIndex(i).AtName("webhooks_settings"))...)
	}
	return diags
}

// checkWebhookTargetsAt requires each webhook of the set at webhooksPath to name an integration or recipients.
func checkWebhookTargetsAt(ctx context.Context, config tfsdk.Config, webhooksPath path.Path) diag.Diagnostics {
	var webhooks types.Set
	diags := config.GetAttribute(ctx, webhooksPath, &webhooks)
	if diags.HasError() || webhooks.IsNull() || webhooks.IsUnknown() {
		return diags
	}
	for _, element := range webhooks.Elements() {
		webhook, ok := element.(types.Object)
		if !ok || webhook.IsNull() || webhook.IsUnknown() {
			continue
		}
		integration, recipients := webhook.Attributes()["integration_id"], webhook.Attributes()["recipients"]
		if integration == nil || recipients == nil || !integration.IsNull() || !recipients.IsNull() {
			continue
		}
		diags.AddAttributeError(webhooksPath.AtSetValue(element).AtName("integration_id"), "Invalid Attribute Combination",
			"No attribute specified when one (and only one) of [integration_id, recipients] is required")
	}
	return diags
}

// checkFlowAlertDefs rejects the same alert twice in one group of a flow stage. The API keeps one entry
// for each alert and flag, so a group that lists an alert with `not` omitted and with `not = false`
// would send two entries and read back one. An omitted `not` is false. The released provider rejected
// such a group when it applied the plan, before it called the API; this rejects it at plan.
func checkFlowAlertDefs(typeDefinition types.Object) diag.Diagnostics {
	var diags diag.Diagnostics
	flow, ok := attributeObject(typeDefinition, "flow")
	if !ok {
		return diags
	}
	stagesPath := path.Root("type_definition").AtName("flow").AtName("stages")
	for i, stage := range collectionElements(flow.Attributes()["stages"]) {
		stageObject, ok := stage.(types.Object)
		if !ok || stageObject.IsNull() || stageObject.IsUnknown() {
			continue
		}
		groupsPath := stagesPath.AtListIndex(i).AtName("flow_stages_groups")
		for j, group := range collectionElements(stageObject.Attributes()["flow_stages_groups"]) {
			groupObject, ok := group.(types.Object)
			if !ok || groupObject.IsNull() || groupObject.IsUnknown() {
				continue
			}
			defs := groupObject.Attributes()["alert_defs"]
			seen := map[string]bool{}
			for _, def := range collectionElements(defs) {
				key, ok := flowAlertDefKey(def)
				if !ok {
					continue
				}
				if seen[key] {
					diags.AddAttributeError(groupsPath.AtListIndex(j).AtName("alert_defs"), "Duplicate Set Element",
						"This attribute lists the same alert twice with the same `not` value ("+key+"). An omitted `not` is false.")
					break
				}
				seen[key] = true
			}
		}
	}
	return diags
}

// flowAlertDefKey identifies an alert of a flow group by its id and its not flag, or reports false when
// either is unknown.
func flowAlertDefKey(def attr.Value) (string, bool) {
	object, ok := def.(types.Object)
	if !ok || object.IsNull() || object.IsUnknown() {
		return "", false
	}
	id, ok := object.Attributes()["id"].(types.String)
	if !ok || id.IsNull() || id.IsUnknown() {
		return "", false
	}
	not := false
	if flag, ok := object.Attributes()["not"].(types.Bool); ok {
		if flag.IsUnknown() {
			return "", false
		}
		not = flag.ValueBool()
	}
	return fmt.Sprintf("id %s, not %t", id.ValueString(), not), true
}

// attributeObject returns the object attribute of an object, when both are known.
func attributeObject(parent types.Object, name string) (types.Object, bool) {
	if parent.IsNull() || parent.IsUnknown() {
		return types.Object{}, false
	}
	child, ok := parent.Attributes()[name].(types.Object)
	return child, ok && !child.IsNull() && !child.IsUnknown()
}

// collectionElements returns the elements of a known list or set, and none for anything else.
func collectionElements(value attr.Value) []attr.Value {
	switch v := value.(type) {
	case types.List:
		if !v.IsNull() && !v.IsUnknown() {
			return v.Elements()
		}
	case types.Set:
		if !v.IsNull() && !v.IsUnknown() {
			return v.Elements()
		}
	}
	return nil
}
