package generator

import "testing"

// A knob value names fields of the contract. A field that the behavior-overrides file skips has no
// attribute, so no config can set it: the pin leaves it out, and pins the fields that have an attribute.
// A name that is neither an attribute nor a skipped field still fails (TestValueRequiresUnknownFieldFails).
func TestPinChildrenLeavesOutASkippedField(t *testing.T) {
	s := &accSynth{skipped: []string{"Color.shade"}}
	color := &tfAttr{Name: "color", Component: "Color", Property: "color"}
	a := &tfAttr{Name: "colors", Attributes: []*tfAttr{color}}

	if err := s.pinChildren(a, "colors", map[string]any{"color": "#ff0000", "shade": "dark"}); err != nil {
		t.Fatalf("pinChildren: %v", err)
	}

	if got, ok := s.pins["colors.color"]; !ok || got.value != "#ff0000" || !got.strict {
		t.Errorf("pin of colors.color = %+v, %t, want the strict value #ff0000", got, ok)
	}
	if len(s.pins) != 1 {
		t.Errorf("pins = %v, want only colors.color", s.pins)
	}
	if !s.restricted["colors"] {
		t.Error("colors is not restricted to its pins")
	}
}

func TestPinChildrenRejectsAFieldThatIsNotSkipped(t *testing.T) {
	s := &accSynth{skipped: []string{"Color.shade"}}
	a := &tfAttr{Name: "colors", Attributes: []*tfAttr{{Name: "color", Component: "Color", Property: "color"}}}

	if err := s.pinChildren(a, "colors", map[string]any{"shades": "dark"}); err == nil {
		t.Fatal("pinChildren accepted the unknown name shades, want an error")
	}
}
