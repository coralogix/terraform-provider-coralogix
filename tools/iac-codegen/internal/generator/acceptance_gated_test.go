package generator

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
	"github.com/coralogix/terraform-provider-coralogix/tools/iac-codegen/internal/acceptance"
)

// gatedResource has a top-level schedule that the API takes only with the beta and gamma kinds.
//
//	schedule:        cadence (hourly, daily, weekly)
//	definition:      one of alpha, beta, gamma
const gatedFile = "onlyWithChoices:\n  schedule: [beta, gamma]\n"

func gatedResource() *tfResource {
	const group = "alpha,beta,gamma"
	return &tfResource{Package: "p", CRUD: &crudData{TypeName: "gated", IDAttr: "id", Resource: "Gated"}, Attributes: []*tfAttr{
		{Name: "name", Kind: "String", Required: true},
		{Name: "schedule", Kind: "SingleNested", Optional: true, Attributes: []*tfAttr{
			{Name: "cadence", Kind: "String", Optional: true, EnumSchema: "Cadence", EnumChoices: []enumOption{{"CADENCE_HOURLY", "hourly"}, {"CADENCE_DAILY", "daily"}, {"CADENCE_WEEKLY", "weekly"}}},
		}},
		{Name: "definition", Kind: "SingleNested", Required: true, Attributes: []*tfAttr{
			{Name: "alpha", Kind: "SingleNested", Optional: true, OneOfGroup: group, Component: "Def", Property: "alpha", Attributes: []*tfAttr{{Name: "limit", Kind: "Int64", Optional: true}}},
			{Name: "beta", Kind: "SingleNested", Optional: true, OneOfGroup: group, Component: "Def", Property: "beta", Attributes: []*tfAttr{{Name: "limit", Kind: "Int64", Optional: true}}},
			{Name: "gamma", Kind: "SingleNested", Optional: true, OneOfGroup: group, Component: "Def", Property: "gamma", Attributes: []*tfAttr{{Name: "limit", Kind: "Int64", Optional: true}}},
		}},
	}}
}

func gatedData(t *testing.T, fileText string) *acceptanceData {
	t.Helper()
	file, err := acceptance.Parse([]byte("resource: R\n" + fileText))
	if err != nil {
		t.Fatal(err)
	}
	data, err := buildAcceptance(gatedResource(), "example.com/provider", file, nil)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

var resourceBlockStart = regexp.MustCompile(`(?m)^resource "`)

// copies splits a config into its resource blocks.
func copies(config string) []string {
	var out []string
	for _, block := range resourceBlockStart.Split(config, -1) {
		if strings.TrimSpace(block) != "" {
			out = append(out, block)
		}
	}
	return out
}

// A copy of the resource sets the schedule only when it takes a listed arm, in every config of the
// sweep. The schedule is set in at least one copy, and each of its enum values is.
func TestOnlyWithChoicesSetsTheFieldOnlyWithListedArms(t *testing.T) {
	configs := gatedConfigs(t, gatedResource(), gatedFile)
	checkGatedCopies(t, configs, "schedule = ", "beta = ", "gamma = ")
	all := strings.Join(configs, "\n")
	for _, value := range []string{"hourly", "daily", "weekly"} {
		if !strings.Contains(all, `cadence = "`+value+`"`) {
			t.Errorf("no config sets cadence %s", value)
		}
	}
}

// An element of a list that the sweep renders and then drops gives its arm back: a later attribute
// of the same copy must not count the dropped arm as taken.
func TestOnlyWithChoicesForgetsTheArmsOfADroppedElement(t *testing.T) {
	const group = "beta,alpha"
	res := &tfResource{Package: "p", CRUD: &crudData{TypeName: "gated", IDAttr: "id", Resource: "Gated"}, Attributes: []*tfAttr{
		{Name: "name", Kind: "String", Required: true},
		{Name: "items", Kind: "ListNested", Optional: true, Attributes: []*tfAttr{
			{Name: "beta", Kind: "SingleNested", Optional: true, OneOfGroup: group, Component: "Item", Property: "beta", Attributes: []*tfAttr{{Name: "limit", Kind: "Int64", Optional: true}}},
			{Name: "alpha", Kind: "SingleNested", Optional: true, OneOfGroup: group, Component: "Item", Property: "alpha", Attributes: []*tfAttr{{Name: "limit", Kind: "Int64", Optional: true}}},
		}},
		{Name: "level", Kind: "String", Optional: true, EnumSchema: "Level", EnumChoices: []enumOption{{"LEVEL_LOW", "low"}, {"LEVEL_MID", "mid"}, {"LEVEL_HIGH", "high"}}},
	}}
	configs := gatedConfigs(t, res, "onlyWithChoices:\n  level: [beta]\n")
	checkGatedCopies(t, configs, "level = ", "beta = ")
}

// A gated field that conflicts with a sibling competes for the conflict only in a copy that takes a
// listed arm: in another copy it must not hold back the sibling, and the sweep still sets both fields.
func TestOnlyWithChoicesGatesBeforeConflicts(t *testing.T) {
	const group = "alpha,beta"
	res := &tfResource{Package: "p", CRUD: &crudData{TypeName: "gated", IDAttr: "id", Resource: "Gated"}, Attributes: []*tfAttr{
		{Name: "name", Kind: "String", Required: true},
		{Name: "early", Property: "early", Kind: "String", Optional: true, IaC: &model.IaCHints{ConflictsWith: []string{"late"}}},
		{Name: "late", Property: "late", Kind: "String", Optional: true},
		{Name: "alpha", Kind: "SingleNested", Optional: true, OneOfGroup: group, Component: "Def", Property: "alpha", Attributes: []*tfAttr{{Name: "limit", Kind: "Int64", Optional: true}}},
		{Name: "beta", Kind: "SingleNested", Optional: true, OneOfGroup: group, Component: "Def", Property: "beta", Attributes: []*tfAttr{{Name: "limit", Kind: "Int64", Optional: true}}},
	}}
	configs := gatedConfigs(t, res, "onlyWithChoices:\n  early: [beta]\n")
	checkGatedCopies(t, configs, "early = ", "beta = ")
	if all := strings.Join(configs, "\n"); !strings.Contains(all, "late = ") {
		t.Fatalf("no config sets late:\n%s", all)
	}
	for _, config := range configs {
		for _, block := range copies("resource \"" + config) {
			if strings.Contains(block, "early = ") && strings.Contains(block, "late = ") {
				t.Errorf("a copy sets both sides of a conflict:\n%s", block)
			}
		}
	}
	if _, err := buildAcceptance(res, "example.com/provider", parseAcceptance(t, "resource: R\nonlyWithChoices:\n  early: [beta]\n"), nil); err != nil {
		t.Fatal(err)
	}
}

func TestOnlyWithChoicesGatesBeforeConflictsAcrossObjects(t *testing.T) {
	const group = "alpha,beta"
	res := &tfResource{Package: "p", CRUD: &crudData{TypeName: "gated", IDAttr: "id", Resource: "Gated"}, Attributes: []*tfAttr{
		{Name: "name", Kind: "String", Required: true},
		{Name: "early", Property: "early", Kind: "String", Optional: true, IaC: &model.IaCHints{ConflictsWith: []string{"late"}}},
		{Name: "late", Property: "late", Kind: "String", Optional: true},
		{Name: "definition", Kind: "SingleNested", Required: true, Attributes: []*tfAttr{
			{Name: "alpha", Kind: "SingleNested", Optional: true, OneOfGroup: group, Component: "Def", Property: "alpha", Attributes: []*tfAttr{{Name: "limit", Kind: "Int64", Optional: true}}},
			{Name: "beta", Kind: "SingleNested", Optional: true, OneOfGroup: group, Component: "Def", Property: "beta", Attributes: []*tfAttr{{Name: "limit", Kind: "Int64", Optional: true}}},
		}},
	}}
	configs := gatedConfigs(t, res, "onlyWithChoices:\n  early: [beta]\n")
	checkGatedCopies(t, configs, "early = ", "beta = ")
	if all := strings.Join(configs, "\n"); !strings.Contains(all, "late = ") {
		t.Fatalf("no config sets late:\n%s", all)
	}
	for _, config := range configs {
		for _, block := range copies("resource \"" + config) {
			if strings.Contains(block, "early = ") && strings.Contains(block, "late = ") {
				t.Errorf("a copy sets both sides of a conflict:\n%s", block)
			}
		}
	}
	if _, err := buildAcceptance(res, "example.com/provider", parseAcceptance(t, "resource: R\nonlyWithChoices:\n  early: [beta]\n"), nil); err != nil {
		t.Fatal(err)
	}
}

func parseAcceptance(t *testing.T, text string) *acceptance.File {
	t.Helper()
	file, err := acceptance.Parse([]byte(text))
	if err != nil {
		t.Fatal(err)
	}
	return file
}

// gatedConfigs returns the full config and the config of every sweep step.
func gatedConfigs(t *testing.T, res *tfResource, fileText string) []string {
	t.Helper()
	file, err := acceptance.Parse([]byte("resource: R\n" + fileText))
	if err != nil {
		t.Fatal(err)
	}
	s := &accSynth{file: file, idAttr: "id", known: map[string]bool{}, settable: map[string]bool{}, required: map[string]bool{}, used: map[string]bool{}, updated: map[string]bool{}, perPathArms: true, perPath: true, setPaths: map[string]bool{}, excused: map[string]bool{}}
	s.noteFirstArms(res.Attributes)
	if err := s.noteGated(res.Attributes); err != nil {
		t.Fatal(err)
	}
	s.cov = map[string]bool{}
	body, _, err := s.attrs(res.Attributes, "", "", accFull, true)
	if err != nil {
		t.Fatal(err)
	}
	configs := []string{body}
	steps, err := s.sweepSteps(res)
	if err != nil {
		t.Fatal(err)
	}
	for _, step := range steps {
		configs = append(configs, step.Config)
	}
	return configs
}

// checkGatedCopies fails when a copy of the resource sets the field without one of the arms, or when
// no copy sets the field.
func checkGatedCopies(t *testing.T, configs []string, field string, arms ...string) {
	t.Helper()
	withField := 0
	for _, config := range configs {
		for _, block := range copies("resource \"" + config) {
			sets := strings.Contains(block, field)
			listed := slices.ContainsFunc(arms, func(arm string) bool { return strings.Contains(block, arm) })
			if sets && !listed {
				t.Errorf("a copy sets %q without a listed arm:\n%s", field, block)
			}
			if sets {
				withField++
			}
		}
	}
	if withField == 0 {
		t.Fatalf("no copy sets %q", field)
	}
}

// A resource without the key keeps its configs, and its attributes keep their order.
func TestOnlyWithChoicesAbsentKeepsTheOrder(t *testing.T) {
	data := gatedData(t, "")
	full := data.Full.Config
	if strings.Index(full, "schedule = ") > strings.Index(full, "definition = ") {
		t.Fatalf("schedule must come before definition without the key:\n%s", full)
	}
}

// The golden acceptance test of a resource that uses the key.
func TestGoldenAcceptanceOnlyWithChoices(t *testing.T) {
	got, err := renderAcceptance(gatedData(t, gatedFile))
	if err != nil {
		t.Fatal(err)
	}
	golden := filepath.Join("testdata", "golden", "gatedthing-acceptance", "acceptance_test.go")
	if *updateGolden {
		if err := os.MkdirAll(filepath.Dir(golden), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(golden, got, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	if string(want) != string(got) {
		t.Fatal("golden acceptance test differs; run go test ./internal/generator -run TestGoldenAcceptanceOnlyWithChoices -update")
	}
}

// An entry that names no attribute, or no oneOf arm, or an empty list, fails generation.
func TestOnlyWithChoicesRefusesWrongEntries(t *testing.T) {
	for name, test := range map[string]struct{ text, want string }{
		"path":  {"onlyWithChoices:\n  nope: [beta]\n", "onlyWithChoices.nope: the schema has no attribute at this path"},
		"arm":   {"onlyWithChoices:\n  schedule: [delta]\n", `onlyWithChoices.schedule: the schema has no oneOf arm "delta"`},
		"empty": {"onlyWithChoices:\n  schedule: []\n", "onlyWithChoices.schedule is empty"},
		"twice": {"onlyWithChoices:\n  schedule: [beta, beta]\n", "onlyWithChoices.schedule names"},
	} {
		t.Run(name, func(t *testing.T) {
			file, err := acceptance.Parse([]byte("resource: R\n" + test.text))
			if err == nil {
				_, err = buildAcceptance(gatedResource(), "example.com/provider", file, nil)
			}
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("err = %v, want %q", err, test.want)
			}
		})
	}
}
