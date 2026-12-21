package generator

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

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
	file, err := acceptance.Parse([]byte("resource: R\n" + gatedFile))
	if err != nil {
		t.Fatal(err)
	}
	s := &accSynth{file: file, idAttr: "id", known: map[string]bool{}, settable: map[string]bool{}, required: map[string]bool{}, used: map[string]bool{}, updated: map[string]bool{}, perPathArms: true, perPath: true, setPaths: map[string]bool{}, excused: map[string]bool{}}
	res := gatedResource()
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
	withSchedule := 0
	for _, config := range configs {
		for _, block := range copies("resource \"" + config) {
			sets := strings.Contains(block, "schedule = ")
			listed := strings.Contains(block, "beta = ") || strings.Contains(block, "gamma = ")
			if sets && !listed {
				t.Errorf("a copy sets the schedule without a listed arm:\n%s", block)
			}
			if sets {
				withSchedule++
			}
		}
	}
	if withSchedule == 0 {
		t.Fatal("no copy sets the schedule")
	}
	all := strings.Join(configs, "\n")
	for _, value := range []string{"hourly", "daily", "weekly"} {
		if !strings.Contains(all, `cadence = "`+value+`"`) {
			t.Errorf("no config sets cadence %s", value)
		}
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
