package acceptance

import (
	"strings"
	"testing"
)

func TestParseOnePerValue(t *testing.T) {
	f, err := Parse([]byte("resource: R\nonePerValue:\n  a.codes:\n    by: kind\n    numbered: order\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got := f.OnePerValue["a.codes"]; got.By != "kind" || got.Numbered != "order" {
		t.Fatalf("got %+v", got)
	}
}

func TestParseOnePerValueRefusesWrongLines(t *testing.T) {
	for name, test := range map[string]struct{ text, want string }{
		"no by":              {"onePerValue:\n  codes: {}\n", "onePerValue.codes.by"},
		"by is a path":       {"onePerValue:\n  codes: {by: a.kind}\n", "onePerValue.codes.by"},
		"numbered is a path": {"onePerValue:\n  codes: {by: kind, numbered: a.order}\n", "onePerValue.codes.numbered"},
		"numbered is by":     {"onePerValue:\n  codes: {by: kind, numbered: kind}\n", "numbered is also by"},
		"bad path":           {"onePerValue:\n  Codes: {by: kind}\n", "not a field path"},
		"unknown key":        {"onePerValue:\n  codes: {by: kind, other: x}\n", "other"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := Parse([]byte("resource: R\n" + test.text))
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("err = %v, want %q", err, test.want)
			}
		})
	}
}
