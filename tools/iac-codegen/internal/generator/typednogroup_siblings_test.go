package generator

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
	"github.com/coralogix/coralogix-management-sdk/iac/source"
)

// An object with no oneOf group has its message fields as arms. A field that is no such message is
// a sibling: a plain attribute next to the type and the merged fields of the arms.
func TestTypedArmFieldsOfAnObjectWithoutAGroupKeepOnlyMessagesAsArms(t *testing.T) {
	message := &model.Type{Kind: model.Object, Fields: []*model.Field{{Name: "x", Type: &model.Type{Kind: model.String}}}}
	choice := &model.Type{Kind: model.Object, Groups: []model.OneOfGroup{{Arms: []string{"l", "r"}}}}
	pick := &model.Type{Kind: model.OneOf}
	fields := func(names ...string) []*model.Field {
		types := map[string]*model.Type{
			"list": message, "note": {Kind: model.String}, "flag": {Kind: model.Bool}, "tags": {Kind: model.List},
			"labels": {Kind: model.Map}, "choice": choice, "pick": pick, "empty": {Kind: model.Object},
		}
		var out []*model.Field
		for _, n := range names {
			out = append(out, &model.Field{Name: n, Type: types[n]})
		}
		return out
	}
	for _, tc := range []struct {
		name         string
		typ          *model.Type
		arms, others []string
	}{
		{"scalars, collections and oneOfs beside a message", &model.Type{Kind: model.Object, Fields: fields("list", "note", "flag", "tags", "labels", "choice", "pick")}, []string{"list"}, []string{"note", "flag", "tags", "labels", "choice", "pick"}},
		{"an arm with no fields is an arm", &model.Type{Kind: model.Object, Fields: fields("empty", "list", "note")}, []string{"empty", "list"}, []string{"note"}},
		{"no message keeps every field as an arm", &model.Type{Kind: model.Object, Fields: fields("note", "flag")}, []string{"note", "flag"}, nil},
		{"a oneOf keeps every arm", &model.Type{Kind: model.OneOf, Fields: fields("list", "note")}, []string{"list", "note"}, nil},
	} {
		arms, others := typedArmFields(tc.typ)
		if got := fieldNames(arms); !slices.Equal(got, tc.arms) {
			t.Errorf("%s: arms = %v, want %v", tc.name, got, tc.arms)
		}
		if got := fieldNames(others); !slices.Equal(got, tc.others) {
			t.Errorf("%s: siblings = %v, want %v", tc.name, got, tc.others)
		}
	}
}

// notSelectionSiblingTest reads the selection of the notEquals arm, which has no oneOf group.
const notSelectionSiblingTest = `package typedthing

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	frameworkresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"example.com/iac-test-sdk/go/openapi/gen/typed_things_service"
)

func TestTheSiblingsOfTheNotEqualsSelectionRoundTrip(t *testing.T) {
	ctx := context.Background()
	var diags diag.Diagnostics
	note, flag := "hello", false
	notEquals := &typed_things_service.TypedOperator{NotEquals: &typed_things_service.TypedNotEquals{
		Selection: &typed_things_service.TypedNotSelection{
			List: &typed_things_service.TypedNotList{Values: []string{"a"}}, Note: &note, Flag: &flag,
		},
	}}
	model := flattenTypedOperator(ctx, path.Empty(), notEquals, nil, &diags)
	if diags.HasError() {
		t.Fatal(diags)
	}
	if model.Note.ValueString() != "hello" || model.Flag.ValueBool() {
		t.Fatalf("note = %v, flag = %v", model.Note, model.Flag)
	}
	var resp frameworkresource.SchemaResponse
	(&Resource{}).Schema(ctx, frameworkresource.SchemaRequest{}, &resp)
	attrTypes := resp.Schema.Attributes["operator"].(schema.SingleNestedAttribute).GetType().(types.ObjectType).AttrTypes
	if _, d := types.ObjectValueFrom(ctx, attrTypes, model); d.HasError() {
		t.Fatalf("the model cannot be written to state: %v", d)
	}
}
`

// notSelectionInput is the thing with new fields in the selection of its notEquals arm. That
// selection is a message with one field, a list, and no oneOf. The Go fields go into the SDK.
func notSelectionInput(t *testing.T, properties, goFields string) (Options, source.Input, string) {
	t.Helper()
	input, loadDir := copiedSyntheticInput(t)
	spec, err := os.ReadFile(filepath.Join("testdata", "typedthing.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	anchor := "        list: {$ref: '#/components/schemas/TypedNotList'}\n"
	choice := "    TypedChoice:\n      type: object\n      oneOf:\n        - {required: [left], type: object}\n        - {required: [right], type: object}\n        - type: object\n          not:\n            anyOf:\n              - {required: [left], type: object}\n              - {required: [right], type: object}\n      properties:\n        left: {type: string}\n        right: {type: string}\n"
	spec = []byte(replaceOnce(t, string(spec), "    TypedNotList:\n", choice+"    TypedNotList:\n"))
	input.OpenAPI = []byte(replaceOnce(t, string(spec), anchor, anchor+properties))
	sdkFile := filepath.Join(input.SDKDir, "go", "openapi", "gen", "typed_things_service", "typed.go")
	sdk, err := os.ReadFile(sdkFile)
	if err != nil {
		t.Fatal(err)
	}
	sdk = append(sdk, "\ntype TypedChoice struct {\n\tLeft  *string\n\tRight *string\n}\n"...)
	field := "type TypedNotSelection struct {\n\tList *TypedNotList\n"
	if err := os.WriteFile(sdkFile, []byte(replaceOnce(t, string(sdk), field, field+goFields)), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "typedthing")
	options := Options{Resource: "TypedThing", OutputDir: out, OverridesPath: filepath.Join("testdata", "typedthing-overrides.yaml")}
	return options, input, loadDir
}

func TestNewFieldsOfAnObjectWithoutAGroupAreSiblingsOfItsArms(t *testing.T) {
	for _, c := range []struct {
		name, properties, goFields string
		attrs                      []string
	}{
		{"a text and a bool with server defaults",
			"        note: {type: string, default: zz-default, x-coralogix-presence: true}\n        flag: {type: boolean, default: true, x-coralogix-presence: true}\n",
			"\tNote *string\n\tFlag *bool\n", []string{`"note"`, `"flag"`}},
		{"numbers of several types",
			"        ratio: {type: number, format: double, x-coralogix-presence: true}\n        big: {type: integer, format: int64, x-coralogix-presence: true}\n        small: {type: integer, format: int32, x-coralogix-presence: true}\n",
			"\tRatio *float64\n\tBig *int64\n\tSmall *int32\n", []string{`"ratio"`, `"big"`, `"small"`}},
		{"a list and a map",
			"        tags: {type: array, items: {type: string}}\n        labels: {type: object, additionalProperties: {type: string}}\n",
			"\tTags []string\n\tLabels map[string]string\n", []string{`"tags"`, `"labels"`}},
		{"a message with its own oneOf",
			"        choice: {$ref: '#/components/schemas/TypedChoice'}\n",
			"\tChoice *TypedChoice\n", []string{`"choice"`, `"left"`, `"right"`}},
	} {
		t.Run(c.name, func(t *testing.T) {
			options, input, loadDir := notSelectionInput(t, c.properties, c.goFields)
			if err := generateFromInput(options, input, loadDir); err != nil {
				t.Fatal(err)
			}
			schema := readGenerated(t, options.OutputDir, "schema.go")
			for _, attr := range c.attrs {
				if !strings.Contains(schema, attr) {
					t.Errorf("the operator has no %s attribute", attr)
				}
			}
			if strings.Contains(c.goFields, "Note") {
				if err := os.WriteFile(filepath.Join(options.OutputDir, "not_selection_sibling_test.go"), []byte(notSelectionSiblingTest), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			compileGenerated(t, options.OutputDir, input)
		})
	}
}
