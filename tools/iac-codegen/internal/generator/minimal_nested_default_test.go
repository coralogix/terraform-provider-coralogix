package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A required object between an optional parent and a server default does not hide the default: the
// defaults step sets the optional parent and checks the default below the required object, and the
// minimal config still leaves the parent out. Here the requests require the window of the advanced
// settings, and the window holds the days.
func TestDefaultsStepReachesADefaultBelowARequiredObject(t *testing.T) {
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
	configs := accConfigs(t, test)
	if setsField(configs["minimalConfig"], "advanced") {
		t.Errorf("the minimal config sets advanced, so no step leaves the object out:\n%s", configs["minimalConfig"])
	}
	if !setsField(configs["defaultsConfig"], "advanced") {
		t.Errorf("the defaults config leaves out advanced:\n%s", configs["defaultsConfig"])
	}
	if !strings.Contains(test, `"settings.advanced.window.days", "30"`) {
		t.Error("the defaults step does not check the default days of the window")
	}
}
