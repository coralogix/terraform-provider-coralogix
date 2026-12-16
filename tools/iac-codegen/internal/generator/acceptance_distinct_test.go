package generator

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/coralogix/terraform-provider-coralogix/tools/iac-codegen/internal/acceptance"
)

// distinctResource has two lists whose items must differ in a field: the codes, which hold a kind
// and an order (an integer that the API wants unique in the list), and the tags, which hold a slot
// (an enum that the API wants unique in the list).
//
//	codes[]: kind (a, b, c), order (integer from 1, at most 5)
//	tags[]:  slot (the values of the argument), label
func distinctResource(slots ...string) *tfResource {
	options := []enumOption{{"SLOT_UNSPECIFIED", "unspecified"}}
	for _, slot := range slots {
		options = append(options, enumOption{"SLOT_" + strings.ToUpper(slot), slot})
	}
	return &tfResource{Package: "p", CRUD: &crudData{TypeName: "case", IDAttr: "id", Resource: "Case"}, Attributes: []*tfAttr{
		{Name: "name", Kind: "String", Required: true},
		{Name: "codes", Kind: "ListNested", Optional: true, Attributes: []*tfAttr{
			{Name: "kind", Kind: "String", Required: true, EnumSchema: "Kind", EnumChoices: []enumOption{{"KIND_A", "a"}, {"KIND_B", "b"}, {"KIND_C", "c"}}},
			{Name: "order", Kind: "Int64", Required: true, Validators: []string{"int64validator.Between(1, 5)"}},
		}},
		{Name: "tags", Kind: "ListNested", Optional: true, Attributes: []*tfAttr{
			{Name: "slot", Kind: "String", Required: true, EnumSchema: "Slot", EnumChoices: options},
			{Name: "label", Kind: "String", Optional: true},
		}},
	}}
}

// distinctConfigs returns the full config and the config of every sweep step, each as the resource
// blocks that it holds.
func distinctConfigs(t *testing.T, res *tfResource, fileText string) []string {
	t.Helper()
	s := testSynth(t, fileText)
	if len(s.file.Distinct) != 0 {
		plan, err := newDistinctPlan(res, s.file)
		if err != nil {
			t.Fatal(err)
		}
		s.distinct = plan
	}
	s.cov = map[string]bool{}
	full, _, err := s.attrs(res.Attributes, "", "", accFull, true)
	if err != nil {
		t.Fatal(err)
	}
	configs := []string{full}
	steps, err := s.sweepSteps(res)
	if err != nil {
		t.Fatal(err)
	}
	for _, step := range steps {
		configs = append(configs, strings.Split(step.Config, "\nresource ")...)
	}
	return configs
}

func fieldValues(config, field string) []string {
	var out []string
	for _, m := range regexp.MustCompile(`(?m)^\s*`+field+` = "?([^"\n]*)"?$`).FindAllStringSubmatch(config, -1) {
		out = append(out, m[1])
	}
	return out
}

// Each list of a config gives its items other values of the field, and the configs together set every
// value that the field accepts. The expected values come from the schema.
func TestDistinctGivesEachItemAnotherValue(t *testing.T) {
	res := distinctResource("first", "second", "third")
	configs := distinctConfigs(t, res, "distinct:\n  - codes[].order\n  - tags[].slot\n")
	seen := map[string]bool{}
	for _, config := range configs {
		for _, field := range []string{"order", "slot"} {
			values := fieldValues(config, field)
			sorted := slices.Clone(values)
			slices.Sort(sorted)
			if len(slices.Compact(sorted)) != len(values) {
				t.Errorf("%s repeats a value in %v:\n%s", field, values, config)
			}
			for _, v := range values {
				seen[field+"="+v] = true
			}
		}
	}
	for _, want := range []string{"slot=first", "slot=second", "slot=third", "order=1", "order=2"} {
		if !seen[want] {
			t.Errorf("no config sets %s", want)
		}
	}
	// The sweep sends the zero value too, as it does for any enum, but after the business values.
	if values := fieldValues(configs[0], "slot"); len(values) != 1 || values[0] == "unspecified" {
		t.Errorf("the full config sets %v, want the first business value", values)
	}
	if len(configs[0]) == 0 || fieldValues(configs[0], "order")[0] != "1" || fieldValues(configs[0], "slot")[0] != "first" {
		t.Errorf("the full config does not start at the first value:\n%s", configs[0])
	}
}

// A kind that the API adds later needs no line: the list takes one more item, with the next value.
func TestDistinctNeedsNoEditForANewEnumValue(t *testing.T) {
	for _, slots := range [][]string{{"first", "second"}, {"first", "second", "third", "fourth", "fifth"}} {
		configs := distinctConfigs(t, distinctResource(slots...), "distinct:\n  - tags[].slot\n")
		seen := map[string]bool{}
		for _, config := range configs {
			values := fieldValues(config, "slot")
			if len(slices.Compact(slices.Sorted(slices.Values(values)))) != len(values) {
				t.Errorf("slot repeats a value in %v", values)
			}
			for _, v := range values {
				seen[v] = true
			}
		}
		for _, slot := range slots {
			if !seen[slot] {
				t.Errorf("slots %v: no config sets %s", slots, slot)
			}
		}
	}
}

// An integer counts up from its minimum, within its maximum: a list of more items than the maximum
// allows is split over more copies.
func TestDistinctIntegerStaysBelowItsMaximum(t *testing.T) {
	res := distinctResource("first")
	res.Attributes[1].Attributes[1].Validators = []string{"int64validator.Between(3, 4)"}
	configs := distinctConfigs(t, res, "distinct:\n  - codes[].order\n")
	for _, config := range configs {
		for _, v := range fieldValues(config, "order") {
			if v != "3" && v != "4" {
				t.Errorf("order %s is outside 3..4:\n%s", v, config)
			}
		}
	}
}

// Without the key the items repeat the value, as before.
func TestWithoutDistinctItemsRepeatTheValue(t *testing.T) {
	configs := distinctConfigs(t, distinctResource("first", "second", "third"), "")
	repeated := false
	for _, config := range configs {
		values := fieldValues(config, "order")
		repeated = repeated || len(values) > 1 && len(slices.Compact(slices.Sorted(slices.Values(values)))) < len(values)
	}
	if !repeated {
		t.Error("the fixture does not show the problem that the key solves")
	}
}

func TestDistinctErrors(t *testing.T) {
	tests := map[string]struct {
		file string
		edit func(*tfResource)
		want string
	}{
		"no attribute":           {file: "distinct:\n  - codes[].missing\n", want: `distinct[0] "codes[].missing" names no attribute`},
		"not below a list":       {file: "distinct:\n  - name\n", want: "is not below the items of a list"},
		"not an enum or integer": {file: "distinct:\n  - tags[].label\n", want: "not an enum or an integer"},
		"an object":              {file: "distinct:\n  - codes[]\n", want: "names an object"},
		"list without []":        {file: "distinct:\n  - codes.order\n", want: "without []"},
		"values line":            {file: "distinct:\n  - codes[].order\nvalues:\n  codes[].order: \"1\"\n", want: "values.codes[].order also sets it"},
		"wildcard values":        {file: "distinct:\n  - codes[].order\nvalues:\n  \"**.order\": \"1\"\n", want: "values.**.order also sets it"},
		"listed twice":           {file: "distinct:\n  - codes[].order\n  - codes[].order\n", want: "is listed twice"},
		"skipped":                {file: "distinct:\n  - codes[].order\nskip:\n  - codes[].order\n", want: "also in skip"},
		"too few values": {file: "distinct:\n  - tags[].slot\n", want: "needs at least 4 items, and the field has 3 usable values",
			edit: func(res *tfResource) { res.Attributes[2].Validators = []string{"listvalidator.SizeAtLeast(4)"} }},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			res := distinctResource("first", "second")
			if test.edit != nil {
				test.edit(res)
			}
			s := testSynthErr(t, test.file)
			var err error
			if s.err != nil {
				err = s.err
			} else if s.s.file != nil {
				_, err = newDistinctPlan(res, s.s.file)
			}
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("err = %v, want %q", err, test.want)
			}
		})
	}
}

type parsedSynth struct {
	s   *accSynth
	err error
}

// testSynthErr reads the file and returns the error of the read, which is where the file model
// rejects a path.
func testSynthErr(t *testing.T, fileText string) parsedSynth {
	t.Helper()
	file, err := acceptance.Parse([]byte("resource: R\n" + fileText))
	if err != nil {
		return parsedSynth{err: err}
	}
	return parsedSynth{s: &accSynth{file: file}}
}

// A distinct path that no config sets is an error: its list is left out of every config.
func TestDistinctRefusesAPathThatNoConfigSets(t *testing.T) {
	res := distinctResource("first", "second")
	res.Attributes[2].Optional = true
	file, err := acceptance.Parse([]byte("resource: R\ndistinct:\n  - tags[].slot\nskip:\n  - tags\n"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := buildAcceptance(res, "example.com/provider", file, nil); err == nil || !strings.Contains(err.Error(), "is not set by any config") {
		t.Fatalf("err = %v, want a path that no config sets", err)
	}
}

// The golden acceptance test of a resource whose lists use the key.
func TestGoldenAcceptanceDistinct(t *testing.T) {
	file, err := acceptance.Parse([]byte("resource: R\ndistinct:\n  - codes[].order\n  - tags[].slot\n"))
	if err != nil {
		t.Fatal(err)
	}
	data, err := buildAcceptance(distinctResource("first", "second", "third"), "example.com/provider", file, nil)
	if err != nil {
		t.Fatal(err)
	}
	got, err := renderAcceptance(data)
	if err != nil {
		t.Fatal(err)
	}
	golden := filepath.Join("testdata", "golden", "distinctthing-acceptance", "acceptance_test.go")
	if *updateGolden {
		if err := os.MkdirAll(filepath.Dir(golden), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(golden, got, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	if string(want) != string(got) {
		t.Fatal("golden acceptance test differs; run go test ./internal/generator -run TestGoldenAcceptanceDistinct -update")
	}
}

// An integer with no minimum starts at 1, or at its maximum when that is lower. Every value is within
// the bounds of the field.
func TestDistinctIntegerWithoutMinimumStaysWithinTheMaximum(t *testing.T) {
	for _, high := range []int{-3, 0, 1, 2} {
		a := &tfAttr{Name: "order", Kind: "Int64", Required: true, Validators: []string{fmt.Sprintf("int64validator.AtMost(%d)", high)}}
		values := distinctValueNames(a, nil)
		if len(values) == 0 {
			t.Fatalf("maximum %d: no value", high)
		}
		for _, v := range values {
			n, err := strconv.Atoi(v)
			if err != nil || n > high {
				t.Errorf("maximum %d: value %s is above it", high, v)
			}
		}
		if want := min(1, high); values[0] != strconv.Itoa(want) {
			t.Errorf("maximum %d: starts at %s, want %d", high, values[0], want)
		}
	}
	a := &tfAttr{Name: "order", Kind: "Int64", Required: true, Validators: []string{"int64validator.Between(3, 4)"}}
	for _, v := range distinctValueNames(a, nil) {
		if v != "3" && v != "4" {
			t.Errorf("value %s is outside 3..4", v)
		}
	}
}
