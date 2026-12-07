package validatething

import (
	"context"
	"strings"
	"testing"

	frameworkresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"example.com/iac-test-sdk/go/openapi/gen/validate_things_service"
)

// thing holds the attribute values of one Terraform value. A missing attribute is null.
type thing map[string]tftypes.Value

func str(s string) tftypes.Value { return tftypes.NewValue(tftypes.String, s) }

var unknown = tftypes.NewValue(tftypes.String, tftypes.UnknownValue)

type fixture struct {
	r      *Resource
	schema frameworkresource.SchemaResponse
	root   tftypes.Type
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	validate_things_service.Calls, validate_things_service.Rejected = nil, nil
	f := fixture{r: &Resource{client: &validate_things_service.ValidateThingsServiceAPIService{}}}
	f.r.Schema(context.Background(), frameworkresource.SchemaRequest{}, &f.schema)
	f.root = f.schema.Schema.Type().TerraformType(context.Background())
	return f
}

// value is the Terraform value of v. nil is a null object: no resource.
func (f fixture) value(v thing) tftypes.Value {
	if v == nil {
		return tftypes.NewValue(f.root, nil)
	}
	values := map[string]tftypes.Value{}
	for attr, attrType := range f.root.(tftypes.Object).AttributeTypes {
		values[attr] = tftypes.NewValue(attrType, nil)
	}
	for attr, value := range v {
		values[attr] = value
	}
	return tftypes.NewValue(f.root, values)
}

func (f fixture) plan(t *testing.T, config, state, plan thing) *frameworkresource.ModifyPlanResponse {
	t.Helper()
	req := frameworkresource.ModifyPlanRequest{
		Config: tfsdk.Config{Schema: f.schema.Schema, Raw: f.value(config)},
		State:  tfsdk.State{Schema: f.schema.Schema, Raw: f.value(state)},
		Plan:   tfsdk.Plan{Schema: f.schema.Schema, Raw: f.value(plan)},
	}
	resp := &frameworkresource.ModifyPlanResponse{Plan: req.Plan}
	f.r.ModifyPlan(context.Background(), req, resp)
	return resp
}

// A create with known values sends one validate-only Create request with the planned body. It
// writes nothing and leaves the plan as it is.
func TestCreatePlanSendsAValidateOnlyCreate(t *testing.T) {
	f := newFixture(t)
	planned := thing{"id": unknown, "name": str("a")}
	resp := f.plan(t, thing{"name": str("a")}, nil, planned)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	calls := validate_things_service.Calls
	if len(calls) != 1 || calls[0].Op != "create" || !calls[0].ValidateOnly {
		t.Fatalf("calls = %+v, want one validate-only create", calls)
	}
	if calls[0].Create == nil || calls[0].Create.Name != "a" {
		t.Fatalf("the create body is %+v, want the planned name", calls[0].Create)
	}
	if !resp.Plan.Raw.Equal(f.value(planned)) {
		t.Fatal("the plan changed")
	}
}

// An update sends one validate-only Update request with the mask of the changed fields. It leaves
// the plan as it is.
func TestUpdatePlanSendsAValidateOnlyUpdate(t *testing.T) {
	f := newFixture(t)
	state := thing{"id": str("thing-1"), "name": str("a")}
	planned := thing{"id": str("thing-1"), "name": str("a"), "description": str("note")}
	resp := f.plan(t, thing{"name": str("a"), "description": str("note")}, state, planned)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	if !resp.Plan.Raw.Equal(f.value(planned)) {
		t.Fatal("the plan changed")
	}
	calls := validate_things_service.Calls
	if len(calls) != 1 || calls[0].Op != "update" || !calls[0].ValidateOnly {
		t.Fatalf("calls = %+v, want one validate-only update", calls)
	}
	if calls[0].ID != "thing-1" || calls[0].Mask != "description" {
		t.Fatalf("update of %q with mask %q, want thing-1 and description", calls[0].ID, calls[0].Mask)
	}
	if calls[0].Update == nil || calls[0].Update.Description == nil || *calls[0].Update.Description != "note" {
		t.Fatalf("the update body is %+v, want the planned description", calls[0].Update)
	}
}

// A create or an update that the API rejects is a plan error that names the reason.
func TestRejectedRequestFailsThePlan(t *testing.T) {
	for name, c := range map[string]struct{ config, state, plan thing }{
		"create": {thing{"name": str("a")}, nil, thing{"id": unknown, "name": str("a")}},
		"update": {thing{"name": str("b")}, thing{"id": str("thing-1"), "name": str("a")}, thing{"id": str("thing-1"), "name": str("b")}},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			validate_things_service.Rejected = validate_things_service.ErrRejected
			resp := f.plan(t, c.config, c.state, c.plan)
			if !resp.Diagnostics.HasError() {
				t.Fatal("the plan does not fail on a rejected request")
			}
			if detail := resp.Diagnostics.Errors()[0].Detail(); !strings.Contains(detail, "name is taken") {
				t.Fatalf("the error %q does not name the reason", detail)
			}
		})
	}
}

// Nothing is sent when a configured value is unknown, when nothing changed, or on destroy.
func TestNoRequestWithoutAKnownWrite(t *testing.T) {
	state := thing{"id": str("thing-1"), "name": str("a")}
	for name, c := range map[string]struct{ config, state, plan thing }{
		"unknown value": {thing{"name": unknown}, nil, thing{"id": unknown, "name": unknown}},
		"no change":     {thing{"name": str("a")}, state, state},
		"destroy":       {nil, state, nil},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			resp := f.plan(t, c.config, c.state, c.plan)
			if resp.Diagnostics.HasError() {
				t.Fatal(resp.Diagnostics)
			}
			if calls := validate_things_service.Calls; len(calls) != 0 {
				t.Fatalf("calls = %+v, want none", calls)
			}
		})
	}
}

// A provider that is not configured yet has no client. The plan sends nothing and does not fail.
func TestNoRequestWithoutAClient(t *testing.T) {
	f := newFixture(t)
	f.r.client = nil
	resp := f.plan(t, thing{"name": str("a")}, nil, thing{"id": unknown, "name": str("a")})
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	if calls := validate_things_service.Calls; len(calls) != 0 {
		t.Fatalf("calls = %+v, want none", calls)
	}
}

// A change of the immutable kind replaces the resource, so no Update call runs at apply. The plan
// sends no Update check, also when a field that Update takes changes too. Terraform plans the new
// object again with no state, and that plan checks the Create call.
func TestReplacePlanSendsNoUpdate(t *testing.T) {
	f := newFixture(t)
	state := thing{"id": str("thing-1"), "name": str("a"), "kind": str("old")}
	resp := f.plan(t, thing{"name": str("a"), "kind": str("new"), "description": str("note")}, state,
		thing{"id": str("thing-1"), "name": str("a"), "kind": str("new"), "description": str("note")})
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	if calls := validate_things_service.Calls; len(calls) != 0 {
		t.Fatalf("calls = %+v, want none", calls)
	}
}

// An unchanged immutable kind does not stop the Update check.
func TestUnchangedKindKeepsTheUpdateCheck(t *testing.T) {
	f := newFixture(t)
	state := thing{"id": str("thing-1"), "name": str("a"), "kind": str("k")}
	resp := f.plan(t, thing{"name": str("b"), "kind": str("k")}, state, thing{"id": str("thing-1"), "name": str("b"), "kind": str("k")})
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	if calls := validate_things_service.Calls; len(calls) != 1 || calls[0].Op != "update" || calls[0].Mask != "name" {
		t.Fatalf("calls = %+v, want one update of name", calls)
	}
}
