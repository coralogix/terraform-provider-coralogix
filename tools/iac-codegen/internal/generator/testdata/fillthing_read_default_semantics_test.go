package fillthing

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"example.com/iac-test-sdk/go/openapi/gen/fill_things_service"
)

// The retention days have a declared server default of 30. The API leaves the days out of a
// response, so a read must write the default, as the server stores it.

func readDefaultRaw(t *testing.T, m FillThingModel) tftypes.Value {
	t.Helper()
	ctx := context.Background()
	s := Schema()
	plan := tfsdk.Plan{Schema: s, Raw: tftypes.NewValue(s.Type().TerraformType(ctx), nil)}
	if diags := plan.Set(ctx, &m); diags.HasError() {
		t.Fatal(diags)
	}
	return plan.Raw
}

func readDefaultRetention(t *testing.T, days types.Int32) types.Object {
	t.Helper()
	v, diags := types.ObjectValueFrom(context.Background(), fillThingRetentionAttrTypes(), FillThingRetentionModel{Days: days})
	if diags.HasError() {
		t.Fatal(diags)
	}
	return v
}

// readDefaultModel is a resource whose settings hold a retention with days, and two rules: "with"
// holds a retention with days, and "without" holds no retention.
func readDefaultModel(t *testing.T, days types.Int32) FillThingModel {
	t.Helper()
	rules, diags := types.ListValueFrom(context.Background(), types.ObjectType{AttrTypes: fillThingRuleAttrTypes()}, []FillThingRuleModel{
		{Name: types.StringValue("with"), Retention: &FillThingRetentionModel{Days: days}},
		{Name: types.StringValue("without")},
	})
	if diags.HasError() {
		t.Fatal(diags)
	}
	return FillThingModel{Id: types.StringValue("1"), Name: types.StringValue("n"), Settings: &FillThingSettingsModel{
		Retention: readDefaultRetention(t, days),
		Tags:      types.ListNull(types.StringType),
		Modes:     types.SetNull(types.StringType),
		Rules:     rules,
	}}
}

// readDefaultResponse leaves out every days value, and the retention of the rule "without".
func readDefaultResponse() *fill_things_service.FillThing {
	return &fill_things_service.FillThing{Id: "1", Name: "n", Settings: fill_things_service.FillThingSettings{
		Rules: []fill_things_service.FillThingRule{
			{Name: "with", Retention: &fill_things_service.FillThingRetention{}},
			{Name: "without"},
		},
	}}
}

// readDefaultDays returns the days of the settings and of each rule by name. -1 is a null days
// value, and -2 a null retention.
func readDefaultDays(t *testing.T, m FillThingModel) map[string]int32 {
	t.Helper()
	ctx := context.Background()
	daysOf := func(v types.Int32) int32 {
		if v.IsNull() {
			return -1
		}
		return v.ValueInt32()
	}
	var retention FillThingRetentionModel
	if diags := m.Settings.Retention.As(ctx, &retention, basetypes.ObjectAsOptions{}); diags.HasError() {
		t.Fatal(diags)
	}
	out := map[string]int32{"settings": daysOf(retention.Days)}
	var rules []FillThingRuleModel
	if diags := m.Settings.Rules.ElementsAs(ctx, &rules, false); diags.HasError() {
		t.Fatal(diags)
	}
	for _, rule := range rules {
		out[rule.Name.ValueString()] = -2
		if rule.Retention != nil {
			out[rule.Name.ValueString()] = daysOf(rule.Retention.Days)
		}
	}
	return out
}

func readDefaultSetState(t *testing.T, prior FillThingModel) map[string]int32 {
	t.Helper()
	ctx := context.Background()
	s := Schema()
	state := tfsdk.State{Schema: s, Raw: tftypes.NewValue(s.Type().TerraformType(ctx), nil)}
	if diags := (&Resource{}).setState(ctx, readDefaultResponse(), tfsdk.State{Schema: s, Raw: readDefaultRaw(t, prior)}, &state); diags.HasError() {
		t.Fatal(diags)
	}
	var m FillThingModel
	if diags := state.Get(ctx, &m); diags.HasError() {
		t.Fatal(diags)
	}
	return readDefaultDays(t, m)
}

func checkReadDefaultDays(t *testing.T, got, want map[string]int32) {
	t.Helper()
	for name, days := range want {
		if got[name] != days {
			t.Errorf("%s: days = %d, want %d (all: %v)", name, got[name], days, got)
		}
	}
}

// A read writes the default of a value that the response leaves out. An object that the response
// leaves out stays null: the read does not make it to hold the default.
func TestReadFillsAnOmittedServerDefault(t *testing.T) {
	m, diags := flatten(context.Background(), readDefaultResponse())
	if diags.HasError() {
		t.Fatal(diags)
	}
	checkReadDefaultDays(t, readDefaultDays(t, *m), map[string]int32{"settings": 30, "with": 30, "without": -2})
	if m.Settings.Advanced != nil || m.Settings.Plain != nil {
		t.Errorf("a read made an object that the response leaves out: %+v", m.Settings)
	}
}

// A state that an earlier provider wrote holds null for the days. A refresh writes the default, and
// the object around it does not keep its prior null.
func TestRefreshReplacesAStoredNullWithTheDefault(t *testing.T) {
	got := readDefaultSetState(t, readDefaultModel(t, types.Int32Null()))
	checkReadDefaultDays(t, got, map[string]int32{"settings": 30, "with": 30, "without": -2})
}

// The configuration removes a value that is not the default. The plan is unknown, the update leaves
// the value out, and the read writes the default that the server stores.
func TestRemovedValueReadsAsTheDefault(t *testing.T) {
	unknown, preserve := serverDefaultPlan(types.Int32Null(), types.Int32Value(45), types.Int32Value(30))
	if !unknown || preserve {
		t.Fatalf("serverDefaultPlan = (%t, %t), want an unknown plan for a removed value", unknown, preserve)
	}
	got := readDefaultSetState(t, readDefaultModel(t, types.Int32Unknown()))
	checkReadDefaultDays(t, got, map[string]int32{"settings": 30, "with": 30, "without": -2})
}

// A state that holds the default plans no change for a configuration that leaves the value out.
func TestStoredDefaultPlansNoChange(t *testing.T) {
	unknown, preserve := serverDefaultPlan(types.Int32Null(), types.Int32Value(30), types.Int32Value(30))
	if unknown || !preserve {
		t.Fatalf("serverDefaultPlan = (%t, %t), want the state kept", unknown, preserve)
	}
}

// The data source writes the flatten of the response to its state, so it reads the default too.
func TestDataSourceReadsTheServerDefault(t *testing.T) {
	ctx := context.Background()
	var schemaResp datasource.SchemaResponse
	(&DataSource{}).Schema(ctx, datasource.SchemaRequest{}, &schemaResp)
	m, diags := flatten(ctx, readDefaultResponse())
	if diags.HasError() {
		t.Fatal(diags)
	}
	state := tfsdk.State{Schema: schemaResp.Schema, Raw: tftypes.NewValue(schemaResp.Schema.Type().TerraformType(ctx), nil)}
	if diags := state.Set(ctx, m); diags.HasError() {
		t.Fatal(diags)
	}
	var retention types.Object
	if diags := state.GetAttribute(ctx, path.Root("settings").AtName("retention"), &retention); diags.HasError() {
		t.Fatal(diags)
	}
	if days := retention.Attributes()["days"]; !days.Equal(attr.Value(types.Int32Value(30))) {
		t.Errorf("the data source reads days %v, want 30", days)
	}
}

// The settings hold only the retention, with null days, as an earlier provider wrote them. Every
// attribute of the settings is then empty or the default, and the refresh still writes the default.
func TestRefreshReplacesAStoredNullUnderAnEmptyAncestor(t *testing.T) {
	ctx := context.Background()
	s := Schema()
	prior := FillThingModel{Id: types.StringValue("1"), Name: types.StringValue("n"), Settings: &FillThingSettingsModel{
		Retention: readDefaultRetention(t, types.Int32Null()),
		Tags:      types.ListNull(types.StringType),
		Modes:     types.SetNull(types.StringType),
		Rules:     types.ListNull(types.ObjectType{AttrTypes: fillThingRuleAttrTypes()}),
	}}
	state := tfsdk.State{Schema: s, Raw: tftypes.NewValue(s.Type().TerraformType(ctx), nil)}
	response := &fill_things_service.FillThing{Id: "1", Name: "n"}
	if diags := (&Resource{}).setState(ctx, response, tfsdk.State{Schema: s, Raw: readDefaultRaw(t, prior)}, &state); diags.HasError() {
		t.Fatal(diags)
	}
	var retention types.Object
	if diags := state.GetAttribute(ctx, path.Root("settings").AtName("retention"), &retention); diags.HasError() {
		t.Fatal(diags)
	}
	if days := retention.Attributes()["days"]; !days.Equal(attr.Value(types.Int32Value(30))) {
		t.Errorf("days = %v after a refresh, want 30", days)
	}
}
