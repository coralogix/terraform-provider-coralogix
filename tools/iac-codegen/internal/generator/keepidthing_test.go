package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/source"
)

// keepIDThingAccessor gives the copy of the synthetic provider the client accessor of the KeepIDThing
// service. A copy takes it, not the shared testdata/provider, so that no existing test input changes.
const keepIDThingAccessor = `package clientset

import "example.com/iac-test-sdk/go/openapi/gen/keep_id_things_service"

func (c *ClientSet) KeepIDThings() *keep_id_things_service.KeepIDThingsServiceAPIService {
	return &keep_id_things_service.KeepIDThingsServiceAPIService{}
}
`

func generateKeepIDThing(t *testing.T) (string, source.Input, error) {
	t.Helper()
	spec, err := os.ReadFile(filepath.Join("testdata", "keepidthing.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	input, loadDir := copiedSyntheticInput(t)
	if err := os.WriteFile(filepath.Join(loadDir, "internal", "clientset", "keepidthings.go"), []byte(keepIDThingAccessor), 0o644); err != nil {
		t.Fatal(err)
	}
	input.OpenAPI = spec
	out := filepath.Join(t.TempDir(), "keepidthing")
	return out, input, generateFromInput(Options{Resource: "KeepIDThing", OutputDir: out}, input, loadDir)
}

// A new resource whose list and set items carry a server-assigned id that Update takes back. The id
// is computed and has no plan modifier. Expand sends the stored id of the item with the same values.
func TestGoldenOutputKeepIDThing(t *testing.T) {
	out, input, err := generateKeepIDThing(t)
	if err != nil {
		t.Fatal(err)
	}
	golden := filepath.Join("testdata", "golden", "keepidthing")
	if *updateGolden {
		if err := os.RemoveAll(golden); err != nil {
			t.Fatal(err)
		}
		if err := copyDirectory(out, golden); err != nil {
			t.Fatal(err)
		}
	}
	if diff := compareDirectories(golden, out); diff != "" {
		t.Fatalf("golden output differs; run go test ./internal/generator -run TestGoldenOutputKeepIDThing -update:\n%s", diff)
	}
	schema := readGenerated(t, out, "schema.go")
	if n := len(computedLine.FindAllString(schema, -1)); n < 4 {
		t.Errorf("schema.go has %d computed attributes, want the id and the four item ids", n)
	}
	if strings.Contains(schema, "UseStateForUnknown") && strings.Count(schema, "UseStateForUnknown") != 1 {
		t.Error("an item id has a plan modifier: it would echo the id of another item after a change")
	}
	semantics, err := os.ReadFile(filepath.Join("testdata", "keepidthing_semantics_test.go"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(out, "semantics_test.go"), semantics, 0o644); err != nil {
		t.Fatal(err)
	}
	compileGenerated(t, out, input)
}

// The generator keeps only a string item id. An integer id is refused with a message that says so,
// not rendered as code that fails to compile.
func TestKeepIDThingRefusesAnIntegerItemID(t *testing.T) {
	spec, err := os.ReadFile(filepath.Join("testdata", "keepidthing.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	text := strings.NewReplacer(
		"id: {type: string, description: The server-assigned identifier of the entry.}", "id: {type: integer, format: int64, description: The server-assigned identifier of the entry.}",
		"id: {type: string, description: The identifier of a stored entry. Send it to keep the entry. An entry without an id is new.}", "id: {type: integer, format: int64, description: The identifier of a stored entry. Send it to keep the entry. An entry without an id is new.}",
	).Replace(string(spec))
	input, loadDir := copiedSyntheticInput(t)
	if err := os.WriteFile(filepath.Join(loadDir, "internal", "clientset", "keepidthings.go"), []byte(keepIDThingAccessor), 0o644); err != nil {
		t.Fatal(err)
	}
	input.OpenAPI = []byte(text)
	err = generateFromInput(Options{Resource: "KeepIDThing", OutputDir: filepath.Join(t.TempDir(), "out")}, input, loadDir)
	if err == nil {
		t.Fatal("an integer item id is accepted")
	}
	if !strings.Contains(err.Error(), "keeps only a string item id") {
		t.Fatalf("the error does not name the reason: %v", err)
	}
}
