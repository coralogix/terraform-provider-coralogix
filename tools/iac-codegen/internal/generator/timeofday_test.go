package generator

import (
	"bytes"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
	"github.com/coralogix/terraform-provider-coralogix/tools/iac-codegen/internal/overrides"
)

// thingSpecWithWindow adds `window`, an object of the integers hours and minutes, to the Create body, the
// Update body, and the resource. extra adds a field to the object.
func thingSpecWithWindow(t *testing.T, extra string) []byte {
	t.Helper()
	spec := string(thingSpec(t))
	request := "                labels:\n                  type: object\n                  additionalProperties: {type: string}\n"
	resource := "        labels:\n          type: object\n          additionalProperties: {type: string}\n          description: String labels by key.\n"
	component := "    ThingDetail:\n"
	if strings.Count(spec, request) != 2 || strings.Count(spec, resource) != 1 || strings.Count(spec, component) != 1 {
		t.Fatal("cannot locate the labels of the Create body, the Update body, and the resource")
	}
	spec = strings.ReplaceAll(spec, request, request+"                window:\n                  $ref: '#/components/schemas/ThingTime'\n")
	spec = strings.ReplaceAll(spec, resource, resource+"        window:\n          $ref: '#/components/schemas/ThingTime'\n")
	time := "    ThingTime:\n      type: object\n      properties:\n" +
		"        hours: {type: integer, format: int32}\n        minutes: {type: integer, format: int32}\n" + extra
	return []byte(strings.ReplaceAll(spec, component, time+component))
}

const timeOfDayHead = "resource: Thing\nmode: existing\nvalidators:\n  inferred: false\n"

// windowConv builds the resource and returns the conversion and the schema attribute of window.
func windowConv(t *testing.T, spec []byte, overridesText string) (*convField, *tfAttr, error) {
	t.Helper()
	validated, err := validateOpenAPIWith(spec, "Thing", model.OperationIDs{}, "sdk", "provider", mustParse(t, overridesText))
	if err != nil {
		return nil, nil, err
	}
	data, err := buildConvWith(validated.resource, validated.refs, validated.overrides)
	if err != nil {
		return nil, nil, err
	}
	tf, err := buildTFResourceWith(validated.resource, "thing", validated.overrides)
	if err != nil {
		return nil, nil, err
	}
	var field *convField
	for _, obj := range data.Objects {
		for _, f := range obj.Fields {
			if f.TFName == "window" && obj.Flatten {
				field = f
			}
		}
	}
	var attr *tfAttr
	for _, a := range tf.Attributes {
		if a.Name == "window" {
			attr = a
		}
	}
	if field == nil || attr == nil {
		t.Fatal("the resource has no window")
	}
	return field, attr, nil
}

// A schedule time that the API holds as {"hours": 9, "minutes": 5} is the text "09:05" in Terraform, as the
// released alert schedule showed it.
func TestTimeOfDayShowsAnObjectAsText(t *testing.T) {
	line := "types:\n  Thing:\n    fields:\n      window:\n        timeOfDay: true\n" +
		"        validators: [{regexMatches: {pattern: '^([01][0-9]|2[0-3]):[0-5][0-9]$', message: Use HH:MM}}]\n"
	field, attr, err := windowConv(t, thingSpecWithWindow(t, ""), timeOfDayHead+line)
	if err != nil {
		t.Fatal(err)
	}
	if field.Conv != convTimeOfDay || field.Value {
		t.Fatalf("window: conv %s, value %v; want a time of day in a pointer", field.Conv, field.Value)
	}
	if !strings.HasSuffix(field.SDKType, ".ThingTime") {
		t.Errorf("window: SDK type %s, want the time object", field.SDKType)
	}
	if attr.Kind != "String" || len(attr.Attributes) != 0 || len(attr.Validators) != 1 {
		t.Errorf("window: kind %s with %d attributes and %d validators, want a string with the validator of the line", attr.Kind, len(attr.Attributes), len(attr.Validators))
	}

	// Without the line the object stays an object.
	field, attr, err = windowConv(t, thingSpecWithWindow(t, ""), timeOfDayHead)
	if err != nil {
		t.Fatal(err)
	}
	if field.Conv != convObj || attr.Kind == "String" {
		t.Errorf("window without a line: conv %s, kind %s, want the released object", field.Conv, attr.Kind)
	}
}

// The generated code reads the text and writes the numbers, and writes the text of the numbers back.
func TestTimeOfDayTemplates(t *testing.T) {
	field := &convField{TFName: "window", Model: "Window", SDK: "Window", Conv: convTimeOfDay, SDKType: "sdk.ThingTime"}
	var expand, flatten bytes.Buffer
	if err := templates.ExecuteTemplate(&expand, "expandField", field); err != nil {
		t.Fatal(err)
	}
	if err := templates.ExecuteTemplate(&flatten, "flattenField", field); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`parseTimeOfDay(p.AtName("window"), v.ValueString(), diags)`, "out.Window = &sdk.ThingTime{Hours: &hours, Minutes: &minutes}"} {
		if !strings.Contains(expand.String(), want) {
			t.Errorf("expand has no %q:\n%s", want, expand.String())
		}
	}
	for _, want := range []string{"out.Window = types.StringNull()", "formatTimeOfDay(timeOfDay.Hours, timeOfDay.Minutes)"} {
		if !strings.Contains(flatten.String(), want) {
			t.Errorf("flatten has no %q:\n%s", want, flatten.String())
		}
	}
}

// A field that the API adds to the object has no place in the text, so the generator drops it, as it does
// for a message that asString shows.
func TestTimeOfDayDropsAddedFields(t *testing.T) {
	line := timeOfDayHead + "types:\n  Thing:\n    fields:\n      window: {timeOfDay: true}\n"
	field, attr, err := windowConv(t, thingSpecWithWindow(t, "        seconds: {type: integer, format: int32}\n"), line)
	if err != nil {
		t.Fatal(err)
	}
	if field.Conv != convTimeOfDay || attr.Kind != "String" {
		t.Errorf("window with seconds: conv %s, kind %s, want the text of hours and minutes", field.Conv, attr.Kind)
	}
}

// The key needs an object with the integers hours and minutes.
func TestTimeOfDayRejectsOtherShapes(t *testing.T) {
	line := func(field string) string {
		return timeOfDayHead + "types:\n  Thing:\n    fields:\n      " + field + ": {timeOfDay: true}\n"
	}
	noMinutes := strings.Replace(string(thingSpecWithWindow(t, "")), "        minutes: {type: integer", "        minute: {type: integer", 1)
	if _, _, err := windowConv(t, []byte(noMinutes), line("window")); err == nil || !strings.Contains(err.Error(), "hours and minutes") {
		t.Errorf("an object without minutes: err %v, want the shape error", err)
	}
	if _, _, err := windowConv(t, thingSpecWithWindow(t, ""), line("label")); err == nil || !strings.Contains(err.Error(), "timeOfDay needs an object") {
		t.Errorf("a string: err %v, want the shape error", err)
	}
	if _, err := overrides.Parse([]byte(timeOfDayHead + "types:\n  Thing:\n    fields:\n      window: {timeOfDay: true, collection: set}\n")); err == nil ||
		!strings.Contains(err.Error(), "timeOfDay") {
		t.Errorf("timeOfDay with collection: err %v, want an error", err)
	}
}

// A state upgrade copies a Terraform-only string with a default from the prior state when an object that
// the resource holds by pointer has it, also through a group. A string in the items of a list is not
// copied: it has no single place in the prior state.
func TestUpgradeKeptFindsNestedStrings(t *testing.T) {
	keep := []extraFlatten{{Name: "UtcOffset", TFName: "utc_offset", Keep: true}}
	window := &convObject{Model: "ActivityScheduleModel", ExtraFlatten: keep}
	item := &convObject{Model: "ItemModel", ExtraFlatten: keep}
	group := &convObject{Model: "ScheduleModel", Fields: []*convField{{TFName: "active_on", Model: "ActiveOn", Conv: convObj, Object: window}}}
	d := &convData{Resource: &convObject{Fields: []*convField{
		{TFName: "schedule", Model: "Schedule", Conv: convGroup, Object: group},
		{TFName: "items", Model: "Items", Conv: convObjects, Object: item},
		{TFName: "computed", Model: "Computed", Conv: convObj, ObjectValue: true, Object: window},
	}}}
	got := d.UpgradeKept()
	if len(got) != 1 || !d.SeedsUpgradePrior() {
		t.Fatalf("kept strings = %+v, want the offset of the schedule only", got)
	}
	want := `path.Root("schedule").AtName("active_on").AtName("utc_offset")`
	if got[0].Path != want || got[0].Leaf != "UtcOffset" || len(got[0].Steps) != 2 ||
		got[0].Steps[0] != (keptStep{Field: "Schedule", Model: "ScheduleModel"}) || got[0].Steps[1] != (keptStep{Field: "ActiveOn", Model: "ActivityScheduleModel"}) {
		t.Errorf("kept string = %+v, want %s through Schedule and ActiveOn", got[0], want)
	}
	if (&convData{Resource: &convObject{}}).SeedsUpgradePrior() {
		t.Error("a resource without kept strings or prior arms seeds an upgrade prior")
	}
}
