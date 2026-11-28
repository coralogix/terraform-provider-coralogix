package generator

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
	iacoverrides "github.com/coralogix/coralogix-management-sdk/iac/overrides"
	"github.com/coralogix/terraform-provider-coralogix/tools/iac-codegen/internal/overrides"
)

const asListNewListsSpec = `openapi: 3.0.3
info: {title: t, version: "1"}
paths: {}
components:
  schemas:
    Sel:
      type: object
      properties:
        all: {$ref: '#/components/schemas/Sel.All'}
        list: {allOf: [{$ref: '#/components/schemas/Sel.List'}]}
    Sel.All: {type: object, additionalProperties: false}
    Sel.List:
      type: object
      properties:
        labels: {type: array, items: {type: string}}
        values: {type: array, items: {type: string}}
        moreValues: {type: array, items: {type: string}}
        modes: {type: array, items: {$ref: '#/components/schemas/Sel.Mode'}}
        ids: {type: array, items: {type: integer, format: int64}}
        extra: {type: object, additionalProperties: {type: string}}
    Sel.Mode: {type: string, enum: [MODE_UNSPECIFIED, MODE_A]}
`

// The shown list of a typedArms.asList oneOf is the first list of strings that the file does not
// skip. The API adds new fields at the end, so a later list, a list of other items, and a map are
// skipped like any other new field.
func TestSkipListArmFieldsSkipsNewListsAndMaps(t *testing.T) {
	doc, err := model.Load([]byte(asListNewListsSpec))
	if err != nil {
		t.Fatal(err)
	}
	file := &overrides.File{Types: map[string]overrides.Type{
		"Sel":      {TypedArms: &overrides.TypedArms{AsList: true}},
		"Sel.List": {Fields: map[string]overrides.Field{"labels": {Field: iacoverrides.Field{Skip: true}}}},
	}}
	skipListArmFields(doc, file)
	fields := file.Types["Sel.List"].Fields
	for _, name := range []string{"moreValues", "modes", "ids", "extra", "labels"} {
		if !fields[name].Skip {
			t.Errorf("%s is not skipped", name)
		}
	}
	if fields["values"].Skip {
		t.Error("the shown list must not be skipped")
	}
}

// A later list with a line in the file keeps its line, so two lists stay an error that tells the
// person to skip one.
func TestSkipListArmFieldsKeepsALaterListWithALine(t *testing.T) {
	doc, err := model.Load([]byte(asListNewListsSpec))
	if err != nil {
		t.Fatal(err)
	}
	file := &overrides.File{Types: map[string]overrides.Type{
		"Sel":      {TypedArms: &overrides.TypedArms{AsList: true}},
		"Sel.List": {Fields: map[string]overrides.Field{"moreValues": {Required: true}}},
	}}
	skipListArmFields(doc, file)
	if file.Types["Sel.List"].Fields["moreValues"].Skip {
		t.Error("a field with a line keeps its line")
	}
}

// The thing generates and compiles when the list arm of its asList oneOf gains a list of strings,
// a list of numbers and a map. The shown list stays the plain list of values.
func TestAsListGeneratesWhenTheListArmGainsListsAndMaps(t *testing.T) {
	input, loadDir := copiedSyntheticInput(t)
	spec, err := os.ReadFile(filepath.Join("testdata", "typedthing.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	anchor := "        labels:\n          type: array\n          items: {type: string}\n"
	added := "        moreValues: {type: array, items: {type: string}}\n        ids: {type: array, items: {type: integer, format: int64}}\n        tags: {type: object, additionalProperties: {type: string}}\n"
	input.OpenAPI = []byte(replaceOnce(t, string(spec), anchor, anchor+added))
	sdkFile := filepath.Join(input.SDKDir, "go", "openapi", "gen", "typed_things_service", "typed.go")
	sdk, err := os.ReadFile(sdkFile)
	if err != nil {
		t.Fatal(err)
	}
	field := "type TypedPickList struct {\n\tValues []string\n\tLabels []string\n"
	if err := os.WriteFile(sdkFile, []byte(replaceOnce(t, string(sdk), field, field+"\tMoreValues []string\n\tIds []int64\n\tTags map[string]string\n")), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "typedthing")
	options := Options{Resource: "TypedThing", OutputDir: out, OverridesPath: filepath.Join("testdata", "typedthing-overrides.yaml")}
	if err := generateFromInput(options, input, loadDir); err != nil {
		t.Fatal(err)
	}
	compileGenerated(t, out, input)
}
