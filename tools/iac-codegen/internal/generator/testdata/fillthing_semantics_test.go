package fillthing

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"example.com/iac-test-sdk/go/openapi/gen/fill_things_service"
)

func rawOf(t *testing.T, m FillThingModel) tftypes.Value {
	t.Helper()
	ctx := context.Background()
	s := Schema()
	plan := tfsdk.Plan{Schema: s, Raw: tftypes.NewValue(s.Type().TerraformType(ctx), nil)}
	if diags := plan.Set(ctx, &m); diags.HasError() {
		t.Fatal(diags)
	}
	return plan.Raw
}

func settings(retention types.Object, tags types.List, modes types.Set) *FillThingSettingsModel {
	return &FillThingSettingsModel{
		Retention: retention,
		Tags:      tags,
		Modes:     modes,
		Rules:     types.ListNull(types.ObjectType{AttrTypes: fillThingRuleAttrTypes()}),
	}
}

func unknownSettings() *FillThingSettingsModel {
	return settings(types.ObjectUnknown(fillThingRetentionAttrTypes()), types.ListUnknown(types.StringType), types.SetUnknown(types.StringType))
}

func nullSettings() *FillThingSettingsModel {
	return settings(types.ObjectNull(fillThingRetentionAttrTypes()), types.ListNull(types.StringType), types.SetNull(types.StringType))
}

// The configuration leaves the retention, the tags, and the modes out, so their plan is unknown
// before Create. The check accepts it and the request does not send them: the server fills them in.
func TestCreateLeavesServerFilledValuesOut(t *testing.T) {
	ctx := context.Background()
	s := Schema()
	plan := FillThingModel{Id: types.StringUnknown(), Name: types.StringValue("n"), Settings: unknownSettings()}
	config := FillThingModel{Id: types.StringNull(), Name: types.StringValue("n"), Settings: nullSettings()}
	diags := validateCreate(ctx, tfsdk.Config{Schema: s, Raw: rawOf(t, config)}, tfsdk.Plan{Schema: s, Raw: rawOf(t, plan)})
	if diags.HasError() {
		t.Fatalf("an omitted server-filled value stops Create: %v", diags)
	}
	body, diags := expandCreate(ctx, &plan)
	if diags.HasError() {
		t.Fatal(diags)
	}
	if got := body.Settings; got.Retention != nil || got.Tags != nil || got.Modes != nil {
		t.Fatalf("the request sends an unknown value: %+v", got)
	}
}

// A configured value that is unknown stops Create: the server does not fill it in.
func TestCreateStopsOnConfiguredUnknown(t *testing.T) {
	ctx := context.Background()
	s := Schema()
	config := FillThingModel{Id: types.StringNull(), Name: types.StringValue("n"), Settings: unknownSettings()}
	diags := validateCreate(ctx, tfsdk.Config{Schema: s, Raw: rawOf(t, config)}, tfsdk.Plan{Schema: s, Raw: rawOf(t, config)})
	if !diags.HasError() {
		t.Fatal("a configured unknown value passes the check")
	}
}

// The state holds the values that Get returns, and the plan keeps them.
func TestFlattenKeepsServerFilledValues(t *testing.T) {
	days := int32(30)
	got, diags := flatten(context.Background(), &fill_things_service.FillThing{
		Id: "1", Name: "n",
		Settings: fill_things_service.FillThingSettings{
			Retention: fill_things_service.FillThingRetention{Days: &days},
			Tags:      []string{"a"},
			Modes:     []string{"m"},
		},
	})
	if diags.HasError() {
		t.Fatal(diags)
	}
	if got.Settings.Retention.IsNull() || len(got.Settings.Tags.Elements()) != 1 || len(got.Settings.Modes.Elements()) != 1 {
		t.Fatalf("the state lost a server-filled value: %+v", got.Settings)
	}
}

func storedSettings(t *testing.T, label string) *FillThingSettingsModel {
	t.Helper()
	ctx := context.Background()
	days := int32(30)
	retention, diags := types.ObjectValueFrom(ctx, fillThingRetentionAttrTypes(), FillThingRetentionModel{Days: types.Int32PointerValue(&days)})
	if diags.HasError() {
		t.Fatal(diags)
	}
	tags, diags := types.ListValueFrom(ctx, types.StringType, []string{"a"})
	if diags.HasError() {
		t.Fatal(diags)
	}
	modes, diags := types.SetValueFrom(ctx, types.StringType, []string{"m"})
	if diags.HasError() {
		t.Fatal(diags)
	}
	out := settings(retention, tags, modes)
	if label != "" {
		out.Plain = &FillThingPlainModel{Label: types.StringValue(label)}
	}
	return out
}

// The configuration sets only the plain label. The plan keeps the values that the state holds for
// the retention, the tags, and the modes, so a change of the label sends them back as they are.
func TestUpdateSendsTheKeptValues(t *testing.T) {
	ctx := context.Background()
	s := Schema()
	state := FillThingModel{Id: types.StringValue("1"), Name: types.StringValue("n"), Settings: storedSettings(t, "")}
	plan := FillThingModel{Id: types.StringValue("1"), Name: types.StringValue("n"), Settings: storedSettings(t, "x")}
	config := FillThingModel{Id: types.StringNull(), Name: types.StringValue("n"), Settings: nullSettings()}
	config.Settings.Plain = &FillThingPlainModel{Label: types.StringValue("x")}
	body, mask, diags := updateRequest(ctx,
		tfsdk.Config{Schema: s, Raw: rawOf(t, config)},
		tfsdk.Plan{Schema: s, Raw: rawOf(t, plan)},
		tfsdk.State{Schema: s, Raw: rawOf(t, state)})
	if diags.HasError() {
		t.Fatal(diags)
	}
	if mask != "settings" {
		t.Fatalf("mask = %q, want settings", mask)
	}
	got := body.Settings
	if got == nil || got.Retention == nil || got.Retention.Days == nil || *got.Retention.Days != 30 || len(got.Tags) != 1 || len(got.Modes) != 1 {
		t.Fatalf("the request does not send the kept values: %+v", got)
	}
}

// The configuration sets the advanced object and leaves its window out, so the plan of the window
// is unknown before Create. The check accepts it and the request leaves the window out.
func TestCreateLeavesServerFilledChildOut(t *testing.T) {
	ctx := context.Background()
	s := Schema()
	windowTypes := fillThingRetentionAttrTypes()
	plan := FillThingModel{Id: types.StringUnknown(), Name: types.StringValue("n"), Settings: unknownSettings()}
	plan.Settings.Advanced = &FillThingAdvancedModel{Window: types.ObjectUnknown(windowTypes)}
	config := FillThingModel{Id: types.StringNull(), Name: types.StringValue("n"), Settings: nullSettings()}
	config.Settings.Advanced = &FillThingAdvancedModel{Window: types.ObjectNull(windowTypes)}
	diags := validateCreate(ctx, tfsdk.Config{Schema: s, Raw: rawOf(t, config)}, tfsdk.Plan{Schema: s, Raw: rawOf(t, plan)})
	if diags.HasError() {
		t.Fatalf("an omitted server-filled child stops Create: %v", diags)
	}
	body, diags := expandCreate(ctx, &plan)
	if diags.HasError() {
		t.Fatal(diags)
	}
	if got := body.Settings.Advanced; got == nil || got.Window != nil {
		t.Fatalf("the request does not leave the window out: %+v", got)
	}
}
