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

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// modifyAlertPlan plans what no plan modifier of one attribute can state: group_by, which some alert
// types compute, and the override priority of a rule, which falls back to the priority of the alert.
func modifyAlertPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	resp.Diagnostics.Append(planOverridePriority(ctx, req, resp)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(planWebhookAdvancedNotification(req, resp)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// planRowsAsPermutations compares the rest of the plan with the state, so it runs after the steps
	// above. The planned use_rows_as_permutations is an input of the planned group_by, so it runs first.
	resp.Diagnostics.Append(planRowsAsPermutations(ctx, req, resp)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(planGroupBy(ctx, req, resp)...)
}

// armsWithConfiguredGroupBy are the arms of type_definition for which the API never fills in group_by: it is
// what the configuration says (null when it says nothing), or the arm takes none (armsWithoutGroupBy). It is
// the only fact about alert types that the plan of group_by needs. An arm that is not here plans as the API
// may fill it in, which cannot fail an apply, so a new alert type only loses the clearing of group_by by
// removing it from the configuration until it is listed.
var armsWithConfiguredGroupBy = []string{
	"logs_immediate", "logs_threshold", "logs_ratio_threshold", "logs_time_relative_threshold", "logs_anomaly",
	"logs_unique_count", "analytics_result_count", "tracing_immediate",
}

// planGroupBy plans group_by when the configuration leaves it out:
//   - an alert type of armsWithConfiguredGroupBy: the configured value, null, so removing group_by from the
//     configuration clears it;
//   - any other type: the API may fill it in. It infers the keys from the query of a metric or analytics alert
//     on every create and update that sends none, and returns keys for other types that the configuration
//     does not have. The plan does not predict that. group_by is unknown when the alert changes, so the update
//     sends none and takes what the API returns, and the state value when the alert does not change. An alert
//     whose state holds null (saved before the API read its query shape) takes the inferred keys on its
//     first update.
//
// The framework alone plans it unknown when the alert does not change either, because other plan steps undo
// a difference only after the framework has marked the computed values (alertUnchanged), so the hook decides.
func planGroupBy(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) diag.Diagnostics {
	groupByPath := path.Root("group_by")
	var config, state types.List
	diags := req.Config.GetAttribute(ctx, groupByPath, &config)
	diags.Append(req.State.GetAttribute(ctx, groupByPath, &state)...)
	if diags.HasError() || !config.IsNull() {
		return diags
	}
	var typeDefinition types.Object
	diags.Append(resp.Plan.GetAttribute(ctx, path.Root("type_definition"), &typeDefinition)...)
	if diags.HasError() {
		return diags
	}
	planned := config
	if !anyArmIsSet(typeDefinition, armsWithConfiguredGroupBy) {
		unchanged, unchangedDiags := alertUnchanged(ctx, req, resp.Plan)
		diags.Append(unchangedDiags...)
		if diags.HasError() {
			return diags
		}
		planned = types.ListUnknown(types.StringType)
		if unchanged {
			planned = state
		}
	}
	diags.Append(resp.Plan.SetAttribute(ctx, groupByPath, planned)...)
	return diags
}

// rowsAsPermutationsPath is the use_rows_as_permutations of an analytics_threshold alert.
var rowsAsPermutationsPath = path.Root("type_definition").AtName("analytics_threshold").AtName("use_rows_as_permutations")

// planRowsAsPermutations plans the use_rows_as_permutations of an analytics_threshold alert when the
// configuration leaves it out. The API derives it on every create and update that sends none (true when the
// query has group-by keys), so it is unknown when the alert changes, and the state value when it does not.
func planRowsAsPermutations(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) diag.Diagnostics {
	var typeDefinition types.Object
	diags := resp.Plan.GetAttribute(ctx, path.Root("type_definition"), &typeDefinition)
	if diags.HasError() || !armIsSet(typeDefinition, "analytics_threshold") {
		return diags
	}
	var config, state types.Bool
	diags.Append(req.Config.GetAttribute(ctx, rowsAsPermutationsPath, &config)...)
	if diags.HasError() || !config.IsNull() {
		return diags
	}
	unchanged, unchangedDiags := alertUnchanged(ctx, req, resp.Plan)
	diags.Append(unchangedDiags...)
	if diags.HasError() {
		return diags
	}
	planned := types.BoolUnknown()
	if unchanged {
		diags.Append(req.State.GetAttribute(ctx, rowsAsPermutationsPath, &state)...)
		planned = state
	}
	diags.Append(resp.Plan.SetAttribute(ctx, rowsAsPermutationsPath, planned)...)
	return diags
}

// alertUnchanged reports whether an existing alert does not change: the plan holds the state once the values
// that the API infers on update, and the configuration leaves out, are taken from the state. The framework
// plans an unconfigured computed value unknown also for a difference that a plan step undoes before the hook,
// so an unknown value in the plan does not tell whether the alert changes.
func alertUnchanged(ctx context.Context, req resource.ModifyPlanRequest, plan tfsdk.Plan) (bool, diag.Diagnostics) {
	if req.State.Raw.IsNull() {
		return false, nil
	}
	var diags diag.Diagnostics
	var typeDefinition types.Object
	diags.Append(plan.GetAttribute(ctx, path.Root("type_definition"), &typeDefinition)...)
	if diags.HasError() {
		return false, diags
	}
	// Setting an attribute below a null arm would create the arm, so use_rows_as_permutations is only taken
	// from the state for the alert type that has it.
	inferred := []path.Path{path.Root("group_by")}
	if armIsSet(typeDefinition, "analytics_threshold") {
		inferred = append([]path.Path{rowsAsPermutationsPath}, inferred...)
	}
	for _, p := range inferred {
		var config, state attr.Value
		diags.Append(req.Config.GetAttribute(ctx, p, &config)...)
		diags.Append(req.State.GetAttribute(ctx, p, &state)...)
		if diags.HasError() {
			return false, diags
		}
		if config.IsNull() {
			diags.Append(plan.SetAttribute(ctx, p, state)...)
		}
	}
	return !diags.HasError() && plan.Raw.Equal(req.State.Raw), diags
}

// planOverridePriority plans the override priority of a rule that the configuration leaves out: the
// priority of the alert, or P5 when the alert sets none (also when the state holds another value). The rules are a set or a list, and the
// plan, the configuration, and the state order a set apart, so it rebuilds each rule as a whole and
// takes the configured rule that the planned one matches.
func planOverridePriority(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) diag.Diagnostics {
	var topLevel types.String
	diags := req.Config.GetAttribute(ctx, path.Root("priority"), &topLevel)
	if diags.HasError() {
		return diags
	}
	fallback := types.StringValue("P5")
	if !topLevel.IsNull() {
		fallback = topLevel
	}
	if fallback.IsUnknown() {
		return diags
	}
	value, err := fallback.ToTerraformValue(ctx)
	if err != nil {
		diags.AddError("Invalid priority", err.Error())
		return diags
	}
	planned, err := tftypes.Transform(resp.Plan.Raw, func(p *tftypes.AttributePath, v tftypes.Value) (tftypes.Value, error) {
		if !isRuleItem(p) {
			return v, nil
		}
		return withFallbackPriority(req.Config.Raw, p, v, value), nil
	})
	if err != nil {
		diags.AddError("Unable to plan the override priority", err.Error())
		return diags
	}
	resp.Plan.Raw = planned
	return diags
}

// isRuleItem reports whether p is an item of a rules collection of type_definition.
func isRuleItem(p *tftypes.AttributePath) bool {
	steps := p.Steps()
	if len(steps) < 4 || steps[0] != tftypes.AttributePathStep(tftypes.AttributeName("type_definition")) {
		return false
	}
	switch steps[len(steps)-1].(type) {
	case tftypes.ElementKeyValue, tftypes.ElementKeyInt:
	default:
		return false
	}
	return steps[len(steps)-2] == tftypes.AttributePathStep(tftypes.AttributeName("rules"))
}

// withFallbackPriority returns the planned rule with override.priority set to fallback when the
// configuration leaves the priority out. The plan holds the prior value then, or unknown.
func withFallbackPriority(config tftypes.Value, p *tftypes.AttributePath, rule, fallback tftypes.Value) tftypes.Value {
	override, ok := overrideOf(rule)
	if !ok || override.priority.Equal(fallback) || !priorityIsUnconfigured(config, p, rule) {
		return rule
	}
	overrideAttrs := maps.Clone(override.object.attrs)
	overrideAttrs["priority"] = fallback
	ruleAttrs := maps.Clone(override.rule)
	ruleAttrs["override"] = tftypes.NewValue(override.object.typ, overrideAttrs)
	return tftypes.NewValue(rule.Type(), ruleAttrs)
}

type objectParts struct {
	typ   tftypes.Type
	attrs map[string]tftypes.Value
}

type overrideParts struct {
	rule     map[string]tftypes.Value
	object   objectParts
	priority tftypes.Value
}

// overrideOf returns the parts of the override object of a planned rule.
func overrideOf(rule tftypes.Value) (overrideParts, bool) {
	var ruleAttrs map[string]tftypes.Value
	if !rule.IsKnown() || rule.IsNull() || rule.As(&ruleAttrs) != nil {
		return overrideParts{}, false
	}
	override, found := ruleAttrs["override"]
	if !found || !override.IsKnown() || override.IsNull() {
		return overrideParts{}, false
	}
	var overrideAttrs map[string]tftypes.Value
	if override.As(&overrideAttrs) != nil {
		return overrideParts{}, false
	}
	priority, found := overrideAttrs["priority"]
	if !found {
		return overrideParts{}, false
	}
	return overrideParts{rule: ruleAttrs, object: objectParts{typ: override.Type(), attrs: overrideAttrs}, priority: priority}, true
}

// priorityIsUnconfigured reports whether the configuration leaves out the override priority of the
// configured rules that the planned rule matches. A matching rule that sets it, also with a value that
// is not known yet, wins over one that leaves it out.
func priorityIsUnconfigured(config tftypes.Value, p *tftypes.AttributePath, rule tftypes.Value) bool {
	steps := p.Steps()
	rules, ok := valueAtAttributes(config, steps[:len(steps)-1])
	if !ok || !rules.IsKnown() || rules.IsNull() {
		return false
	}
	var items []tftypes.Value
	if rules.As(&items) != nil {
		return false
	}
	if _, isList := rules.Type().(tftypes.List); isList {
		index, isIndex := steps[len(steps)-1].(tftypes.ElementKeyInt)
		if !isIndex || int(index) >= len(items) {
			return false
		}
		items = items[index : index+1]
	}
	unconfigured := false
	for _, item := range items {
		if !plannedFromConfig(item, rule) {
			continue
		}
		override, ok := overrideOf(item)
		if !ok {
			continue
		}
		if !override.priority.IsKnown() || !override.priority.IsNull() {
			return false
		}
		unconfigured = true
	}
	return unconfigured
}

// valueAtAttributes returns the value that the attribute and list index steps lead to.
func valueAtAttributes(v tftypes.Value, steps []tftypes.AttributePathStep) (tftypes.Value, bool) {
	for _, step := range steps {
		if !v.IsKnown() || v.IsNull() {
			return tftypes.Value{}, false
		}
		if index, isIndex := step.(tftypes.ElementKeyInt); isIndex {
			var items []tftypes.Value
			if v.As(&items) != nil || int(index) < 0 || int(index) >= len(items) {
				return tftypes.Value{}, false
			}
			v = items[index]
			continue
		}
		name, ok := step.(tftypes.AttributeName)
		if !ok {
			return tftypes.Value{}, false
		}
		var attrs map[string]tftypes.Value
		if v.As(&attrs) != nil {
			return tftypes.Value{}, false
		}
		if v, ok = attrs[string(name)]; !ok {
			return tftypes.Value{}, false
		}
	}
	return v, true
}

// plannedFromConfig reports whether the planned value can come from the configured one: every value that
// the configuration sets is the planned one. A null or unknown configured value matches any plan, because
// a computed attribute fills it in.
func plannedFromConfig(config, plan tftypes.Value) bool {
	if !config.IsKnown() || config.IsNull() || !plan.IsKnown() {
		return true
	}
	if plan.IsNull() {
		return false
	}
	switch config.Type().(type) {
	case tftypes.Object, tftypes.Map:
		return objectFromConfig(config, plan)
	case tftypes.List, tftypes.Tuple:
		return listFromConfig(config, plan)
	case tftypes.Set:
		return setFromConfig(config, plan)
	}
	return config.Equal(plan)
}

func objectFromConfig(config, plan tftypes.Value) bool {
	var c, p map[string]tftypes.Value
	if config.As(&c) != nil || plan.As(&p) != nil {
		return false
	}
	for k, cv := range c {
		pv, found := p[k]
		if !found || !plannedFromConfig(cv, pv) {
			return false
		}
	}
	return true
}

func listFromConfig(config, plan tftypes.Value) bool {
	var c, p []tftypes.Value
	if config.As(&c) != nil || plan.As(&p) != nil || len(c) != len(p) {
		return false
	}
	for i := range c {
		if !plannedFromConfig(c[i], p[i]) {
			return false
		}
	}
	return true
}

func setFromConfig(config, plan tftypes.Value) bool {
	var c, p []tftypes.Value
	if config.As(&c) != nil || plan.As(&p) != nil || len(c) != len(p) {
		return false
	}
	for _, cv := range c {
		if !slices.ContainsFunc(p, func(pv tftypes.Value) bool { return plannedFromConfig(cv, pv) }) {
			return false
		}
	}
	return true
}

// planWebhookAdvancedNotification keeps the notify_on and the retriggering_period of a webhook that the
// configuration leaves out. The released resource kept the period of the state item at the same position in
// the set. The plan and the state order a set apart, so this pairs a planned webhook with the state webhook
// that has the same integration or the same recipients. It does so in notification_group and in each item of
// notification_group_excess, whose items pair by their position in the list.
func planWebhookAdvancedNotification(req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) diag.Diagnostics {
	var diags diag.Diagnostics
	prefixes := [][]tftypes.AttributePathStep{{tftypes.AttributeName("notification_group"), tftypes.AttributeName("webhooks_settings")}}
	excess := []tftypes.AttributePathStep{tftypes.AttributeName("notification_group_excess")}
	if groups, ok := valueAtAttributes(resp.Plan.Raw, excess); ok && groups.IsKnown() && !groups.IsNull() {
		var items []tftypes.Value
		if groups.As(&items) == nil {
			for i := range items {
				prefixes = append(prefixes, []tftypes.AttributePathStep{excess[0], tftypes.ElementKeyInt(i), tftypes.AttributeName("webhooks_settings")})
			}
		}
	}
	for _, webhooks := range prefixes {
		stateItems := knownItems(req.State.Raw, webhooks)
		if len(stateItems) == 0 {
			continue
		}
		configItems := knownItems(req.Config.Raw, webhooks)
		planned, err := tftypes.Transform(resp.Plan.Raw, func(p *tftypes.AttributePath, v tftypes.Value) (tftypes.Value, error) {
			steps := p.Steps()
			if len(steps) != len(webhooks)+1 || !sameSteps(steps[:len(webhooks)], webhooks) {
				return v, nil
			}
			if _, isItem := steps[len(webhooks)].(tftypes.ElementKeyValue); !isItem {
				return v, nil
			}
			return withStateAdvancedNotification(v, stateItems, configItems), nil
		})
		if err != nil {
			diags.AddError("Unable to plan the advanced notification of the webhooks", err.Error())
			return diags
		}
		resp.Plan.Raw = planned
	}
	return diags
}

// sameSteps reports whether two attribute paths have the same steps.
func sameSteps(a, b []tftypes.AttributePathStep) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !a[i].Equal(b[i]) {
			return false
		}
	}
	return true
}

// knownItems returns the items of the known, non-null set at the path, or nil.
func knownItems(root tftypes.Value, path []tftypes.AttributePathStep) []tftypes.Value {
	set, ok := valueAtAttributes(root, path)
	var items []tftypes.Value
	if !ok || !set.IsKnown() || set.IsNull() || set.As(&items) != nil {
		return nil
	}
	return items
}

// advancedNotificationAttributes are the attributes of a webhook that the API fills in or leaves out.
var advancedNotificationAttributes = []string{"notify_on", "retriggering_period"}

// withStateAdvancedNotification returns the planned webhook with the notify_on and the retriggering_period of
// the state webhook that it matches, for each of them that the plan leaves unknown and the configuration
// leaves out (null). A value that the configuration sets to something unknown until apply (an expression) stays
// unknown, because it may resolve to a value that is not the one in the state. A value that the state webhook
// does not have (null) is kept only when the configuration leaves out both attributes: that is a webhook
// without Advanced Notification, which the API returns without either. When the configuration sets one of
// them, the API may fill in the other, so it stays unknown.
func withStateAdvancedNotification(webhook tftypes.Value, stateItems, configItems []tftypes.Value) tftypes.Value {
	var attrs map[string]tftypes.Value
	if !webhook.IsKnown() || webhook.IsNull() || webhook.As(&attrs) != nil {
		return webhook
	}
	configAttrs, found := matchingWebhook(attrs, configItems)
	if !found {
		return webhook
	}
	var omitted []string
	for _, name := range advancedNotificationAttributes {
		if value, set := attrs[name]; set && !value.IsKnown() && configAttrs[name].IsNull() {
			omitted = append(omitted, name)
		}
	}
	if len(omitted) == 0 {
		return webhook
	}
	stateAttrs, found := matchingWebhook(attrs, stateItems)
	if !found {
		return webhook
	}
	keepNull := len(omitted) == len(advancedNotificationAttributes)
	kept := maps.Clone(attrs)
	for _, name := range omitted {
		if value := stateAttrs[name]; value.IsKnown() && (keepNull || !value.IsNull()) {
			kept[name] = value
		}
	}
	return tftypes.NewValue(webhook.Type(), kept)
}

// matchingWebhook returns the attributes of the webhook in items that sends to the same integration or the
// same recipients as the planned one.
func matchingWebhook(planned map[string]tftypes.Value, items []tftypes.Value) (map[string]tftypes.Value, bool) {
	for _, item := range items {
		var attrs map[string]tftypes.Value
		if item.IsKnown() && !item.IsNull() && item.As(&attrs) == nil && sameWebhook(planned, attrs) {
			return attrs, true
		}
	}
	return nil, false
}

// sameWebhook reports whether two webhooks send to the same integration or the same recipients.
func sameWebhook(a, b map[string]tftypes.Value) bool {
	for _, key := range []string{"integration_id", "recipients"} {
		x, y := a[key], b[key]
		if x.IsKnown() && !x.IsNull() && y.IsKnown() && !y.IsNull() && x.Equal(y) {
			return true
		}
	}
	return false
}
