package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// generateSecretThing generates the synthetic resource whose write-only map adds items to a set of
// message fields inside its overrides (writeOnlyInto). overridesText replaces the overrides file
// when it is not "".
func generateSecretThing(t *testing.T, overridesText string) (string, error) {
	t.Helper()
	spec, err := os.ReadFile(filepath.Join("testdata", "secretthing.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	overridesPath := filepath.Join("testdata", "secretthing-overrides.yaml")
	if overridesText != "" {
		overridesPath = filepath.Join(t.TempDir(), "overrides.yaml")
		if err := os.WriteFile(overridesPath, []byte(overridesText), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	input, loadDir := syntheticInput(t)
	input.OpenAPI = spec
	out := filepath.Join(t.TempDir(), "secretthing")
	options := Options{Resource: "SecretThing", OutputDir: out, OverridesPath: overridesPath}
	return out, generateFromInput(options, input, loadDir)
}

func TestGoldenOutputWriteOnlyInto(t *testing.T) {
	out, err := generateSecretThing(t, "")
	if err != nil {
		t.Fatal(err)
	}
	golden := filepath.Join("testdata", "golden", "secretthing")
	if *updateGolden {
		if err := os.RemoveAll(golden); err != nil {
			t.Fatal(err)
		}
		if err := copyDirectory(out, golden); err != nil {
			t.Fatal(err)
		}
	}
	if diff := compareDirectories(golden, out); diff != "" {
		t.Fatalf("golden output differs; run go test ./internal/generator -run TestGoldenOutputWriteOnlyInto -update:\n%s", diff)
	}
}

// The generated resource sends the write-only values as items of the set, keeps them out of the
// state, sends them again when a version changes, and checks the keys.
func TestWriteOnlyIntoRuntimeSemantics(t *testing.T) {
	input, _ := syntheticInput(t)
	out, err := generateSecretThing(t, "")
	if err != nil {
		t.Fatal(err)
	}
	semantics, err := os.ReadFile(filepath.Join("testdata", "secretthing_semantics_test.go"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(out, "semantics_test.go"), semantics, 0o644); err != nil {
		t.Fatal(err)
	}
	compileGenerated(t, out, input)
}

// A writeOnlyInto line that the schema cannot serve fails the generation with a message that says why.
func TestWriteOnlyIntoErrors(t *testing.T) {
	base, err := os.ReadFile(filepath.Join("testdata", "secretthing-overrides.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	for name, tc := range map[string]struct{ old, replacement, want string }{
		"not write-only": {"        writeOnly: true\n        writeOnlyInto:", "        writeOnlyInto:", "it needs a map of strings with writeOnly: true"},
		"no versions":    {"          versions: templates_wo_versions\n", "", "set, name, value, and versions are required"},
		"unknown versions": {"          versions: templates_wo_versions\n", "          versions: missing\n",
			`versions names "missing", which is no extra attribute`},
		"versions not in update": {"        inUpdate: true\n", "", "must be a map of int64 with inUpdate: true"},
		"unknown step":           {"set: overrides.message.fields", "set: overrides.note.fields", `no attribute shows the API field "note"`},
		"no set at the end":      {"set: overrides.message.fields", "set: overrides.message", "which is no set of objects"},
		"set on the way":         {"set: overrides.message.fields", "set: overrides.message.fields.fieldName", "which is no object or list of objects"},
		"value not in the item":  {"          value: template\n", "          value: body\n", "the items of fields require template, which an added item cannot set"},
	} {
		t.Run(name, func(t *testing.T) {
			text := replaceOnce(t, string(base), tc.old, tc.replacement)
			_, err := generateSecretThing(t, text)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want %q", err, tc.want)
			}
		})
	}
}

// The import step ignores the versions and the set of the first item, only when the acceptance
// file sets the write-only map.
func TestWriteOnlyImportIgnore(t *testing.T) {
	into := []writeOnlyInto{{Secrets: "templates_wo", Versions: "templates_wo_versions", FirstItemSet: "overrides.0.message.fields"}}
	if got := writeOnlyImportIgnore(into, map[string]string{}); len(got) != 0 {
		t.Fatalf("ignore = %v, want none without values", got)
	}
	got := writeOnlyImportIgnore(into, map[string]string{"templates_wo": `{ "0.a" = "x" }`})
	if strings.Join(got, " ") != "templates_wo_versions overrides.0.message.fields" {
		t.Fatalf("ignore = %v", got)
	}
}

// The data source reads the items that hold a write-only value, so it does not compare the count of
// the set with the resource.
func TestWriteOnlyDataSourceSkip(t *testing.T) {
	into := []writeOnlyInto{{Secrets: "templates_wo", FirstItemSet: "overrides.0.message.fields"}}
	if got := writeOnlyDataSourceSkip(into, map[string]string{}); len(got) != 0 {
		t.Fatalf("skip = %v, want none without values", got)
	}
	got := writeOnlyDataSourceSkip(into, map[string]string{"templates_wo": `{ "0.a" = "x" }`})
	if strings.Join(got, " ") != "overrides.0.message.fields.#" {
		t.Fatalf("skip = %v", got)
	}
	ds := dataSourceStep(&crudData{TypeName: "thing", IDAttr: "id"}, nil, []accCheck{
		{Path: "overrides.0.message.fields.#", Value: "1"},
		{Path: "name", Value: "x"},
	}, got)
	if strings.Join(ds.Pairs, " ") != "id name" {
		t.Fatalf("pairs = %v, want id name", ds.Pairs)
	}
}

// A write-only value is never in state. Every check of it, a check of a values-and-choices step too,
// asserts that it is absent.
func TestAbsentCheckCall(t *testing.T) {
	got := accCheck{Path: "templates_wo", Absent: true}.Call()
	if got != `resource.TestCheckNoResourceAttr(resourceAddress, "templates_wo")` {
		t.Fatalf("call = %s", got)
	}
}
