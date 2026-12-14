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
	"reflect"
	"slices"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	alertapi "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/alert_definitions_service"
	"github.com/coralogix/terraform-provider-coralogix/internal/provider/generated/alert"
)

// The hooks keep per-arm tables for the facts about an alert type that the schema cannot state. These tests
// derive the arms from the generated schema and fail for a new alert type that no table classifies, so it
// cannot take the default of a table silently.

// schemaArms returns the arms of type_definition of the generated schema.
func schemaArms(t *testing.T) map[string]schema.Attribute {
	t.Helper()
	typeDefinition, ok := alert.Schema().Attributes["type_definition"].(schema.SingleNestedAttribute)
	if !ok {
		t.Fatal("type_definition is not a SingleNestedAttribute")
	}
	return typeDefinition.Attributes
}

func inAny(arm string, tables ...[]string) bool {
	for _, table := range tables {
		if slices.Contains(table, arm) {
			return true
		}
	}
	return false
}

// emptyGroupByForm and apiArmIsSet find an arm in the API alert by its name, so every arm needs a field of
// the same name there.
func TestEveryArmHasAFieldInTheAPIAlert(t *testing.T) {
	apiAlert := reflect.TypeOf(alertapi.AlertDefProperties{})
	for _, arm := range slices.Sorted(maps.Keys(schemaArms(t))) {
		field, ok := apiAlert.FieldByName(goFieldName(arm))
		if !ok || field.Type.Kind() != reflect.Pointer || field.Type.Elem().Kind() != reflect.Struct {
			t.Errorf("alert type %q has no field %s in the API alert: emptyGroupByForm cannot read it (alert_hooks_read.go, apiArmIsSet)", arm, goFieldName(arm))
		}
	}
}

// An alert type has a no_data_policy that the API returns as null when the policy is missing (analyticsArms,
// whose empty block is rejected) or as an object without values (noDataPolicyReadAsEmpty, a frozen list). A
// new alert type is in analyticsArms by construction, so only a contradiction fails here.
func TestNoDataPolicyArmsAreClassified(t *testing.T) {
	arms := schemaArms(t)
	readAsEmpty := map[string]bool{}
	for _, candidate := range noDataPolicyReadAsEmpty {
		var matches []string
		for arm := range arms {
			if apiArmType(arm) == candidate {
				matches = append(matches, arm)
			}
		}
		if len(matches) != 1 {
			t.Errorf("noDataPolicyReadAsEmpty lists %s, which must be the API type of exactly one alert type, found %v (alert_hooks_defaults.go)", candidate, matches)
			continue
		}
		readAsEmpty[matches[0]] = true
	}
	for _, arm := range slices.Sorted(maps.Keys(arms)) {
		hasPolicy := armHasAttribute(arms[arm], "no_data_policy")
		inAnalytics := slices.Contains(analyticsArms(), arm)
		switch {
		case hasPolicy && inAnalytics == readAsEmpty[arm]:
			t.Errorf("alert type %q has a no_data_policy: it must be in exactly one of analyticsArms and noDataPolicyReadAsEmpty; "+
				"in analyticsArms = %v, in noDataPolicyReadAsEmpty = %v", arm, inAnalytics, readAsEmpty[arm])
		case !hasPolicy && (inAnalytics || readAsEmpty[arm]):
			t.Errorf("alert type %q has no no_data_policy in the schema, but a table lists it: remove it", arm)
		}
	}
}

// The derived list keeps the released analytics arms. It may gain new arms.
func TestAnalyticsArmsKeepTheReleasedOnes(t *testing.T) {
	got := analyticsArms()
	for _, released := range []string{"analytics_result_count", "analytics_threshold"} {
		if !slices.Contains(got, released) {
			t.Errorf("analyticsArms() = %v, want it to contain %q", got, released)
		}
	}
}

// A new alert type with a no_data_policy needs no edit: the derivation adds it to the list of the real
// schema, and one without a no_data_policy stays out.
func TestDeriveAnalyticsArmsIncludesANewArm(t *testing.T) {
	arms := maps.Clone(schemaArms(t))
	baseline := deriveAnalyticsArms(arms, apiArmType)
	arms["future_arm"] = schema.SingleNestedAttribute{Attributes: map[string]schema.Attribute{
		"no_data_policy": schema.SingleNestedAttribute{},
	}}
	arms["future_arm_without_policy"] = schema.SingleNestedAttribute{Attributes: map[string]schema.Attribute{}}
	got := deriveAnalyticsArms(arms, func(arm string) reflect.Type {
		if arm == "future_arm" || arm == "future_arm_without_policy" {
			return nil
		}
		return apiArmType(arm)
	})
	want := slices.Sorted(slices.Values(append(slices.Clone(baseline), "future_arm")))
	if !slices.Equal(got, want) {
		t.Errorf("deriveAnalyticsArms = %v, want %v", got, want)
	}
}

func TestHooksToleratePlanAndReadOfAnUnknownArm(t *testing.T) {
	// An alert type that no table lists: the attribute of type_definition has an arm the tables do not know.
	unknown := types.ObjectValueMust(map[string]attr.Type{"future_alert_type": types.ObjectType{AttrTypes: map[string]attr.Type{}}},
		map[string]attr.Value{"future_alert_type": types.ObjectValueMust(map[string]attr.Type{}, map[string]attr.Value{})})
	if anyArmIsSet(unknown, armsWithoutGroupBy) || anyArmIsSet(unknown, analyticsArms()) {
		t.Error("an alert type that no table lists is in armsWithoutGroupBy or analyticsArms()")
	}
	if anyArmHasOverrideRules(context.Background(), unknown) {
		t.Error("an alert type without rules has override rules")
	}
	empty := types.ListValueMust(types.StringType, []attr.Value{})
	for name, v := range map[string]*alertapi.AlertDef{
		"nil alert": nil, "no properties": {}, "no arm": {AlertDefProperties: &alertapi.AlertDefProperties{}},
	} {
		if got := emptyGroupByForm(empty, v); !got.IsNull() {
			t.Errorf("%s: an empty group_by reads as %s, want null", name, got)
		}
	}
}

// The tables of the hooks name alert types, so each must name one that the schema has. emptyGroupByForm gives
// the empty list to the alert types of armsReadingEmptyGroupByAsList, which is what the released resource read.
func TestGroupByTablesNameSchemaArms(t *testing.T) {
	arms := schemaArms(t)
	for name, table := range map[string][]string{
		"armsWithoutGroupBy": armsWithoutGroupBy, "armsReadingEmptyGroupByAsList": armsReadingEmptyGroupByAsList,
		"armsWithConfiguredGroupBy": armsWithConfiguredGroupBy,
	} {
		for _, arm := range table {
			if _, ok := arms[arm]; !ok {
				t.Errorf("%s lists %q, which the schema no longer has as an alert type: remove it", name, arm)
			}
		}
		if len(slices.Compact(slices.Sorted(slices.Values(table)))) != len(table) {
			t.Errorf("%s lists an alert type twice", name)
		}
	}
}
