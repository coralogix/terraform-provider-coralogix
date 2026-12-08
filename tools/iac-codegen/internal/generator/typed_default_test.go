package generator

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// generateTypedThingWithPercentDefault generates the typedThing fixture with a declared server default
// of 0.5 on the percent of the percentile arm.
func generateTypedThingWithPercentDefault(t *testing.T) string {
	t.Helper()
	spec, err := os.ReadFile(filepath.Join("testdata", "typedthing.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	text := replaceOnce(t, string(spec), "percent: {type: number, format: double, x-coralogix-presence: true}", "percent: {type: number, format: double, x-coralogix-presence: true, default: 0.5}")
	input, loadDir := syntheticInput(t)
	input.OpenAPI = []byte(text)
	out := filepath.Join(t.TempDir(), "typedthing")
	options := Options{Resource: "TypedThing", OutputDir: out, OverridesPath: filepath.Join("testdata", "typedthing-overrides.yaml")}
	if err := generateFromInput(options, input, loadDir); err != nil {
		t.Fatal(err)
	}
	return out
}

// Flatten fills the default of the selected typed arm only. See testdata/typedthing_default_semantics_test.go.
func TestTypedArmServerDefaultFollowsTheSelectedArm(t *testing.T) {
	input, _ := syntheticInput(t)
	runSemanticsWith(t, generateTypedThingWithPercentDefault(t), input, "typedthing_default_semantics_test.go")
}

// The minimal step checks the default of a typed arm field only when the config selects that arm.
func TestMinimalStepChecksATypedArmDefaultOnlyForTheSelectedArm(t *testing.T) {
	for _, test := range []struct {
		first string
		want  bool
	}{{"sum", true}, {"list", false}, {"all", false}} {
		t.Run(test.first, func(t *testing.T) {
			fields := typedObject(test.first, nil, nil)
			for _, a := range fields {
				if a.Name == "observation" {
					a.Computed = true
					a.Modifiers = []string{`serverDefaultModifier{value: types.StringValue("seen")}`}
				}
			}
			parent := &tfAttr{Name: "agg", Kind: "SingleNested", Required: true, Attributes: fields}
			s := testSynth(t, "")
			s.defaultChecks = true
			config, checks, err := s.attrs([]*tfAttr{parent}, "", "", accMinimal, true)
			if err != nil {
				t.Fatal(err)
			}
			checked := slices.ContainsFunc(checks, func(c accCheck) bool { return c.Path == "agg.observation" && c.Value == "seen" })
			if checked != test.want {
				t.Errorf("type %s: the check of the default is %t, want %t:\n%s\n%+v", test.first, checked, test.want, config, checks)
			}
		})
	}
}
