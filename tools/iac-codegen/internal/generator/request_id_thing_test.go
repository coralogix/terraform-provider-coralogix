package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/source"
)

// requestIDInput is a copy of the synthetic input whose client set also has the service of the
// requestidthing contract. The copy gets the accessor from a new file, so the shared client set stays as it is.
func requestIDInput(t *testing.T) (source.Input, string) {
	t.Helper()
	input, loadDir := copiedSyntheticInput(t)
	accessor := `package clientset

import "example.com/iac-test-sdk/go/openapi/gen/request_id_things_service"

var requestIDService = &request_id_things_service.RequestIdThingsServiceAPIService{}

func (c *ClientSet) RequestIdThings() *request_id_things_service.RequestIdThingsServiceAPIService {
	return requestIDService
}
`
	if err := os.WriteFile(filepath.Join(loadDir, "internal", "clientset", "request_id.go"), []byte(accessor), 0o644); err != nil {
		t.Fatal(err)
	}
	return input, loadDir
}

func generateRequestIDThing(t *testing.T) (string, source.Input) {
	t.Helper()
	spec, err := os.ReadFile(filepath.Join("testdata", "requestidthing.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	input, loadDir := requestIDInput(t)
	input.OpenAPI = spec
	out := filepath.Join(t.TempDir(), "requestidthing")
	options := Options{Resource: "RequestIdThing", OutputDir: out, OverridesPath: filepath.Join("testdata", "requestidthing-overrides.yaml")}
	if err := generateFromInput(options, input, loadDir); err != nil {
		t.Fatal(err)
	}
	return out, input
}

// The golden output of a released resource whose Create body has an idempotency key. The generated
// Create sends a new key with each call. Nothing in the overrides names the key.
func TestGoldenOutputRequestIDThing(t *testing.T) {
	out, _ := generateRequestIDThing(t)
	golden := filepath.Join("testdata", "golden", "requestidthing")
	if *updateGolden {
		if err := os.RemoveAll(golden); err != nil {
			t.Fatal(err)
		}
		if err := copyDirectory(out, golden); err != nil {
			t.Fatal(err)
		}
	}
	if diff := compareDirectories(golden, out); diff != "" {
		t.Fatalf("golden output differs; run go test ./internal/generator -run TestGoldenOutputRequestIDThing -update:\n%s", diff)
	}
}

// The key is no attribute of the resource.
func TestRequestIDThingHasNoAttributeForTheKey(t *testing.T) {
	out, _ := generateRequestIDThing(t)
	schema, err := os.ReadFile(filepath.Join(out, "schema.go"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.ToLower(string(schema)), "request_id") {
		t.Fatal("the schema has an attribute for the idempotency key")
	}
}

// The generated Create runs: each call sends a new key, a repeat after a transient error sends the
// same key, and an error that a repeat cannot fix is not repeated.
func TestRequestIDThingRuntimeSemantics(t *testing.T) {
	out, input := generateRequestIDThing(t)
	semantics, err := os.ReadFile(filepath.Join("testdata", "requestidthing_semantics_test.go"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(out, "semantics_test.go"), semantics, 0o644); err != nil {
		t.Fatal(err)
	}
	compileGenerated(t, out, input)
}
