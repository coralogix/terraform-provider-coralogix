package validatebodything

import (
	"context"
	"strings"
	"testing"

	frameworkresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"example.com/iac-test-sdk/go/openapi/gen/validate_body_things_service"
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
	validate_body_things_service.Calls, validate_body_things_service.Rejected = nil, nil
	id, name := "thing-1", "a"
	validate_body_things_service.Stored = validate_body_things_service.ValidateBodyThing{Id: id, Name: name}
	f := fixture{r: &Resource{client: &validate_body_things_service.ValidateBodyThingsServiceAPIService{}}}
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

func (f fixture) plan(config, state, plan thing) *frameworkresource.ModifyPlanResponse {
	req := frameworkresource.ModifyPlanRequest{
		Config: tfsdk.Config{Schema: f.schema.Schema, Raw: f.value(config)},
		State:  tfsdk.State{Schema: f.schema.Schema, Raw: f.value(state)},
		Plan:   tfsdk.Plan{Schema: f.schema.Schema, Raw: f.value(plan)},
	}
	resp := &frameworkresource.ModifyPlanResponse{Plan: req.Plan}
	f.r.ModifyPlan(context.Background(), req, resp)
	return resp
}

// The plan check of a create sends the Create body with validateOnly=true and no key.
func TestCreatePlanSetsTheFlagInTheBody(t *testing.T) {
	f := newFixture(t)
	planned := thing{"id": unknown, "name": str("a")}
	resp := f.plan(thing{"name": str("a")}, nil, planned)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	calls := validate_body_things_service.Calls
	if len(calls) != 1 || calls[0].Op != "create" || !calls[0].ValidateOnly() {
		t.Fatalf("calls = %+v, want one validate-only create", calls)
	}
	if calls[0].Create.Name != "a" {
		t.Fatalf("the create body is %+v, want the planned name", calls[0].Create)
	}
	if !resp.Plan.Raw.Equal(f.value(planned)) {
		t.Fatal("the plan changed")
	}
}

// The plan check of an update sends the Replace body with validateOnly=true.
func TestUpdatePlanSetsTheFlagInTheBody(t *testing.T) {
	f := newFixture(t)
	state := thing{"id": str("thing-1"), "name": str("a")}
	resp := f.plan(thing{"name": str("b")}, state, thing{"id": str("thing-1"), "name": str("b")})
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	calls := validate_body_things_service.Calls
	if len(calls) != 1 || calls[0].Op != "replace" || !calls[0].ValidateOnly() || calls[0].ID != "thing-1" {
		t.Fatalf("calls = %+v, want one validate-only replace of thing-1", calls)
	}
	if calls[0].Replace.Name != "b" {
		t.Fatalf("the replace body is %+v, want the planned name", calls[0].Replace)
	}
}

// A request that the API rejects is a plan error that names the reason.
func TestRejectedBodyCheckFailsThePlan(t *testing.T) {
	f := newFixture(t)
	validate_body_things_service.Rejected = validate_body_things_service.ErrRejected
	resp := f.plan(thing{"name": str("a")}, nil, thing{"id": unknown, "name": str("a")})
	if !resp.Diagnostics.HasError() {
		t.Fatal("the plan does not fail on a rejected request")
	}
	if detail := resp.Diagnostics.Errors()[0].Detail(); !strings.Contains(detail, "name is taken") {
		t.Fatalf("the error %q does not name the reason", detail)
	}
}

// The Create of apply sends the key and never the flag, also after a plan check.
func TestCreateNeverSendsTheFlag(t *testing.T) {
	f := newFixture(t)
	config := thing{"name": str("a")}
	planned := thing{"id": unknown, "name": str("a")}
	if resp := f.plan(config, nil, planned); resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	resp := &frameworkresource.CreateResponse{State: tfsdk.State{Schema: f.schema.Schema, Raw: f.value(nil)}}
	f.r.Create(context.Background(), frameworkresource.CreateRequest{
		Config: tfsdk.Config{Schema: f.schema.Schema, Raw: f.value(config)},
		Plan:   tfsdk.Plan{Schema: f.schema.Schema, Raw: f.value(planned)},
	}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	calls := validate_body_things_service.Calls
	if len(calls) != 2 {
		t.Fatalf("calls = %+v, want the plan check and the create", calls)
	}
	write := calls[1]
	if write.Op != "create" || write.Create.ValidateOnly != nil {
		t.Fatalf("the create of apply sent validateOnly: %+v", write.Create)
	}
	if write.Create.RequestId == nil || len(*write.Create.RequestId) != 36 {
		t.Fatalf("the create of apply sent no idempotency key: %+v", write.Create)
	}
	if calls[0].Create.RequestId != nil {
		t.Fatal("the plan check sent an idempotency key")
	}
}

// The Update of apply never sends the flag.
func TestUpdateNeverSendsTheFlag(t *testing.T) {
	f := newFixture(t)
	state := thing{"id": str("thing-1"), "name": str("a")}
	planned := thing{"id": str("thing-1"), "name": str("b")}
	resp := &frameworkresource.UpdateResponse{State: tfsdk.State{Schema: f.schema.Schema, Raw: f.value(state)}}
	f.r.Update(context.Background(), frameworkresource.UpdateRequest{
		Config: tfsdk.Config{Schema: f.schema.Schema, Raw: f.value(thing{"name": str("b")})},
		Plan:   tfsdk.Plan{Schema: f.schema.Schema, Raw: f.value(planned)},
		State:  tfsdk.State{Schema: f.schema.Schema, Raw: f.value(state)},
	}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	calls := validate_body_things_service.Calls
	if len(calls) != 1 || calls[0].Op != "replace" || calls[0].Replace.ValidateOnly != nil {
		t.Fatalf("calls = %+v, want one replace without validateOnly", calls)
	}
}
