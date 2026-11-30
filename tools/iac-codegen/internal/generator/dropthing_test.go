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

// dropThingInput is the synthetic provider with the service of the DropThing fixture. The shared
// testdata does not change: the test adds the service to a copy.
func dropThingInput(t *testing.T) (source.Input, string) {
	t.Helper()
	spec, err := os.ReadFile(filepath.Join("testdata", "dropthing.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	input, loadDir := copiedSyntheticInput(t)
	input.OpenAPI = spec
	sdk, err := os.ReadFile(filepath.Join("testdata", "dropthing-sdk", "drop_thing.go"))
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(input.SDKDir, "go", "openapi", "gen", "drop_things_service")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "drop_thing.go"), sdk, 0o644); err != nil {
		t.Fatal(err)
	}
	clientset := filepath.Join(input.ModuleRoot, "internal", "clientset", "clientset.go")
	text, err := os.ReadFile(clientset)
	if err != nil {
		t.Fatal(err)
	}
	edited := replaceOnce(t, string(text), "import (\n", "import (\n\t\"example.com/iac-test-sdk/go/openapi/gen/drop_things_service\"\n")
	edited += "\nfunc (c *ClientSet) DropThings() *drop_things_service.DropThingsServiceAPIService { return nil }\n"
	if err := os.WriteFile(clientset, []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}
	return input, loadDir
}

func generateDropThing(t *testing.T, overridesFile string) (string, error) {
	t.Helper()
	input, loadDir := dropThingInput(t)
	out := filepath.Join(t.TempDir(), "dropthing")
	options := Options{Resource: "DropThing", OutputDir: out, OverridesPath: overridesFile}
	return out, generateFromInput(options, input, loadDir)
}

// The golden output of a released resource that keeps the items of its list that the API manages out
// of its state (dropItemWhen), and reads an unspecified or a missing enum value as another value
// (readZeroAs).
func TestGoldenOutputDropThing(t *testing.T) {
	out, err := generateDropThing(t, filepath.Join("testdata", "dropthing-overrides.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	golden := filepath.Join("testdata", "golden", "dropthing")
	if *updateGolden {
		if err := os.RemoveAll(golden); err != nil {
			t.Fatal(err)
		}
		if err := copyDirectory(out, golden); err != nil {
			t.Fatal(err)
		}
	}
	if diff := compareDirectories(golden, out); diff != "" {
		t.Fatalf("golden output differs; run go test ./internal/generator -run TestGoldenOutputDropThing -update:\n%s", diff)
	}
	convert := readGenerated(t, out, "convert.go")
	for _, want := range []string{
		"if v.Items[i].Managed != nil && *v.Items[i].Managed {",
		`DropMode("DROP_MODE_UNSPECIFIED"): "fast"`,
		`out.Mode = types.StringValue("fast")`,
	} {
		if !strings.Contains(convert, want) {
			t.Errorf("convert.go does not contain %q", want)
		}
	}
}

// The generated read runs: it drops the managed items and reads an unspecified or a missing mode as fast.
func TestDropThingRuntimeSemantics(t *testing.T) {
	input, loadDir := dropThingInput(t)
	out := filepath.Join(t.TempDir(), "dropthing")
	options := Options{Resource: "DropThing", OutputDir: out, OverridesPath: filepath.Join("testdata", "dropthing-overrides.yaml")}
	if err := generateFromInput(options, input, loadDir); err != nil {
		t.Fatal(err)
	}
	semantics, err := os.ReadFile(filepath.Join("testdata", "dropthing_semantics_test.go"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(out, "semantics_test.go"), semantics, 0o644); err != nil {
		t.Fatal(err)
	}
	compileGenerated(t, out, input)
}

// The manifest of the resource says the same: the item filter, and the mode that a read shows.
func TestManifestDropThing(t *testing.T) {
	spec, err := os.ReadFile(filepath.Join("testdata", "dropthing.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	file, err := readOverrides(filepath.Join("testdata", "dropthing-overrides.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	validated, err := validateOpenAPIWith(spec, "DropThing", model.OperationIDs{}, "example.com/iac-test-sdk", providerModulePath, file)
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
	golden := filepath.Join("testdata", "golden", "dropthing-manifest.json")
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
		t.Fatalf("the manifest differs from %s; run go test ./internal/generator -run TestManifestDropThing -update:\n%s", golden, got)
	}
}

// A dropItemWhen line that no list uses, and one that is not on a skipped field, are errors.
func TestDropItemWhenIsChecked(t *testing.T) {
	overrides, err := os.ReadFile(filepath.Join("testdata", "dropthing-overrides.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	for name, test := range map[string]struct{ old, replacement, want string }{
		"without skip":   {"managed: {skip: true, dropItemWhen: true}", "managed: {dropItemWhen: true}", "dropItemWhen needs skip"},
		"a wrong type":   {"dropItemWhen: true", "dropItemWhen: yes-please", "the field is a Bool"},
		"an empty value": {"dropItemWhen: true", `dropItemWhen: ""`, "non-empty string"},
	} {
		t.Run(name, func(t *testing.T) {
			text := strings.Replace(string(overrides), test.old, test.replacement, 1)
			path := filepath.Join(t.TempDir(), "overrides.yaml")
			if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
			_, err := generateDropThing(t, path)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("got the error %v, want one with %q", err, test.want)
			}
		})
	}
}
