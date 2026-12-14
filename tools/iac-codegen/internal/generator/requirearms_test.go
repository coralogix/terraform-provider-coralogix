package generator

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
	"github.com/coralogix/terraform-provider-coralogix/tools/iac-codegen/internal/overrides"
)

// The golden output of a oneOf of three arms where two arms have a requireOne line: the arm with no
// line joins the ExactlyOneOf.
func TestGoldenOutputRequireArms(t *testing.T) {
	out := generateRequireArms(t)
	golden := filepath.Join("testdata", "golden", "requirearmsthing")
	if *updateGolden {
		if err := os.RemoveAll(golden); err != nil {
			t.Fatal(err)
		}
		if err := copyDirectory(out, golden); err != nil {
			t.Fatal(err)
		}
	}
	if diff := compareDirectories(golden, out); diff != "" {
		t.Fatalf("golden output differs; run go test ./internal/generator -run TestGoldenOutputRequireArms -update:\n%s", diff)
	}
}

// Every arm of the oneOf is in the ExactlyOneOf. The arms come from the fixture, not from a fixed list.
func TestRequireOneArmsJoinTheExactlyOneOf(t *testing.T) {
	out := generateRequireArms(t)
	schema, err := os.ReadFile(filepath.Join(out, "schema.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, arm := range []string{"s3", "ibm", "gcs"} {
		if got := strings.Count(string(schema), `path.MatchRoot("`+arm+`")`); got == 0 {
			t.Errorf("the arm %s is not in the ExactlyOneOf", arm)
		}
	}
	if !strings.Contains(string(schema), "ExactlyOneOf") {
		t.Error("the schema has no ExactlyOneOf")
	}
}

// An arm that no line names gets requireOne when two or more arms have it.
func TestNewTopLevelArmJoinsTheRequireOneArms(t *testing.T) {
	resource := &model.Resource{Name: "Storage", Groups: []model.OneOfGroup{{Arms: []string{"a", "b", "fake"}}}}
	file := &overrides.File{Types: map[string]overrides.Type{"Storage": {Fields: map[string]overrides.Field{"a": {RequireOne: true}, "b": {RequireOne: true}}}}}
	extendGroupArms(resource, file)
	if !file.Types["Storage"].Fields["fake"].RequireOne {
		t.Fatalf("the new arm did not get requireOne: %v", file.Types["Storage"].Fields)
	}
}

// One requireOne line stands for its own arm. An arm that a line names without requireOne, or that
// unsupportedArms lists, stays as the lines put it.
func TestRequireOneArmsStayAsTheLinesSay(t *testing.T) {
	resource := &model.Resource{Name: "Storage", Groups: []model.OneOfGroup{{Arms: []string{"a", "b", "c"}}}}
	file := &overrides.File{Types: map[string]overrides.Type{"Storage": {Fields: map[string]overrides.Field{"a": {RequireOne: true}}}}}
	extendGroupArms(resource, file)
	if got := file.Types["Storage"].Fields; len(got) != 1 {
		t.Fatalf("one requireOne line extended: %v", got)
	}

	file = &overrides.File{Types: map[string]overrides.Type{"Storage": {
		Fields:          map[string]overrides.Field{"a": {RequireOne: true}, "b": {RequireOne: true}, "c": {}},
		UnsupportedArms: []string{"d"},
	}}}
	resource.Groups[0].Arms = []string{"a", "b", "c", "d", "e"}
	extendGroupArms(resource, file)
	fields := file.Types["Storage"].Fields
	if fields["c"].RequireOne || fields["d"].RequireOne || !fields["e"].RequireOne {
		t.Fatalf("fields = %v, want c and d unchanged and e required", fields)
	}
	if got := slices.Sorted(func(yield func(string) bool) {
		for k := range fields {
			if !yield(k) {
				return
			}
		}
	}); !slices.Equal(got, []string{"a", "b", "c", "e"}) {
		t.Fatalf("lines = %v", got)
	}
}

func generateRequireArms(t *testing.T) string {
	t.Helper()
	spec, err := os.ReadFile(filepath.Join("testdata", "storage.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	input, loadDir := syntheticInput(t)
	input.OpenAPI = spec
	out := filepath.Join(t.TempDir(), "requirearmsthing")
	options := Options{Resource: "StorageConfig", OutputDir: out, OverridesPath: filepath.Join("testdata", "requirearms-overrides.yaml")}
	if err := generateFromInput(options, input, loadDir); err != nil {
		t.Fatal(err)
	}
	return out
}
