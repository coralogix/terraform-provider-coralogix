package sharedthing

import (
	"context"
	"testing"

	"example.com/iac-test-sdk/go/openapi/gen/shared_things_service"
)

// With readNewValues, a response with none of the arms of a group that needs one reads with a
// warning: the API can answer an arm that this provider version does not know, and the plan
// shows the configured arm as a change. Two arms still fail the read.
func TestReadNewArmlessGroupReadsWithAWarning(t *testing.T) {
	id, name, frame := "thing-1", "a", shared_things_service.SHAREDFRAME_SHARED_FRAME_ONE_DAY
	thing := shared_things_service.SharedThing{Id: &id, Name: &name, Frame: &frame}
	if _, diags := flatten(context.Background(), &thing, nil); diags.HasError() || diags.WarningsCount() != 1 {
		t.Fatalf("no arm: %v, want one warning and no error", diags)
	}
	limit, ratio := int32(3), float32(0.5)
	thing.ByCount = &shared_things_service.SharedCount{Limit: &limit}
	thing.ByRatio = &shared_things_service.SharedRatio{Ratio: &ratio}
	if _, diags := flatten(context.Background(), &thing, nil); !diags.HasError() {
		t.Fatal("two arms: want an error")
	}
}
