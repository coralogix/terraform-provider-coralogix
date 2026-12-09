package generator

import (
	"strings"
	"testing"
)

// A config that has no new value to sweep in an enum takes the made-up value, the first value of the
// enum. When the file skips that value, because the tenant refuses it, the config takes the first
// value that the file does not skip: in the full config, and in an element that a step adds for
// another value.
func TestSkippedEnumValueIsNoDefault(t *testing.T) {
	attachment := []*tfAttr{
		{Name: "active", Kind: "Bool", Optional: true},
		{Name: "type", Kind: "String", Optional: true, EnumSchema: "AttachmentKind",
			EnumChoices: []enumOption{{"EMPTY", "empty"}, {"LOGS", "logs"}, {"SNAPSHOT", "snapshot"}},
			Validators:  []string{`stringvalidator.OneOf("empty", "logs", "snapshot")`}},
	}
	res := &tfResource{Package: "p", CRUD: &crudData{TypeName: "hook", IDAttr: "id", Resource: "Hook"}, Attributes: []*tfAttr{
		{Name: "name", Kind: "String", Required: true},
		{Name: "attachments", Kind: "ListNested", Optional: true, Attributes: attachment},
	}}
	s := testSynth(t, "skipValues:\n  AttachmentKind:\n    values: [EMPTY]\n    reason: the tenant refuses it\n")
	s.cov = map[string]bool{}
	full, _, err := s.attrs(res.Attributes, "", "", accFull, true)
	if err != nil {
		t.Fatal(err)
	}
	steps, err := s.sweepSteps(res)
	if err != nil {
		t.Fatal(err)
	}
	configs := full
	for _, step := range steps {
		configs += step.Config
	}
	if strings.Contains(configs, `"empty"`) {
		t.Fatalf("a config sets the skipped value:\n%s", configs)
	}
	for _, want := range []string{`type = "logs"`, `type = "snapshot"`} {
		if !strings.Contains(configs, want) {
			t.Errorf("no config sets %s:\n%s", want, configs)
		}
	}
}
