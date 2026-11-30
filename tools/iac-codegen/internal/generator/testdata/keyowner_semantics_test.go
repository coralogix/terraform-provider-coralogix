package keything

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	frameworkresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

type testProvider struct{}

func (testProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "test"
}
func (testProvider) Schema(context.Context, provider.SchemaRequest, *provider.SchemaResponse) {}
func (testProvider) Configure(context.Context, provider.ConfigureRequest, *provider.ConfigureResponse) {
}
func (testProvider) Resources(context.Context) []func() frameworkresource.Resource {
	return []func() frameworkresource.Resource{func() frameworkresource.Resource { return NewResource(Hooks{}) }}
}
func (testProvider) DataSources(context.Context) []func() datasource.DataSource { return nil }

// ownerFields are the values of the owner of a key. A nil pointer is null.
type ownerFields struct{ team, service, label *string }

// ownerPlan runs the plan of a key whose name changes from "k" to "k2", through the protocol as
// Terraform does. prior holds the owner of the state, config the owner that the user writes. Terraform
// proposes the configured owner, with the prior value of a computed attribute that the configuration
// leaves null.
func ownerPlan(t *testing.T, prior, config ownerFields) (planned tftypes.Value, replace []*tftypes.AttributePath) {
	t.Helper()
	ctx := context.Background()
	server, err := providerserver.NewProtocol6WithError(testProvider{})()
	if err != nil {
		t.Fatal(err)
	}
	schemaResp, err := server.GetProviderSchema(ctx, &tfprotov6.GetProviderSchemaRequest{})
	if err != nil {
		t.Fatal(err)
	}
	root := schemaResp.ResourceSchemas["test_key_thing"].ValueType().(tftypes.Object)
	ownerType := root.AttributeTypes["owner"].(tftypes.Object)
	text := func(v *string) tftypes.Value {
		if v == nil {
			return tftypes.NewValue(tftypes.String, nil)
		}
		return tftypes.NewValue(tftypes.String, *v)
	}
	owner := func(f ownerFields) tftypes.Value {
		return tftypes.NewValue(ownerType, map[string]tftypes.Value{
			"organisation_id": text(nil), "user_id": text(nil), "team_id": text(f.team), "service_id": text(f.service), "label": text(f.label),
		})
	}
	set := func(values ...string) tftypes.Value {
		items := make([]tftypes.Value, len(values))
		for i, v := range values {
			items[i] = tftypes.NewValue(tftypes.String, v)
		}
		return tftypes.NewValue(tftypes.Set{ElementType: tftypes.String}, items)
	}
	key := func(name string, ownerValue tftypes.Value, computed bool) tftypes.Value {
		values := map[string]tftypes.Value{}
		for attrName, attrType := range root.AttributeTypes {
			values[attrName] = tftypes.NewValue(attrType, nil)
		}
		values["name"], values["owner"], values["enabled"] = tftypes.NewValue(tftypes.String, name), ownerValue, tftypes.NewValue(tftypes.Bool, true)
		values["presets"], values["permissions"] = set("APM"), set("livetail:Read")
		if computed {
			values["id"], values["hashed"], values["value"] = tftypes.NewValue(tftypes.String, "key-1"), tftypes.NewValue(tftypes.Bool, false), tftypes.NewValue(tftypes.String, "")
		}
		return tftypes.NewValue(root, values)
	}
	// The proposed owner takes the prior label when the configuration leaves it null.
	proposedOwner := config
	if config.label == nil {
		proposedOwner.label = prior.label
	}
	encode := func(v tftypes.Value) *tfprotov6.DynamicValue {
		dv, err := tfprotov6.NewDynamicValue(root, v)
		if err != nil {
			t.Fatal(err)
		}
		return &dv
	}
	resp, err := server.PlanResourceChange(ctx, &tfprotov6.PlanResourceChangeRequest{
		TypeName:         "test_key_thing",
		PriorState:       encode(key("k", owner(prior), true)),
		Config:           encode(key("k2", owner(config), false)),
		ProposedNewState: encode(key("k2", owner(proposedOwner), true)),
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range resp.Diagnostics {
		if d.Severity == tfprotov6.DiagnosticSeverityError {
			t.Fatalf("plan: %s: %s", d.Summary, d.Detail)
		}
	}
	planned, err = resp.PlannedState.Unmarshal(root)
	if err != nil {
		t.Fatal(err)
	}
	return planned, resp.RequiresReplace
}

func ptr(s string) *string { return &s }

func plannedLabel(t *testing.T, planned tftypes.Value) tftypes.Value {
	t.Helper()
	owner, err := planned.ApplyTerraform5AttributePathStep(tftypes.AttributeName("owner"))
	if err != nil {
		t.Fatal(err)
	}
	label, err := owner.(tftypes.Value).ApplyTerraform5AttributePathStep(tftypes.AttributeName("label"))
	if err != nil {
		t.Fatal(err)
	}
	return label.(tftypes.Value)
}

// A change of the name does not replace the resource, whether the state holds the new field or not.
// The state of a key that was created before the field existed holds null: the plan makes the field
// unknown, and the replace check reads that unknown value as null.
func TestOwnerNewFieldReplacesNothingWhenAnotherAttributeChanges(t *testing.T) {
	steady := ownerFields{team: ptr("42"), label: ptr("")}
	tests := map[string]struct {
		prior   ownerFields
		wantKey string // "known" or "unknown": the plan of the label
	}{
		"the state holds the server default":  {prior: steady, wantKey: "known"},
		"the state has no value of the field": {prior: ownerFields{team: ptr("42")}, wantKey: "unknown"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			planned, replace := ownerPlan(t, tt.prior, ownerFields{team: ptr("42")})
			if len(replace) != 0 {
				t.Fatalf("the plan replaces the resource: %v", replace)
			}
			label := plannedLabel(t, planned)
			if got := map[bool]string{true: "known", false: "unknown"}[label.IsKnown()]; got != tt.wantKey {
				t.Errorf("planned label = %v, want it %s", label, tt.wantKey)
			}
			if tt.wantKey == "known" {
				var s string
				if err := label.As(&s); err != nil || s != "" {
					t.Errorf("planned label = %v, want the prior empty text: the second plan is stable", label)
				}
			}
		})
	}
}

// A change that the user makes to the owner still replaces the resource: another id, the new arm,
// the new field, and the removal of a value that was set.
func TestOwnerChangesByTheUserStillReplace(t *testing.T) {
	steady := ownerFields{team: ptr("42"), label: ptr("")}
	tests := map[string]struct {
		prior, config ownerFields
	}{
		"another team id":          {steady, ownerFields{team: ptr("43")}},
		"the new arm":              {steady, ownerFields{service: ptr("s1")}},
		"the new field is set":     {steady, ownerFields{team: ptr("42"), label: ptr("x")}},
		"the new field is removed": {ownerFields{team: ptr("42"), label: ptr("x")}, ownerFields{team: ptr("42")}},
		"the new field changes":    {ownerFields{team: ptr("42"), label: ptr("x")}, ownerFields{team: ptr("42"), label: ptr("y")}},
		"the new arm id changes":   {ownerFields{service: ptr("s1"), label: ptr("")}, ownerFields{service: ptr("s2")}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if _, replace := ownerPlan(t, tt.prior, tt.config); len(replace) == 0 {
				t.Fatal("the plan does not replace the resource")
			}
		})
	}
}

// The new arm, unchanged, replaces nothing.
func TestOwnerNewArmReplacesNothingWhenAnotherAttributeChanges(t *testing.T) {
	planned, replace := ownerPlan(t, ownerFields{service: ptr("s1"), label: ptr("")}, ownerFields{service: ptr("s1")})
	if len(replace) != 0 {
		t.Fatalf("the plan replaces the resource: %v", replace)
	}
	if label := plannedLabel(t, planned); !label.IsKnown() {
		t.Errorf("planned label = %v, want the prior value", label)
	}
}
