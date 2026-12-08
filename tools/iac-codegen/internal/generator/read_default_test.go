package generator

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/source"
)

// runSemantics writes the semantics test file name of testdata into the generated package out, and
// runs the tests of that package.
func runSemantics(t *testing.T, out, name string) {
	t.Helper()
	input, _ := syntheticInput(t)
	runSemanticsWith(t, out, input, name)
}

// runSemanticsWith is runSemantics for a package generated from input.
func runSemanticsWith(t *testing.T, out string, input source.Input, name string) {
	t.Helper()
	semantics, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(out, "semantics_test.go"), semantics, 0o644); err != nil {
		t.Fatal(err)
	}
	compileGenerated(t, out, input)
}

// A read writes the declared server default of a nested value that the response leaves out: in an
// object, in a list item, after a refresh of a state with null, after a removed value, and in a data
// source. An object that the response leaves out stays null. See
// testdata/fillthing_read_default_semantics_test.go.
func TestReadFillsAnOmittedNestedServerDefault(t *testing.T) {
	out, input, err := generateFillThing(t)
	if err != nil {
		t.Fatal(err)
	}
	semantics, err := os.ReadFile(filepath.Join("testdata", "fillthing_read_default_semantics_test.go"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(out, "semantics_test.go"), semantics, 0o644); err != nil {
		t.Fatal(err)
	}
	compileGenerated(t, out, input)
}

// A read writes the server default of a set item that the response leaves out, and the item keeps its
// pair in the prior set. See testdata/groupsetdefault_read_semantics_test.go.
func TestReadFillsAnOmittedSetItemServerDefault(t *testing.T) {
	runSemantics(t, generateGroupSetWithOmittedDefault(t, true), "groupsetdefault_read_semantics_test.go")
}
