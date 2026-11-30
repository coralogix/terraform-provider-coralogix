package generator

import (
	"slices"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
	"github.com/coralogix/terraform-provider-coralogix/tools/iac-codegen/internal/overrides"
)

const asListArmsSpec = `openapi: 3.0.3
info: {title: t, version: "1"}
paths: {}
components:
  schemas:
    Sel:
      type: object
      properties:
        all: {$ref: '#/components/schemas/Sel.All'}
        list: {allOf: [{$ref: '#/components/schemas/Sel.List'}]}
      oneOf:
        - required: [all]
        - required: [list]
        - not: {anyOf: [{required: [all]}, {required: [list]}]}
    Sel.All: {type: object, additionalProperties: false}
    Sel.List:
      type: object
      properties:
        values: {type: array, items: {type: string}}
`

// A new field beside the arms of a typedArms.asList message, and a new arm, have no place in the one
// list. The contract loses them, and the message stays the oneOf of the arm without fields and the
// list arm. A message that has only those two arms loses nothing.
func TestDropArmExtrasOfAsListMessage(t *testing.T) {
	file := &overrides.File{Types: map[string]overrides.Type{"Sel": {TypedArms: &overrides.TypedArms{AsList: true}}}}
	doc, err := model.Load([]byte(asListArmsSpec))
	if err != nil {
		t.Fatal(err)
	}
	if rewritten, err := dropStringArmExtras(doc, []byte(asListArmsSpec), file); err != nil || rewritten != nil {
		t.Fatalf("a message with its two arms was rewritten: %v, %v", rewritten, err)
	}

	changed := strings.Replace(asListArmsSpec, "        list: {allOf", "        aaaScalar: {type: string}\n        zzFlag: {type: boolean}\n        zzArm: {type: object, properties: {x: {type: string}}}\n        list: {allOf", 1)
	changed = strings.Replace(changed, "        - required: [list]\n", "        - required: [list]\n        - required: [zzArm]\n", 1)
	changed = strings.Replace(changed, "{required: [list]}]}}", "{required: [list]}, {required: [zzArm]}]}}", 1)
	doc, err = model.Load([]byte(changed))
	if err != nil {
		t.Fatal(err)
	}
	if extra := extraListArmProperties(doc, file, "Sel"); !slices.Equal(extra, []string{"aaaScalar", "zzFlag", "zzArm"}) {
		t.Fatalf("extra properties = %v", extra)
	}
	rewritten, err := dropStringArmExtras(doc, []byte(changed), file)
	if err != nil || rewritten == nil {
		t.Fatalf("the contract was not rewritten: %v", err)
	}
	back, err := model.Load(rewritten)
	if err != nil {
		t.Fatal(err)
	}
	if extra := extraListArmProperties(back, file, "Sel"); len(extra) != 0 {
		t.Fatalf("the rewritten contract still has %v", extra)
	}
	if strings.Contains(string(rewritten), "zzArm") || strings.Contains(string(rewritten), "aaaScalar") {
		t.Fatalf("the rewritten contract still names a dropped property:\n%s", rewritten)
	}
}
