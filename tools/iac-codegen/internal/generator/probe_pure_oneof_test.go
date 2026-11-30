package generator

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
)

// A message whose one oneOf group covers all of its fields is a probe target. The typedArms lines of a
// resource drive such messages, so a new arm of a pure oneOf must be tried too.
func TestProbeTargetsHoldAPureOneOfMessage(t *testing.T) {
	spec, err := os.ReadFile(filepath.Join("testdata", "typedthing.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	file, err := readOverrides(filepath.Join("testdata", "typedthing-overrides.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	validated, err := validateOpenAPIWith(spec, "TypedThing", model.OperationIDs{}, "candidate.invalid/coralogix-management-sdk", providerModulePath, file)
	if err != nil {
		t.Fatal(err)
	}
	groups, _ := probeTargets(validated.resource)
	index := slices.IndexFunc(groups, func(group []string) bool { return slices.Contains(group, "TypedSpanField") })
	if index < 0 {
		t.Fatalf("the probe has no group for the pure oneOf message TypedSpanField: %v", groups)
	}
	out, err := probeMutate(spec, ProbeOneOfArm, [][]string{groups[index]})
	if err != nil {
		t.Fatal(err)
	}
	if got := bytes.Count(out, []byte("zzProbeArm0:")); got < 1 {
		t.Errorf("the new arm is not a property of any message:\n%s", out)
	}
}
