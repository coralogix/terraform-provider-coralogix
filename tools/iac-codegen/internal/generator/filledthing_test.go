package generator

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
	"github.com/coralogix/coralogix-management-sdk/iac/source"
)

// computedLine matches the line that makes an attribute Computed, as gofmt aligns it.
var computedLine = regexp.MustCompile(`(?m)^\s*Computed:\s+true,$`)

// fillThingAccessor gives the copy of the synthetic provider the client accessor of the FillThing
// service. A copy takes it, not the shared testdata/provider, so that no existing test input changes.
const fillThingAccessor = `package clientset

import "example.com/iac-test-sdk/go/openapi/gen/fill_things_service"

func (c *ClientSet) FillThings() *fill_things_service.FillThingsServiceAPIService {
	return &fill_things_service.FillThingsServiceAPIService{}
}
`

func generateFillThing(t *testing.T) (string, source.Input, error) {
	t.Helper()
	spec, err := os.ReadFile(filepath.Join("testdata", "fillthing.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	return generateFillThingSpec(t, spec)
}

func generateFillThingSpec(t *testing.T, spec []byte) (string, source.Input, error) {
	t.Helper()
	input, loadDir := copiedSyntheticInput(t)
	if err := os.WriteFile(filepath.Join(loadDir, "internal", "clientset", "fillthings.go"), []byte(fillThingAccessor), 0o644); err != nil {
		t.Fatal(err)
	}
	input.OpenAPI = spec
	out := filepath.Join(t.TempDir(), "fillthing")
	return out, input, generateFromInput(Options{Resource: "FillThing", OutputDir: out}, input, loadDir)
}

// A new resource whose response requires a nested object, list, and set that Create and Update leave
// optional: the server stores a value when the request omits the field, and every Get returns it.
// The generated attribute is Optional and Computed and keeps the state value for an unknown plan
// value. The fields that the response does not require, and the fields inside a list item, stay
// plain optional. The plain object, the rules, and the retention of a rule are those fields.
func TestGoldenOutputFillThing(t *testing.T) {
	out, input, err := generateFillThing(t)
	if err != nil {
		t.Fatal(err)
	}
	golden := filepath.Join("testdata", "golden", "fillthing")
	if *updateGolden {
		if err := os.RemoveAll(golden); err != nil {
			t.Fatal(err)
		}
		if err := copyDirectory(out, golden); err != nil {
			t.Fatal(err)
		}
	}
	if diff := compareDirectories(golden, out); diff != "" {
		t.Fatalf("golden output differs; run go test ./internal/generator -run TestGoldenOutputFillThing -update:\n%s", diff)
	}
	checkFilledSchema(t, readGenerated(t, out, "schema.go"))
	model := readGenerated(t, out, "model.go")
	if !strings.Contains(model, "Retention types.Object") {
		t.Error("model.go does not hold the retention as a types.Object, which can be unknown")
	}
	semantics, err := os.ReadFile(filepath.Join("testdata", "fillthing_semantics_test.go"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(out, "semantics_test.go"), semantics, 0o644); err != nil {
		t.Fatal(err)
	}
	compileGenerated(t, out, input)
}

// attributeBlock returns the lines from the line that starts with header to the line that closes
// the attribute, the first later line with the same indentation that is "},".
func attributeBlock(t *testing.T, schema, header string) string {
	t.Helper()
	lines := strings.Split(schema, "\n")
	closer := header[:len(header)-len(strings.TrimLeft(header, "\t"))] + "},"
	for i, line := range lines {
		if line != header {
			continue
		}
		for j := i + 1; j < len(lines); j++ {
			if lines[j] == closer {
				return strings.Join(lines[i:j+1], "\n")
			}
		}
		t.Fatalf("the attribute %q is not closed", strings.TrimSpace(header))
	}
	t.Fatalf("schema.go has no attribute %q", strings.TrimSpace(header))
	return ""
}

// An arm of a oneOf group of an object is the choice of the configuration, so a response that
// requires the arm does not make it server-filled, while a sibling that is not an arm still is.
func TestServerFilledSkipsOneOfGroupArms(t *testing.T) {
	filled := func(name string) *model.Field {
		return &model.Field{
			Name:     name,
			Type:     &model.Type{Kind: model.Object},
			Behavior: model.Normal,
			Attrs:    model.Attrs{Required: true},
			Create:   &model.Attrs{},
			Update:   &model.Attrs{},
		}
	}
	arm, sibling := filled("arm"), filled("sibling")
	parent := &model.Type{
		Kind:   model.Object,
		Fields: []*model.Field{arm, sibling},
		Groups: []model.OneOfGroup{{Arms: []string{"arm", "other"}}},
	}
	markServerFilled(&model.Resource{Fields: []*model.ResourceField{{Name: "parent", Type: parent}}}, nil)
	if arm.Attrs.Computed || arm.Create.Computed || arm.Update.Computed {
		t.Error("an arm of a oneOf group is marked server-filled")
	}
	if !sibling.Attrs.Computed || !sibling.Create.Computed || !sibling.Update.Computed {
		t.Error("a field that is not an arm is not marked server-filled")
	}
}

// checkFilledSchema checks which attributes of the generated schema are server-filled.
func checkFilledSchema(t *testing.T, schema string) {
	t.Helper()
	// Each filled attribute is Optional and Computed, keeps a non-null state value, and says how to
	// change the stored value. The tab depth tells the attribute of settings from one of an item.
	for _, f := range []struct{ header, modifier string }{
		{"\t\t\t\t\t\"retention\": schema.SingleNestedAttribute{", "objectplanmodifier.UseNonNullStateForUnknown()"},
		{"\t\t\t\t\t\"tags\": schema.ListAttribute{", "listplanmodifier.UseNonNullStateForUnknown()"},
		{"\t\t\t\t\t\"modes\": schema.SetAttribute{", "setplanmodifier.UseNonNullStateForUnknown()"},
		// The window is filled in under an optional parent that the state can hold as null.
		{"\t\t\t\t\t\t\t\"window\": schema.SingleNestedAttribute{", "objectplanmodifier.UseNonNullStateForUnknown()"},
	} {
		block := attributeBlock(t, schema, f.header)
		if !computedLine.MatchString(block) {
			t.Errorf("%q is not Computed:\n%s", strings.TrimSpace(f.header), block)
		}
		for _, want := range []string{f.modifier, "the server fills in a value", "keeps the stored value"} {
			if !strings.Contains(block, want) {
				t.Errorf("%q has no %q:\n%s", strings.TrimSpace(f.header), want, block)
			}
		}
		if strings.Contains(block, ".UseStateForUnknown()") {
			t.Errorf("%q keeps a null state value, so the server cannot fill the child in under a parent added later", strings.TrimSpace(f.header))
		}
	}
	// The plain object, the advanced object itself, the rules, and the retention of a rule are not
	// filled: the response does not require them, or they are an item or inside one.
	for _, header := range []string{
		"\t\t\t\t\t\"plain\": schema.SingleNestedAttribute{",
		"\t\t\t\t\t\"advanced\": schema.SingleNestedAttribute{",
		"\t\t\t\t\t\"rules\": schema.ListNestedAttribute{",
		"\t\t\t\t\t\t\t\t\"retention\": schema.SingleNestedAttribute{",
	} {
		first := strings.SplitN(attributeBlock(t, schema, header), "\n", 3)
		if strings.Contains(first[1], "Computed") {
			t.Errorf("%q is Computed, want plain Optional", strings.TrimSpace(header))
		}
	}
}

// A field that the server fills in is refused at check time where the schema cannot keep the stored
// value, so that no contract ships a plain Optional attribute that fails the apply with "was null,
// but now ...". A field inside a list item, and a top-level field (the contract check already does),
// are such places.
func TestServerFilledRefusals(t *testing.T) {
	base, err := os.ReadFile(filepath.Join("testdata", "fillthing.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name, code, location string
		edits                [][2]string
	}{
		{
			name: "list item", code: "FIELD_SERVER_FILLED_UNSUPPORTED", location: "rules[].retention",
			// The response requires the retention of a rule, and the request components do not.
			edits: [][2]string{{"      required: [name]\n      properties:\n        name: {type: string, minLength: 1, description: The name of the rule.}\n        retention: {$ref: '#/components/schemas/FillThingRetention'}\n    FillThingRuleInput",
				"      required: [name, retention]\n      properties:\n        name: {type: string, minLength: 1, description: The name of the rule.}\n        retention: {$ref: '#/components/schemas/FillThingRetention'}\n    FillThingRuleInput"}},
		},
		{
			// FillThingAdvanced is a nested object of the settings, where its window is marked, and again
			// the item of a list. The second place must be refused although the first one marked the field.
			name: "component reused as an object and as an item", code: "FIELD_SERVER_FILLED_UNSUPPORTED", location: "settings.history[].window",
			edits: [][2]string{
				{"        rules: {type: array, items: {$ref: '#/components/schemas/FillThingRule'}, description: The rules of the thing.}\n    CreateFillThingSettings:",
					"        rules: {type: array, items: {$ref: '#/components/schemas/FillThingRule'}, description: The rules of the thing.}\n        history: {type: array, items: {$ref: '#/components/schemas/FillThingAdvanced'}, description: The history of the thing.}\n    CreateFillThingSettings:"},
				{"        rules: {type: array, items: {$ref: '#/components/schemas/FillThingRuleInput'}, description: The rules of the thing.}\n    UpdateFillThingSettings:",
					"        rules: {type: array, items: {$ref: '#/components/schemas/FillThingRuleInput'}, description: The rules of the thing.}\n        history: {type: array, items: {$ref: '#/components/schemas/CreateFillThingAdvanced'}, description: The history of the thing.}\n    UpdateFillThingSettings:"},
				{"        rules: {type: array, items: {$ref: '#/components/schemas/FillThingRuleInput'}, description: The rules of the thing.}\n    FillThingAdvanced:",
					"        rules: {type: array, items: {$ref: '#/components/schemas/FillThingRuleInput'}, description: The rules of the thing.}\n        history: {type: array, items: {$ref: '#/components/schemas/UpdateFillThingAdvanced'}, description: The history of the thing.}\n    FillThingAdvanced:"},
			},
		},
		{
			name: "top level", code: "FIELD_SERVER_DEFAULT_UNDECLARED", location: "FillThing.extra",
			edits: [][2]string{
				{"      required: [id, name, settings]\n      properties:\n        id: {type: string, description: The server-assigned identifier.}",
					"      required: [id, name, settings, extra]\n      properties:\n        extra: {$ref: '#/components/schemas/FillThingRetention'}\n        id: {type: string, description: The server-assigned identifier.}"},
				{"                settings: {$ref: '#/components/schemas/CreateFillThingSettings'}\n      responses:",
					"                settings: {$ref: '#/components/schemas/CreateFillThingSettings'}\n                extra: {$ref: '#/components/schemas/FillThingRetention'}\n      responses:"},
				{"                settings: {$ref: '#/components/schemas/UpdateFillThingSettings'}\n      responses:",
					"                settings: {$ref: '#/components/schemas/UpdateFillThingSettings'}\n                extra: {$ref: '#/components/schemas/FillThingRetention'}\n      responses:"},
			},
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			spec := string(base)
			for _, e := range c.edits {
				if !strings.Contains(spec, e[0]) {
					t.Fatalf("the fixture has no text %q", e[0])
				}
				spec = strings.Replace(spec, e[0], e[1], 1)
			}
			_, _, err := generateFillThingSpec(t, []byte(spec))
			if err == nil || !strings.Contains(err.Error(), c.code) || !strings.Contains(err.Error(), c.location) {
				t.Fatalf("want %s at %s, got %v", c.code, c.location, err)
			}
		})
	}
}

// A field that the server would fill in is refused inside a oneOf and inside a map or set item too,
// and the path names the place.
func TestServerFilledReportNamesPlace(t *testing.T) {
	filled := func(name string) *model.Field {
		return &model.Field{
			Name:     name,
			Type:     &model.Type{Kind: model.Object},
			Behavior: model.Normal,
			Attrs:    model.Attrs{Required: true},
			Create:   &model.Attrs{},
			Update:   &model.Attrs{},
		}
	}
	item := &model.Type{Kind: model.Object, Fields: []*model.Field{filled("inner")}}
	arm := &model.Type{Kind: model.Object, Fields: []*model.Field{filled("inner")}}
	r := &model.Resource{Name: "Thing", Fields: []*model.ResourceField{
		{Name: "byKey", Type: &model.Type{Kind: model.Map, Elem: item}},
		{Name: "choice", Type: &model.Type{Kind: model.OneOf, Fields: []*model.Field{{Name: "armOne", Type: arm}}}},
	}}
	report := markServerFilled(r, nil)
	want := map[string]string{
		"components.schemas.Thing.byKey[].inner":       "a list, set, or map item",
		"components.schemas.Thing.choice.armOne.inner": "a oneOf",
	}
	if len(report) != len(want) {
		t.Fatalf("want %d issues, got %v", len(want), report)
	}
	for _, i := range report {
		place, ok := want[i.Location]
		if !ok || i.Code != "FIELD_SERVER_FILLED_UNSUPPORTED" || !strings.Contains(i.Message, place) {
			t.Errorf("unexpected issue %+v", i)
		}
	}
	if item.Fields[0].Attrs.Computed || arm.Fields[0].Attrs.Computed {
		t.Error("a refused field is marked server-filled")
	}
}

// fillThingOverrides is the file of a released FillThing. It states the resource and the id and no
// field of the settings, so the API can add a field that the server fills in with no edit of it.
// extra is added under the types of the file.
func fillThingOverrides(extra string) string {
	return `resource: FillThing
mode: existing
typeName: fill_thing
markdownDescription: "A fill thing."

validators:
  inferred: false

api:
  operations:
    create: FillThingsService_CreateFillThing
    get: FillThingsService_GetFillThing
    update: FillThingsService_UpdateFillThing
    delete: FillThingsService_DeleteFillThing

types:
  FillThing:
    fields:
      id: {markdownDescription: "Thing ID."}
      name: {markdownDescription: "The name of the thing."}
` + extra
}

func generateExistingFillThing(t *testing.T, overridesText string) (string, error) {
	t.Helper()
	spec, err := os.ReadFile(filepath.Join("testdata", "fillthing.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	input, loadDir := copiedSyntheticInput(t)
	if err := os.WriteFile(filepath.Join(loadDir, "internal", "clientset", "fillthings.go"), []byte(fillThingAccessor), 0o644); err != nil {
		t.Fatal(err)
	}
	input.OpenAPI = spec
	dir := t.TempDir()
	path := filepath.Join(dir, "overrides.yaml")
	if err := os.WriteFile(path, []byte(overridesText), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "fillthing")
	return out, generateFromInput(Options{Resource: "FillThing", OutputDir: out, OverridesPath: path}, input, loadDir)
}

// A released resource follows the contract for a field without a line: the response requires a nested
// object, list, and set that Create and Update leave optional, so each is Optional and Computed with
// the plan modifier that keeps the stored value, as in a new resource. A field with a line of its own
// is left as the line says.
func TestExistingResourceFollowsTheContractForAServerFilledField(t *testing.T) {
	out, err := generateExistingFillThing(t, fillThingOverrides(""))
	if err != nil {
		t.Fatal(err)
	}
	schema := readGenerated(t, out, "schema.go")
	if n := strings.Count(schema, "UseNonNullStateForUnknown()"); n != 4 {
		t.Errorf("schema.go has %d UseNonNullStateForUnknown modifiers, want 4 (the retention, the tags, and the modes of the settings, and the window of the advanced settings)", n)
	}
	if !strings.Contains(readGenerated(t, out, "equality.go"), "onlyUnsetUnknowns") {
		t.Error("equality.go has no plan step that keeps the state when only unset computed values change")
	}

	// A line for the retention states what the released resource did, so it stays as the line says.
	out, err = generateExistingFillThing(t, fillThingOverrides(`  FillThingSettings:
    fields:
      retention: {markdownDescription: "The retention."}
`))
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(readGenerated(t, out, "schema.go"), "UseNonNullStateForUnknown()"); n != 3 {
		t.Errorf("a field with a line has a modifier: %d modifiers, want 3", n)
	}
}

// A released resource refuses a server-filled field inside an item at check time, as a new one does.
func TestExistingResourceRefusesAServerFilledFieldInsideAnItem(t *testing.T) {
	spec, err := os.ReadFile(filepath.Join("testdata", "fillthing.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	text := strings.Replace(string(spec), "      required: [name]\n      properties:\n        name: {type: string, minLength: 1, description: The name of the rule.}\n        retention: {$ref: '#/components/schemas/FillThingRetention'}\n    FillThingRuleInput",
		"      required: [name, retention]\n      properties:\n        name: {type: string, minLength: 1, description: The name of the rule.}\n        retention: {$ref: '#/components/schemas/FillThingRetention'}\n    FillThingRuleInput", 1)
	if text == string(spec) {
		t.Fatal("the fixture has no rule component")
	}
	input, loadDir := copiedSyntheticInput(t)
	if err := os.WriteFile(filepath.Join(loadDir, "internal", "clientset", "fillthings.go"), []byte(fillThingAccessor), 0o644); err != nil {
		t.Fatal(err)
	}
	input.OpenAPI = []byte(text)
	dir := t.TempDir()
	path := filepath.Join(dir, "overrides.yaml")
	if err := os.WriteFile(path, []byte(fillThingOverrides("")), 0o644); err != nil {
		t.Fatal(err)
	}
	err = generateFromInput(Options{Resource: "FillThing", OutputDir: filepath.Join(dir, "out"), OverridesPath: path}, input, loadDir)
	if err == nil || !strings.Contains(err.Error(), "FIELD_SERVER_FILLED_UNSUPPORTED") || !strings.Contains(err.Error(), "rules[].retention") {
		t.Fatalf("an item field is not refused with its reason: %v", err)
	}
}

// A component that two fields of an object refer to has an attribute in each place, and each one keeps
// the stored value: the check compares places with attributes, not types with attributes.
func TestServerFilledComponentReusedAtTwoObjectPlaces(t *testing.T) {
	spec, err := os.ReadFile(filepath.Join("testdata", "fillthing.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(spec)
	for _, e := range [][2]string{
		{"        advanced: {$ref: '#/components/schemas/FillThingAdvanced'}\n", "        advanced: {$ref: '#/components/schemas/FillThingAdvanced'}\n        advancedTwin: {$ref: '#/components/schemas/FillThingAdvanced'}\n"},
		{"        advanced: {$ref: '#/components/schemas/CreateFillThingAdvanced'}\n", "        advanced: {$ref: '#/components/schemas/CreateFillThingAdvanced'}\n        advancedTwin: {$ref: '#/components/schemas/CreateFillThingAdvanced'}\n"},
		{"        advanced: {$ref: '#/components/schemas/UpdateFillThingAdvanced'}\n", "        advanced: {$ref: '#/components/schemas/UpdateFillThingAdvanced'}\n        advancedTwin: {$ref: '#/components/schemas/UpdateFillThingAdvanced'}\n"},
	} {
		if !strings.Contains(text, e[0]) {
			t.Fatalf("the fixture has no text %q", e[0])
		}
		text = strings.Replace(text, e[0], e[1], 1)
	}
	out, _, err := generateFillThingSpec(t, []byte(text))
	if err != nil {
		t.Fatalf("a component used at two places is refused: %v", err)
	}
	if n := strings.Count(readGenerated(t, out, "schema.go"), "UseNonNullStateForUnknown()"); n != 5 {
		t.Errorf("schema.go has %d modifiers, want 5: the window of each of the two advanced objects and the three fields of the settings", n)
	}
}
