package generator

import (
	"bytes"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
)

// thingSpecWithNestedMaps adds plain maps to ThingDetail, the item of a list of the Thing contract.
func thingSpecWithNestedMaps(t *testing.T) []byte {
	t.Helper()
	spec := string(thingSpec(t))
	const anchor = "          description: Start times of the detail, in UTC.\n"
	const required = "    ThingDetail:\n      type: object\n      required: [name]\n"
	if strings.Count(spec, anchor) != 1 || strings.Count(spec, required) != 1 {
		t.Fatal("cannot locate ThingDetail")
	}
	spec = strings.Replace(spec, required, strings.Replace(required, "[name]", "[name, needed]", 1), 1)
	return []byte(strings.Replace(spec, anchor, anchor+`        texts: {type: object, additionalProperties: {type: string}, description: A map of strings.}
        flags: {type: object, additionalProperties: {type: boolean}, description: A map of bools.}
        kinds: {type: object, additionalProperties: {$ref: '#/components/schemas/ThingKind'}, description: A map of enums.}
        filled: {type: object, additionalProperties: {type: string}, description: A map that the server can fill.}
        served: {type: object, readOnly: true, additionalProperties: {type: string}, description: A map that only the server sets.}
        needed: {type: object, minProperties: 1, additionalProperties: {type: string}, description: A required map.}
`, 1))
}

// An import has no prior value, so flatten alone decides how the {} of the API reads. A map below the
// root that the configuration can leave out reads as null. A map that the configuration never leaves
// null, or that the API owns when it does, keeps the {} of the API, and so does a map at the root.
func TestNestedPlainMapReadsEmptyAsNull(t *testing.T) {
	text := "resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  ThingDetail:\n    fields:\n      filled: {computed: true}\n"
	validated, err := validateOpenAPIWith(thingSpecWithNestedMaps(t), "Thing", model.OperationIDs{}, "sdk", "provider", mustParse(t, text))
	if err != nil {
		t.Fatal(err)
	}
	data, err := buildConvWith(validated.resource, validated.refs, validated.overrides)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"texts": true, "flags": true, "kinds": true, "filled": false, "served": false, "needed": false, "labels": false}
	seen := map[string]bool{}
	for _, obj := range data.Objects {
		for _, f := range obj.Fields {
			null, ok := want[f.TFName]
			if !ok || !obj.Flatten {
				continue
			}
			seen[f.TFName] = true
			if f.ReadEmptyAsNull != null {
				t.Errorf("%s (%s): ReadEmptyAsNull = %v, want %v", f.TFName, f.Conv, f.ReadEmptyAsNull, null)
			}
		}
	}
	for name := range want {
		if !seen[name] {
			t.Errorf("the generated conversion does not read %s", name)
		}
	}
}

// Every kind of plain map renders the rule with its own element type.
func TestPlainMapFlattenTemplateFollowsReadEmptyAsNull(t *testing.T) {
	for name, test := range map[string]struct {
		field convField
		null  string
	}{
		"strings": {convField{Conv: convStringMap}, "types.MapNull(types.StringType)"},
		"enums":   {convField{Conv: convStringMap, Enum: true}, "types.MapNull(types.StringType)"},
		"bools":   {convField{Conv: convScalarMap, SDKType: "bool", ElemType: "types.BoolType"}, "types.MapNull(types.BoolType)"},
		"uint64s": {convField{Conv: convUint64Map}, "types.MapNull(types.Int64Type)"},
	} {
		for _, readNull := range []bool{true, false} {
			field := test.field
			field.TFName, field.Model, field.SDK, field.ReadEmptyAsNull = "items", "Items", "Items", readNull
			var out bytes.Buffer
			if err := templates.ExecuteTemplate(&out, "flattenField", &field); err != nil {
				t.Fatal(err)
			}
			rule := "if len(v.Items) == 0 {\n\t\tout.Items = " + test.null
			if got := strings.Contains(out.String(), rule); got != readNull {
				t.Errorf("%s: ReadEmptyAsNull %v renders the rule: %v\n%s", name, readNull, got, out.String())
			}
		}
	}
}
