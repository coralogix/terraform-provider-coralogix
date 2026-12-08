package typedthing

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"example.com/iac-test-sdk/go/openapi/gen/typed_things_service"
)

// The percent of the percentile arm has a declared server default of 0.5. Only the selected arm reads
// a missing value as its default: a field that the selected arm does not have stays null.
func TestTypedArmDefaultFollowsTheSelectedArm(t *testing.T) {
	for _, test := range []struct {
		name    string
		v       typed_things_service.TypedAggregation
		percent types.Float64
	}{
		{"percentile", typed_things_service.TypedAggregation{Percentile: &typed_things_service.TypedPercentile{}}, types.Float64Value(0.5)},
		{"count", typed_things_service.TypedAggregation{Count: map[string]interface{}{}}, types.Float64Null()},
		{"average", typed_things_service.TypedAggregation{Average: &typed_things_service.TypedAverage{}}, types.Float64Null()},
	} {
		t.Run(test.name, func(t *testing.T) {
			var diags diag.Diagnostics
			got := flattenTypedAggregation(context.Background(), path.Root("aggregation"), &test.v, nil, &diags)
			if diags.HasError() {
				t.Fatal(diags)
			}
			if !got.Percent.Equal(test.percent) {
				t.Errorf("percent = %s, want %s", got.Percent, test.percent)
			}
		})
	}
}
