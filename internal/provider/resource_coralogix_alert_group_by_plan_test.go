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
	"context"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

const alertGroupByPlanConfig = `{
	"id": "an-alert-id",
	"name": "NAME",
	"enabled": true,
	"priority": "P3",
	"phantom_mode": false,
	"type_definition": {
		"metric_threshold": {
			"metric_filter": {"promql": "sum by (service_name) (up) or on() vector(0)"},
			"rules": [{"condition": {"threshold": THRESHOLD, "for_over_pct": 10, "of_the_last": "10m", "condition_type": "MORE_THAN"}, "override": {"priority": "P3"}}],
			"missing_values": {"replace_with_zero": true},
			"undetected_values_management": UNDETECTED
		}
	}
}`

// The API infers group_by from the PromQL of a metric alert on every save that sends none, so the plan must
// not pin an unconfigured group_by to the state when the alert changes, including an alert whose state holds
// null because it was saved before the API read its query shape. It must keep the state when nothing changes,
// or every plan of an unchanged alert would show group_by as known after apply. This runs through the
// protocol, so it also covers the plan steps that run after the framework has marked the computed values.
func TestPlanAlertGroupByFollowsTheAlertNotTheQuery(t *testing.T) {
	ctx := context.Background()
	object := alertResourceObjectType(ctx, t)
	render := func(name, threshold, undetected string) string {
		return strings.NewReplacer("NAME", name, "THRESHOLD", threshold, "UNDETECTED", undetected).Replace(alertGroupByPlanConfig)
	}
	groupByOf := func(v tftypes.Value) tftypes.Value {
		var attrs map[string]tftypes.Value
		if err := v.As(&attrs); err != nil {
			t.Fatal(err)
		}
		return attrs["group_by"]
	}
	listType := tftypes.List{ElementType: tftypes.String}
	keys := `["service_name"]`
	for _, stateKeys := range []string{keys, "null"} {
		// The state is the configuration plus what the API filled in.
		prior := alertValueFromJSON(t, object, render("a", "5", `{"auto_retire_timeframe": "NEVER", "trigger_undetected_values": false}`), map[string]string{
			"deleted": "false", "notification_group": alertNotificationGroupDefault, "group_by": stateKeys,
		})
		for _, tc := range []struct {
			name, config string
			changes      bool
		}{
			{"no change", render("a", "5", "null"), false},
			{"another threshold", render("a", "6", "null"), true},
			{"another name", render("b", "5", "null"), true},
		} {
			planned := planAlertResourceChange(ctx, t, object, prior, alertValueFromJSON(t, object, tc.config, nil))
			want := groupByOf(prior)
			if tc.changes {
				want = tftypes.NewValue(listType, tftypes.UnknownValue)
			}
			if got := groupByOf(planned); !got.Equal(want) {
				t.Errorf("state group_by = %s, %s: planned group_by = %s, want %s", stateKeys, tc.name, got, want)
			}
			if !tc.changes && !planned.Equal(prior) {
				t.Errorf("state group_by = %s, %s: the plan is not empty:%s", stateKeys, tc.name, describeValueDiff(t, prior, planned))
			}
		}
	}
}
