package generator

import (
	"reflect"
	"strings"
	"testing"
)

// enumList is a list or set of enum values of a new resource: the validator of its elements states the
// values.
func enumList(kind string, validators []string, values ...string) *tfAttr {
	var quoted []string
	for _, v := range values {
		quoted = append(quoted, `"`+v+`"`)
	}
	return &tfAttr{Name: "tags", Kind: kind, ElementType: "types.StringType", Optional: true, Validators: validators,
		EnumSchema: "Tag", ElemValidators: []string{"stringvalidator.OneOf(" + strings.Join(quoted, ", ") + ")"}}
}

func allValuesResource(existing bool, attrs ...*tfAttr) *tfResource {
	return &tfResource{Package: "p", CRUD: &crudData{TypeName: "board", IDAttr: "id", Resource: "Board", Existing: existing},
		Attributes: append([]*tfAttr{{Name: "name", Kind: "String", Required: true}}, attrs...)}
}

// allValuesSteps returns the steps of the values-and-choices subtest that set a list with its values.
func allValuesStepsOf(t *testing.T, res *tfResource, fileText string) (all []*accStep, steps []*accStep) {
	t.Helper()
	file := testSynth(t, fileText).file
	data, err := buildAcceptance(res, "example.com/provider", file, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, step := range data.Variants {
		if strings.Contains(step.Config, ", ") && strings.Contains(step.Config, "tags = [") {
			steps = append(steps, step)
		}
	}
	return data.Variants, steps
}

func checkValue(step *accStep, path string) (string, bool) {
	for _, c := range step.Checks {
		if c.Path == path {
			return c.Value, true
		}
	}
	return "", false
}

// A list of enum values gets a step that sends all its values, in reverse order, and checks the count and
// each position.
func TestAllValuesStepSendsEveryValueReversed(t *testing.T) {
	res := allValuesResource(false, enumList("List", nil, "a", "b", "c", "d"))
	all, steps := allValuesStepsOf(t, res, "")
	if len(steps) != 1 {
		t.Fatalf("got %d steps with a long list, want 1: %v", len(steps), all)
	}
	if !strings.Contains(steps[0].Config, `tags = ["d", "c", "b", "a"]`) {
		t.Errorf("the step does not hold the values in reverse order:\n%s", steps[0].Config)
	}
	if last := all[len(all)-1]; last != steps[0] {
		t.Errorf("the all-values step is not the last step")
	}
	for i, step := range all {
		if step.N != i+1 {
			t.Errorf("step %d has number %d", i+1, step.N)
		}
	}
	for path, want := range map[string]string{"tags.#": "4", "tags.0": "d", "tags.1": "c", "tags.2": "b", "tags.3": "a"} {
		if got, ok := checkValue(steps[0], path); !ok || got != want {
			t.Errorf("check %s = %q (found %v), want %q", path, got, ok, want)
		}
	}
}

// A set has no order: only its size is checked.
func TestAllValuesStepChecksOnlyTheSizeOfASet(t *testing.T) {
	_, steps := allValuesStepsOf(t, allValuesResource(false, enumList("Set", nil, "a", "b", "c")), "")
	if len(steps) != 1 {
		t.Fatalf("got %d steps, want 1", len(steps))
	}
	if got, ok := checkValue(steps[0], "tags.#"); !ok || got != "3" {
		t.Errorf("check tags.# = %q (found %v), want 3", got, ok)
	}
	if _, ok := checkValue(steps[0], "tags.0"); ok {
		t.Errorf("a set has a check for a position: %v", steps[0].Checks)
	}
}

// A value that the file skips is not in the list.
func TestAllValuesStepLeavesOutASkippedValue(t *testing.T) {
	_, steps := allValuesStepsOf(t, allValuesResource(false, enumList("List", nil, "a", "b", "c", "d")),
		"skipValues:\n  Tag:\n    values: [c]\n    reason: test\n")
	if len(steps) != 1 || !strings.Contains(steps[0].Config, `tags = ["d", "b", "a"]`) {
		t.Fatalf("want one step with d, b, a: %v", steps)
	}
}

// A size validator caps the list: the step takes the first values of the reversed list.
func TestAllValuesStepStopsAtTheSizeLimit(t *testing.T) {
	res := allValuesResource(false, enumList("List", []string{"listvalidator.SizeAtMost(2)"}, "a", "b", "c", "d"))
	_, steps := allValuesStepsOf(t, res, "")
	if len(steps) != 1 || !strings.Contains(steps[0].Config, `tags = ["d", "c"]`) {
		t.Fatalf("want one step with d, c: %v", steps)
	}
	if got, _ := checkValue(steps[0], "tags.#"); got != "2" {
		t.Errorf("check tags.# = %q, want 2", got)
	}
}

// maxElements lowers the number of values. 1 turns the step off for the list.
func TestAllValuesStepFollowsMaxElements(t *testing.T) {
	res := func() *tfResource { return allValuesResource(false, enumList("List", nil, "a", "b", "c", "d")) }
	if _, steps := allValuesStepsOf(t, res(), "maxElements:\n  tags: 1\n"); len(steps) != 0 {
		t.Errorf("maxElements 1 left %d all-values steps", len(steps))
	}
	_, steps := allValuesStepsOf(t, res(), "maxElements:\n  tags: 3\n")
	if len(steps) != 1 || !strings.Contains(steps[0].Config, `tags = ["d", "c", "b"]`) {
		t.Fatalf("want one step with d, c, b: %v", steps)
	}
}

// A list that has two values after the skip gets the step. A list with one value does not.
func TestAllValuesStepNeedsTwoValues(t *testing.T) {
	_, steps := allValuesStepsOf(t, allValuesResource(false, enumList("List", nil, "a", "b", "c")), "skipValues:\n  Tag:\n    values: [a]\n    reason: test\n")
	if len(steps) != 1 || !strings.Contains(steps[0].Config, `tags = ["c", "b"]`) {
		t.Errorf("a list with two values has no step: %v", steps)
	}
	_, steps = allValuesStepsOf(t, allValuesResource(false, enumList("List", nil, "a", "b")), "skipValues:\n  Tag:\n    values: [a]\n    reason: test\n")
	if len(steps) != 0 {
		t.Errorf("a list with one value has %d steps", len(steps))
	}
}

// A list below a oneOf arm that the full config does not take gets its step too.
func TestAllValuesStepReachesAListBelowAnotherArm(t *testing.T) {
	const group = "first,second"
	res := allValuesResource(false,
		&tfAttr{Name: "first", Kind: "SingleNested", Optional: true, OneOfGroup: group, Component: "Pick", Property: "first", Attributes: []*tfAttr{{Name: "note", Kind: "String", Optional: true}}},
		&tfAttr{Name: "second", Kind: "SingleNested", Optional: true, OneOfGroup: group, Component: "Pick", Property: "second", Attributes: []*tfAttr{enumList("List", nil, "a", "b", "c")}})
	_, steps := allValuesStepsOf(t, res, "")
	if len(steps) != 1 || !strings.Contains(steps[0].Config, `tags = ["c", "b", "a"]`) {
		t.Fatalf("want one step with c, b, a: %v", steps)
	}
	if got, _ := checkValue(steps[0], "second.tags.#"); got != "3" {
		t.Errorf("check second.tags.# = %q, want 3", got)
	}
}

// A list of enum values below a list of objects is set with all its values in an element.
func TestAllValuesStepReachesAListInAnElement(t *testing.T) {
	rows := &tfAttr{Name: "rows", Kind: "ListNested", Optional: true, Attributes: []*tfAttr{enumList("List", nil, "a", "b", "c")}}
	_, steps := allValuesStepsOf(t, allValuesResource(false, rows), "")
	if len(steps) != 1 || !strings.Contains(steps[0].Config, `tags = ["c", "b", "a"]`) {
		t.Fatalf("want one step with c, b, a: %v", steps)
	}
	if got, _ := checkValue(steps[0], "rows.0.tags.#"); got != "3" {
		t.Errorf("check rows.0.tags.# = %q, want 3", got)
	}
}

// A released resource gets the step too, for each path of its list.
func TestAllValuesStepForAnExistingResource(t *testing.T) {
	_, steps := allValuesStepsOf(t, allValuesResource(true, enumList("List", nil, "a", "b", "c")), "")
	if len(steps) != 1 || !strings.Contains(steps[0].Config, `tags = ["c", "b", "a"]`) {
		t.Fatalf("want one step with c, b, a: %v", steps)
	}
}

// A resource with an enum string and no list of enums gets no step after the sweep of its values.
func TestAllValuesStepSkipsAResourceWithoutEnumLists(t *testing.T) {
	file := testSynth(t, "").file
	data, err := buildAcceptance(sweepResource(), "example.com/provider", file, nil)
	if err != nil {
		t.Fatal(err)
	}
	s := testSynth(t, "")
	res := sweepResource()
	s.cov = map[string]bool{}
	if _, _, err := s.attrs(res.Attributes, "", "", accFull, true); err != nil {
		t.Fatal(err)
	}
	steps, err := s.sweepSteps(res)
	if err != nil {
		t.Fatal(err)
	}
	if len(data.Variants) != len(steps) {
		t.Errorf("got %d steps, want the %d of the sweep", len(data.Variants), len(steps))
	}
	for i, step := range steps {
		if data.Variants[i].Config != step.Config || !reflect.DeepEqual(data.Variants[i].Checks, step.Checks) {
			t.Errorf("step %d differs from the sweep step", i+1)
		}
	}
}

// enumListWithZero is an enum list of a released resource: the enums line names the values, and may
// give the zero value of the enum a Terraform value.
func enumListWithZero(zero *enumOption) *tfAttr {
	a := enumList("List", nil, "a", "b", "c")
	a.ElemValidators = nil
	a.EnumChoices = []enumOption{{API: "T_A", TF: "a"}, {API: "T_B", TF: "b"}, {API: "T_C", TF: "c"}}
	a.EnumZeroChoice = zero
	return a
}

// The zero value of an enum comes first in the contract, so the all-values step sends it last.
func TestAllValuesStepSendsTheZeroValue(t *testing.T) {
	a := enumListWithZero(&enumOption{API: "T_UNSPECIFIED", TF: "z"})
	_, steps := allValuesStepsOf(t, allValuesResource(true, a), "")
	if len(steps) != 1 || !strings.Contains(steps[0].Config, `tags = ["c", "b", "a", "z"]`) {
		t.Fatalf("want one step with c, b, a, z: %v", steps)
	}
	if got, ok := checkValue(steps[0], "tags.#"); !ok || got != "4" {
		t.Errorf("tags.# = %q (found %v), want 4", got, ok)
	}
}

// Without a zero value with a Terraform value (no zero line, or zeroNull), the step has no zero.
func TestAllValuesStepLeavesOutAnUnmappedZeroValue(t *testing.T) {
	_, steps := allValuesStepsOf(t, allValuesResource(true, enumListWithZero(nil)), "")
	if len(steps) != 1 || !strings.Contains(steps[0].Config, `tags = ["c", "b", "a"]`) {
		t.Fatalf("want one step with c, b, a: %v", steps)
	}
}

// A released resource without inferred validators can get a new enum list that has no enums line
// and no validator. The step takes the contract values, as enumSpellings does.
func TestAllValuesStepTakesTheContractValues(t *testing.T) {
	a := enumList("List", nil)
	a.ElemValidators = nil
	a.ContractEnum = []string{"T_A", "T_B", "T_C"}
	_, steps := allValuesStepsOf(t, allValuesResource(true, a), "")
	if len(steps) != 1 || !strings.Contains(steps[0].Config, `tags = ["T_C", "T_B", "T_A"]`) {
		t.Fatalf("want one step with T_C, T_B, T_A: %v", steps)
	}
}
