package typedthing

import (
	"context"
	"testing"

	"example.com/iac-test-sdk/go/openapi/gen/typed_things_service"
)

// With readNewValues, a typed object whose response has none of the known arms reads with a
// warning: the type reads as null, and the plan shows the configured type as a change.
func TestReadNewArmlessTypedObjectReadsWithAWarning(t *testing.T) {
	id := "thing-1"
	thing := typed_things_service.TypedThing{Id: &id, SpanValue: &typed_things_service.TypedSpanValue{Value: &typed_things_service.TypedSpanField{}}}
	if _, diags := flatten(context.Background(), &thing, nil); diags.HasError() || diags.WarningsCount() == 0 {
		t.Fatalf("no arm: %v, want a warning and no error", diags)
	}
}
