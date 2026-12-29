package generator

import (
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
	"github.com/coralogix/terraform-provider-coralogix/tools/iac-codegen/internal/acceptance"
)

// kindResource has an enum whose values need different siblings:
//
//	kind: secret (untestable) | http (needs config with a url) | chat (needs config with a channel)
//
// The first value in the validator is the untestable one, so a config that took the first value
// would be one that no test can use.
func kindResource() *tfResource {
	field := func(name, value string) map[string]any {
		return map[string]any{"fieldName": name, "value": value}
	}
	config := func(fields ...map[string]any) map[string]any {
		items := make([]any, len(fields))
		for i, f := range fields {
			items[i] = f
		}
		return map[string]any{"fields": items}
	}
	kind := &tfAttr{
		Name: "kind", Property: "kind", Kind: "String", Optional: true, EnumSchema: "Kind",
		Validators:  []string{`stringvalidator.OneOf("secret", "http", "chat")`},
		EnumChoices: []enumOption{{"KIND_SECRET", "secret"}, {"KIND_HTTP", "http"}, {"KIND_CHAT", "chat"}},
		IaC: &model.IaCHints{ValueRequires: []model.IaCValueRequires{
			{Value: "KIND_SECRET", Untestable: "needs a vault"},
			{Value: "KIND_HTTP", Requires: []model.IaCRequires{{Field: "config", HasEquals: true, Equals: config(field("url", "https://example.com/hook"))}}},
			{Value: "KIND_CHAT", Requires: []model.IaCRequires{{Field: "config", HasEquals: true, Equals: config(field("channel", "alerts"), field("mention", "none"))}}},
		}},
	}
	configAttr := &tfAttr{Name: "config", Property: "config", Kind: "SingleNested", Optional: true, Attributes: []*tfAttr{
		{Name: "fields", Property: "fields", Kind: "ListNested", Optional: true, Attributes: []*tfAttr{
			{Name: "field_name", Property: "fieldName", Kind: "String", Required: true},
			{Name: "value", Property: "value", Kind: "String", Required: true},
		}},
	}}
	return exampleResource(
		&tfAttr{Name: "name", Kind: "String", Required: true},
		// The sibling comes first, so the test shows that the value is read before the siblings are made.
		configAttr,
		kind,
	)
}

// The full config sets the first value that a test can use, and the siblings that the value requires,
// in the object form of the contract. Names of the JSON are API names: fieldName is field_name.
func TestValueRequiresForcesSiblings(t *testing.T) {
	data := exampleAcceptance(t, kindResource())
	mustContain(t, "full", data.Full.Config,
		`kind = "http"`,
		`field_name = "url"`,
		`value = "https://example.com/hook"`,
	)
	mustNotContain(t, "full", data.Full.Config, `"secret"`, `channel`)
	var checks []string
	for _, c := range data.Full.Checks {
		checks = append(checks, c.Path+"="+c.Value)
	}
	got := strings.Join(checks, " ")
	for _, want := range []string{"config.fields.#=1", "config.fields.0.field_name=url", "config.fields.0.value=https://example.com/hook"} {
		if !strings.Contains(got, want) {
			t.Errorf("checks %q lack %s", got, want)
		}
	}
}

// Every testable value has a config of its own in the sweep, with its own siblings. An untestable value
// is in no config.
func TestValueRequiresSweep(t *testing.T) {
	data := exampleAcceptance(t, kindResource())
	var all []string
	for _, v := range data.Variants {
		all = append(all, v.Config)
	}
	sweep := strings.Join(all, "\n")
	mustContain(t, "sweep", sweep, `kind = "chat"`, `value = "alerts"`, `value = "none"`)
	mustNotContain(t, "sweep", sweep, `"secret"`, `https://example.com/hook`)
	mustNotContain(t, "updated", data.Updated.Config, `"secret"`)
	mustContain(t, "updated", data.Updated.Config, `field_name = "url"`)
}

// The minimal config leaves the optional enum out, so it does not set the siblings either.
func TestValueRequiresMinimalLeavesOut(t *testing.T) {
	data := exampleAcceptance(t, kindResource())
	mustNotContain(t, "minimal", data.Minimal.Config, `kind =`, `field_name`)
}

// A field of the knob that the attribute does not have is an error that names the knob, not a made-up
// value that the API may refuse.
func TestValueRequiresUnknownFieldFails(t *testing.T) {
	res := kindResource()
	kind := res.Attributes[2]
	kind.IaC.ValueRequires[1].Requires[0].Equals = map[string]any{"nope": 1}
	_, err := buildAcceptance(res, "example.com/provider", &acceptance.File{Resource: "Thing"}, nil)
	if err == nil || !strings.Contains(err.Error(), `no field "nope"`) {
		t.Fatalf("err = %v, want one that names the field", err)
	}
}

// withFieldMode adds an optional enum to the items of config.fields, and makes the http knob set it.
func withFieldMode() *tfResource {
	res := kindResource()
	items := res.Attributes[1].Attributes[0]
	items.Attributes = append(items.Attributes, &tfAttr{
		Name: "mode", Property: "mode", Kind: "String", Optional: true, EnumSchema: "FieldMode",
		EnumChoices: []enumOption{{"FIELD_MODE_PLAIN", "plain"}},
	})
	http := res.Attributes[2].IaC.ValueRequires[1].Requires[0].Equals.(map[string]any)
	http["fields"].([]any)[0].(map[string]any)["mode"] = "FIELD_MODE_PLAIN"
	return res
}

// An enum value that a knob sets below a forced object counts as set by the config. Without that, the
// sweep reports the value as left out although the config has it.
func TestValueRequiresRecordsNestedEnumCoverage(t *testing.T) {
	data, err := buildAcceptance(withFieldMode(), "example.com/provider", &acceptance.File{Resource: "Thing"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, "full", data.Full.Config, `mode = "plain"`)
}

// A value of the acceptance file for a field below a forced object wins over the knob, and the file
// line counts as used.
func TestValueRequiresHonorsFileValueBelowForcedObject(t *testing.T) {
	file, err := acceptance.Parse([]byte("resource: Thing\nvalues:\n  config.fields[].value: '\"from-file\"'\n"))
	if err != nil {
		t.Fatal(err)
	}
	data, err := buildAcceptance(kindResource(), "example.com/provider", file, nil)
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, "full", data.Full.Config, `field_name = "url"`, `value = "from-file"`)
	mustNotContain(t, "full", data.Full.Config, `https://example.com/hook`)
}

// kindResourceWithLabel is kindResource with an attribute of the forced object that the knob does not
// name.
func kindResourceWithLabel() *tfResource {
	res := kindResource()
	config := res.Attributes[1]
	config.Attributes = append(config.Attributes, &tfAttr{Name: "label", Property: "label", Kind: "String", Optional: true})
	return res
}

// An attribute of a forced object that the knob does not name stays in the config when the acceptance
// file sets it. A file line wins over a knob, also for the other attributes of the object.
func TestValueRequiresKeepsFileAttributeOfForcedObject(t *testing.T) {
	file, err := acceptance.Parse([]byte("resource: Thing\nvalues:\n  config.label: '\"from-file\"'\n"))
	if err != nil {
		t.Fatal(err)
	}
	data, err := buildAcceptance(kindResourceWithLabel(), "example.com/provider", file, nil)
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, "full", data.Full.Config, `field_name = "url"`, `label = "from-file"`)
}

// The same holds for the values of an upgrade case, such as a write-only value that only an upgrade
// test sets.
func TestValueRequiresKeepsUpgradeCaseAttributeOfForcedObject(t *testing.T) {
	file, err := acceptance.Parse([]byte("resource: Thing\nupgradeFrom: \"1.0.0\"\nupgradeCases:\n  - name: labeled\n    values:\n      config.label: '\"from-case\"'\n"))
	if err != nil {
		t.Fatal(err)
	}
	data, err := buildAcceptance(kindResourceWithLabel(), "example.com/provider", file, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(data.UpgradeCases) != 1 {
		t.Fatalf("upgrade cases = %d, want 1", len(data.UpgradeCases))
	}
	mustContain(t, "upgrade case", data.UpgradeCases[0].Config, `field_name = "url"`, `label = "from-case"`)
	mustNotContain(t, "full", data.Full.Config, `from-case`)
}

// A contract example never applies to an enum attribute (exampleItemFor skips attributes with enum
// choices or validators), so an example cannot bring back a value that a knob marks untestable. This
// test pins that: if examples ever apply to enums, they must skip untestable values.
func TestValueRequiresExcludesUntestableExample(t *testing.T) {
	res := kindResource()
	res.Attributes[2].Example = strExample("secret", "secret")
	data := exampleAcceptance(t, res)
	mustNotContain(t, "full", data.Full.Config, `"secret"`)
	mustNotContain(t, "updated", data.Updated.Config, `"secret"`)
	mustContain(t, "full", data.Full.Config, `kind = "http"`)
}

// An enum that requires a value of another enum with a knob of its own: the required enum is made
// after the one that requires it, whatever their order in the schema. Then its own requirement holds
// too (a requires b = y, and y requires extra = other).
func TestValueRequiresChainOfEnums(t *testing.T) {
	enum := func(name string, entries ...model.IaCValueRequires) *tfAttr {
		var values []string
		for _, e := range entries {
			values = append(values, strconv.Quote(e.Value))
		}
		return &tfAttr{
			Name: name, Property: name, Kind: "String", Optional: true,
			Validators: []string{"stringvalidator.OneOf(" + strings.Join(values, ", ") + ")"},
			IaC:        &model.IaCHints{ValueRequires: entries},
		}
	}
	req := func(field, value string) []model.IaCRequires {
		return []model.IaCRequires{{Field: field, HasEquals: true, Equals: value}}
	}
	second := enum("second",
		model.IaCValueRequires{Value: "x", Requires: req("extra", "needed")},
		model.IaCValueRequires{Value: "y", Requires: req("extra", "other")},
	)
	first := enum("first",
		model.IaCValueRequires{Value: "a", Requires: req("second", "y")},
		model.IaCValueRequires{Value: "b", Requires: req("second", "x")}, // so the sweep reaches x
	)
	res := exampleResource(
		&tfAttr{Name: "name", Kind: "String", Required: true},
		second, // before first in the schema: the chain order puts it after
		first,
		&tfAttr{Name: "extra", Property: "extra", Kind: "String", Optional: true},
	)
	data := exampleAcceptance(t, res)
	mustContain(t, "full", data.Full.Config, `first = "a"`, `second = "y"`, `extra = "other"`)
	mustNotContain(t, "full", data.Full.Config, `needed`)
	var sweep []string
	for _, v := range data.Variants {
		sweep = append(sweep, v.Config)
	}
	mustContain(t, "sweep", strings.Join(sweep, "\n"), `first = "b"`, `second = "x"`, `extra = "needed"`)
}

// An enum whose every value is untestable has no value that a config can set. The generator says so,
// and does not make up a string outside the enum.
func TestValueRequiresAllUntestableFails(t *testing.T) {
	res := kindResource()
	for i := range res.Attributes[2].IaC.ValueRequires {
		e := &res.Attributes[2].IaC.ValueRequires[i]
		e.Requires, e.Untestable = nil, "needs a vault"
	}
	// Only a required attribute fails: an optional one is left out of every config.
	res.Attributes[2].Optional, res.Attributes[2].Required = false, true
	_, err := buildAcceptance(res, "example.com/provider", &acceptance.File{Resource: "Thing"}, nil)
	if err == nil || !strings.Contains(err.Error(), "every value of kind is untestable") {
		t.Fatalf("err = %v, want one that says every value is untestable", err)
	}
}

// A forced object can hold lists, sets, and maps of plain values.
func TestValueRequiresScalarCollections(t *testing.T) {
	res := kindResource()
	config := res.Attributes[1]
	config.Attributes = append(config.Attributes,
		&tfAttr{Name: "tags", Property: "tags", Kind: "Set", ElementType: "types.StringType", Optional: true},
		&tfAttr{Name: "labels", Property: "labels", Kind: "Map", ElementType: "types.StringType", Optional: true},
		&tfAttr{Name: "ports", Property: "ports", Kind: "List", ElementType: "types.Int64Type", Optional: true},
	)
	http := res.Attributes[2].IaC.ValueRequires[1].Requires[0].Equals.(map[string]any)
	http["tags"] = []any{"a", "b"}
	http["labels"] = map[string]any{"team": "ops"}
	http["ports"] = []any{float64(80), float64(443)}
	data := exampleAcceptance(t, res)
	mustContain(t, "full", data.Full.Config, `tags = ["a", "b"]`, `labels = { "team" = "ops" }`, `ports = [80, 443]`)
	var checks []string
	for _, c := range data.Full.Checks {
		checks = append(checks, c.Path+"="+c.Value)
	}
	got := strings.Join(checks, " ")
	for _, want := range []string{"config.tags.#=2", "config.labels.team=ops", "config.ports.1=443"} {
		if !strings.Contains(got, want) {
			t.Errorf("checks %q lack %s", got, want)
		}
	}
}

// A oneOf arm that a forced object sets counts as set by the config. Each value of the enum sets another
// arm, so the sweep reaches both. Without that, the sweep reports an arm as left out.
func TestValueRequiresRecordsArmCoverage(t *testing.T) {
	res := kindResource()
	items := res.Attributes[1].Attributes[0]
	items.Attributes = append(items.Attributes,
		&tfAttr{Name: "by_text", Property: "byText", Kind: "String", Optional: true, OneOfGroup: "byText,byNumber", Component: "Item"},
		&tfAttr{Name: "by_number", Property: "byNumber", Kind: "String", Optional: true, OneOfGroup: "byText,byNumber", Component: "Item"},
	)
	entries := res.Attributes[2].IaC.ValueRequires
	set := func(i int, arm string) {
		cfg := entries[i].Requires[0].Equals.(map[string]any)
		cfg["fields"].([]any)[0].(map[string]any)[arm] = "x"
	}
	set(1, "byText")
	set(2, "byNumber")
	data, err := buildAcceptance(res, "example.com/provider", &acceptance.File{Resource: "Thing"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, "full", data.Full.Config, `by_text = "x"`)
}

// A knob can require a list, set, or map of plain values on a direct sibling, not only inside an
// object.
func TestValueRequiresCollectionSibling(t *testing.T) {
	res := kindResource()
	res.Attributes = append(res.Attributes, &tfAttr{Name: "tags", Property: "tags", Kind: "Set", ElementType: "types.StringType", Optional: true})
	http := &res.Attributes[2].IaC.ValueRequires[1]
	http.Requires = append(http.Requires, model.IaCRequires{Field: "tags", HasEquals: true, Equals: []any{"alerts", "ops"}})
	data := exampleAcceptance(t, res)
	mustContain(t, "full", data.Full.Config, `tags = ["alerts", "ops"]`)
}

// An arm with arm_fixed that a forced object sets makes the sweep step use a new resource, as an arm
// of a normal config does: an update cannot switch to or from it.
func TestValueRequiresFixedArmUsesNewResource(t *testing.T) {
	res := kindResource()
	items := res.Attributes[1].Attributes[0]
	items.Attributes = append(items.Attributes,
		&tfAttr{Name: "by_text", Property: "byText", Kind: "String", Optional: true, OneOfGroup: "byText,byNumber", Component: "Item", IaC: &model.IaCHints{ArmFixed: true}},
		&tfAttr{Name: "by_number", Property: "byNumber", Kind: "String", Optional: true, OneOfGroup: "byText,byNumber", Component: "Item"},
	)
	entries := res.Attributes[2].IaC.ValueRequires
	set := func(i int, arm string) {
		entries[i].Requires[0].Equals.(map[string]any)["fields"].([]any)[0].(map[string]any)[arm] = "x"
	}
	set(1, "byText")
	set(2, "byNumber")
	data, err := buildAcceptance(res, "example.com/provider", &acceptance.File{Resource: "Thing"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(data.Variants) == 0 {
		t.Fatal("no sweep step")
	}
	first := data.Variants[0].Config
	mustNotContain(t, "step 1", first, `resource "coralogix_thing" "test" {`)
	if !regexp.MustCompile(`"test_1[0-9]"`).MatchString(first) {
		t.Errorf("step 1 has no new resource:\n%s", first)
	}
}

// A map of objects can be required on a direct sibling and inside a forced object: the keys and the
// values of the knob are written, not made up.
func TestValueRequiresMapOfObjects(t *testing.T) {
	res := kindResource()
	rule := func(name, property string) *tfAttr {
		return &tfAttr{Name: name, Property: property, Kind: "MapNested", Optional: true, Attributes: []*tfAttr{
			{Name: "name", Property: "name", Kind: "String", Required: true},
		}}
	}
	res.Attributes[1].Attributes = append(res.Attributes[1].Attributes, rule("groups", "groups"))
	res.Attributes = append(res.Attributes, rule("rules", "rules"))
	http := &res.Attributes[2].IaC.ValueRequires[1]
	http.Requires[0].Equals.(map[string]any)["groups"] = map[string]any{"primary": map[string]any{"name": "alerts"}}
	http.Requires = append(http.Requires, model.IaCRequires{Field: "rules", HasEquals: true, Equals: map[string]any{"first": map[string]any{"name": "ops"}}})
	data := exampleAcceptance(t, res)
	mustContain(t, "full", data.Full.Config, `"primary" = {`, `name = "alerts"`, `"first" = {`, `name = "ops"`)
	var checks []string
	for _, c := range data.Full.Checks {
		checks = append(checks, c.Path+"="+c.Value)
	}
	got := strings.Join(checks, " ")
	for _, want := range []string{"config.groups.primary.name=alerts", "rules.first.name=ops"} {
		if !strings.Contains(got, want) {
			t.Errorf("checks %q lack %s", got, want)
		}
	}
}

// In a step of the sweep, a forced object stands for exactly the value of the knob: an optional
// attribute that the knob does not name is left out. Attributes that a kept attribute requires stay,
// so a value_requires knob below the object still forces its sibling.
func TestValueRequiresObjectHoldsOnlyWhatTheKnobNames(t *testing.T) {
	res := kindResource()
	items := res.Attributes[1].Attributes[0]
	items.Attributes = append(items.Attributes,
		&tfAttr{Name: "note", Property: "note", Kind: "String", Optional: true},
		&tfAttr{Name: "other", Property: "other", Kind: "String", Optional: true},
		&tfAttr{
			Name: "mode", Property: "mode", Kind: "String", Optional: true,
			Validators:  []string{`stringvalidator.OneOf("plain")`},
			EnumChoices: []enumOption{{"FIELD_MODE_PLAIN", "plain"}},
			IaC: &model.IaCHints{ValueRequires: []model.IaCValueRequires{
				{Value: "FIELD_MODE_PLAIN", Requires: []model.IaCRequires{{Field: "note", HasEquals: true, Equals: "needed by plain"}}},
			}},
		},
	)
	http := res.Attributes[2].IaC.ValueRequires[1].Requires[0].Equals.(map[string]any)
	http["fields"].([]any)[0].(map[string]any)["mode"] = "FIELD_MODE_PLAIN"
	// Another value sets "other", so the file check finds a config that sets it.
	chat := res.Attributes[2].IaC.ValueRequires[2].Requires[0].Equals.(map[string]any)
	chat["fields"].([]any)[0].(map[string]any)["other"] = "from chat"
	data := exampleAcceptance(t, res)
	mustContain(t, "full", data.Full.Config, `mode = "plain"`, `note = "needed by plain"`)
	var sweep []string
	for _, v := range data.Variants {
		sweep = append(sweep, v.Config)
	}
	mustContain(t, "sweep", strings.Join(sweep, "\n"), `other = "from chat"`)
	mustNotContain(t, "sweep", strings.Join(sweep, "\n"), `@{run}-other`, `@{run}-note`)
}

// The file checks still know the attributes that a forced object leaves out: a skip line for one of
// them is no error.
func TestValueRequiresKeepsLeftOutAttributesKnown(t *testing.T) {
	res := kindResource()
	items := res.Attributes[1].Attributes[0]
	items.Attributes = append(items.Attributes, &tfAttr{Name: "other", Property: "other", Kind: "String", Optional: true})
	file, err := acceptance.Parse([]byte("resource: Thing\nskip:\n  - config.fields[].other\n"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := buildAcceptance(res, "example.com/provider", file, nil); err != nil {
		t.Fatal(err)
	}
}

// Every plain kind that the normal walk makes can be pinned below a forced object, with its check.
func TestValueRequiresPlainKindsBelowForcedObject(t *testing.T) {
	res := kindResource()
	items := res.Attributes[1].Attributes[0]
	items.Attributes = append(items.Attributes,
		&tfAttr{Name: "count", Property: "count", Kind: "Int64", Optional: true},
		&tfAttr{Name: "small", Property: "small", Kind: "Int32", Optional: true},
		&tfAttr{Name: "on", Property: "on", Kind: "Bool", Optional: true},
		&tfAttr{Name: "ratio", Property: "ratio", Kind: "Float64", Optional: true},
	)
	http := res.Attributes[2].IaC.ValueRequires[1].Requires[0].Equals.(map[string]any)
	item := http["fields"].([]any)[0].(map[string]any)
	item["count"], item["small"], item["on"], item["ratio"] = float64(7), float64(3), true, 0.5
	chat := res.Attributes[2].IaC.ValueRequires[2].Requires[0].Equals.(map[string]any)["fields"].([]any)[0].(map[string]any)
	chat["count"], chat["small"], chat["on"], chat["ratio"] = float64(8), float64(4), false, 1.5
	data := exampleAcceptance(t, res)
	mustContain(t, "full", data.Full.Config, `count = 7`, `small = 3`, `on = true`, `ratio = 0.5`)
	var checks []string
	for _, c := range data.Full.Checks {
		checks = append(checks, c.Path+"="+c.Value)
	}
	got := strings.Join(checks, " ")
	for _, want := range []string{"config.fields.0.count=7", "config.fields.0.on=true", "config.fields.0.ratio=0.5"} {
		if !strings.Contains(got, want) {
			t.Errorf("checks %q lack %s", got, want)
		}
	}
}

// A field that conflicts with a field that a value requires loses to it, also when it has a
// value_requires knob of its own and comes first in the schema. The config must not hold both.
func TestValueRequiresConflictResolvedBeforeEmitting(t *testing.T) {
	res := kindResource()
	legacy := &tfAttr{
		Name: "legacy_mode", Property: "legacyMode", Kind: "String", Optional: true, EnumSchema: "LegacyMode",
		Validators:  []string{`stringvalidator.OneOf("on")`},
		EnumChoices: []enumOption{{"on", "on"}},
		IaC: &model.IaCHints{
			ConflictsWith: []string{"config"},
			ValueRequires: []model.IaCValueRequires{{Value: "on", Requires: []model.IaCRequires{{Field: "note", HasEquals: true, Equals: "legacy"}}}},
		},
	}
	note := &tfAttr{Name: "note", Property: "note", Kind: "String", Optional: true}
	// legacy_mode first: it wins the conflict with config until the knob of kind forces config.
	res.Attributes = append([]*tfAttr{res.Attributes[0], legacy}, res.Attributes[1:]...)
	res.Attributes = append(res.Attributes, note)
	// No config sets legacy_mode: kind always forces config, which it conflicts with. The file says so.
	file, err := acceptance.Parse([]byte("resource: Thing\nskip: [note]\nskipValues:\n  LegacyMode:\n    values: [on]\n    reason: conflicts with config, which every kind forces\n"))
	if err != nil {
		t.Fatal(err)
	}
	data, err := buildAcceptance(res, "example.com/provider", file, nil)
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, "full", data.Full.Config, `config = {`)
	mustNotContain(t, "full", data.Full.Config, `legacy_mode`, `note =`)
}

// An attribute below a forced object that the released provider lacks is left out of the config of the
// old provider, as in the normal walk.
func TestValueRequiresForcedObjectFollowsReleasedSchema(t *testing.T) {
	res := kindResource()
	items := res.Attributes[1].Attributes[0]
	items.Attributes = append(items.Attributes, &tfAttr{Name: "added", Property: "added", Kind: "String", Optional: true})
	http := res.Attributes[2].IaC.ValueRequires[1].Requires[0].Equals.(map[string]any)
	http["fields"].([]any)[0].(map[string]any)["added"] = "new"
	s := testSynth(t, "")
	s.released = map[string]bool{
		"name": true, "kind": true, "config": true, "config.fields": true,
		"config.fields[].field_name": true, "config.fields[].value": true,
	}
	body, _, err := s.attrs(res.Attributes, "", "", accFull, true)
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, "old provider", body, `field_name = "url"`)
	mustNotContain(t, "old provider", body, `added`)
	s.released = nil
	body, _, err = s.attrs(res.Attributes, "", "", accFull, true)
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, "new provider", body, `added = "new"`)
}

// Two enum attributes of an existing resource share one enum, so the sweep gives them different values:
// the second takes the next value that the first left. What each value requires must follow the value
// that the real build makes, not the value that a trial of the attribute alone would pick.
func TestValueRequiresSharedEnumFollowsTheSweep(t *testing.T) {
	enum := func(name, sibling string) *tfAttr {
		entry := func(value string) model.IaCValueRequires {
			return model.IaCValueRequires{Value: value, Requires: []model.IaCRequires{{Field: sibling, HasEquals: true, Equals: sibling + "-" + value}}}
		}
		return &tfAttr{
			Name: name, Property: name, Kind: "String", Optional: true, EnumSchema: "Mode",
			Validators:  []string{`stringvalidator.OneOf("x", "y", "z")`},
			EnumChoices: []enumOption{{"x", "x"}, {"y", "y"}, {"z", "z"}},
			IaC:         &model.IaCHints{ValueRequires: []model.IaCValueRequires{entry("x"), entry("y"), entry("z")}},
		}
	}
	res := exampleResource(
		&tfAttr{Name: "name", Kind: "String", Required: true},
		enum("first", "p"),
		enum("second", "q"),
		&tfAttr{Name: "p", Property: "p", Kind: "String", Optional: true},
		&tfAttr{Name: "q", Property: "q", Kind: "String", Optional: true},
	)
	res.CRUD.Existing = true
	data := exampleAcceptance(t, res)
	configs := []string{data.Full.Config}
	for _, v := range data.Variants {
		configs = append(configs, v.Config)
	}
	value := regexp.MustCompile(`(?m)^\s*(first|second) = "(\w)"`)
	required := regexp.MustCompile(`(?m)^\s*([pq]) = "(\w)-(\w)"`)
	for _, config := range configs {
		got := map[string]string{}
		for _, m := range value.FindAllStringSubmatch(config, -1) {
			got[m[1]] = m[2]
		}
		for _, m := range required.FindAllStringSubmatch(config, -1) {
			enumName := map[string]string{"p": "first", "q": "second"}[m[1]]
			if got[enumName] != m[3] {
				t.Errorf("%s = %q, but %s requires the value %q:\n%s", enumName, got[enumName], m[1], m[3], config)
			}
		}
	}
	all := strings.Join(configs, "\n")
	// The shared enum gives the second attribute the value after the one of the first.
	mustContain(t, "configs", all, `first = "y"`, `second = "z"`, `q = "q-z"`)
}

// An enum below a typedArms object takes the validators of the arm that the type names. What its value
// requires follows that value, so the trial must see the same validators as the real build.
func TestValueRequiresUsesTheValidatorsOfTheTypedArm(t *testing.T) {
	attrs := typedObject("sum", nil, map[string]map[string][]string{"sum": {"field": {`stringvalidator.OneOf("red")`}}})
	for _, a := range attrs {
		if a.Name == "field" {
			a.Property = "field"
			a.IaC = &model.IaCHints{ValueRequires: []model.IaCValueRequires{
				{Value: "red", Requires: []model.IaCRequires{{Field: "extra", HasEquals: true, Equals: "needs-red"}}},
			}}
		}
	}
	attrs = append(attrs, &tfAttr{Name: "extra", Property: "extra", Kind: "String", Optional: true})
	got := walk(t, attrs...)
	mustContain(t, "typed object", got, `field = "red"`, `extra = "needs-red"`)
}

// A field that the arm of a typedArms object requires is in the minimal config, although the schema
// makes it optional. Its value requires the same siblings as in the full config.
func TestValueRequiresForAFieldThatTheArmRequires(t *testing.T) {
	attrs := typedObject("sum", nil, map[string]map[string][]string{"sum": {"field": {`stringvalidator.OneOf("red")`}}})
	for _, a := range attrs {
		if a.Typed != nil {
			a.Typed.Required = map[string][]string{"sum": {"field"}}
		}
		if a.Name == "field" {
			a.Property = "field"
			a.IaC = &model.IaCHints{ValueRequires: []model.IaCValueRequires{
				{Value: "red", Requires: []model.IaCRequires{{Field: "extra", HasEquals: true, Equals: "needs-red"}}},
			}}
		}
	}
	attrs = append(attrs, &tfAttr{Name: "extra", Property: "extra", Kind: "String", Optional: true})
	s := testSynth(t, "")
	body, _, err := s.attrs(attrs, "", "", accMinimal, true)
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, "minimal", body, `field = "red"`, `extra = "needs-red"`)
}

// The type of a typedArms object can have a value_requires knob of its own. Its value forces its
// siblings, in the full and in the minimal config.
func TestValueRequiresOnTheTypeOfATypedObject(t *testing.T) {
	attrs := typedObject("sum", nil, nil)
	for _, a := range attrs {
		if a.Typed != nil {
			a.Property = "type"
			a.IaC = &model.IaCHints{ValueRequires: []model.IaCValueRequires{
				{Value: "sum", Requires: []model.IaCRequires{{Field: "extra", HasEquals: true, Equals: "needs-sum"}}},
				{Value: "all", Untestable: "no"},
				{Value: "list", Untestable: "no"},
			}}
		}
	}
	attrs = append(attrs, &tfAttr{Name: "extra", Property: "extra", Kind: "String", Optional: true})
	for _, mode := range []accMode{accFull, accMinimal} {
		body, _, err := testSynth(t, "").attrs(attrs, "", "", mode, true)
		if err != nil {
			t.Fatal(err)
		}
		mustContain(t, "typed object", body, `type = "sum"`, `extra = "needs-sum"`)
	}
}

// The config takes the first arm of a oneOf group that it can set, in the order of the real build. An
// arm with a value_requires knob is made before the others, so the resolution of the knob must see the
// same arm.
func TestValueRequiresOneOfArmOrder(t *testing.T) {
	attrs := []*tfAttr{
		{Name: "name", Kind: "String", Required: true},
		{Name: "first", Property: "first", Kind: "String", Optional: true, OneOfGroup: "first,second"},
		{
			Name: "second", Property: "second", Kind: "String", Optional: true, OneOfGroup: "first,second",
			Validators: []string{`stringvalidator.OneOf("v")`},
			IaC: &model.IaCHints{ValueRequires: []model.IaCValueRequires{
				{Value: "v", Requires: []model.IaCRequires{{Field: "extra", HasEquals: true, Equals: "needs-second"}}},
			}},
		},
		{Name: "extra", Property: "extra", Kind: "String", Optional: true},
	}
	body, _, err := testSynth(t, "").attrs(attrs, "", "", accFull, true)
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, "full", body, `second = "v"`, `extra = "needs-second"`)
	mustNotContain(t, "full", body, `first =`)
}

// An enum element of a list that a knob requires is written with the Terraform value of the API value.
func TestValueRequiresEnumElementsInACollection(t *testing.T) {
	res := kindResource()
	res.Attributes = append(res.Attributes, &tfAttr{
		Name: "modes", Property: "modes", Kind: "Set", ElementType: "types.StringType", Optional: true,
		EnumSchema:     "FieldMode",
		EnumChoices:    []enumOption{{"FIELD_MODE_PLAIN", "plain"}, {"FIELD_MODE_RICH", "rich"}},
		ElemValidators: []string{`stringvalidator.OneOf("plain", "rich")`},
	})
	http := &res.Attributes[2].IaC.ValueRequires[1]
	http.Requires = append(http.Requires, model.IaCRequires{Field: "modes", HasEquals: true, Equals: []any{"FIELD_MODE_PLAIN", "FIELD_MODE_RICH"}})
	data := exampleAcceptance(t, res)
	mustContain(t, "full", data.Full.Config, `modes = ["plain", "rich"]`)
	mustNotContain(t, "full", data.Full.Config, `FIELD_MODE`)
}

// An arm that holds another typedArms object: the enum of the outer arm is below the inner type, and
// the dry pass must keep the outer arm when it makes the arm of the inner type, as the real build does.
func TestValueRequiresKeepsTheOuterTypedArm(t *testing.T) {
	color := &tfAttr{
		Name: "color", Property: "color", Kind: "String", Optional: true, TypedArm: true,
		IaC: &model.IaCHints{ValueRequires: []model.IaCValueRequires{
			{Value: "red", Requires: []model.IaCRequires{{Field: "extra", HasEquals: true, Equals: "needs-red"}}},
		}},
	}
	values := &tfAttr{Name: "selected_values", Property: "selected_values", Kind: "String", Optional: true, TypedArm: true}
	inner := &tfAttr{Name: "selection_type", Property: "selection_type", Kind: "String", Required: true, TypedArm: true,
		Typed: &typedInfo{
			Checked: map[string]map[string][]string{"list": {}},
			Has:     map[string][]string{"list": {"selected_values"}},
			Attrs:   []*tfAttr{values},
		}}
	outer := &tfAttr{Name: "kind", Property: "kind", Kind: "String", Required: true,
		Validators: []string{`stringvalidator.OneOf("eq")`},
		Typed: &typedInfo{
			Has: map[string][]string{"eq": {"selection_type", "selected_values", "color"}},
			Checked: map[string]map[string][]string{"eq": {
				"color":          {`stringvalidator.OneOf("red")`},
				"selection_type": {`stringvalidator.OneOf("list")`},
			}},
			Attrs: []*tfAttr{inner, values, color},
		}}
	extra := &tfAttr{Name: "extra", Property: "extra", Kind: "String", Optional: true}
	body, _, err := testSynth(t, "").attrs([]*tfAttr{outer, inner, values, color, extra}, "", "", accFull, true)
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, "nested typed object", body, `color = "red"`, `extra = "needs-red"`)
}

// A pinned object keeps the attributes that a chain of enums requires, whatever their order in the
// schema: first requires second, and second requires extra, which comes before both.
func TestValueRequiresChainInsideAPinnedObject(t *testing.T) {
	res := kindResource()
	enum := func(name, sibling, equals string, value string) *tfAttr {
		return &tfAttr{
			Name: name, Property: name, Kind: "String", Optional: true,
			Validators: []string{`stringvalidator.OneOf("` + value + `")`},
			IaC: &model.IaCHints{ValueRequires: []model.IaCValueRequires{
				{Value: value, Requires: []model.IaCRequires{{Field: sibling, HasEquals: true, Equals: equals}}},
			}},
		}
	}
	config := res.Attributes[1]
	config.Attributes = append(config.Attributes,
		&tfAttr{Name: "extra", Property: "extra", Kind: "String", Optional: true},
		enum("second", "extra", "needs-extra", "x"),
		enum("first", "second", "x", "a"),
	)
	http := res.Attributes[2].IaC.ValueRequires[1].Requires[0].Equals.(map[string]any)
	http["first"] = "a" // only first is named
	delete(http, "fields")
	data := exampleAcceptance(t, res)
	mustContain(t, "full", data.Full.Config, `first = "a"`, `second = "x"`, `extra = "needs-extra"`)
}

// An attribute that a required enum forces into the minimal config is no absent attribute of it.
func TestValueRequiresMinimalAbsentLeavesOutForcedFields(t *testing.T) {
	res := exampleResource(
		&tfAttr{Name: "name", Kind: "String", Required: true},
		&tfAttr{
			Name: "mode", Property: "mode", Kind: "String", Required: true,
			Validators: []string{`stringvalidator.OneOf("v")`},
			IaC: &model.IaCHints{ValueRequires: []model.IaCValueRequires{
				{Value: "v", Requires: []model.IaCRequires{{Field: "tag", HasEquals: true, Equals: "t"}}},
			}},
		},
		&tfAttr{Name: "tag", Property: "tag", Kind: "String", Optional: true},
		&tfAttr{Name: "other", Property: "other", Kind: "String", Optional: true},
	)
	data := exampleAcceptance(t, res)
	mustContain(t, "minimal", data.Minimal.Config, `tag = "t"`)
	if slices.Contains(data.Minimal.Absent, "tag") || !slices.Contains(data.Minimal.Absent, "other") {
		t.Errorf("absent = %v, want other and not tag", data.Minimal.Absent)
	}
}

// The same holds for an optional computed attribute: when a required enum forces it into the minimal
// config, the test does not also expect its default or its kept value.
func TestValueRequiresMinimalRemovedLeavesOutForcedFields(t *testing.T) {
	res := exampleResource(
		&tfAttr{Name: "name", Kind: "String", Required: true},
		&tfAttr{
			Name: "mode", Property: "mode", Kind: "String", Required: true,
			Validators: []string{`stringvalidator.OneOf("v")`},
			IaC: &model.IaCHints{ValueRequires: []model.IaCValueRequires{
				{Value: "v", Requires: []model.IaCRequires{{Field: "tag", HasEquals: true, Equals: "t"}}},
			}},
		},
		&tfAttr{Name: "tag", Property: "tag", Kind: "String", Optional: true, Computed: true, Default: `stringdefault.StaticString("d")`},
	)
	data := exampleAcceptance(t, res)
	mustContain(t, "minimal", data.Minimal.Config, `tag = "t"`)
	for _, c := range data.Minimal.Checks {
		if c.Path == "tag" && c.Value == "d" {
			t.Errorf("the minimal config expects the default of tag, which it sets")
		}
	}
}

// A forced object sets the attributes that the knob names, with the values of the knob. In the full
// and the updated config, an optional attribute that the knob does not name takes its normal value,
// so a field that the API adds later is in a config with no edit of a knob or of the acceptance file.
// The minimal config and the steps of the sweep keep exactly the value of the knob: a sweep step stands
// for one enum value, and a made-up value next to it can be one that the API refuses for that value.
func TestValueRequiresFullConfigSetsAttributesTheKnobDoesNotName(t *testing.T) {
	res := kindResource()
	config := res.Attributes[1]
	config.Attributes = append(config.Attributes, &tfAttr{Name: "extra", Property: "extra", Kind: "String", Optional: true})
	items := config.Attributes[0]
	items.Attributes = append(items.Attributes, &tfAttr{Name: "note", Property: "note", Kind: "String", Optional: true})
	data := exampleAcceptance(t, res)
	for name, cfg := range map[string]string{"full": data.Full.Config, "updated": data.Updated.Config} {
		mustContain(t, name, cfg, `field_name = "url"`, `value = "https://example.com/hook"`, `extra =`, `note =`)
	}
	for _, v := range data.Variants {
		mustNotContain(t, "sweep", v.Config, `extra =`, `note =`)
	}
}

// The items of a forced set of objects are checked as the normal walk checks the item of a set: one
// element check for each item, as the position of a set element is not known.
func TestValueRequiresChecksTheItemsOfAForcedSet(t *testing.T) {
	res := kindResource()
	res.Attributes[1].Attributes[0].Kind = "SetNested"
	data := exampleAcceptance(t, res)
	var elems []map[string]string
	for _, c := range data.Full.Checks {
		if c.Path == "config.fields.*" && c.Elem != nil {
			elems = append(elems, c.Elem)
		}
	}
	want := map[string]string{"field_name": "url", "value": "https://example.com/hook"}
	if len(elems) != 1 || !maps.Equal(elems[0], want) {
		t.Errorf("element checks of config.fields = %v, want one %v", elems, want)
	}
}

// A step of the sweep keeps an attribute that the knob does not name when the attribute still holds
// an enum value or a oneOf arm that no config has set. Without it, no config could set the second
// value of such an attribute, as every config that sets the enum forces the object.
func TestValueRequiresSweepReachesAValueBelowAForcedObject(t *testing.T) {
	res := kindResource()
	config := res.Attributes[1]
	config.Attributes = append(config.Attributes,
		&tfAttr{
			Name: "tone", Property: "tone", Kind: "String", Optional: true, EnumSchema: "Tone",
			Validators:  []string{`stringvalidator.OneOf("loud", "quiet")`},
			EnumChoices: []enumOption{{"TONE_LOUD", "loud"}, {"TONE_QUIET", "quiet"}},
		},
		&tfAttr{Name: "extra", Property: "extra", Kind: "String", Optional: true},
	)
	data := exampleAcceptance(t, res)
	mustContain(t, "full", data.Full.Config, `tone = "loud"`, `extra =`)
	var sweep []string
	for _, v := range data.Variants {
		sweep = append(sweep, v.Config)
	}
	mustContain(t, "sweep", strings.Join(sweep, "\n"), `tone = "quiet"`)
	mustNotContain(t, "sweep", strings.Join(sweep, "\n"), `extra =`)
}
