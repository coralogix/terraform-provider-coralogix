package generator

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
	"github.com/coralogix/coralogix-management-sdk/iac/source"
)

// computedLine matches the line that makes an attribute Computed, as gofmt aligns it.
var computedLine = regexp.MustCompile(`(?m)^\s*Computed:\s+true,$`)

// fillThingAccessor gives the copy of the synthetic provider the client accessor of the FillThing
// service. A copy takes it, not the shared testdata/provider, so that no existing test input changes.
const fillThingAccessor = `package clientset

import "example.com/iac-test-sdk/go/openapi/gen/fill_things_service"

func (c *ClientSet) FillThings() *fill_things_service.FillThingsServiceAPIService {
	return &fill_things_service.FillThingsServiceAPIService{}
}
`

func generateFillThing(t *testing.T) (string, source.Input, error) {
	t.Helper()
	spec, err := os.ReadFile(filepath.Join("testdata", "fillthing.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	input, loadDir := copiedSyntheticInput(t)
	if err := os.WriteFile(filepath.Join(loadDir, "internal", "clientset", "fillthings.go"), []byte(fillThingAccessor), 0o644); err != nil {
		t.Fatal(err)
	}
	input.OpenAPI = spec
	out := filepath.Join(t.TempDir(), "fillthing")
	return out, input, generateFromInput(Options{Resource: "FillThing", OutputDir: out}, input, loadDir)
}

// A new resource whose response requires a nested object, list, and set that Create and Update leave
// optional: the server stores a value when the request omits the field, and every Get returns it.
// The generated attribute is Optional and Computed and keeps the state value for an unknown plan
// value. The fields that the response does not require, and the fields inside a list item, stay
// plain optional. The plain object, the rules, and the retention of a rule are those fields.
func TestGoldenOutputFillThing(t *testing.T) {
	out, input, err := generateFillThing(t)
	if err != nil {
		t.Fatal(err)
	}
	golden := filepath.Join("testdata", "golden", "fillthing")
	if *updateGolden {
		if err := os.RemoveAll(golden); err != nil {
			t.Fatal(err)
		}
		if err := copyDirectory(out, golden); err != nil {
			t.Fatal(err)
		}
	}
	if diff := compareDirectories(golden, out); diff != "" {
		t.Fatalf("golden output differs; run go test ./internal/generator -run TestGoldenOutputFillThing -update:\n%s", diff)
	}
	checkFilledSchema(t, readGenerated(t, out, "schema.go"))
	model := readGenerated(t, out, "model.go")
	if !strings.Contains(model, "Retention types.Object") {
		t.Error("model.go does not hold the retention as a types.Object, which can be unknown")
	}
	semantics, err := os.ReadFile(filepath.Join("testdata", "fillthing_semantics_test.go"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(out, "semantics_test.go"), semantics, 0o644); err != nil {
		t.Fatal(err)
	}
	compileGenerated(t, out, input)
}

// attributeBlock returns the lines from the line that starts with header to the line that closes
// the attribute, the first later line with the same indentation that is "},".
func attributeBlock(t *testing.T, schema, header string) string {
	t.Helper()
	lines := strings.Split(schema, "\n")
	closer := header[:len(header)-len(strings.TrimLeft(header, "\t"))] + "},"
	for i, line := range lines {
		if line != header {
			continue
		}
		for j := i + 1; j < len(lines); j++ {
			if lines[j] == closer {
				return strings.Join(lines[i:j+1], "\n")
			}
		}
		t.Fatalf("the attribute %q is not closed", strings.TrimSpace(header))
	}
	t.Fatalf("schema.go has no attribute %q", strings.TrimSpace(header))
	return ""
}

// An arm of a oneOf group of an object is the choice of the configuration, so a response that
// requires the arm does not make it server-filled, while a sibling that is not an arm still is.
func TestServerFilledSkipsOneOfGroupArms(t *testing.T) {
	filled := func(name string) *model.Field {
		return &model.Field{
			Name:     name,
			Type:     &model.Type{Kind: model.Object},
			Behavior: model.Normal,
			Attrs:    model.Attrs{Required: true},
			Create:   &model.Attrs{},
			Update:   &model.Attrs{},
		}
	}
	arm, sibling := filled("arm"), filled("sibling")
	parent := &model.Type{
		Kind:   model.Object,
		Fields: []*model.Field{arm, sibling},
		Groups: []model.OneOfGroup{{Arms: []string{"arm", "other"}}},
	}
	markServerFilled(&model.Resource{Fields: []*model.ResourceField{{Name: "parent", Type: parent}}})
	if arm.Attrs.Computed || arm.Create.Computed || arm.Update.Computed {
		t.Error("an arm of a oneOf group is marked server-filled")
	}
	if !sibling.Attrs.Computed || !sibling.Create.Computed || !sibling.Update.Computed {
		t.Error("a field that is not an arm is not marked server-filled")
	}
}

// checkFilledSchema checks which attributes of the generated schema are server-filled.
func checkFilledSchema(t *testing.T, schema string) {
	t.Helper()
	// Each filled attribute is Optional and Computed, keeps a non-null state value, and says how to
	// change the stored value. The tab depth tells the attribute of settings from one of an item.
	for _, f := range []struct{ header, modifier string }{
		{"\t\t\t\t\t\"retention\": schema.SingleNestedAttribute{", "objectplanmodifier.UseNonNullStateForUnknown()"},
		{"\t\t\t\t\t\"tags\": schema.ListAttribute{", "listplanmodifier.UseNonNullStateForUnknown()"},
		{"\t\t\t\t\t\"modes\": schema.SetAttribute{", "setplanmodifier.UseNonNullStateForUnknown()"},
		// The window is filled in under an optional parent that the state can hold as null.
		{"\t\t\t\t\t\t\t\"window\": schema.SingleNestedAttribute{", "objectplanmodifier.UseNonNullStateForUnknown()"},
	} {
		block := attributeBlock(t, schema, f.header)
		if !computedLine.MatchString(block) {
			t.Errorf("%q is not Computed:\n%s", strings.TrimSpace(f.header), block)
		}
		for _, want := range []string{f.modifier, "the server fills in a value", "keeps the stored value"} {
			if !strings.Contains(block, want) {
				t.Errorf("%q has no %q:\n%s", strings.TrimSpace(f.header), want, block)
			}
		}
		if strings.Contains(block, ".UseStateForUnknown()") {
			t.Errorf("%q keeps a null state value, so the server cannot fill the child in under a parent added later", strings.TrimSpace(f.header))
		}
	}
	// The plain object, the advanced object itself, the rules, and the retention of a rule are not
	// filled: the response does not require them, or they are an item or inside one.
	for _, header := range []string{
		"\t\t\t\t\t\"plain\": schema.SingleNestedAttribute{",
		"\t\t\t\t\t\"advanced\": schema.SingleNestedAttribute{",
		"\t\t\t\t\t\"rules\": schema.ListNestedAttribute{",
		"\t\t\t\t\t\t\t\t\"retention\": schema.SingleNestedAttribute{",
	} {
		first := strings.SplitN(attributeBlock(t, schema, header), "\n", 3)
		if strings.Contains(first[1], "Computed") {
			t.Errorf("%q is Computed, want plain Optional", strings.TrimSpace(header))
		}
	}
}
