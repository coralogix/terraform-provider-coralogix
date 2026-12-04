package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/source"
)

// putIDThingAccessor gives the copy of the synthetic provider the client accessor of the PutIDThing
// service. A copy takes it, not the shared testdata/provider, so that no existing test input changes.
const putIDThingAccessor = `package clientset

import "example.com/iac-test-sdk/go/openapi/gen/put_id_things_service"

func (c *ClientSet) PutIDThings() *put_id_things_service.PutIDThingsServiceAPIService {
	return &put_id_things_service.PutIDThingsServiceAPIService{}
}
`

func generatePutIDThing(t *testing.T) (string, source.Input, error) {
	t.Helper()
	spec, err := os.ReadFile(filepath.Join("testdata", "putidthing.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	input, loadDir := copiedSyntheticInput(t)
	if err := os.WriteFile(filepath.Join(loadDir, "internal", "clientset", "putidthings.go"), []byte(putIDThingAccessor), 0o644); err != nil {
		t.Fatal(err)
	}
	input.OpenAPI = spec
	out := filepath.Join(t.TempDir(), "putidthing")
	return out, input, generateFromInput(Options{Resource: "PutIDThing", OutputDir: out}, input, loadDir)
}

// A new resource that a PUT replaces, whose list and set items carry an id that the server assigns,
// a string, an int64, or an int32. The Replace template sends the stored id of the item with the same
// values, as the mask template does.
func TestGoldenOutputPutIDThing(t *testing.T) {
	out, input, err := generatePutIDThing(t)
	if err != nil {
		t.Fatal(err)
	}
	golden := filepath.Join("testdata", "golden", "putidthing")
	if *updateGolden {
		if err := os.RemoveAll(golden); err != nil {
			t.Fatal(err)
		}
		if err := copyDirectory(out, golden); err != nil {
			t.Fatal(err)
		}
	}
	if diff := compareDirectories(golden, out); diff != "" {
		t.Fatalf("golden output differs; run go test ./internal/generator -run TestGoldenOutputPutIDThing -update:\n%s", diff)
	}
	replace := readGenerated(t, out, "replace.go")
	if !strings.Contains(replace, "withStoredState(ctx, state)") {
		t.Errorf("replace.go does not put the stored state in the context of expand:\n%s", replace)
	}
	if _, err := os.Stat(filepath.Join(out, "mask.go")); err == nil {
		t.Error("a PUT resource has an update mask file")
	}
	semantics, err := os.ReadFile(filepath.Join("testdata", "putidthing_semantics_test.go"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(out, "semantics_test.go"), semantics, 0o644); err != nil {
		t.Fatal(err)
	}
	compileGenerated(t, out, input)
}
