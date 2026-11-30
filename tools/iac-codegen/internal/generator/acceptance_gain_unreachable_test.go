package generator

import "testing"

// An enum value below an arm that the sweep never sets, or below an attribute that no arm of a
// typedArms type has, gains nothing. Otherwise the sweep would pick the parent for ever and stop
// before it set the arms that it can reach.
func TestGainIgnoresWhatNoConfigCanSet(t *testing.T) {
	enum := func(name string) *tfAttr {
		return &tfAttr{Name: name, Kind: "String", Optional: true, Validators: []string{`stringvalidator.OneOf("a", "b")`}}
	}
	reachable := &tfAttr{Name: "reachable", Kind: "SingleNested", Optional: true, OneOfGroup: "reachable,refused", Attributes: []*tfAttr{enum("mode")}}
	refusedArm := &tfAttr{Name: "refused", Kind: "SingleNested", Optional: true, OneOfGroup: "reachable,refused",
		Validators: []string{"unsupported(\"no\")"}, Attributes: []*tfAttr{enum("mode")}}

	s := testSynth(t, "")
	parent := &tfAttr{Name: "parent", Kind: "SingleNested", Optional: true, Attributes: []*tfAttr{reachable}}
	if got := s.gain(parent, "parent"); got != sweepArmWeight+1 {
		t.Fatalf("gain with the reachable arm = %d, want %d", got, sweepArmWeight+1)
	}
	parent.Attributes = []*tfAttr{refusedArm}
	if got := s.gain(parent, "parent"); got != 0 {
		t.Fatalf("gain below a refused arm = %d, want 0", got)
	}

	// The type of a typedArms object has two arms. A rule keeps the first of field and nested, so
	// the nested attribute is in no config.
	nested := &tfAttr{Name: "nested", Kind: "SingleNested", Optional: true, TypedArm: true, Attributes: []*tfAttr{enum("mode")}}
	field := &tfAttr{Name: "field", Kind: "String", Optional: true, TypedArm: true}
	kind := &tfAttr{Name: "type", Kind: "String", Required: true, Validators: []string{`stringvalidator.OneOf("one")`}}
	kind.Typed = &typedInfo{
		Has:   map[string][]string{"one": {"field", "nested"}},
		Rules: map[string][]typedRule{"one": {{Kind: "exactlyOneOf", Names: []string{"field", "nested"}}}},
		Attrs: []*tfAttr{field, nested},
	}
	if never := s.neverSetInArms([]*tfAttr{kind, field, nested}); !never["nested"] || never["field"] {
		t.Fatalf("never set = %v, want only nested", never)
	}
	object := &tfAttr{Name: "object", Kind: "SingleNested", Optional: true, Attributes: []*tfAttr{kind, field, nested}}
	if got := s.gain(object, "object"); got != 1 {
		// The type attribute holds the value "one" that no config has set.
		t.Fatalf("gain = %d, want 1 for the value of the type only", got)
	}
}
