package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The groups of the group set fixture are a set. The response declares the default of the interval of
// a group, and requires it: the released shape. This test lets the response leave the interval out,
// as the contract does for a field that a new API version adds to an item of a set.
func generateGroupSetWithOmittedDefault(t *testing.T, optionalInResponse bool) string {
	t.Helper()
	return generateGroupSetWithOverrides(t, optionalInResponse, func(s string) string { return s })
}

// generateGroupSetWithOverrides edits the overrides file of the fixture before it generates.
func generateGroupSetWithOverrides(t *testing.T, optionalInResponse bool, edit func(string) string) string {
	t.Helper()
	spec, err := os.ReadFile(filepath.Join("testdata", "groupsetthing.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(spec)
	if optionalInResponse {
		text = replaceOnce(t, text, "      required: [name, interval, limit, items]\n", "      required: [name, limit, items]\n")
	}
	input, loadDir := syntheticInput(t)
	input.OpenAPI = []byte(text)
	out := filepath.Join(t.TempDir(), "groupsetthing")
	overrides, err := os.ReadFile(filepath.Join("testdata", "groupsetthing-overrides.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	overridesPath := filepath.Join(t.TempDir(), "overrides.yaml")
	if err := os.WriteFile(overridesPath, []byte(edit(string(overrides))), 0o644); err != nil {
		t.Fatal(err)
	}
	options := Options{Resource: "GroupSetThing", OutputDir: out, OverridesPath: overridesPath,
		AcceptancePath: filepath.Join("testdata", "groupsetdefault-acceptance.yaml")}
	if err := generateFromInput(options, input, loadDir); err != nil {
		t.Fatalf("generate: %v", err)
	}
	return out
}

// A server default inside a set item that the response does not require is generated, with no
// override line. The default modifier reads the plan, and the set match of flatten treats the
// declared default as equal to a missing value, and an unknown plan value as equal to any value.
func TestSetItemDefaultThatTheResponseOmitsIsGenerated(t *testing.T) {
	out := generateGroupSetWithOmittedDefault(t, true)
	schema := readGenerated(t, out, "schema.go")
	if !strings.Contains(schema, "serverDefaultModifier{value: types.Int64Value(60), fromPlan: true}") {
		t.Errorf("schema.go has no plan-reading server default for the interval:\n%s", schema)
	}
	convert := readGenerated(t, out, "convert.go")
	for _, want := range []string{
		"var omittedSetDefaults = map[string]attr.Value{\n\t\"groups.interval\": types.Int64Value(60),\n}",
		"func matchesPrior(at string, v, p attr.Value) bool {",
		"matchesPrior(at, child, twin)",
	} {
		if !strings.Contains(convert, want) {
			t.Errorf("convert.go lacks %q", want)
		}
	}
	// The limit is required by the response, so it needs no match rule.
	start := strings.Index(convert, "var omittedSetDefaults")
	if block := convert[start : start+strings.Index(convert[start:], "}\n")]; strings.Contains(block, "groups.limit") {
		t.Errorf("the limit, which the response requires, is in omittedSetDefaults:\n%s", block)
	}
}

// The released shape, a response that requires the default, gets no new code.
func TestSetItemDefaultThatTheResponseRequiresGetsNoMatchRule(t *testing.T) {
	out := generateGroupSetWithOmittedDefault(t, false)
	if convert := readGenerated(t, out, "convert.go"); strings.Contains(convert, "omittedSetDefaults") {
		t.Error("convert.go has a match rule for a default that the response requires")
	}
}

// The generated Go code runs: see testdata/groupsetdefault_semantics_test.go.
func TestSetItemDefaultThatTheResponseOmitsRuns(t *testing.T) {
	input, _ := syntheticInput(t)
	out := generateGroupSetWithOmittedDefault(t, true)
	semantics, err := os.ReadFile(filepath.Join("testdata", "groupsetdefault_semantics_test.go"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(out, "semantics_test.go"), semantics, 0o644); err != nil {
		t.Fatal(err)
	}
	compileGenerated(t, out, input)
}

// The generated acceptance test sets the field of a set item with the declared default, then with
// another value, and leaves it out of a minimal config where the set is required.
func TestSetItemDefaultThatTheResponseOmitsIsInTheAcceptanceConfigs(t *testing.T) {
	out := generateGroupSetWithOverrides(t, true, func(overrides string) string {
		return replaceOnce(t, overrides, "groups: {collection: set, computed: true, useStateForUnknown: true}", "groups: {collection: set, required: true}")
	})
	configs := accConfigs(t, readGenerated(t, out, "acceptance_test.go"))
	if !strings.Contains(configs["fullConfig"], "interval = 60\n") {
		t.Errorf("the full config does not set the declared default:\n%s", configs["fullConfig"])
	}
	if updated := configs["updatedConfig"]; !setsField(updated, "interval") || strings.Contains(updated, "interval = 60\n") {
		t.Errorf("the updated config does not set another value:\n%s", updated)
	}
	minimal := configs["minimalConfig"]
	if !strings.Contains(minimal, "groups = [") || setsField(minimal, "interval") {
		t.Errorf("the minimal config does not hold a group that leaves the interval out:\n%s", minimal)
	}
}

// A set item with an implicit zero default, a scalar without presence, works with keepUnsetComputedState.
// A declared default in a set item is still refused with it, see TestKeepUnsetComputedStateRefusesAServerDefaultInASet.
func TestKeepUnsetComputedStateAcceptsAnImplicitDefaultInASet(t *testing.T) {
	spec, err := os.ReadFile(filepath.Join("testdata", "groupsetthing.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	text := strings.ReplaceAll(string(spec), "interval: {type: integer, format: int64, minimum: 60, default: 60, x-coralogix-presence: true}", "interval: {type: integer, format: int64, minimum: 60}")
	text = strings.ReplaceAll(text, `limit: {type: string, pattern: "^[0-9]+$", minLength: 1, maxLength: 20, default: "0", x-coralogix-presence: true}`, `limit: {type: string, pattern: "^[0-9]+$", minLength: 1, maxLength: 20}`)
	text = strings.Replace(text, "required: [name, interval, limit, items]", "required: [name, items]", 1)
	input, loadDir := syntheticInput(t)
	input.OpenAPI = []byte(text)
	overrides, err := os.ReadFile(filepath.Join("testdata", "groupsetthing-overrides.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "overrides.yaml")
	if err := os.WriteFile(path, []byte("keepUnsetComputedState: true\n"+string(overrides)), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "out")
	if err := generateFromInput(Options{Resource: "GroupSetThing", OutputDir: out, OverridesPath: path}, input, loadDir); err != nil {
		t.Fatalf("generate: %v", err)
	}
	equality := readGenerated(t, out, "equality.go")
	if !strings.Contains(equality, "resetsToDefault[attributeKey(p)]") {
		t.Errorf("equality.go does not skip the attributes with a server default:\n%s", equality)
	}
	compileGenerated(t, out, input)
}
