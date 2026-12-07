package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// generateMaskThingWithAcceptance generates MaskThing with the acceptance file text.
func generateMaskThingWithAcceptance(t *testing.T, acceptance string) (string, error) {
	t.Helper()
	input, loadDir := syntheticInput(t)
	input.OpenAPI = maskThingSpec(t)
	path := filepath.Join(t.TempDir(), "acceptance.yaml")
	if err := os.WriteFile(path, []byte(acceptance), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "maskthing")
	return out, generateFromInput(Options{Resource: "MaskThing", OutputDir: out, AcceptancePath: path}, input, loadDir)
}

// Create returns a server time at the precision of the write and Get at the precision of the store, so
// the import comparison of full-lifecycle cannot compare it. The acceptance file names the time.
func TestImportIgnoreSkipsTheTimeInTheImportStep(t *testing.T) {
	out, err := generateMaskThingWithAcceptance(t, "resource: MaskThing\nimportIgnore:\n  create_time: Create returns nanoseconds and Get microseconds.\n")
	if err != nil {
		t.Fatal(err)
	}
	acceptance := readGenerated(t, out, "acceptance_test.go")
	if !strings.Contains(acceptance, "ImportStateVerifyIgnore: []string{\"create_time\"},") {
		t.Errorf("the import step does not ignore create_time:\n%s", acceptance)
	}
	if strings.Count(acceptance, "ImportStateVerifyIgnore") != 1 {
		t.Error("only the import step of full-lifecycle ignores a path")
	}
}

// Without the key the import step is as before.
func TestImportIgnoreIsOffWithoutTheKey(t *testing.T) {
	out, err := generateMaskThingWithAcceptance(t, "resource: MaskThing\n")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(readGenerated(t, out, "acceptance_test.go"), "ImportStateVerifyIgnore") {
		t.Error("the import step ignores a path that no file lists")
	}
}

// A path that is no computed-only time is an error, so a rename or a typo cannot hide a difference.
func TestImportIgnoreRefusesAPathThatIsNoResponseTime(t *testing.T) {
	for _, path := range []string{"name", "id", "no_such_attribute"} {
		_, err := generateMaskThingWithAcceptance(t, "resource: MaskThing\nimportIgnore:\n  "+path+": a reason\n")
		if err == nil || !strings.Contains(err.Error(), "importIgnore \""+path+"\" is no computed-only date-time") {
			t.Errorf("%s: err = %v", path, err)
		}
	}
}
