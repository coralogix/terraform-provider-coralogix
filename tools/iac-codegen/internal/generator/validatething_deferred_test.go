package generator

import (
	"os"
	"path/filepath"
	"testing"
)

// The generated ModifyPlan warns when a configured value is known only after apply: the plan sends
// no validate-only request, and the warning says that the check runs during apply.
func TestValidateThingWarnsOnADeferredCheck(t *testing.T) {
	out, input := generateValidateThing(t)
	for _, name := range []string{"validatething_semantics_test.go", "validatething_deferred_test.go"} {
		code, err := os.ReadFile(filepath.Join("testdata", name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(out, name), code, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	compileGenerated(t, out, input)
}
