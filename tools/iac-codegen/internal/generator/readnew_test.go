package generator

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// generateReadNew generates a fixture resource with readNewValues added to its behavior-overrides
// file. The fixture without the key keeps its golden output.
func generateReadNew(t *testing.T, spec, overridesFile, resource, dir string, replace ...string) string {
	t.Helper()
	openAPI, err := os.ReadFile(filepath.Join("testdata", spec))
	if err != nil {
		t.Fatal(err)
	}
	base, err := os.ReadFile(filepath.Join("testdata", overridesFile))
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i+1 < len(replace); i += 2 {
		if !bytes.Contains(base, []byte(replace[i])) {
			t.Fatalf("%s has no %q", overridesFile, replace[i])
		}
		base = bytes.Replace(base, []byte(replace[i]), []byte(replace[i+1]), 1)
	}
	path := filepath.Join(t.TempDir(), "behavior-overrides.yaml")
	if err := os.WriteFile(path, append(base, []byte("\nreadNewValues: true\n")...), 0o644); err != nil {
		t.Fatal(err)
	}
	input, loadDir := syntheticInput(t)
	input.OpenAPI = openAPI
	out := filepath.Join(t.TempDir(), dir)
	options := Options{Resource: resource, OutputDir: out, OverridesPath: path}
	if err := generateFromInput(options, input, loadDir); err != nil {
		t.Fatal(err)
	}
	return out
}

// runReadNewSemantics generates a fixture with readNewValues and runs the semantics file, a test
// of the generated package, against it.
func runReadNewSemantics(t *testing.T, spec, overridesFile, resource, dir, semanticsFile string, replace ...string) string {
	t.Helper()
	input, _ := syntheticInput(t)
	out := generateReadNew(t, spec, overridesFile, resource, dir, replace...)
	semantics, err := os.ReadFile(filepath.Join("testdata", semanticsFile))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(out, "readnew_semantics_test.go"), semantics, 0o644); err != nil {
		t.Fatal(err)
	}
	compileGenerated(t, out, input)
	return out
}

// An enum value newer than the provider reads with a warning, in its plain spelling or as
// readRejectedAs states, and a rejected value still fails the read.
func TestReadNewValuesReadsANewEnumValue(t *testing.T) {
	runReadNewSemantics(t, "wrapthing.yaml", "wrapthing-overrides.yaml", "WrapThing", "wrapthing", "readnew_wrapthing_semantics_test.go")
}

// A set of an enum reads a new value as one more element, with a warning.
func TestReadNewValuesReadsANewEnumValueInASet(t *testing.T) {
	runReadNewSemantics(t, "echoed.yaml", "echoed-overrides.yaml", "EchoThing", "echothing", "readnew_echothing_semantics_test.go")
}

// A group of oneOf arms whose response has none of them reads with a warning. Two arms still fail.
func TestReadNewValuesReadsAGroupWithoutAKnownArm(t *testing.T) {
	runReadNewSemantics(t, "sharedthing.yaml", "sharedthing-overrides.yaml", "SharedThing", "sharedthing", "readnew_sharedthing_semantics_test.go")
}

// A typed object whose response has none of its arms reads with a warning.
func TestReadNewValuesReadsATypedObjectWithoutAKnownArm(t *testing.T) {
	runReadNewSemantics(t, "typedthing.yaml", "typedthing-overrides.yaml", "TypedThing", "typedthing", "readnew_typedthing_semantics_test.go")
}

// A computed enum attribute without a default plans its state value, so expand sends a new value
// back to the API. The fixture makes limits.unit such an attribute.
func TestReadNewValuesSendsANewValueOfAComputedEnumBack(t *testing.T) {
	out := runReadNewSemantics(t, "defaultthing.yaml", "defaultthing-overrides.yaml", "DefaultThing", "defaultthing",
		"readnew_defaultthing_semantics_test.go",
		"limits: {computed: true, default: {unit: never, enabled: false, window: {days: 7}}}",
		"limits: {computed: true, default: {enabled: false, window: {days: 7}}}",
		"unit: {computed: true, default: never}",
		"unit: {computed: true, useStateForUnknown: true}")
	source, err := os.ReadFile(filepath.Join(out, "convert.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(source, []byte("defaultUnitToAPI, defaultUnitToNewAPI, diags)")) {
		t.Fatal("expand of the computed unit does not send a new value back")
	}
}

// An enum attribute that is computed with a static default plans the default, not the state, so
// expand keeps the error for a value that the map lacks: a typo stays a plan error.
func TestReadNewValuesKeepsTheErrorOfAnEnumWithADefault(t *testing.T) {
	out := generateReadNew(t, "defaultthing.yaml", "defaultthing-overrides.yaml", "DefaultThing", "defaultthing")
	source, err := os.ReadFile(filepath.Join(out, "convert.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(source, []byte("defaultUnitToAPI, nil, diags)")) || bytes.Contains(source, []byte("func defaultUnitToNewAPI")) {
		t.Fatal("expand of unit, which has a default, sends a new value back")
	}
}

// A value that the configuration can write in any case takes the same path back to the API.
func TestReadNewValuesCompilesACaseInsensitiveEnum(t *testing.T) {
	input, _ := syntheticInput(t)
	out := generateReadNew(t, "parsething.yaml", "parsething-overrides.yaml", "ParseThing", "parsething")
	source, err := os.ReadFile(filepath.Join(out, "convert.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(source, []byte("func expandEnumMappedFold")) {
		t.Fatal("the fixture has no case-insensitive enum")
	}
	compileGenerated(t, out, input)
}
