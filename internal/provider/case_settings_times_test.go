package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/coralogix/terraform-provider-coralogix/internal/provider/generated"
	"github.com/coralogix/terraform-provider-coralogix/internal/provider/generated/casesettings"
)

func caseSettingsState(t *testing.T) tfsdk.State {
	t.Helper()
	var resp resource.SchemaResponse
	casesettings.NewResource().Schema(context.Background(), resource.SchemaRequest{}, &resp)
	return tfsdk.State{Schema: resp.Schema, Raw: tftypes.NewValue(resp.Schema.Type().TerraformType(context.Background()), nil)}
}

func stateTime(t *testing.T, state tfsdk.State, name string) types.String {
	t.Helper()
	var v types.String
	if d := state.GetAttribute(context.Background(), path.Root(name), &v); d.HasError() {
		t.Fatal(d)
	}
	return v
}

// The state of a write holds the times at the precision that Get returns: microseconds, with the extra
// digits dropped.
func TestCutServerTimesCutsToMicroseconds(t *testing.T) {
	ctx := context.Background()
	state := caseSettingsState(t)
	for name, value := range map[string]string{
		"create_time": "2026-12-07T10:00:00.123456789Z",
		"update_time": "2026-12-07T10:00:00.999999999Z", // dropped, not rounded up
	} {
		if d := state.SetAttribute(ctx, path.Root(name), value); d.HasError() {
			t.Fatal(d)
		}
	}
	var diags diag.Diagnostics
	cutServerTimes(ctx, &state, &diags)
	if diags.HasError() {
		t.Fatal(diags)
	}
	if got := stateTime(t, state, "create_time").ValueString(); got != "2026-12-07T10:00:00.123456Z" {
		t.Errorf("create_time = %q", got)
	}
	if got := stateTime(t, state, "update_time").ValueString(); got != "2026-12-07T10:00:00.999999Z" {
		t.Errorf("update_time = %q", got)
	}
}

// A time that has microsecond precision or less, the same format that Get gives (the shortest form), is
// unchanged. A null or unknown time, and text that is no time, stay as they are.
func TestCutServerTimesLeavesOtherValues(t *testing.T) {
	ctx := context.Background()
	state := caseSettingsState(t)
	if d := state.SetAttribute(ctx, path.Root("create_time"), "2026-12-07T10:00:00.5Z"); d.HasError() {
		t.Fatal(d)
	}
	if d := state.SetAttribute(ctx, path.Root("update_time"), "not a time"); d.HasError() {
		t.Fatal(d)
	}
	var diags diag.Diagnostics
	cutServerTimes(ctx, &state, &diags)
	if diags.HasError() {
		t.Fatal(diags)
	}
	if got := stateTime(t, state, "create_time").ValueString(); got != "2026-12-07T10:00:00.5Z" {
		t.Errorf("create_time = %q", got)
	}
	if got := stateTime(t, state, "update_time").ValueString(); got != "not a time" {
		t.Errorf("update_time = %q", got)
	}
	empty := caseSettingsState(t)
	cutServerTimes(ctx, &empty, &diags)
	if diags.HasError() || !stateTime(t, empty, "create_time").IsNull() {
		t.Errorf("null time: diags = %v", diags)
	}
}

// After an error nothing is cut.
func TestCutServerTimesDoesNothingAfterAnError(t *testing.T) {
	ctx := context.Background()
	state := caseSettingsState(t)
	if d := state.SetAttribute(ctx, path.Root("create_time"), "2026-12-07T10:00:00.123456789Z"); d.HasError() {
		t.Fatal(d)
	}
	var diags diag.Diagnostics
	diags.AddError("failed", "the write failed")
	cutServerTimes(ctx, &state, &diags)
	if got := stateTime(t, state, "create_time").ValueString(); got != "2026-12-07T10:00:00.123456789Z" {
		t.Errorf("create_time = %q", got)
	}
}

// Only the Case Settings resource is wrapped, and the wrapper keeps the schema and the type name.
func TestWrapGeneratedResourcesWrapsOnlyCaseSettings(t *testing.T) {
	ctx := context.Background()
	constructors := generated.Resources()
	wrapped := wrapGeneratedResources(constructors)
	if len(wrapped) != len(constructors) {
		t.Fatalf("%d constructors, want %d", len(wrapped), len(constructors))
	}
	found := 0
	for i := range constructors {
		_, isWrapper := wrapped[i]().(*caseSettingsResource)
		var meta resource.MetadataResponse
		constructors[i]().Metadata(ctx, resource.MetadataRequest{ProviderTypeName: "coralogix"}, &meta)
		isCaseSettings := meta.TypeName == "coralogix_case_settings"
		if isWrapper != isCaseSettings {
			t.Errorf("constructor %d: wrapped = %v, case settings = %v", i, isWrapper, isCaseSettings)
		}
		if isWrapper {
			found++
			var before, after resource.SchemaResponse
			constructors[i]().Schema(ctx, resource.SchemaRequest{}, &before)
			wrapped[i]().Schema(ctx, resource.SchemaRequest{}, &after)
			if !before.Schema.Type().Equal(after.Schema.Type()) {
				t.Error("the wrapper changes the schema")
			}
		}
	}
	if found != 1 {
		t.Errorf("%d wrapped resources, want 1", found)
	}
}

// The wrapper has every optional framework interface that the generated resource has, because it
// delegates by name and a missing method would drop that behavior silently after a regeneration.
func TestCaseSettingsWrapperKeepsEveryInterfaceOfTheGeneratedResource(t *testing.T) {
	inner := casesettings.NewResource()
	wrapper := &caseSettingsResource{inner: inner}
	checks := []struct {
		name         string
		inner, outer bool
	}{
		{"ResourceWithConfigure", isA[resource.ResourceWithConfigure](inner), isA[resource.ResourceWithConfigure](wrapper)},
		{"ResourceWithConfigValidators", isA[resource.ResourceWithConfigValidators](inner), isA[resource.ResourceWithConfigValidators](wrapper)},
		{"ResourceWithImportState", isA[resource.ResourceWithImportState](inner), isA[resource.ResourceWithImportState](wrapper)},
		{"ResourceWithModifyPlan", isA[resource.ResourceWithModifyPlan](inner), isA[resource.ResourceWithModifyPlan](wrapper)},
		{"ResourceWithUpgradeState", isA[resource.ResourceWithUpgradeState](inner), isA[resource.ResourceWithUpgradeState](wrapper)},
		{"ResourceWithValidateConfig", isA[resource.ResourceWithValidateConfig](inner), isA[resource.ResourceWithValidateConfig](wrapper)},
		{"ResourceWithMoveState", isA[resource.ResourceWithMoveState](inner), isA[resource.ResourceWithMoveState](wrapper)},
		{"ResourceWithIdentity", isA[resource.ResourceWithIdentity](inner), isA[resource.ResourceWithIdentity](wrapper)},
	}
	for _, c := range checks {
		if c.inner != c.outer {
			t.Errorf("%s: generated resource has it = %v, wrapper has it = %v", c.name, c.inner, c.outer)
		}
	}
}

func isA[T any](v any) bool {
	_, ok := v.(T)
	return ok
}
