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
	if n := len(computedLine.FindAllString(schema, -1)); n != 5 {
		t.Errorf("schema.go has %d computed attributes, want the resource id and the four item ids", n)
	}
	if n := strings.Count(schema, "PlanModifiers:"); n != 1 {
		t.Errorf("schema.go has %d plan modifiers, want one, on the resource id: an item id with a modifier would keep the id of another item after a change", n)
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

// An item id that Update sends back may be a string, an int32, or an int64. The check of the iac
// module refuses a float id with its reason, so the generator never renders code for it.
func TestKeepIDThingRefusesAFloatItemID(t *testing.T) {
	spec, err := os.ReadFile(filepath.Join("testdata", "keepidthing.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	text := strings.NewReplacer(
		"id: {type: string, description: The server-assigned identifier of the entry.}", "id: {type: number, format: double, description: The server-assigned identifier of the entry.}",
		"id: {type: string, description: The identifier of a stored entry. Send it to keep the entry. An entry without an id is new.}", "id: {type: number, format: double, description: The identifier of a stored entry. Send it to keep the entry. An entry without an id is new.}",
	).Replace(string(spec))
	err = generateKeepIDThingText(t, text)
	if err == nil {
		t.Fatal("a float item id is accepted")
	}
	if !strings.Contains(err.Error(), "FIELD_ECHO_ON_UPDATE_UNSUPPORTED") || !strings.Contains(err.Error(), "not a string or an integer") {
		t.Fatalf("the error does not name the reason: %v", err)
	}
}

// The collection of the items with an id is inside a list item: the stored member of a planned member
// cannot be found there, so the generator refuses the id instead of leaving the description false.
func TestKeepIDThingRefusesAnItemIDInsideAListItem(t *testing.T) {
	spec, err := os.ReadFile(filepath.Join("testdata", "keepidthing.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	text := strings.Replace(string(spec), "    UpdateKeepIDThingMember:\n      type: object\n      required: [name]\n      properties:\n",
		"    UpdateKeepIDThingMember:\n      type: object\n      required: [name]\n      properties:\n        id: {type: string, description: The identifier of a stored member. Send it to keep the member. A member without an id is new.}\n", 1)
	if text == string(spec) {
		t.Fatal("the member component was not found")
	}
	err = generateKeepIDThingText(t, text)
	if err == nil || !strings.Contains(err.Error(), "inside a list, set, or map item") {
		t.Fatalf("an item id inside a list item is not refused with its reason: %v", err)
	}
}

// generateKeepIDThingText generates the KeepIDThing resource from spec text.
func generateKeepIDThingText(t *testing.T, text string) error {
	t.Helper()
	input, loadDir := copiedSyntheticInput(t)
	if err := os.WriteFile(filepath.Join(loadDir, "internal", "clientset", "keepidthings.go"), []byte(keepIDThingAccessor), 0o644); err != nil {
		t.Fatal(err)
	}
	input.OpenAPI = []byte(text)
	return generateFromInput(Options{Resource: "KeepIDThing", OutputDir: filepath.Join(t.TempDir(), "out")}, input, loadDir)
}

// An item has one id that Update sends back. A second one would stay unknown and never be sent, so
// the generator refuses it instead of dropping it.
func TestKeepIDThingRefusesASecondItemID(t *testing.T) {
	spec, err := os.ReadFile(filepath.Join("testdata", "keepidthing.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	text := strings.NewReplacer(
		"        id: {type: string, description: The server-assigned identifier of the entry.}\n",
		"        id: {type: string, description: The server-assigned identifier of the entry.}\n        code: {type: string, description: A second server-assigned identifier.}\n",
		"        id: {type: string, description: The identifier of a stored entry. Send it to keep the entry. An entry without an id is new.}\n",
		"        id: {type: string, description: The identifier of a stored entry. Send it to keep the entry. An entry without an id is new.}\n        code: {type: string, description: A second identifier.}\n",
	).Replace(string(spec))
	text = strings.Replace(text, "    KeepIDThingEntry:\n      type: object\n      required: [id, name]", "    KeepIDThingEntry:\n      type: object\n      required: [id, name, code]", 1)
	input, loadDir := copiedSyntheticInput(t)
	if err := os.WriteFile(filepath.Join(loadDir, "internal", "clientset", "keepidthings.go"), []byte(keepIDThingAccessor), 0o644); err != nil {
		t.Fatal(err)
	}
	input.OpenAPI = []byte(text)
	err = generateFromInput(Options{Resource: "KeepIDThing", OutputDir: filepath.Join(t.TempDir(), "out")}, input, loadDir)
	if err == nil || !strings.Contains(err.Error(), "more than one id that Update sends back") {
		t.Fatalf("a second item id is not refused with its reason: %v", err)
	}
}
