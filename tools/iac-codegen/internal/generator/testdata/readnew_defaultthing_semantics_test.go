package defaultthing

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"example.com/iac-test-sdk/go/openapi/gen/default_things_service"
)

// With readNewValues, a computed enum attribute without a default keeps a new value in its state,
// and the plan carries it to the request. Expand sends the API value back instead of failing.
func TestReadNewComputedEnumSendsTheNewValueBack(t *testing.T) {
	var diags diag.Diagnostics
	api := default_things_service.DefaultUnit("UNIT_WEEKS")
	read := flattenEnumMapped(path.Root("unit"), &api, defaultUnitFromAPI, defaultUnitFromNewAPI, &diags)
	sent := expandEnumMapped(path.Root("unit"), read, defaultUnitToAPI, defaultUnitToNewAPI, &diags)
	if diags.HasError() || sent == nil || *sent != api {
		t.Fatalf("read %s, sent %v (%v); want UNIT_WEEKS back", read, sent, diags)
	}
}

// Only a value in the spelling that a read makes goes back. Another spelling of a known value, or
// a value of a field that is not computed, stays an error.
func TestReadNewSendsOnlyTheReadSpelling(t *testing.T) {
	var diags diag.Diagnostics
	if got := expandEnumMapped(path.Root("unit"), types.StringValue("Hours"), defaultUnitToAPI, defaultUnitToNewAPI, &diags); got != nil || !diags.HasError() {
		t.Fatalf("Hours: sent %v (%v), want an error", got, diags)
	}
	diags = nil
	if got := expandEnumMapped(path.Root("unit"), types.StringValue("weeks"), defaultUnitToAPI, nil, &diags); got != nil || !diags.HasError() {
		t.Fatalf("a field that is not computed: sent %v (%v), want an error", got, diags)
	}
}
