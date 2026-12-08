package validatething

import (
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"

	"example.com/iac-test-sdk/go/openapi/gen/validate_things_service"
)

// A configured value that is known only after apply skips the request, and the plan warns on that
// attribute. The plan does not fail.
func TestUnknownValueWarnsThatTheCheckRunsDuringApply(t *testing.T) {
	f := newFixture(t)
	resp := f.plan(t, thing{"name": unknown}, nil, thing{"id": unknown, "name": unknown})
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	if calls := validate_things_service.Calls; len(calls) != 0 {
		t.Fatalf("calls = %+v, want none", calls)
	}
	warnings := resp.Diagnostics.Warnings()
	if len(warnings) != 1 {
		t.Fatalf("warnings = %v, want one", warnings)
	}
	w, ok := warnings[0].(diag.DiagnosticWithPath)
	if !ok || !w.Path().Equal(path.Root("name")) {
		t.Fatalf("the warning is not on the name attribute: %v", warnings[0])
	}
	if w.Summary() != "Plan check of "+TypeName+" runs during apply" || !strings.HasPrefix(w.Detail(), "The value of name is known only after apply") {
		t.Fatalf("warning = %q: %q", w.Summary(), w.Detail())
	}
}

// A plan with known values warns about nothing.
func TestKnownValuesDoNotWarn(t *testing.T) {
	f := newFixture(t)
	resp := f.plan(t, thing{"name": str("a")}, nil, thing{"id": unknown, "name": str("a")})
	if resp.Diagnostics.HasError() || resp.Diagnostics.WarningsCount() != 0 {
		t.Fatal(resp.Diagnostics)
	}
}
