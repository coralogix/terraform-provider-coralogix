package provider

import (
	"context"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/coralogix/coralogix-management-sdk/go/openapi/gen/case_settings_service"
)

// caseSettingsResource wraps the generated Case Settings resource with two additions. Everything
// else is the generated code: the schema, the plan, Read, the import, and the data source.
//
//  1. A check of the default_codes list (ValidateConfig). It is permanent.
//  2. TEMPORARY: the cut of the server times in the state of a write. The Case Settings backend
//     returns create_time and update_time at nanosecond precision from Create and Update
//     (2026-12-07T10:00:00.123456789Z), and at microsecond precision from Get, with the extra digits
//     dropped, not rounded (2026-12-07T10:00:00.123456Z). The state that Create and Update write
//     would then differ from the state that a refresh or an import reads, and the import step of
//     the generated acceptance test fails. cutServerTimes cuts the two times to microseconds, so
//     the state of the write equals the state that Get gives. Delete cutServerTimes, the Create
//     and Update methods, and their tests when the backend returns the stored value from Create
//     and Update.
//
// The wrapper holds the generated resource as a resource.Resource, not as the generated type, so the
// generator still writes the manifest (it describes what a read returns, and Read is unchanged).

// caseSettingsServerTimes are the Terraform names of the times that only the server sets.
var caseSettingsServerTimes = []string{"create_time", "update_time"}

// It delegates every method of the framework interfaces that the generated resource has. A test
// checks that no such interface is left out.
type caseSettingsResource struct{ inner resource.Resource }

var (
	_ resource.ResourceWithConfigure        = (*caseSettingsResource)(nil)
	_ resource.ResourceWithConfigValidators = (*caseSettingsResource)(nil)
	_ resource.ResourceWithImportState      = (*caseSettingsResource)(nil)
	_ resource.ResourceWithModifyPlan       = (*caseSettingsResource)(nil)
	_ resource.ResourceWithValidateConfig   = (*caseSettingsResource)(nil)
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

// ValidateConfig rejects a configured default_codes list that does not name every built-in
// resolution code. The server adds the codes that a request leaves out and returns all of them, so
// a partial list, also an empty one, reads back longer than the plan and fails with an
// inconsistent result after the write. Omit default_codes to keep the server's list.
func (r *caseSettingsResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	if inner, ok := r.inner.(resource.ResourceWithValidateConfig); ok {
		inner.ValidateConfig(ctx, req, resp)
	}
	validateDefaultCodes(ctx, req.Config, &resp.Diagnostics)
}

// defaultCodesPath is the Terraform path of the list of built-in resolution codes.
var defaultCodesPath = path.Root("case_lifecycle").AtName("resolution_codes").AtName("default_codes")

// validateDefaultCodes adds an error when the configured default_codes list is known and does not
// hold every built-in kind of the API exactly once. A null or unknown list, and a list with an
// unknown element or kind, are not checked: Terraform validates again when the value is known.
func validateDefaultCodes(ctx context.Context, config tfsdk.Config, diags *diag.Diagnostics) {
	var list types.List
	if d := config.GetAttribute(ctx, defaultCodesPath, &list); d.HasError() || list.IsNull() || list.IsUnknown() {
		return
	}
	seen := map[string]int{}
	for _, element := range list.Elements() {
		object, ok := element.(types.Object)
		if !ok || object.IsNull() || object.IsUnknown() {
			return
		}
		kind, ok := object.Attributes()["kind"].(types.String)
		if !ok || kind.IsNull() || kind.IsUnknown() {
			return
		}
		seen[kind.ValueString()]++
	}
	var missing, repeated []string
	for _, kind := range case_settings_service.AllowedSystemResolutionCodeKindEnumValues {
		if kind == case_settings_service.SYSTEMRESOLUTIONCODEKIND_SYSTEM_RESOLUTION_CODE_KIND_UNSPECIFIED {
			continue
		}
		switch n := seen[string(kind)]; {
		case n == 0:
			missing = append(missing, string(kind))
		case n > 1:
			repeated = append(repeated, string(kind))
		}
	}
	if len(missing) == 0 && len(repeated) == 0 {
		return
	}
	detail := "The server adds the built-in resolution codes that a request leaves out and returns all of them, so a partial list reads back longer than the configuration and fails with an inconsistent result after the write. List every built-in kind exactly once, or omit default_codes."
	if len(missing) != 0 {
		detail += " Missing: " + strings.Join(missing, ", ") + "."
	}
	if len(repeated) != 0 {
		detail += " Repeated: " + strings.Join(repeated, ", ") + "."
	}
	diags.AddAttributeError(defaultCodesPath, "default_codes must name every built-in resolution code", detail)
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
