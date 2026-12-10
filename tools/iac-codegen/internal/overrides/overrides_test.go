package overrides

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
	"github.com/coralogix/terraform-provider-coralogix/tools/iac-codegen/internal/enumtest"
)

// parseFilled parses a file like Parse. A test may write the accepted values of an enum on its
// enums line: they stand for the contract, so the helper fills each line as the generator does.
func parseFilled(data []byte) (*File, error) {
	text, contracts, err := enumtest.Split(string(data))
	if err != nil {
		return nil, err
	}
	f, err := Parse([]byte(text))
	if err != nil {
		return nil, err
	}
	for _, name := range sortedKeys(contracts) {
		if err := f.FillEnum(name, contracts[name]); err != nil {
			return nil, err
		}
	}
	return f, nil
}

const valid = `
resource: Thing
mode: existing
validators:
  inferred: false
api:
  requestWrapper: thing
  updateIDInBody: true
  clientSetID: true
types:
  Labels:
    required: []
  Target:
    fields:
      id: {skip: true}
enums:
  Kind: {zero: unspecified}
`

func TestParseAndPolicy(t *testing.T) {
	f, err := parseFilled([]byte(valid))
	if err != nil {
		t.Fatal(err)
	}
	want := model.Policy{
		Existing:       true,
		RequestWrapper: "thing",
		UpdateIDInBody: true,
		ClientSetID:    true,
		EnumAnyPrefix:  []string{"Kind"},
		Skip:           []string{"Target.id"},
		Released:       []string{"Target.id"},
	}
	if got := f.Policy(); !reflect.DeepEqual(got, want) {
		t.Fatalf("policy = %+v, want %+v", got, want)
	}
	var lines []string
	for _, l := range f.Lines() {
		lines = append(lines, l.String())
	}
	if got, want := strings.Join(lines, ","), "enums.Kind,types.Labels.required,types.Target.fields.id"; got != want {
		t.Fatalf("lines = %s, want %s", got, want)
	}
}

// updateAs and itemName are field lines of their own: a line that holds only one of them sets
// something, and both reach the policy of the iac module.
func TestUpdateAsAndItemNameAreFieldLines(t *testing.T) {
	data := "resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  Thing:\n    fields:\n      name: {updateAs: newName}\n      presets: {itemName: name, computed: false}\n"
	f, err := parseFilled([]byte(data))
	if err != nil {
		t.Fatal(err)
	}
	p := f.Policy()
	if want := map[string]string{"Thing.name": "newName"}; !reflect.DeepEqual(p.UpdateNames, want) {
		t.Errorf("UpdateNames = %v, want %v", p.UpdateNames, want)
	}
	if want := map[string]string{"Thing.presets": "name"}; !reflect.DeepEqual(p.ItemNames, want) {
		t.Errorf("ItemNames = %v, want %v", p.ItemNames, want)
	}
	var lines []string
	for _, l := range f.Lines() {
		lines = append(lines, l.String())
	}
	if got := strings.Join(lines, ","); !strings.Contains(got, "types.Thing.fields.name") || !strings.Contains(got, "types.Thing.fields.presets") {
		t.Errorf("lines = %s, want both field lines", got)
	}
	if _, err := parseFilled([]byte("resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  Thing:\n    fields:\n      name: {updateAs: \"a..b\"}\n")); err == nil || !strings.Contains(err.Error(), "updateAs") {
		t.Errorf("a bad updateAs path: err = %v, want an updateAs error", err)
	}
}

func TestPolicyCopiesBodyMask(t *testing.T) {
	text := `
resource: Thing
mode: existing
validators:
  inferred: false
api:
  updateMaskInBody: true
`
	f, err := parseFilled([]byte(text))
	if err != nil {
		t.Fatal(err)
	}
	if !f.Policy().UpdateMaskInBody {
		t.Fatal("policy did not copy updateMaskInBody")
	}
}

func TestParseIsStrict(t *testing.T) {
	tests := map[string]struct {
		text string
		want string
	}{
		"empty file":                                {"", "empty"},
		"unknown key":                               {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\nbogus: 1\n", "bogus"},
		"unknown nested":                            {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\napi:\n  requestWrappr: x\n", "requestWrappr"},
		"no resource":                               {"mode: existing\n", "resource is required"},
		"wrong mode":                                {"resource: Thing\nmode: new\n", `mode is "new"`},
		"no mode":                                   {"resource: Thing\n", `mode is ""`},
		"no validators":                             {"resource: Thing\nmode: existing\n", "validators.inferred is required"},
		"bad readEmptyAs":                           {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  T:\n    fields:\n      f: {readEmptyAs: zero}\n", "readEmptyAs"},
		"bad default":                               {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  T:\n    fields:\n      f: {default: {1: a}}\n", "default is"},
		"non-empty list default":                    {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  T:\n    fields:\n      f: {default: [a]}\n", "must be empty"},
		"send unknown as zero not computed":         {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  T:\n    fields:\n      f: {sendUnknownAsZero: true}\n", "needs computed: true"},
		"send unknown as zero with default":         {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  T:\n    fields:\n      f: {sendUnknownAsZero: true, computed: true, default: 1}\n", "never unknown"},
		"fold without a flag":                       {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  T:\n    fields:\n      f: {carrySiblings: {fold: {a: {into: b, markdownDescription: x}}}}\n", "needs into (another arm), flag, and markdownDescription"},
		"fold into itself":                          {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  T:\n    fields:\n      f: {carrySiblings: {fold: {a: {into: a, flag: f, markdownDescription: x}}}}\n", "needs into (another arm)"},
		"fold into a folded arm":                    {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  T:\n    fields:\n      f: {carrySiblings: {fold: {a: {into: b, flag: f, markdownDescription: x}, b: {into: c, flag: g, markdownDescription: y}}}}\n", "is folded itself"},
		"empty carried request value":               {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  T:\n    fields:\n      f: {carrySiblings: {requestValues: {a: {s: \"\"}}}}\n", "is empty"},
		"carrySiblings without requireOne":          {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  T:\n    fields:\n      f: {carrySiblings: {}}\n", "carrySiblings needs requireOne: true"},
		"requestPosition with a mode":               {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  T:\n    fields:\n      f: {requestPosition: true, computed: true}\n", "computed-only"},
		"split arms with another key":               {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  T:\n    fields:\n      f: {splitArms: true, requiresReplace: true}\n", "no attribute of its own"},
		"two validators":                            {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  T:\n    fields:\n      f: {validators: [{oneOf: [a], sizeAtLeast: 1}]}\n", "exactly one"},
		"empty line":                                {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  T:\n    fields:\n      f: {}\n", "sets nothing"},
		"skip and more":                             {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  T:\n    fields:\n      f: {skip: true, computed: true}\n", "skipped field"},
		"required list":                             {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  T:\n    required: [a]\n", "only the empty list"},
		"type with no op":                           {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  T: {}\n", "has no override"},
		"bad extra type":                            {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  T:\n    extraAttributes:\n      token_wo:\n        elementType: bool\n        markdownDescription: x\n", "elementType"},
		"dynamic with elementType":                  {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  T:\n    extraAttributes:\n      p:\n        dynamic: true\n        elementType: string\n        markdownDescription: x\n", "dynamic attribute has no elementType"},
		"inUpdate on a write-only extra":            {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  T:\n    extraAttributes:\n      p:\n        elementType: string\n        writeOnly: true\n        inUpdate: true\n        markdownDescription: x\n", "inUpdate cannot be combined with writeOnly"},
		"unwrap twice":                              {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\nunwrap: [A, A]\n", "names A twice"},
		"skip and unwrap":                           {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  T:\n    fields:\n      f: {skip: true, unwrap: true}\n", "skipped field"},
		"requestValue and name":                     {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  T:\n    fields:\n      f: {requestValue: X, name: g}\n", "requestValue field is no Terraform attribute"},
		"terraformType other than Int64":            {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  T:\n    fields:\n      f: {terraformType: Int16}\n", "want \"Int64\""},
		"serverOwned without skip":                  {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  T:\n    fields:\n      f: {serverOwned: true}\n", "serverOwned needs skip: true"},
		"serverOwned and dropItemWhen":              {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  T:\n    fields:\n      f: {skip: true, serverOwned: true, dropItemWhen: true}\n", "cannot both be set"},
		"skip and terraformType":                    {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  T:\n    fields:\n      f: {skip: true, terraformType: Int64}\n", "skipped field"},
		"skip and name":                             {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  T:\n    fields:\n      f: {skip: true, name: g}\n", "skipped field"},
		"bad name":                                  {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  T:\n    fields:\n      f: {name: Time-Frame}\n", "is not a Terraform attribute name"},
		"empty value name":                          {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  T:\n    fields:\n      f: {valueNames: {1: Sunday, 2: \"\"}}\n", "2 has an empty name"},
		"skip and asBool":                           {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  T:\n    fields:\n      f: {skip: true, asBool: true}\n", "skipped field"},
		"keepPriorArm with one field":               {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ngroups:\n  g: {fields: [a], optional: true, keepPriorArm: true}\n", "keepPriorArm needs two or more fields"},
		"keepPriorArm with computed":                {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ngroups:\n  g: {fields: [a, b], optional: true, computed: true, keepPriorArm: true}\n", "keepPriorArm does not go with computed or typedArms"},
		"keepPriorArm in a type group":              {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  T:\n    groups:\n      g: {fields: [a, b], optional: true, keepPriorArm: true}\n", "keepPriorArm is a key of a group of the resource"},
		"group computed without optional":           {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  T:\n    groups:\n      g: {fields: [a], computed: true}\n", "computed needs optional: true"},
		"group useStateForUnknown without computed": {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  T:\n    groups:\n      g: {fields: [a], optional: true, useStateForUnknown: true}\n", "useStateForUnknown needs computed: true"},
		"top-level group useStateForUnknown without computed": {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ngroups:\n  g: {fields: [a], optional: true, useStateForUnknown: true}\n", "useStateForUnknown needs computed: true"},
		"top-level computed without optional":                 {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ngroups:\n  g: {fields: [a], computed: true}\n", "computed needs optional: true"},
		"typedArms with infer":                                {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ngroups:\n  g:\n    fields: [a, b]\n    typedArms: {infer: true}\n", "typedArms of a group takes field, names, and default only"},
		"typedArms with asList":                               {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ngroups:\n  g:\n    fields: [a, b]\n    typedArms: {asList: true}\n", "typedArms of a group takes field, names, and default only"},
		"typedArms with value":                                {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ngroups:\n  g:\n    fields: [a, b]\n    typedArms: {value: v}\n", "typedArms of a group takes field, names, and default only"},
		"typedArms with requireOne":                           {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ngroups:\n  g:\n    fields: [a, b]\n    requireOne: true\n    typedArms: {}\n", "typedArms and requireOne cannot both be set"},
		"typedArms with an inner group":                       {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ngroups:\n  g:\n    fields: [a]\n    typedArms: {}\n    groups:\n      h: {fields: [b], optional: true}\n", "typedArms and groups cannot both be set"},
		"typedArms in an inner group":                         {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ngroups:\n  g:\n    fields: [a]\n    groups:\n      h:\n        fields: [b]\n        optional: true\n        typedArms: {}\n", "a group inside a group takes fields"},
		"typedArms names with the same value":                 {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ngroups:\n  g:\n    fields: [a, b]\n    typedArms: {names: {a: x, b: x}}\n", "are both \"x\""},
		"typedArms default with infer":                        {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ngroups:\n  g:\n    fields: [a, b]\n    typedArms: {default: a, infer: true}\n", "typedArms of a group takes field, names, and default only"},
		"typedArms of a type with a default":                  {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  T:\n    typedArms: {default: a}\n", "default is a key of the typedArms line of a group of the resource"},
		"typedArms in a group of a type":                      {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  T:\n    groups:\n      g:\n        fields: [a, b]\n        typedArms: {}\n", "groups and typedArms are keys of a group of the resource"},
		"group inside a group with computed":                  {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ngroups:\n  g:\n    fields: [a]\n    groups:\n      h: {fields: [b], optional: true, computed: true}\n", "groups.g.groups.h: a group inside a group takes fields, optional, and markdownDescription only"},
		"group inside a group with requireOne":                {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ngroups:\n  g:\n    fields: [a]\n    groups:\n      h: {fields: [b], optional: true, requireOne: true}\n", "a group inside a group takes fields"},
		"group inside a group inside a group":                 {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ngroups:\n  g:\n    fields: [a]\n    groups:\n      h:\n        fields: [b]\n        groups:\n          i: {fields: [c]}\n", "a group inside a group takes fields"},
		"field in a group and in the group inside it":         {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ngroups:\n  g:\n    fields: [a]\n    groups:\n      h: {fields: [a], optional: true}\n", "groups.g.groups.h: field a is also in groups.g"},
		"field in two groups inside a group":                  {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ngroups:\n  g:\n    fields: [a]\n    groups:\n      h: {fields: [b], optional: true}\n      i: {fields: [b], optional: true}\n", "field b is also in groups.g.groups.h"},
		"bad name of a group inside a group":                  {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ngroups:\n  g:\n    fields: [a]\n    groups:\n      Bad-Name: {fields: [b], optional: true}\n", "groups.g.groups.Bad-Name: the name is not a Terraform name"},
		"group inside a group without fields":                 {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ngroups:\n  g:\n    fields: [a]\n    groups:\n      h: {optional: true}\n", "groups.g.groups.h: fields is empty"},
		"group inside a group of a type":                      {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  T:\n    groups:\n      g:\n        fields: [a]\n        groups:\n          h: {fields: [b], optional: true}\n", "groups and typedArms are keys of a group of the resource"},
		"asString and asBool":                                 {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  T:\n    fields:\n      f: {asString: true, asBool: true}\n", "asString and asBool cannot both be set"},
		"asString and requireOne":                             {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  T:\n    fields:\n      f: {asString: true, requireOne: true}\n", "asString cannot be combined with requireOne"},
		"asString and collection":                             {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  T:\n    fields:\n      f: {asString: true, collection: set}\n", "asString shows the oneOf as one string"},
		"asString and enumExceptZero":                         {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  T:\n    fields:\n      f: {asString: true, validators: [{enumExceptZero: true}]}\n", "enumExceptZero cannot be set"},
		"skip and asString":                                   {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  T:\n    fields:\n      f: {skip: true, asString: true}\n", "skipped field"},
		"same value name":                                     {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  T:\n    fields:\n      f: {valueNames: {1: Sunday, 7: Sunday}}\n", "1 and 7 both have the name"},
		"name of a readable rejected value":                   {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\nenums:\n  E:\n    zero: unspecified\n    values: [E_ONE]\n    rejected: [E_TWO]\n    readRejected: true\n    names: {E_ONE: E_TWO}\n", "have the same Terraform value"},
		"bad nested group name":                               {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  T:\n    groups:\n      Bad-Name: {fields: [a]}\n", "types.T.groups.Bad-Name: the name is not a Terraform name"},
		"field in two nested groups":                          {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  T:\n    groups:\n      a: {fields: [x]}\n      b: {fields: [x]}\n", "field x is also in types.T.groups.a"},
		"computed required extra":                             {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  T:\n    extraAttributes:\n      p:\n        elementType: string\n        computed: true\n        required: true\n        markdownDescription: x\n", "computed cannot be combined with required"},
		"zero spelling of a readable rejected value":          {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\nenums:\n  E:\n    zero: E_TWO\n    values: [E_ONE]\n    rejected: [E_TWO]\n    readRejected: true\n", "zero and the rejected \"E_TWO\" have the same Terraform value"},
		"name that is the lower case":                         {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\nenums:\n  E:\n    values: [E_ONE]\n    names: {E_ONE: e_one}\n", "already the Terraform value"},
		"name that trimPrefix makes":                          {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\nenums:\n  E:\n    trimPrefix: E_\n    values: [E_ONE]\n    names: {E_ONE: one}\n", "already the Terraform value"},
		"name that verbatim makes":                            {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\nenums:\n  E:\n    verbatim: true\n    values: [E_ONE]\n    names: {E_ONE: E_ONE}\n", "already the Terraform value"},
		"data source lookup without id":                       {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ndataSource:\n  lookup: [name]\n", `dataSource.lookup must name "id"`},
		"data source lookup by label":                         {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ndataSource:\n  lookup: [id, label]\n", `dataSource.lookup: "label" is not supported`},
		"data source lookup twice":                            {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ndataSource:\n  lookup: [id, id]\n", `names "id" twice`},
		"data source duplicateNames without name":             {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ndataSource:\n  duplicateNames: first\n", `dataSource.duplicateNames needs "name" in dataSource.lookup`},
		"data source duplicateNames value":                    {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ndataSource:\n  lookup: [id, name]\n  duplicateNames: last\n", `dataSource.duplicateNames is "last", want "first"`},
		"data source readEmptyAs null":                        {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ndataSource:\n  types:\n    Thing:\n      fields:\n        f: {readEmptyAs: \"null\"}\n", `readEmptyAs is "null", want "value"`},
		"data source type with no line":                       {"resource: Thing\nmode: existing\nvalidators:\n  inferred: false\ndataSource:\n  types:\n    Thing: {}\n", "dataSource.types.Thing has no override"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := parseFilled([]byte(test.text))
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("err = %v, want it to contain %q", err, test.want)
			}
		})
	}
}

// A name line renames the Terraform attribute of a field, and idProperty names the field that
// holds the id. The policy keeps both.
func TestNameAndIDPropertyPolicy(t *testing.T) {
	f, err := parseFilled([]byte("resource: R\nmode: existing\nvalidators:\n  inferred: false\napi:\n  updateIDInBody: true\n  idProperty: uniqueIdentifier\ntypes:\n  R:\n    fields:\n      uniqueIdentifier: {name: id}\n      scheduleOperation: {name: operation, markdownDescription: The operation.}\n"))
	if err != nil {
		t.Fatal(err)
	}
	p := f.Policy()
	if p.IDProperty != "uniqueIdentifier" {
		t.Fatalf("IDProperty = %q, want uniqueIdentifier", p.IDProperty)
	}
	want := map[string]string{"R.uniqueIdentifier": "id", "R.scheduleOperation": "operation"}
	if !reflect.DeepEqual(p.Names, want) {
		t.Fatalf("Names = %v, want %v", p.Names, want)
	}
	if slices.Contains(p.Released, "R.scheduleOperation") {
		t.Fatal("a name line states no presence: the field must still follow the contract")
	}
}

// The accepted values of an enum are the contract values without the zero value and without the
// rejected ones, in the order of the contract. A rejected value is never accepted.
func TestFillEnumTakesTheContractWithoutZeroAndRejected(t *testing.T) {
	f, err := Parse([]byte("resource: R\nmode: existing\nvalidators:\n  inferred: false\nenums:\n  e.Kind: {zero: unspecified, rejected: [E_C]}\n"))
	if err != nil {
		t.Fatal(err)
	}
	if err := f.FillEnum("e.Kind", []string{"E_UNSPECIFIED", "E_B", "E_C", "E_A"}); err != nil {
		t.Fatal(err)
	}
	if got, want := f.Enums["e.Kind"].Values, []string{"E_B", "E_A"}; !slices.Equal(got, want) {
		t.Fatalf("Values = %v, want %v", got, want)
	}
	// A new value of the contract is accepted at once, with the plain name.
	if err := f.FillEnum("e.Kind", []string{"E_UNSPECIFIED", "E_B", "E_C", "E_A", "E_NEW"}); err != nil {
		t.Fatal(err)
	}
	if got, want := f.Enums["e.Kind"].Values, []string{"E_B", "E_A", "E_NEW"}; !slices.Equal(got, want) {
		t.Fatalf("Values = %v, want %v", got, want)
	}
	if got := f.Enums["e.Kind"].TFValue("E_NEW"); got != "e_new" {
		t.Fatalf("TFValue = %q, want e_new", got)
	}
}

func TestParseRefusesAValuesKey(t *testing.T) {
	_, err := Parse([]byte("resource: R\nmode: existing\nvalidators:\n  inferred: false\nenums:\n  e.Kind: {values: [A, B]}\n"))
	if err == nil || !strings.Contains(err.Error(), "values key is not read any more") {
		t.Fatalf("err = %v, want the values key to be refused", err)
	}
}

// A new value of an enum that has names entries and no trimPrefix takes the style of the entries
// (lower, UPPER, or Title, after the prefix of the enum name). With no single style, the generator
// asks for a names entry. A line with trimPrefix names the entries that differ from the plain rule,
// so a new value takes the plain rule.
func TestNewValueTakesTheStyleOfTheNames(t *testing.T) {
	const head = "resource: R\nmode: existing\nvalidators:\n  inferred: false\nenums:\n"
	tests := map[string]struct {
		line      string
		contract  []string
		value     string
		want      string
		undecided bool
	}{
		"Title": {"  DayOfWeek:\n    zero: Monday\n    names: {DAY_OF_WEEK_TUESDAY: Tuesday, DAY_OF_WEEK_SUNDAY: Sunday}\n",
			[]string{"DAY_OF_WEEK_UNSPECIFIED", "DAY_OF_WEEK_TUESDAY", "DAY_OF_WEEK_SUNDAY", "DAY_OF_WEEK_HOLIDAY"}, "DAY_OF_WEEK_HOLIDAY", "Holiday", false},
		"UPPER": {"  e.LogFilterOperationType:\n    zero: IS\n    names: {LOG_FILTER_OPERATION_TYPE_INCLUDES: INCLUDES, LOG_FILTER_OPERATION_TYPE_ENDS_WITH: ENDS_WITH}\n",
			[]string{"LOG_FILTER_OPERATION_TYPE_UNSPECIFIED", "LOG_FILTER_OPERATION_TYPE_INCLUDES", "LOG_FILTER_OPERATION_TYPE_ENDS_WITH", "LOG_FILTER_OPERATION_TYPE_MATCHES"}, "LOG_FILTER_OPERATION_TYPE_MATCHES", "MATCHES", false},
		"two styles that agree": {"  AlertDefPriority:\n    zero: P5\n    names: {ALERT_DEF_PRIORITY_P4: P4, ALERT_DEF_PRIORITY_P3: P3}\n",
			[]string{"ALERT_DEF_PRIORITY_UNSPECIFIED", "ALERT_DEF_PRIORITY_P4", "ALERT_DEF_PRIORITY_P3", "ALERT_DEF_PRIORITY_P2"}, "ALERT_DEF_PRIORITY_P2", "P2", false},
		"two styles that disagree": {"  AlertDefPriority:\n    zero: P5\n    names: {ALERT_DEF_PRIORITY_P4: P4, ALERT_DEF_PRIORITY_P3: P3}\n",
			[]string{"ALERT_DEF_PRIORITY_UNSPECIFIED", "ALERT_DEF_PRIORITY_P4", "ALERT_DEF_PRIORITY_P3", "ALERT_DEF_PRIORITY_URGENT"}, "ALERT_DEF_PRIORITY_URGENT", "", true},
		"no style": {"  NotifyOn:\n    zero: Triggered Only\n    names: {NOTIFY_ON_TRIGGERED_AND_RESOLVED: Triggered and Resolved}\n",
			[]string{"NOTIFY_ON_UNSPECIFIED", "NOTIFY_ON_TRIGGERED_AND_RESOLVED", "NOTIFY_ON_NEVER"}, "NOTIFY_ON_NEVER", "", true},
		"trimPrefix keeps the plain rule": {"  Unit:\n    trimPrefix: UNIT_\n    zero: unspecified\n    names: {UNIT_BYTES_IEC: bytes_iec_odd}\n",
			[]string{"UNIT_UNSPECIFIED", "UNIT_BYTES_IEC", "UNIT_FOO"}, "UNIT_FOO", "foo", false},
		"no names keeps the plain rule": {"  Plain:\n    zero: unspecified\n",
			[]string{"PLAIN_UNSPECIFIED", "PLAIN_ONE"}, "PLAIN_ONE", "plain_one", false},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			f, err := Parse([]byte(head + test.line))
			if err != nil {
				t.Fatal(err)
			}
			enum := ""
			for k := range f.Enums {
				enum = k
			}
			err = f.FillEnum(enum, test.contract)
			var undecided *UndecidedNames
			if test.undecided {
				if !errors.As(err, &undecided) || !slices.Contains(undecided.Values, test.value) {
					t.Fatalf("err = %v, want UndecidedNames for %s", err, test.value)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := f.Enums[enum].TFValue(test.value); got != test.want {
				t.Fatalf("TFValue(%s) = %q, want %q", test.value, got, test.want)
			}
		})
	}
}

// The prefix is the name of the enum in upper snake case, without its package.
func TestEnumNamePrefix(t *testing.T) {
	for component, want := range map[string]string{
		"DayOfWeek":                      "DAY_OF_WEEK_",
		"v3.AutoRetireTimeframe":         "AUTO_RETIRE_TIMEFRAME_",
		"notification_center.EntityType": "ENTITY_TYPE_",
		"LogsRatioTimeWindowValue":       "LOGS_RATIO_TIME_WINDOW_VALUE_",
	} {
		value := want + "X"
		if got := enumNamePrefix(component, []string{value}); got != want {
			t.Errorf("enumNamePrefix(%q) = %q, want %q", component, got, want)
		}
	}
	if got := enumNamePrefix("DayOfWeek", []string{"DAY_OF_WEEK_X", "OTHER_X"}); got != "" {
		t.Errorf("a value without the prefix: got %q, want none", got)
	}
}

func TestAValidatorSetsExactlyOneKey(t *testing.T) {
	_, err := parseFilled([]byte("resource: R\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  R:\n    fields:\n      f: {validators: [{enum: true, oneOf: [a]}]}\n"))
	if err == nil || !strings.Contains(err.Error(), "exactly one") {
		t.Fatalf("err = %v, want an error about the validator keys", err)
	}
}

// A resource without a released version may keep the limits of the contract as validators.
func TestInferredValidatorsOfAnUnreleasedResource(t *testing.T) {
	for _, inferred := range []bool{true, false} {
		file, err := parseFilled([]byte(fmt.Sprintf("resource: R\nmode: existing\nvalidators:\n  inferred: %t\n", inferred)))
		if err != nil {
			t.Fatalf("inferred %t: %v", inferred, err)
		}
		if got := *file.Validators.Inferred; got != inferred {
			t.Fatalf("inferred %t: Validators.Inferred = %t", inferred, got)
		}
	}
}

func TestARequiredFieldCannotBeComputed(t *testing.T) {
	_, err := parseFilled([]byte("resource: R\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  R:\n    fields:\n      f: {required: true, computed: true}\n"))
	if err == nil || !strings.Contains(err.Error(), "cannot be computed") {
		t.Fatalf("err = %v, want an error about a required and computed field", err)
	}
}

// A released number field, such as an Int64 with a static 0, states its default as a number.
func TestADefaultCanBeANumber(t *testing.T) {
	f, err := parseFilled([]byte("resource: R\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  R:\n    fields:\n      count: {computed: true, default: 0}\n      ratio: {computed: true, default: 0.5}\n"))
	if err != nil {
		t.Fatal(err)
	}
	fields := f.Types["R"].Fields
	if fields["count"].Default != 0 || fields["ratio"].Default != 0.5 {
		t.Fatalf("defaults = %#v, %#v, want 0 and 0.5", fields["count"].Default, fields["ratio"].Default)
	}
	if got := strings.Join(f.Policy().Defaults, ","); got != "R.count,R.ratio" {
		t.Fatalf("policy defaults = %s, want R.count,R.ratio", got)
	}
}

// A default can be null, an empty list, or an object. A YAML null decodes as a missing key, so Parse
// finds it in the YAML tree. The line with it is a line with a default, as one with a value is.
func TestADefaultCanBeNullOrAnObject(t *testing.T) {
	const head = "resource: R\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  R:\n    fields:\n"
	f, err := parseFilled([]byte(head + "      a: {computed: true, default: null}\n      b: {computed: true, default: ~}\n      c: {computed: true, default: {}}\n      d: {computed: true, default: {x: 1, y: {z: [], w: null}}}\n      e: {computed: true, default: []}\n"))
	if err != nil {
		t.Fatal(err)
	}
	fields := f.Types["R"].Fields
	for _, name := range []string{"a", "b"} {
		if !IsNullDefault(fields[name].Default) {
			t.Errorf("%s default = %#v, want the null default", name, fields[name].Default)
		}
	}
	if got, ok := fields["c"].Default.(map[string]any); !ok || len(got) != 0 {
		t.Errorf("c default = %#v, want an empty object", fields["c"].Default)
	}
	if got, ok := fields["d"].Default.(map[string]any); !ok || got["x"] != 1 || got["y"].(map[string]any)["w"] != nil {
		t.Errorf("d default = %#v, want the object", fields["d"].Default)
	}
	if IsNullDefault(fields["e"].Default) {
		t.Errorf("e default = %#v, want an empty list", fields["e"].Default)
	}
	if got := strings.Join(f.Policy().Defaults, ","); got != "R.a,R.b,R.c,R.d,R.e" {
		t.Errorf("policy defaults = %s, want the five lines", got)
	}
}

// A null default changes nothing outside a field line, so the file is refused instead of ignoring it.
func TestANullDefaultOutsideAFieldLineIsAnError(t *testing.T) {
	const head = "resource: R\nmode: existing\nvalidators:\n  inferred: false\n"
	tests := map[string]struct{ text, want string }{
		"extra attribute":   {head + "types:\n  R:\n    extraAttributes:\n      a: {type: set, elementType: string, optional: true, computed: true, default: null, markdownDescription: x}\n", "types.R.extraAttributes.a.default: default: null changes nothing here"},
		"list in an object": {head + "types:\n  R:\n    fields:\n      a: {computed: true, default: {x: 1}}\n      b: {computed: true, default: {x: 1, y: [a]}}\n", "a list default must be empty"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := parseFilled([]byte(test.text))
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("err = %v, want it to contain %q", err, test.want)
			}
		})
	}
	// A field that is named default is no key of a line.
	if _, err := parseFilled([]byte(head + "types:\n  R:\n    fields:\n      default: {computed: true, default: null}\n")); err != nil {
		t.Fatalf("a field named default: %v", err)
	}
}

// A line whose mode a server default cannot have replaces the server default of the contract:
// a default, no computed value, or a key that states what an omitted value plans and sends.
// Another line keeps it.
func TestLinesThatReplaceTheServerDefault(t *testing.T) {
	f, err := parseFilled([]byte("resource: R\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  R:\n    fields:\n" +
		"      a: {default: 0}\n      b: {required: true}\n      c: {computed: false}\n" +
		"      d: {computed: true}\n      e: {computed: true, useStateForUnknown: true}\n      f: {description: Text.}\n" +
		"      g: {computed: true, sendUnknownAsZero: true}\n      h: {computed: true, useNonNullStateForUnknown: true}\n" +
		"      i: {showInverted: true}\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(f.Policy().Defaults, ","); got != "R.a,R.c,R.e,R.g,R.h,R.i" {
		t.Fatalf("policy defaults = %s, want R.a,R.c,R.e,R.g,R.h,R.i", got)
	}
}

// Only a line that says how an omitted value behaves answers the presence question of the
// generator. A line that only changes a text, a validator, or the order does not.
func TestPolicyReleasesOnlyLinesThatStatePresence(t *testing.T) {
	text := valid + "  Words:\n    fields:\n      text: {description: A text.}\n      order: {keepPriorOrder: true}\n      mode: {computed: true}\n      zero: {default: false}\n      empty: {readEmptyAs: \"null\"}\n"
	text = strings.Replace(text, "enums:\n  Kind: {zero: unspecified}\n  Words:", "  Words:", 1)
	text += "enums:\n  Kind: {zero: unspecified}\n"
	f, err := parseFilled([]byte(text))
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Join(f.Policy().Released, ",")
	if want := "Target.id,Words.empty,Words.mode,Words.zero"; got != want {
		t.Fatalf("released = %s, want %s", got, want)
	}
}

func TestDeleteOperation(t *testing.T) {
	const head = "resource: R\nmode: existing\nvalidators:\n  inferred: false\napi:\n"
	f, err := parseFilled([]byte(head + "  delete:\n    operation: Service_ArchiveR\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got := f.Policy().DeleteOperation; got != "Service_ArchiveR" {
		t.Fatalf("delete operation = %q, want Service_ArchiveR", got)
	}
	if f.Lines() != nil {
		t.Fatalf("lines = %v, want none: the generator checks the operation itself", f.Lines())
	}
	tests := map[string]struct {
		text string
		want string
	}{
		"no operation":       {head + "  delete: {}\n", "api.delete.operation is required"},
		"empty operation":    {head + "  delete:\n    operation: \"\"\n", "api.delete.operation is required"},
		"unknown key":        {head + "  delete:\n    operation: Service_ArchiveR\n    before: deactivate\n", "before"},
		"operation scalar":   {head + "  delete: Service_ArchiveR\n", "overrides.Delete"},
		"also in operations": {head + "  delete:\n    operation: Service_ArchiveR\n  operations:\n    create: Service_CreateR\n    get: Service_GetR\n    update: Service_UpdateR\n    delete: Service_DeleteR\n", "keep only api.operations.delete"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := parseFilled([]byte(test.text))
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("err = %v, want it to contain %q", err, test.want)
			}
		})
	}
}

func TestEquality(t *testing.T) {
	const head = "resource: R\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  R:\n    fields:\n"
	f, err := parseFilled([]byte(head + "      config: {equality: yaml}\n      settings: {equality: json, description: A JSON object.}\n"))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, l := range f.Lines() {
		got = append(got, l.String()+"="+l.Equality+":"+strings.Join(l.Keys, "+"))
	}
	if want := "types.R.fields.config=yaml:equality,types.R.fields.settings=json:description+equality"; strings.Join(got, ",") != want {
		t.Fatalf("lines = %s, want %s", strings.Join(got, ","), want)
	}
	if released := f.Policy().Released; len(released) != 0 {
		t.Fatalf("released = %v: equality does not state presence", released)
	}
	tests := map[string]struct {
		line string
		want string
	}{
		"unknown value":  {"{equality: toml}", `equality is "toml"`},
		"upper case":     {"{equality: YAML}", `equality is "YAML"`},
		"skipped field":  {"{skip: true, equality: yaml}", "skipped field"},
		"not a scalar":   {"{equality: [yaml]}", "into string"},
		"empty is unset": {"{equality: \"\"}", "sets nothing"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := parseFilled([]byte(head + "      config: " + test.line + "\n"))
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("err = %v, want it to contain %q", err, test.want)
			}
		})
	}
}

func TestUnwrapPolicy(t *testing.T) {
	f, err := parseFilled([]byte("resource: R\nmode: existing\nvalidators:\n  inferred: false\nunwrap: [Query, UUID]\ntypes:\n  R:\n    fields:\n      label: {unwrap: true}\n      raw: {unwrap: false}\n"))
	if err != nil {
		t.Fatal(err)
	}
	p := f.Policy()
	if !reflect.DeepEqual(p.Unwrap, []string{"Query", "UUID"}) {
		t.Errorf("unwrap = %v", p.Unwrap)
	}
	if want := map[string]bool{"R.label": true, "R.raw": false}; !reflect.DeepEqual(p.UnwrapFields, want) {
		t.Errorf("unwrap fields = %v, want %v", p.UnwrapFields, want)
	}
	if len(p.Released) != 0 {
		t.Errorf("released = %v: an unwrap line says nothing about presence", p.Released)
	}
	for _, line := range f.Lines() {
		if !slices.Contains(line.Keys, "unwrap") {
			t.Errorf("line %s keys = %v, want unwrap", line, line.Keys)
		}
	}
}

// The keys that a resource generated in the released shape of a handwritten one needs: its type
// name, groups of top-level fields, and enum values with their prefix removed.
func TestReleasedShapeKeys(t *testing.T) {
	const head = "resource: R\nmode: existing\nvalidators:\n  inferred: false\n"
	f, err := parseFilled([]byte(head + "typeName: r_v2\ngroups:\n  sli:\n    fields: [a, b]\n    requireOne: true\n  window: {fields: [c]}\nenums:\n  E: {trimPrefix: E_, values: [E_ONE_DAY]}\n"))
	if err != nil {
		t.Fatal(err)
	}
	if f.GroupOf("b") != "sli" || f.GroupOf("c") != "window" || f.GroupOf("d") != "" {
		t.Fatalf("GroupOf = %q, %q, %q, want sli, window, and none", f.GroupOf("b"), f.GroupOf("c"), f.GroupOf("d"))
	}
	if got := f.Enums["E"].TFValue("E_ONE_DAY"); got != "one_day" {
		t.Fatalf("TFValue = %q, want one_day", got)
	}
	tests := map[string]struct{ text, want string }{
		"type name":           {"typeName: R-v2\n", "not a Terraform name"},
		"group name":          {"groups:\n  Sli: {fields: [a]}\n", "not a Terraform name"},
		"empty group":         {"groups:\n  sli: {fields: []}\n", "fields is empty"},
		"field in two groups": {"groups:\n  sli: {fields: [a]}\n  window: {fields: [a]}\n", "also in groups.sli"},
		"prefix of no value":  {"enums:\n  E: {trimPrefix: X_, values: [E_ONE]}\n", "not a prefix"},
		"between order":       {"types:\n  R:\n    fields:\n      f: {validators: [{between: [100, 0]}]}\n", "minimum and a maximum"},
		"two state modifiers": {"types:\n  R:\n    fields:\n      f: {useStateForUnknown: true, useNonNullStateForUnknown: true}\n", "cannot both be set"},
		"two validator kinds": {"types:\n  R:\n    fields:\n      f: {validators: [{exactlyOneOf: [g], atLeastOneOf: [h]}]}\n", "exactly one"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := parseFilled([]byte(head + test.text)); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("err = %v, want it to contain %q", err, test.want)
			}
		})
	}
}

func TestRejectUnknownOfAnUnreleasedResource(t *testing.T) {
	for _, reject := range []bool{false, true} {
		file, err := parseFilled([]byte(fmt.Sprintf("resource: R\nmode: existing\nvalidators:\n  inferred: true\n  rejectUnknown: %t\n", reject)))
		if err != nil {
			t.Fatal(err)
		}
		if got := file.Validators.RejectUnknown; got != reject {
			t.Fatalf("rejectUnknown %t: Validators.RejectUnknown = %t", reject, got)
		}
	}
}

func TestOptionalAndCreateAsPolicy(t *testing.T) {
	f, err := parseFilled([]byte("resource: R\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  R:\n    fields:\n      quota: {createAs: {limit: limitValue}}\n  Quota:\n    fields:\n      limit: {computed: true}\n  Item:\n    fields:\n      values: {optional: true}\n"))
	if err != nil {
		t.Fatal(err)
	}
	p := f.Policy()
	if want := map[string]map[string]string{"R.quota": {"limit": "limitValue"}}; !reflect.DeepEqual(p.CreateAs, want) {
		t.Errorf("createAs = %v, want %v", p.CreateAs, want)
	}
	if !reflect.DeepEqual(p.Optional, []string{"Item.values"}) {
		t.Errorf("optional = %v", p.Optional)
	}
	if !reflect.DeepEqual(p.Computed, []string{"Quota.limit"}) {
		t.Errorf("computed = %v", p.Computed)
	}
	for _, line := range f.Lines() {
		if line.Field == "values" && !line.Optional {
			t.Errorf("line %s does not say optional", line)
		}
	}
}

func TestOptionalAndCreateAsAreChecked(t *testing.T) {
	for name, field := range map[string]string{
		"required and optional":        "{required: true, optional: true}",
		"skip and optional":            "{skip: true, optional: true}",
		"skip and createAs":            "{skip: true, createAs: {limit: limitValue}}",
		"createAs with an empty field": "{createAs: {limit: ''}}",
		"createAs names a field twice": "{createAs: {limit: limitValue, max: limitValue}}",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := parseFilled([]byte("resource: R\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  R:\n    fields:\n      quota: " + field + "\n")); err == nil {
				t.Fatalf("%s: want an error", field)
			}
		})
	}
}

func TestCollectionAndNameAreChecked(t *testing.T) {
	for name, field := range map[string]string{
		"collection other than set":                 "{collection: list}",
		"name with upper case":                      "{name: Applications}",
		"name with a dash":                          "{name: has-limit}",
		"skip and name":                             "{skip: true, name: limits}",
		"atLeast and regexMatches in one validator": "{validators: [{atLeast: 0, regexMatches: {pattern: x}}]}",
		"requestValue and requestValueBy":           "{requestValue: A, requestValueBy: {b: B}}",
		"requestValueBy with an empty value":        "{requestValueBy: {b: ''}}",
		"skip and requestValueBy":                   "{skip: true, requestValueBy: {b: B}}",
		"keyedBy without a key":                     "{keyedBy: {value: v}}",
		"keyedBy with the key as value":             "{keyedBy: {key: k, value: k}}",
		"keyedBy and collection":                    "{keyedBy: {key: k}, collection: set}",
		"keyedBy object with a value":               "{keyedBy: {key: k, value: v, object: true}}",
		"keyedBy arms without object":               "{keyedBy: {key: k, arms: {A: a}}}",
		"keyedBy keyAs without object":              "{keyedBy: {key: k, keyAs: n}}",
		"regexMatches without a pattern":            "{validators: [{regexMatches: {message: m}}]}",
		"regexMatches that Go cannot compile":       "{validators: [{regexMatches: {pattern: '(?=x)'}}]}",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := parseFilled([]byte("resource: R\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  R:\n    fields:\n      quota: " + field + "\n")); err == nil {
				t.Fatalf("%s: want an error", field)
			}
		})
	}
}

func TestEnumNamesAreChecked(t *testing.T) {
	for name, enum := range map[string]string{
		"a name for a value that is not accepted": "{values: [A_ONE], names: {A_TWO: Two}}",
		"an empty name":                  "{values: [A_ONE], names: {A_ONE: ''}}",
		"two values with one name":       "{values: [A_ONE, A_TWO], names: {A_ONE: Same, A_TWO: Same}}",
		"a name equal to the zero value": "{zero: Unspecified, values: [A_ONE], names: {A_ONE: Unspecified}}",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := parseFilled([]byte("resource: R\nmode: existing\nvalidators:\n  inferred: false\nenums:\n  A: " + enum + "\n")); err == nil {
				t.Fatalf("%s: want an error", enum)
			}
		})
	}
}

func TestCreateAsAndNamesAreCheckedAcrossLines(t *testing.T) {
	for name, types := range map[string]string{
		"createAs on a nested component": "  Quota:\n    fields:\n      limit: {createAs: {max: maxValue}}\n",
		"two fields with one name":       "  R:\n    fields:\n      applicationFilters: {name: apps}\n      appFilters: {name: apps}\n",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := parseFilled([]byte("resource: R\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n" + types)); err == nil {
				t.Fatal("want an error")
			}
		})
	}
	if _, err := parseFilled([]byte("resource: R\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  R:\n    fields:\n      quota: {createAs: {limit: limitValue}}\n")); err != nil {
		t.Fatalf("createAs on the resource component: %v", err)
	}
}

func TestRequiresReplaceCannotBeComputed(t *testing.T) {
	_, err := parseFilled([]byte("resource: R\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  R:\n    fields:\n      f: {requiresReplace: true, computed: true}\n"))
	if err == nil || !strings.Contains(err.Error(), "requiresReplace cannot be combined with computed: true") {
		t.Fatalf("err = %v, want an error about requiresReplace and computed", err)
	}
}

func TestRequiresReplaceCannotBeFixed(t *testing.T) {
	_, err := parseFilled([]byte("resource: R\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  R:\n    fields:\n      f: {requiresReplace: true, requestValue: X}\n"))
	if err == nil || !strings.Contains(err.Error(), "requiresReplace cannot be set") {
		t.Fatalf("err = %v, want an error about requiresReplace and requestValue", err)
	}
}

func TestUnsupportedArmsKeys(t *testing.T) {
	const head = "resource: R\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  C:\n"
	tests := map[string]struct{ text, want string }{
		"no summary":       {"    unsupportedArms: [queue]\n    unsupportedDetail: D\n", "set together"},
		"arm twice":        {"    unsupportedArms: [queue, queue]\n    unsupportedSummary: S\n    unsupportedDetail: D\n", "twice"},
		"field line":       {"    unsupportedArms: [queue]\n    unsupportedSummary: S\n    unsupportedDetail: D\n    fields:\n      queue: {computed: true}\n", `"queue" also has a field line`},
		"text without arm": {"    unsupportedSummary: S\n    unsupportedDetail: D\n", "set together"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := parseFilled([]byte(head + test.text)); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("err = %v, want it to contain %q", err, test.want)
			}
		})
	}
	if _, err := parseFilled([]byte(head + "    unsupportedArms: [queue]\n    unsupportedSummary: S\n    unsupportedDetail: D\n")); err != nil {
		t.Fatal(err)
	}
}

func TestReadRejectedLower(t *testing.T) {
	base := "resource: R\nmode: existing\nvalidators:\n  inferred: false\nenums:\n  E:\n    values: [A]\n    rejected: [B]\n"
	for extra, want := range map[string]string{
		"    verbatim: true\n    readRejected: lower\n": "readRejected: lower excludes verbatim",
		"    readRejected: upper\n":                     `readRejected is "upper", want true, false, or lower`,
	} {
		if _, err := parseFilled([]byte(base + extra)); err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("%q: err = %v, want %q", extra, err, want)
		}
	}
	for extra, want := range map[string]string{"    readRejected: lower\n": "b", "    readRejected: true\n": "B"} {
		f, err := parseFilled([]byte(base + extra))
		if err != nil {
			t.Fatal(err)
		}
		if got := f.Enums["E"].RejectedTFValue("B"); got != want {
			t.Fatalf("%q: RejectedTFValue = %q, want %q", extra, got, want)
		}
	}
}

func TestUpdateMaskOmit(t *testing.T) {
	const head = "resource: R\nmode: existing\nvalidators:\n  inferred: false\n"
	if _, err := parseFilled([]byte(head + "updateMask: omit\n")); err == nil || !strings.Contains(err.Error(), "needs api.updateMaskInBody") {
		t.Fatalf("err = %v, want an error that asks for a body mask", err)
	}
	if _, err := parseFilled([]byte(head + "api:\n  updateMaskInBody: true\nupdateMask: send\n")); err == nil || !strings.Contains(err.Error(), `want "omit"`) {
		t.Fatalf("err = %v, want an error about the value", err)
	}
	if _, err := parseFilled([]byte(head + "api:\n  updateMaskInBody: true\nupdateMask: omit\n")); err != nil {
		t.Fatal(err)
	}
	// An Update by POST has no mask: it states the same line.
	if _, err := Parse([]byte(head + "api:\n  methods: {update: POST}\nupdateMask: omit\n")); err != nil {
		t.Fatal(err)
	}
	// A Create by PUT has no bearing on the Update mask.
	if _, err := Parse([]byte(head + "api:\n  methods: {create: PUT}\nupdateMask: omit\n")); err == nil || !strings.Contains(err.Error(), "needs api.updateMaskInBody") {
		t.Fatalf("err = %v, want an error that asks for a body mask or an Update by POST", err)
	}
}

func TestEnumAliasesAreChecked(t *testing.T) {
	base := "resource: R\nmode: existing\nvalidators:\n  inferred: false\nenums:\n  A: "
	if _, err := parseFilled([]byte(base + "{zero: unspecified, values: [A_ONE], trimPrefix: A_, aliases: {unspecified: one}}\n")); err != nil {
		t.Fatalf("the zero value as an alias: %v", err)
	}
	for name, enum := range map[string]struct{ text, want string }{
		"an alias that no config can set": {"{values: [A_ONE, A_TWO], aliases: {a_three: a_one}}", "no config can set it"},
		"a target that is no value":       {"{zero: unspecified, values: [A_ONE], aliases: {unspecified: a_two}}", "is not a value of the enum"},
		"the zero value as a target":      {"{zero: unspecified, values: [A_ONE], aliases: {a_one: unspecified}}", "is not a value of the enum"},
		"an alias of itself":              {"{values: [A_ONE], aliases: {a_one: a_one}}", "maps to itself"},
		"a chain":                         {"{values: [A_ONE, A_TWO], aliases: {a_one: a_two, a_two: a_one}}", "is an alias itself"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := parseFilled([]byte(base + enum.text + "\n"))
			if err == nil || !strings.Contains(err.Error(), enum.want) {
				t.Fatalf("err = %v, want %q", err, enum.want)
			}
		})
	}
}

func TestParseUpsertInlineAndName(t *testing.T) {
	text := `
resource: Target
mode: existing
typeName: archive_logs
singletonID: {fixed: settings}
validators:
  inferred: false
api:
  operations: {create: S_SetTarget, get: S_GetTarget, update: S_SetTarget, delete: none}
types:
  Target:
    fields:
      s3: {inline: true}
      isActive: {name: active, optional: true, computed: true, default: true}
`
	f, err := parseFilled([]byte(text))
	if err != nil {
		t.Fatal(err)
	}
	p := f.Policy()
	if f.TypeName != "archive_logs" || f.FixedID() != "settings" || f.IDFromAPI() || !f.Upserts() || p.Operations != (model.OperationIDs{}) ||
		!slices.Equal(f.InlinedFields(), []string{"s3"}) || p.Names["Target.isActive"] != "active" || slices.Contains(p.Optional, "Target.isActive") {
		t.Fatalf("file = %+v, policy = %+v", f, p)
	}
}

func TestParseRejectsUpsertInlineAndNameMistakes(t *testing.T) {
	const head = "resource: Target\nmode: existing\nvalidators:\n  inferred: false\n"
	const upsert = "api:\n  operations: {create: S, get: G, update: S, delete: none}\n"
	tests := map[string]struct{ text, want string }{
		"delete none with two calls":      {head + "api:\n  operations: {create: C, get: G, update: U, delete: none}\n", "create and update must name the same operation"},
		"delete none with idProperty":     {head + upsert + "  idProperty: uid\n", "idProperty"},
		"singletonID with both keys":      {head + "singletonID: {fixed: a, fromAPI: true}\n", "exactly one of fixed"},
		"singletonID with no key":         {head + "singletonID: {}\n", "exactly one of fixed"},
		"inline with other keys":          {head + "types:\n  Target:\n    fields:\n      s3: {inline: true, computed: true}\n", "sets only inline"},
		"inline with required and a name": {head + "types:\n  Target:\n    fields:\n      s3: {inline: true, required: true, name: bucket}\n", "sets only inline"},
		"inline with negate":              {head + "types:\n  Target:\n    fields:\n      s3: {inline: true, negate: true}\n", "sets only inline"},
		"inline with split":               {head + "types:\n  Target:\n    fields:\n      s3: {inline: true, split: \",\"}\n", "sets only inline"},
		"inline with requestAs":           {head + "types:\n  Target:\n    fields:\n      s3: {inline: true, requestAs: bucket}\n", "sets only inline"},
		"name not a Terraform name":       {head + "types:\n  Target:\n    fields:\n      isActive: {name: Active}\n", "is not a Terraform attribute name"},
		"skipped field with a name":       {head + "types:\n  Target:\n    fields:\n      isActive: {skip: true, name: active}\n", "a skipped field has no other behavior"},
		"the removed fixedID key":         {head + "fixedID: settings\n", "fixedID not found"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := parseFilled([]byte(test.text)); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("err = %v, want %q", err, test.want)
			}
		})
	}
}

// An inline line can say that the API always has the object, when the contract has no required
// list that can say so.
func TestParseInlineWithRequired(t *testing.T) {
	text := "resource: Target\nmode: existing\nvalidators:\n  inferred: false\ntypes:\n  Target:\n    fields:\n      s3: {inline: true, required: true}\n"
	f, err := parseFilled([]byte(text))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(f.InlinedFields(), []string{"s3"}) || !f.Types["Target"].Fields["s3"].Required {
		t.Fatalf("file = %+v, want s3 inlined and required", f)
	}
}

func TestExtraAttributeShapeErrors(t *testing.T) {
	tests := map[string]struct {
		extra ExtraAttribute
		want  string
	}{
		"unknown shape":                    {ExtraAttribute{Type: "tuple"}, "want string, int64, bool, set, list, or object"},
		"list without elements":            {ExtraAttribute{Type: "list"}, "needs elementType string"},
		"object without attributes":        {ExtraAttribute{Type: "object"}, "has attributes"},
		"attributes of a string":           {ExtraAttribute{Type: "string", Attributes: map[string]ExtraAttribute{"a": {Type: "string"}}}, "attributes belong to type: object"},
		"read-only object":                 {ExtraAttribute{Type: "object", Computed: true, Attributes: map[string]ExtraAttribute{"a": {Type: "string", MarkdownDescription: "d"}}}, "cannot be computed-only"},
		"optional without computed":        {ExtraAttribute{Type: "string", Optional: true}, "needs computed: true"},
		"optional and required":            {ExtraAttribute{Type: "string", Optional: true, Computed: true, Required: true}, "needs computed: true and no required"},
		"default without optional":         {ExtraAttribute{Type: "string", Computed: true, Default: "x"}, "default needs optional: true"},
		"equality on a set":                {ExtraAttribute{Type: "set", ElementType: "string", Equality: "json"}, "equality needs a string"},
		"unknown equality":                 {ExtraAttribute{Type: "string", Equality: "toml"}, "want json or yaml"},
		"state value of a plain attribute": {ExtraAttribute{Type: "string", UseStateForUnknown: true}, "needs a computed attribute"},
		"nested write-only":                {ExtraAttribute{Type: "object", Attributes: map[string]ExtraAttribute{"a": {Type: "string", WriteOnly: true, MarkdownDescription: "d"}}, MarkdownDescription: "d"}, "inside an object cannot be"},
		"nested without text":              {ExtraAttribute{Type: "object", Attributes: map[string]ExtraAttribute{"a": {Type: "string"}}, MarkdownDescription: "d"}, "attributes.a: markdownDescription is required"},
		"set without elements":             {ExtraAttribute{Type: "set"}, "needs elementType string"},
		"string with elements":             {ExtraAttribute{Type: "string", ElementType: "string"}, "string attribute has no elementType"},
		"computed write-only":              {ExtraAttribute{Type: "string", Computed: true, WriteOnly: true}, "computed cannot be combined"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			if err := test.extra.check("field"); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("err = %v, want %q", err, test.want)
			}
		})
	}
}

func TestParseOverwriteAndItemShape(t *testing.T) {
	text := `
resource: ThingList
mode: existing
singletonID: {fixed: things}
validators:
  inferred: false
api:
  overwrite:
    getQuery: {kind: THING_KIND_A}
  operations: {create: W, get: G, update: W, delete: W}
types:
  Thing:
    requestWrapper: thing
    fields:
      enabled: {requestAs: disabled, negate: true}
  Rules:
    fields:
      name: {split: ",", name: names}
`
	f, err := parseFilled([]byte(text))
	if err != nil {
		t.Fatal(err)
	}
	p := f.Policy()
	if !p.Overwrite || p.GetQuery["kind"] != "THING_KIND_A" || p.RequestWrappers["Thing"] != "thing" ||
		p.RequestNames["Thing.enabled"] != "disabled" || !slices.Equal(p.RequestNegated, []string{"Thing.enabled"}) {
		t.Fatalf("policy = %+v", p)
	}
	if f.Types["Rules"].Fields["name"].Split != "," || f.Upserts() {
		t.Fatalf("file = %+v", f)
	}
}

func TestParseRejectsOverwriteAndItemShapeMistakes(t *testing.T) {
	const head = "resource: ThingList\nmode: existing\nvalidators:\n  inferred: false\n"
	const overwrite = "api:\n  overwrite: {getQuery: {kind: A}}\n  operations: {create: W, get: G, update: W, delete: W}\n"
	tests := map[string]struct{ text, want string }{
		"overwrite with two writes":        {head + "api:\n  overwrite: {}\n  operations: {create: W, get: G, update: U, delete: W}\n", "name the write as create, update, and delete"},
		"overwrite with a request wrapper": {head + overwrite + "  requestWrapper: things\n", "cannot go with the other api keys"},
		"requestWrapper on the resource":   {head + overwrite + "types:\n  ThingList:\n    requestWrapper: list\n", "uses api.requestWrapper"},
		"split with a collection":          {head + overwrite + "types:\n  Rules:\n    fields:\n      name: {split: \",\", collection: set}\n", "split shows a string as a set"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := parseFilled([]byte(test.text)); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("err = %v, want %q", err, test.want)
			}
		})
	}
}

// schemaOptional goes with computed: true, not with computed: false or another mode key.
func TestSchemaOptionalModeKeys(t *testing.T) {
	yes, no := true, false
	if err := (Field{SchemaOptional: true, Computed: &yes}).check(); err != nil {
		t.Fatalf("schemaOptional with computed: true: %v", err)
	}
	optional := Field{SchemaOptional: true}
	optional.Optional = true
	for name, line := range map[string]Field{
		"computed: false": {SchemaOptional: true, Computed: &no},
		"required":        {SchemaOptional: true, Required: true},
		"optional":        optional,
	} {
		if err := line.check(); err == nil || !strings.Contains(err.Error(), "schemaOptional cannot be combined") {
			t.Errorf("%s: err = %v, want the schemaOptional error", name, err)
		}
	}
}

// The keys that keep a released shape are checked when the file is read: a bad value fails at parse, not
// in the generated code.
func TestReleasedShapeKeysAreChecked(t *testing.T) {
	for name, test := range map[string]struct {
		lines   string
		wantErr string
	}{
		"a duration format that does not exist": {
			lines:   "types:\n  Thing:\n    fields:\n      span: {durationFormat: seconds}\n",
			wantErr: "durationFormat is protoText or goDuration",
		},
		"a duration format": {lines: "types:\n  Thing:\n    fields:\n      span: {durationFormat: protoText}\n"},
		"an empty-object error without a detail": {
			lines:   "types:\n  Thing:\n    fields:\n      body: {unsupportedIfEmpty: {summary: Unsupported}}\n",
			wantErr: "unsupportedIfEmpty needs a summary and a detail",
		},
		"an empty-object error": {lines: "types:\n  Thing:\n    fields:\n      body: {unsupportedIfEmpty: {summary: Unsupported, detail: Not shown.}}\n"},
		"a top-level readEmptyAs that is no null": {
			lines:   "readEmptyAs: empty\n",
			wantErr: `readEmptyAs is "empty", want "null"`,
		},
		"a top-level readEmptyAs":   {lines: "readEmptyAs: \"null\"\n"},
		"a readNullAs with a value": {lines: "types:\n  Thing:\n    fields:\n      mode: {computed: true, readNullAs: unspecified}\n"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := parseFilled([]byte("resource: Thing\nmode: existing\nvalidators:\n  inferred: false\n" + test.lines))
			switch {
			case test.wantErr == "" && err != nil:
				t.Fatalf("Parse() = %v, want no error", err)
			case test.wantErr != "" && (err == nil || !strings.Contains(err.Error(), test.wantErr)):
				t.Fatalf("Parse() = %v, want an error with %q", err, test.wantErr)
			}
		})
	}
}
