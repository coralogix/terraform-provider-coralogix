package generator

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
	"github.com/coralogix/terraform-provider-coralogix/tools/iac-codegen/internal/overrides"
)

func asStringHolderFile() *overrides.File {
	return &overrides.File{Types: map[string]overrides.Type{"Holder": {Fields: map[string]overrides.Field{
		"window": {AsString: true}, "mode": {AsString: true}, "clean": {AsString: true},
	}}}}
}

// The message of an asString line is a oneOf that the one string shows. A property that the API adds
// beside the arms, and a new arm that the string cannot show, is taken out of the contract: a scalar, a
// list, a map, a message, and a third arm. The two known arms stay, also when the new properties come
// first in the property order.
func TestDropStringArmExtrasKeepsOnlyWhatTheStringShows(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "asstring-extras.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	doc, err := model.Load(data)
	if err != nil {
		t.Fatal(err)
	}
	rewritten, err := dropStringArmExtras(doc, data, asStringHolderFile())
	if err != nil {
		t.Fatal(err)
	}
	if rewritten == nil {
		t.Fatal("nothing was dropped")
	}
	after, err := model.Load(rewritten)
	if err != nil {
		t.Fatal(err)
	}
	for message, want := range map[string][]string{
		"Window":      {"customValue", "fixedValue"},
		"Mode":        {"fast", "lazy", "slow"}, // an arm without fields is one more spelling of the string
		"CleanWindow": {"customValue", "fixedValue"},
	} {
		schema, err := after.Components.Schemas.GetOrZero(message).BuildSchema()
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for name := range schema.Properties.KeysFromOldest() {
			got = append(got, name)
		}
		slices.Sort(got)
		if !slices.Equal(got, want) {
			t.Errorf("%s has the properties %v, want %v", message, got, want)
		}
		if len(schema.Required) != 0 {
			t.Errorf("%s still requires %v", message, schema.Required)
		}
		// One entry for each arm, and the entry that allows no arm.
		if len(schema.OneOf) != len(want)+1 {
			t.Errorf("%s has %d oneOf entries, want %d", message, len(schema.OneOf), len(want)+1)
		}
		not, err := schema.OneOf[len(schema.OneOf)-1].BuildSchema()
		if err != nil || not.Not == nil {
			t.Fatalf("%s: the last oneOf entry is not the one that allows no arm", message)
		}
		anyOf, err := not.Not.BuildSchema()
		if err != nil {
			t.Fatal(err)
		}
		if len(anyOf.AnyOf) != len(want) {
			t.Errorf("%s: the entry that allows no arm names %d arms, want %d", message, len(anyOf.AnyOf), len(want))
		}
	}
}

// A message that has only the arms that the string shows has nothing to drop, so the contract is not
// rewritten. Released contracts take this path.
func TestDropStringArmExtrasLeavesAMessageWithoutExtras(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "asstring-extras.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	doc, err := model.Load(data)
	if err != nil {
		t.Fatal(err)
	}
	file := &overrides.File{Types: map[string]overrides.Type{"Holder": {Fields: map[string]overrides.Field{"clean": {AsString: true}}}}}
	if rewritten, err := dropStringArmExtras(doc, data, file); err != nil || rewritten != nil {
		t.Errorf("rewritten = %d bytes, err = %v, want no rewrite", len(rewritten), err)
	}
	if rewritten, err := dropStringArmExtras(doc, data, nil); err != nil || rewritten != nil {
		t.Errorf("without a file: rewritten = %d bytes, err = %v, want no rewrite", len(rewritten), err)
	}
}

// New arms and fields of the message of an asString line change nothing in the generated resource:
// the output is the same files as for the contract without them, and the code still compiles.
func TestAsStringResourceIgnoresNewArmsAndFields(t *testing.T) {
	tests := map[string]struct {
		fixture, resource, overridesFile, component, old, extra string
	}{
		"an enum arm and a string arm": {
			fixture: "wrapthing", resource: "WrapThing", overridesFile: "wrapthing-overrides.yaml", component: "Window",
			old: "        customValue: {type: string}\n    WindowValue:",
			extra: `        customValue: {type: string}
        aaaScalar: {type: string, x-coralogix-presence: true}
        aaaFlag: {type: boolean, x-coralogix-presence: true}
        aaaCount: {type: integer, format: int32, x-coralogix-presence: true}
        aaaList: {type: array, items: {type: string}}
        aaaMap: {type: object, additionalProperties: {type: string}}
        aaaMessage: {$ref: '#/components/schemas/Label'}
        zzArm: {$ref: '#/components/schemas/Label'}
    WindowValue:`,
		},
		"arms without fields": {
			fixture: "groupsetthing", resource: "GroupSetThing", overridesFile: "groupsetthing-overrides.yaml", component: "Mode",
			old: "        balancedMode: {$ref: '#/components/schemas/ModeBalanced'}\n    ModeFast:",
			extra: `        balancedMode: {$ref: '#/components/schemas/ModeBalanced'}
        aaaScalar: {type: string, x-coralogix-presence: true}
        aaaList: {type: array, items: {type: string}}
        aaaMessage: {type: object, properties: {x: {type: string}}}
        zzArm: {type: object, properties: {x: {type: string}}}
    ModeFast:`,
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			spec, err := os.ReadFile(filepath.Join("testdata", test.fixture+".yaml"))
			if err != nil {
				t.Fatal(err)
			}
			changed := string(spec)
			if !strings.Contains(changed, test.old) {
				t.Fatalf("the fixture has no %q", test.old)
			}
			changed = strings.Replace(changed, test.old, test.extra, 1)
			changed = addOneOfArm(t, changed, test.component, "zzArm")
			generate := func(openapi string) (string, func(*testing.T)) {
				input, loadDir := syntheticInput(t)
				input.OpenAPI = []byte(openapi)
				out := filepath.Join(t.TempDir(), "out")
				options := Options{Resource: test.resource, OutputDir: out, OverridesPath: filepath.Join("testdata", test.overridesFile)}
				if err := generateFromInput(options, input, loadDir); err != nil {
					t.Fatal(err)
				}
				return out, func(t *testing.T) { compileGenerated(t, out, input) }
			}
			want, _ := generate(string(spec))
			got, compile := generate(changed)
			if diff := compareDirectories(want, got); diff != "" {
				t.Errorf("the new arm and fields changed the generated resource:\n%s", diff)
			}
			compile(t)
		})
	}
}

// addOneOfArm adds the property as an arm to the oneOf of the component: an entry that requires it, and
// the same entry in the list of the entry that allows no arm.
func addOneOfArm(t *testing.T, spec, component, arm string) string {
	t.Helper()
	start := strings.Index(spec, "\n    "+component+":\n")
	if start < 0 {
		t.Fatalf("the fixture has no component %s", component)
	}
	end := strings.Index(spec[start+1:], "\n    ")
	body := spec[start:]
	if end >= 0 {
		// The component ends at the next line that has the indent of a component.
		for i := start + 1; ; {
			next := strings.Index(spec[i:], "\n    ")
			if next < 0 {
				break
			}
			i += next
			if i+5 < len(spec) && spec[i+5] != ' ' && spec[i+5] != '#' {
				body = spec[start:i]
				break
			}
			i++
		}
	}
	entry := "        - {required: [" + arm + "], type: object}\n"
	notEntry := "              - {required: [" + arm + "], type: object}\n"
	changed := strings.Replace(body, "        - type: object\n          not:\n", entry+"        - type: object\n          not:\n", 1)
	if changed == body {
		t.Fatalf("component %s has no entry that allows no arm", component)
	}
	// The last line of the list of the entry that allows no arm is the last line that has this indent.
	lines := strings.Split(changed, "\n")
	last := -1
	for i, line := range lines {
		if strings.HasPrefix(line, "              - {required:") {
			last = i
		}
	}
	lines = slices.Insert(lines, last+1, strings.TrimSuffix(notEntry, "\n"))
	return strings.Replace(spec, body, strings.Join(lines, "\n"), 1)
}
