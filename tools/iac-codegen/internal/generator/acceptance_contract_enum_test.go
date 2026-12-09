package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
)

// A released resource can turn the inferred validators off, and an enum of the API can have no enums
// line: the attribute then shows the API values and has no validator. It still holds an enum, so the
// acceptance test sets a value of the contract and never a made-up text, which the API rejects. The
// value stays the same in the updated config, as for every enum.
func TestAcceptanceSetsAContractValueOfAnEnumWithoutValidator(t *testing.T) {
	attrs := func() []*tfAttr {
		return []*tfAttr{
			{Name: "tone", Kind: "String", Optional: true, EnumSchema: "Tone", ContractEnum: []string{"TONE_SOFT", "TONE_LOUD"}},
			{Name: "tones", Kind: "List", ElementType: "types.StringType", Optional: true, EnumSchema: "Tone", ContractEnum: []string{"TONE_SOFT", "TONE_LOUD"}},
			// An enum with an enums line and no enum validator takes the Terraform value of the line.
			{Name: "mode", Kind: "String", Optional: true, EnumSchema: "Mode", EnumChoices: []enumOption{{API: "MODE_FAST", TF: "fast"}}},
		}
	}
	for _, mode := range []accMode{accFull, accUpdated} {
		body, checks, err := testSynth(t, "").attrs(attrs(), "", "", mode, true)
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{`tone = "TONE_SOFT"`, `tones = ["TONE_SOFT"]`, `mode = "fast"`} {
			if !strings.Contains(body, want) {
				t.Errorf("mode %v: config lacks %q:\n%s", mode, want, body)
			}
		}
		if strings.Contains(body, "@{run}") {
			t.Errorf("mode %v: an enum must not get a made-up text:\n%s", mode, body)
		}
		var got []string
		for _, c := range checks {
			got = append(got, c.Path+"="+c.Value)
		}
		for _, want := range []string{"tone=TONE_SOFT", "tones.0=TONE_SOFT", "mode=fast"} {
			if !strings.Contains(strings.Join(got, "\n"), want) {
				t.Errorf("mode %v: checks lack %q: %v", mode, want, got)
			}
		}
	}
}

// The value of the contract enum skips a value that a value_requires knob marks untestable.
func TestAcceptanceContractEnumSkipsAnUntestableValue(t *testing.T) {
	a := &tfAttr{Name: "tone", Kind: "String", Optional: true, EnumSchema: "Tone", ContractEnum: []string{"TONE_SOFT", "TONE_LOUD"},
		IaC: &model.IaCHints{ValueRequires: []model.IaCValueRequires{{Value: "TONE_SOFT", Untestable: "needs a feature flag"}}}}
	v, err := stringValue(a, false)
	if err != nil {
		t.Fatal(err)
	}
	if v != "TONE_LOUD" {
		t.Fatalf("value = %q, want TONE_LOUD", v)
	}
}

// The whole path from a contract: a released resource with inferred validators off gets a new enum
// field (in an object that is the value of a map, and as a list of the enum) without an enums line.
// The rendered acceptance test sets a value of the enum in every config.
func TestAcceptanceOfAReleasedResourceSetsANewEnumFieldFromTheContract(t *testing.T) {
	spec, err := os.ReadFile(filepath.Join("testdata", "echoed.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	spec = editSchemas(t, spec, func(schemas map[string]any) {
		schemas["Tone"] = map[string]any{"type": "string", "enum": []any{"TONE_UNSPECIFIED", "TONE_SOFT", "TONE_LOUD"}}
		item := schemas["EchoItem"].(map[string]any)["properties"].(map[string]any)
		item["tone"] = map[string]any{"allOf": []any{map[string]any{"$ref": "#/components/schemas/Tone"}}}
		item["tones"] = map[string]any{"type": "array", "items": map[string]any{"$ref": "#/components/schemas/Tone"}}
	})
	c, err := loadContract(spec)
	if err != nil {
		t.Fatal(err)
	}
	file, err := readOverrides(filepath.Join("testdata", "echoed-overrides.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if file.Validators.Inferred == nil || *file.Validators.Inferred {
		t.Fatal("the fixture must turn the inferred validators off")
	}
	validated, err := validateContract(c, "EchoThing", model.OperationIDs{}, "candidate.invalid/coralogix-management-sdk", providerModulePath, file)
	if err != nil {
		t.Fatal(describeEligibility(err))
	}
	acc, err := readAcceptance(Options{Resource: "EchoThing", AcceptancePath: filepath.Join("testdata", "echoed-acceptance.yaml")})
	if err != nil {
		t.Fatal(err)
	}
	files, err := renderAll(validated.resource, validated.refs, "generated", validated.overrides, acc, nil, providerModulePath, validated.deprecated, validated.examples, validated.patterns)
	if err != nil {
		t.Fatal(describeEligibility(err))
	}
	test := string(files["acceptance_test.go"])
	if strings.Contains(test, "@{run}-tone") {
		t.Fatalf("the test makes up a text for an enum:\n%s", test)
	}
	for _, want := range []string{`tone = "TONE_SOFT"`, `tones = ["TONE_SOFT"]`} {
		if !strings.Contains(test, want) {
			t.Errorf("the test lacks %q", want)
		}
	}
	if strings.Contains(test, `"TONE_UNSPECIFIED"`) {
		t.Error("the test sets the zero value of the enum")
	}
}
