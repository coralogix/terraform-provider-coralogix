package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// generateKeyOwnerWithNewMembers generates KeyThing after an API change added a plain field (label)
// and an arm (serviceId) to KeyOwner, the immutable oneOf message of its owner. It uses the committed
// behavior-overrides file of KeyThing, with no line for the new members. It returns the output
// directory and the input of the compile step. The SDK stub gets the two struct fields that the
// generated code names.
func generateKeyOwnerWithNewMembers(t *testing.T) (string, string) {
	t.Helper()
	input, loadDir := copiedSyntheticInput(t)
	spec, err := os.ReadFile(filepath.Join("testdata", "keything.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	text := replaceOnce(t, string(spec), "        - required: [organisationId]\n          type: object\n        - type: object\n",
		"        - required: [organisationId]\n          type: object\n        - required: [serviceId]\n          type: object\n        - type: object\n")
	text = replaceOnce(t, text, "              - required: [organisationId]\n                type: object\n      properties:\n",
		"              - required: [organisationId]\n                type: object\n              - required: [serviceId]\n                type: object\n      properties:\n")
	text = replaceOnce(t, text, "        userId: {type: string, minLength: 0}\n    KeyThing.KeyPermissions:",
		"        userId: {type: string, minLength: 0}\n        serviceId: {type: string, minLength: 0}\n        label: {type: string}\n    KeyThing.KeyPermissions:")
	input.OpenAPI = []byte(text)
	sdkFile := filepath.Join(input.SDKDir, "go", "openapi", "gen", "key_things_service", "key.go")
	sdk, err := os.ReadFile(sdkFile)
	if err != nil {
		t.Fatal(err)
	}
	owner := "\tUserId         *string\n}"
	if err := os.WriteFile(sdkFile, []byte(replaceOnce(t, string(sdk), owner, "\tUserId         *string\n\tServiceId      *string\n\tLabel          *string\n}")), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "keything")
	options := Options{Resource: "KeyThing", OutputDir: out, OverridesPath: filepath.Join("testdata", "keything-overrides.yaml")}
	if err := generateFromInput(options, input, loadDir); err != nil {
		t.Fatal(err)
	}
	return out, input.SDKDir
}

// A new field and a new arm in an immutable oneOf message generate without a behavior-overrides
// line. The new field is optional and computed (it has the server default of its type). The owner
// compares the values that Create sends, so the unknown plan value of the new field replaces nothing.
func TestImmutableOneOfMessageTakesANewFieldAndArm(t *testing.T) {
	out, _ := generateKeyOwnerWithNewMembers(t)
	schema := readGenerated(t, out, "schema.go")
	owner := schema[strings.Index(schema, `"owner": schema.SingleNestedAttribute{`):]
	owner = owner[:strings.Index(owner, `"enabled": schema.BoolAttribute{`)]
	for _, want := range []string{
		`requestReplaceModifier{at: "owner"}`,
		`"label": schema.StringAttribute{`,
		`serverDefaultModifier{value: types.StringValue("")}`,
		`"service_id": schema.StringAttribute{`,
		`Arms: []string{"organisation_id", "team_id", "user_id", "service_id"}`,
	} {
		if !strings.Contains(owner, want) {
			t.Errorf("the owner attribute does not contain %q:\n%s", want, owner)
		}
	}
	if strings.Contains(owner, "objectplanmodifier.RequiresReplace()") {
		t.Errorf("the owner compares whole values: the unknown label would replace the resource:\n%s", owner)
	}
}

// The generated code runs: the plan of the owner replaces the resource only when the user changes
// the owner, and Create and Update send the new members.
func TestImmutableOneOfMessageRuntimeSemantics(t *testing.T) {
	out, sdkDir := generateKeyOwnerWithNewMembers(t)
	input, _ := syntheticInput(t)
	input.SDKDir = sdkDir
	semantics, err := os.ReadFile(filepath.Join("testdata", "keyowner_semantics_test.go"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(out, "semantics_test.go"), semantics, 0o644); err != nil {
		t.Fatal(err)
	}
	compileGenerated(t, out, input)
}
