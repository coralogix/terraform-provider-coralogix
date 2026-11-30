package generator

import (
	"bytes"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
)

// thingSpecWithRules adds `rules`, a map of objects, to the Thing contract: to the Create body, the
// Update body, and the resource.
func thingSpecWithRules(t *testing.T) []byte {
	t.Helper()
	spec := string(thingSpec(t))
	request := "                labels:\n                  type: object\n                  additionalProperties: {type: string}\n"
	resource := "        labels:\n          type: object\n          additionalProperties: {type: string}\n          description: String labels by key.\n"
	if strings.Count(spec, request) != 2 || strings.Count(spec, resource) != 1 {
		t.Fatal("cannot locate the labels of the Create body, the Update body, and the resource")
	}
	spec = strings.ReplaceAll(spec, request, request+"                rules:\n                  type: object\n                  additionalProperties:\n                    $ref: '#/components/schemas/ThingDetail'\n")
	return []byte(strings.ReplaceAll(spec, resource, resource+"        rules:\n          type: object\n          additionalProperties:\n            $ref: '#/components/schemas/ThingDetail'\n          description: Details by name.\n"))
}

func rulesField(t *testing.T, overridesText string) *convField {
	t.Helper()
	validated, err := validateOpenAPIWith(thingSpecWithRules(t), "Thing", model.OperationIDs{}, "sdk", "provider", mustParse(t, overridesText))
	if err != nil {
		t.Fatal(err)
	}
	data, err := buildConvWith(validated.resource, validated.refs, validated.overrides)
	if err != nil {
		t.Fatal(err)
	}
	for _, obj := range data.Objects {
		for _, f := range obj.Fields {
			if f.TFName == "rules" && obj.Flatten {
				return f
			}
		}
	}
	t.Fatal("the generated conversion has no rules field")
	return nil
}

// The API cannot tell an empty map from a missing one (proto3). A resource-wide
// readEmptyAs: "null" reads an empty map of objects as null, as it does for a list. Without the
// line, the released behavior stays.
func TestResourceWideReadEmptyAsNullCoversAMapOfObjects(t *testing.T) {
	const head = "resource: Thing\nmode: existing\nvalidators:\n  inferred: false\n"
	if f := rulesField(t, head+"readEmptyAs: \"null\"\n"); f.Conv != convObjectMap || !f.ReadEmptyAsNull {
		t.Fatalf("rules: conv %s, ReadEmptyAsNull %v, want an object map that reads empty as null", f.Conv, f.ReadEmptyAsNull)
	}
	if f := rulesField(t, head); f.Conv != convObjectMap || f.ReadEmptyAsNull {
		t.Fatalf("rules: conv %s, ReadEmptyAsNull %v, want an object map that keeps the released read", f.Conv, f.ReadEmptyAsNull)
	}
}

// A line on one field gives it the same rule.
func TestReadEmptyAsOnAMapOfObjects(t *testing.T) {
	text := "resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  Thing:\n    fields:\n      rules: {readEmptyAs: \"null\"}\n"
	if f := rulesField(t, text); !f.ReadEmptyAsNull {
		t.Fatal("rules does not read an empty map as null")
	}
}

// A map of objects below the root reads empty as null like a list below the root does.
func TestNestedMapOfObjectsReadsEmptyAsNull(t *testing.T) {
	b := &convBuilder{resource: &model.Resource{Name: "Thing"}}
	field := &convField{TFName: "rules", Conv: convObjectMap}
	if !b.nestedEmptyReadsNull(field, "ThingDetail") {
		t.Fatal("a map of objects below the root keeps an empty map")
	}
	if b.nestedEmptyReadsNull(field, "Thing") {
		t.Fatal("a map of objects at the root reads empty as null without a line")
	}
}

func TestMapOfObjectsFlattenTemplateFollowsReadEmptyAsNull(t *testing.T) {
	item := &convObject{Model: "ThingDetailModel", Func: "ThingDetail", AttrTypesFunc: "thingDetailAttrTypes"}
	render := func(readEmptyAsNull bool) string {
		var out bytes.Buffer
		field := &convField{TFName: "rules", Model: "Rules", SDK: "Rules", Conv: convObjectMap, Object: item, ReadEmptyAsNull: readEmptyAsNull}
		if err := templates.ExecuteTemplate(&out, "flattenField", field); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	if got := render(true); !strings.Contains(got, "if len(v.Rules) != 0 {") || strings.Contains(got, "v.Rules != nil") {
		t.Fatalf("an empty map must read as null:\n%s", got)
	}
	if got := render(false); !strings.Contains(got, "if v.Rules != nil {") || strings.Contains(got, "len(v.Rules) != 0") {
		t.Fatalf("without the line the released read stays:\n%s", got)
	}
}
