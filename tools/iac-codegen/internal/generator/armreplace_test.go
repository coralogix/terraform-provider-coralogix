package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The golden output of replaceOnArmChange: each arm of the top-level oneOf of the storage singleton
// takes armReplaceModifier, so a plan that selects another arm replaces the resource.
func TestGoldenOutputArmReplace(t *testing.T) {
	out := generateArmReplaceThing(t, filepath.Join("testdata", "armreplace-overrides.yaml"))
	golden := filepath.Join("testdata", "golden", "armreplacething")
	if *updateGolden {
		if err := os.RemoveAll(golden); err != nil {
			t.Fatal(err)
		}
		if err := copyDirectory(out, golden); err != nil {
			t.Fatal(err)
		}
	}
	if diff := compareDirectories(golden, out); diff != "" {
		t.Fatalf("golden output differs; run go test ./internal/generator -run TestGoldenOutputArmReplace -update:\n%s", diff)
	}
}

// Another arm replaces the resource, and a change inside the selected arm, create, and an unknown
// arm replace nothing.
func TestArmReplaceRuntimeSemantics(t *testing.T) {
	input, _ := syntheticInput(t)
	out := generateArmReplaceThing(t, filepath.Join("testdata", "armreplace-overrides.yaml"))
	semantics, err := os.ReadFile(filepath.Join("testdata", "armreplace_semantics_test.go"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(out, "semantics_test.go"), semantics, 0o644); err != nil {
		t.Fatal(err)
	}
	compileGenerated(t, out, input)
}

// replaceOnArmChange needs a oneOf at the top level of the resource.
func TestArmReplaceNeedsATopLevelOneOf(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "switch-overrides.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	overrides := filepath.Join(t.TempDir(), "behavior-overrides.yaml")
	if err := os.WriteFile(overrides, []byte(string(data)+"replaceOnArmChange: true\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	err = Check(CheckOptions{Resource: "SwitchConfig", OpenAPIPath: filepath.Join("testdata", "switch.yaml"), OverridesPath: overrides})
	if err == nil || !strings.Contains(err.Error(), "replaceOnArmChange: the resource has no oneOf at the top level") {
		t.Fatalf("check = %v, want the error that the resource has no top-level oneOf", err)
	}
}

func generateArmReplaceThing(t *testing.T, overrides string) string {
	t.Helper()
	spec, err := os.ReadFile(filepath.Join("testdata", "storage.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	input, loadDir := syntheticInput(t)
	input.OpenAPI = spec
	out := filepath.Join(t.TempDir(), "armreplacething")
	options := Options{Resource: "StorageConfig", OutputDir: out, OverridesPath: overrides}
	if err := generateFromInput(options, input, loadDir); err != nil {
		t.Fatal(err)
	}
	return out
}
