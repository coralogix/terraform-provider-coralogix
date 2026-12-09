package requestquerything

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	frameworkresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"example.com/iac-test-sdk/go/openapi/gen/request_query_things_service"
)

type fixture struct {
	r      *Resource
	schema frameworkresource.SchemaResponse
	root   tftypes.Type
}

func newFixture(statuses ...int) fixture {
	request_query_things_service.Calls, request_query_things_service.CreateStatuses = nil, statuses
	request_query_things_service.Stored = request_query_things_service.RequestQueryThing{Id: "thing-1", Name: "a"}
	createRetryDelay = time.Millisecond
	f := fixture{r: &Resource{client: &request_query_things_service.RequestQueryThingsServiceAPIService{}}}
	f.r.Schema(context.Background(), frameworkresource.SchemaRequest{}, &f.schema)
	f.root = f.schema.Schema.Type().TerraformType(context.Background())
	return f
}

// value is the thing named "a" with the id.
func (f fixture) value(id tftypes.Value) tftypes.Value {
	values := map[string]tftypes.Value{}
	for attr, attrType := range f.root.(tftypes.Object).AttributeTypes {
		values[attr] = tftypes.NewValue(attrType, nil)
	}
	values["id"], values["name"] = id, tftypes.NewValue(tftypes.String, "a")
	return tftypes.NewValue(f.root, values)
}

func (f fixture) create() *frameworkresource.CreateResponse {
	resp := &frameworkresource.CreateResponse{State: tfsdk.State{Schema: f.schema.Schema, Raw: tftypes.NewValue(f.root, nil)}}
	f.r.Create(context.Background(), frameworkresource.CreateRequest{
		Config: tfsdk.Config{Schema: f.schema.Schema, Raw: f.value(tftypes.NewValue(tftypes.String, nil))},
		Plan:   tfsdk.Plan{Schema: f.schema.Schema, Raw: f.value(tftypes.NewValue(tftypes.String, tftypes.UnknownValue))},
	}, resp)
	return resp
}

func keyOf(t *testing.T, call request_query_things_service.Call) string {
	t.Helper()
	if call.RequestID == nil {
		t.Fatal("a Create call has no request_id")
	}
	if _, err := uuid.Parse(*call.RequestID); err != nil || len(*call.RequestID) != 36 {
		t.Fatalf("the request_id %q is no UUID", *call.RequestID)
	}
	return *call.RequestID
}

// Each Create call sends a UUID in the query, and a new call sends a new one. The real write never
// sends validate_only.
func TestCreateSendsANewQueryKeyEachCall(t *testing.T) {
	f := newFixture()
	for range 2 {
		if resp := f.create(); resp.Diagnostics.HasError() {
			t.Fatal(resp.Diagnostics)
		}
	}
	calls := request_query_things_service.Calls
	if len(calls) != 2 {
		t.Fatalf("create calls = %d, want 2", len(calls))
	}
	if keyOf(t, calls[0]) == keyOf(t, calls[1]) {
		t.Fatal("two Create calls sent the same request_id")
	}
	for _, call := range calls {
		if call.ValidateOnly {
			t.Fatal("the create of apply sent validate_only")
		}
	}
}

// A transient error repeats the call with the same key.
func TestCreateRepeatsWithTheSameQueryKey(t *testing.T) {
	f := newFixture(0, http.StatusServiceUnavailable)
	if resp := f.create(); resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	calls := request_query_things_service.Calls
	if len(calls) != 3 {
		t.Fatalf("create calls = %d, want 3", len(calls))
	}
	if keyOf(t, calls[0]) != keyOf(t, calls[1]) || keyOf(t, calls[1]) != keyOf(t, calls[2]) {
		t.Fatal("a repeat sent another request_id")
	}
}

// An error that a repeat cannot fix is not repeated.
func TestCreateDoesNotRepeatARefusal(t *testing.T) {
	f := newFixture(http.StatusBadRequest)
	if resp := f.create(); !resp.Diagnostics.HasError() {
		t.Fatal("Create did not fail on a refusal")
	}
	if n := len(request_query_things_service.Calls); n != 1 {
		t.Fatalf("create calls = %d, want 1", n)
	}
}

// The plan check of a create sends validate_only in the query and no key.
func TestCreatePlanSendsTheQueryFlag(t *testing.T) {
	f := newFixture()
	planned := f.value(tftypes.NewValue(tftypes.String, tftypes.UnknownValue))
	req := frameworkresource.ModifyPlanRequest{
		Config: tfsdk.Config{Schema: f.schema.Schema, Raw: f.value(tftypes.NewValue(tftypes.String, nil))},
		State:  tfsdk.State{Schema: f.schema.Schema, Raw: tftypes.NewValue(f.root, nil)},
		Plan:   tfsdk.Plan{Schema: f.schema.Schema, Raw: planned},
	}
	resp := &frameworkresource.ModifyPlanResponse{Plan: req.Plan}
	f.r.ModifyPlan(context.Background(), req, resp)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	calls := request_query_things_service.Calls
	if len(calls) != 1 || calls[0].Op != "create" || !calls[0].ValidateOnly || calls[0].RequestID != nil {
		t.Fatalf("calls = %+v, want one validate-only create without a key", calls)
	}
}
