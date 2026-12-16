package unionwrapthing

import (
	"context"
	"strings"
	"testing"

	"example.com/iac-test-sdk/go/openapi/gen/union_wrap_things_service"
)

// A response that selects the unsupported arm fails the read. The arm is a field of the inlined
// object, so the check reads it through that object.
func TestUnsupportedArmOfTheInlinedObjectFailsRead(t *testing.T) {
	id := "thing-1"
	_, diags := flatten(context.Background(), &union_wrap_things_service.UnionWrapThing{
		Id:    &id,
		Thing: &union_wrap_things_service.Thing{Name: "n", ArmC: &union_wrap_things_service.ArmC{}},
	})
	if !diags.HasError() || diags[0].Summary() != "Unsupported kind" {
		t.Fatalf("diagnostics = %v, want the unsupported kind error", diags)
	}
}

// A response without the inlined object has no arm to check: the read reports the missing object.
func TestResponseWithoutTheInlinedObjectIsStillAnError(t *testing.T) {
	id := "thing-1"
	_, diags := flatten(context.Background(), &union_wrap_things_service.UnionWrapThing{Id: &id})
	if !diags.HasError() || !strings.Contains(diags[0].Detail(), "no thing") {
		t.Fatalf("diagnostics = %v, want an error about the missing thing", diags)
	}
}

// A supported arm still reads.
func TestSupportedArmStillReads(t *testing.T) {
	id := "thing-1"
	got, diags := flatten(context.Background(), &union_wrap_things_service.UnionWrapThing{
		Id:    &id,
		Thing: &union_wrap_things_service.Thing{Name: "n", ArmA: &union_wrap_things_service.ArmA{Value: "v"}},
	})
	if diags.HasError() {
		t.Fatal(diags)
	}
	if got.Kind == nil || got.Kind.ArmA == nil || got.Kind.ArmA.Value.ValueString() != "v" {
		t.Fatalf("kind = %+v, want arm a with value v", got.Kind)
	}
}
