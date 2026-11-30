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

package dataplans

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sort"
	"testing"

	quotaRules "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/quota_allocation_rule_set_service"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/coralogix/terraform-provider-coralogix/internal/provider/generated/quotaallocationruleset"
)

// quotaReadClient points the generated client at a server that answers every call with body.
func quotaReadClient(t *testing.T, body string) *quotaRules.QuotaAllocationRuleSetServiceAPIService {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	cfg := quotaRules.NewConfiguration()
	cfg.Servers = quotaRules.ServerConfigurations{{URL: srv.URL}}
	cfg.HTTPClient = srv.Client()
	return quotaRules.NewAPIClient(cfg).QuotaAllocationRuleSetServiceAPI
}

// quotaRuleView is what a read shows of one rule.
type quotaRuleView struct {
	entityType, allocationType string
	cxManaged                  *bool
}

func quotaRuleViews(t *testing.T, rules attr.Value) []quotaRuleView {
	t.Helper()
	set, ok := rules.(interface{ Elements() []attr.Value })
	if !ok {
		t.Fatalf("rules is %T, want a set", rules)
	}
	var out []quotaRuleView
	for _, element := range set.Elements() {
		attrs := element.(interface{ Attributes() map[string]attr.Value }).Attributes()
		view := quotaRuleView{entityType: attrs["entity_type"].String(), allocationType: attrs["allocation_type"].String()}
		if managed, ok := attrs["cx_managed"]; ok {
			value := managed.String() == "true"
			view.cxManaged = &value
		}
		out = append(out, view)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].entityType < out[j].entityType })
	return out
}

// The API sends the three required properties of every rule, and omits the allocation type and cxManaged
// when they have no value.
const quotaRuleSetWithManagedRules = `{"ruleSet": {"id": "rule-set", "rules": [
	{"entityType": "alerts", "allocation": 10, "enabled": true, "canOverflow": false, "cxManaged": true, "allocationType": "QUOTA_ALLOCATION_TYPE_PERCENTAGE"},
	{"entityType": "logs", "allocation": 20, "enabled": true, "canOverflow": false},
	{"entityType": "metrics", "allocation": 30, "enabled": true, "canOverflow": false, "cxManaged": false, "allocationType": "QUOTA_ALLOCATION_TYPE_UNSPECIFIED"},
	{"entityType": "spans", "allocation": 40, "enabled": true, "canOverflow": false, "allocationType": "QUOTA_ALLOCATION_TYPE_LOCKED_UNITS"}
]}}`

func readQuotaResource(t *testing.T, body string) (resource.ReadResponse, tfsdk.State) {
	t.Helper()
	ctx := context.Background()
	r := quotaallocationruleset.NewResourceWithClient(quotaReadClient(t, body), quotaallocationruleset.Hooks{})
	var schema resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schema)
	state := tfsdk.State{Schema: schema.Schema, Raw: tftypes.NewValue(schema.Schema.Type().TerraformType(ctx), nil)}
	if diags := state.SetAttribute(ctx, path.Root("id"), "rule-set"); diags.HasError() {
		t.Fatal(diags)
	}
	resp := resource.ReadResponse{State: state}
	r.Read(ctx, resource.ReadRequest{State: state}, &resp)
	return resp, resp.State
}

// The resource keeps the rules that Coralogix manages out of its state, and reads an unspecified or
// a missing allocation type as percentage, as the released hooks did.
func TestQuotaAllocationRuleSetReadDropsManagedRulesAndReadsPercentage(t *testing.T) {
	resp, state := readQuotaResource(t, quotaRuleSetWithManagedRules)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	var rules attr.Value
	if diags := state.GetAttribute(context.Background(), path.Root("rules"), &rules); diags.HasError() {
		t.Fatal(diags)
	}
	want := []quotaRuleView{{`"logs"`, `"percentage"`, nil}, {`"metrics"`, `"percentage"`, nil}, {`"spans"`, `"locked_units"`, nil}}
	got := quotaRuleViews(t, rules)
	if len(got) != len(want) {
		t.Fatalf("got the rules %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("rule %d: got %v, want %v", i, got[i], want[i])
		}
	}
}

// A response without rules, as proto3 omits an empty list, reads as an empty set, not null: rules is
// required, so a null set would plan a change after import.
func TestQuotaAllocationRuleSetReadKeepsEmptyRulesEmpty(t *testing.T) {
	for name, body := range map[string]string{
		"no rules":              `{"ruleSet": {"id": "rule-set"}}`,
		"only managed rules":    `{"ruleSet": {"id": "rule-set", "rules": [{"entityType": "alerts", "allocation": 10, "enabled": true, "canOverflow": false, "cxManaged": true}]}}`,
		"an explicit empty set": `{"ruleSet": {"id": "rule-set", "rules": []}}`,
	} {
		t.Run(name, func(t *testing.T) {
			resp, state := readQuotaResource(t, body)
			if resp.Diagnostics.HasError() {
				t.Fatal(resp.Diagnostics)
			}
			var rules attr.Value
			if diags := state.GetAttribute(context.Background(), path.Root("rules"), &rules); diags.HasError() {
				t.Fatal(diags)
			}
			if rules.IsNull() || rules.IsUnknown() || len(quotaRuleViews(t, rules)) != 0 {
				t.Fatalf("got %s, want an empty set", rules)
			}
		})
	}
}

// The data source shows the rules that Coralogix manages, with cx_managed, and reads the allocation
// type as the resource does.
func TestQuotaAllocationRuleSetDataSourceShowsManagedRules(t *testing.T) {
	ctx := context.Background()
	d := quotaallocationruleset.NewDataSourceWithClient(quotaReadClient(t, quotaRuleSetWithManagedRules), quotaallocationruleset.Hooks{})
	var schema datasource.SchemaResponse
	d.Schema(ctx, datasource.SchemaRequest{}, &schema)
	resp := datasource.ReadResponse{State: tfsdk.State{Schema: schema.Schema, Raw: tftypes.NewValue(schema.Schema.Type().TerraformType(ctx), nil)}}
	d.Read(ctx, datasource.ReadRequest{}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	var rules attr.Value
	if diags := resp.State.GetAttribute(ctx, path.Root("rules"), &rules); diags.HasError() {
		t.Fatal(diags)
	}
	yes, no := true, false
	want := []quotaRuleView{{`"alerts"`, `"percentage"`, &yes}, {`"logs"`, `"percentage"`, &no}, {`"metrics"`, `"percentage"`, &no}, {`"spans"`, `"locked_units"`, &no}}
	got := quotaRuleViews(t, rules)
	if len(got) != len(want) {
		t.Fatalf("got the rules %v, want %v", got, want)
	}
	for i := range want {
		if got[i].entityType != want[i].entityType || got[i].allocationType != want[i].allocationType || *got[i].cxManaged != *want[i].cxManaged {
			t.Fatalf("rule %d: got %+v, want %+v", i, got[i], want[i])
		}
	}
}
