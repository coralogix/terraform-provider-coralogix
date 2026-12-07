package fillthing

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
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

// retentionDays plans the server default modifier of the days of the retention, for a state that
// holds 15 days (the default is 30) and a configuration with the given retention.
func retentionDays(t *testing.T, retention types.Object) types.Int32 {
	t.Helper()
	s := Schema()
	days := int32(15)
	stateRetention, diags := types.ObjectValueFrom(context.Background(), fillThingRetentionAttrTypes(), FillThingRetentionModel{Days: types.Int32PointerValue(&days)})
	if diags.HasError() {
		t.Fatal(diags)
	}
	state := FillThingModel{Id: types.StringValue("1"), Name: types.StringValue("n"), Settings: settings(stateRetention, types.ListNull(types.StringType), types.SetNull(types.StringType))}
	config := FillThingModel{Id: types.StringNull(), Name: types.StringValue("n"), Settings: settings(retention, types.ListNull(types.StringType), types.SetNull(types.StringType))}
	req := planmodifier.Int32Request{
		Path:        path.Root("settings").AtName("retention").AtName("days"),
		Config:      tfsdk.Config{Schema: s, Raw: rawOf(t, config)},
		ConfigValue: types.Int32Null(),
		Plan:        tfsdk.Plan{Schema: s, Raw: rawOf(t, state)},
		PlanValue:   types.Int32Value(15),
		State:       tfsdk.State{Schema: s, Raw: rawOf(t, state)},
		StateValue:  types.Int32Value(15),
	}
	resp := &planmodifier.Int32Response{PlanValue: req.PlanValue}
	serverDefaultModifier{value: types.Int32Value(30)}.PlanModifyInt32(context.Background(), req, resp)
	return resp.PlanValue
}

// The configuration leaves the retention out, so the plan has its days from the state, and a null
// configuration of the days is no removal: the plan keeps the stored value in place of an unknown
// one that would reset it to the default.
func TestServerDefaultKeepsStateUnderAnUnconfiguredFilledObject(t *testing.T) {
	got := retentionDays(t, types.ObjectNull(fillThingRetentionAttrTypes()))
	if got.IsUnknown() || got.ValueInt32() != 15 {
		t.Fatalf("the days of an unconfigured retention plan %v, want the stored 15", got)
	}
}

// The configuration sets the retention and leaves the days out: that is a removal, so the plan is
// unknown and the update resets the days to the default.
func TestServerDefaultResetsARemovedValueInAConfiguredObject(t *testing.T) {
	retention, diags := types.ObjectValueFrom(context.Background(), fillThingRetentionAttrTypes(), FillThingRetentionModel{Days: types.Int32Null()})
	if diags.HasError() {
		t.Fatal(diags)
	}
	if got := retentionDays(t, retention); !got.IsUnknown() {
		t.Fatalf("the days that the configuration removes plan %v, want unknown", got)
	}
}

func modifyPlan(t *testing.T, config, plan, state FillThingModel) tftypesValue {
	t.Helper()
	s := Schema()
	req := resource.ModifyPlanRequest{
		Config: tfsdk.Config{Schema: s, Raw: rawOf(t, config)},
		Plan:   tfsdk.Plan{Schema: s, Raw: rawOf(t, plan)},
		State:  tfsdk.State{Schema: s, Raw: rawOf(t, state)},
	}
	resp := &resource.ModifyPlanResponse{Plan: req.Plan}
	(&Resource{}).ModifyPlan(context.Background(), req, resp)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	return tftypesValue{planned: resp.Plan.Raw, state: req.State.Raw}
}

type tftypesValue struct{ planned, state tftypes.Value }

// Terraform proposes null for a server-filled object that the configuration leaves out and whose
// attributes the configuration can set, so the framework plans every unset computed value unknown,
// also when nothing changes. The plan keeps the state for them, so the next plan is empty.
func TestModifyPlanKeepsStateWhenNothingChanges(t *testing.T) {
	state := FillThingModel{Id: types.StringValue("1"), Name: types.StringValue("n"), Settings: storedSettings(t, "")}
	plan := state
	plan.Id = types.StringUnknown()
	config := FillThingModel{Id: types.StringNull(), Name: types.StringValue("n"), Settings: nullSettings()}
	got := modifyPlan(t, config, plan, state)
	if !got.planned.Equal(got.state) {
		t.Fatalf("an update that changes nothing plans %v, want the state", got.planned)
	}
}

// A configured change keeps the unknown computed values: the server sets them on the update.
func TestModifyPlanKeepsUnknownsOfARealChange(t *testing.T) {
	state := FillThingModel{Id: types.StringValue("1"), Name: types.StringValue("n"), Settings: storedSettings(t, "")}
	plan := state
	plan.Id = types.StringUnknown()
	plan.Name = types.StringValue("changed")
	config := FillThingModel{Id: types.StringNull(), Name: types.StringValue("changed"), Settings: nullSettings()}
	got := modifyPlan(t, config, plan, state)
	if got.planned.Equal(got.state) {
		t.Fatal("a configured change plans no change")
	}
}
