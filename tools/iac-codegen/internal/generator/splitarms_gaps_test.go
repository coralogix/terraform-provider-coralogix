package generator

import (
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
	"github.com/coralogix/terraform-provider-coralogix/tools/iac-codegen/internal/overrides"
)

// armGapSpec is the parsething contract after the API added, to each oneOf that Terraform shows as
// its arms: a field next to the arms, and an arm of another kind. The matchers (splitArms) get a
// string field and an object arm. The step parameters (carrySiblings) get a string field and a
// string arm.
func armGapSpec(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "parsething.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	spec := string(data)
	spec = replaceOnce(t, spec, "        - {required: [severity], type: object}\n        - type: object\n          not:\n            anyOf:\n              - {required: [appName], type: object}\n",
		"        - {required: [severity], type: object}\n        - {required: [region], type: object}\n        - type: object\n          not:\n            anyOf:\n              - {required: [region], type: object}\n              - {required: [appName], type: object}\n")
	spec = replaceOnce(t, spec, "        severity: {$ref: '#/components/schemas/ParseSeverity'}\n    ParseAppName:",
		"        severity: {$ref: '#/components/schemas/ParseSeverity'}\n        region: {$ref: '#/components/schemas/ParseRegion'}\n        label: {type: string, x-coralogix-presence: true}\n    ParseRegion:\n      type: object\n      properties:\n        code: {type: string}\n        zone: {type: integer, format: int32}\n    ParseAppName:")
	spec = replaceOnce(t, spec, "        - {required: [pickParams], type: object}\n        - type: object\n          not:\n            anyOf:\n              - {required: [keepParams], type: object}\n",
		"        - {required: [pickParams], type: object}\n        - {required: [spare], type: object}\n        - type: object\n          not:\n            anyOf:\n              - {required: [spare], type: object}\n              - {required: [keepParams], type: object}\n")
	return replaceOnce(t, spec, "        pickParams: {$ref: '#/components/schemas/ParsePickParams'}\n",
		"        pickParams: {$ref: '#/components/schemas/ParsePickParams'}\n        spare: {type: string, x-coralogix-presence: true}\n        label: {type: string, x-coralogix-presence: true}\n")
}

func generateArmGap(t *testing.T) string {
	t.Helper()
	input, loadDir := syntheticInput(t)
	input.OpenAPI = []byte(armGapSpec(t))
	out := filepath.Join(t.TempDir(), "parsething")
	options := Options{Resource: "ParseThing", OutputDir: out, OverridesPath: filepath.Join("testdata", "parsething-overrides.yaml")}
	if err := generateFromInput(options, input, loadDir); err != nil {
		t.Fatal(err)
	}
	return out
}

// A field next to the arms of a split oneOf, and an arm that is no string or enum, are skipped. The
// released output stays the same: it has the arm attributes that it had, and nothing for the new parts.
func TestNewPartsBesideSplitArmsKeepTheReleasedOutput(t *testing.T) {
	out := generateArmGap(t)
	golden := filepath.Join("testdata", "golden", "parsething")
	if diff := compareDirectories(golden, out); diff != "" {
		t.Fatalf("the new parts changed the released output:\n%s", diff)
	}
}

// The generated resource with the new parts compiles and round-trips the known arms.
func TestNewPartsBesideSplitArmsRunLikeTheReleasedResource(t *testing.T) {
	input, _ := syntheticInput(t)
	out := generateArmGap(t)
	semantics, err := os.ReadFile(filepath.Join("testdata", "parsething_semantics_test.go"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(out, "semantics_test.go"), semantics, 0o644); err != nil {
		t.Fatal(err)
	}
	compileGenerated(t, out, input)
}

// The acceptance test has no attribute for a skipped part, so it reports nothing as untested.
func TestSkippedSplitPartsAreNotUntested(t *testing.T) {
	dir := t.TempDir()
	spec := filepath.Join(dir, "parsething.yaml")
	if err := os.WriteFile(spec, []byte(armGapSpec(t)), 0o600); err != nil {
		t.Fatal(err)
	}
	acceptance := filepath.Join(dir, "acceptance.yaml")
	if err := os.WriteFile(acceptance, []byte("resource: ParseThing\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var untested []string
	err := Check(CheckOptions{
		Resource: "ParseThing", OpenAPIPath: spec, AcceptancePath: acceptance,
		OverridesPath: filepath.Join("testdata", "parsething-overrides.yaml"),
		OnUntested:    func(paths []string) { untested = paths },
	})
	if err != nil {
		t.Fatalf("check = %v", err)
	}
	if len(untested) != 0 {
		t.Errorf("untested = %v, want none", untested)
	}
}

// The pass names each skipped part in a warning, and a second run adds nothing. A part with a line
// in the file keeps its line.
func TestSkipSplitItemGapsSkipsAndWarnsOnce(t *testing.T) {
	doc, err := model.Load([]byte(armGapSpec(t)))
	if err != nil {
		t.Fatal(err)
	}
	file, err := readOverrides(filepath.Join("testdata", "parsething-overrides.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	// A hand-written line keeps its line: this one is no skip.
	matcher := file.Types["ParseMatcher"]
	matcher.Fields["label"] = overrides.Field{Required: true}
	file.Types["ParseMatcher"] = matcher
	warning := captureStderr(t, func() { skipSplitItemGaps(doc, file) })
	if fields := file.Types["ParseMatcher"].Fields; fields["label"].Skip || !fields["region"].Skip {
		t.Errorf("matcher lines = %+v: want region skipped and label kept", fields)
	}
	fields := file.Types["ParseParams"].Fields
	if !fields["label"].Skip || !fields["spare"].Skip || fields["keepParams"].Skip {
		t.Errorf("params lines = %+v: want label and spare skipped, the arms kept", fields)
	}
	for _, want := range []string{"ParseMatcher: ", "region", "ParseParams: ", "label, spare"} {
		if !strings.Contains(warning, want) {
			t.Errorf("warning %q lacks %q", warning, want)
		}
	}
	if again := captureStderr(t, func() { skipSplitItemGaps(doc, file) }); again != "" {
		t.Errorf("a second run warned: %q", again)
	}
	got := splitGaps(doc, file)
	i := slices.IndexFunc(got, func(g splitItemGaps) bool { return g.component == "ParseMatcher" })
	if len(got) != 2 || i < 0 || !slices.Equal(got[i].arms, []string{"region"}) {
		t.Errorf("gaps = %+v: the second read must see the same gaps", got)
	}
}

func captureStderr(t *testing.T, run func()) string {
	t.Helper()
	read, write, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	saved := os.Stderr
	os.Stderr = write
	run()
	os.Stderr = saved
	write.Close()
	out, err := io.ReadAll(read)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}
