package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/source"
)

// moveThingAccessor gives the copy of the synthetic provider the client accessor of the MoveThing
// service. A copy takes it, not the shared testdata/provider, so that no existing test input changes.
const moveThingAccessor = `package clientset

import "example.com/iac-test-sdk/go/openapi/gen/move_things_service"

func (c *ClientSet) MoveThings() *move_things_service.MoveThingsServiceAPIService {
	return &move_things_service.MoveThingsServiceAPIService{}
}
`

// generateMoveThing generates MoveThing from the spec in testdata with movething-overrides.yaml.
func generateMoveThing(t *testing.T, spec string) (string, source.Input, error) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", spec))
	if err != nil {
		t.Fatal(err)
	}
	input, loadDir := copiedSyntheticInput(t)
	if err := os.WriteFile(filepath.Join(loadDir, "internal", "clientset", "movethings.go"), []byte(moveThingAccessor), 0o644); err != nil {
		t.Fatal(err)
	}
	input.OpenAPI = data
	out := filepath.Join(t.TempDir(), "movething")
	options := Options{Resource: "MoveThing", OutputDir: out, OverridesPath: filepath.Join("testdata", "movething-overrides.yaml")}
	return out, input, generateFromInput(options, input, loadDir)
}

// One overrides file generates a released resource before and after its API moves from a PUT with
// the id in the body to a PATCH with the id in the path. The file has no updateIDInBody, and an extra
// attribute has both inUpdate and maskPaths: the kind of the Update picks one. The semantics tests
// run the generated Update of each.
func TestMoveThingBeforeAndAfterPatch(t *testing.T) {
	for _, c := range []struct{ spec, semantics, file, want, not string }{
		{"movething-put.yaml", "movething_put_semantics_test.go", "replace.go", `{attr: "secret_settings_versions", serverDefault: false}`, "uniquePaths"},
		{"movething-patch.yaml", "movething_patch_semantics_test.go", "mask.go", `{attr: "secret_settings_versions", api: "settings", serverDefault: false}`, `api: "fields"`},
	} {
		t.Run(c.spec, func(t *testing.T) {
			out, input, err := generateMoveThing(t, c.spec)
			if err != nil {
				t.Fatal(err)
			}
			code := readGenerated(t, out, c.file)
			if !strings.Contains(code, c.want) {
				t.Errorf("%s does not have %s:\n%s", c.file, c.want, code)
			}
			if strings.Contains(code, c.not) {
				t.Errorf("%s has %s:\n%s", c.file, c.not, code)
			}
			semantics, err := os.ReadFile(filepath.Join("testdata", c.semantics))
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(out, "semantics_test.go"), semantics, 0o644); err != nil {
				t.Fatal(err)
			}
			compileGenerated(t, out, input)
		})
	}
}

// The overrides keep the checks that do not depend on the kind of the Update.
func TestMoveThingMaskPathsAreChecked(t *testing.T) {
	for _, c := range []struct{ name, spec, old, new, want string }{
		{"inUpdate alone on a PATCH", "movething-patch.yaml", "        maskPaths: [settings] # a PATCH names the field that the hook adds the secret settings to\n", "", "add maskPaths for an Update that is a PATCH"},
		{"maskPaths alone on a PUT", "movething-put.yaml", "        inUpdate: true # a PUT sends the whole thing\n", "", "add inUpdate for an Update that replaces the resource"},
		{"a mask path that is no field", "movething-patch.yaml", "maskPaths: [settings]", "maskPaths: [setings]", `names "setings"`},
	} {
		t.Run(c.name, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join("testdata", "movething-overrides.yaml"))
			if err != nil {
				t.Fatal(err)
			}
			text := string(data)
			if !strings.Contains(text, c.old) {
				t.Fatalf("the overrides do not contain %q", c.old)
			}
			path := filepath.Join(t.TempDir(), "overrides.yaml")
			if err := os.WriteFile(path, []byte(strings.Replace(text, c.old, c.new, 1)), 0o644); err != nil {
				t.Fatal(err)
			}
			spec, err := os.ReadFile(filepath.Join("testdata", c.spec))
			if err != nil {
				t.Fatal(err)
			}
			input, loadDir := copiedSyntheticInput(t)
			if err := os.WriteFile(filepath.Join(loadDir, "internal", "clientset", "movethings.go"), []byte(moveThingAccessor), 0o644); err != nil {
				t.Fatal(err)
			}
			input.OpenAPI = spec
			options := Options{Resource: "MoveThing", OutputDir: filepath.Join(t.TempDir(), "movething"), OverridesPath: path}
			err = generateFromInput(options, input, loadDir)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("error = %v, want one that contains %q", err, c.want)
			}
		})
	}
}
