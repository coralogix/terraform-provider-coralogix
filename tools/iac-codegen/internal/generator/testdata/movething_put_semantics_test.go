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

// replaced runs the generated updateRequest for a change from state to plan, and reports whether it
// sends a request. The request carries the id in the body.
func replaced(t *testing.T, state, plan MoveThingModel) bool {
	t.Helper()
	s := Schema()
	body, diags := updateRequest(context.Background(),
		tfsdk.Config{Schema: s, Raw: rawOf(t, plan)},
		tfsdk.Plan{Schema: s, Raw: rawOf(t, plan)},
		tfsdk.State{Schema: s, Raw: rawOf(t, state)})
	if diags.HasError() {
		t.Fatal(diags)
	}
	if body != nil && body.Id != "1" {
		t.Fatalf("body id = %q, want 1", body.Id)
	}
	return body != nil
}

// A new version of a secret makes an Update (inUpdate), at the top level and inside an object.
func TestVersionOfSecretMakesAnUpdate(t *testing.T) {
	plan := baseThing(t)
	plan.SecretSettingsVersions = versions(t, 2)
	if !replaced(t, baseThing(t), plan) {
		t.Error("a new top-level version sends no request")
	}
	plan = baseThing(t)
	plan.Config = &MoveThingConfigModel{Fields: list(t, "f"), Mode: types.StringValue("m"), SecretFieldsVersions: versions(t, 2)}
	if !replaced(t, baseThing(t), plan) {
		t.Error("a new nested version sends no request")
	}
	if replaced(t, baseThing(t), baseThing(t)) {
		t.Error("no change sends a request")
	}
}
