package nullthing

import (
	"context"
	"testing"

	"example.com/iac-test-sdk/go/openapi/gen/null_things_service"
)

func ptr[T any](v T) *T { return &v }

// targetsRead flattens the API value and says whether the model shows the targets as null.
func targetsRead(t *testing.T, thing *null_things_service.NullThing) (null bool, count int) {
	t.Helper()
	model, diags := flatten(context.Background(), thing)
	if diags.HasError() {
		t.Fatal(diags)
	}
	return model.Targets.IsNull(), len(model.Targets.Elements())
}

func TestFlattenReadsTheTargetsAsNullWhenASiblingHoldsAValue(t *testing.T) {
	targets := []null_things_service.NullTarget{{Name: ptr("a")}}
	high := ptr(null_things_service.NULLPRIORITY_NULL_PRIORITY_HIGH)
	zero := ptr(null_things_service.NULLPRIORITY_NULL_PRIORITY_UNSPECIFIED)
	for name, test := range map[string]struct {
		thing    null_things_service.NullThing
		wantNull bool
	}{
		"nothing set":             {null_things_service.NullThing{Id: "x", Targets: targets}, false},
		"a priority":              {null_things_service.NullThing{Id: "x", Priority: high, Targets: targets}, true},
		"limits":                  {null_things_service.NullThing{Id: "x", Limits: &null_things_service.NullLimits{}, Targets: targets}, true},
		"both":                    {null_things_service.NullThing{Id: "x", Priority: high, Limits: &null_things_service.NullLimits{Max: ptr(int32(1))}, Targets: targets}, true},
		"an unspecified priority": {null_things_service.NullThing{Id: "x", Priority: zero, Targets: targets}, false},
		"no targets":              {null_things_service.NullThing{Id: "x"}, true},
		"priority, none":          {null_things_service.NullThing{Id: "x", Priority: high}, true},
	} {
		t.Run(name, func(t *testing.T) {
			null, count := targetsRead(t, &test.thing)
			if null != test.wantNull {
				t.Fatalf("the targets are null: %v, want %v", null, test.wantNull)
			}
			if !null && count != 1 {
				t.Fatalf("got %d targets, want 1", count)
			}
		})
	}
}
