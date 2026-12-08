package groupsetthing

import (
	"context"
	"fmt"
	"math/big"
	"sort"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	frameworkresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"example.com/iac-test-sdk/go/openapi/gen/group_set_things_service"
)

// The interval of a group has a server default of 60, and the groups are a set. The service leaves
// the default out of its answer (the BeforeFlatten hook), so a read must write it.

func readDefaultNum(n int64) tftypes.Value {
	return tftypes.NewValue(tftypes.Number, big.NewFloat(float64(n)))
}

// readDefaultGroup is a group with one item and an interval that is null when it is negative.
func readDefaultGroup(root tftypes.Object, name string, interval int64) tftypes.Value {
	group := root.AttributeTypes["groups"].(tftypes.Set).ElementType.(tftypes.Object)
	items := group.AttributeTypes["items"].(tftypes.List)
	item := items.ElementType.(tftypes.Object)
	intervalValue := tftypes.NewValue(tftypes.Number, nil)
	if interval >= 0 {
		intervalValue = readDefaultNum(interval)
	}
	return tftypes.NewValue(group, map[string]tftypes.Value{
		"name":     tftypes.NewValue(tftypes.String, name),
		"interval": intervalValue,
		"limit":    readDefaultNum(0),
		"period":   tftypes.NewValue(group.AttributeTypes["period"], nil),
		"items": tftypes.NewValue(items, []tftypes.Value{tftypes.NewValue(item, map[string]tftypes.Value{
			"key":    tftypes.NewValue(tftypes.String, "k"),
			"labels": tftypes.NewValue(item.AttributeTypes["labels"], nil),
		})}),
	})
}

// A state that an earlier provider wrote holds null for an interval that the service left out. A
// refresh writes the default, and pairs the group with its prior element.
func TestRefreshReplacesAStoredNullSetItemDefault(t *testing.T) {
	ctx := context.Background()
	r := &Resource{client: &group_set_things_service.GroupSetThingsServiceAPIService{}}
	var schemaResp frameworkresource.SchemaResponse
	r.Schema(ctx, frameworkresource.SchemaRequest{}, &schemaResp)
	root := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	prior := tftypes.NewValue(root, map[string]tftypes.Value{
		"id":       tftypes.NewValue(tftypes.String, "set-1"),
		"name":     tftypes.NewValue(tftypes.String, "s"),
		"groups":   tftypes.NewValue(root.AttributeTypes["groups"], []tftypes.Value{readDefaultGroup(root, "a", -1), readDefaultGroup(root, "b", 90)}),
		"document": tftypes.NewValue(tftypes.String, nil),
		"schedule": tftypes.NewValue(root.AttributeTypes["schedule"], nil),
		"window":   tftypes.NewValue(root.AttributeTypes["window"], nil),
		"refresh":  tftypes.NewValue(root.AttributeTypes["refresh"], nil),
	})
	limit, seen, ninety := "0", "0", int64(90)
	response := &group_set_things_service.GroupSetThing{Id: "set-1", Name: "s", Off: map[string]interface{}{}, Groups: map[string]group_set_things_service.OutGroupThing{
		"server:a": {Name: "a", Limit: &limit, LastSeenAt: &seen, Items: []group_set_things_service.OutItemThing{{Key: "k", Labels: map[string]string{}}}},
		"server:b": {Name: "b", Interval: &ninety, Limit: &limit, LastSeenAt: &seen, Items: []group_set_things_service.OutItemThing{{Key: "k", Labels: map[string]string{}}}},
	}}
	state := tfsdk.State{Schema: schemaResp.Schema, Raw: tftypes.NewValue(root, nil)}
	if diags := r.setState(ctx, response, tfsdk.State{Schema: schemaResp.Schema, Raw: prior}, &state); diags.HasError() {
		t.Fatal(diags)
	}
	var groups types.Set
	if diags := state.GetAttribute(ctx, path.Root("groups"), &groups); diags.HasError() {
		t.Fatal(diags)
	}
	got := map[string]string{}
	for _, element := range groups.Elements() {
		attrs := element.(types.Object).Attributes()
		got[attrs["name"].(types.String).ValueString()] = attrs["interval"].String()
	}
	if got["a"] != "60" || got["b"] != "90" || len(got) != 2 {
		t.Errorf("intervals = %v, want a: 60, b: 90", got)
	}
}

type readDefaultProvider struct{}

func (readDefaultProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "test"
}

func (readDefaultProvider) Schema(context.Context, provider.SchemaRequest, *provider.SchemaResponse) {
}

func (readDefaultProvider) Configure(context.Context, provider.ConfigureRequest, *provider.ConfigureResponse) {
}

func (readDefaultProvider) Resources(context.Context) []func() frameworkresource.Resource {
	hooks := Hooks{BeforeFlatten: func(_ context.Context, v *group_set_things_service.GroupSetThing) diag.Diagnostics {
		groups := map[string]group_set_things_service.OutGroupThing{}
		for key, group := range v.Groups {
			if group.Interval != nil && *group.Interval == 60 {
				group.Interval = nil
			}
			groups[key] = group
		}
		v.Groups = groups
		return nil
	}}
	return []func() frameworkresource.Resource{func() frameworkresource.Resource {
		return NewResourceWithClient(&group_set_things_service.GroupSetThingsServiceAPIService{}, hooks)
	}}
}

func (readDefaultProvider) DataSources(context.Context) []func() datasource.DataSource { return nil }

func readDefaultConfig(groups map[string]string) string {
	names := make([]string, 0, len(groups))
	for name := range groups {
		names = append(names, name)
	}
	sort.Strings(names)
	var b strings.Builder
	b.WriteString("resource \"test_group_set_thing\" \"s\" {\n  groups = [\n")
	for _, name := range names {
		fmt.Fprintf(&b, "    { name = %q, items = [{ key = \"k\" }]%s },\n", name, groups[name])
	}
	b.WriteString("  ]\n}\n")
	return b.String()
}

func readDefaultInterval(name, interval string) resource.TestCheckFunc {
	return resource.TestCheckTypeSetElemNestedAttrs("test_group_set_thing.s", "groups.*", map[string]string{"name": name, "interval": interval})
}

// The state holds the default that the service leaves out, and each step ends with an empty plan,
// which the test framework checks. Removing another value resets it to the default.
func TestOmittedSetItemDefaultIsInState(t *testing.T) {
	factories := map[string]func() (tfprotov6.ProviderServer, error){"test": providerserver.NewProtocol6WithError(readDefaultProvider{})}
	for _, test := range []struct {
		name  string
		steps []resource.TestStep
	}{
		{"the default is left out", []resource.TestStep{{
			Config: readDefaultConfig(map[string]string{"a": "", "b": ", interval = 90"}),
			Check:  resource.ComposeTestCheckFunc(readDefaultInterval("a", "60"), readDefaultInterval("b", "90")),
		}}},
		{"another value is removed", []resource.TestStep{
			{Config: readDefaultConfig(map[string]string{"a": ", interval = 120", "b": ", interval = 90"})},
			{
				Config: readDefaultConfig(map[string]string{"a": "", "b": ", interval = 90"}),
				Check:  resource.ComposeTestCheckFunc(readDefaultInterval("a", "60"), readDefaultInterval("b", "90")),
			},
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: factories, Steps: test.steps})
		})
	}
}
