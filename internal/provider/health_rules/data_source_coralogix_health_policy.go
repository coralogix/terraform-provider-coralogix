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

package health_rules

import (
	"context"
	"fmt"

	"github.com/coralogix/terraform-provider-coralogix/internal/clientset"
	"github.com/coralogix/terraform-provider-coralogix/internal/utils"

	cxsdkOpenapi "github.com/coralogix/coralogix-management-sdk/go/openapi/cxsdk"
	healthRules "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/infrastructure_health_rules_service"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigure = &HealthPolicyDataSource{}

func NewHealthPolicyDataSource() datasource.DataSource {
	return &HealthPolicyDataSource{}
}

// HealthPolicyDataSource reads one built-in infrastructure health policy by its name and
// resource type. The ID of a built-in policy differs between accounts, and its name does not.
type HealthPolicyDataSource struct {
	client *healthRules.InfrastructureHealthRulesServiceAPIService
}

type HealthPolicyDataSourceModel struct {
	ID            types.String  `tfsdk:"id"`
	Name          types.String  `tfsdk:"name"`
	ResourceType  types.String  `tfsdk:"resource_type"`
	Description   types.String  `tfsdk:"description"`
	Enabled       types.Bool    `tfsdk:"enabled"`
	Threshold     types.Float64 `tfsdk:"threshold"`
	SemanticKey   types.String  `tfsdk:"semantic_key"`
	ThresholdUnit types.String  `tfsdk:"threshold_unit"`
}

func (d *HealthPolicyDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_health_policy"
}

func (d *HealthPolicyDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	clientSet, ok := req.ProviderData.(*clientset.ClientSet)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *clientset.ClientSet, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}

	d.client = clientSet.HealthRules()
}

func (d *HealthPolicyDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "A built-in infrastructure health policy, found by its name and resource type. " +
			"Built-in policies are read-only and owned by Coralogix. " +
			"The ID of a built-in policy differs between accounts, so look it up by name instead of writing the ID.",
		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Display name of the policy, such as `Pod CPU utilization high`. The match is exact.",
				Validators:          []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"resource_type": schema.StringAttribute{
				Required: true,
				MarkdownDescription: "Resource type the policy applies to: the identity keys of the resource, sorted and joined with `:`, " +
					"such as `k8s_cluster_name:k8s_deployment_name:k8s_namespace_name` for Kubernetes deployments.",
				Validators: []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Built-in policy ID.",
			},
			"description": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "What the policy checks.",
			},
			"enabled": schema.BoolAttribute{
				Computed:            true,
				MarkdownDescription: "Whether the policy is enabled in the catalog.",
			},
			"threshold": schema.Float64Attribute{
				Computed:            true,
				MarkdownDescription: "Default threshold of the policy, in the unit that `threshold_unit` names. Null when the policy has no threshold to override.",
			},
			"semantic_key": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Key of the policy's threshold, such as `cpu_utilization_threshold`. Null when the policy has no threshold to override.",
			},
			"threshold_unit": schema.StringAttribute{
				Computed: true,
				MarkdownDescription: "Unit of `threshold`: `THRESHOLD_UNIT_RATIO` (a fraction from 0 to 1), `THRESHOLD_UNIT_MILLICORES`, `THRESHOLD_UNIT_BYTES`, " +
					"or `THRESHOLD_UNIT_UNSPECIFIED` for a plain number with no unit or a policy with no threshold.",
			},
		},
	}
}

func (d *HealthPolicyDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data HealthPolicyDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	name := data.Name.ValueString()
	resourceType := data.ResourceType.ValueString()

	listResp, httpResponse, err := d.client.
		HealthPolicyServiceListBuiltInHealthPolicies(ctx).
		ResourceType(resourceType).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Error listing built-in health policies",
			utils.FormatOpenAPIErrors(cxsdkOpenapi.NewAPIError(httpResponse, err), "ListBuiltInHealthPolicies", resourceType),
		)
		return
	}

	var policies []healthRules.BuiltInHealthPolicy
	if listResp != nil {
		policies = listResp.Policies
	}
	policy, err := findHealthPolicy(policies, name, resourceType)
	if err != nil {
		resp.Diagnostics.AddError("Built-in health policy not found", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, flattenHealthPolicy(policy))...)
}

// findHealthPolicy returns the one policy with the name and the resource type. The request
// filters by resource type, and the check here keeps a wider response from matching.
func findHealthPolicy(policies []healthRules.BuiltInHealthPolicy, name, resourceType string) (*healthRules.BuiltInHealthPolicy, error) {
	var found []*healthRules.BuiltInHealthPolicy
	for i := range policies {
		if policies[i].Name == name && policies[i].ResourceType == resourceType {
			found = append(found, &policies[i])
		}
	}
	switch len(found) {
	case 0:
		return nil, fmt.Errorf("no built-in health policy has the name %q and the resource type %q", name, resourceType)
	case 1:
		return found[0], nil
	default:
		return nil, fmt.Errorf("%d built-in health policies have the name %q and the resource type %q", len(found), name, resourceType)
	}
}

func flattenHealthPolicy(policy *healthRules.BuiltInHealthPolicy) *HealthPolicyDataSourceModel {
	model := &HealthPolicyDataSourceModel{
		ID:            types.StringValue(policy.Id),
		Name:          types.StringValue(policy.Name),
		ResourceType:  types.StringValue(policy.ResourceType),
		Description:   types.StringPointerValue(policy.Description),
		Enabled:       types.BoolValue(policy.Enabled),
		Threshold:     types.Float64PointerValue(policy.Threshold),
		SemanticKey:   types.StringPointerValue(policy.SemanticKey),
		ThresholdUnit: types.StringNull(),
	}
	if policy.ThresholdUnit != nil {
		model.ThresholdUnit = types.StringValue(string(*policy.ThresholdUnit))
	}
	return model
}
