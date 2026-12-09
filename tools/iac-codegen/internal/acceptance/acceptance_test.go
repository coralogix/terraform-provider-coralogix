package acceptance

import (
	"strings"
	"testing"
)

func TestParseAcceptsAFullFile(t *testing.T) {
	f, err := Parse([]byte(`
resource: GlobalRouter
env: [SLACK_INTEGRATION_ID, PD_INTEGRATION_ID]
prerequisites: |
  resource "coralogix_connector" "slack" {
    id = "@{run}-slack"
    value = "@{env.SLACK_INTEGRATION_ID}"
  }
values:
  rules[].targets[].connector_id: coralogix_connector.slack.id
skip: [fallback]
minimal: [routing_labels]
upgradeMinimal: [description]
upgradeFrom: "3.19.0"
upgradeCases:
  - name: write-only
    values:
      token_wo: '{ secret = "x" }'
leftovers: internal/acctest.RemoveLeftoverGlobalRouters
skipTests:
  full-lifecycle: the test tenant refuses this update
`))
	if err != nil {
		t.Fatal(err)
	}
	if f.Resource != "GlobalRouter" || len(f.Env) != 2 || f.UpgradeFrom != "3.19.0" || f.Skip[0] != "fallback" || f.Minimal[0] != "routing_labels" || f.UpgradeMinimal[0] != "description" || len(f.UpgradeCases) != 1 || f.UpgradeCases[0].Name != "write-only" {
		t.Fatalf("file = %+v", f)
	}
	if f.LeftoversPackage() != "internal/acctest" || f.LeftoversFunc() != "RemoveLeftoverGlobalRouters" {
		t.Fatalf("leftovers = %q, %q", f.LeftoversPackage(), f.LeftoversFunc())
	}
	if f.SkipTests["full-lifecycle"] != "the test tenant refuses this update" {
		t.Fatalf("skipTests = %v", f.SkipTests)
	}
	if got := f.ValuePaths(); len(got) != 1 || got[0] != "rules[].targets[].connector_id" {
		t.Fatalf("value paths = %v", got)
	}
}

func TestParseRejectsWhatCannotWork(t *testing.T) {
	tests := map[string]struct {
		text string
		want string
	}{
		"empty":                  {"", "is empty"},
		"unknown key":            {"resource: R\nbogus: 1\n", "bogus"},
		"no resource":            {"env: [A]\n", "resource is required"},
		"bad env name":           {"resource: R\nenv: [lower]\n", "not an environment variable"},
		"env twice":              {"resource: R\nenv: [A, A]\n", "listed twice"},
		"unknown placeholder":    {"resource: R\nprerequisites: x @{foo}\n", "not @{run}"},
		"env not listed":         {"resource: R\nprerequisites: x @{env.MISSING}\n", "not @{run}"},
		"bad value path":         {"resource: R\nvalues:\n  Rules.x: y\n", "not a field path"},
		"empty value":            {"resource: R\nvalues:\n  name: \"\"\n", "is empty"},
		"skip test no reason":    {"resource: R\nskipTests:\n  full-lifecycle:\n", "reason is required"},
		"skip test blank reason": {"resource: R\nskipTests:\n  full-lifecycle: ' '\n", "reason is required"},
		"skip test twice":        {"resource: R\nskipTests:\n  full-lifecycle: first\n  full-lifecycle: second\n", "already defined"},
		"bad skip path":          {"resource: R\nskip: [Bad]\n", "not a field path"},
		"bad minimal path":       {"resource: R\nminimal: [a.B]\n", "not a field path"},
		"bad upgradeMinimal":     {"resource: R\nupgradeFrom: \"1.0.0\"\nupgradeMinimal: [Bad]\n", "not a field path"},
		"upgradeMinimal alone":   {"resource: R\nupgradeMinimal: [description]\n", "upgradeMinimal needs upgradeFrom"},
		"upgradeCases alone":     {"resource: R\nupgradeCases:\n  - name: write-only\n    values:\n      a: b\n", "upgradeCases needs upgradeFrom"},
		"bad case name":          {"resource: R\nupgradeFrom: \"1.0.0\"\nupgradeCases:\n  - name: WriteOnly\n    values:\n      a: b\n", "want a name such as write-only"},
		"case twice":             {"resource: R\nupgradeFrom: \"1.0.0\"\nupgradeCases:\n  - name: a\n    values:\n      x: y\n  - name: a\n    values:\n      x: z\n", "listed twice"},
		"empty case values":      {"resource: R\nupgradeFrom: \"1.0.0\"\nupgradeCases:\n  - name: a\n", "values is empty"},
		"bad version":            {"resource: R\nupgradeFrom: latest\n", "want a release"},
		"backtick":               {"resource: R\nprerequisites: \"a`b\"\n", "backtick"},
		"leftovers no func":      {"resource: R\nleftovers: internal/acctest\n", "want <package directory>.<Func>"},
		"leftovers unexported":   {"resource: R\nleftovers: internal/acctest.remove\n", "want <package directory>.<Func>"},
		"leftovers bad dir":      {"resource: R\nleftovers: ../acctest.Remove\n", "want <package directory>.<Func>"},
		"skipValues no reason":   {"resource: R\nskipValues:\n  Kind:\n    values: [KIND_A]\n", "skipValues.Kind.reason is required"},
		"skipValues no values":   {"resource: R\nskipValues:\n  Kind:\n    reason: flag\n", "skipValues.Kind.values is empty"},
		"skipValues twice":       {"resource: R\nskipValues:\n  Kind:\n    values: [KIND_A, KIND_A]\n    reason: flag\n", "twice or empty"},
		"skipChoices no reason":  {"resource: R\nskipChoices:\n  Widget:\n    choices: [geomap]\n", "skipChoices.Widget.reason is required"},
		"skipChoices no choices": {"resource: R\nskipChoices:\n  Widget:\n    reason: flag\n", "skipChoices.Widget.choices is empty"},
		"firstChoices empty":     {"resource: R\nfirstChoices:\n  Widget: ''\n", "firstChoices.Widget is empty"},
		"envOffline not in env":  {"resource: R\nenvOffline:\n  TEAM: \"1\"\n", "envOffline.TEAM: the variable is not in env"},
		"envOffline placeholder": {"resource: R\nenv: [TEAM]\nenvOffline:\n  TEAM: \"@{run}\"\n", "envOffline.TEAM: give a plain value"},
		"skipValues unknown key": {"resource: R\nskipValues:\n  Kind:\n    values: [KIND_A]\n    reason: flag\n    why: x\n", "why"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := Parse([]byte(test.text))
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("err = %v, want %q", err, test.want)
			}
		})
	}
}

func TestHCLBraceSyntaxIsNotAPlaceholder(t *testing.T) {
	// HCL uses ${...} and the preset templates use {{...}}. Neither is a placeholder.
	_, err := Parse([]byte("resource: R\nprerequisites: |\n  a = \"${var.x}\" b = \"{{alert.status}}\"\n"))
	if err != nil {
		t.Fatalf("err = %v, want none", err)
	}
}

func TestUpgradeAttributesRoundTrip(t *testing.T) {
	in := &UpgradeAttributes{From: "3.19.0", Attributes: map[string]UpgradeAttribute{
		"rules[].name": {Type: "String", Required: true},
		"name":         {Type: "String"},
	}}
	data, err := in.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "    name: {type: String}\n    rules[].name: {type: String, required: true}\n") {
		t.Fatalf("file = %s, want one sorted line per attribute", data)
	}
	out, err := ParseUpgrade(data)
	if err != nil {
		t.Fatal(err)
	}
	if out.From != "3.19.0" || len(out.Attributes) != 2 || out.Attributes["rules[].name"] != (UpgradeAttribute{Type: "String", Required: true}) {
		t.Fatalf("read back %+v, want the written attributes", out)
	}
	for name, text := range map[string]string{
		"bad from":     "from: latest\nattributes: {name: {type: String}}\n",
		"unknown key":  "from: \"3.19.0\"\nother: x\n",
		"missing type": "from: \"3.19.0\"\nattributes: {name: {required: true}}\n",
		"bad path":     "from: \"3.19.0\"\nattributes: {Name: {type: String}}\n",
	} {
		if _, err := ParseUpgrade([]byte(text)); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}
