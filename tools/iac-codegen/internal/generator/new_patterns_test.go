package generator

import (
	"strings"
	"testing"

	"github.com/coralogix/terraform-provider-coralogix/tools/iac-codegen/internal/acceptance"
	"github.com/coralogix/terraform-provider-coralogix/tools/iac-codegen/internal/overrides"
)

// readPatterns keeps the pattern of a plain string, and leaves out the permissive pattern of the API
// generator, the digit string of a 64-bit number, a string with a format, and a pattern that Go cannot
// compile.
func TestReadPatterns(t *testing.T) {
	spec := []byte(`
components:
  schemas:
    Schedule:
      properties:
        timeZone: {type: string, pattern: '^[A-Za-z]+(/[A-Za-z_]+)*$'}
        anything: {type: string, pattern: '^[\s\S]*$'}
        count: {type: string, pattern: '^-?[0-9]+$'}
        at: {type: string, format: date-time, pattern: 'Z$'}
        lookahead: {type: string, pattern: '^(?=a)a$'}
        days: {type: integer, pattern: '^[0-9]$'}
`)
	got := readPatterns(spec)
	want := map[string]string{"Schedule.timeZone": `^[A-Za-z]+(/[A-Za-z_]+)*$`}
	if len(got) != len(want) || got["Schedule.timeZone"] != want["Schedule.timeZone"] {
		t.Fatalf("readPatterns = %v, want %v", got, want)
	}
}

// newPatternAttrs is a schedule with a released start time and a new time zone, both strings whose
// contract fields have a pattern.
func newPatternAttrs() []*tfAttr {
	return []*tfAttr{{Name: "schedule", Kind: "SingleNested", Attributes: []*tfAttr{
		{Name: "start_time", Kind: "String", Component: "Schedule", Property: "startTime"},
		{Name: "time_zone", Kind: "String", Component: "Schedule", Property: "timeZone"},
	}}}
}

var newPatternContract = map[string]string{"Schedule.startTime": `^[0-9]{2}:[0-9]{2}$`, "Schedule.timeZone": `^[A-Za-z]+$`}

func newPatternPrior() *acceptance.UpgradeAttributes {
	return &acceptance.UpgradeAttributes{From: "1.0.0", Attributes: map[string]acceptance.UpgradeAttribute{
		"schedule": {Type: "SingleNested"}, "schedule.start_time": {Type: "String"},
	}}
}

// A new attribute validates the pattern of its contract field. A released one stays as it was.
func TestMarkNewPatternsValidatesOnlyNewAttributes(t *testing.T) {
	attrs := newPatternAttrs()
	if err := markNewPatterns(attrs, newPatternContract, newPatternPrior(), &overrides.File{}); err != nil {
		t.Fatal(err)
	}
	start, zone := attrs[0].Attributes[0], attrs[0].Attributes[1]
	if len(start.Validators) != 0 {
		t.Errorf("released start_time validators = %v, want none", start.Validators)
	}
	if want := []string{patternValidator(`^[A-Za-z]+$`)}; len(zone.Validators) != 1 || zone.Validators[0] != want[0] {
		t.Errorf("new time_zone validators = %v, want %v", zone.Validators, want)
	}
}

// Without an upgrade attributes file, no attribute is new.
func TestMarkNewPatternsWithoutUpgradeTest(t *testing.T) {
	attrs := newPatternAttrs()
	if err := markNewPatterns(attrs, newPatternContract, nil, &overrides.File{}); err != nil {
		t.Fatal(err)
	}
	if v := attrs[0].Attributes[1].Validators; len(v) != 0 {
		t.Errorf("time_zone validators = %v, want none", v)
	}
}

// An attribute with a regular-expression validator of its own keeps only that one.
func TestMarkNewPatternsKeepsOwnRegex(t *testing.T) {
	attrs := newPatternAttrs()
	own := regexValidator(`^[A-Z][a-z]+/[A-Za-z_]+$`, "Use a name like Europe/Berlin")
	attrs[0].Attributes[1].Validators = []string{own}
	if err := markNewPatterns(attrs, newPatternContract, newPatternPrior(), &overrides.File{}); err != nil {
		t.Fatal(err)
	}
	if v := attrs[0].Attributes[1].Validators; len(v) != 1 || v[0] != own {
		t.Errorf("time_zone validators = %v, want only %v", v, own)
	}
}

func validatePatternLine(component, field string) *overrides.File {
	off := false
	line := overrides.Field{ValidatePattern: &off}
	return &overrides.File{Types: map[string]overrides.Type{component: {Fields: map[string]overrides.Field{field: line}}}}
}

// validatePattern: false keeps a new attribute without the validator, for one that a later release has.
func TestMarkNewPatternsLineKeepsAttributeWithoutValidator(t *testing.T) {
	attrs := newPatternAttrs()
	if err := markNewPatterns(attrs, newPatternContract, newPatternPrior(), validatePatternLine("Schedule", "timeZone")); err != nil {
		t.Fatal(err)
	}
	if v := attrs[0].Attributes[1].Validators; len(v) != 0 {
		t.Errorf("time_zone validators = %v, want none", v)
	}
}

// A validatePattern line on an attribute that gets no pattern does nothing, so it is an error.
func TestMarkNewPatternsRejectsUnusedLine(t *testing.T) {
	err := markNewPatterns(newPatternAttrs(), newPatternContract, newPatternPrior(), validatePatternLine("Schedule", "startTime"))
	if err == nil || !strings.Contains(err.Error(), "validatePattern: false does nothing") {
		t.Fatalf("error = %v, want the unused line", err)
	}
}

// validatePattern takes only false.
func TestValidatePatternTrueIsRejected(t *testing.T) {
	_, err := overrides.Parse([]byte("resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  Schedule:\n    fields:\n      timeZone: {validatePattern: true}\n"))
	if err == nil || !strings.Contains(err.Error(), "validatePattern takes only false") {
		t.Fatalf("error = %v, want validatePattern takes only false", err)
	}
}
