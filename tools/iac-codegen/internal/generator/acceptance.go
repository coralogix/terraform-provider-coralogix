package generator

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/coralogix/terraform-provider-coralogix/tools/iac-codegen/internal/acceptance"
	"github.com/coralogix/terraform-provider-coralogix/tools/iac-codegen/internal/version"
)

// accCheck is one attribute check of an acceptance step. Absent: the attribute must not be in state
// (a write-only value).
type accCheck struct {
	Path, Value string
	Absent      bool
	// Elem makes the check one of a set element: the element of Path (".*" at its end) must hold every
	// attribute of Elem with its value. The position of a set element is not known, so the check
	// finds the element by its values.
	Elem map[string]string
	// Set makes the check one that the attribute has a value, which the test does not know: a value
	// that only the server sets.
	Set bool
	// Copy is the number of the copy of the resource that holds the attribute, from 2: a step of the
	// sweep can hold copies, named test_2, test_3. 0 and 1 are the resource itself.
	Copy int
}

// address is the Go expression of the address of the resource that the check reads.
func (c accCheck) address() string {
	if c.Copy < 2 {
		return "resourceAddress"
	}
	return "resourceAddress + " + strconv.Quote("_"+strconv.Itoa(c.Copy))
}

// Call is the Go call of the check.
func (c accCheck) Call() string {
	if c.Absent {
		return "resource.TestCheckNoResourceAttr(" + c.address() + ", " + strconv.Quote(c.Path) + ")"
	}
	if c.Set {
		return "resource.TestCheckResourceAttrSet(" + c.address() + ", " + strconv.Quote(c.Path) + ")"
	}
	if c.Elem == nil {
		return "resource.TestCheckResourceAttr(" + c.address() + ", " + strconv.Quote(c.Path) + ", " + c.Expr() + ")"
	}
	keys := slices.Sorted(maps.Keys(c.Elem))
	var b strings.Builder
	b.WriteString("resource.TestCheckTypeSetElemNestedAttrs(" + c.address() + ", " + strconv.Quote(c.Path) + ", map[string]string{")
	for _, k := range keys {
		b.WriteString("\n\t\t\t" + strconv.Quote(k) + ": " + accCheck{Value: c.Elem[k]}.Expr() + ",")
	}
	b.WriteString("\n\t\t})")
	return b.String()
}

// setElementCheck turns the checks of the one element of a set into one check of the element. An
// attribute below another set, an absent attribute, and the count of a list stay out: the key of an
// element of a set below the element is not known either.
func setElementCheck(tfPath string, checks []accCheck) []accCheck {
	elem := map[string]string{}
	for _, c := range checks {
		rest, ok := strings.CutPrefix(c.Path, tfPath+".")
		if !ok || c.Absent || c.Elem != nil || strings.Contains(rest, "*") {
			continue
		}
		elem[rest] = c.Value
	}
	if len(elem) == 0 {
		return nil
	}
	return []accCheck{{Path: tfPath, Elem: elem}}
}

// Expr is the Go expression of the expected value. A value with a placeholder is rendered at run time.
func (c accCheck) Expr() string {
	if strings.Contains(c.Value, "@{") {
		return "render(run, " + strconv.Quote(c.Value) + ")"
	}
	return strconv.Quote(c.Value)
}

// accStep is one config of the acceptance test and what the test checks after the apply.
type accStep struct {
	N      int        // the number of a step of the values-and-choices subtest, from 1
	Config string     // the resource block, HCL with @{run} and @{env.NAME}
	Checks []accCheck // attributes that must have the value
	Absent []string   // top-level attributes that must not be in the state
	// Kept are the checks of the step that removes attributes from the full config: an attribute
	// that keeps its state value still has the value of the full config.
	Kept []accCheck
}

// acceptanceData is the template data of the generated acceptance test.
type acceptanceData struct {
	Package, VersionHeader string
	ProviderImport         string // import path of the provider package
	Name                   string // resource name, for the names of the tests
	Address                string // address of the resource in the config
	TypeName               string // the Terraform type, such as coralogix_alert
	FailPathsImport        string // import path of the package that checks the failure paths
	// FailReportImport is the package that turns an error of a step into one line with a failure code.
	FailReportImport string
	// APIFields name the API field of each attribute, by its Terraform path without list positions:
	// "search.text" is "IacSearch.text". The failure line shows the field.
	APIFields []apiFieldPair
	// SensitiveFields are the API names of the fields that the schema marks sensitive or write-only. The
	// recorder redacts them in every request and response.
	SensitiveFields []string
	// FailSingleton and FailNoDelete tell the failure path test what the API has: one resource of the
	// kind (a singleton, or a list that one write replaces), and no delete.
	FailSingleton, FailNoDelete bool
	// FailReadFromList: the Get is the List of the resource, so a resource that is gone is an
	// answer without its item, not a 404.
	FailReadFromList       bool
	IDAttr                 string
	IDCustom               bool     // the id attribute is not "id": the import step names it
	ImportIgnore           []string // state paths that the import step does not compare: write-only items (writeOnlyImportIgnore)
	Env                    []string
	EnvOffline             map[string]string // the offline value of a variable of Env, in place of "offline"
	SkipTests              map[string]string
	Prerequisites          string
	Full, Updated, Minimal *accStep
	// Defaults is the minimal config plus each optional object that holds a nested server default, so
	// its step checks the defaults while the minimal step still leaves the objects out. nil when it is
	// the minimal config.
	Defaults *accStep
	// Variants are the configs after the full config in the values-and-choices subtest: each sets
	// the enum values and the oneOf arms that no earlier config set. Empty: no subtest.
	Variants []*accStep
	// SplitSteps: each variant is a subtest of its own, values-and-choices-N.
	SplitSteps bool
	// PlanCheckStoresNothing: the Update call takes validate_only, and the step from the full config
	// to the updated config updates the resource in place. The plan-check-stores-nothing subtest
	// then plans the updated config, which sends the validate-only Update, and checks that the API
	// still holds the full config.
	PlanCheckStoresNothing bool
	// EndWithFull: the last subtest applies the full config once more at its end: values-and-choices,
	// or minimal-lifecycle when there are no variants. The resource always exists, so it keeps the
	// last applied state after the test.
	EndWithFull bool
	// UpgradeMinimal is the minimal config plus the fields that the released provider needs.
	UpgradeMinimal *accStep
	// UpgradeFull is the full config without the attributes that the released provider does not
	// have. nil when it is the full config.
	UpgradeFull *accStep
	// UpgradeNextFull and UpgradeUpdated are the full and the updated config with the upgradeValues
	// of the acceptance file, the next configs of the upgrade subtests. nil when they are the full
	// and the updated config. Their checks are those of the full and the updated config: a value from
	// the acceptance file has no value check.
	UpgradeNextFull, UpgradeUpdated *accStep
	UpgradeFrom                     string
	// UpgradeAttributes is the upgrade attributes file to write. nil without an upgrade test.
	UpgradeAttributes *acceptance.UpgradeAttributes
	// UpgradeFullAction and UpgradeMinimalAction are the plan checks of the step after the upgrade,
	// to the updated config and to the full config. Go expressions of type []plancheck.PlanCheck.
	UpgradeFullAction, UpgradeMinimalAction string
	// UpgradeCases are extra upgrade subtests from the acceptance file.
	UpgradeCases []upgradeCaseData
	// DataSource is the data source step of full-lifecycle. nil when the package has no data source.
	DataSource *accDataSource
	// LeftoversImport and LeftoversCall are the import path and the Go name of the leftovers
	// function of the acceptance file, or "".
	LeftoversImport, LeftoversCall string
}

// PreCheck is the body of the PreCheck function of a subtest that applies the named config
// constants. With a leftovers function, it removes the leftovers of those configs after the checks.
func (d *acceptanceData) PreCheck(configs ...string) string {
	if d.LeftoversCall == "" {
		return "preCheck(t)"
	}
	args := []string{"t"}
	for _, name := range configs {
		args = append(args, "config(run, "+name+")")
	}
	return "preCheck(t); " + d.LeftoversCall + "(" + strings.Join(args, ", ") + ")"
}

// UpgradeNextFullName is the Go constant of the full config that upgrade-minimal applies with this
// build: upgradeFullConfig when the release has every attribute, so that the config is written once.
func (d *acceptanceData) UpgradeNextFullName() string {
	switch {
	case d.UpgradeNextFull == nil:
		return "fullConfig"
	case d.UpgradeFull != nil && d.UpgradeFull.Config == d.UpgradeNextFull.Config:
		return "upgradeFullConfig"
	}
	return "upgradeNextFullConfig"
}

// accDataSource is the step that reads the data source of the resource that the full config created.
type accDataSource struct {
	Address string // address of the data source in the config
	// ByNameAddress is the address of the data source that reads the resource by its name, or "".
	ByNameAddress string
	Config        string // the data blocks
	// Pairs are the attribute paths that the data source and the resource must have with the same
	// value: the id, and every value that the full config checks.
	Pairs []string
}

// upgradeCaseData is one extra upgrade subtest.
type upgradeCaseData struct {
	Name, Ident string
	Config      string
	Checks      []accCheck
}

type accMode int

const (
	accFull accMode = iota
	accUpdated
	accMinimal
)

// accSynth makes the configs from the schema of the resource. A value comes from the acceptance
// file, or the synthesizer makes a plain one from the kind of the attribute.
type accSynth struct {
	file *acceptance.File
	// firstArms are the arms that firstChoices names, by component and oneOf group (firstArmKey). A
	// component can hold more than one group: an entry constrains only the group of its arm.
	firstArms map[string]string
	// defaultChecks makes attrs check the nested defaults that the config leaves out (nestedDefaultChecks).
	defaultChecks bool
	// withDefaults makes a minimal walk set each optional object that holds a nested server default
	// (holdsServerDefault): the walk of the defaults config.
	withDefaults bool
	// skipped are the fields that the behavior-overrides file skips, as <component>.<field>.
	skipped []string
	// pins are the values that a requires knob states, by attribute path; restricted are the objects
	// whose members a pin names (iac_pins.go).
	pins       map[string]pin
	restricted map[string]bool
	// minimal are the optional fields that the minimal config sets.
	minimal []string
	idAttr  string
	known   map[string]bool // every attribute path that the walk saw
	// settable are the attribute paths that the user can set: Required or Optional.
	settable map[string]bool
	// required are the attribute paths that the walk saw as Required.
	required map[string]bool
	// released are the attributes that the released provider of the upgrade test has. When it is
	// not nil, the walk leaves out every other attribute, and sets every one in releasedRequired.
	released map[string]bool
	// releasedRequired are the attributes that the released provider requires.
	releasedRequired map[string]bool
	used             map[string]bool // every value path that a config used
	updated          map[string]bool // every value path that the updated config replaced with an updatedValues line
	// immutables records the HCL of each immutable value that a walk sets, by its state path. nil
	// records nothing.
	immutables map[string]string
	// cov records the enum values and the oneOf arms that the configs of the values-and-choices
	// subtest have set. nil: the walk records nothing.
	cov map[string]bool
	// sweeping: the walk sets what cov does not have yet (acceptance_sweep.go).
	sweeping bool
	// allValues: the walk is in the all-values steps, which follow the sweep. It sets each list of
	// enum values with all its values (acceptance_allvalues.go).
	allValues bool
	// perPath: cov records each enum value at each path of the schema, not once per enum. A new
	// resource sets it. An existing resource keeps the enum coverage of its committed tests.
	perPath bool
	// perPathArms: cov records each oneOf arm at each path. Every resource sets it.
	perPathArms bool
	// setPaths are the attribute paths that some config sets, and excused the paths that no config
	// has to set. They back checkAllSet. trial counts the open trial builds, which set nothing.
	setPaths, excused map[string]bool
	trial             int
	// element is the number of the element of a list or set that a sweep step makes, from 0. A
	// made-up string of an element after the first has the number at its end, so that the elements
	// differ where the API wants them to.
	element int
	// extra is the number of elements after the first that the step has added to its lists.
	extra int
	// noExamples: the updated config makes up its values, and uses no example. It is set when the
	// updated config with the examples would equal the full config.
	noExamples bool
	// armBuilds records, for each oneOf arm that the sweep considered, the error of the trial that
	// made a value for it, or nil.
	armBuilds map[string]error
	// usedFixedArm: the copy of a sweep step that is being made sets an arm with the arm_fixed knob.
	usedFixedArm bool
	// prevFixed are the copies of the last sweep step that set such an arm, by copy index. stepNo is
	// the number of the sweep step being made, from 1.
	prevFixed map[int]bool
	stepNo    int
	// folds are the sides that the configs set in objects with a carrySiblings fold, by the path of
	// the object (acceptance_fold.go).
	folds map[string]*foldChoice
	// distinct holds the distinct paths of the file. distinctScopes are the open scopes of the lists
	// that the walk is in, by list path, and distinctSeen the paths that a config has set
	// (acceptance_distinct.go).
	distinct       *distinctPlan
	distinctScopes map[string]*distinctScope
	distinctSeen   map[string]bool
	// gated are the attributes that onlyWithChoices names, by path. armsTaken are the oneOf arms that
	// the copy of the resource being made sets, by attribute name (acceptance_gated.go).
	gated     map[string]*tfAttr
	armsTaken map[string]bool
	// gatedConflict names the gated attributes that a conflictsWith knob ties to a sibling.
	gatedConflict map[string]bool
}

var quoted = regexp.MustCompile(`"([^"]*)"`)

// buildAcceptance makes the data of the acceptance test of a resource.
// prior is the upgrade attributes file of the last run, or nil.
func buildAcceptance(res *tfResource, providerModule string, file *acceptance.File, prior *acceptance.UpgradeAttributes) (*acceptanceData, error) {
	typeName := res.CRUD.TypeName
	s := &accSynth{file: file, skipped: res.Skipped, minimal: file.Minimal, idAttr: res.CRUD.IDAttr, known: map[string]bool{}, settable: map[string]bool{}, required: map[string]bool{}, used: map[string]bool{}, updated: map[string]bool{}, perPath: !res.CRUD.Existing, perPathArms: true, setPaths: map[string]bool{}, excused: map[string]bool{}}
	if err := s.readChoiceRules(res); err != nil {
		return nil, err
	}
	out := &acceptanceData{
		Package:          res.Package,
		VersionHeader:    version.Header,
		ProviderImport:   providerModule + "/internal/provider",
		Name:             camelize(typeName), // the Terraform type, which can differ from the SDK type
		Address:          "coralogix_" + typeName + ".test",
		TypeName:         "coralogix_" + typeName,
		FailSingleton:    res.CRUD.Singleton || res.CRUD.Overwrite,
		FailNoDelete:     res.CRUD.NoDelete,
		FailReadFromList: res.CRUD.Get.FromList,
		FailPathsImport:  providerModule + "/internal/acctest/failpaths",
		FailReportImport: providerModule + "/internal/acctest/failreport",
		APIFields:        apiFieldPairs(res.Attributes),
		SensitiveFields:  sensitiveFieldNames(res.Attributes, writeOnlyValueFields(res.WriteOnlyInto)...),
		IDAttr:           res.CRUD.IDAttr,
		IDCustom:         res.CRUD.IDAttr != "id",
		ImportIgnore:     writeOnlyImportIgnore(res.WriteOnlyInto, file.Values),
		Env:              file.Env,
		EnvOffline:       file.EnvOffline,
		SkipTests:        file.SkipTests,
		Prerequisites:    strings.TrimSpace(file.Prerequisites),
		UpgradeFrom:      file.UpgradeFrom,
	}
	if file.Leftovers != "" {
		dir := file.LeftoversPackage()
		out.LeftoversImport = providerModule + "/" + dir
		out.LeftoversCall = filepath.Base(dir) + "." + file.LeftoversFunc()
	}
	full, err := s.makeConfigs(res, out)
	if err != nil {
		return nil, err
	}
	if !res.CRUD.Existing {
		returned := returnedChecks(s.testableAttrs(res.Attributes, ""), res.CRUD.IDAttr)
		out.Full.Checks = append(out.Full.Checks, returned...)
		out.Updated.Checks = append(out.Updated.Checks, returned...)
	}
	if err := s.addSubtests(res, out, full, file.StepCopies); err != nil {
		return nil, err
	}
	out.EndWithFull = res.CRUD.AlwaysExists
	out.Minimal.Absent = s.absent(res.Attributes, out.Minimal.Config)
	defaults, kept := s.removedFromMinimal(res.Attributes, out.Full.Checks, out.Minimal.Config)
	out.Minimal.Checks = append(out.Minimal.Checks, defaults...)
	out.Minimal.Kept = kept
	if file.UpgradeFrom != "" {
		if err := s.upgradeSteps(out, res.Attributes, "coralogix_"+typeName, prior); err != nil {
			return nil, fmt.Errorf("acceptance test: %w", err)
		}
	}
	if err := s.checkFile(); err != nil {
		return nil, err
	}
	if err := s.checkDistinctUsed(); err != nil {
		return nil, err
	}
	if err := s.checkAllSet(res); err != nil {
		return nil, err
	}
	if err := checkDataSourceSkip(out, file); err != nil {
		return nil, err
	}
	if res.DataSource != nil {
		out.DataSource = dataSourceStep(res.CRUD, res.DataSource.Name, out.Full.Checks, append(slices.Clone(file.DataSourceSkip), writeOnlyDataSourceSkip(res.WriteOnlyInto, file.Values)...))
	}
	if err := out.checkSkipTests(); err != nil {
		return nil, err
	}
	if err := out.checkPlaceholders(file); err != nil {
		return nil, err
	}
	return out, nil
}

// checkPlaceholders rejects a placeholder in a config that the test cannot replace. A values line is
// checked when the file is read, but an `examples` knob is not: a knob example can read a variable
// (`"<secret>@@{env.TEST_TEAM_ID}"`), and the file must then list it in env.
func (d *acceptanceData) checkPlaceholders(file *acceptance.File) error {
	steps := map[string]*accStep{"full": d.Full, "updated": d.Updated, "minimal": d.Minimal, "defaults": d.Defaults}
	for _, v := range d.Variants {
		steps[fmt.Sprintf("values-and-choices step %d", v.N)] = v
	}
	for _, name := range slices.Sorted(maps.Keys(steps)) {
		if steps[name] == nil {
			continue
		}
		if err := file.CheckPlaceholders("acceptance test: the "+name+" config", steps[name].Config); err != nil {
			return fmt.Errorf("%w. An examples knob that reads a variable needs the variable in env of %s", err, acceptance.FileName)
		}
	}
	return nil
}

// checkDataSourceSkip requires that each dataSourceSkip path names a check of the full config.
func checkDataSourceSkip(out *acceptanceData, file *acceptance.File) error {
	for _, path := range file.DataSourceSkip {
		if !slices.ContainsFunc(out.Full.Checks, func(c accCheck) bool { return c.Path == path }) {
			return fmt.Errorf("acceptance test: dataSourceSkip %q matches no check of the full config", path)
		}
	}
	return nil
}

// makeConfigs makes the full, the updated, and the minimal config of the resource into out. It
// returns what the full config sets: the sweep of values-and-choices starts there.
func (s *accSynth) makeConfigs(res *tfResource, out *acceptanceData) (map[string]bool, error) {
	typeName := res.CRUD.TypeName
	var full map[string]bool
	for _, step := range []struct {
		mode accMode
		into **accStep
	}{{accFull, &out.Full}, {accUpdated, &out.Updated}, {accMinimal, &out.Minimal}} {
		if step.mode == accFull {
			s.cov = map[string]bool{} // the full config sets the first value and the first arm
		}
		s.usedFixedArm = false
		// Only the minimal step checks nested defaults. An upgrade step does not: the released
		// provider may not have written them.
		s.defaultChecks = step.mode == accMinimal
		body, checks, err := s.attrs(res.Attributes, "", "", step.mode, true)
		s.defaultChecks = false
		if err != nil {
			return nil, fmt.Errorf("acceptance test: %w", err)
		}
		if step.mode == accFull {
			// The sweep applies its first step to the resource of the full config: an arm that an update
			// cannot leave must not be there.
			s.prevFixed = map[int]bool{0: s.usedFixedArm}
		}
		config := resourceBlock("coralogix_"+typeName, body)
		if step.mode == accUpdated && config == out.Full.Config && hasExample(res.Attributes) {
			// Every value that the updated config would change has an example, so the update would
			// change nothing. The updated config makes up its values, as it does without examples.
			s.noExamples = true
			if body, checks, err = s.attrs(res.Attributes, "", "", step.mode, true); err != nil {
				return nil, fmt.Errorf("acceptance test: %w", err)
			}
			config = resourceBlock("coralogix_"+typeName, body)
		}
		*step.into = &accStep{Config: config, Checks: checks}
		if step.mode == accFull {
			full = s.cov
			s.cov = nil // the other configs record nothing
		}
	}
	// The defaults step sets what the minimal config leaves out only to check the defaults below it, so it
	// records no set paths (trial).
	s.withDefaults, s.defaultChecks = true, true
	s.trial++
	body, checks, err := s.attrs(res.Attributes, "", "", accMinimal, true)
	s.trial--
	s.withDefaults, s.defaultChecks = false, false
	if err != nil {
		return nil, fmt.Errorf("acceptance test: %w", err)
	}
	if config := resourceBlock("coralogix_"+typeName, body); config != out.Minimal.Config {
		out.Defaults = &accStep{Config: config, Checks: checks}
	}
	return full, nil
}

// returnedChecks checks that each top-level scalar that only the server sets, and that the resource
// response always returns, has a value. The contract states "always" with the required list of the
// response, so an attribute that the list leaves out stays unchecked. The id is checked by the import.
func returnedChecks(attrs []*tfAttr, idAttr string) []accCheck {
	var out []accCheck
	for _, a := range attrs {
		if a.AlwaysReturned && a.Name != idAttr && slices.Contains([]string{"String", "Bool", "Int64", "Int32", "Float64", "Float32", "Number"}, a.Kind) {
			out = append(out, accCheck{Path: a.Name, Set: true})
		}
	}
	return out
}

// checkSkipTests rejects stale or mistyped names, including tests that this resource does not emit.
func (d *acceptanceData) checkSkipTests() error {
	names := map[string]bool{"full-lifecycle": true, "minimal-lifecycle": true}
	if d.PlanCheckStoresNothing {
		names["plan-check-stores-nothing"] = true
	}
	for _, v := range d.Variants {
		name := "values-and-choices"
		if d.SplitSteps {
			name = fmt.Sprintf("values-and-choices-%d", v.N)
		}
		names[name] = true
	}
	if d.UpgradeFrom != "" {
		names["upgrade-full"] = true
		if d.UpgradeMinimal != nil {
			names["upgrade-minimal"] = true
		}
		for _, c := range d.UpgradeCases {
			names["upgrade-"+c.Name] = true
		}
	}
	for _, name := range slices.Sorted(maps.Keys(d.SkipTests)) {
		if !names[name] {
			return fmt.Errorf("acceptance test: skipTests %q matches no generated live subtest", name)
		}
	}
	return nil
}

// dataSourceStep reads the data source by the id of the resource, or with no input for a singleton,
// which depends on the resource instead. With name lookup, a second data source reads the resource
// by its name.
func dataSourceStep(crud *crudData, name *dsNameLookup, checks []accCheck, skip []string) *accDataSource {
	resourceType := "coralogix_" + crud.TypeName
	body := fmt.Sprintf("%s = %s.test.%s", crud.IDAttr, resourceType, crud.IDAttr)
	if crud.Singleton {
		body = fmt.Sprintf("depends_on = [%s.test]", resourceType)
	}
	out := &accDataSource{
		Address: "data." + resourceType + ".test",
		Config:  fmt.Sprintf("data %q \"test\" {\n  %s\n}", resourceType, body),
		Pairs:   []string{crud.IDAttr},
	}
	if name != nil {
		out.ByNameAddress = "data." + resourceType + ".by_name"
		out.Config += fmt.Sprintf("\n\ndata %q \"by_name\" {\n  %s = %s.test.%s\n}", resourceType, name.Attr, resourceType, name.Attr)
	}
	for _, check := range checks {
		if !check.Absent && check.Elem == nil && !slices.Contains(out.Pairs, check.Path) && !slices.Contains(skip, check.Path) {
			out.Pairs = append(out.Pairs, check.Path)
		}
	}
	return out
}

// upgradeSteps makes the configs of the upgrade test. The released provider gets only the
// attributes that it has, so the first config of each upgrade subtest leaves out the newer ones.
// The next config is applied with this build, so it keeps them.
func (s *accSynth) upgradeSteps(out *acceptanceData, attrs []*tfAttr, resourceType string, prior *acceptance.UpgradeAttributes) error {
	schema := map[string]*tfAttr{}
	schemaAttrs(schema, "", attrs)
	if prior == nil || prior.From != s.file.UpgradeFrom {
		// The list is new, or upgradeFrom changed: the schema of now is the schema of the release.
		prior = &acceptance.UpgradeAttributes{From: s.file.UpgradeFrom, Attributes: map[string]acceptance.UpgradeAttribute{}}
		for path, a := range schema {
			prior.Attributes[path] = upgradeAttribute(a)
		}
	}
	out.UpgradeAttributes = prior
	released, releasedRequired := releasedAttrs(prior, schema)
	if err := lostRequired(prior, released); err != nil {
		return err
	}
	if err := newRequired(schema, released, prior.From); err != nil {
		return err
	}
	restore := s.useUpgradeValues()
	defer restore()
	nextFull, updated, err := s.upgradeNextSteps(out, attrs, resourceType)
	if err != nil {
		return err
	}
	defer func() { s.released, s.releasedRequired, s.minimal = nil, nil, s.file.Minimal }()
	s.released, s.releasedRequired = released, releasedRequired
	body, checks, err := s.attrs(attrs, "", "", accFull, true)
	if err != nil {
		return err
	}
	from := out.Full
	if config := resourceBlock(resourceType, body); config != out.Full.Config {
		out.UpgradeFull = &accStep{Config: config, Checks: checks}
		from = out.UpgradeFull
	}
	if out.UpgradeFullAction, err = s.nextAction(attrs, from, updated, accFull, accUpdated); err != nil {
		return err
	}
	s.minimal = append(slices.Clone(s.file.Minimal), s.file.UpgradeMinimal...)
	body, checks, err = s.attrs(attrs, "", "", accMinimal, true)
	if err != nil {
		return err
	}
	out.UpgradeMinimal = &accStep{Config: resourceBlock(resourceType, body), Checks: checks}
	out.UpgradeMinimalAction, err = s.nextAction(attrs, out.UpgradeMinimal, nextFull, accMinimal, accFull)
	if err != nil {
		return err
	}
	return s.addUpgradeCases(out, attrs, resourceType)
}

// useUpgradeValues puts the upgradeValues of the acceptance file in place of values and
// updatedValues, for the configs of the upgrade test. The returned function puts them back.
func (s *accSynth) useUpgradeValues() func() {
	values, updated := s.file.Values, s.file.UpdatedValues
	if len(s.file.UpgradeValues) == 0 {
		return func() {}
	}
	s.file.Values = mergeValues(values, s.file.UpgradeValues)
	s.file.UpdatedValues = maps.Clone(updated)
	for path := range s.file.UpgradeValues {
		delete(s.file.UpdatedValues, path)
	}
	return func() { s.file.Values, s.file.UpdatedValues = values, updated }
}

// upgradeNextSteps makes the full and the updated config that this build applies after the upgrade.
// It sets UpgradeNextFull and UpgradeUpdated when they differ from the full and the updated config,
// and returns the steps to use. s.released must be nil: this build has every attribute.
func (s *accSynth) upgradeNextSteps(out *acceptanceData, attrs []*tfAttr, resourceType string) (nextFull, updated *accStep, err error) {
	nextFull, updated = out.Full, out.Updated
	for _, step := range []struct {
		mode accMode
		base *accStep
		into **accStep
		use  **accStep
	}{{accFull, out.Full, &out.UpgradeNextFull, &nextFull}, {accUpdated, out.Updated, &out.UpgradeUpdated, &updated}} {
		body, _, err := s.attrs(attrs, "", "", step.mode, true)
		if err != nil {
			return nil, nil, err
		}
		if config := resourceBlock(resourceType, body); config != step.base.Config {
			*step.into = &accStep{Config: config, Checks: step.base.Checks}
			*step.use = *step.into
		}
	}
	return nextFull, updated, nil
}

// addUpgradeCases makes the extra upgrade subtests. Each is the full upgrade config plus the case
// values. extraAttributes are included when the merged values name them, so a write-only map can
// use a real field name.
func (s *accSynth) addUpgradeCases(out *acceptanceData, attrs []*tfAttr, resourceType string) error {
	base := out.Full
	if out.UpgradeFull != nil {
		base = out.UpgradeFull
	}
	orig := s.file.Values
	defer func() { s.file.Values = orig }()
	for _, c := range s.file.UpgradeCases {
		for _, path := range c.ValuePaths() {
			if !s.known[path] {
				return fmt.Errorf("upgradeCases.%s.values: %q is not an attribute of the resource", c.Name, path)
			}
			if !s.settable[path] {
				return fmt.Errorf("upgradeCases.%s.values: %q is set by the server: a config cannot set it", c.Name, path)
			}
			if slices.Contains(s.file.Skip, path) {
				return fmt.Errorf("upgradeCases.%s.values: %q is also in skip: skip leaves it out of every config", c.Name, path)
			}
			if s.released != nil && !s.released[path] {
				return fmt.Errorf("upgradeCases.%s.values: %q is not in %s: the released provider %s would reject it; add it if that release has the attribute",
					c.Name, path, acceptance.UpgradeFileName, s.file.UpgradeFrom)
			}
		}
		s.file.Values = mergeValues(orig, c.Values)
		body, checks, err := s.attrs(attrs, "", "", accFull, true)
		if err != nil {
			return err
		}
		for _, path := range c.ValuePaths() {
			if !s.used[path] {
				return fmt.Errorf("upgradeCases.%s.values: %q is not set by the config: it names no attribute, or the attribute is skipped, computed, or in a oneOf arm that the test leaves out", c.Name, path)
			}
		}
		config := resourceBlock(resourceType, body)
		if config == base.Config {
			return fmt.Errorf("upgradeCases.%s does not change the upgrade config: give values that the full upgrade config does not already set", c.Name)
		}
		out.UpgradeCases = append(out.UpgradeCases, upgradeCaseData{
			Name: c.Name, Ident: upgradeCaseIdent(c.Name), Config: config, Checks: checks,
		})
	}
	return nil
}

func mergeValues(base, extra map[string]string) map[string]string {
	out := maps.Clone(base)
	if out == nil {
		out = map[string]string{}
	}
	maps.Copy(out, extra)
	return out
}

func upgradeCaseIdent(name string) string {
	parts := strings.Split(name, "-")
	for i, p := range parts {
		parts[i] = strings.ToUpper(p[:1]) + p[1:]
	}
	return strings.Join(parts, "")
}

// schemaAttrs adds every attribute path of the schema, nested ones and every oneOf arm included,
// with the path form of the acceptance file: rules[].targets[].connector_id.
func schemaAttrs(out map[string]*tfAttr, key string, attrs []*tfAttr) {
	for _, a := range attrs {
		path := joinPath(key, a.Name)
		out[path] = a
		child := path
		if a.Kind == "ListNested" || a.Kind == "SetNested" {
			child += "[]"
		}
		schemaAttrs(out, child, a.Attributes)
	}
}

// releasedAttrs returns the attributes that the release has: the paths that it has in the same
// type. A newer attribute, or one whose type changed, is left out of the first config. required are
// those that the release requires.
func releasedAttrs(prior *acceptance.UpgradeAttributes, schema map[string]*tfAttr) (released, required map[string]bool) {
	released, required = map[string]bool{}, map[string]bool{}
	for path, old := range prior.Attributes {
		if a, ok := schema[path]; ok && upgradeAttribute(a).Type == old.Type {
			released[path] = true
			required[path] = old.Required
		}
	}
	return released, required
}

// upgradeAttribute is the shape of an attribute in the upgrade attributes file.
func upgradeAttribute(a *tfAttr) acceptance.UpgradeAttribute {
	kind := a.Kind
	if a.ElementType != "" {
		kind += "(" + strings.TrimSuffix(strings.TrimPrefix(a.ElementType, "types."), "Type") + ")"
	}
	return acceptance.UpgradeAttribute{Type: kind, Required: a.Required}
}

// parentPath is the path of the object that holds the attribute, or "" at the top level.
func parentPath(path string) string {
	if i := strings.LastIndex(path, "."); i >= 0 {
		return strings.TrimSuffix(path[:i], "[]")
	}
	return ""
}

// lostRequired fails on an attribute that the released provider requires inside an object that
// the first config sets, when this build no longer has it in the same type: no config works with
// both providers.
func lostRequired(prior *acceptance.UpgradeAttributes, released map[string]bool) error {
	for _, path := range slices.Sorted(maps.Keys(prior.Attributes)) {
		parent := parentPath(path)
		if prior.Attributes[path].Required && !released[path] && (parent == "" || released[parent]) {
			return fmt.Errorf("%q is required by the released provider %s, but this build removed it or changed its type: "+
				"no config works with both; set upgradeFrom to a newer release", path, prior.From)
		}
	}
	return nil
}

// newRequired fails on a required attribute that the released provider does not have, inside an
// object that it has. The first config would leave it out, and this build would reject that config.
func newRequired(schema map[string]*tfAttr, released map[string]bool, from string) error {
	for _, path := range slices.Sorted(maps.Keys(schema)) {
		parent := parentPath(path)
		if schema[path].Required && !released[path] && (parent == "" || released[parent]) {
			return fmt.Errorf("%q is required but the released provider %s does not have it: no config works with both; "+
				"set upgradeFrom to a release that has it", path, from)
		}
	}
	return nil
}

// The plan checks of the step after an upgrade that nextAction returns, as Go expressions of type
// []plancheck.PlanCheck. accPlanUnknown checks no action.
const (
	accPlanNoop      = "[]plancheck.PlanCheck{plancheck.ExpectResourceAction(resourceAddress, plancheck.ResourceActionNoop)}"
	accPlanReplace   = "[]plancheck.PlanCheck{plancheck.ExpectResourceAction(resourceAddress, plancheck.ResourceActionReplace)}"
	accPlanNoReplace = "[]plancheck.PlanCheck{expectNoReplace{}}"
	accPlanUnknown   = "nil"
)

// addSubtests adds the steps of values-and-choices, which sweep from full, the paths that the full
// config sets. It then decides the plan-check-stores-nothing subtest. That decision renders the
// configs again, so it runs after the sweep and cannot change the sweep's values.
func (s *accSynth) addSubtests(res *tfResource, out *acceptanceData, full map[string]bool, stepCopies int) error {
	s.cov = full
	variants, err := s.valuesAndChoices(res)
	if err != nil {
		return err
	}
	out.Variants = variants
	out.SplitSteps = stepCopies > 0
	out.PlanCheckStoresNothing, err = s.planCheckStoresNothing(res, out)
	return err
}

// planCheckStoresNothing reports whether the acceptance test gets the plan-check-stores-nothing
// subtest. The subtest needs a plan from the full config to the updated config that sends the
// validate-only Update: the Update takes the flag, the configs differ, and no immutable value may
// change, because a plan that replaces the resource sends no Update check.
func (s *accSynth) planCheckStoresNothing(res *tfResource, out *acceptanceData) (bool, error) {
	if res.CRUD.UpdateValidateOnly == "" || out.Full.Config == out.Updated.Config {
		return false, nil
	}
	action, err := s.nextAction(res.Attributes, out.Full, out.Updated, accFull, accUpdated)
	return action == accPlanNoReplace, err
}

// nextAction is the plan check of a step from one config to the next. It is exact only where the
// action is sure: no-op for the same config, replace when an immutable value surely
// differs. Otherwise the step must not replace the resource; it may update it or not, because a
// default or an API value in state can equal what the next config sets. The value checks after the
// apply catch a missing update. When an immutable attribute may differ (a left-out
// Optional+Computed one without a known default), the step checks no action.
// s.minimal and s.released must be those of the first config. The next config has every attribute.
func (s *accSynth) nextAction(attrs []*tfAttr, from, to *accStep, fromMode, toMode accMode) (string, error) {
	if from.Config == to.Config {
		return accPlanNoop, nil
	}
	released := s.released
	defer func() { s.released = released }()
	maybe := false
	for _, a := range attrs {
		if !immutable(a) && !holdsImmutable(a) {
			continue
		}
		s.released = released
		before, beforeValues, err := s.immutableValues(a, fromMode)
		if err != nil {
			return "", err
		}
		s.released = nil
		after, afterValues, err := s.immutableValues(a, toMode)
		if err != nil {
			return "", err
		}
		change := attrChange(a, before, after)
		if !immutable(a) {
			change = nestedChange(beforeValues, afterValues)
		}
		switch change {
		case changeSure:
			return accPlanReplace, nil
		case changeMaybe:
			maybe = true // the state may already hold the next value, or not
		}
	}
	if maybe {
		return accPlanUnknown, nil
	}
	return accPlanNoReplace, nil
}

type attrChangeKind int

const (
	changeNone attrChangeKind = iota
	changeSure
	changeMaybe
)

// attrChange says whether one top-level attribute differs between two configs, from its config
// lines ("" when a config leaves it out). A left-out Computed attribute holds its known default, or
// what the API returned when no default is known.
func attrChange(a *tfAttr, before, after string) attrChangeKind {
	if before == after {
		return changeNone
	}
	if (before != "" && after != "") || !a.Computed {
		return changeSure
	}
	def, ok := defaultState(a)
	if !ok {
		return changeMaybe
	}
	if line := a.Name + " = " + hclLiteral(a, def); before == line || after == line {
		return changeNone
	}
	return changeSure
}

// hclLiteral is the HCL of a state value of a scalar attribute.
func hclLiteral(a *tfAttr, value string) string {
	if a.Kind == "String" {
		return strconv.Quote(value)
	}
	return value
}

// checkFile fails when the acceptance file names a field that the walk did not see, a minimal field
// that the user cannot set, or a value that no config used. A stale line cannot stay.
func (s *accSynth) checkFile() error {
	for name, paths := range map[string][]string{"skip": s.file.Skip, "minimal": s.file.Minimal, "upgradeMinimal": s.file.UpgradeMinimal} {
		for _, path := range paths {
			if !s.known[path] {
				return fmt.Errorf("%s: %q is not an attribute of the resource", name, path)
			}
			if name != "skip" && slices.Contains(s.file.Skip, path) {
				return fmt.Errorf("%s: %q is also in skip: skip leaves it out of every config", name, path)
			}
			if name != "skip" && !s.settable[path] {
				return fmt.Errorf("%s: %q is set by the server: a config cannot set it", name, path)
			}
			if name == "skip" && s.required[path] {
				return fmt.Errorf("skip: %q is required: a config cannot leave it out", path)
			}
		}
	}
	if err := s.checkMaxElements(); err != nil {
		return err
	}
	for _, path := range s.file.ValuePaths() {
		if !s.used[path] {
			return fmt.Errorf("values: %q is not set by the full config: it names no attribute, or the attribute is skipped, computed, or in a oneOf arm that the test leaves out", path)
		}
	}
	paths := make([]string, 0, len(s.file.UpdatedValues))
	for path := range s.file.UpdatedValues {
		paths = append(paths, path)
	}
	slices.Sort(paths)
	for _, path := range paths {
		if !s.updated[path] {
			return fmt.Errorf("updatedValues: %q is not set by the updated config: the attribute is immutable, skipped, or left out of it", path)
		}
	}
	return nil
}

// checkMaxElements fails when a maxElements entry names no attribute.
func (s *accSynth) checkMaxElements() error {
	for _, path := range sortedStringKeys(s.file.MaxElements) {
		if !s.known[path] {
			return fmt.Errorf("maxElements: %q is not an attribute of the resource", path)
		}
	}
	return nil
}

func resourceBlock(resourceType, body string) string {
	return namedResourceBlock(resourceType, "test", body)
}

// namedResourceBlock is resourceBlock with the name of the block, for a config that holds copies of
// the resource.
func namedResourceBlock(resourceType, name, body string) string {
	if body == "" {
		return fmt.Sprintf("resource %q %q {\n}", resourceType, name)
	}
	return fmt.Sprintf("resource %q %q {\n%s\n}", resourceType, name, indentLines(body))
}

func indentLines(text string) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		if line != "" {
			lines[i] = "  " + line
		}
	}
	return strings.Join(lines, "\n")
}

func joinPath(parent, name string) string {
	if parent == "" {
		return name
	}
	return parent + "." + name
}

// outOfConfig says that no config sets the path: the file skips it, or the released provider of an
// upgrade test does not have it.
func (s *accSynth) outOfConfig(key string) bool {
	return slices.Contains(s.file.Skip, key) || !s.inRelease(key)
}

// include says whether the config of the mode sets the attribute.
func (s *accSynth) include(a *tfAttr, key string, mode accMode, top bool) bool {
	if s.outOfConfig(key) {
		return false
	}
	if s.isPinned(key) && !a.Extra {
		return true // a knob states its value: the config sets it in every mode
	}
	if a.Extra {
		return s.includeExtra(a, key, mode)
	}
	switch {
	case !a.Required && !a.Optional, s.noTestableValue(a, key):
		return false // the server sets it, or no test can
	case s.released != nil && s.releasedRequired[key]:
		return true // the released provider requires it, even when this build does not
	case top && a.Name == s.idAttr && !a.Required:
		return false // the server makes the id; a changed id would replace the resource
	case a.Required, a.OneOfRequired:
		return true // a OneOfRequired group needs one arm; the walk takes the first that is included
	}
	return mode != accMinimal || slices.Contains(s.minimal, key) || s.minimalBelow(key) || requiredByAPI(a) || s.holdsServerDefault(a, key, mode)
}

// holdsServerDefault reports whether the config of the defaults step sets an optional object or list
// because a scalar below it declares a server default. The object then has only its required fields,
// and the step checks the default that a read writes (nestedDefaultChecks). A oneOf arm, a typed arm,
// a map, and the minimal config of an upgrade test stay as they are.
func (s *accSynth) holdsServerDefault(a *tfAttr, key string, mode accMode) bool {
	if !s.withDefaults || mode != accMinimal || s.released != nil || a.OneOfGroup != "" || a.TypedArm || !a.Optional {
		return false
	}
	return s.holdsDefaultBelow(a, key)
}

// holdsDefaultBelow reports whether a scalar below the object or list declares a server default
// (serverDefaultOf). It walks through required objects too: the config sets them with their parent.
func (s *accSynth) holdsDefaultBelow(a *tfAttr, key string) bool {
	child := key
	switch a.Kind {
	case "SingleNested":
	case "ListNested", "SetNested":
		child += "[]"
	default:
		return false
	}
	for _, c := range a.Attributes {
		childKey := joinPath(child, c.Name)
		if s.outOfConfig(childKey) || c.OneOfGroup != "" || c.TypedArm || s.noTestableValue(c, childKey) {
			continue
		}
		if _, ok := serverDefaultOf(c); ok || (c.Required || c.Optional) && s.holdsDefaultBelow(c, childKey) {
			return true
		}
	}
	return false
}

// requiredByAPI says that the contract knob required_by_api is set: the API refuses a create without the field, so the
// minimal config sets it too.
func requiredByAPI(a *tfAttr) bool { return a.IaC != nil && a.IaC.RequiredByAPI }

// includeExtra says whether the config of the mode sets an extra attribute. extraAttributes are not
// API fields; a made-up map key is not valid. An optional one is in the minimal config only when
// `minimal` lists it, like any optional attribute.
func (s *accSynth) includeExtra(a *tfAttr, key string, mode accMode) bool {
	_, _, ok := s.fileValue(key)
	return ok && (a.Required || mode != accMinimal || slices.Contains(s.minimal, key) || s.minimalBelow(key))
}

// inRelease reports whether the released provider of the upgrade test has the attribute. Without
// an upgrade config, every attribute is in.
func (s *accSynth) inRelease(key string) bool {
	return s.released == nil || s.released[key]
}

// minimalBelow reports whether the minimal config sets a field below the attribute. The attribute
// is then set too, with its required fields and the listed ones.
func (s *accSynth) minimalBelow(key string) bool {
	return slices.ContainsFunc(s.minimal, func(p string) bool {
		return strings.HasPrefix(p, key+".") || strings.HasPrefix(p, key+"[].")
	})
}

// attrs makes the "name = value" lines of the attributes of one object, and the checks.
func (s *accSynth) attrs(attrs []*tfAttr, tfPath, key string, mode accMode, top bool) (string, []accCheck, error) {
	attrs = s.restrictedByPins(attrs, key, mode)
	var lines []string
	var checks []accCheck
	requiredGroups := s.requiredArms(attrs, key, mode, top) // the oneOf groups that have a required arm
	armTaken := maps.Clone(requiredGroups)                  // the oneOf groups that already have an arm: takeArm adds to it
	picks := s.armPicks(attrs, key, mode, top)
	fold := s.chooseFold(attrs, key, mode)                        // the twin of a carrySiblings fold that this object sets
	var arm *typedArmSet                                          // the arm of a typedArms object that the type names
	selected := s.emittedAttrs(attrs, key, mode, top, nil, picks) // what the config sets, before conflicts and requires
	losers := s.conflictLosers(attrs, key, mode, top, s.beforeGated(attrs, key, selected))
	if losers == nil {
		losers = map[*tfAttr]bool{}
	}
	s.gatedLosers(attrs, key, mode, top, losers, picks) // a step of the sweep that sets a value that a requires knob does not allow
	forced := s.forcedByRequires(attrs, key, mode, top, losers, picks)
	if added := forcedConflicts(attrs, forced, losers); len(added) > 0 {
		for _, a := range added {
			s.excuse(joinPath(key, a.Name)) // a field that always loses to the field that another requires
		}
		forced = s.forcedByRequires(attrs, key, mode, top, losers, picks)
	}
	s.resolveByValue(attrs, key, mode, top, losers, picks, forced)
	emitted := map[string]bool{}
	s.startCopy(top)
	settled := false
	for _, a := range s.gatedLast(valueFirst(typedFirst(attrs)), key) {
		s.settleGated(&settled, a, attrs, key, mode, top, selected, losers)
		attrKey := joinPath(key, a.Name)
		s.noteAttr(a, attrKey, top)
		if err := s.untestableDefault(a, attrKey); err != nil {
			return "", nil, err
		}
		if !s.perPath && a.OneOfGroup != "" && !a.Required && requiredGroups[a.OneOfGroup] {
			// The released resource requires another arm of the group, so no config sets this one: the
			// API takes one arm. A new arm of such a group is out of reach in the same way.
			s.excuse(attrKey)
		}
		need, isForced := forced[a]
		a, ok := s.included(a, attrKey, arm, mode, top)
		forcedIn := s.forcedIn(a, attrKey, isForced)
		if !forcedIn && (!ok || losers[a]) {
			continue
		}
		if a.OneOfGroup != "" && !a.Required && !s.takeArm(a, attrKey, armTaken, picks) {
			continue
		}
		s.noteFixedArm(a)
		value, c, err := s.attrValue(a, joinPath(tfPath, a.Name), attrKey, mode, need, isForced, fold)
		if err != nil {
			return "", nil, fmt.Errorf("%s: %w", attrKey, err)
		}
		lines = append(lines, a.Name+" = "+value)
		checks = append(checks, c...)
		emitted[a.Name] = true
		s.noteArmTaken(a)
		if s.trial == 0 && s.setPaths != nil {
			s.setPaths[attrKey] = true
		}
		if a.Typed != nil {
			arm = newTypedArmSet(a.Typed, value, arm, a.TypedArm)
		}
	}
	if s.defaultChecks && !top {
		checks = append(checks, nestedDefaultChecks(s.testableAttrs(attrs, key), tfPath, emitted, arm)...)
	}
	return strings.Join(lines, "\n"), checks, nil
}

// nestedDefaultChecks checks the state value of each nested Optional+Computed scalar with a declared
// server default that the config of the object at tfPath leaves out: a read writes the default that
// the server stores. removedFromMinimal checks the top-level ones.
// A field that the selected arm of a typedArms object does not have stays null.
func nestedDefaultChecks(attrs []*tfAttr, tfPath string, emitted map[string]bool, arm *typedArmSet) []accCheck {
	var out []accCheck
	for _, a := range attrs {
		if emitted[a.Name] || a.TypedArm && (arm == nil || !arm.allows(a.Name)) {
			continue
		}
		if state, ok := serverDefaultOf(a); ok {
			out = append(out, accCheck{Path: joinPath(tfPath, a.Name), Value: state})
		}
	}
	return out
}

// serverDefaultOf returns the declared server default of a nested Optional+Computed scalar that is no
// oneOf arm: the value that a read writes when the config leaves the scalar out. nestedDefaultChecks
// checks it, and holdsDefaultBelow puts the object that holds it into the defaults config.
func serverDefaultOf(a *tfAttr) (string, bool) {
	scalar := slices.Contains([]string{"String", "Bool", "Int64", "Int32", "Float64", "Float32"}, a.Kind)
	if !scalar || !a.Optional || !a.Computed || a.OneOfGroup != "" {
		return "", false
	}
	for _, m := range a.Modifiers {
		if value := serverDefaultCall.FindStringSubmatch(m); value != nil {
			state, err := strconv.Unquote(value[1])
			if err != nil {
				state = value[1]
			}
			return state, true
		}
	}
	return "", false
}

// valueOrRequired makes the value of the attribute. An attribute that a requires knob forces, with an
// equals value, takes that value, unless the acceptance file states one. With equals_any values, it keeps
// the value that the config gives it when the list allows it, and takes the first value otherwise.
func (s *accSynth) valueOrRequired(a *tfAttr, tfPath, key string, mode accMode, need requiredValue, forced bool) (string, []accCheck, error) {
	if _, _, fixed := s.fileValue(key); forced && !fixed {
		switch {
		case need.HasEquals:
			return s.pinValue(a, tfPath, key, mode, need.Equals)
		case len(need.Any) != 0:
			hcl, made := s.naturalValue(a, key, mode)
			if allowed, _ := allowsLiteral(a, hcl, need.Any); !made || !allowed {
				return s.pinValue(a, tfPath, key, mode, need.Any[0])
			}
		}
	}
	return s.value(a, tfPath, key, mode)
}

// noteAttr records what the schema says about the attribute: that it exists, whether a config can
// set it, whether it is required, and whether no config can set it (excused).
func (s *accSynth) noteAttr(a *tfAttr, attrKey string, top bool) {
	s.known[attrKey] = true
	s.settable[attrKey] = a.Required || a.Optional
	s.required[attrKey] = a.Required
	if s.excused != nil && (s.noTestableValue(a, attrKey) || refused(a) || a.Extra || (top && a.Name == s.idAttr) || (a.OneOfGroup != "" && s.skippedArm(a))) {
		s.excused[attrKey] = true // no config can set it, or the server makes it
	}
}

// requiredArms returns the oneOf groups that have a required arm. A required arm is the arm of its
// group: the others stay out, because the API takes one.
func (s *accSynth) requiredArms(attrs []*tfAttr, key string, mode accMode, top bool) map[string]bool {
	taken := map[string]bool{}
	for _, a := range attrs {
		if a.OneOfGroup != "" && a.Required && s.include(a, joinPath(key, a.Name), mode, top) {
			taken[a.OneOfGroup] = true
		}
	}
	return taken
}

// included returns the attribute that the config sets, and false when the config leaves it out. An
// attribute of another arm of a typedArms object is left out, and one that the arm needs is kept
// also in the minimal config, with the validators that run for the arm.
func (s *accSynth) included(a *tfAttr, attrKey string, arm *typedArmSet, mode accMode, top bool) (*tfAttr, bool) {
	if s.offInCopy(a, attrKey) {
		return a, false
	}
	force := false
	if a.TypedArm && arm != nil {
		if !arm.allows(a.Name) {
			return nil, false
		}
		rule := arm.ruling(a.Name)
		force = slices.Contains(rule.info.Required[rule.value], a.Name) && !slices.Contains(s.file.Skip, attrKey)
		a = withChecks(a, rule.info.Checked[rule.value][a.Name])
	}
	return a, s.include(a, attrKey, mode, top) || force
}

// takeArm says whether the arm of a oneOf group is the one that the config sets. A group takes one
// arm: the one that a step of the sweep picks, else the one that firstChoices names, else the first.
// An arm that the resource refuses is never taken.
func (s *accSynth) takeArm(a *tfAttr, key string, armTaken map[string]bool, picks map[string]*tfAttr) bool {
	if refused(a) || armTaken[a.OneOfGroup] || !s.armAllowed(a, picks) {
		return false
	}
	armTaken[a.OneOfGroup] = true
	s.noteArm(a, key)
	return true
}

// armAllowed reports whether the config may take the arm: it is the arm that a step of the sweep
// picks for its group, or, without a pick, no firstChoices entry names another arm of the group.
func (s *accSynth) armAllowed(a *tfAttr, picks map[string]*tfAttr) bool {
	if pick, ok := picks[a.OneOfGroup]; ok {
		return pick == a
	}
	choice, ok := s.firstArms[firstArmKey(a)]
	return !ok || a.Property == choice
}

// noteFirstArms records the group of each arm that firstChoices names, before any config is made.
// An entry names an arm by its component, and the component can hold other groups: those keep the
// first arm.
func (s *accSynth) noteFirstArms(attrs []*tfAttr) {
	s.firstArms = map[string]string{}
	var walk func(attrs []*tfAttr)
	walk = func(attrs []*tfAttr) {
		for _, a := range attrs {
			if choice, ok := s.file.FirstChoices[a.Component]; ok && a.OneOfGroup != "" && !a.Required && a.Property == choice {
				s.firstArms[firstArmKey(a)] = choice
			}
			walk(a.Attributes)
		}
	}
	walk(attrs)
}

// firstArmKey names the oneOf group of an arm within its component.
func firstArmKey(a *tfAttr) string { return a.Component + "\x00" + a.OneOfGroup }

// refused reports whether a validator of the attribute rejects every value of it. An override
// states it (the unsupported key), because the API does not support the value.
func refused(a *tfAttr) bool {
	return slices.ContainsFunc(a.Validators, func(v string) bool { return strings.HasPrefix(v, "unsupported") })
}

// typedArmSet is the arm that the type of a typedArms object names, in a config. An arm that holds
// another typedArms object (an inlined one) has the attributes of both: outer is the set of the
// object that holds this one. Each attribute follows the set that has its rules.
type typedArmSet struct {
	info   *typedInfo
	value  string
	fields map[string]bool
	outer  *typedArmSet
}

// newTypedArmSet reads the type value from its HCL. It returns nil when the HCL is no plain string.
// outer is the set that holds this one, when nested says that the type is an attribute of it.
func newTypedArmSet(info *typedInfo, hcl string, outer *typedArmSet, nested bool) *typedArmSet {
	value, err := strconv.Unquote(hcl)
	if err != nil {
		return nil
	}
	set := &typedArmSet{info: info, value: value, fields: info.fields(value)}
	if nested {
		set.outer = outer
	}
	return set
}

// ruling returns the set that has the rules of the attribute: this one when its object merged the
// attribute, else the set that holds it.
func (t *typedArmSet) ruling(name string) *typedArmSet {
	if t.outer != nil && !slices.ContainsFunc(t.info.Attrs, func(a *tfAttr) bool { return a.Name == name }) {
		return t.outer.ruling(name)
	}
	return t
}

// allows reports whether the arm has the attribute.
func (t *typedArmSet) allows(name string) bool {
	return t.ruling(name).fields[name]
}

// typedFirst puts the type attribute of a typedArms object first: the fields of the arm depend on its
// value. The other attributes keep their order.
func typedFirst(attrs []*tfAttr) []*tfAttr {
	i := slices.IndexFunc(attrs, func(a *tfAttr) bool { return a.Typed != nil })
	if i <= 0 {
		return attrs
	}
	out := []*tfAttr{attrs[i]}
	out = append(out, attrs[:i]...)
	return append(out, attrs[i+1:]...)
}

// withChecks returns the attribute of a typedArms arm with the validators that run for the arm. The
// attribute itself takes none, because another arm can have other values for it.
func withChecks(a *tfAttr, checks []string) *tfAttr {
	c := *a
	c.Validators = checks
	return &c
}

// setsAtTop says that the config sets the top-level attribute. A requires knob can put an attribute in
// the minimal config that its own rules leave out, so the checks of what the minimal config leaves out
// ask the config.
func setsAtTop(config, name string) bool {
	return strings.Contains(config, "\n  "+name+" = ")
}

// absent lists the top-level attributes that the minimal config leaves out and that the server
// does not set: the state must not have them.
func (s *accSynth) absent(attrs []*tfAttr, minimal string) []string {
	var out []string
	for _, a := range s.testableAttrs(attrs, "") {
		scalar := slices.Contains([]string{"String", "Bool", "Int64", "Int32", "Float64", "Float32"}, a.Kind)
		if scalar && a.Optional && !a.Computed && !setsAtTop(minimal, a.Name) && !s.include(a, a.Name, accMinimal, true) {
			out = append(out, a.Name)
		}
	}
	return out
}

// removed returns what the state holds for the top-level Optional+Computed scalars that the minimal
// config leaves out, when the schema states it. defaults hold for every minimal step: a static
// default or a declared server default. kept hold after the full config: an attribute with
// UseStateForUnknown keeps its value. An attribute with none of these takes what the API returns,
// which the schema does not state; the empty plan after the apply and the import still check it.
func (s *accSynth) removed(attrs []*tfAttr, full []accCheck) (defaults, kept []accCheck) {
	return s.removedFromMinimal(attrs, full, "")
}

// removedFromMinimal is removed for a minimal config that is known. It skips an attribute that the
// config sets, such as one that a requires knob forced in.
func (s *accSynth) removedFromMinimal(attrs []*tfAttr, full []accCheck, minimal string) (defaults, kept []accCheck) {
	for _, a := range s.testableAttrs(attrs, "") {
		scalar := slices.Contains([]string{"String", "Bool", "Int64", "Int32", "Float64", "Float32"}, a.Kind)
		if !scalar || !a.Optional || !a.Computed || setsAtTop(minimal, a.Name) || s.include(a, a.Name, accMinimal, true) {
			continue
		}
		if value, ok := defaultState(a); ok {
			defaults = append(defaults, accCheck{Path: a.Name, Value: value})
			continue
		}
		if !slices.ContainsFunc(a.Modifiers, func(m string) bool { return strings.Contains(m, "UseStateForUnknown") }) {
			continue
		}
		if i := slices.IndexFunc(full, func(c accCheck) bool { return c.Path == a.Name }); i >= 0 {
			kept = append(kept, full[i])
		}
	}
	return defaults, kept
}

var (
	// staticDefault matches a static default, such as booldefault.StaticBool(false).
	staticDefault = regexp.MustCompile(`^(?:string|bool|int32|int64|float32|float64)default\.Static\w+\((.*)\)$`)
	// serverDefaultCall matches the plan modifier of a declared server default.
	serverDefaultCall = regexp.MustCompile(`^serverDefaultModifier\{value: types\.\w+Value\((.*)\)(?:, fromPlan: true)?\}$`)
)

// defaultState returns the state value of an attribute that its config leaves out, when the
// attribute has a static default or a declared server default.
func defaultState(a *tfAttr) (string, bool) {
	exprs := append([]string{a.Default}, a.Modifiers...)
	for _, expr := range exprs {
		m := staticDefault.FindStringSubmatch(expr)
		if m == nil {
			m = serverDefaultCall.FindStringSubmatch(expr)
		}
		if m == nil {
			continue
		}
		if v, err := strconv.Unquote(m[1]); err == nil {
			return v, true
		}
		return m[1], true
	}
	return "", false
}

// immutableValues renders the attribute as the config of the mode does, and returns its lines and
// the immutable values in it, by state path. The values come from the real config, so a oneOf
// group keeps the arm that the config takes.
func (s *accSynth) immutableValues(a *tfAttr, mode accMode) (string, map[string]string, error) {
	s.immutables = map[string]string{}
	defer func() { s.immutables = nil }()
	lines, _, err := s.attrs([]*tfAttr{a}, "", "", mode, true)
	return lines, s.immutables, err
}

// holdsImmutable reports whether an attribute below a replaces the resource when it changes.
func holdsImmutable(a *tfAttr) bool {
	return slices.ContainsFunc(a.Attributes, func(child *tfAttr) bool { return immutable(child) || holdsImmutable(child) })
}

// nestedChange compares the immutable values below a top-level attribute in two configs. A value
// that both set and that differs replaces the resource. A value that only one sets may: that
// depends on the plan modifiers of its parents, and on what the state holds.
func nestedChange(before, after map[string]string) attrChangeKind {
	change := changeNone
	for path, value := range after {
		prior, ok := before[path]
		switch {
		case ok && prior != value:
			return changeSure
		case !ok:
			change = changeMaybe
		}
	}
	for path := range before {
		if _, ok := after[path]; !ok {
			change = changeMaybe
		}
	}
	return change
}

// immutable reports whether a change of a replaces the resource, with the
// stock RequiresReplace or with requestReplaceModifier.
func immutable(a *tfAttr) bool { return replaces(a) }

// value makes the HCL value of an attribute and the checks on it.
func (s *accSynth) value(a *tfAttr, tfPath, key string, mode accMode) (string, []accCheck, error) {
	hcl, checks, err := s.makeValue(a, tfPath, key, mode)
	if err == nil && s.immutables != nil && immutable(a) {
		s.immutables[tfPath] = hcl
	}
	return hcl, checks, err
}

var (
	plainString = regexp.MustCompile(`^"([^"\\$%]*)"$`)
)

// literalState returns the state value of a string or bool attribute whose line in the file is a
// plain literal: Terraform requires the applied value of a configured attribute to equal its
// config. An expression, a template, and a number stay unchecked (a number can read back in another
// spelling).
func literalState(a *tfAttr, expr string) (string, bool) {
	expr = strings.TrimSpace(expr)
	switch a.Kind {
	case "String":
		if m := plainString.FindStringSubmatch(expr); m != nil {
			return m[1], true
		}
	case "Bool":
		if expr == "true" || expr == "false" {
			return expr, true
		}
	}
	return "", false
}

func (s *accSynth) makeValue(a *tfAttr, tfPath, key string, mode accMode) (string, []accCheck, error) {
	if mode == accMinimal && (slices.Contains(s.minimal, key) || requiredByAPI(a)) {
		mode = accFull
	}
	if immutable(a) && mode == accUpdated {
		mode = accFull // a changed immutable attribute replaces the resource
	}
	if v, line, ok := s.fileValue(key); ok {
		v, checks := s.valueOfFile(a, tfPath, key, v, line, mode)
		return v, checks, nil
	}
	if s.noTestableValue(a, key) {
		// include leaves the attribute out, so only a knob of another field can ask for its value.
		return "", nil, fmt.Errorf("every value of %s is untestable (value_requires), and a requires knob puts it in a config. Set the value in %s, or give one value a requires entry", a.Name, acceptance.FileName)
	}
	if hcl, checks, ok, err := s.distinctValue(a, tfPath, key); ok || err != nil {
		return hcl, checks, err
	}
	if p, ok := s.pins[key]; ok {
		return s.pinnedValue(a, tfPath, key, mode, p)
	}
	switch a.Kind {
	case "String", "Bool", "Int64", "Int32", "Float64", "Float32", "Number":
		return s.scalarAttr(a, tfPath, key, mode)
	case "Map", "List", "Set":
		return s.collectionValue(a, tfPath, key, mode)
	case "SingleNested":
		return s.singleNestedValue(a, tfPath, key, mode)
	case "ListNested", "SetNested":
		return s.nestedCollection(a, tfPath, key, mode)
	case "MapNested":
		return s.mapNestedValue(a, tfPath, key, mode)
	}
	return "", nil, fmt.Errorf("the %s attribute kind is not supported: set the value in %s", a.Kind, acceptance.FileName)
}

// valueOfFile returns the value that the acceptance file writes for the attribute, and its checks.
func (s *accSynth) valueOfFile(a *tfAttr, tfPath, key, v, line string, mode accMode) (string, []accCheck) {
	s.used[line] = true
	if u, ok := s.file.UpdatedValues[key]; ok && mode == accUpdated {
		if s.updated == nil {
			s.updated = map[string]bool{}
		}
		s.updated[key] = true
		v = u
	}
	var checks []accCheck
	if a.WriteOnly {
		checks = []accCheck{{Path: tfPath, Absent: true}}
	} else if _, upgrade := s.file.UpgradeValues[key]; !upgrade {
		// A line that upgradeValues replaces has another value in the upgrade test, which
		// reuses the checks of the normal configs, so no check names its value.
		if state, ok := literalState(a, v); ok {
			checks = []accCheck{{Path: tfPath, Value: state}}
		}
	}
	return strings.TrimSpace(v), checks
}

// singleNestedValue makes the object of a single nested attribute.
func (s *accSynth) singleNestedValue(a *tfAttr, tfPath, key string, mode accMode) (string, []accCheck, error) {
	body, checks, err := s.attrs(a.Attributes, tfPath, key, mode, false)
	if err != nil {
		return "", nil, err
	}
	return objectHCL(body), checks, nil
}

// scalarAttr makes the value of a scalar attribute. An enum takes the value that the sweep has not
// set yet, or the value of the full config.
func (s *accSynth) scalarAttr(a *tfAttr, tfPath, key string, mode accMode) (string, []accCheck, error) {
	if tf, ok := s.sweepValue(a, key); ok && a.Kind == "String" {
		return strconv.Quote(tf), []accCheck{{Path: tfPath, Value: tf}}, nil
	}
	if v, state, ok := s.exampleScalar(a, mode); ok {
		return v, []accCheck{{Path: tfPath, Value: state}}, nil // an example is never numbered or changed
	}
	v, check, err := scalarValue(a, mode)
	if err != nil {
		return "", nil, err
	}
	if a.Kind == "String" {
		if tf, ok := s.unskippedValue(a, check); ok {
			v, check = strconv.Quote(tf), tf
		}
		s.noteValue(a, key, check)
		v, check = s.numbered(a, v, check)
	}
	return v, []accCheck{{Path: tfPath, Value: check}}, nil
}

func objectHCL(body string) string {
	if body == "" {
		return "{}"
	}
	return "{\n" + indentLines(body) + "\n}"
}

// mapNestedValue makes a map of objects with one entry. The key is made up as the key of a map of
// scalars is (key), and the value is an object made as a single nested one is. A path below the map
// has no [] marker, as below a single nested object: color_overrides.preset.
func (s *accSynth) mapNestedValue(a *tfAttr, tfPath, key string, mode accMode) (string, []accCheck, error) {
	if err := checkOneElement(a); err != nil {
		return "", nil, err
	}
	mapKey, keyHCL := mapExampleKey(a, mode)
	body, checks, err := s.attrs(a.Attributes, tfPath+"."+mapKey, key, mode, false)
	if err != nil {
		return "", nil, err
	}
	return "{ " + keyHCL + " = " + objectHCL(body) + " }", checks, nil
}

func (s *accSynth) nestedCollection(a *tfAttr, tfPath, key string, mode accMode) (string, []accCheck, error) {
	if err := checkOneElement(a); err != nil {
		return "", nil, err
	}
	if end := s.openDistinct(key); end != nil {
		defer end()
	}
	if s.sweeping {
		return s.sweepElements(a, tfPath, key, mode)
	}
	element := tfPath + ".0"
	if a.Kind == "SetNested" {
		element = tfPath + ".*" // the position of a set element is not known: no element checks
	}
	body, checks, err := s.attrs(a.Attributes, element, key+"[]", mode, false)
	if err != nil {
		return "", nil, err
	}
	if a.Kind == "SetNested" {
		checks = setElementCheck(element, checks)
	}
	checks = append([]accCheck{{Path: tfPath + ".#", Value: "1"}}, checks...)
	return "[\n" + indentLines(objectHCL(body)+",") + "\n]", checks, nil
}

// scalarValue makes a plain value of a scalar attribute and the string that the state holds.
func scalarValue(a *tfAttr, mode accMode) (hcl, state string, err error) {
	updated := mode == accUpdated
	switch a.Kind {
	case "Bool":
		v := !updated || a.TrueOnly
		return strconv.FormatBool(v), strconv.FormatBool(v), nil
	case "Int64", "Int32":
		full, next := numberValues(a, 1)
		if updated {
			full = next
		}
		v := strconv.FormatInt(int64(full), 10)
		return v, v, nil
	case "Float64", "Float32", "Number":
		base := 1.5
		if a.Kind == "Number" {
			base = 1 // a Number can be a whole number, and an API field that holds one rejects 1.5
		}
		full, next := numberValues(a, base)
		if updated {
			full = next
		}
		v := strconv.FormatFloat(full, 'g', -1, 64)
		return v, v, nil
	}
	v, err := stringValue(a, updated)
	if err != nil {
		return "", "", err
	}
	return strconv.Quote(v), v, nil
}

// sizeCall matches a size validator of a collection, such as listvalidator.SizeAtLeast(2).
var sizeCall = regexp.MustCompile(`^(?:list|set|map)validator\.(SizeAtLeast|SizeAtMost|SizeBetween)\((.*)\)$`)

// checkOneElement returns an error when a size validator of the collection rejects one element,
// the size of a made-up collection. The test then needs the value in the acceptance file.
func checkOneElement(a *tfAttr) error {
	for _, v := range a.Validators {
		m := sizeCall.FindStringSubmatch(v)
		if m == nil {
			continue
		}
		var bounds []int
		for _, arg := range strings.Split(m[2], ",") {
			n, err := strconv.Atoi(strings.TrimSpace(arg))
			if err != nil {
				return fmt.Errorf("cannot read %s: set the value in %s", v, acceptance.FileName)
			}
			bounds = append(bounds, n)
		}
		fits := m[1] == "SizeAtLeast" && bounds[0] <= 1 ||
			m[1] == "SizeAtMost" && bounds[0] >= 1 ||
			m[1] == "SizeBetween" && len(bounds) == 2 && bounds[0] <= 1 && bounds[1] >= 1
		if !fits {
			return fmt.Errorf("one made-up element does not pass %s: set the value in %s", v, acceptance.FileName)
		}
	}
	return nil
}

// rangeCall matches a range validator of a number, such as int64validator.Between(1, 5).
var rangeCall = regexp.MustCompile(`^(?:int32|int64|float32|float64)validator\.(AtLeast|AtMost|Between)\((.*)\)$`)

// numberValues returns the made-up numbers of the full and the updated config: base and base+1
// when they fit the range validators of the attribute. Otherwise the start of the range and the
// next number, or the middle when the next number is outside. A range of one number keeps it.
func numberValues(a *tfAttr, base float64) (full, updated float64) {
	low, high := numberRange(a)
	full, updated = base, base+1
	switch {
	case full >= low && updated <= high:
		return full, updated
	case !math.IsInf(low, -1):
		full, updated = low, low+1
	default:
		full, updated = high, high-1
	}
	if updated > high {
		updated = (full + high) / 2
	}
	if updated < low {
		updated = (full + low) / 2
	}
	return full, updated
}

// numberRange returns the bounds of the range validators of a number attribute. A missing bound
// is infinite.
func numberRange(a *tfAttr) (low, high float64) {
	low, high = math.Inf(-1), math.Inf(1)
	for _, v := range a.Validators {
		m := rangeCall.FindStringSubmatch(v)
		if m == nil {
			continue
		}
		var bounds []float64
		for _, arg := range strings.Split(m[2], ",") {
			n, err := strconv.ParseFloat(strings.TrimSpace(arg), 64)
			if err != nil {
				return math.Inf(-1), math.Inf(1)
			}
			bounds = append(bounds, n)
		}
		switch {
		case m[1] == "AtLeast" && len(bounds) == 1:
			low = max(low, bounds[0])
		case m[1] == "AtMost" && len(bounds) == 1:
			high = min(high, bounds[0])
		case m[1] == "Between" && len(bounds) == 2:
			low, high = max(low, bounds[0]), min(high, bounds[1])
		}
	}
	return low, high
}

// stringValue is the first accepted value of an enum, or a plain unique string. An enum keeps its
// value in the update config: the valid values of other fields can depend on it (a rule condition
// depends on the entity type), and the test cannot know how. When the plain string does not match
// the pattern of the attribute, the value is built from the pattern, and is not unique per run. When
// the built value does not fit the length limits either, the test needs the value in the acceptance
// file.
func stringValue(a *tfAttr, updated bool) (string, error) {
	if all := enumSpellings(a); len(all) != 0 {
		values := slices.DeleteFunc(slices.Clone(all), func(v string) bool { return untestableValue(a, v) })
		if len(values) == 0 {
			return "", fmt.Errorf("every value of %s is untestable (value_requires): no config can set it. Set the value in %s, or give one value a requires entry", a.Name, acceptance.FileName)
		}
		return values[0], nil
	}
	low, high := lengthRange(a)
	if a.CustomType == rfc3339Type {
		return timeValue(a, updated, low, high)
	}
	v := madeUpString(a.Name, updated, low, high)
	re := patternOf(a)
	if re == nil || madeUpMatches(re, v) {
		return v, nil
	}
	if sample, ok := patternValue(re, updated, low, high); ok {
		return sample, nil
	}
	return "", fmt.Errorf("no made-up value of %s matches the pattern %q and the length limits: set the value in %s", a.Name, re, acceptance.FileName)
}

// timeValue is a time in UTC, a day apart in the update config. A value built from a pattern could
// be no valid time, so a pattern or a length that rejects it needs the value in the acceptance file.
func timeValue(a *tfAttr, updated bool, low, high int) (string, error) {
	v := "2030-01-01T00:00:00Z"
	if updated {
		v = "2030-01-02T00:00:00Z"
	}
	if re := patternOf(a); re != nil && !re.MatchString(v) || len(v) < low || len(v) > high {
		return "", fmt.Errorf("the time %s of %s does not pass its validators: set the value in %s", v, a.Name, acceptance.FileName)
	}
	return v, nil
}

// timeType returns rfc3339Type when elemType is the time type, so an element of a list of times
// gets a time value.
func timeType(elemType string) string {
	if elemType == rfc3339Type {
		return rfc3339Type
	}
	return ""
}

// runLength is the length of @{run} in a test run: "acc-" and 8 characters.
const runLength = 12

// madeUpString makes "@{run}-<name>", or "@{run}-<name>-updated" in the update config, fit the
// length range. It keeps @{run}, so the value stays unique per run: a long value is cut after it,
// and the update starts with "u" instead of "-" so that the two values still differ. A short value
// is padded with "x". A maximum below the length of @{run} gets a fixed value.
func madeUpString(name string, updated bool, low, high int) string {
	room := high - runLength       // the longest tail that fits with a test run
	short := low - len(exampleRun) // the shortest tail that fits in the docs example
	if room < 0 || short > room {
		n := min(max(low, 1), high)
		if updated {
			return strings.Repeat("b", n)
		}
		return strings.Repeat("a", n)
	}
	tail := "-" + name
	if updated {
		tail += "-updated"
		if len(tail) > room {
			tail = "u" + name
		}
	}
	tail = tail[:min(len(tail), room)]
	if pad := short - len(tail); pad > 0 {
		tail += strings.Repeat("x", pad)
	}
	return "@{run}" + tail
}

// lengthCall matches a length validator of a string, such as stringvalidator.LengthAtMost(32).
var lengthCall = regexp.MustCompile(`^stringvalidator\.(LengthAtLeast|LengthAtMost|LengthBetween)\((.*)\)$`)

// lengthRange returns the bounds of the length validators of a string attribute. A missing
// maximum is math.MaxInt.
func lengthRange(a *tfAttr) (low, high int) {
	low, high = 0, math.MaxInt
	for _, v := range a.Validators {
		m := lengthCall.FindStringSubmatch(v)
		if m == nil {
			continue
		}
		var bounds []int
		for _, arg := range strings.Split(m[2], ",") {
			n, err := strconv.Atoi(strings.TrimSpace(arg))
			if err != nil {
				return 0, math.MaxInt
			}
			bounds = append(bounds, n)
		}
		switch {
		case m[1] == "LengthAtLeast" && len(bounds) == 1:
			low = max(low, bounds[0])
		case m[1] == "LengthAtMost" && len(bounds) == 1:
			high = min(high, bounds[0])
		case m[1] == "LengthBetween" && len(bounds) == 2:
			low, high = max(low, bounds[0]), min(high, bounds[1])
		}
	}
	return low, high
}

// oneOfCall is the OneOf call of a string validator. A OneOf can sit alone, or as one choice of
// stringvalidator.Any, next to a pattern that accepts another kind of value.
const oneOfCall = "stringvalidator.OneOf("

// enumSpellings returns the Terraform values that a config can set in an enum attribute: the values
// of its OneOf validator, else the values of its enums line, else the API values of its contract
// enum, which a released resource without an enums line shows as they are. An enum that no
// validator names still holds an enum, so a made-up text would be rejected by the API.
func enumSpellings(a *tfAttr) []string {
	if all := enumValues(a); len(all) != 0 {
		return all
	}
	if len(a.EnumChoices) != 0 {
		out := make([]string, 0, len(a.EnumChoices))
		for _, o := range a.EnumChoices {
			out = append(out, o.TF)
		}
		return out
	}
	return a.ContractEnum
}

// enumValues returns the values of the OneOf validator of a string attribute, without the zero
// value "unspecified" when others exist.
func enumValues(a *tfAttr) []string {
	var values []string
	validators := a.Validators
	if a.Kind == "List" || a.Kind == "Set" {
		// The validator of the elements sits in ElemValidators, and the schema wraps it with
		// ValueStringsAre at the collection.
		validators = append(slices.Clone(validators), a.ElemValidators...)
	}
	for _, v := range validators {
		if !strings.HasPrefix(v, oneOfCall) && !strings.HasPrefix(v, "stringvalidator.Any("+oneOfCall) {
			continue
		}
		_, call, _ := strings.Cut(v, oneOfCall)
		call, _, _ = strings.Cut(call, ")")
		for _, m := range quoted.FindAllStringSubmatch(call, -1) {
			values = append(values, m[1])
		}
	}
	if len(values) > 1 {
		values = slices.DeleteFunc(values, func(v string) bool { return v == "unspecified" })
	}
	return values
}

// collectionValue makes a map, list, or set of plain values. Only string, number, and bool
// elements are made up.
// collectionElementKinds are the element types of a list, set, or map that the config makes up, with
// the kind of an attribute that holds one element.
var collectionElementKinds = map[string]string{
	"types.StringType": "String", rfc3339Type: "String", "types.BoolType": "Bool", "types.Int64Type": "Int64",
	"types.Int32Type": "Int32", "types.Float64Type": "Float64", "types.Float32Type": "Float32",
}

func (s *accSynth) collectionValue(a *tfAttr, tfPath, key string, mode accMode) (string, []accCheck, error) {
	elem, ok := collectionElementKinds[a.ElementType]
	if !ok {
		return "", nil, fmt.Errorf("elements of type %s are not supported: set the value in %s", a.ElementType, acceptance.FileName)
	}
	if a.Kind != "Map" {
		if hcl, states, ok := s.exampleElements(a, elem, mode); ok {
			return exampleCollection(a, tfPath, hcl, states)
		}
	}
	if hcl, checks, ok := s.allValuesCollection(a, tfPath, key); ok {
		return hcl, checks, nil
	}
	if err := checkOneElement(a); err != nil {
		return "", nil, err
	}
	item, state, err := scalarValue(&tfAttr{Name: a.Name, Kind: elem, Validators: a.ElemValidators, CustomType: timeType(a.ElementType),
		EnumChoices: a.EnumChoices, ContractEnum: a.ContractEnum}, mode)
	if err != nil {
		return "", nil, err
	}
	if a.Kind != "Map" {
		if tf, ok := s.sweepValue(a, key); ok {
			item, state = strconv.Quote(tf), tf
		} else {
			if tf, ok := s.unskippedValue(a, state); ok {
				item, state = strconv.Quote(tf), tf
			}
			s.noteValue(a, key, state)
		}
	}
	switch a.Kind {
	case "Map":
		mapKey, keyHCL := mapExampleKey(a, mode)
		return "{ " + keyHCL + " = " + item + " }", []accCheck{{Path: tfPath + "." + mapKey, Value: state}}, nil
	case "List":
		return "[" + item + "]", []accCheck{{Path: tfPath + ".#", Value: "1"}, {Path: tfPath + ".0", Value: state}}, nil
	}
	return "[" + item + "]", []accCheck{{Path: tfPath + ".#", Value: "1"}}, nil
}

// exampleCollection makes the list or set of the elements of an example, and its checks.
func exampleCollection(a *tfAttr, tfPath string, hcl, states []string) (string, []accCheck, error) {
	checks := []accCheck{{Path: tfPath + ".#", Value: strconv.Itoa(len(hcl))}}
	if a.Kind == "List" {
		for i, state := range states {
			checks = append(checks, accCheck{Path: tfPath + "." + strconv.Itoa(i), Value: state})
		}
	}
	return "[" + strings.Join(hcl, ", ") + "]", checks, nil
}

// UsesNoReplace reports whether a step after an upgrade checks only that the plan does not replace.
func (d *acceptanceData) UsesNoReplace() bool {
	return d.UpgradeFullAction == accPlanNoReplace || d.UpgradeMinimalAction == accPlanNoReplace
}

// renderAcceptance returns the generated acceptance test.
func renderAcceptance(data *acceptanceData) ([]byte, error) {
	var buf strings.Builder
	if err := templates.ExecuteTemplate(&buf, "acceptance_test.go.tmpl", data); err != nil {
		return nil, fmt.Errorf("acceptance_test.go: %w", err)
	}
	return formatGenerated("acceptance_test.go", []byte(buf.String()))
}

// checkUpgradeLocation requires the acceptance file of an upgrade test in the output directory. The
// upgrade attributes file sits next to it, so check and generate read the same list.
func checkUpgradeLocation(options Options, file *acceptance.File) error {
	if file == nil || file.UpgradeFrom == "" {
		return nil
	}
	same, err := sameDirectory(filepath.Dir(acceptancePath(options)), options.OutputDir)
	if err != nil {
		return err
	}
	if !same {
		return fmt.Errorf("the acceptance file has upgradeFrom, so it must be in the output directory %s: %s sits next to it",
			options.OutputDir, acceptance.UpgradeFileName)
	}
	return nil
}

// readUpgrade reads the upgrade attributes file in dir. It returns nil when there is none.
func readUpgrade(dir string) (*acceptance.UpgradeAttributes, error) {
	if dir == "" {
		return nil, nil
	}
	data, err := os.ReadFile(filepath.Join(dir, acceptance.UpgradeFileName))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", acceptance.UpgradeFileName, err)
	}
	return acceptance.ParseUpgrade(data)
}

// readAcceptance reads the acceptance file. It returns nil when there is none.
func readAcceptance(options Options) (*acceptance.File, error) {
	path := acceptancePath(options)
	if path == "" {
		return nil, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read acceptance file %s: %w", path, err)
	}
	file, err := acceptance.Parse(data)
	if err != nil {
		return nil, err
	}
	if file.Resource != options.Resource {
		return nil, fmt.Errorf("%s is for resource %q, but the selected resource is %q", acceptance.FileName, file.Resource, options.Resource)
	}
	return file, nil
}

func acceptancePath(options Options) string {
	if options.AcceptancePath != "" {
		return options.AcceptancePath
	}
	if options.OutputDir == "" {
		return ""
	}
	candidate := filepath.Join(options.OutputDir, acceptance.FileName)
	if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
		return candidate
	}
	return ""
}

// keepAcceptance puts the acceptance file of the output directory back, like keepOverrides.
func keepAcceptance(options Options, files map[string][]byte) error {
	path := acceptancePath(options)
	if path == "" || filepath.Base(path) != acceptance.FileName {
		return nil
	}
	inOutput, err := sameDirectory(filepath.Dir(path), options.OutputDir)
	if err != nil || !inOutput {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read acceptance file %s: %w", path, err)
	}
	files[acceptance.FileName] = data
	return nil
}

// checkAllSet fails when a new resource has an attribute that the user can set and that no generated
// config sets. The full config sets every attribute that it includes, and the sweep sets every arm
// of a oneOf and every enum value at its path, so a miss means that the file or the schema keeps the
// attribute out of every config. Without the check, the attribute would ship untested. An existing
// resource keeps the coverage of its committed tests, and is not checked.
func (s *accSynth) checkAllSet(res *tfResource) error {
	if s.released != nil {
		return nil
	}
	var missing []string
	for key, settable := range s.settable {
		if settable && !s.setPaths[key] && !s.excused[key] && !slices.Contains(s.file.Skip, key) {
			missing = append(missing, key)
		}
	}
	if len(missing) == 0 {
		return nil
	}
	slices.Sort(missing)
	message := fmt.Sprintf("acceptance test: no config sets %d attributes that a user can set, so they would ship untested:\n  %s", len(missing), strings.Join(missing, "\n  "))
	if res.CRUD.Existing {
		// A released resource has tests that a tenant validated. A change of the sweep can break them,
		// so the generator names the gap and leaves the test as it is. A person lists a value in the
		// acceptance file (values) for each attribute, and checks it against a tenant.
		if s.file.OnUntested != nil {
			s.file.OnUntested(missing)
			return nil
		}
		fmt.Fprintf(os.Stderr, "tfgen: warning: %s: %s\n", res.CRUD.TypeName, message)
		return nil
	}
	return errors.New(message)
}

// fileValue returns the HCL of the values line for the path, and the line that gave it. A line of the
// exact path wins. Else a line that starts with "**." serves every path that ends with the rest of the
// line, so a component that sits at many paths needs one line (**.time_frame.relative.duration).
func (s *accSynth) fileValue(key string) (value, line string, ok bool) {
	if v, found := s.file.Values[key]; found {
		return v, key, true
	}
	// Of the lines that match, the first in sorted order wins. The walk calls this for every
	// attribute, so it scans the map and keeps the smallest match, and does not sort the paths.
	best := ""
	for l := range s.file.Values {
		if rest, wild := strings.CutPrefix(l, "**."); wild && (key == rest || strings.HasSuffix(key, "."+rest)) && (best == "" || l < best) {
			best = l
		}
	}
	if best == "" {
		return "", "", false
	}
	return s.file.Values[best], best, true
}

// apiFieldPair is one line of the apiFields map of the generated test.
type apiFieldPair struct{ Path, Field string }

// apiFieldPairs lists the API field of every attribute that has one, sorted by path. The path has
// no list positions, because the error of a step names the position of an item.
func apiFieldPairs(attrs []*tfAttr) []apiFieldPair {
	all := map[string]*tfAttr{}
	schemaAttrs(all, "", attrs)
	var out []apiFieldPair
	for _, path := range sortedStringKeys(all) {
		a := all[path]
		if a.Extra || a.Component == "" || a.Property == "" {
			continue
		}
		out = append(out, apiFieldPair{Path: strings.ReplaceAll(path, "[]", ""), Field: contractField(a, nil)})
	}
	return out
}

// sensitiveFieldNames lists the API names of the attributes that Terraform hides (sensitive) or never
// stores (write-only), and the names in extra, sorted and without duplicates.
func sensitiveFieldNames(attrs []*tfAttr, extra ...string) []string {
	all := map[string]*tfAttr{}
	schemaAttrs(all, "", attrs)
	names := map[string]bool{}
	for _, name := range extra {
		names[name] = true
	}
	for _, a := range all {
		if !a.Sensitive && !a.WriteOnly {
			continue
		}
		// The body holds the API name. An extra attribute has no API name of its own, and the Terraform
		// name is kept too, in case a hook or an override writes the value under it.
		if a.Property != "" && !a.Extra {
			names[a.Property] = true
		}
		// A hook sends an extra attribute under a name that the contract does not tell. By convention it is the
		// Terraform name without "_wo", in camelCase (service_key_wo is serviceKey).
		base := strings.TrimSuffix(a.Name, "_wo")
		names[a.Name], names[base], names[lowerCamel(base)] = true, true, true
	}
	return sortedStringKeys(names)
}

// lowerCamel turns a snake_case name into camelCase: service_key is serviceKey.
func lowerCamel(name string) string {
	parts := strings.Split(name, "_")
	for i := 1; i < len(parts); i++ {
		if parts[i] != "" {
			parts[i] = strings.ToUpper(parts[i][:1]) + parts[i][1:]
		}
	}
	return strings.Join(parts, "")
}
