package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A required object between an optional parent and a server default does not hide the default: the
// minimal config sets the optional parent, and the minimal step checks the default below the required
// object. Here the requests require the window of the advanced settings, and the window holds the days.
func TestMinimalConfigReachesADefaultBelowARequiredObject(t *testing.T) {
	spec, err := os.ReadFile(filepath.Join("testdata", "fillthing.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(spec)
	for _, name := range []string{"CreateFillThingAdvanced", "UpdateFillThingAdvanced"} {
		old := "    " + name + ":\n      type: object\n      description: Advanced settings.\n"
		if !strings.Contains(text, old) {
			t.Fatalf("fillthing.yaml has no %s", name)
		}
		text = strings.Replace(text, old, old+"      required: [window]\n", 1)
	}
	out, _, err := generateFillThingSpec(t, []byte(text))
	if err != nil {
		t.Fatal(err)
	}
	test := readGenerated(t, out, "acceptance_test.go")
	if !setsField(accConfigs(t, test)["minimalConfig"], "advanced") {
		t.Errorf("the minimal config leaves out advanced:\n%s", accConfigs(t, test)["minimalConfig"])
	}
	if !strings.Contains(test, `"settings.advanced.window.days", "30"`) {
		t.Error("the minimal step does not check the default days of the window")
	}
}
