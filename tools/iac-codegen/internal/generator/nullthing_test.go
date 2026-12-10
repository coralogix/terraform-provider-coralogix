package generator

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/manifest"
	"github.com/coralogix/coralogix-management-sdk/iac/model"
	"github.com/coralogix/coralogix-management-sdk/iac/source"
)

// nullThingInput is the synthetic provider with the service of the NullThing fixture. The shared
// testdata does not change: the test adds the service to a copy.
func nullThingInput(t *testing.T) (source.Input, string) {
	t.Helper()
	spec, err := os.ReadFile(filepath.Join("testdata", "nullthing.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	input, loadDir := copiedSyntheticInput(t)
	input.OpenAPI = spec
	sdk, err := os.ReadFile(filepath.Join("testdata", "nullthing-sdk", "null_thing.go"))
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(input.SDKDir, "go", "openapi", "gen", "null_things_service")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "null_thing.go"), sdk, 0o644); err != nil {
		t.Fatal(err)
	}
	clientset := filepath.Join(input.ModuleRoot, "internal", "clientset", "clientset.go")
	text, err := os.ReadFile(clientset)
	if err != nil {
		t.Fatal(err)
	}
	edited := replaceOnce(t, string(text), "import (\n", "import (\n\t\"example.com/iac-test-sdk/go/openapi/gen/null_things_service\"\n")
	edited += "\nfunc (c *ClientSet) NullThings() *null_things_service.NullThingsServiceAPIService { return nil }\n"
	if err := os.WriteFile(clientset, []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}
	return input, loadDir
}

func generateNullThing(t *testing.T, overridesFile string) (string, error) {
	t.Helper()
	input, loadDir := nullThingInput(t)
	out := filepath.Join(t.TempDir(), "nullthing")
	options := Options{Resource: "NullThing", OutputDir: out, OverridesPath: overridesFile}
	return out, generateFromInput(options, input, loadDir)
}

// The golden output of a released resource whose list of targets reads as null when the thing has
// its own priority or its own limits (readNullWhenSet).
func TestGoldenOutputNullThing(t *testing.T) {
	out, err := generateNullThing(t, filepath.Join("testdata", "nullthing-overrides.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	golden := filepath.Join("testdata", "golden", "nullthing")
	if *updateGolden {
		if err := os.RemoveAll(golden); err != nil {
			t.Fatal(err)
		}
		if err := copyDirectory(out, golden); err != nil {
			t.Fatal(err)
		}
	}
	if diff := compareDirectories(golden, out); diff != "" {
		t.Fatalf("golden output differs; run go test ./internal/generator -run TestGoldenOutputNullThing -update:\n%s", diff)
	}
	convert := readGenerated(t, out, "convert.go")
	for _, want := range []string{
		"readNullWhenSet",
		"!out.Priority.IsNull() || out.Limits != nil",
		"out.Targets = types.ListNull(",
	} {
		if !strings.Contains(convert, want) {
			t.Errorf("convert.go does not contain %q", want)
		}
	}
}

// The generated read runs: the targets read as null when the thing has a priority or limits.
func TestNullThingRuntimeSemantics(t *testing.T) {
	input, loadDir := nullThingInput(t)
	out := filepath.Join(t.TempDir(), "nullthing")
	options := Options{Resource: "NullThing", OutputDir: out, OverridesPath: filepath.Join("testdata", "nullthing-overrides.yaml")}
	if err := generateFromInput(options, input, loadDir); err != nil {
		t.Fatal(err)
	}
	semantics, err := os.ReadFile(filepath.Join("testdata", "nullthing_semantics_test.go"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(out, "semantics_test.go"), semantics, 0o644); err != nil {
		t.Fatal(err)
	}
	compileGenerated(t, out, input)
}

// A readNullWhenSet line on a field that is no list of objects, or one that names no attribute of the
// object, is an error.
func TestReadNullWhenSetIsChecked(t *testing.T) {
	overrides, err := os.ReadFile(filepath.Join("testdata", "nullthing-overrides.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	for name, test := range map[string]struct{ old, replacement, want string }{
		"an unknown sibling": {"[priority, limits]", "[priority, nothing]", "no other attribute"},
		"itself":             {"[priority, limits]", "[targets]", "no other attribute"},
		"a bad name":         {"[priority, limits]", "[Priority]", "not a Terraform attribute name"},
		"not a list":         {"targets: {readNullWhenSet: [priority, limits]}", "limits: {readNullWhenSet: [priority]}", "needs a list or set of objects"},
	} {
		t.Run(name, func(t *testing.T) {
			text := strings.Replace(string(overrides), test.old, test.replacement, 1)
			path := filepath.Join(t.TempDir(), "overrides.yaml")
			if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
			_, err := generateNullThing(t, path)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("got the error %v, want one with %q", err, test.want)
			}
		})
	}
}

// The manifest of the resource says that the targets read as missing when the priority or the limits
// hold a value (absentWhenSet), with no hook to refuse it.
func TestManifestNullThing(t *testing.T) {
	spec, err := os.ReadFile(filepath.Join("testdata", "nullthing.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	file, err := readOverrides(filepath.Join("testdata", "nullthing-overrides.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	validated, err := validateOpenAPIWith(spec, "NullThing", model.OperationIDs{}, "example.com/iac-test-sdk", providerModulePath, file)
	if err != nil {
		t.Fatal(err)
	}
	result, err := manifestFor(validated.resource, validated.refs, validated.overrides, nil)
	if err != nil {
		t.Fatal(err)
	}
	if result.Manifest == nil {
		t.Fatalf("no manifest: %s", result.Report.Text("manifest"))
	}
	got, err := manifest.Write(result.Manifest)
	if err != nil {
		t.Fatal(err)
	}
	golden := filepath.Join("testdata", "golden", "nullthing-manifest.json")
	if *updateGolden {
		if err := os.WriteFile(golden, got, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("the manifest differs from %s; run go test ./internal/generator -run TestManifestNullThing -update:\n%s", golden, got)
	}
	if !strings.Contains(string(got), `"absentWhenSet"`) {
		t.Fatalf("the manifest has no absentWhenSet:\n%s", got)
	}
}
