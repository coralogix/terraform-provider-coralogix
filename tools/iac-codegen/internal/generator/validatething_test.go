package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/source"
)

// validateThingAccessor gives the copy of the synthetic provider the client accessor of the
// ValidateThing service. A copy takes it, not the shared testdata/provider, so that no existing test
// input changes.
const validateThingAccessor = `package clientset

import "example.com/iac-test-sdk/go/openapi/gen/validate_things_service"

func (c *ClientSet) ValidateThings() *validate_things_service.ValidateThingsServiceAPIService {
	return &validate_things_service.ValidateThingsServiceAPIService{}
}
`

func generateValidateThing(t *testing.T) (string, source.Input) {
	t.Helper()
	spec, err := os.ReadFile(filepath.Join("testdata", "validatething.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	input, loadDir := copiedSyntheticInput(t)
	if err := os.WriteFile(filepath.Join(loadDir, "internal", "clientset", "validatethings.go"), []byte(validateThingAccessor), 0o644); err != nil {
		t.Fatal(err)
	}
	input.OpenAPI = spec
	out := filepath.Join(t.TempDir(), "validatething")
	if err := generateFromInput(Options{Resource: "ValidateThing", OutputDir: out}, input, loadDir); err != nil {
		t.Fatal(err)
	}
	return out, input
}

// The golden output of a new resource whose Create and Update take the AIP-163 validate_only
// parameter. validate.go sends the planned write with it, and ModifyPlan calls it.
func TestGoldenOutputValidateThing(t *testing.T) {
	out, _ := generateValidateThing(t)
	golden := filepath.Join("testdata", "golden", "validatething")
	if *updateGolden {
		if err := os.RemoveAll(golden); err != nil {
			t.Fatal(err)
		}
		if err := copyDirectory(out, golden); err != nil {
			t.Fatal(err)
		}
	}
	if diff := compareDirectories(golden, out); diff != "" {
		t.Fatalf("golden output differs; run go test ./internal/generator -run TestGoldenOutputValidateThing -update:\n%s", diff)
	}
	validate := readGenerated(t, out, "validate.go")
	for _, want := range []string{
		".CreateValidateThingRequest(*body).ValidateOnly(true).Execute()",
		".UpdateValidateThingRequest(*body).UpdateMask(mask).ValidateOnly(true).Execute()",
		"if !req.Config.Raw.IsFullyKnown() {",
	} {
		if !strings.Contains(validate, want) {
			t.Errorf("validate.go does not contain %q", want)
		}
	}
	resource := readGenerated(t, out, "resource.go")
	if !strings.Contains(resource, "r.validatePlan(ctx, req, resp)") {
		t.Error("resource.go has no ModifyPlan that calls validatePlan")
	}
	// The parameter is no attribute of the resource.
	if schema := readGenerated(t, out, "schema.go"); strings.Contains(strings.ToLower(schema), "validate_only") {
		t.Error("the schema has an attribute for validate_only")
	}
}

// A resource without the parameter has no validate.go, and its ModifyPlan sends no request.
func TestNoValidateOnlyNoPlanCall(t *testing.T) {
	out, err := generateMaskThing(t, maskThingSpec(t))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(out, "validate.go")); !os.IsNotExist(err) {
		t.Fatalf("validate.go exists without the parameter: %v", err)
	}
	if strings.Contains(readGenerated(t, out, "resource.go"), "validatePlan") {
		t.Error("resource.go calls validatePlan without the parameter")
	}
}

// The generated ModifyPlan runs: a create or an update with known values sends one validate-only
// request and no write, a rejection is a plan error, and an unknown value, a plan with no change,
// and a destroy send nothing.
func TestValidateThingRuntimeSemantics(t *testing.T) {
	out, input := generateValidateThing(t)
	semantics, err := os.ReadFile(filepath.Join("testdata", "validatething_semantics_test.go"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(out, "semantics_test.go"), semantics, 0o644); err != nil {
		t.Fatal(err)
	}
	compileGenerated(t, out, input)
}

// withValidateOnly returns the spec of a fixture with a validate_only query parameter on each named
// operation. The operations must have no parameters block of their own.
func withValidateOnly(t *testing.T, fixture string, operations ...string) []byte {
	t.Helper()
	spec, err := os.ReadFile(filepath.Join("testdata", fixture))
	if err != nil {
		t.Fatal(err)
	}
	param := "      parameters:\n        - {name: validate_only, in: query, schema: {type: boolean}}\n"
	edited := string(spec)
	for _, op := range operations {
		line := "      operationId: " + op + "\n"
		if !strings.Contains(edited, line) {
			t.Fatalf("cannot locate %s in %s", op, fixture)
		}
		edited = strings.Replace(edited, line, line+param, 1)
	}
	return []byte(edited)
}

// A full replace (PUT) sends the validate-only Replace call with no mask.
func TestValidateOnlyOnPutCompiles(t *testing.T) {
	input, loadDir := copiedSyntheticInput(t)
	if err := os.WriteFile(filepath.Join(loadDir, "internal", "clientset", "putidthings.go"), []byte(putIDThingAccessor), 0o644); err != nil {
		t.Fatal(err)
	}
	input.OpenAPI = withValidateOnly(t, "putidthing.yaml", "PutIDThingsService_CreatePutIDThing", "PutIDThingsService_ReplacePutIDThing")
	out := filepath.Join(t.TempDir(), "putidthing")
	if err := generateFromInput(Options{Resource: "PutIDThing", OutputDir: out}, input, loadDir); err != nil {
		t.Fatal(err)
	}
	validate := readGenerated(t, out, "validate.go")
	for _, want := range []string{
		".CreatePutIDThingRequest(*body).ValidateOnly(true).Execute()",
		".ReplacePutIDThingRequest(*body).ValidateOnly(true).Execute()",
	} {
		if !strings.Contains(validate, want) {
			t.Errorf("validate.go does not contain %q", want)
		}
	}
	compileGenerated(t, out, input)
}

// A singleton that always exists has no Create call. Its plan check of a create sends the Update
// call with the mask of the configured fields.
func TestValidateOnlyOnAlwaysExistsCompiles(t *testing.T) {
	spec, err := os.ReadFile(filepath.Join("testdata", "always-thing.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	mask := "        - name: update_mask\n"
	if !strings.Contains(string(spec), mask) {
		t.Fatal("cannot locate the update mask")
	}
	edited := strings.Replace(string(spec), mask, "        - {name: validate_only, in: query, schema: {type: boolean}}\n"+mask, 1)
	input, loadDir := syntheticInput(t)
	input.OpenAPI = []byte(edited)
	out := filepath.Join(t.TempDir(), "alwaysthing")
	if err := generateFromInput(Options{Resource: "AlwaysThing", OutputDir: out}, input, loadDir); err != nil {
		t.Fatal(err)
	}
	validate := readGenerated(t, out, "validate.go")
	for _, want := range []string{
		"body, mask, diags := createRequest(ctx, req.Config, resp.Plan)",
		"r.updateValidateOnly(ctx, SingletonID, body, mask)",
	} {
		if !strings.Contains(validate, want) {
			t.Errorf("validate.go does not contain %q", want)
		}
	}
	if strings.Contains(validate, "createValidateOnly") {
		t.Error("validate.go sends a Create call, but the API has none")
	}
	compileGenerated(t, out, input)
}

// An existing resource runs its BeforeWrite hook on the checked body, as Create and Update do. With a
// ModifyPlan hook, the check runs after the hook; with the equality steps, after those steps.
func TestValidateOnlyOnExistingResourcesCompiles(t *testing.T) {
	for name, c := range map[string]struct {
		fixture, resource string
		operations        []string
		modifyPlan        string // where resource.go or equality.go calls validatePlan
	}{
		"modifyPlan hook": {"groupsetthing.yaml", "GroupSetThing", []string{"GroupSets_Create", "GroupSets_Update"}, "resource.go"},
		"equality steps":  {"configthing.yaml", "ConfigThing", []string{"ConfigThingsService_CreateConfigThing", "ConfigThingsService_ReplaceConfigThing"}, "equality.go"},
	} {
		t.Run(name, func(t *testing.T) {
			input, loadDir := syntheticInput(t)
			input.OpenAPI = withValidateOnly(t, c.fixture, c.operations...)
			out := filepath.Join(t.TempDir(), strings.ToLower(c.resource))
			overrides := filepath.Join("testdata", strings.TrimSuffix(c.fixture, ".yaml")+"-overrides.yaml")
			if err := generateFromInput(Options{Resource: c.resource, OutputDir: out, OverridesPath: overrides}, input, loadDir); err != nil {
				t.Fatal(err)
			}
			validate := readGenerated(t, out, "validate.go")
			if strings.Count(validate, "r.beforeWrite(") != 2 {
				t.Error("validate.go does not run the BeforeWrite hook on both checked bodies")
			}
			if !strings.Contains(validate, "func PlanCheck(ctx context.Context) bool") || !strings.Contains(readGenerated(t, out, "resource.go"), "PlanCheck(ctx)") {
				t.Error("a BeforeWrite hook cannot tell the plan check from the write")
			}
			plan := readGenerated(t, out, c.modifyPlan)
			hook := strings.Index(plan, "r.hooks.ModifyPlan(ctx, req, resp)")
			check := strings.Index(plan, "r.validatePlan(ctx, req, resp)")
			if hook < 0 || check < hook {
				t.Errorf("%s does not call validatePlan after the ModifyPlan hook", c.modifyPlan)
			}
			compileGenerated(t, out, input)
		})
	}
}
