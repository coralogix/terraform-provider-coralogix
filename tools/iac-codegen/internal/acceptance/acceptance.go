// Package acceptance reads the acceptance file of a generated resource. The generator writes an
// acceptance test from the schema of the resource. The file states what the schema cannot:
// the environment variables that the test needs, the resources that the test config depends on,
// and the values of the fields that must be real.
package acceptance

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"sort"
	"strings"

	"go.yaml.in/yaml/v4"
)

// FileName is the name of the acceptance file. It sits in the output directory of the resource.
const FileName = "acceptance.yaml"

// File is the acceptance file.
//
//	resource: GlobalRouter
//	env: [SLACK_INTEGRATION_ID]        # the test stops if one is missing
//	prerequisites: |                   # HCL that the config needs
//	  resource "coralogix_connector" "slack" { id = "@{run}-slack" ... }
//	values:                            # HCL for a field, instead of a made-up value
//	  rules[].targets[].connector_id: coralogix_connector.slack.id
//	upgradeFrom: "3.19.0"              # a released provider for the upgrade test
//	leftovers: internal/acctest.RemoveLeftoverGlobalRouters  # runs before each subtest creates
//	upgradeCases:                      # extra upgrade subtests (needs upgradeFrom)
//	  - name: write-only
//	    values:
//	      token_wo: '{ secret = "x" }'
//
// In prerequisites and values, @{run} is a unique id of the test run, and @{env.NAME} is the value
// of an environment variable from env.
type File struct {
	// Resource is the OpenAPI component. The file must match --resource.
	Resource string `yaml:"resource"`
	// Env are the environment variables that the test needs besides the API key.
	Env []string `yaml:"env"`
	// EnvOffline maps a variable of env to the value that the offline tests use for it, in place of
	// "offline". Set it when an attribute that reads the variable has a validator that "offline"
	// fails: a team ID inside a pattern that ends in digits takes a number.
	EnvOffline map[string]string `yaml:"envOffline"`
	// Prerequisites is HCL that goes before the resource in every config.
	Prerequisites string `yaml:"prerequisites"`
	// Values maps the path of a field to an HCL expression. A path names the attributes from the
	// resource down, and [] marks a list or set element: rules[].targets[].connector_id.
	// A path that starts with "**." names the end of a path: it serves every attribute whose path ends
	// with the rest, for a component that sits at many paths (**.time_frame.relative.duration). A line
	// of the exact path wins.
	Values map[string]string `yaml:"values"`
	// Distinct lists the paths of fields below the items of a list. The items of one list in a config
	// take another value of each field: an enum takes the next value of the contract, an integer the
	// next number from its minimum (or 1). Use it when the API rejects two items with the same value,
	// such as the order of the codes of a list. A path has the same form as in values, without **.
	Distinct []string `yaml:"distinct"`
	// DistinctValues maps the path of a distinct field that is a plain string (no enum) to the values
	// that its items take, in this order. They are plain text, not HCL: the generator quotes them. A
	// plain string path in distinct needs an entry. An enum or an integer path takes none, because
	// the schema gives its values. Use it when the API rejects two items with the same string, such
	// as ranges that overlap. The list needs at least as many values as a step puts items in a list.
	DistinctValues map[string][]string `yaml:"distinctValues"`
	// UpdatedValues maps the path of a field that values sets to the HCL expression of the updated
	// config, for a value that the generator cannot change on its own, such as the object of a
	// dynamic attribute. An immutable field keeps its value of the full config.
	UpdatedValues map[string]string `yaml:"updatedValues"`
	// UpgradeValues maps the path of a field that values sets to the HCL expression that every
	// config of the upgrade test uses instead, the updated one included. Use it for a value that must
	// differ between the upgrade test and the other tests, such as a value that is unique across
	// resources: CI runs them in parallel jobs.
	UpgradeValues map[string]string `yaml:"upgradeValues"`
	// OnUntested, when it is set, takes the attributes that no config of a released resource sets,
	// in place of the warning that the generator prints. The probe reads them. It is not part of
	// the file.
	OnUntested func(paths []string) `yaml:"-"`
	// Skip lists the fields that the test configs leave out, for example a deprecated field that
	// the API refuses next to its replacement. A path has the same form as in values.
	Skip []string `yaml:"skip"`
	// SkipTests maps exact live subtest names to reasons. The generator keeps each test body and
	// writes t.Skip at its start. A name that matches no generated subtest is an error.
	SkipTests map[string]string `yaml:"skipTests"`
	// DataSourceSkip lists the attribute paths that the data source test does not compare with the
	// resource, for a data source that shows more than the resource: the rules that Coralogix manages
	// are in the data source and not in the resource, so the counts differ. A path is a path of the
	// full config checks, such as rules.#.
	DataSourceSkip []string `yaml:"dataSourceSkip"`
	// Minimal lists the optional fields that the minimal config sets, because the API refuses
	// the resource without them. Each is set with all of its own attributes.
	Minimal []string `yaml:"minimal"`
	// UpgradeMinimal lists the optional fields that the released provider needs to create the
	// resource, on top of minimal. The minimal upgrade test sets them.
	UpgradeMinimal []string `yaml:"upgradeMinimal"`
	// UpgradeFrom is a released provider version. The upgrade test creates the resource with it
	// and plans with this build. Empty: no upgrade test.
	UpgradeFrom string `yaml:"upgradeFrom"`
	// UpgradeCases are extra upgrade subtests. Each is the full upgrade config plus values,
	// created with UpgradeFrom and planned with this build. Use one for extraAttributes that
	// need a real map key: the dummy key of a made-up map is not an API field.
	UpgradeCases []UpgradeCase `yaml:"upgradeCases"`
	// Leftovers names a function that each subtest calls before it creates the resource, to remove
	// what a cancelled run left behind and what would make the create fail, such as a resource that
	// holds a value that must be unique. The form is <package directory in the provider
	// module>.<Func>, and the package name is the last element of the directory. The signature is
	// func(t *testing.T, configs ...string): configs are the rendered configs that the subtest applies.
	Leftovers string `yaml:"leftovers"`
	// SkipValues lists enum values that the values-and-choices subtest never sets, because the
	// tenant refuses them (a value behind a feature flag). The key is the enum component of the
	// contract, as in the enums section of behavior-overrides.yaml. A value that the enum does not
	// have is an error, so the list cannot go stale.
	SkipValues map[string]SkipValues `yaml:"skipValues"`
	// StepCopies is the most copies of the resource that one step of the values-and-choices subtest
	// holds. Setting it also gives each step a subtest of its own, values-and-choices-N, that applies
	// the full config and then the step, so that CI can run the steps in jobs of their own. Use it
	// for a resource whose steps take too long together, such as a dashboard: its time grows with
	// the number of copies, because the API is slow to make one.
	StepCopies int `yaml:"stepCopies"`
	// MaxElements maps the path of a list or set of objects, as in values, to the most elements that
	// the values-and-choices subtest puts in it. Use it for a list that the API limits without
	// saying so in the contract (exactly one rule), or whose elements must differ in a value that the
	// subtest cannot vary (each rule has its own priority). The subtest then covers the values of the
	// elements in more copies of the resource. It also caps the list of enum values that the
	// all-values step sends for a list or set of plain enum values. 1 turns that step off for the
	// list.
	MaxElements map[string]int `yaml:"maxElements"`
	// SkipChoices lists the arms of a oneOf that the values-and-choices subtest never sets. The key
	// is the component of the object that holds the arms, and each choice is the API name of an arm.
	SkipChoices map[string]SkipChoices `yaml:"skipChoices"`
	// FirstChoices names the arm of a oneOf group that every config takes, except a step of the
	// values-and-choices subtest that picks another arm. The key is the component of the object that
	// holds the arms, as in skipChoices, and the value is the API name of the arm. Without an entry,
	// a config takes the first arm that the file does not skip. Use it to keep the main arm of a
	// resource while the sweep still reaches an arm that comes before it: the webhook keeps
	// genericWebhook (custom) and the sweep creates an awsEventBridge webhook too.
	FirstChoices map[string]string `yaml:"firstChoices"`
	// OnlyWithChoices maps the path of a field, as in skip and values, to the names of the oneOf arms
	// (Terraform attribute names, anywhere in the resource) that allow it. A config sets the field only
	// when the same copy of the resource takes one of the arms. Otherwise the copy leaves the field out,
	// and its checks. Use it for a field that the API refuses next to some arms, when the field and
	// the arms are not siblings, so that conflictsWith cannot name them. A list of the arms that allow
	// the field, not of the arms that refuse it: a new arm never gets the field, so nothing needs an edit.
	OnlyWithChoices map[string][]string `yaml:"onlyWithChoices"`
}

// SkipValues is the skipValues entry of one enum.
type SkipValues struct {
	// Values are the API values of the enum, such as SPAN_RELATION_TYPE_CHILD.
	Values []string `yaml:"values"`
	// Reason says why the tenant refuses them. It is required.
	Reason string `yaml:"reason"`
}

// SkipChoices is the skipChoices entry of one component.
type SkipChoices struct {
	// Choices are the API names of the arms, such as geomap.
	Choices []string `yaml:"choices"`
	// Reason says why the test cannot set them. It is required.
	Reason string `yaml:"reason"`
}

// LeftoversPackage and LeftoversFunc split Leftovers into the package directory and the function.
func (f *File) LeftoversPackage() string {
	dir, _, _ := strings.Cut(f.Leftovers, ".")
	return dir
}

// LeftoversFunc is the function of Leftovers.
func (f *File) LeftoversFunc() string {
	_, name, _ := strings.Cut(f.Leftovers, ".")
	return name
}

// UpgradeCase is one extra upgrade subtest in the acceptance file.
type UpgradeCase struct {
	// Name is the subtest suffix: upgrade-<name>.
	Name string `yaml:"name"`
	// Values maps field paths to HCL, merged over File.Values for this case only.
	Values map[string]string `yaml:"values"`
}

var (
	envName     = regexp.MustCompile(`^[A-Z][A-Z0-9_]*$`)
	fieldPath   = regexp.MustCompile(`^[a-z][a-z0-9_]*(\[\])?(\.[a-z][a-z0-9_]*(\[\])?)*$`)
	version     = regexp.MustCompile(`^\d+\.\d+\.\d+$`)
	placeholder = regexp.MustCompile(`@\{[^}]*\}`)
	caseName    = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)
	leftovers   = regexp.MustCompile(`^[a-z][a-z0-9_]*(/[a-z][a-z0-9_]*)*\.[A-Z][A-Za-z0-9]*$`)
)

// Parse reads the file. An unknown key or a wrong value is an error.
func Parse(data []byte) (*File, error) {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	var f File
	if err := dec.Decode(&f); err != nil {
		if errors.Is(err, io.EOF) {
			return nil, fmt.Errorf("%s is empty", FileName)
		}
		return nil, fmt.Errorf("%s: %w", FileName, err)
	}
	if err := f.check(); err != nil {
		return nil, fmt.Errorf("%s: %w", FileName, err)
	}
	return &f, nil
}

func (f *File) check() error {
	if f.Resource == "" {
		return errors.New("resource is required")
	}
	steps := []func() error{f.checkEnv, f.checkValues, f.checkDistinct, f.checkDistinctValues, f.checkUpdatedValues, f.checkUpgradeValues, f.checkPaths, f.checkVersionAndText, f.checkUpgradeCases, f.checkSkipLists}
	for _, step := range steps {
		if err := step(); err != nil {
			return err
		}
	}
	return nil
}

func (f *File) checkEnv() error {
	seen := map[string]bool{}
	for _, name := range f.Env {
		if !envName.MatchString(name) {
			return fmt.Errorf("env %q is not an environment variable name", name)
		}
		if seen[name] {
			return fmt.Errorf("env %q is listed twice", name)
		}
		seen[name] = true
	}
	for _, name := range sortedKeys(f.EnvOffline) {
		if !seen[name] {
			return fmt.Errorf("envOffline.%s: the variable is not in env", name)
		}
		if f.EnvOffline[name] == "" || placeholder.MatchString(f.EnvOffline[name]) {
			return fmt.Errorf("envOffline.%s: give a plain value, without a placeholder", name)
		}
	}
	return f.checkPlaceholders("prerequisites", f.Prerequisites)
}

func (f *File) checkValues() error {
	for _, path := range f.valuePaths() {
		if !fieldPath.MatchString(strings.TrimPrefix(path, "**.")) {
			return fmt.Errorf("values: %q is not a field path such as rules[].targets[].connector_id, or **. and the end of one", path)
		}
		if strings.TrimSpace(f.Values[path]) == "" {
			return fmt.Errorf("values.%s is empty", path)
		}
		if err := f.checkPlaceholders("values."+path, f.Values[path]); err != nil {
			return err
		}
	}
	return nil
}

// WildcardMatches says that the values line (a path, or ** and the end of one) names the path.
func WildcardMatches(line, path string) bool {
	if rest, wild := strings.CutPrefix(line, "**."); wild {
		return path == rest || strings.HasSuffix(path, "."+rest)
	}
	return line == path
}

// checkDistinct checks the form of each distinct path, and that no other line of the file sets it:
// a fixed value reaches every item, so the key could not give the items different values.
func (f *File) checkDistinct() error {
	for i, path := range f.Distinct {
		where := fmt.Sprintf("distinct[%d] %q", i, path)
		if !fieldPath.MatchString(path) {
			return fmt.Errorf("%s is not a field path such as rules[].order. Fix: write the path of one field, as in values", where)
		}
		if slices.Contains(f.Distinct[:i], path) {
			return fmt.Errorf("%s is listed twice. Fix: remove one line", where)
		}
		for _, line := range f.valuePaths() {
			if WildcardMatches(line, path) {
				return fmt.Errorf("%s: values.%s also sets it, and a fixed value gives every item the same value. Fix: remove one of the two lines", where, line)
			}
		}
		for _, c := range f.UpgradeCases {
			if _, ok := c.Values[path]; ok {
				return fmt.Errorf("%s: upgradeCases.%s.values also sets it. Fix: remove one of the two lines", where, c.Name)
			}
		}
	}
	return nil
}

// checkDistinctValues checks the distinctValues entries: each path is in distinct, and each list holds
// plain values that differ from each other.
func (f *File) checkDistinctValues() error {
	for _, path := range sortedKeys(f.DistinctValues) {
		where := fmt.Sprintf("distinctValues.%s", path)
		if !slices.Contains(f.Distinct, path) {
			return fmt.Errorf("%s: the path is not in distinct. Fix: add it to distinct, or remove the entry", where)
		}
		seen := map[string]bool{}
		for i, v := range f.DistinctValues[path] {
			switch {
			case strings.TrimSpace(v) == "":
				return fmt.Errorf("%s[%d] is empty. Fix: give a value, or remove the line", where, i)
			case strings.Contains(v, "`"):
				return fmt.Errorf("%s[%d] holds a backtick, which the config of the generated test cannot hold. Fix: use a value without a backtick", where, i)
			case seen[v]:
				return fmt.Errorf("%s: the value %q is listed twice. Fix: remove one line, because the items of a list must take different values", where, v)
			}
			seen[v] = true
		}
	}
	return nil
}

func (f *File) checkUpdatedValues() error {
	paths := make([]string, 0, len(f.UpdatedValues))
	for path := range f.UpdatedValues {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	for _, path := range paths {
		if _, ok := f.Values[path]; !ok {
			return fmt.Errorf("updatedValues: %q is not in values: it changes a value that values sets", path)
		}
		if strings.TrimSpace(f.UpdatedValues[path]) == "" {
			return fmt.Errorf("updatedValues.%s is empty", path)
		}
		if err := f.checkPlaceholders("updatedValues."+path, f.UpdatedValues[path]); err != nil {
			return err
		}
	}
	return nil
}

func (f *File) checkUpgradeValues() error {
	if len(f.UpgradeValues) != 0 && f.UpgradeFrom == "" {
		return errors.New("upgradeValues needs upgradeFrom: without it there is no upgrade test")
	}
	paths := make([]string, 0, len(f.UpgradeValues))
	for path := range f.UpgradeValues {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	for _, path := range paths {
		if _, ok := f.Values[path]; !ok {
			return fmt.Errorf("upgradeValues: %q is not in values: it replaces a value that values sets", path)
		}
		if strings.TrimSpace(f.UpgradeValues[path]) == "" {
			return fmt.Errorf("upgradeValues.%s is empty", path)
		}
		if err := f.checkPlaceholders("upgradeValues."+path, f.UpgradeValues[path]); err != nil {
			return err
		}
	}
	return nil
}

func (f *File) checkPaths() error {
	for name, paths := range map[string][]string{"skip": f.Skip, "minimal": f.Minimal, "upgradeMinimal": f.UpgradeMinimal} {
		for _, path := range paths {
			if !fieldPath.MatchString(path) {
				return fmt.Errorf("%s: %q is not a field path such as rules[].targets[].preset_id", name, path)
			}
		}
	}
	return nil
}

func (f *File) checkVersionAndText() error {
	if f.UpgradeFrom != "" && !version.MatchString(f.UpgradeFrom) {
		return fmt.Errorf("upgradeFrom is %q, want a release such as 3.19.0", f.UpgradeFrom)
	}
	if f.UpgradeFrom == "" && len(f.UpgradeMinimal) != 0 {
		return errors.New("upgradeMinimal needs upgradeFrom: without it there is no upgrade test")
	}
	if f.Leftovers != "" && !leftovers.MatchString(f.Leftovers) {
		return fmt.Errorf("leftovers is %q, want <package directory>.<Func>, such as internal/acctest.RemoveLeftovers", f.Leftovers)
	}
	texts := append([]string{f.Prerequisites}, f.valueTexts()...)
	for _, text := range f.UpdatedValues {
		texts = append(texts, text)
	}
	for _, text := range f.UpgradeValues {
		texts = append(texts, text)
	}
	for _, c := range f.UpgradeCases {
		for _, path := range c.ValuePaths() {
			texts = append(texts, c.Values[path])
		}
	}
	for _, text := range texts {
		if strings.Contains(text, "`") {
			return errors.New("a backtick is not allowed in HCL: the generated test writes it in a Go raw string")
		}
	}
	return nil
}

func (f *File) checkUpgradeCases() error {
	if len(f.UpgradeCases) == 0 {
		return nil
	}
	if f.UpgradeFrom == "" {
		return errors.New("upgradeCases needs upgradeFrom: without it there is no upgrade test")
	}
	seen := map[string]bool{}
	for i, c := range f.UpgradeCases {
		if !caseName.MatchString(c.Name) {
			return fmt.Errorf("upgradeCases[%d].name is %q, want a name such as write-only", i, c.Name)
		}
		if seen[c.Name] {
			return fmt.Errorf("upgradeCases: %q is listed twice", c.Name)
		}
		seen[c.Name] = true
		if len(c.Values) == 0 {
			return fmt.Errorf("upgradeCases.%s.values is empty", c.Name)
		}
		for _, path := range c.ValuePaths() {
			if !fieldPath.MatchString(path) {
				return fmt.Errorf("upgradeCases.%s.values: %q is not a field path such as connector_config.field_values_wo", c.Name, path)
			}
			if strings.TrimSpace(c.Values[path]) == "" {
				return fmt.Errorf("upgradeCases.%s.values.%s is empty", c.Name, path)
			}
			if _, ok := f.UpgradeValues[path]; ok {
				return fmt.Errorf("upgradeCases.%s.values: %q is also in upgradeValues, which sets it in every upgrade config", c.Name, path)
			}
			if err := f.checkPlaceholders("upgradeCases."+c.Name+".values."+path, c.Values[path]); err != nil {
				return err
			}
		}
	}
	return nil
}

// checkSkipLists checks the skipValues and skipChoices entries: each names something, has no
// duplicate, and states a reason.
func (f *File) checkSkipLists() error {
	for _, name := range sortedKeys(f.SkipTests) {
		if strings.TrimSpace(f.SkipTests[name]) == "" {
			return fmt.Errorf("skipTests.%s: reason is required", name)
		}
	}
	for _, name := range sortedKeys(f.SkipValues) {
		e := f.SkipValues[name]
		if err := checkSkip("skipValues."+name, "values", e.Values, e.Reason); err != nil {
			return err
		}
	}
	if f.StepCopies < 0 {
		return fmt.Errorf("stepCopies: at least 1, got %d", f.StepCopies)
	}
	for _, path := range sortedKeys(f.MaxElements) {
		if f.MaxElements[path] < 1 {
			return fmt.Errorf("maxElements.%s: the most elements is at least 1", path)
		}
	}
	for _, name := range sortedKeys(f.SkipChoices) {
		e := f.SkipChoices[name]
		if err := checkSkip("skipChoices."+name, "choices", e.Choices, e.Reason); err != nil {
			return err
		}
	}
	for _, name := range sortedKeys(f.FirstChoices) {
		if strings.TrimSpace(f.FirstChoices[name]) == "" {
			return fmt.Errorf("firstChoices.%s is empty: name the API name of an arm", name)
		}
	}
	return f.checkOnlyWithChoices()
}

// checkOnlyWithChoices checks the onlyWithChoices entries: a field path, and a list of arm names
// with no empty name and no duplicate.
func (f *File) checkOnlyWithChoices() error {
	for _, path := range sortedKeys(f.OnlyWithChoices) {
		if !fieldPath.MatchString(path) {
			return fmt.Errorf("onlyWithChoices: %q is not a field path", path)
		}
		arms := f.OnlyWithChoices[path]
		if len(arms) == 0 {
			return fmt.Errorf("onlyWithChoices.%s is empty: list the oneOf arms that allow the field", path)
		}
		for i, name := range arms {
			if strings.TrimSpace(name) == "" || slices.Contains(arms[:i], name) {
				return fmt.Errorf("onlyWithChoices.%s names %q twice or empty", path, name)
			}
		}
	}
	return nil
}

func checkSkip(where, key string, names []string, reason string) error {
	if len(names) == 0 {
		return fmt.Errorf("%s.%s is empty", where, key)
	}
	if strings.TrimSpace(reason) == "" {
		return fmt.Errorf("%s.reason is required: say why the test skips it", where)
	}
	for i, name := range names {
		if strings.TrimSpace(name) == "" || slices.Contains(names[:i], name) {
			return fmt.Errorf("%s.%s names %q twice or empty", where, key, name)
		}
	}
	return nil
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// CheckPlaceholders accepts only @{run} and @{env.NAME} with NAME in env. The generator calls it on
// the configs that it makes, because an example of the contract or of a knob can hold a placeholder.
func (f *File) CheckPlaceholders(where, text string) error {
	return f.checkPlaceholders(where, text)
}

// checkPlaceholders accepts only @{run} and @{env.NAME} with NAME in env.
func (f *File) checkPlaceholders(where, text string) error {
	for _, p := range placeholder.FindAllString(text, -1) {
		name := p[2 : len(p)-1]
		if name == "run" {
			continue
		}
		if env, ok := strings.CutPrefix(name, "env."); ok && slices.Contains(f.Env, env) {
			continue
		}
		return fmt.Errorf("%s: %s is not @{run} or @{env.NAME} with NAME in env", where, p)
	}
	return nil
}

// valuePaths returns the paths of values, sorted.
func (f *File) valuePaths() []string {
	paths := make([]string, 0, len(f.Values))
	for path := range f.Values {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	return paths
}

func (f *File) valueTexts() []string {
	texts := make([]string, 0, len(f.Values))
	for _, path := range f.valuePaths() {
		texts = append(texts, f.Values[path])
	}
	return texts
}

// ValuePaths returns the paths in values, sorted. The generator checks each against the schema.
func (f *File) ValuePaths() []string { return f.valuePaths() }

// ValuePaths returns the paths in the case values, sorted.
func (c UpgradeCase) ValuePaths() []string {
	paths := make([]string, 0, len(c.Values))
	for path := range c.Values {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	return paths
}
