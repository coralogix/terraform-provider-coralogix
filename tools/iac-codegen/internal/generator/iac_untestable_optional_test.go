package generator

import (
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
	"github.com/coralogix/terraform-provider-coralogix/tools/iac-codegen/internal/acceptance"
)

// untestableEnum is an optional enum, or a set of its values, whose every value is untestable.
func untestableEnum(name, kind string) *tfAttr {
	a := &tfAttr{
		Name: name, Property: name, Kind: kind, Optional: true, EnumSchema: "Mode",
		EnumChoices: []enumOption{{"MODE_STRICT", "strict"}, {"MODE_OPEN", "open"}},
		IaC: &model.IaCHints{ValueRequires: []model.IaCValueRequires{
			{Value: "MODE_STRICT", Untestable: "locks out the test"},
			{Value: "MODE_OPEN", Untestable: "locks out the test"},
		}},
	}
	if kind != "String" {
		a.ElementType = "types.StringType"
	}
	return a
}

// untestableResource has such an attribute at the top level, as a set, in an object next to another
// field, alone in an object, and in the items of a list.
func untestableResource() *tfResource {
	computed := untestableEnum("computed_mode", "String")
	computed.Computed = true
	computed.Default = `stringdefault.StaticString("")`
	text := func(name string) *tfAttr { return &tfAttr{Name: name, Property: name, Kind: "String", Optional: true} }
	object := func(name, kind string, children ...*tfAttr) *tfAttr {
		return &tfAttr{Name: name, Property: name, Kind: kind, Optional: true, Attributes: children}
	}
	return exampleResource(
		&tfAttr{Name: "name", Kind: "String", Required: true},
		untestableEnum("mode", "String"),
		untestableEnum("modes", "Set"),
		computed,
		object("settings", "SingleNested", text("note"), untestableEnum("inner_mode", "String")),
		object("lock", "SingleNested", untestableEnum("lock_mode", "String")),
		object("rules", "ListNested", text("label"), untestableEnum("rule_mode", "String")),
	)
}

func allConfigs(data *acceptanceData) string {
	configs := []string{data.Full.Config, data.Updated.Config, data.Minimal.Config}
	if data.Defaults != nil {
		configs = append(configs, data.Defaults.Config)
	}
	for _, v := range data.Variants {
		configs = append(configs, v.Config)
	}
	return strings.Join(configs, "\n")
}

// No config and no state check names an optional attribute whose every value is untestable. A new
// resource does not fail on it as an attribute that no config sets.
func TestUntestableOptionalEnumIsLeftOut(t *testing.T) {
	data := exampleAcceptance(t, untestableResource())
	configs := allConfigs(data)
	mustContain(t, "configs", configs, `note = `, `label = `, `lock = {}`)
	mustNotContain(t, "configs", configs, `mode =`, `modes =`, `"strict"`, `"open"`)
	steps := append([]*accStep{data.Full, data.Updated, data.Minimal}, data.Variants...)
	var checked []string
	for _, step := range steps {
		for _, c := range append(step.Checks, step.Kept...) {
			checked = append(checked, c.Path)
		}
		checked = append(checked, step.Absent...)
	}
	mustNotContain(t, "checks", strings.Join(checked, "\n"), "mode")
}

// A values line of the acceptance file wins over the knob.
func TestUntestableOptionalEnumFileLineWins(t *testing.T) {
	file := &acceptance.File{Resource: "Thing", Values: map[string]string{"mode": `"open"`, "settings.inner_mode": `"strict"`}}
	data, err := buildAcceptance(untestableResource(), "example.com/provider", file, nil)
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, "full", data.Full.Config, `mode = "open"`, `inner_mode = "strict"`)
}

// A requires knob that needs the attribute gets an error, not a config with an untestable value or
// without the required sibling.
func TestUntestableOptionalEnumRequiredBySiblingFails(t *testing.T) {
	for name, requires := range map[string]model.IaCRequires{
		"any value": {Field: "mode"},
		"equals":    {Field: "mode", HasEquals: true, Equals: "MODE_STRICT"},
	} {
		t.Run(name, func(t *testing.T) {
			res := exampleResource(
				&tfAttr{Name: "name", Kind: "String", Required: true},
				&tfAttr{Name: "note", Property: "note", Kind: "String", Optional: true,
					IaC: &model.IaCHints{Requires: []model.IaCRequires{requires}}},
				untestableEnum("mode", "String"),
			)
			_, err := buildAcceptance(res, "example.com/provider", &acceptance.File{Resource: "Thing"}, nil)
			if err == nil || !strings.Contains(err.Error(), "every value of mode is untestable") {
				t.Fatalf("err = %v, want one that says every value is untestable", err)
			}
		})
	}
}

// Terraform sends the default of an attribute that a config leaves out, so the default must be
// testable, also when another value of the attribute is. A line of the file still wins.
func TestUntestableOptionalEnumWithADefaultFails(t *testing.T) {
	static := untestableEnum("mode", "String")
	static.Computed, static.Default = true, `stringdefault.StaticString("open")`
	server := untestableEnum("mode", "String")
	server.Computed, server.Modifiers = true, []string{`serverDefaultModifier{value: types.StringValue("open")}`}
	other := untestableEnum("mode", "String")
	other.Computed, other.Default = true, static.Default
	other.IaC.ValueRequires = other.IaC.ValueRequires[1:] // strict is testable
	for name, mode := range map[string]*tfAttr{"static": static, "server": server, "another value is testable": other} {
		for key, attr := range map[string]*tfAttr{
			"mode":          mode,
			"settings.mode": {Name: "settings", Property: "settings", Kind: "SingleNested", Optional: true, Attributes: []*tfAttr{mode}},
		} {
			t.Run(name+" "+key, func(t *testing.T) {
				res := exampleResource(&tfAttr{Name: "name", Kind: "String", Required: true}, attr)
				_, err := buildAcceptance(res, "example.com/provider", &acceptance.File{Resource: "Thing"}, nil)
				if err == nil || !strings.Contains(err.Error(), `the default "open" of `+key+" is untestable") {
					t.Fatalf("err = %v, want one that names %s and its default", err, key)
				}
				file := &acceptance.File{Resource: "Thing", Values: map[string]string{key: `"open"`}}
				if _, err := buildAcceptance(res, "example.com/provider", file, nil); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}
