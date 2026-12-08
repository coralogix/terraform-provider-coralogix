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

package metrics

import (
	"context"
	"fmt"
	"net/http"

	"github.com/coralogix/coralogix-management-sdk/go/openapi/cxsdk"
	ams "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/metrics_data_archive_service"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/coralogix/terraform-provider-coralogix/internal/clientset"
	"github.com/coralogix/terraform-provider-coralogix/internal/provider/generated/archivemetrics"
)

// ArchiveMetricsHooks are the handwritten steps of the generated coralogix_archive_metrics.
// A response with no S3, IBM or GCS storage is an error, as in the released resource: the
// generated flatten would read it as an archive without storage.
func ArchiveMetricsHooks() archivemetrics.Hooks {
	return archivemetrics.Hooks{BeforeFlatten: beforeFlattenArchiveMetrics}
}

func beforeFlattenArchiveMetrics(ctx context.Context, v *ams.TenantConfigV2) diag.Diagnostics {
	// disabled is a proto3 bool: a response leaves it out when it is false.
	if v.Disabled == nil {
		v.Disabled = ams.PtrBool(false)
	}
	return requireStorage(ctx, v)
}

func requireStorage(_ context.Context, v *ams.TenantConfigV2) diag.Diagnostics {
	var diags diag.Diagnostics
	if v.S3 == nil && v.Ibm == nil && v.Gcs == nil {
		diags.AddError("Error reading coralogix_archive_metrics",
			"the tenant configuration uses an unsupported storage backend; only IBM, S3 and GCS are supported")
	}
	return diags
}

// switchedArchiveMetricsResource is the generated coralogix_archive_metrics plus the switch of the archive.
// ConfigureTenant cannot disable the archive: the API has calls of their own for it, and the
// resource makes the one that the plan needs after the generated write. The generated schema reads
// disabled only, because no write request of the contract holds it; this type lets the
// configuration set it. Destroy does not disable the archive: it only removes the resource from
// the state, as the released resource did.
type switchedArchiveMetricsResource struct {
	*archivemetrics.Resource
	client *ams.MetricsDataArchiveServiceAPIService
}

var (
	_ resource.Resource                     = (*switchedArchiveMetricsResource)(nil)
	_ resource.ResourceWithConfigure        = (*switchedArchiveMetricsResource)(nil)
	_ resource.ResourceWithConfigValidators = (*switchedArchiveMetricsResource)(nil)
	_ resource.ResourceWithImportState      = (*switchedArchiveMetricsResource)(nil)
	_ resource.ResourceWithValidateConfig   = (*switchedArchiveMetricsResource)(nil)
)

// NewArchiveMetricsResource returns coralogix_archive_metrics.
func NewArchiveMetricsResource() resource.Resource {
	return &switchedArchiveMetricsResource{Resource: archivemetrics.NewResource(ArchiveMetricsHooks()).(*archivemetrics.Resource)}
}

// newArchiveMetricsResourceWithClient returns the resource with an injected API client.
func newArchiveMetricsResourceWithClient(client *ams.MetricsDataArchiveServiceAPIService) resource.Resource {
	return &switchedArchiveMetricsResource{
		Resource: archivemetrics.NewResourceWithClient(client, ArchiveMetricsHooks()).(*archivemetrics.Resource),
		client:   client,
	}
}

func (r *switchedArchiveMetricsResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.Resource.Configure(ctx, req, resp)
	if resp.Diagnostics.HasError() || req.ProviderData == nil {
		return
	}
	if cs, ok := req.ProviderData.(*clientset.ClientSet); ok {
		r.client = cs.ArchiveMetrics()
	}
}

// Schema is the generated schema, with disabled Optional as well as Computed. A configuration that
// leaves it out keeps the value that the archive has, so an upgrade and an import plan no change.
func (r *switchedArchiveMetricsResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	r.Resource.Schema(ctx, req, resp)
	disabled, ok := resp.Schema.Attributes["disabled"].(schema.BoolAttribute)
	if !ok {
		resp.Diagnostics.AddError("Unexpected schema of coralogix_archive_metrics",
			"the generated schema has no bool attribute disabled")
		return
	}
	disabled.Optional = true
	resp.Schema.Attributes["disabled"] = disabled
}

func (r *switchedArchiveMetricsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	r.Resource.Create(ctx, req, resp)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(r.applyDisabled(ctx, req.Plan, &resp.State)...)
}

func (r *switchedArchiveMetricsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	r.Resource.Update(ctx, req, resp)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(r.applyDisabled(ctx, req.Plan, &resp.State)...)
}

// applyDisabled enables or disables the archive when the planned value differs from the value that
// the read after the write returned, and writes the value of a new read to the state. A plan that
// does not know the value (a new resource without the attribute) keeps what the API has. The
// planned value is the configured one, or the state value when the configuration leaves it out,
// so a write that changes the switch as a side effect is undone too.
func (r *switchedArchiveMetricsResource) applyDisabled(ctx context.Context, plan tfsdk.Plan, state *tfsdk.State) diag.Diagnostics {
	var diags diag.Diagnostics
	var want, got types.Bool
	diags.Append(plan.GetAttribute(ctx, path.Root("disabled"), &want)...)
	diags.Append(state.GetAttribute(ctx, path.Root("disabled"), &got)...)
	if diags.HasError() || want.IsNull() || want.IsUnknown() || want.Equal(got) {
		return diags
	}
	var httpResp *http.Response
	var err error
	if want.ValueBool() {
		_, httpResp, err = r.client.MetricsConfiguratorPublicServiceDisableArchive(ctx).Execute()
	} else {
		_, httpResp, err = r.client.MetricsConfiguratorPublicServiceEnableArchive(ctx).Execute()
	}
	if err != nil {
		diags.AddError("Unable to "+switchVerb(want.ValueBool())+" coralogix_archive_metrics",
			fmt.Sprintf("The storage configuration is applied, but the archive is not %sd: %s", switchVerb(want.ValueBool()), cxsdk.NewAPIError(httpResp, err)))
		return diags
	}
	out, httpResp, err := r.client.MetricsConfiguratorPublicServiceGetTenantConfig(ctx).Execute()
	if err != nil {
		diags.AddError("Unable to read coralogix_archive_metrics",
			fmt.Sprintf("The archive is %sd, but reading it failed: %s", switchVerb(want.ValueBool()), cxsdk.NewAPIError(httpResp, err)))
		return diags
	}
	read := out.GetTenantConfig()
	diags.Append(state.SetAttribute(ctx, path.Root("disabled"), read.GetDisabled())...)
	return diags
}

func switchVerb(disable bool) string {
	if disable {
		return "disable"
	}
	return "enable"
}

// NewArchiveMetricsDataSource returns coralogix_archive_metrics, the generated data source of the
// resource. It reads the one metrics archive of the company and takes no input.
func NewArchiveMetricsDataSource() datasource.DataSource {
	return archivemetrics.NewDataSource(ArchiveMetricsHooks())
}
