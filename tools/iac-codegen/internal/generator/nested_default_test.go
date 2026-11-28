package generator

import (
	"path/filepath"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
)

// A new resource needs no override when the API adds an optional, presence-tracked field with a server
// default to a nested message. The messages of the fixture sit behind allOf wrappers, in a set, and in a
// set within a set. Every change of the probe must pass, and the generated acceptance configs must set
// each new field and omit it.
func TestProbeNestedServerDefaultInNewResource(t *testing.T) {
	results, err := Probe(ProbeOptions{
		Resource:    "NestedDefaultThing",
		OpenAPIPath: filepath.Join("testdata", "nested-default.yaml"),
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, result := range results {
		if !result.Passed {
			t.Errorf("%s: %s %s", result.Change, result.Component, result.Problem)
		}
	}
}

// A released resource keeps the rule that a nested server default inside a set needs a response that
// requires the field: its API may return the item without the default. A new resource follows the
// response default of the contract, when the field tracks presence.
func TestCheckSetItemDefaultRules(t *testing.T) {
	field := func(requiredByResponse bool, responseDefault *string, presence bool) *model.Field {
		def := "true"
		return &model.Field{
			Type:   &model.Type{Kind: model.Bool},
			Attrs:  model.Attrs{Required: requiredByResponse, Default: responseDefault, Presence: presence},
			Create: &model.Attrs{Default: &def, Presence: presence},
		}
	}
	enum := func(responseDefault *string) *model.Field {
		f := field(false, responseDefault, false)
		f.Type = &model.Type{Kind: model.Enum}
		return f
	}
	declared := "true"
	inSet := attrPath{"rules", anySetItem, "enabled"}
	inSetInSet := attrPath{"rules", anySetItem, "filters", anySetItem, "enabled"}
	tests := []struct {
		name    string
		policy  model.Policy
		path    attrPath
		field   *model.Field
		wantErr bool
	}{
		{"new, response default, in a set", model.Policy{}, inSet, field(false, &declared, true), false},
		{"new, response default, in a set within a set", model.Policy{}, inSetInSet, field(false, &declared, true), false},
		{"new, response default without presence, in a set", model.Policy{}, inSet, field(false, &declared, false), true},
		{"new, response default without presence, in a set within a set", model.Policy{}, inSetInSet, field(false, &declared, false), true},
		{"new, enum with a response default, in a set", model.Policy{}, inSet, enum(&declared), false},
		{"new, enum with a response default, in a set within a set", model.Policy{}, inSetInSet, enum(&declared), false},
		{"new, enum without a response default, in a set", model.Policy{}, inSet, enum(nil), true},
		{"released, enum with a response default, in a set", model.Policy{Existing: true}, inSet, enum(&declared), false},
		{"new, no response default, in a set", model.Policy{}, inSet, field(false, nil, true), true},
		{"new, no response default, in a set within a set", model.Policy{}, inSetInSet, field(false, nil, true), true},
		{"new, required by the response, in a set", model.Policy{}, inSet, field(true, nil, true), false},
		{"released, response default, in a set", model.Policy{Existing: true}, inSet, field(false, &declared, true), false},
		{"released, response default, in a set within a set", model.Policy{Existing: true}, inSetInSet, field(false, &declared, true), true},
		{"released, required by the response, in a set", model.Policy{Existing: true}, inSet, field(true, nil, true), false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := checkSetItemDefault(test.policy, test.path, test.field)
			if (err != nil) != test.wantErr {
				t.Fatalf("error = %v, want error: %t", err, test.wantErr)
			}
		})
	}
}
