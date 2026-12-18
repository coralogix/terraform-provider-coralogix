package generator

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
	"github.com/coralogix/terraform-provider-coralogix/tools/iac-codegen/internal/overrides"
)

// groupSetOptions are the probe inputs of GroupSetThing. Its contract has a oneOf next to an allOf that
// holds another oneOf, its Create and Update bodies are inline, and its overrides keep one arm of the
// window oneOf in an inner group.
func groupSetOptions() ProbeOptions {
	return ProbeOptions{
		Resource:      "GroupSetThing",
		OpenAPIPath:   filepath.Join("testdata", "groupsetthing.yaml"),
		OverridesPath: filepath.Join("testdata", "groupsetthing-overrides.yaml"),
	}
}

// A new arm joins the group that holds the other arms of its oneOf, also when the lines keep one of
// those arms in a group inside it: the group holds one arm directly and one through its inner group.
func TestNewTopLevelArmJoinsAGroupThatHoldsAnArmThroughAnInnerGroup(t *testing.T) {
	resource := modelResource("Thing", "absolute", "relative", "extra")
	file := &overrides.File{Groups: map[string]overrides.Group{"window": {
		Fields: []string{"absolute"},
		Groups: map[string]overrides.Group{"relative": {Fields: []string{"relative"}}},
	}}}
	extendGroupArms(resource, file)
	if got := file.Groups["window"].Fields; len(got) != 2 || got[1] != "extra" {
		t.Fatalf("window = %v, want absolute and extra", got)
	}
	if got := file.Groups["window"].Groups["relative"].Fields; len(got) != 1 {
		t.Fatalf("the inner group took another arm: %v", got)
	}
}

// Any number of new arms joins the group: each arm that no line names goes in.
func TestManyNewTopLevelArmsJoinAGroupThatHoldsAnArmThroughAnInnerGroup(t *testing.T) {
	resource := modelResource("Thing", "absolute", "relative", "a", "b", "c", "d")
	file := &overrides.File{Groups: map[string]overrides.Group{"window": {
		Fields: []string{"absolute"},
		Groups: map[string]overrides.Group{"relative": {Fields: []string{"relative"}}},
	}}}
	extendGroupArms(resource, file)
	if got := strings.Join(file.Groups["window"].Fields, ","); got != "absolute,a,b,c,d" {
		t.Fatalf("window = %s", got)
	}
}

// A message with several oneOfs is an allOf of oneOfs in the contract. The oneof-arm change adds an arm
// to each of them, with a name that no other oneOf of the message has.
func TestProbeMutateAddsAnArmToEachOneOfOfAnAllOf(t *testing.T) {
	spec := `
components:
  schemas:
    Thing:
      type: object
      allOf:
        - oneOf:
            - {required: [a], type: object}
            - {required: [b], type: object}
            - {type: object, not: {anyOf: [{required: [a], type: object}, {required: [b], type: object}]}}
        - oneOf:
            - {required: [x], type: object}
            - {required: [y], type: object}
      properties:
        a: {type: string}
        b: {type: string}
        x: {type: string}
        y: {type: string}
`
	out, err := probeMutate([]byte(spec), ProbeOneOfArm, [][]string{{"Thing"}})
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]int{"zzProbeArm0": 3, "zzProbeArm0OneOf1": 2} {
		// the entry, the entry that allows none (the first oneOf only), the property
		if got := bytes.Count(out, []byte(name+"\n")) + bytes.Count(out, []byte(name+"]")) + bytes.Count(out, []byte(name+":")); got != want {
			t.Errorf("%s appears %d times, want %d:\n%s", name, got, want, out)
		}
	}
}

// The new arm of a oneOf whose arms have no fields has no fields, as a new refresh interval has none.
func TestProbeArmOfAOneOfOfFieldlessArmsIsFieldless(t *testing.T) {
	spec := `
components:
  schemas:
    Thing:
      type: object
      oneOf:
        - {required: [off], type: object}
        - {required: [fast], type: object}
      properties:
        off: {$ref: '#/components/schemas/Off'}
        fast: {$ref: '#/components/schemas/Fast'}
    Off: {type: object, additionalProperties: false}
    Fast: {type: object, additionalProperties: false}
`
	out, err := probeMutate([]byte(spec), ProbeOneOfArm, [][]string{{"Thing"}})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(out, []byte("ZzProbeEmpty0")) || bytes.Contains(out, []byte("zzProbeValue")) {
		t.Errorf("the new arm has fields:\n%s", out)
	}
}

// The inline request body of an operation is a member of a group, written op:<operationId>. The new arm
// is in the body and in the response together.
func TestProbeMutateEditsTheInlineRequestBodyOfAnOperation(t *testing.T) {
	spec := `
paths:
  /things:
    post:
      operationId: Things_Create
      requestBody:
        content:
          application/json:
            schema:
              type: object
              oneOf:
                - {required: [a], type: object}
                - {required: [b], type: object}
              properties:
                a: {type: string}
                b: {type: string}
components:
  schemas:
    Thing:
      type: object
      oneOf:
        - {required: [a], type: object}
        - {required: [b], type: object}
      properties:
        a: {type: string}
        b: {type: string}
`
	counting := &probeExtras{edited: map[string]bool{}, found: map[string]bool{}}
	out, err := probeMutateWith([]byte(spec), ProbeOneOfArm, [][]string{{"Thing", "op:Things_Create"}}, counting)
	if err != nil {
		t.Fatal(err)
	}
	if !counting.edited["Thing"] || !counting.edited["op:Things_Create"] {
		t.Fatalf("edited = %v\n%s", counting.edited, out)
	}
	if got := bytes.Count(out, []byte("zzProbeArm0:")); got != 2 {
		t.Errorf("the arm is a property %d times, want 2 (response and request body):\n%s", got, out)
	}
}

// A new arm of each oneOf of an allOf joins the groups of GroupSetThing, whose Create and Update bodies
// are inline and whose window keeps one arm in an inner group. The check passes with no line.
func TestProbeOneOfArmPassesForAnInlineBodyWithAnAllOfAndAnInnerGroup(t *testing.T) {
	results, err := probeChanges(groupSetOptions(), []string{ProbeOneOfArm})
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || !results[0].Passed {
		t.Fatalf("results = %+v", results)
	}
}

// Four new arms of the window oneOf pass too: each arm joins the group.
func TestManyNewArmsOfAGroupWithAnInnerGroupPass(t *testing.T) {
	spec := mustReadFile(t, filepath.Join("testdata", "groupsetthing.yaml"))
	extras := (*probeExtras)(nil)
	groups := [][]string{
		{"GroupSetThing", "op:GroupSets_Create", "op:GroupSets_Update"},
		{"GroupSetThing", "op:GroupSets_Create", "op:GroupSets_Update"},
		{"GroupSetThing", "op:GroupSets_Create", "op:GroupSets_Update"},
		{"GroupSetThing", "op:GroupSets_Create", "op:GroupSets_Update"},
	}
	out, err := probeMutateWith(spec, ProbeOneOfArm, groups, extras)
	if err != nil {
		t.Fatal(err)
	}
	options := groupSetOptions()
	options.OpenAPIPath = writeTemp(t, "four-arms.yaml", out)
	if err := Check(checkOptionsOf(options, options.OpenAPIPath)); err != nil {
		t.Fatalf("four new arms must pass with no line: %v", err)
	}
}

// A oneOf that the arm change cannot reach fails the change and names the oneOf. It is no warning.
func TestProbeFailsForAOneOfThatTheArmChangeSkips(t *testing.T) {
	passed := ProbeResult{Change: ProbeOneOfArm, Passed: true}
	got := probeUncoveredResult(passed, []string{"Thing: no oneof-arm target holds it"})
	if got.Passed || got.Component != "Thing" || !strings.Contains(got.Problem, "no oneof-arm target holds it") {
		t.Fatalf("result = %+v", got)
	}
	failed := ProbeResult{Change: ProbeOneOfArm, Component: "Other", Problem: "X"}
	if got := probeUncoveredResult(failed, []string{"Thing: y"}); got != failed {
		t.Fatalf("a failure of the check must stay: %+v", got)
	}
}

// A copy of a component at a place (types.<T>.at) is covered when its component is edited.
func TestProbeWithPlaceBasesAddsTheComponentOfAPlaceCopy(t *testing.T) {
	file := &overrides.File{PlaceClones: []*overrides.PlaceClone{{Component: "Element", Holder: "Card.value", Name: "ElementAtCardValue"}}}
	got := probeWithPlaceBases([]string{"ElementAtCardValue", "Other"}, file)
	if strings.Join(got, ",") != "ElementAtCardValue,Other,Element" {
		t.Fatalf("got %v", got)
	}
	if got := probeWithPlaceBases([]string{"A"}, nil); len(got) != 1 {
		t.Fatalf("got %v", got)
	}
}

func modelResource(name string, arms ...string) *model.Resource {
	return &model.Resource{Name: name, Groups: []model.OneOfGroup{{Arms: arms}}}
}

func mustReadFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func writeTemp(t *testing.T, name string, data []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}
