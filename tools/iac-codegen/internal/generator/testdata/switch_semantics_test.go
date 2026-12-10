package switchthing

import (
	"context"
	"errors"
	"slices"
	"testing"

	frameworkresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"example.com/iac-test-sdk/go/openapi/gen/switch_service"
)

var unknown = struct{}{}

// value converts v to a value of typ: nil is null, unknown is unknown, and a map is an object.
func value(typ tftypes.Type, v any) tftypes.Value {
	switch v := v.(type) {
	case nil:
		return tftypes.NewValue(typ, nil)
	case map[string]any:
		object := typ.(tftypes.Object)
		attrs := map[string]tftypes.Value{}
		for name, at := range object.AttributeTypes {
			attrs[name] = value(at, v[name])
		}
		return tftypes.NewValue(object, attrs)
	}
	if v == unknown {
		return tftypes.NewValue(typ, tftypes.UnknownValue)
	}
	return tftypes.NewValue(typ, v)
}

func setup(t *testing.T, stored *switch_service.SwitchConfig) (*Resource, frameworkresource.SchemaResponse) {
	t.Helper()
	switch_service.Stored, switch_service.SetEnables, switch_service.DisableErr, switch_service.Calls = stored, false, nil, nil
	r := &Resource{client: &switch_service.SwitchServiceAPIService{}}
	var s frameworkresource.SchemaResponse
	r.Schema(context.Background(), frameworkresource.SchemaRequest{}, &s)
	return r, s
}

func create(t *testing.T, r *Resource, s frameworkresource.SchemaResponse, disabled any) *frameworkresource.CreateResponse {
	t.Helper()
	typ := s.Schema.Type().TerraformType(context.Background())
	configured := disabled
	if configured == unknown {
		configured = nil
	}
	config := value(typ, map[string]any{"bucket": "b", "disabled": configured})
	plan := value(typ, map[string]any{"id": "switch-thing-settings", "bucket": "b", "disabled": disabled})
	resp := &frameworkresource.CreateResponse{State: tfsdk.State{Schema: s.Schema, Raw: value(typ, nil)}}
	r.Create(context.Background(), frameworkresource.CreateRequest{Config: tfsdk.Config{Schema: s.Schema, Raw: config}, Plan: tfsdk.Plan{Schema: s.Schema, Raw: plan}}, resp)
	return resp
}

func update(t *testing.T, r *Resource, s frameworkresource.SchemaResponse, prior tfsdk.State, bucket string, disabled any) *frameworkresource.UpdateResponse {
	t.Helper()
	typ := s.Schema.Type().TerraformType(context.Background())
	config := value(typ, map[string]any{"bucket": bucket, "disabled": disabled})
	plan := value(typ, map[string]any{"id": "switch-thing-settings", "bucket": bucket, "disabled": disabled})
	resp := &frameworkresource.UpdateResponse{State: tfsdk.State{Schema: s.Schema, Raw: plan}}
	r.Update(context.Background(), frameworkresource.UpdateRequest{Config: tfsdk.Config{Schema: s.Schema, Raw: config}, Plan: tfsdk.Plan{Schema: s.Schema, Raw: plan}, State: prior}, resp)
	return resp
}

func disabledOf(t *testing.T, st tfsdk.State) any {
	t.Helper()
	var out SwitchConfigModel
	if diags := st.Get(context.Background(), &out); diags.HasError() {
		t.Fatal(diags)
	}
	if out.Disabled.IsNull() {
		return nil
	}
	return out.Disabled.ValueBool()
}

func wantCalls(t *testing.T, want ...string) {
	t.Helper()
	if !slices.Equal(switch_service.Calls, want) {
		t.Fatalf("calls = %v, want %v", switch_service.Calls, want)
	}
	switch_service.Calls = nil
}

// Create with disabled = true sets the singleton, reads it, disables it, and reads it again.
func TestCreateCallsTheSwitch(t *testing.T) {
	r, s := setup(t, nil)
	resp := create(t, r, s, true)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	wantCalls(t, "set", "get", "disable", "get")
	if got := disabledOf(t, resp.State); got != true {
		t.Fatalf("disabled = %v, want true", got)
	}
}

// A plan that does not know the value keeps what the API has, and a plan that equals it makes no
// switch call.
func TestCreateWithoutTheValueMakesNoSwitchCall(t *testing.T) {
	r, s := setup(t, nil)
	resp := create(t, r, s, unknown)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	wantCalls(t, "set", "get")
	if got := disabledOf(t, resp.State); got != false {
		t.Fatalf("disabled = %v, want the false of the API", got)
	}
	resp = create(t, r, s, false)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	wantCalls(t, "set", "get")
}

// Update enables a disabled singleton, and undoes a write that enabled it as a side effect when the
// plan keeps it disabled.
func TestUpdateCallsTheSwitch(t *testing.T) {
	r, s := setup(t, nil)
	created := create(t, r, s, true)
	switch_service.Calls = nil
	resp := update(t, r, s, created.State, "b", false)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	wantCalls(t, "get", "enable", "get")

	disabled := true
	switch_service.Stored.Disabled = &disabled
	switch_service.SetEnables = true
	resp = update(t, r, s, created.State, "c", true)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	wantCalls(t, "set", "get", "disable", "get")
	if got := disabledOf(t, resp.State); got != true {
		t.Fatalf("disabled = %v, want true", got)
	}
}

// A failed switch call is an error that keeps the state of the write.
func TestFailedSwitchKeepsTheWrite(t *testing.T) {
	r, s := setup(t, nil)
	switch_service.DisableErr = errors.New("forbidden")
	resp := create(t, r, s, true)
	if !resp.Diagnostics.HasError() {
		t.Fatal("a failed disable succeeded")
	}
	if got := disabledOf(t, resp.State); got != false {
		t.Fatalf("disabled = %v, want the false of the write", got)
	}
}
