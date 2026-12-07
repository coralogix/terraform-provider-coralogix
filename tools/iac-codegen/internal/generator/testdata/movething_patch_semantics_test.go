package movething

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func rawOf(t *testing.T, m MoveThingModel) tftypes.Value {
	t.Helper()
	ctx := context.Background()
	s := Schema()
	plan := tfsdk.Plan{Schema: s, Raw: tftypes.NewValue(s.Type().TerraformType(ctx), nil)}
	if diags := plan.Set(ctx, &m); diags.HasError() {
		t.Fatal(diags)
	}
	return plan.Raw
}

func versions(t *testing.T, v int64) types.Map {
	t.Helper()
	m, diags := types.MapValue(types.Int64Type, map[string]attr.Value{"token": types.Int64Value(v)})
	if diags.HasError() {
		t.Fatal(diags)
	}
	return m
}

func list(t *testing.T, values ...string) types.List {
	t.Helper()
	var elems []attr.Value
	for _, v := range values {
		elems = append(elems, types.StringValue(v))
	}
	l, diags := types.ListValue(types.StringType, elems)
	if diags.HasError() {
		t.Fatal(diags)
	}
	return l
}

func baseThing(t *testing.T) MoveThingModel {
	return MoveThingModel{
		Id:                     types.StringValue("1"),
		Name:                   types.StringValue("n"),
		Settings:               list(t, "a"),
		Config:                 &MoveThingConfigModel{Fields: list(t, "f"), Mode: types.StringValue("m"), SecretFieldsVersions: versions(t, 1)},
		SecretSettingsVersions: versions(t, 1),
	}
}

// mask runs the generated updateRequest for a change from state to plan, and returns the mask.
func mask(t *testing.T, state, plan MoveThingModel) string {
	t.Helper()
	s := Schema()
	body, mask, diags := updateRequest(context.Background(),
		tfsdk.Config{Schema: s, Raw: rawOf(t, plan)},
		tfsdk.Plan{Schema: s, Raw: rawOf(t, plan)},
		tfsdk.State{Schema: s, Raw: rawOf(t, state)})
	if diags.HasError() {
		t.Fatal(diags)
	}
	if mask != "" && body == nil {
		t.Fatalf("mask %q has no body", mask)
	}
	return mask
}

// A new version of a secret setting names the field that the hook adds the secret to.
func TestVersionOfSecretNamesItsField(t *testing.T) {
	plan := baseThing(t)
	plan.SecretSettingsVersions = versions(t, 2)
	if got := mask(t, baseThing(t), plan); got != "settings" {
		t.Errorf("mask = %q, want settings", got)
	}
}

// A change of the field and of the version names the field once.
func TestSharedMaskPathIsNamedOnce(t *testing.T) {
	plan := baseThing(t)
	plan.Settings = list(t, "b")
	plan.SecretSettingsVersions = versions(t, 2)
	if got := mask(t, baseThing(t), plan); got != "settings" {
		t.Errorf("mask = %q, want settings", got)
	}
}

// An object that holds a Terraform-only attribute is compared as a whole: a new version inside it
// names the object, and so does a change of another field of it.
func TestObjectWithExtraIsComparedWhole(t *testing.T) {
	plan := baseThing(t)
	plan.Config = &MoveThingConfigModel{Fields: list(t, "f"), Mode: types.StringValue("m"), SecretFieldsVersions: versions(t, 2)}
	if got := mask(t, baseThing(t), plan); got != "config" {
		t.Errorf("version change: mask = %q, want config", got)
	}
	plan.Config = &MoveThingConfigModel{Fields: list(t, "f"), Mode: types.StringValue("x"), SecretFieldsVersions: versions(t, 1)}
	if got := mask(t, baseThing(t), plan); got != "config" {
		t.Errorf("mode change: mask = %q, want config", got)
	}
}

// A change of only the name names only the name.
func TestNameAloneNamesName(t *testing.T) {
	plan := baseThing(t)
	plan.Name = types.StringValue("m")
	if got := mask(t, baseThing(t), plan); got != "name" {
		t.Errorf("mask = %q, want name", got)
	}
}

// uniquePaths keeps the order, drops a repeated path, and drops a path below another one.
func TestUniquePaths(t *testing.T) {
	got := uniquePaths([]string{"name", "config.mode", "settings", "config", "settings"})
	want := []string{"name", "settings", "config"}
	if len(got) != len(want) {
		t.Fatalf("uniquePaths = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("uniquePaths = %v, want %v", got, want)
		}
	}
}
