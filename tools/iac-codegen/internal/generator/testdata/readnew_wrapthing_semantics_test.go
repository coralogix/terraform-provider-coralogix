package wrapthing

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"

	"example.com/iac-test-sdk/go/openapi/gen/wrap_things_service"
)

// With readNewValues, an enum value that the API added after the provider was generated reads in
// its plain spelling with a warning, so the plan shows the difference instead of failing.
func TestReadNewEnumValueReadsWithAWarning(t *testing.T) {
	window := &wrap_things_service.Window{FixedValue: newValuePtr(wrap_things_service.WindowValue("WINDOW_VALUE_HOURS_99"))}
	got, diags := flatten(context.Background(), &wrap_things_service.WrapThing{Id: "thing-1", Window: window}, nil)
	if diags.HasError() || diags.WarningsCount() != 1 || !got.Window.Equal(types.StringValue("window_value_hours_99")) {
		t.Fatalf("window = %s (%v), want window_value_hours_99 and one warning", got.Window, diags)
	}
}

// A value that the resource rejects still fails the read: the key reads only new values.
func TestReadNewKeepsTheErrorOfARejectedValue(t *testing.T) {
	window := &wrap_things_service.Window{FixedValue: newValuePtr(wrap_things_service.WINDOWVALUE_WINDOW_VALUE_DAYS_7)}
	if _, diags := flatten(context.Background(), &wrap_things_service.WrapThing{Id: "thing-1", Window: window}, nil); !diags.HasError() {
		t.Fatal("a rejected value: want an error")
	}
}

// readRejectedAs states how the released resource read a value that it did not know, so a new
// value reads the same way: as the stated value, or as null.
func TestReadNewFollowsReadRejectedAs(t *testing.T) {
	if got, ok := windowValuePanelFromNewAPI("WINDOW_VALUE_HOURS_99"); !ok || !got.Equal(types.StringValue("unspecified")) {
		t.Fatalf("panel level = %s, %t; want unspecified", got, ok)
	}
	if got, ok := windowValueSizeFromNewAPI("WINDOW_VALUE_HOURS_99"); !ok || !got.IsNull() {
		t.Fatalf("size = %s, %t; want null", got, ok)
	}
}

func newValuePtr[T any](v T) *T { return &v }
