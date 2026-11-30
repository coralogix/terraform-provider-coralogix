package requestidthing

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	frameworkresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"example.com/iac-test-sdk/go/openapi/gen/request_id_things_service"
)

// create runs Create of a thing named "a" and returns the response.
func create(t *testing.T) *frameworkresource.CreateResponse {
	t.Helper()
	ctx := context.Background()
	r := &Resource{client: &request_id_things_service.RequestIdThingsServiceAPIService{}}
	var schemaResp frameworkresource.SchemaResponse
	r.Schema(ctx, frameworkresource.SchemaRequest{}, &schemaResp)
	root := schemaResp.Schema.Type().TerraformType(ctx)
	value := func(id tftypes.Value) tftypes.Value {
		values := map[string]tftypes.Value{}
		for attr, attrType := range root.(tftypes.Object).AttributeTypes {
			values[attr] = tftypes.NewValue(attrType, nil)
		}
		values["id"], values["name"] = id, tftypes.NewValue(tftypes.String, "a")
		return tftypes.NewValue(root, values)
	}
	id, name := "thing-1", "a"
	request_id_things_service.Stored = request_id_things_service.RequestIdThing{Id: &id, Name: &name}
	resp := &frameworkresource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: tftypes.NewValue(root, nil)}}
	r.Create(ctx, frameworkresource.CreateRequest{
		Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: value(tftypes.NewValue(tftypes.String, nil))},
		Plan:   tfsdk.Plan{Schema: schemaResp.Schema, Raw: value(tftypes.NewValue(tftypes.String, tftypes.UnknownValue))},
	}, resp)
	return resp
}

func reset(statuses ...int) {
	request_id_things_service.Created, request_id_things_service.CreateStatuses = nil, statuses
	createRetryDelay = time.Millisecond
}

func keyOf(t *testing.T, body request_id_things_service.CreateRequestIdThingBody) string {
	t.Helper()
	if body.RequestId == nil {
		t.Fatal("a Create body has no request id")
	}
	if _, err := uuid.Parse(*body.RequestId); err != nil || len(*body.RequestId) != 36 {
		t.Fatalf("the request id %q is no UUID", *body.RequestId)
	}
	return *body.RequestId
}

// Each Create call sends a UUID, and a new call sends a new one.
func TestCreateSendsANewKeyEachCall(t *testing.T) {
	reset()
	if resp := create(t); resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	if resp := create(t); resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	created := request_id_things_service.Created
	if len(created) != 2 {
		t.Fatalf("create calls = %d, want 2", len(created))
	}
	if keyOf(t, created[0]) == keyOf(t, created[1]) {
		t.Fatal("two Create calls sent the same request id")
	}
}

// A transient error repeats the call with the same key, so the API makes the resource once.
func TestCreateRepeatsWithTheSameKey(t *testing.T) {
	for name, statuses := range map[string][]int{
		"no answer":   {0, 0},
		"unavailable": {http.StatusServiceUnavailable, http.StatusBadGateway},
		"throttled":   {http.StatusTooManyRequests, http.StatusGatewayTimeout},
	} {
		t.Run(name, func(t *testing.T) {
			reset(statuses...)
			if resp := create(t); resp.Diagnostics.HasError() {
				t.Fatal(resp.Diagnostics)
			}
			created := request_id_things_service.Created
			if len(created) != 3 {
				t.Fatalf("create calls = %d, want 3", len(created))
			}
			if keyOf(t, created[0]) != keyOf(t, created[1]) || keyOf(t, created[1]) != keyOf(t, created[2]) {
				t.Fatal("a repeat sent another request id")
			}
		})
	}
}

// The call gives up after the last attempt, and the error reaches the user.
func TestCreateGivesUpAfterTheLastAttempt(t *testing.T) {
	reset(http.StatusServiceUnavailable, http.StatusServiceUnavailable, http.StatusServiceUnavailable, http.StatusServiceUnavailable)
	if resp := create(t); !resp.Diagnostics.HasError() {
		t.Fatal("Create did not fail after the last attempt")
	}
	if n := len(request_id_things_service.Created); n != createAttempts {
		t.Fatalf("create calls = %d, want %d", n, createAttempts)
	}
}

// An error that a repeat cannot fix is not repeated.
func TestCreateDoesNotRepeatARefusal(t *testing.T) {
	reset(http.StatusBadRequest)
	if resp := create(t); !resp.Diagnostics.HasError() {
		t.Fatal("Create did not fail on a refusal")
	}
	if n := len(request_id_things_service.Created); n != 1 {
		t.Fatalf("create calls = %d, want 1", n)
	}
}
