package provider

import (
	"context"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// TEMPORARY workaround for an inconsistency of the Case Settings backend. Create and Update return
// create_time and update_time at nanosecond precision (2026-12-07T10:00:00.123456789Z), and Get
// returns the stored value at microsecond precision, with the extra digits dropped, not rounded
// (2026-12-07T10:00:00.123456Z). The state that Create and Update write would then differ from the
// state that a refresh or an import reads, and the import step of the generated acceptance test
// fails.
//
// The wrapper below cuts the two times in the state that Create and Update write to microseconds, so
// that the state of the write equals the state that Get gives. It changes nothing else: Read, the
// import, and the data source are the generated ones. Delete this file, and the
// wrapGeneratedResources call in Resources, when the backend returns the stored value from Create
// and Update.

// caseSettingsServerTimes are the Terraform names of the times that only the server sets.
var caseSettingsServerTimes = []string{"create_time", "update_time"}

// caseSettingsResource is the generated resource with its server times cut to the precision of Get.
// It holds the generated resource as a resource.Resource and delegates every method of the framework
// interfaces that the generated resource has, so the schema, the plan, the import, and Read stay the
// generated ones. A test checks that no such interface is left out.
type caseSettingsResource struct{ inner resource.Resource }

var (
	_ resource.ResourceWithConfigure        = (*caseSettingsResource)(nil)
	_ resource.ResourceWithConfigValidators = (*caseSettingsResource)(nil)
	_ resource.ResourceWithImportState      = (*caseSettingsResource)(nil)
	_ resource.ResourceWithModifyPlan       = (*caseSettingsResource)(nil)
)

func (r *caseSettingsResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	r.inner.Metadata(ctx, req, resp)
}

func (r *caseSettingsResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	r.inner.Schema(ctx, req, resp)
}

func (r *caseSettingsResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.inner.(resource.ResourceWithConfigure).Configure(ctx, req, resp)
}

func (r *caseSettingsResource) ConfigValidators(ctx context.Context) []resource.ConfigValidator {
	return r.inner.(resource.ResourceWithConfigValidators).ConfigValidators(ctx)
}

func (r *caseSettingsResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	r.inner.(resource.ResourceWithImportState).ImportState(ctx, req, resp)
}

func (r *caseSettingsResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	r.inner.(resource.ResourceWithModifyPlan).ModifyPlan(ctx, req, resp)
}

func (r *caseSettingsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	r.inner.Read(ctx, req, resp)
}

func (r *caseSettingsResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	r.inner.Delete(ctx, req, resp)
}

func (r *caseSettingsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	r.inner.Create(ctx, req, resp)
	cutServerTimes(ctx, &resp.State, &resp.Diagnostics)
}

func (r *caseSettingsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	r.inner.Update(ctx, req, resp)
	cutServerTimes(ctx, &resp.State, &resp.Diagnostics)
}

// cutServerTimes cuts each server time of state to microseconds. A time that is null, unknown, or
// not an RFC 3339 time stays as it is, and nothing is cut after an error.
func cutServerTimes(ctx context.Context, state *tfsdk.State, diags *diag.Diagnostics) {
	if diags.HasError() {
		return
	}
	for _, name := range caseSettingsServerTimes {
		var value types.String
		if d := state.GetAttribute(ctx, path.Root(name), &value); d.HasError() || value.IsNull() || value.IsUnknown() {
			continue
		}
		t, err := time.Parse(time.RFC3339Nano, value.ValueString())
		if err != nil {
			continue
		}
		diags.Append(state.SetAttribute(ctx, path.Root(name), t.Truncate(time.Microsecond).Format(time.RFC3339Nano))...)
	}
}

// caseSettingsTypeName is the Terraform type of the resource that the wrapper gives its times.
const caseSettingsTypeName = "coralogix_case_settings"

// wrapGeneratedResources gives the Case Settings resource the wrapper above and leaves every other
// generated resource as it is. It finds the resource by its type name.
func wrapGeneratedResources(constructors []func() resource.Resource) []func() resource.Resource {
	out := make([]func() resource.Resource, len(constructors))
	for i, constructor := range constructors {
		out[i] = constructor
		var meta resource.MetadataResponse
		constructor().Metadata(context.Background(), resource.MetadataRequest{ProviderTypeName: "coralogix"}, &meta)
		if meta.TypeName == caseSettingsTypeName {
			out[i] = func() resource.Resource { return &caseSettingsResource{inner: constructor()} }
		}
	}
	return out
}
