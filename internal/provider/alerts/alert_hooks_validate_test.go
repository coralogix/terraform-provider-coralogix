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
	"sort"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/coralogix/terraform-provider-coralogix/internal/provider/generated/alert"
)

// alertValue is a Terraform value that a test sets inside the configuration of the alert.
type alertValue = tftypes.Value

// nullObject returns an object value of typ whose attributes are null, except the ones in set.
func nullObject(typ tftypes.Type, set map[string]tftypes.Value) tftypes.Value {
	object, ok := typ.(tftypes.Object)
	if !ok {
		panic("not an object type")
	}
	attrs := make(map[string]tftypes.Value, len(object.AttributeTypes))
	for name, attrType := range object.AttributeTypes {
		attrs[name] = tftypes.NewValue(attrType, nil)
	}
	for name, value := range set {
		if _, ok := attrs[name]; !ok {
			panic("no attribute " + name)
		}
		attrs[name] = value
	}
	return tftypes.NewValue(typ, attrs)
}

// attributeType returns the Terraform type of the attribute at the names, from the top of the type.
func attributeType(typ tftypes.Type, names ...string) tftypes.Type {
	for _, name := range names {
		typ = typ.(tftypes.Object).AttributeTypes[name]
	}
	return typ
}

// alertConfig returns a configuration of the generated schema with the given top-level values.
func alertConfig(ctx context.Context, set map[string]tftypes.Value) tfsdk.Config {
	s := alert.Schema()
	return tfsdk.Config{Schema: s, Raw: nullObject(s.Type().TerraformType(ctx), set)}
}

// alertPlan returns a plan of the generated schema with the given top-level values: the form the
// BeforeWrite hooks read.
func alertPlan(ctx context.Context, set map[string]tftypes.Value) tfsdk.Plan {
	s := alert.Schema()
	return tfsdk.Plan{Schema: s, Raw: nullObject(s.Type().TerraformType(ctx), set)}
}

// typeDefinitionOf returns a type_definition value that sets the arms of set (each an object whose
// attributes are the given values or null).
func typeDefinitionOf(ctx context.Context, arms map[string]map[string]tftypes.Value) tftypes.Value {
	typ := attributeType(alert.Schema().Type().TerraformType(ctx), "type_definition")
	set := map[string]tftypes.Value{}
	for arm, values := range arms {
		set[arm] = nullObject(attributeType(typ, arm), values)
	}
	return nullObject(typ, set)
}

func stringValue(s string) tftypes.Value { return tftypes.NewValue(tftypes.String, s) }

func errorSummaries(diags diag.Diagnostics) []string {
	var out []string
	for _, d := range diags.Errors() {
		out = append(out, d.Summary())
	}
	return out
}

func TestOverrideArmsDerivedFromTheTypeMatchTheSchema(t *testing.T) {
	// An arm whose rules have an override block has a deprecated top-level priority. The validator derives
	// that from the attribute types of the configuration, and this derives it from the schema.
	typeDefinition, ok := alert.Schema().Attributes["type_definition"].(schema.SingleNestedAttribute)
	if !ok {
		t.Fatal("type_definition is not a SingleNestedAttribute")
	}
	for arm, attribute := range typeDefinition.Attributes {
		if got, want := typeHasOverrideRules(attribute.GetType()), hasOverrideRule(attribute); got != want {
			t.Errorf("%s: the validator derives override rules = %v, the schema has them = %v", arm, got, want)
		}
	}
}

// hasOverrideRule reports whether an arm has a rule with an override block, directly or in a nested
// object (the slo_threshold rules sit in error_budget and burn_rate).
func hasOverrideRule(attribute schema.Attribute) bool {
	object, ok := attribute.(schema.SingleNestedAttribute)
	if !ok {
		return false
	}
	for name, child := range object.Attributes {
		if name == "rules" && rulesHaveOverride(child) {
			return true
		}
		if hasOverrideRule(child) {
			return true
		}
	}
	return false
}

func rulesHaveOverride(rules schema.Attribute) bool {
	var nested schema.NestedAttributeObject
	switch r := rules.(type) {
	case schema.SetNestedAttribute:
		nested = r.NestedObject
	case schema.ListNestedAttribute:
		nested = r.NestedObject
	default:
		return false
	}
	_, ok := nested.Attributes["override"]
	return ok
}

func TestValidatePriorityDeprecation(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name     string
		arm      string
		priority bool
		wantWarn bool
	}{
		{"metric_threshold warns", "metric_threshold", true, true},
		{"slo_threshold warns", "slo_threshold", true, true},
		{"logs_threshold warns", "logs_threshold", true, true},
		{"logs_ratio_threshold warns", "logs_ratio_threshold", true, true},
		{"logs_time_relative_threshold warns", "logs_time_relative_threshold", true, true},
		{"dataprime_threshold warns", "dataprime_threshold", true, true},
		{"dataprime_result_count with rules warns", "dataprime_result_count", true, true},
		{"dataprime_result_count without rules does not warn", "dataprime_result_count", true, false},
		{"metric_anomaly does not warn", "metric_anomaly", true, false},
		{"logs_immediate does not warn", "logs_immediate", true, false},
		{"tracing_threshold does not warn", "tracing_threshold", true, false},
		{"flow does not warn", "flow", true, false},
		{"null type_definition does not warn", "", true, false},
		{"priority unset does not warn", "metric_threshold", false, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			set := map[string]tftypes.Value{}
			if tc.priority {
				set["priority"] = stringValue("P1")
			}
			if tc.arm != "" {
				typeDefinition := typeDefinitionOf(ctx, map[string]map[string]tftypes.Value{tc.arm: nil})
				if tc.wantWarn {
					values := withOneRule(attributeType(typeDefinition.Type(), tc.arm))
					if tc.arm == "dataprime_result_count" {
						values["operator"] = stringValue("MORE_THAN") // required with rules
					}
					typeDefinition = typeDefinitionOf(ctx, map[string]map[string]tftypes.Value{tc.arm: values})
				}
				set["type_definition"] = typeDefinition
			}
			diags := validateAlertConfig(ctx, alertConfig(ctx, set))
			if diags.HasError() {
				t.Fatalf("unexpected errors: %v", errorSummaries(diags))
			}
			if got := len(diags.Warnings()); tc.wantWarn && got != 1 || !tc.wantWarn && got != 0 {
				t.Fatalf("warnings = %v, want a deprecation warning: %v", diags.Warnings(), tc.wantWarn)
			}
		})
	}
}

// withOneRule returns the values of an arm that sets one rule in its rules list, or in the first nested
// object that has one (the slo_threshold rules sit in error_budget and burn_rate).
func withOneRule(arm tftypes.Type) map[string]tftypes.Value {
	object := arm.(tftypes.Object)
	switch rules := object.AttributeTypes["rules"].(type) {
	case tftypes.List:
		return map[string]tftypes.Value{"rules": tftypes.NewValue(rules, []tftypes.Value{nullObject(rules.ElementType, nil)})}
	case tftypes.Set:
		return map[string]tftypes.Value{"rules": tftypes.NewValue(rules, []tftypes.Value{nullObject(rules.ElementType, nil)})}
	}
	names := make([]string, 0, len(object.AttributeTypes))
	for name := range object.AttributeTypes {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if child, ok := object.AttributeTypes[name].(tftypes.Object); ok {
			if values := withOneRule(child); values != nil {
				return map[string]tftypes.Value{name: nullObject(child, values)}
			}
		}
	}
	return nil
}

func TestValidateGroupBy(t *testing.T) {
	ctx := context.Background()
	groupBy := tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{stringValue("a")})
	for arm, wantError := range map[string]bool{"logs_immediate": true, "logs_new_value": true, "tracing_immediate": true, "logs_threshold": false, "flow": false} {
		set := map[string]tftypes.Value{
			"group_by":        groupBy,
			"type_definition": typeDefinitionOf(ctx, map[string]map[string]tftypes.Value{arm: nil}),
		}
		diags := validateAlertConfig(ctx, alertConfig(ctx, set))
		if diags.HasError() != wantError {
			t.Errorf("%s: errors = %v, want an error: %v", arm, errorSummaries(diags), wantError)
		}
	}
}

// "Both" is what the API stores for an alert without group-by keys, so it needs no group_by. The other two
// values need a non-empty group_by.
func TestValidateGroupByFor(t *testing.T) {
	ctx := context.Background()
	listType := tftypes.List{ElementType: tftypes.String}
	keys := tftypes.NewValue(listType, []tftypes.Value{stringValue("a")})
	empty := tftypes.NewValue(listType, []tftypes.Value{})
	unknown := tftypes.NewValue(listType, tftypes.UnknownValue)
	cases := []struct {
		name       string
		groupByFor tftypes.Value
		groupBy    tftypes.Value
		wantError  bool
	}{
		{"Both without group_by", stringValue("Both"), tftypes.NewValue(listType, nil), false},
		{"Both with group_by", stringValue("Both"), keys, false},
		{"Both with empty group_by", stringValue("Both"), empty, false},
		{"unset without group_by", tftypes.NewValue(tftypes.String, nil), tftypes.NewValue(listType, nil), false},
		{"Numerator Only without group_by", stringValue("Numerator Only"), tftypes.NewValue(listType, nil), true},
		{"Numerator Only with empty group_by", stringValue("Numerator Only"), empty, true},
		{"Numerator Only with group_by", stringValue("Numerator Only"), keys, false},
		{"Numerator Only with unknown group_by", stringValue("Numerator Only"), unknown, false},
		{"Denominator Only without group_by", stringValue("Denominator Only"), tftypes.NewValue(listType, nil), true},
		{"Denominator Only with group_by", stringValue("Denominator Only"), keys, false},
		{"unknown value without group_by", tftypes.NewValue(tftypes.String, tftypes.UnknownValue), tftypes.NewValue(listType, nil), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			set := map[string]tftypes.Value{
				"group_by": tc.groupBy,
				"type_definition": typeDefinitionOf(ctx, map[string]map[string]tftypes.Value{
					"logs_ratio_threshold": {"group_by_for": tc.groupByFor},
				}),
			}
			diags := validateAlertConfig(ctx, alertConfig(ctx, set))
			if diags.HasError() != tc.wantError {
				t.Errorf("errors = %v, want an error: %v", errorSummaries(diags), tc.wantError)
			}
		})
	}
}

func TestValidateDataprimeNoDataPolicy(t *testing.T) {
	ctx := context.Background()
	policyType := attributeType(alert.Schema().Type().TerraformType(ctx), "type_definition", "dataprime_result_count", "no_data_policy")
	cases := []struct {
		name      string
		policy    tftypes.Value
		wantError bool
	}{
		{"null block is fine", tftypes.NewValue(policyType, nil), false},
		{"unknown block is fine", tftypes.NewValue(policyType, tftypes.UnknownValue), false},
		{"empty block is rejected", nullObject(policyType, nil), true},
		{"state set is fine", nullObject(policyType, map[string]tftypes.Value{"state": stringValue("ALERTING")}), false},
		{"unknown child is fine", nullObject(policyType, map[string]tftypes.Value{"state": tftypes.NewValue(tftypes.String, tftypes.UnknownValue)}), false},
	}
	for _, arm := range analyticsArms() {
		for _, tc := range cases {
			t.Run(arm+" "+tc.name, func(t *testing.T) {
				set := map[string]tftypes.Value{
					"type_definition": typeDefinitionOf(ctx, map[string]map[string]tftypes.Value{arm: {"no_data_policy": tc.policy}}),
				}
				diags := validateAlertConfig(ctx, alertConfig(ctx, set))
				if diags.HasError() != tc.wantError {
					t.Errorf("errors = %v, want an error: %v", errorSummaries(diags), tc.wantError)
				}
			})
		}
	}
}

func TestValidateNoDataPolicyUnspecifiedWarning(t *testing.T) {
	ctx := context.Background()
	policyType := attributeType(alert.Schema().Type().TerraformType(ctx), "type_definition", "logs_threshold", "no_data_policy")
	for state, wantWarn := range map[string]bool{"UNSPECIFIED": true, "OK": false} {
		set := map[string]tftypes.Value{
			"type_definition": typeDefinitionOf(ctx, map[string]map[string]tftypes.Value{
				"logs_threshold": {"no_data_policy": nullObject(policyType, map[string]tftypes.Value{"state": stringValue(state)})},
			}),
		}
		diags := validateAlertConfig(ctx, alertConfig(ctx, set))
		if diags.HasError() || (len(diags.Warnings()) == 1) != wantWarn {
			t.Errorf("state %s: diagnostics = %v, want a warning: %v", state, diags, wantWarn)
		}
	}
}

func TestValidateResultCountOperator(t *testing.T) {
	ctx := context.Background()
	arm := attributeType(alert.Schema().Type().TerraformType(ctx), "type_definition", "dataprime_result_count")
	rules := attributeType(arm, "rules").(tftypes.List)
	oneRule := tftypes.NewValue(rules, []tftypes.Value{nullObject(rules.ElementType, nil)})
	for _, tc := range []struct {
		name    string
		values  map[string]tftypes.Value
		wantErr bool
	}{
		{"rules without operator", map[string]tftypes.Value{"rules": oneRule}, true},
		{"rules with operator", map[string]tftypes.Value{"rules": oneRule, "operator": stringValue("MORE_THAN")}, false},
		{"no rules and no operator", nil, false},
		{"unknown rules", map[string]tftypes.Value{"rules": tftypes.NewValue(rules, tftypes.UnknownValue)}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			config := alertConfig(ctx, map[string]tftypes.Value{
				"type_definition": typeDefinitionOf(ctx, map[string]map[string]tftypes.Value{"dataprime_result_count": tc.values}),
			})
			if got := validateAlertConfig(ctx, config).HasError(); got != tc.wantErr {
				t.Fatalf("error = %v, want %v", got, tc.wantErr)
			}
		})
	}
}

// The backend trims a result count expression with the whitespace set of JavaScript and Rust, wider than
// Go's \s. An expression it would change must not validate, or it reads back as other text.
func TestResultCountExpressionRejectsTrimmedWhitespace(t *testing.T) {
	ctx := context.Background()
	arm := alert.Schema().Attributes["type_definition"].(schema.SingleNestedAttribute).Attributes["dataprime_result_count"].(schema.SingleNestedAttribute)
	rules := arm.Attributes["rules"].(schema.ListNestedAttribute)
	condition := rules.NestedObject.Attributes["condition"].(schema.SingleNestedAttribute)
	expression := condition.Attributes["expression"].(schema.StringAttribute)
	for value, valid := range map[string]bool{
		"errors > 100":       true,
		"a\u00a0b":           true,
		"":                   false,
		" errors > 100":      false,
		"errors > 100\n":     false,
		"errors > 100\u00a0": false,
		"\verrors > 100":     false,
		"\ufefferrors > 100": false,
		"errors > 100\u2028": false,
		"errors > 100\u3000": false,
	} {
		response := &validator.StringResponse{}
		for _, v := range expression.Validators {
			v.ValidateString(ctx, validator.StringRequest{ConfigValue: types.StringValue(value)}, response)
		}
		if got := !response.Diagnostics.HasError(); got != valid {
			t.Errorf("%q: valid = %v, want %v", value, got, valid)
		}
	}
}

func TestValidateDataprimeRuleCount(t *testing.T) {
	ctx := context.Background()
	for _, arm := range armsWithAttribute(t, analyticsArms(), "rules") {
		rulesType := attributeType(alert.Schema().Type().TerraformType(ctx), "type_definition", arm, "rules")
		rule := nullObject(rulesType.(tftypes.List).ElementType, nil)
		for count, wantError := range map[int]bool{1: false, 5: false, 6: true} {
			rules := make([]tftypes.Value, count)
			for i := range rules {
				rules[i] = rule
			}
			values := map[string]tftypes.Value{"rules": tftypes.NewValue(rulesType, rules)}
			if arm == "dataprime_result_count" {
				values["operator"] = stringValue("MORE_THAN")
			}
			set := map[string]tftypes.Value{
				"type_definition": typeDefinitionOf(ctx, map[string]map[string]tftypes.Value{arm: values}),
			}
			diags := validateAlertConfig(ctx, alertConfig(ctx, set))
			if diags.HasError() != wantError {
				t.Errorf("%s, %d rules: errors = %v, want an error: %v", arm, count, errorSummaries(diags), wantError)
			}
		}
	}
}

func TestValidateWebhookTargets(t *testing.T) {
	ctx := context.Background()
	webhookType := attributeType(alert.Schema().Type().TerraformType(ctx), "notification_group", "webhooks_settings").(tftypes.Set).ElementType
	recipientsType := attributeType(webhookType, "recipients")
	recipients := tftypes.NewValue(recipientsType, []tftypes.Value{stringValue("a@example.com")})
	for name, tc := range map[string]struct {
		webhook   map[string]tftypes.Value
		wantError bool
	}{
		"neither is rejected":         {map[string]tftypes.Value{"notify_on": stringValue("Triggered Only")}, true},
		"recipients are fine":         {map[string]tftypes.Value{"recipients": recipients}, false},
		"an integration is fine":      {map[string]tftypes.Value{"integration_id": tftypes.NewValue(tftypes.String, "1")}, false},
		"an unknown one is fine":      {map[string]tftypes.Value{"integration_id": tftypes.NewValue(tftypes.String, tftypes.UnknownValue)}, false},
		"both are left to the schema": {map[string]tftypes.Value{"integration_id": tftypes.NewValue(tftypes.String, "1"), "recipients": recipients}, false},
	} {
		groupType := attributeType(alert.Schema().Type().TerraformType(ctx), "notification_group")
		group := nullObject(groupType, map[string]tftypes.Value{"webhooks_settings": tftypes.NewValue(tftypes.Set{ElementType: webhookType}, []tftypes.Value{nullObject(webhookType, tc.webhook)})})
		diags := checkWebhookTargets(ctx, alertConfig(ctx, map[string]tftypes.Value{"notification_group": group}))
		if diags.HasError() != tc.wantError {
			t.Errorf("%s: errors = %v", name, errorSummaries(diags))
		}
	}
}

func TestValidateEvaluationPeriodLongerThanTimeframe(t *testing.T) {
	ctx := context.Background()
	number := func(n int) tftypes.Value { return tftypes.NewValue(tftypes.Number, n) }
	unknown := tftypes.NewValue(tftypes.Number, tftypes.UnknownValue)
	null := tftypes.NewValue(tftypes.Number, nil)
	root := alert.Schema().Type().TerraformType(ctx)
	scheduleType := attributeType(root, "evaluation_schedule")
	schedule := func(period tftypes.Value) tftypes.Value {
		return nullObject(scheduleType, map[string]tftypes.Value{
			"periodic": nullObject(attributeType(scheduleType, "periodic"), map[string]tftypes.Value{"evaluation_period_minutes": period}),
		})
	}
	tests := []struct {
		name              string
		period, timeframe tftypes.Value
		noSchedule        bool
		wantWarn          bool
	}{
		{name: "longer warns", period: number(30), timeframe: number(10), wantWarn: true},
		{name: "equal does not warn", period: number(10), timeframe: number(10)},
		{name: "shorter does not warn", period: number(5), timeframe: number(10)},
		{name: "unknown period does not warn", period: unknown, timeframe: number(10)},
		{name: "unknown timeframe does not warn", period: number(30), timeframe: unknown},
		{name: "null period does not warn", period: null, timeframe: number(10)},
		{name: "null timeframe does not warn", period: number(30), timeframe: null},
		{name: "no schedule does not warn", timeframe: number(10), noSchedule: true},
	}
	for _, arm := range armsWithAttribute(t, analyticsArms(), "timeframe_minutes") {
		for _, tt := range tests {
			t.Run(arm+" "+tt.name, func(t *testing.T) {
				set := map[string]tftypes.Value{
					"type_definition": typeDefinitionOf(ctx, map[string]map[string]tftypes.Value{
						arm: {"timeframe_minutes": tt.timeframe},
					}),
				}
				if !tt.noSchedule {
					set["evaluation_schedule"] = schedule(tt.period)
				}
				diags := validateAlertConfig(ctx, alertConfig(ctx, set))
				if diags.HasError() {
					t.Fatalf("errors = %v", errorSummaries(diags))
				}
				warnings := diags.Warnings()
				if (len(warnings) == 1) != tt.wantWarn || len(warnings) > 1 {
					t.Fatalf("warnings = %v, want a warning: %v", warnings, tt.wantWarn)
				}
				if !tt.wantWarn {
					return
				}
				want := path.Root("evaluation_schedule").AtName("periodic").AtName("evaluation_period_minutes")
				withPath, ok := warnings[0].(diag.DiagnosticWithPath)
				if !ok || !withPath.Path().Equal(want) {
					t.Errorf("warning path = %v, want %v", warnings[0], want)
				}
				if got := warnings[0].Detail(); got != "evaluation_period_minutes (30) is longer than timeframe_minutes (10): "+
					"data between evaluations is not covered by any evaluation, so events can be missed." {
					t.Errorf("warning detail = %q", got)
				}
			})
		}
	}
}
