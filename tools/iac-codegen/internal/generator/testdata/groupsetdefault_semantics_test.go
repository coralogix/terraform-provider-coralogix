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

// The contract of this resource does not require the interval of a group in the response. The
// interval has a server default and the groups are a set. A service that omits the default in its
// answer must still give a stable plan: the tests simulate it with the BeforeFlatten hook.

func num(n int64) tftypes.Value { return tftypes.NewValue(tftypes.Number, big.NewFloat(float64(n))) }

func int64p(n int64) *int64 { return &n }

func setSchema(t *testing.T) (*Resource, frameworkresource.SchemaResponse, tftypes.Object) {
	t.Helper()
	r := &Resource{client: &group_set_things_service.GroupSetThingsServiceAPIService{}}
	var schemaResp frameworkresource.SchemaResponse
	r.Schema(context.Background(), frameworkresource.SchemaRequest{}, &schemaResp)
	return r, schemaResp, schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
}

// groupValue is a group with one item and an interval that is null when it is nil.
func groupValue(root tftypes.Object, name string, interval *int64) tftypes.Value {
	group := root.AttributeTypes["groups"].(tftypes.Set).ElementType.(tftypes.Object)
	items := group.AttributeTypes["items"].(tftypes.List)
	item := items.ElementType.(tftypes.Object)
	intervalValue := tftypes.NewValue(tftypes.Number, nil)
	if interval != nil {
		intervalValue = num(*interval)
	}
	return tftypes.NewValue(group, map[string]tftypes.Value{
		"name":     tftypes.NewValue(tftypes.String, name),
		"interval": intervalValue,
		"limit":    num(0),
		"period":   tftypes.NewValue(group.AttributeTypes["period"], nil),
		"items": tftypes.NewValue(items, []tftypes.Value{tftypes.NewValue(item, map[string]tftypes.Value{
			"key":    tftypes.NewValue(tftypes.String, "k"),
			"labels": tftypes.NewValue(item.AttributeTypes["labels"], nil),
		})}),
	})
}

func thingWithGroups(root tftypes.Object, groups ...tftypes.Value) tftypes.Value {
	return tftypes.NewValue(root, map[string]tftypes.Value{
		"id":       tftypes.NewValue(tftypes.String, "set-1"),
		"name":     tftypes.NewValue(tftypes.String, "s"),
		"groups":   tftypes.NewValue(root.AttributeTypes["groups"], groups),
		"document": tftypes.NewValue(tftypes.String, nil),
		"schedule": tftypes.NewValue(root.AttributeTypes["schedule"], nil),
		"window":   tftypes.NewValue(root.AttributeTypes["window"], nil),
		"refresh":  tftypes.NewValue(root.AttributeTypes["refresh"], nil),
	})
}

// intervals returns the interval of each group by name, 0 for a null interval.
func intervals(t *testing.T, state tfsdk.State) map[string]int64 {
	t.Helper()
	var groups types.Set
	if d := state.GetAttribute(context.Background(), path.Root("groups"), &groups); d.HasError() {
		t.Fatal(d)
	}
	out := map[string]int64{}
	for _, element := range groups.Elements() {
		attrs := element.(types.Object).Attributes()
		interval := attrs["interval"].(types.Int64)
		out[attrs["name"].(types.String).ValueString()] = interval.ValueInt64()
		if interval.IsNull() {
			out[attrs["name"].(types.String).ValueString()] = -1
		}
	}
	return out
}

// keptIntervals runs keepPriorEmpty. The prior is the plan after Create or Update, or the state
// before Read, and state is what flatten made from the API.
func keptIntervals(t *testing.T, prior, read tftypes.Value) map[string]int64 {
	t.Helper()
	_, schemaResp, _ := setSchema(t)
	state := tfsdk.State{Schema: schemaResp.Schema, Raw: read}
	if d := keepPriorEmpty(context.Background(), tfsdk.Plan{Schema: schemaResp.Schema, Raw: prior}, &state); d.HasError() {
		t.Fatal(d)
	}
	return intervals(t, state)
}

// A configured or stored default that the API leaves out stays in state, so the set element is the one
// that the plan has. A value that differs from the default is never replaced by a missing one.
func TestOmittedSetDefaultKeepsThePriorDefault(t *testing.T) {
	_, _, root := setSchema(t)
	for _, test := range []struct {
		name        string
		prior, read []tftypes.Value
		want        map[string]int64
	}{
		{"the default is configured and the API omits it",
			[]tftypes.Value{groupValue(root, "a", int64p(60))}, []tftypes.Value{groupValue(root, "a", nil)}, map[string]int64{"a": 60}},
		{"another value is configured and the API omits it",
			[]tftypes.Value{groupValue(root, "a", int64p(90))}, []tftypes.Value{groupValue(root, "a", nil)}, map[string]int64{"a": -1}},
		{"the API returns the default",
			[]tftypes.Value{groupValue(root, "a", int64p(60))}, []tftypes.Value{groupValue(root, "a", int64p(60))}, map[string]int64{"a": 60}},
		{"the API returns another value",
			[]tftypes.Value{groupValue(root, "a", int64p(60))}, []tftypes.Value{groupValue(root, "a", int64p(90))}, map[string]int64{"a": 90}},
		{"there is no prior value, as after an import",
			[]tftypes.Value{groupValue(root, "a", nil)}, []tftypes.Value{groupValue(root, "a", nil)}, map[string]int64{"a": -1}},
		{"two groups, one with the default and one with another value",
			[]tftypes.Value{groupValue(root, "a", int64p(60)), groupValue(root, "b", int64p(90))},
			[]tftypes.Value{groupValue(root, "b", int64p(90)), groupValue(root, "a", nil)}, map[string]int64{"a": 60, "b": 90}},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := keptIntervals(t, thingWithGroups(root, test.prior...), thingWithGroups(root, test.read...))
			if fmt.Sprint(got) != fmt.Sprint(test.want) {
				t.Fatalf("intervals = %v, want %v (-1 is null)", got, test.want)
			}
		})
	}
}

// omittingProvider serves the resource with a service that leaves the default out of every answer.
type omittingProvider struct{}

func (omittingProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "test"
}

func (omittingProvider) Schema(context.Context, provider.SchemaRequest, *provider.SchemaResponse) {}

func (omittingProvider) Configure(context.Context, provider.ConfigureRequest, *provider.ConfigureResponse) {
}

func (omittingProvider) Resources(context.Context) []func() frameworkresource.Resource {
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

func (omittingProvider) DataSources(context.Context) []func() datasource.DataSource { return nil }

func omittingConfig(groups map[string]string) string {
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

func checkInterval(name, interval string) resource.TestCheckFunc {
	want := map[string]string{"name": name}
	if interval != "" {
		want["interval"] = interval
	}
	return resource.TestCheckTypeSetElemNestedAttrs("test_group_set_thing.s", "groups.*", want)
}

// The service omits the interval when it equals the default. Every step ends with an empty plan, which
// the test framework checks, so an apply that returns another element than the planned one, and a
// plan that is not empty after it, fail here.
func TestOmittedSetDefaultWithRealTerraform(t *testing.T) {
	factories := map[string]func() (tfprotov6.ProviderServer, error){"test": providerserver.NewProtocol6WithError(omittingProvider{})}
	const res = "test_group_set_thing.s"
	for _, names := range [][2]string{{"a", "b"}, {"b", "a"}, {"first", "second"}} {
		a, b := names[0], names[1]
		for _, test := range []struct {
			name  string
			steps []resource.TestStep
		}{
			{"the default is configured", []resource.TestStep{{
				Config: omittingConfig(map[string]string{a: ", interval = 60", b: ", interval = 90"}),
				Check:  resource.ComposeTestCheckFunc(checkInterval(a, "60"), checkInterval(b, "90")),
			}}},
			{"the default is left out", []resource.TestStep{{
				Config: omittingConfig(map[string]string{a: "", b: ", interval = 90"}),
				Check:  resource.ComposeTestCheckFunc(checkInterval(b, "90")),
			}}},
			{"the default is configured and then left out", []resource.TestStep{
				{Config: omittingConfig(map[string]string{a: ", interval = 60", b: ", interval = 90"})},
				{
					Config: omittingConfig(map[string]string{a: "", b: ", interval = 90"}),
					Check:  resource.ComposeTestCheckFunc(checkInterval(a, "60"), checkInterval(b, "90")),
				},
			}},
			{"the default is added to a group that left it out", []resource.TestStep{
				{Config: omittingConfig(map[string]string{a: "", b: ", interval = 90"})},
				{
					Config: omittingConfig(map[string]string{a: ", interval = 60", b: ", interval = 90"}),
					Check:  resource.ComposeTestCheckFunc(checkInterval(a, "60"), checkInterval(b, "90")),
				},
			}},
			{"another value changes to the default", []resource.TestStep{
				{Config: omittingConfig(map[string]string{a: ", interval = 120", b: ", interval = 90"})},
				{
					Config: omittingConfig(map[string]string{a: ", interval = 60", b: ", interval = 90"}),
					Check:  resource.ComposeTestCheckFunc(checkInterval(a, "60"), checkInterval(b, "90")),
				},
			}},
			{"the default changes to another value and back", []resource.TestStep{
				{Config: omittingConfig(map[string]string{a: ", interval = 60", b: ""})},
				{Config: omittingConfig(map[string]string{a: ", interval = 120", b: ""})},
				{Config: omittingConfig(map[string]string{a: ", interval = 60", b: ""})},
			}},
			{"a group is added and removed next to one with the default", []resource.TestStep{
				{Config: omittingConfig(map[string]string{a: ", interval = 60"})},
				{Config: omittingConfig(map[string]string{a: ", interval = 60", b: ", interval = 60"})},
				{Config: omittingConfig(map[string]string{b: ", interval = 60"})},
			}},
			{"import", []resource.TestStep{
				{Config: omittingConfig(map[string]string{a: "", b: ", interval = 90"})},
				{ResourceName: res, ImportState: true, ImportStateVerify: true},
			}},
		} {
			t.Run(a+"_"+b+"/"+test.name, func(t *testing.T) {
				resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: factories, Steps: test.steps})
			})
		}
	}
}
