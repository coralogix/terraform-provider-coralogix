package generator

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// plainValues makes n distinct plain strings in YAML list form.
func plainValues(n int) string {
	var b strings.Builder
	for i := 1; i <= n; i++ {
		fmt.Fprintf(&b, "    - \"v%d\"\n", i)
	}
	return b.String()
}

// The errors of a distinct path that names a plain string, and of a distinctValues entry that does not fit its field.
func TestDistinctValuesErrors(t *testing.T) {
	tests := map[string]struct {
		file string
		edit func(*tfResource)
		want string
	}{
		"not a scalar kind": {file: "distinct:\n  - tags[].label\n", want: "not a string, an enum or an integer",
			edit: func(res *tfResource) { res.Attributes[2].Attributes[1].Kind = "Bool" }},
		"plain string without values": {file: "distinct:\n  - tags[].label\n", want: "Fix: add distinctValues with at least 12 values"},
		"too few plain values":        {file: "distinct:\n  - tags[].label\ndistinctValues:\n  tags[].label: [a, b]\n", want: "distinctValues has 2 values. Fix: give at least 12"},
		"values on an enum":           {file: "distinct:\n  - tags[].slot\ndistinctValues:\n  tags[].slot: [a]\n", want: "its values come from the schema"},
		"values on an integer":        {file: "distinct:\n  - codes[].order\ndistinctValues:\n  codes[].order: [\"1\"]\n", want: "its values come from the schema"},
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

// A plain string takes the values of distinctValues in order: the items of a list never repeat one,
// and the list stops at the number of values that the file gives.
func TestDistinctPlainStringTakesTheGivenValues(t *testing.T) {
	configs := distinctConfigs(t, distinctResource("first", "second", "third"), "distinct:\n  - tags[].slot\n  - tags[].label\ndistinctValues:\n  tags[].label:\n"+plainValues(14))
	seen := map[string]bool{}
	for _, config := range configs {
		values := fieldValues(config, "label")
		if len(slices.Compact(slices.Sorted(slices.Values(values)))) != len(values) {
			t.Errorf("label repeats a value in %v", values)
		}
		for i, v := range values {
			if want := fmt.Sprintf("v%d", i+1); v != want {
				t.Errorf("item %d takes %s, want %s", i, v, want)
			}
			seen[v] = true
		}
	}
	if !seen["v1"] || !seen["v2"] {
		t.Errorf("no config puts two items in the list: %v", seen)
	}
}

// A plain value that holds ${ or %{ is written as text, not as an HCL template.
func TestDistinctPlainValueEscapesTemplates(t *testing.T) {
	values := "    - \"${a}\"\n    - \"%{b}\"\n" + plainValues(10)
	configs := distinctConfigs(t, distinctResource("first", "second"), "distinct:\n  - tags[].slot\n  - tags[].label\ndistinctValues:\n  tags[].label:\n"+values)
	joined := strings.Join(configs, "\n")
	if !strings.Contains(joined, `label = "$${a}"`) {
		t.Errorf("no config escapes ${a}:\n%s", joined)
	}
	if strings.Contains(joined, `"${a}"`) {
		t.Errorf("a config holds ${a} as a template:\n%s", joined)
	}
}

func TestHclQuote(t *testing.T) {
	for in, want := range map[string]string{
		"100.64.0.0/14": `"100.64.0.0/14"`,
		"${foo}":        `"$${foo}"`,
		"%{if x}":       `"%%{if x}"`,
		`say "hi"`:      `"say \"hi\""`,
	} {
		if got := hclQuote(in); got != want {
			t.Errorf("hclQuote(%q) = %s, want %s", in, got, want)
		}
	}
}
