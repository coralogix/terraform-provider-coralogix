package generator

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
)

const unionWrapSpec = "unionwrapthing.yaml"

// validateUnionWrap loads UnionWrapThing, whose object `thing` has a oneOf and is inlined by its overrides.
func validateUnionWrap(t *testing.T) ([]byte, *validatedResource) {
	t.Helper()
	spec, err := os.ReadFile(filepath.Join("testdata", unionWrapSpec))
	if err != nil {
		t.Fatal(err)
	}
	file, err := readOverrides(filepath.Join("testdata", "unionwrapthing-overrides.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	validated, err := validateOpenAPIWith(spec, "UnionWrapThing", model.OperationIDs{}, "candidate.invalid/coralogix-management-sdk", providerModulePath, file)
	if err != nil {
		t.Fatal(err)
	}
	return spec, validated
}

// The walk of the model has no name for an inlined object. The probe takes its component from the
// overrides, so the oneOf of the inlined object is a target.
func TestProbeInlinedTargetsHoldTheComponentOfAnInlinedObject(t *testing.T) {
	_, validated := validateUnionWrap(t)
	walked, _ := probeTargets(validated.resource)
	if slices.ContainsFunc(walked, func(group []string) bool { return slices.Contains(group, "Thing") }) {
		t.Fatalf("the walk of the model names Thing already: %v", walked)
	}
	groups := probeInlinedTargets(validated.resource, validated.overrides.Inlined)
	if !slices.ContainsFunc(groups, func(group []string) bool { return slices.Contains(group, "Thing") }) {
		t.Fatalf("the inlined object Thing is no target: %v", groups)
	}
	all := probeArmTargets(walked, groups)
	if !slices.ContainsFunc(all, func(group []string) bool { return slices.Contains(group, "Thing") }) {
		t.Fatalf("the oneof-arm targets do not hold Thing: %v", all)
	}
}

// A component that the walk holds is not a second target.
func TestProbeArmTargetsDoNotRepeateAComponent(t *testing.T) {
	got := probeArmTargets([][]string{{"A", "ACreate"}}, [][]string{{"A"}, {"B", "ACreate"}, {"C"}})
	want := [][]string{{"A", "ACreate"}, {"B"}, {"C"}}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if !slices.Equal(got[i], want[i]) {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}

// The line requestValueBy of the resource has one value for each arm. A real API gives the new arm a
// value of the enum, named as the arm: the probe adds that value in the same change.
func TestProbeArmGetsAnEnumValueThatTheRequestValueLineNeeds(t *testing.T) {
	spec, validated := validateUnionWrap(t)
	extras := &probeExtras{armEnums: probeArmEnums(validated.resource, validated.overrides)}
	if !slices.Contains(extras.armEnums["Thing"], "ThingVariant") {
		t.Fatalf("the line of variant is not found for Thing: %v", extras.armEnums)
	}
	groups := [][]string{{"Thing"}}
	with, err := probeMutateWith(spec, ProbeOneOfArm, groups, extras)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(with, []byte("THING_VARIANT_ZZ_PROBE_ARM0")) {
		t.Errorf("the enum has no value for the new arm:\n%s", with)
	}
	without, err := probeMutate(spec, ProbeOneOfArm, groups)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(without, []byte("ZZ_PROBE_ARM")) {
		t.Error("probeMutate adds an enum value: it must add none")
	}
}

// The group number is the one of the arm, also when the group is not the first.
func TestProbeArmEnumValueHasTheIndexOfItsArm(t *testing.T) {
	spec, validated := validateUnionWrap(t)
	extras := &probeExtras{armEnums: probeArmEnums(validated.resource, validated.overrides)}
	out, err := probeMutateWith(spec, ProbeOneOfArm, [][]string{{"ItemOptions"}, {"Thing"}}, extras)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(out, []byte("THING_VARIANT_ZZ_PROBE_ARM1")) || !bytes.Contains(out, []byte("zzProbeArm1:")) {
		t.Errorf("the arm and its value must both have the index 1:\n%s", out)
	}
	if bytes.Contains(out, []byte("THING_VARIANT_ZZ_PROBE_ARM0")) {
		t.Error("the enum of Thing has a value for the arm of another group")
	}
}

// A new arm of the inlined oneOf passes the check when the enum has its value. With the arm alone, the
// generator stops, because a request of the new arm would send no type.
func TestProbeOneOfArmOnAnInlinedObject(t *testing.T) {
	spec, validated := validateUnionWrap(t)
	overridesPath := filepath.Join("testdata", "unionwrapthing-overrides.yaml")
	extras := &probeExtras{armEnums: probeArmEnums(validated.resource, validated.overrides)}
	check := func(name string, data []byte) error {
		path := filepath.Join(t.TempDir(), name+".yaml")
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
		return Check(CheckOptions{Resource: "UnionWrapThing", OpenAPIPath: path, OverridesPath: overridesPath})
	}
	groups := [][]string{{"Thing"}}
	with, err := probeMutateWith(spec, ProbeOneOfArm, groups, extras)
	if err != nil {
		t.Fatal(err)
	}
	if err := check("with-value", with); err != nil {
		t.Fatalf("the arm with its enum value must pass: %v", err)
	}
	armOnly, err := probeMutate(spec, ProbeOneOfArm, groups)
	if err != nil {
		t.Fatal(err)
	}
	if err := check("arm-only", armOnly); err == nil || !strings.Contains(err.Error(), "requestValueBy") {
		t.Fatalf("the arm with no enum value must stop the generator, got %v", err)
	}
}

// The coverage count says how many oneOf components the change edits, and names each one that it skips.
func TestProbeOneOfCoverageCountsAndNamesTheSkippedOnes(t *testing.T) {
	spec, validated := validateUnionWrap(t)
	walked, _ := probeTargets(validated.resource)
	groups := probeArmTargets(walked, probeInlinedTargets(validated.resource, validated.overrides.Inlined))
	extras := &probeExtras{armEnums: probeArmEnums(validated.resource, validated.overrides)}

	var out bytes.Buffer
	units, edited, skipped, err := probeOneOfCoverage(&out, spec, validated, groups, extras)
	if err != nil {
		t.Fatal(err)
	}
	if units == 0 || edited != units || len(skipped) != 0 {
		t.Fatalf("units = %d, edited = %d, skipped = %v\n%s", units, edited, skipped, out.String())
	}
	if !strings.Contains(out.String(), "edits") {
		t.Errorf("no count line:\n%s", out.String())
	}

	// Without the target of the inlined object, the oneOf of the resource is skipped, and named.
	out.Reset()
	units, edited, skipped, err = probeOneOfCoverage(&out, spec, validated, walked, extras)
	if err != nil {
		t.Fatal(err)
	}
	if edited >= units || len(skipped) != units-edited || len(skipped) == 0 {
		t.Fatalf("units = %d, edited = %d, skipped = %v", units, edited, skipped)
	}
	if !strings.Contains(out.String(), "tfgen: warning: probe oneof-arm skips Thing") {
		t.Errorf("the skipped component is not named:\n%s", out.String())
	}
}

// A new arm joins an inlined arm that the line marks with required: true while the other arm is skipped.
// The arm is optional beside the others then, so the line has no effect. The generator accepts it, as
// a new arm of the API must not need an edit of the overrides.
func TestProbeOneOfArmBesideAnInlinedRequiredArm(t *testing.T) {
	results, err := probeChanges(ProbeOptions{
		Resource:      "UnionWrapThing",
		OpenAPIPath:   filepath.Join("testdata", unionWrapSpec),
		OverridesPath: filepath.Join("testdata", "unionwrapthing-overrides.yaml"),
	}, []string{ProbeOneOfArm})
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || !results[0].Passed {
		t.Fatalf("results = %+v", results)
	}
}
