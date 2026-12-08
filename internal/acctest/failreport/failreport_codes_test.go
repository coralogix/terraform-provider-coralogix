package failreport_test

import (
	"errors"
	"testing"

	"github.com/coralogix/terraform-provider-coralogix/internal/acctest/failreport"
)

// Error forms that a CI run printed. Each one names the owner who must act on it.
func TestClassifyNamesTheOwnerOfMoreErrorForms(t *testing.T) {
	cases := []struct {
		name  string
		err   string
		code  failreport.Code
		path  string
		owner string
	}{
		{
			// The API returned no element equal to one that the write sent. Terraform wraps the text.
			name: "planned set element not in the read",
			err: "Provider produced inconsistent result after apply\n\nWhen applying changes to\n" +
				"coralogix_alerts_scheduler.test, provider produced an unexpected new value:\n" +
				".meta_labels: planned set element\ncty.ObjectVal(map[string]cty.Value{\"key\":cty.StringVal(\"key\"),\n" +
				"\"value\":cty.StringVal(\"value\")}) does not correlate with any element in\nactual.",
			code: failreport.ReadDropsValue, path: "meta_labels", owner: "API",
		},
		{
			// The contract has the enum value, and the server does not know it yet.
			name: "unrecognized enum value",
			err: `got 400 {"code":400,"message":"Bad Request: layout.sections[0].rows[0].widgets[0].definition.bar_chart.unit: ` +
				`unrecognized enum value 31 for field 'unit'"}`,
			code: failreport.NotDeployed, path: "", owner: "Infra",
		},
	}
	for _, c := range cases {
		got := failreport.Classify(errors.New(c.err), nil)
		if got.Code != c.code || got.TFPath != c.path {
			t.Errorf("%s: got %s %q, want %s %q", c.name, got.Code, got.TFPath, c.code, c.path)
		}
		if owner := got.Code.Owner(); owner != c.owner {
			t.Errorf("%s: owner %s, want %s", c.name, owner, c.owner)
		}
	}
}
