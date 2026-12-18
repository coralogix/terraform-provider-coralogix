package acceptance

import (
	"strings"
	"testing"
)

func TestParseReadsDistinctValues(t *testing.T) {
	f, err := Parse([]byte("resource: R\ndistinct:\n  - a[].b\ndistinctValues:\n  a[].b:\n    - one\n    - two\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got := f.DistinctValues["a[].b"]; len(got) != 2 || got[0] != "one" || got[1] != "two" {
		t.Fatalf("distinctValues = %v", f.DistinctValues)
	}
}

func TestParseRejectsBadDistinctValues(t *testing.T) {
	tests := map[string]struct {
		text string
		want string
	}{
		"distinctValues not distinct": {"resource: R\ndistinctValues:\n  a[].b: [x]\n", "distinctValues.a[].b: the path is not in distinct"},
		"distinctValues empty":        {"resource: R\ndistinct:\n  - a[].b\ndistinctValues:\n  a[].b: [x, \"\"]\n", "distinctValues.a[].b[1] is empty"},
		"distinctValues twice":        {"resource: R\ndistinct:\n  - a[].b\ndistinctValues:\n  a[].b: [x, y, x]\n", `the value "x" is listed twice`},
		"distinctValues backtick":     {"resource: R\ndistinct:\n  - a[].b\ndistinctValues:\n  a[].b: [x, \"a`b\"]\n", "distinctValues.a[].b[1] holds a backtick"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := Parse([]byte(test.text))
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("err = %v, want %q", err, test.want)
			}
		})
	}
}
