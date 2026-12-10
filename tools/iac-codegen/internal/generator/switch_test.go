package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/source"
)

// The golden output of a singleton whose disabled field two operations of their own set
// (api.switch): the attribute is optional and computed, and Create and Update call the operation
// of the planned value after the write.
func TestGoldenOutputSwitch(t *testing.T) {
	out := generateSwitchThing(t)
	golden := filepath.Join("testdata", "golden", "switchthing")
	if *updateGolden {
		if err := os.RemoveAll(golden); err != nil {
			t.Fatal(err)
		}
		if err := copyDirectory(out, golden); err != nil {
			t.Fatal(err)
		}
	}
	if diff := compareDirectories(golden, out); diff != "" {
		t.Fatalf("golden output differs; run go test ./internal/generator -run TestGoldenOutputSwitch -update:\n%s", diff)
	}
}

// The generated singleton calls the switch operation only when the read after the write differs
// from the plan, undoes a write that changed the field as a side effect, and keeps the value of
// the API when the plan does not know it.
func TestSwitchRuntimeSemantics(t *testing.T) {
	out, input := generateSwitchThingWith(t)
	semantics, err := os.ReadFile(filepath.Join("testdata", "switch_semantics_test.go"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(out, "semantics_test.go"), semantics, 0o644); err != nil {
		t.Fatal(err)
	}
	compileGenerated(t, out, input)
}

// api.switch needs a singleton bool field that no write request holds, and two POST operations
// without a parameter or a body.
func TestSwitchRefusesWrongShapes(t *testing.T) {
	tests := map[string]struct {
		spec, overrides func(t *testing.T, s string) string
		message         string
	}{
		"a field that the resource does not have": {
			overrides: func(t *testing.T, o string) string { return replaceOnce(t, o, "field: disabled", "field: paused") },
			message:   `has no field "paused"`,
		},
		"a field that is not a bool": {
			overrides: func(t *testing.T, o string) string { return replaceOnce(t, o, "field: disabled", "field: bucket") },
			message:   "not a bool",
		},
		"a field that the write holds": {
			spec: func(t *testing.T, s string) string {
				return replaceOnce(t, s, "                bucket: {type: string, minLength: 1}\n", "                bucket: {type: string, minLength: 1}\n                disabled: {type: boolean}\n")
			},
			message: "a write request holds the field",
		},
		"an operation that the contract does not have": {
			overrides: func(t *testing.T, o string) string {
				return replaceOnce(t, o, "true: SwitchService_Disable", "true: SwitchService_Pause")
			},
			message: `no operation "SwitchService_Pause"`,
		},
		"an operation that takes a body": {
			spec: func(t *testing.T, s string) string {
				return replaceOnce(t, s, "      operationId: SwitchService_Disable\n", "      operationId: SwitchService_Disable\n      requestBody:\n        content:\n          application/json:\n            schema: {type: object}\n")
			},
			message: "takes a parameter or a body",
		},
		"an operation that returns values": {
			spec: func(t *testing.T, s string) string {
				return replaceOnce(t, s, "      operationId: SwitchService_Enable\n      responses:\n        '200':\n          description: ok\n          content:\n            application/json:\n              schema: {type: object}\n",
					"      operationId: SwitchService_Enable\n      responses:\n        '200':\n          description: ok\n          content:\n            application/json:\n              schema: {type: object, properties: {done: {type: boolean}}}\n")
			},
			message: "does not return an empty object",
		},
		"one operation for both values": {
			overrides: func(t *testing.T, o string) string {
				return replaceOnce(t, o, "false: SwitchService_Enable", "false: SwitchService_Disable")
			},
			message: "two different operations",
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			spec, overrides := switchInputs(t)
			if test.spec != nil {
				spec = test.spec(t, spec)
			}
			if test.overrides != nil {
				overrides = test.overrides(t, overrides)
			}
			dir := t.TempDir()
			specPath, overridesPath := filepath.Join(dir, "switch.yaml"), filepath.Join(dir, "behavior-overrides.yaml")
			if err := os.WriteFile(specPath, []byte(spec), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(overridesPath, []byte(overrides), 0o644); err != nil {
				t.Fatal(err)
			}
			err := Check(CheckOptions{Resource: "SwitchConfig", OpenAPIPath: specPath, OverridesPath: overridesPath})
			if err == nil || !strings.Contains(err.Error(), test.message) {
				t.Fatalf("check = %v, want an error with %q", err, test.message)
			}
		})
	}
}

func switchInputs(t *testing.T) (string, string) {
	t.Helper()
	spec, err := os.ReadFile(filepath.Join("testdata", "switch.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	overrides, err := os.ReadFile(filepath.Join("testdata", "switch-overrides.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	return string(spec), string(overrides)
}

// generateSwitchThing generates the synthetic singleton with api.switch.
func generateSwitchThing(t *testing.T) string {
	t.Helper()
	out, _ := generateSwitchThingWith(t)
	return out
}

// switchProvider copies the synthetic provider and gives its client set the switch service, so the
// shared test input stays as it is.
func switchProvider(t *testing.T) (source.Input, string) {
	t.Helper()
	input, loadDir := copiedSyntheticInput(t)
	path := filepath.Join(input.ModuleRoot, "internal", "clientset", "clientset.go")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := replaceOnce(t, string(data), "import (\n", "import (\n\t\"example.com/iac-test-sdk/go/openapi/gen/switch_service\"\n")
	text += "\nfunc (c *ClientSet) Switch() *switch_service.SwitchServiceAPIService { return nil }\n"
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return input, loadDir
}

func generateSwitchThingWith(t *testing.T) (string, source.Input) {
	t.Helper()
	spec, _ := switchInputs(t)
	input, loadDir := switchProvider(t)
	input.OpenAPI = []byte(spec)
	out := filepath.Join(t.TempDir(), "switchthing")
	options := Options{Resource: "SwitchConfig", OutputDir: out, OverridesPath: filepath.Join("testdata", "switch-overrides.yaml")}
	if err := generateFromInput(options, input, loadDir); err != nil {
		t.Fatal(err)
	}
	return out, input
}

// Create sets the switch after its follow-up Update of the attributes that only Update sends,
// because that Update can change the field as a side effect.
func TestCreateSwitchesAfterTheFollowUpUpdate(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("templates", "resource.go.tmpl"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	update := strings.Index(text, "r.applyUpdateOnly(ctx, req.Config, req.Plan, &resp.State)")
	last := strings.LastIndex(text[:strings.Index(text, "func (r *Resource) Read(")], "r.applySwitch(ctx, req.Plan, &resp.State)")
	if update < 0 || last < 0 || last < update {
		t.Fatalf("Create must call applySwitch after applyUpdateOnly (applyUpdateOnly at %d, last applySwitch of Create at %d)", update, last)
	}
}
