package generator

import (
	"strings"
	"testing"
)

const onePerValueFile = "onePerValue:\n  codes:\n    by: kind\n    numbered: order\n"

func onePerValueResource() *tfResource {
	return &tfResource{Package: "p", CRUD: &crudData{TypeName: "thing", IDAttr: "id", Resource: "Thing"}, Attributes: []*tfAttr{
		{Name: "name", Kind: "String", Required: true},
		{Name: "codes", Kind: "ListNested", Optional: true, Attributes: []*tfAttr{
			{Name: "enabled", Kind: "Bool", Optional: true},
			{Name: "kind", Kind: "String", Required: true, Validators: []string{`stringvalidator.OneOf("KIND_A", "KIND_B", "KIND_C")`}},
			{Name: "order", Kind: "Int32", Optional: true},
		}},
	}}
}

func onePerValueConfig(t *testing.T, fileText string, mode accMode, res *tfResource) (string, []accCheck, error) {
	t.Helper()
	s := testSynth(t, fileText)
	s.cov = map[string]bool{}
	return s.attrs(res.Attributes, "", "", mode, true)
}

// A one-per-value list holds one object for each value of the enum field, numbered by position, in the
// full and in the updated config: the server adds the missing ones, so fewer would read back as more.
func TestOnePerValueListHoldsOneObjectForEachValue(t *testing.T) {
	for name, test := range map[string]struct {
		mode    accMode
		enabled string
	}{"full": {accFull, "true"}, "updated": {accUpdated, "false"}} {
		t.Run(name, func(t *testing.T) {
			body, checks, err := onePerValueConfig(t, onePerValueFile, test.mode, onePerValueResource())
			if err != nil {
				t.Fatal(err)
			}
			for i, kind := range []string{"KIND_A", "KIND_B", "KIND_C"} {
				want := `enabled = ` + test.enabled + "\n" + `    kind = "` + kind + `"` + "\n" + `    order = ` + string(rune('0'+i))
				if !strings.Contains(body, want) {
					t.Errorf("no object for %s in\n%s", kind, body)
				}
			}
			if got := strings.Count(body, "kind = "); got != 3 {
				t.Errorf("%d objects, want 3:\n%s", got, body)
			}
			var paths []string
			for _, c := range checks {
				paths = append(paths, c.Path+"="+c.Value)
			}
			for _, want := range []string{"codes.#=3", "codes.0.kind=KIND_A", "codes.2.kind=KIND_C", "codes.1.order=1"} {
				if !strings.Contains(strings.Join(paths, " "), want) {
					t.Errorf("no check %s in %v", want, paths)
				}
			}
		})
	}
}

// Without the line the list holds one object, as it always did.
func TestListWithoutOnePerValueLineHoldsOneObject(t *testing.T) {
	body, _, err := onePerValueConfig(t, "", accFull, onePerValueResource())
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(body, "kind = "); got != 1 {
		t.Fatalf("%d objects, want 1:\n%s", got, body)
	}
}

// Without numbered, the objects set no position.
func TestOnePerValueWithoutNumberedLeavesTheFieldToTheConfig(t *testing.T) {
	body, _, err := onePerValueConfig(t, "onePerValue:\n  codes:\n    by: kind\n", accFull, onePerValueResource())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(body, "kind = ") != 3 || strings.Contains(body, "order = 2") {
		t.Fatalf("want three objects with the made-up order:\n%s", body)
	}
}

// Every sweep step that has the list holds the whole list, and the sweep still sets the other enums.
func TestOnePerValueListIsWholeInEverySweepStep(t *testing.T) {
	res := onePerValueResource()
	res.Attributes = append(res.Attributes, &tfAttr{Name: "state", Kind: "String", Optional: true, EnumSchema: "State", EnumChoices: []enumOption{{"STATE_ONE", "one"}, {"STATE_TWO", "two"}}})
	s := testSynth(t, onePerValueFile)
	s.cov = map[string]bool{}
	if _, _, err := s.attrs(res.Attributes, "", "", accFull, true); err != nil {
		t.Fatal(err)
	}
	steps, err := s.sweepSteps(res)
	if err != nil {
		t.Fatal(err)
	}
	all := ""
	for _, step := range steps {
		all += step.Config
		// A step can hold several copies of the resource: each has the whole list.
		if strings.Count(step.Config, "kind = ") != 3*strings.Count(step.Config, "codes =") {
			t.Errorf("a step holds a partial list:\n%s", step.Config)
		}
	}
	if !strings.Contains(all, `state = "two"`) {
		t.Fatalf("the sweep does not set the other enum:\n%s", all)
	}
}

func TestOnePerValueLineProblemsAreErrors(t *testing.T) {
	for name, test := range map[string]struct {
		file string
		edit func(*tfResource)
		want string
	}{
		"no such field":    {"onePerValue:\n  codes:\n    by: missing\n", nil, `no field "missing"`},
		"not an enum":      {"onePerValue:\n  codes:\n    by: enabled\n", nil, "no enum field"},
		"no such numbered": {"onePerValue:\n  codes:\n    by: kind\n    numbered: missing\n", nil, `no field "missing"`},
		"numbered is text": {"onePerValue:\n  codes:\n    by: kind\n    numbered: kind2\n", func(r *tfResource) {
			r.Attributes[1].Attributes = append(r.Attributes[1].Attributes, &tfAttr{Name: "kind2", Kind: "String", Optional: true})
		}, "the position is an integer"},
		"a set": {onePerValueFile, func(r *tfResource) { r.Attributes[1].Kind = "SetNested" }, "only a list of objects"},
	} {
		t.Run(name, func(t *testing.T) {
			res := onePerValueResource()
			if test.edit != nil {
				test.edit(res)
			}
			_, _, err := onePerValueConfig(t, test.file, accFull, res)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("err = %v, want %q", err, test.want)
			}
		})
	}
}

// A line that names no attribute, or one that no config reaches, fails the generator, so a stale line
// cannot stay.
func TestOnePerValueLineThatNamesNothingFails(t *testing.T) {
	s := testSynth(t, "onePerValue:\n  missing:\n    by: kind\n")
	if err := s.checkOnePerValue(); err == nil || !strings.Contains(err.Error(), `"missing" is not an attribute`) {
		t.Fatalf("err = %v", err)
	}
	s = testSynth(t, onePerValueFile)
	s.known["codes"] = true
	if err := s.checkOnePerValue(); err == nil || !strings.Contains(err.Error(), "set by no config") {
		t.Fatalf("err = %v", err)
	}
	s.onePerValueUsed = map[string]bool{"codes": true}
	if err := s.checkOnePerValue(); err != nil {
		t.Fatal(err)
	}
}
