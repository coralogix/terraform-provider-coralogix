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
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/coralogix/terraform-provider-coralogix/internal/provider/generated/alert"
)

// The items of notification_group_excess are notification groups, so the hooks that fix up
// notification_group must reach them too.

func excessGroupType(ctx context.Context) tftypes.Object {
	return attributeType(alert.Schema().Type().TerraformType(ctx), "notification_group_excess").(tftypes.List).ElementType.(tftypes.Object)
}

// excessGroups returns a notification_group_excess value with one group for each set of values.
func excessGroups(ctx context.Context, groups ...map[string]tftypes.Value) tftypes.Value {
	groupType := excessGroupType(ctx)
	items := make([]tftypes.Value, len(groups))
	for i, set := range groups {
		items[i] = nullObject(groupType, set)
	}
	return tftypes.NewValue(tftypes.List{ElementType: groupType}, items)
}

func excessDestinations(ctx context.Context, periods ...tftypes.Value) tftypes.Value {
	destinationsType := attributeType(excessGroupType(ctx), "destinations").(tftypes.List)
	items := make([]tftypes.Value, len(periods))
	for i, period := range periods {
		items[i] = nullObject(destinationsType.ElementType, map[string]tftypes.Value{
			"connector_id": stringValue("c"), "preset_id": stringValue("p"), "retriggering_period_minutes": period,
		})
	}
	return tftypes.NewValue(destinationsType, items)
}

func stateWithExcess(ctx context.Context, groups tftypes.Value) tfsdk.State {
	s := alert.Schema()
	return tfsdk.State{Schema: s, Raw: nullObject(s.Type().TerraformType(ctx), map[string]tftypes.Value{"notification_group_excess": groups})}
}

func TestAfterReadKeepsUnconfiguredExcessDestinationPeriodsNull(t *testing.T) {
	ctx := context.Background()
	number := func(n int64) tftypes.Value { return tftypes.NewValue(tftypes.Number, n) }
	null := tftypes.NewValue(tftypes.Number, nil)

	state := stateWithExcess(ctx, excessGroups(ctx,
		map[string]tftypes.Value{"destinations": excessDestinations(ctx, number(10))},
		map[string]tftypes.Value{"destinations": excessDestinations(ctx, number(10), number(600))},
	))
	prior := stateWithExcess(ctx, excessGroups(ctx,
		map[string]tftypes.Value{"destinations": excessDestinations(ctx, number(10))},
		map[string]tftypes.Value{"destinations": excessDestinations(ctx, null, number(600))},
	))
	if diags := afterReadAlert(ctx, &state, prior); diags.HasError() {
		t.Fatal(diags)
	}
	periods := func(group int) []types.Int64 {
		var out []types.Int64
		var destinations types.List
		if diags := state.GetAttribute(ctx, excessGroupsPath.AtListIndex(group).AtName("destinations"), &destinations); diags.HasError() {
			t.Fatal(diags)
		}
		for _, element := range destinations.Elements() {
			out = append(out, element.(types.Object).Attributes()["retriggering_period_minutes"].(types.Int64))
		}
		return out
	}
	if got := periods(0); got[0].ValueInt64() != 10 {
		t.Errorf("group 0 periods = %v, want [10]", got)
	}
	if got := periods(1); !got[0].IsNull() || got[1].ValueInt64() != 600 {
		t.Errorf("group 1 periods = %v, want [null 600]", got)
	}

	upgraded := stateWithExcess(ctx, excessGroups(ctx, map[string]tftypes.Value{"destinations": excessDestinations(ctx, number(10))}))
	if diags := afterReadAlert(ctx, &upgraded, nil); diags.HasError() {
		t.Fatal(diags)
	}
	var destinations types.List
	upgraded.GetAttribute(ctx, excessGroupsPath.AtListIndex(0).AtName("destinations"), &destinations)
	if period := destinations.Elements()[0].(types.Object).Attributes()["retriggering_period_minutes"]; !period.IsNull() {
		t.Errorf("a state upgrade keeps the period %v, want null", period)
	}
}

func TestValidateExcessWebhookTargets(t *testing.T) {
	ctx := context.Background()
	webhooksType := attributeType(excessGroupType(ctx), "webhooks_settings").(tftypes.Set)
	webhooks := func(set map[string]tftypes.Value) tftypes.Value {
		return tftypes.NewValue(webhooksType, []tftypes.Value{nullObject(webhooksType.ElementType, set)})
	}
	valid := map[string]tftypes.Value{"webhooks_settings": webhooks(map[string]tftypes.Value{"integration_id": stringValue("1")})}
	invalid := map[string]tftypes.Value{"webhooks_settings": webhooks(map[string]tftypes.Value{"notify_on": stringValue("Triggered Only")})}

	diags := checkWebhookTargets(ctx, alertConfig(ctx, map[string]tftypes.Value{"notification_group_excess": excessGroups(ctx, valid, invalid)}))
	if len(diags.Errors()) != 1 {
		t.Fatalf("errors = %v, want one for the second group", errorSummaries(diags))
	}
	if diags := checkWebhookTargets(ctx, alertConfig(ctx, map[string]tftypes.Value{"notification_group_excess": excessGroups(ctx, valid)})); diags.HasError() {
		t.Errorf("errors = %v, want none", errorSummaries(diags))
	}
	unknown := tftypes.NewValue(tftypes.List{ElementType: excessGroupType(ctx)}, tftypes.UnknownValue)
	if diags := checkWebhookTargets(ctx, alertConfig(ctx, map[string]tftypes.Value{"notification_group_excess": unknown})); diags.HasError() {
		t.Errorf("an unknown list: errors = %v, want none", errorSummaries(diags))
	}
}

// A webhook of an additional group that leaves out notify_on and retriggering_period keeps the state
// values, as one of notification_group does.
func TestPlanExcessWebhookAdvancedNotification(t *testing.T) {
	ctx := context.Background()
	webhooksType := attributeType(excessGroupType(ctx), "webhooks_settings").(tftypes.Set)
	periodType := attributeType(webhooksType.ElementType, "retriggering_period")
	webhook := func(notify, period tftypes.Value) map[string]tftypes.Value {
		return map[string]tftypes.Value{"webhooks_settings": tftypes.NewValue(webhooksType, []tftypes.Value{nullObject(webhooksType.ElementType, map[string]tftypes.Value{
			"integration_id": stringValue("1"), "notify_on": notify, "retriggering_period": period,
		})})}
	}
	period := tftypes.NewValue(periodType, map[string]tftypes.Value{"minutes": tftypes.NewValue(tftypes.Number, 10)})
	nullString, nullPeriod := tftypes.NewValue(tftypes.String, nil), tftypes.NewValue(periodType, nil)
	unknownString, unknownPeriod := tftypes.NewValue(tftypes.String, tftypes.UnknownValue), tftypes.NewValue(periodType, tftypes.UnknownValue)

	s := alert.Schema()
	root := s.Type().TerraformType(ctx)
	with := func(groups tftypes.Value) tftypes.Value {
		return nullObject(root, map[string]tftypes.Value{"notification_group_excess": groups})
	}
	req := resource.ModifyPlanRequest{
		Config: tfsdk.Config{Schema: s, Raw: with(excessGroups(ctx, webhook(nullString, nullPeriod)))},
		State:  tfsdk.State{Schema: s, Raw: with(excessGroups(ctx, webhook(stringValue("Triggered Only"), period)))},
	}
	resp := &resource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: s, Raw: with(excessGroups(ctx, webhook(unknownString, unknownPeriod)))}}
	if diags := planWebhookAdvancedNotification(req, resp); diags.HasError() {
		t.Fatal(diags)
	}
	want := with(excessGroups(ctx, webhook(stringValue("Triggered Only"), period)))
	if !resp.Plan.Raw.Equal(want) {
		t.Errorf("plan = %v, want the state values of the webhook", resp.Plan.Raw)
	}
}
