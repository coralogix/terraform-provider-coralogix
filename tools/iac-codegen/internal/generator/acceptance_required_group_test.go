package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// untestedOfFilterThing checks filterthing with the overrides and returns the attributes of the
// acceptance test that no config sets.
func untestedOfFilterThing(t *testing.T, overrides string) []string {
	t.Helper()
	dir := t.TempDir()
	write := func(name, text string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	var untested []string
	err := Check(CheckOptions{
		Resource:       "FilterThing",
		OpenAPIPath:    filepath.Join("testdata", "filterthing.yaml"),
		OverridesPath:  write("behavior-overrides.yaml", overrides),
		AcceptancePath: write("acceptance.yaml", "resource: FilterThing\n"),
		OnUntested:     func(paths []string) { untested = paths },
	})
	if err != nil {
		t.Fatal(err)
	}
	return untested
}

// A released resource that requires one arm of a oneOf group keeps the other arms out of every config,
// because the API takes one arm. The report of untested attributes does not name them, so a new arm
// of such a group is no gap that a person can close.
func TestUntestedArmsOfAGroupWithARequiredArm(t *testing.T) {
	base, err := os.ReadFile(filepath.Join("testdata", "filterthing-overrides.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	armsOf := func(paths []string) []string {
		var arms []string
		for _, path := range paths {
			if strings.HasSuffix(path, ".metrics") || strings.HasSuffix(path, ".label") || strings.HasSuffix(path, ".logs") {
				arms = append(arms, path)
			}
		}
		return arms
	}
	required := strings.Replace(string(base), "  Filter:\n    fields:\n", "  Filter:\n    fields:\n      logs: {required: true}\n", 1)
	if required == string(base) {
		t.Fatal("the overrides have no line to extend")
	}
	if left := armsOf(untestedOfFilterThing(t, required)); len(left) != 0 {
		t.Fatalf("arms of a group with a required arm are reported untested: %v", left)
	}
}
