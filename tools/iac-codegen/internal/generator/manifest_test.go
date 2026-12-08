package generator

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"

	"github.com/coralogix/coralogix-management-sdk/iac/manifest"
	"github.com/coralogix/coralogix-management-sdk/iac/model"
	"github.com/coralogix/coralogix-management-sdk/iac/source"
	"github.com/coralogix/terraform-provider-coralogix/tools/iac-codegen/internal/overrides"
)

// pinnedManifest builds the manifest of a generated resource from the pinned contract and its
// committed behavior-overrides file.
func pinnedManifest(t *testing.T, input source.Input, spec []byte, component, pkg string, readHooks []string) manifestResult {
	t.Helper()
	file, err := readOverrides(filepath.Join(input.ModuleRoot, "internal", "provider", "generated", pkg, "behavior-overrides.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	validated, err := validateOpenAPIWith(spec, component, model.OperationIDs{}, input.SDKModule, input.Module, file)
	if err != nil {
		t.Fatal(err)
	}
	result, err := manifestFor(validated.resource, validated.refs, validated.overrides, readHooks)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func pinnedInput(t *testing.T) source.Input {
	t.Helper()
	input, err := source.Resolve(".")
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal(err)
		}
		t.Skipf("the pinned SDK is not in the module cache: %v", err)
	}
	return input
}

// A field that a later contract adds to a released resource reaches its manifest without a
// behavior-overrides line, and the manifest keeps every entry that it had.
func TestManifestTakesANewFieldWithoutOverrides(t *testing.T) {
	input := pinnedInput(t)
	before := pinnedManifest(t, input, input.OpenAPI, "QuotaAllocationEntityTypeRuleSet", "quotaallocationruleset", nil)
	if before.Manifest == nil {
		t.Fatalf("no manifest: %s", before.Report.Text("manifest"))
	}
	var doc map[string]any
	if err := yaml.Unmarshal(input.OpenAPI, &doc); err != nil {
		t.Fatal(err)
	}
	schemas := doc["components"].(map[string]any)["schemas"].(map[string]any)
	properties := schemas["QuotaAllocationEntityTypeRule"].(map[string]any)["properties"].(map[string]any)
	properties["probeNote"] = map[string]any{"type": "string", "x-coralogix-presence": true, "description": "A note."}
	contract, err := yaml.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	after := pinnedManifest(t, input, contract, "QuotaAllocationEntityTypeRuleSet", "quotaallocationruleset", nil)
	if after.Manifest == nil {
		t.Fatalf("no manifest after the new field: %s", after.Report.Text("manifest"))
	}
	entries := map[string]manifest.Field{}
	for _, f := range after.Manifest.Fields {
		entries[f.Path] = f
	}
	for _, f := range before.Manifest.Fields {
		if !reflect.DeepEqual(entries[f.Path], f) {
			t.Errorf("the new field changed the entry of %s:\nbefore %+v\nafter  %+v", f.Path, f, entries[f.Path])
		}
	}
	got, ok := entries["rules[].probeNote"]
	if !ok || got.Target != "rules[].probe_note" {
		t.Errorf("the manifest has no entry that shows rules[].probeNote as rules[].probe_note: %+v", got)
	}
	if len(after.Manifest.Fields) != len(before.Manifest.Fields)+1 {
		t.Errorf("the new field added %d entries, want 1", len(after.Manifest.Fields)-len(before.Manifest.Fields))
	}
}

// A resource whose shape the format cannot hold has no manifest, and the report says why. A hook
// that changes a read has the same result.
func TestManifestRefusesWhatItCannotDescribe(t *testing.T) {
	input := pinnedInput(t)
	for _, test := range []struct {
		name, component, pkg string
		readHooks            []string
		want                 string // "" means that the resource has a manifest
	}{
		{"a list shown as a map", "E2M", "events2metric", nil, "keyedBy"},
		{"an unwrap line", "Preset", "preset", nil, "unwrap"},
		{"a time", "View", "view", nil, "rfc3339"},
		{"inline arms", "v2.Target", "archivelogs", nil, "inline"},
		{"unsupported arms of a nested object", "AiEvaluation", "aievaluation", nil, "unsupportedArms"},
		{"a hook that changes a read", "QuotaAllocationEntityTypeRuleSet", "quotaallocationruleset", []string{"BeforeFlatten"}, "BeforeFlatten"},
		{"an unwrap list that wraps the id", "GetTeamResponse", "team", nil, ""},
		{"a resource that the format holds", "QuotaAllocationEntityTypeRuleSet", "quotaallocationruleset", nil, ""},
		{"a resource with an optional extra attribute", "OutRuleGroupSet", "recordingrulesgroupsset", nil, ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			result := pinnedManifest(t, input, input.OpenAPI, test.component, test.pkg, test.readHooks)
			if test.want == "" {
				if result.Manifest == nil {
					t.Fatalf("no manifest: %s", result.Report.Text("manifest"))
				}
				return
			}
			if result.Manifest != nil {
				t.Fatal("the resource has a manifest, and it must have none")
			}
			if len(result.Report) != 1 || result.Report[0].Code != manifestCodeUnsupported || !strings.Contains(result.Report[0].Message, test.want) {
				t.Fatalf("got the report %v, want one %s issue that says %q", result.Report, manifestCodeUnsupported, test.want)
			}
		})
	}
}

// Every field of the structs that the manifest reads is either read, or known not to change what a
// read shows, or refused. A field that someone adds to one of the structs is refused until it is
// classified here and in manifest.go: a manifest must not describe a read that it does not understand.
func TestManifestClassifiesEveryConversionField(t *testing.T) {
	for _, test := range []struct {
		name          string
		typ           reflect.Type
		read, neutral []string
		refused       []string
	}{
		{"tfAttr", reflect.TypeOf(tfAttr{}), tfAttrRead, tfAttrNeutral,
			[]string{"StructDefault", "WriteOnly", "TrueOnly", "KeyedObject", "FoldEnum", "FoldArms", "TypedArm", "Typed",
				"FoldSide", "FoldFlag", "Extra"}},
		{"convObject", reflect.TypeOf(convObject{}), convObjectRead, convObjectNeutral,
			[]string{"Group", "RequireOne", "OptionalGroup", "KeepPriorArm", "Local", "FlattenParents", "Carry", "Typed",
				"Lists", "Unsupported"}},
		{"convField", reflect.TypeOf(convField{}), convFieldRead, convFieldNeutral,
			[]string{"ValueNames", "ReadZeroAsNull", "Projection", "EmptyError", "EmptyDefault", "SplitArms", "ShowInverted",
				"RequestPosition", "StringFold", "ListFold", "Dist", "ItemID", "Join", "FoldModel", "Keyed", "Wrap", "Fold",
				"Negated", "Split", "Duration"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			var all []string
			for i := 0; i < test.typ.NumField(); i++ {
				all = append(all, test.typ.Field(i).Name)
			}
			for _, name := range slices.Concat(test.read, test.neutral, test.refused) {
				if !slices.Contains(all, name) {
					t.Errorf("%s is listed, and the struct has no such field", name)
				}
			}
			for _, name := range all {
				classes := 0
				for _, list := range [][]string{test.read, test.neutral, test.refused} {
					if slices.Contains(list, name) {
						classes++
					}
				}
				if classes != 1 {
					t.Errorf("the field %s is in %d classes, want exactly one: classify it as read, neutral, or refused", name, classes)
				}
			}
		})
	}
}

// A set field of a refused class makes the builder refuse, and a set field of the other classes does not.
func TestUnclassifiedFindsOnlyRefusedFields(t *testing.T) {
	a := &tfAttr{Name: "x", Description: "text", Validators: []string{"v"}, Sensitive: true}
	if got := unclassified(a, tfAttrRead, tfAttrNeutral); len(got) != 0 {
		t.Fatalf("got %v, want none", got)
	}
	a.WriteOnly, a.Extra = true, true
	if got := unclassified(a, tfAttrRead, tfAttrNeutral); !slices.Equal(got, []string{"WriteOnly", "Extra"}) {
		t.Fatalf("got %v, want WriteOnly and Extra", got)
	}
}

// Every key of a field line is read, neutral, or refused by the manifest builder, so a new key of the
// overrides file cannot change a read shape without the manifest noticing.
func TestManifestClassifiesEveryFieldKey(t *testing.T) {
	refused := []string{"valueNames", "asBool", "asString", "carrySiblings", "splitArms", "showInverted", "keyedBy", "unwrap",
		"itemName", "split", "join", "durationFormat", "distributeTo", "inline", "unsupportedIfEmpty"}
	// timeOfDay shows an object as a text, a shape that the manifest format does not have.
	refused = append(refused, "timeOfDay")
	for _, key := range slices.Concat(manifestReadKeys, manifestNeutralKeys) {
		if slices.Contains(refused, key) {
			t.Errorf("the key %s is both accepted and refused", key)
		}
	}
	keys := overrides.FieldKeys()
	for _, key := range slices.Concat(manifestReadKeys, manifestNeutralKeys, refused) {
		if !slices.Contains(keys, key) {
			t.Errorf("%s is classified, and a field line has no such key", key)
		}
	}
	for _, key := range keys {
		if !slices.Contains(manifestReadKeys, key) && !slices.Contains(manifestNeutralKeys, key) && !slices.Contains(refused, key) {
			t.Errorf("the key %s of a field line is not classified for the manifest: add it to manifestReadKeys, manifestNeutralKeys, or the refused list of this test", key)
		}
	}
}

// A rejected enum value that still reads back is refused for a configuration: a read shows it, but
// Terraform rejects the text that a renderer would write for it.
func TestEnumFactsRefuseARejectedValueThatReadsBack(t *testing.T) {
	vt := &model.Type{Kind: model.Enum, Values: []string{"T_PROMPT", "T_CONVERSATION"}, EnumZero: "T_UNSPECIFIED"}
	cf := &convField{Conv: convEnum, EnumMap: &enumMap{
		Values: []enumMapValue{{TF: "prompt", API: "T_PROMPT"}},
		Read:   []enumMapValue{{TF: "conversation", API: "T_CONVERSATION"}},
	}}
	enum, refused := enumFacts(cf, vt, false)
	if _, ok := enum["T_CONVERSATION"]; ok {
		t.Errorf("the rejected value is in the enum map: %v", enum)
	}
	if refused["T_CONVERSATION"] == "" || refused["T_UNSPECIFIED"] == "" {
		t.Errorf("the rejected value and the zero value must be refused, got %v", refused)
	}
	if got := enum["T_PROMPT"]; got == nil || *got != "prompt" {
		t.Errorf("the accepted value must keep its spelling, got %v", got)
	}
}

// A value that the validators of the attribute reject is refused, also when a read shows it.
func TestOnlyAcceptedRefusesWhatTheValidatorRejects(t *testing.T) {
	spell := func(s string) *string { return &s }
	enum := map[string]*string{"T_A": spell("a"), "T_B": spell("b"), "T_UNSPECIFIED": spell("T_UNSPECIFIED"), "T_NONE": nil}
	got, refused := onlyAccepted(enum, nil, []string{"a", "b"})
	if _, ok := got["T_UNSPECIFIED"]; ok || refused["T_UNSPECIFIED"] == "" {
		t.Errorf("the rejected value must be refused: enum %v refused %v", got, refused)
	}
	if got["T_A"] == nil || got["T_B"] == nil {
		t.Errorf("an accepted value must stay: %v", got)
	}
	if v, ok := got["T_NONE"]; !ok || v != nil {
		t.Errorf("a value that reads as null must stay as it is: %v", got)
	}
	if same, none := onlyAccepted(enum, nil, []string{"a", "b", "T_UNSPECIFIED"}); len(same) != len(enum) || none != nil {
		t.Errorf("with every value accepted nothing changes: %v %v", same, none)
	}
}
