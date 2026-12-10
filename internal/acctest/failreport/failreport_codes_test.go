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
		{
			// A CI run printed this. Terraform wraps the error text, so the words of the form can
			// stand on two lines.
			name: "unrecognized enum value on two lines",
			err: "Error: Unable to create dashboard\n" +
				"400 Bad Request — {\"code\":400,\"message\":\"Bad Request:\n" +
				"        layout.sections[0].rows[0].widgets[0].definition.bar_chart.unit: unrecognized\n" +
				"        enum value 42 for field 'unit'\n" +
				"        (com.coralogixapis.dashboards.v1.ast.widgets.common.Unit)\"}",
			code: failreport.NotDeployed, path: "", owner: "Infra",
		},
		{
			name: "unknown field on two lines",
			err: "400 Bad Request — {\"code\":400,\"message\":\"Bad Request: proto: (line 1:20): unknown\n" +
				"        field \\\"newField\\\"\"}",
			code: failreport.NotDeployed, path: "", owner: "Infra",
		},
		{
			// A CI run printed this. The JSON decoder of the server does not know an enum name that
			// the contract has: the generated test sends only enum names of the contract.
			name: "enum name that the server does not know",
			err: "400 Bad Request — {\"code\":400,\"message\":\"Bad Request: proto: (line 1:1324):\n" +
				"        invalid value for enum field unit: \\\"UNIT_NEW_VALUE\\\"\"}",
			code: failreport.NotDeployed, path: "", owner: "Infra",
		},
		{
			// A CI run printed this. Terraform wraps the error text, so the words of the form can
			// stand on several lines.
			name: "was and now on wrapped lines",
			err: "Error running apply: exit status 1\n" +
				"        Error: Provider produced inconsistent result after apply\n" +
				"        When applying changes to coralogix_webhook.test_2, provider\n" +
				"        \"provider[\\\"registry.terraform.io/hashicorp/coralogix\\\"]\" produced an\n" +
				"        unexpected new value: .event_bridge.external_id: was\n" +
				"        cty.StringVal(\"0123456789abcdef0123456789abcdef@12345\"), but now null.\n" +
				"        This is a bug in the provider, which should be reported in the provider's own\n" +
				"        issue tracker.",
			code: failreport.ReadDropsValue, path: "event_bridge.external_id", owner: "API",
		},
		{
			name: "was and now wrapped after but now",
			err: "unexpected new value: .event_bridge.external_id: was\n" +
				"        cty.StringVal(\"abc\"), but now\n" +
				"        null.\n        This is a bug in the provider.",
			code: failreport.ReadDropsValue, path: "event_bridge.external_id", owner: "API",
		},
		{
			name: "server normalizes on wrapped lines",
			err: "unexpected new value: .name: was\n" +
				"        cty.StringVal(\"A\"), but now cty.StringVal(\"B\").\n        This is a bug in the provider.",
			code: failreport.ServerNormalize, path: "name", owner: "API",
		},
		{
			// A CI run printed this. The gateway sends the enum as a number. A backend that does not
			// know the value yet refuses the number.
			name: "zod enum error with a number",
			err: "Error: Unable to update alert\n" +
				"        {\"code\":400,\"message\":\"Bad Request: [\\n  {\\n    \\\"received\\\": 24,\\n\n" +
				"        \\\"code\\\": \\\"invalid_enum_value\\\",\\n    \\\"options\\\": [\\n      0,\\n      1\\n\n" +
				"        ],\\n    \\\"message\\\": \\\"Invalid enum value. Expected 0 | 1 | 3 | 4 |\n" +
				"        14 | 22, received '24'\\\"\\n  }\\n]\"}\n" +
				"        400 Bad Request —",
			code: failreport.NotDeployed, path: "", owner: "Infra",
		},
		{
			// A value that the test made up is not a number of the contract.
			name: "zod enum error with a made-up string",
			err: "400 Bad Request — {\"code\":400,\"message\":\"Invalid enum value. Expected 0 | 1 | 3,\n" +
				"        received 'acc-1'\"}",
			code: failreport.ValueRejected, path: "", owner: "API",
		},
		{
			// A later issue of the same zod error holds a number. The first issue is a made-up string
			// value, so the match must not reach across the quotes.
			name: "zod enum error with a made-up string and a later number",
			err: "400 Bad Request — {\"code\":400,\"message\":\"[{\\\"message\\\": \\\"Invalid enum value. Expected 'a' | 'b',\n" +
				"        received 'acc-1'\\\"}, {\\\"message\\\": \\\"Other, received '5'\\\"}]\"}",
			code: failreport.ValueRejected, path: "", owner: "API",
		},
		{
			// A value that the test made up is not a name of the contract: the API refused it.
			name: "made-up value for an enum field",
			err:  `rpc error: 400 invalid value for enum field priority: "acc-1"`,
			code: failreport.ValueRejected, path: "", owner: "API",
		},
		{
			// A lowercase name is not the form of a proto enum name: keep it with the API.
			name: "lowercase value for an enum field",
			err:  `400 {"message":"proto: invalid value for enum field color: \"blue\""}`,
			code: failreport.ValueRejected, path: "", owner: "API",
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
