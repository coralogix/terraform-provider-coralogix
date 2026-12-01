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
	"reflect"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"

	alertapi "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/alert_definitions_service"
)

// beforeWriteAlert moves the schedule of the generated request to UTC, as the API stores it, and adds the
// access policy, which the generated request does not hold.
func beforeWriteAlert(ctx context.Context, config tfsdk.Config, plan tfsdk.Plan, _ *tfsdk.State, body any) diag.Diagnostics {
	switch b := body.(type) {
	case *alertapi.CreateAlertDefinitionRequest:
		return beforeCreateAlert(ctx, config, plan, b)
	case *alertapi.ReplaceAlertDefinitionRequest:
		return beforeUpdateAlert(ctx, config, plan, nil, b)
	default:
		return diag.Diagnostics{diag.NewErrorDiagnostic("Unexpected request body", fmt.Sprintf("The alert request body is %T.", body))}
	}
}

func beforeCreateAlert(ctx context.Context, config tfsdk.Config, plan tfsdk.Plan, body *alertapi.CreateAlertDefinitionRequest) diag.Diagnostics {
	diags := adjustProperties(ctx, plan, body.AlertDefProperties)
	if diags.HasError() {
		return diags
	}
	policy, policyDiags := configuredAccessPolicy(ctx, config)
	diags.Append(policyDiags...)
	body.AccessPolicy = accessPolicyForCreate(policy)
	omitRowsAsPermutations(body.AlertDefProperties)
	return diags
}

func beforeUpdateAlert(ctx context.Context, config tfsdk.Config, plan tfsdk.Plan, _ *tfsdk.State, body *alertapi.ReplaceAlertDefinitionRequest) diag.Diagnostics {
	diags := adjustProperties(ctx, plan, body.AlertDefProperties)
	if diags.HasError() {
		return diags
	}
	policy, policyDiags := configuredAccessPolicy(ctx, config)
	diags.Append(policyDiags...)
	body.AccessPolicy = accessPolicyActionForUpdate(policy)
	diags.Append(clearOmittedDescription(ctx, plan, body.AlertDefProperties)...)
	omitRowsAsPermutations(body.AlertDefProperties)
	return diags
}

// omitRowsAsPermutations leaves use_rows_as_permutations out of the request. The API derives it from the
// DataPrime query (true when the query has group-by keys) and overrides a value that disagrees, so clients
// should not send it. A configured value stays in state (keepConfiguredRowsAsPermutations).
func omitRowsAsPermutations(properties *alertapi.AlertDefProperties) {
	if properties != nil && properties.AnalyticsThreshold != nil {
		properties.AnalyticsThreshold.UseRowsAsPermutations = nil
	}
}

var descriptionPath = path.Root("description")

// clearOmittedDescription sends description "" on Replace when the configuration leaves it out. The
// API keeps a stored description that a Replace omits and clears it only for an explicit "", so
// without this a removed description would stay on the alert. Create omits it, because a new alert has
// none to clear; a configured value, "" too, is already in the request.
func clearOmittedDescription(ctx context.Context, plan tfsdk.Plan, properties *alertapi.AlertDefProperties) diag.Diagnostics {
	if properties == nil {
		return nil
	}
	var description types.String
	diags := plan.GetAttribute(ctx, descriptionPath, &description)
	if diags.HasError() || !description.IsNull() {
		return diags
	}
	empty := ""
	properties.Description = &empty
	return diags
}

// adjustProperties moves the schedule of the request to UTC, and drops what the released request did not hold.
func adjustProperties(ctx context.Context, plan tfsdk.Plan, properties *alertapi.AlertDefProperties) diag.Diagnostics {
	if properties == nil {
		return nil
	}
	diags := scheduleToUTC(ctx, plan, properties.ActiveOn)
	if diags.HasError() {
		return diags
	}
	dropEmptyNoDataPolicies(reflect.ValueOf(properties))
	return diags
}

// configuredAccessPolicy returns the access_policy the configuration sets: an Optional and
// Computed attribute keeps its state value in the plan, so the plan cannot tell a configured
// policy from one the backend read carried.
func configuredAccessPolicy(ctx context.Context, config tfsdk.Config) (types.String, diag.Diagnostics) {
	var policy types.String
	diags := config.GetAttribute(ctx, path.Root("access_policy"), &policy)
	return policy, diags
}

// accessPolicyForCreate maps the configured access_policy to the plain-string field of the Create
// request: an absent or empty policy is omitted, so the alert is created without one.
func accessPolicyForCreate(policy types.String) *string {
	if policy.IsNull() || policy.IsUnknown() || policy.ValueString() == "" {
		return nil
	}
	return policy.ValueStringPointer()
}

// accessPolicyActionForUpdate maps the configured access_policy to the access policy action of the
// Replace request: a configured value upserts, an explicit "" deletes the remote policy, and an
// attribute that the configuration leaves out sends no action and leaves the remote policy unchanged.
func accessPolicyActionForUpdate(policy types.String) *alertapi.AccessPolicyAction {
	if policy.IsNull() || policy.IsUnknown() {
		return nil
	}
	if policy.ValueString() == "" {
		return &alertapi.AccessPolicyAction{Delete: map[string]interface{}{}}
	}
	return &alertapi.AccessPolicyAction{Upsert: policy.ValueStringPointer()}
}
