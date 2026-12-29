package generator

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/coralogix/terraform-provider-coralogix/tools/iac-codegen/internal/acceptance"
)

// The values-and-choices subtest sends every value of every enum and every arm of every oneOf group
// to the API. The full config sets the first value and the first arm. The steps after it set what
// no earlier config has set. A step takes, in each oneOf group, the arm with the most that is not
// set yet (the arm itself, and the enum values below it), and in each enum the first value that is
// not set yet. The sweep stops when a step sets nothing new. Because the steps are planned by what
// is left, a value below an arm that is not the first one is set too, which a step number per level
// would miss.

// sweepArmWeight makes an arm that no config has set outweigh any number of enum values below it.
const sweepArmWeight = 1000

// maxSweepSteps stops a sweep that does not end. The values and the arms of a schema are finite and
// each step sets one more, so a longer sweep is a bug.
const maxSweepSteps = 500

// choices returns the values that a user can set in an enum attribute, in the order of the
// contract. An enum of a new resource has no mapping: its validator states the values, spelled as
// the API does.
func choices(a *tfAttr) []enumOption {
	if len(a.EnumChoices) != 0 {
		// An attribute can accept fewer values than its enum: the validator of a released
		// attribute states them. A value that the validator refuses is no value to set.
		accepted := enumValues(a)
		if len(accepted) == 0 {
			return a.EnumChoices
		}
		return slices.DeleteFunc(slices.Clone(a.EnumChoices), func(o enumOption) bool { return !slices.Contains(accepted, o.TF) })
	}
	var out []enumOption
	for _, v := range enumValues(a) {
		out = append(out, enumOption{API: v, TF: v})
	}
	return out
}

// enumID identifies an enum for the sweep: its component, or the path of an attribute that has a
// list of values without one.
func enumID(a *tfAttr, key string) string {
	if a.EnumSchema != "" {
		return a.EnumSchema
	}
	return key
}

func enumCoverKey(id, tf string) string { return "enum\x00" + id + "\x00" + tf }

func armCoverKey(a *tfAttr) string { return "arm\x00" + a.Component + "\x00" + a.Property }

// armKey is the key under which the sweep records that a config set the arm. Every resource covers
// each arm at each path of the schema, because one component can sit at several paths and the arm
// at one of them is a different attribute (the end time of a time frame in a one-time and in a
// recurring schedule).
func (s *accSynth) armKey(a *tfAttr, key string) string {
	if s.perPathArms {
		return "arm\x00" + key
	}
	return armCoverKey(a)
}

// enumKey is the key under which the sweep records that a config set the value of an enum
// attribute. A new resource covers each value at each path, because the API can accept other values
// at one of them (the fields of a funnel breakdown and of a funnel filter). An existing resource
// keeps one key per enum, as its committed tests do.
func (s *accSynth) enumKey(a *tfAttr, key, tf string) string {
	if s.perPath {
		return enumCoverKey(key, tf)
	}
	return enumCoverKey(enumID(a, key), tf)
}

// skippedValue says that no config sets the value: the file skips it, or a value_requires knob marks
// it untestable.
func (s *accSynth) skippedValue(a *tfAttr, o enumOption) bool {
	return a.EnumSchema != "" && slices.Contains(s.file.SkipValues[a.EnumSchema].Values, o.API) || untestableValue(a, o.TF)
}

// unskippedValue replaces an enum value that the file skips with the first value that it does not
// skip: a config that sets an enum without a new value to sweep takes the made-up value, the first
// value of the enum, and the tenant refuses a skipped value in any config. It reports false when the
// value is not skipped, or when every value is.
func (s *accSynth) unskippedValue(a *tfAttr, tf string) (string, bool) {
	all := choices(a)
	i := slices.IndexFunc(all, func(o enumOption) bool { return o.TF == tf })
	if i < 0 || !s.skippedValue(a, all[i]) {
		return "", false
	}
	for _, o := range all {
		if !s.skippedValue(a, o) {
			return o.TF, true
		}
	}
	return "", false
}

func (s *accSynth) skippedArm(a *tfAttr) bool {
	return slices.Contains(s.file.SkipChoices[a.Component].Choices, a.Property)
}

// uncovered returns the first value of the enum that no config sets yet and that the file does not
// skip. The type of a typedArms object has one more case: all its values are set, but an arm still
// has an enum value that no config sets. The type then names that arm again, so that its fields can
// take their next value. A value that is not set yet goes first, so that this never starves an arm.
func (s *accSynth) uncovered(a *tfAttr, key string) (enumOption, bool) {
	var again *enumOption
	for _, o := range choices(a) {
		if s.skippedValue(a, o) {
			continue
		}
		if !s.cov[s.enumKey(a, key, o.TF)] {
			return o, true
		}
		if again == nil && s.armLeft(a, key, o.TF) {
			again = &o
		}
	}
	if again != nil {
		return *again, true
	}
	return enumOption{}, false
}

// typedArmAttrs returns the attributes that the arm of a typedArms type value has, with the validators
// that run for the arm. The merged attributes themselves hold none, because another arm can allow
// other values for the same field.
func typedArmAttrs(info *typedInfo, value string) []*tfAttr {
	fields := info.fields(value)
	var out []*tfAttr
	for _, c := range info.Attrs {
		if fields[c.Name] {
			out = append(out, withChecks(c, info.Checked[value][c.Name]))
		}
	}
	return out
}

// parentKey returns the key of the object that holds the attribute.
func parentKey(a *tfAttr, key string) string {
	return strings.TrimSuffix(strings.TrimSuffix(key, a.Name), ".")
}

// armLeft reports whether the arm that the type value of a typedArms attribute names has an enum
// value or an arm below it that no config sets yet.
func (s *accSynth) armLeft(a *tfAttr, key, value string) bool {
	if a.Typed == nil {
		return false
	}
	parent := parentKey(a, key)
	for _, c := range typedArmAttrs(a.Typed, value) {
		if s.gain(c, joinPath(parent, c.Name)) > 0 {
			return true
		}
	}
	return false
}

// sweepValue returns the value that a step of the sweep sets in an enum attribute, and marks it as
// set. It reports false when the attribute is no enum, or has no value left to set: the step then
// keeps the value of the full config.
func (s *accSynth) sweepValue(a *tfAttr, key string) (string, bool) {
	if !s.sweeping {
		return "", false
	}
	o, ok := s.uncovered(a, key)
	if !ok {
		return "", false
	}
	s.cov[s.enumKey(a, key, o.TF)] = true
	return o.TF, true
}

// noteValue records the value that a config set in an enum attribute.
func (s *accSynth) noteValue(a *tfAttr, key, tf string) {
	if s.cov != nil && len(choices(a)) != 0 {
		s.cov[s.enumKey(a, key, tf)] = true
	}
}

// noteArm records the arm that a config set.
func (s *accSynth) noteArm(a *tfAttr, key string) {
	if s.cov != nil {
		s.cov[s.armKey(a, key)] = true
	}
}

// gain counts what the config sets new when it sets the attribute: the enum values below it that no
// config has set, one per enum attribute. A fixed value of the acceptance file and a left out
// attribute set nothing. An arm that the file or the resource keeps out of the sweep, and an attribute
// that no arm of a typedArms type has, are never set: what is below them gains nothing.
func (s *accSynth) gain(a *tfAttr, key string) int {
	if !s.include(a, key, accFull, false) {
		return 0
	}
	if _, _, fixed := s.fileValue(key); fixed {
		return 0
	}
	g := s.enumGain(a, key)
	below := key
	if a.Kind == "ListNested" || a.Kind == "SetNested" {
		below = key + "[]"
	}
	taken := s.requiredArms(a.Attributes, below, accFull, false)
	never := s.neverSetInArms(a.Attributes)
	for _, c := range a.Attributes {
		childKey := joinPath(below, c.Name)
		if never[c.Name] || s.leftOutArm(c, taken) {
			continue // no config sets it, so what is below it gains nothing
		}
		g += s.gain(c, childKey)
		if !taken[c.OneOfGroup] && s.armToSweep(c, childKey) && !s.cov[s.armKey(c, childKey)] {
			g += sweepArmWeight // an arm below that no config has set outweighs the enum values
		}
	}
	return g + s.foldGain(a.Attributes, below)
}

// enumGain is 1 when the attribute holds enum values that no config has set, else 0. In the
// all-values steps it is also 1 for a list that no config has set with all its values.
func (s *accSynth) enumGain(a *tfAttr, key string) int {
	if s.allValuesLeft(a, key) {
		return 1
	}
	if len(choices(a)) != 0 && (a.Kind == "String" || a.Kind == "List" || a.Kind == "Set") {
		if _, ok := s.uncovered(a, key); ok {
			return 1
		}
	}
	return 0
}

// leftOutArm reports whether a is an optional arm of a oneOf group that no config sets: another arm of
// the group is required, the file skips it, or the resource refuses it.
func (s *accSynth) leftOutArm(a *tfAttr, taken map[string]bool) bool {
	return a.OneOfGroup != "" && !a.Required && (taken[a.OneOfGroup] || s.skippedArm(a) || refused(a))
}

// armToSweep reports whether the sweep sets the attribute as an arm of a oneOf group: it is an arm
// that the config includes, that the file and the resource leave in, and that the test can make.
func (s *accSynth) armToSweep(a *tfAttr, key string) bool {
	return a.OneOfGroup != "" && !a.Required && s.include(a, key, accFull, false) && !s.skippedArm(a) && !refused(a) && s.canMake(a, key, accFull)
}

// armPicks chooses the arm of each oneOf group of the attributes for a step of the sweep. A group
// takes the arm with the most gain. Without a gain, or without a sweep, it is left out of the map:
// the first arm that the config includes is taken, as in the full config.
func (s *accSynth) armPicks(attrs []*tfAttr, key string, mode accMode, top bool) map[string]*tfAttr {
	if !s.sweeping {
		return nil
	}
	picks := map[string]*tfAttr{}
	best := map[string]int{}
	taken := s.requiredArms(attrs, key, mode, top)
	for _, a := range attrs {
		attrKey := joinPath(key, a.Name)
		if a.OneOfGroup == "" || a.Required || taken[a.OneOfGroup] || !s.include(a, attrKey, mode, top) || s.skippedArm(a) || refused(a) || !s.canMake(a, attrKey, mode) {
			continue
		}
		g := s.gain(a, attrKey) + s.gatedGain(a)
		if !s.cov[s.armKey(a, attrKey)] {
			g += sweepArmWeight
		}
		if g > best[a.OneOfGroup] {
			best[a.OneOfGroup], picks[a.OneOfGroup] = g, a
		}
	}
	return picks
}

// canMake reports whether the test can make a value for the arm: a made-up value needs a kind of
// attribute that the generator supports. An arm that it cannot make stays out of the sweep, and
// sweepSteps reports it, so that a person lists it in skipChoices or sets its values in the file.
func (s *accSynth) canMake(a *tfAttr, key string, mode accMode) bool {
	id := armCoverKey(a)
	if err, ok := s.armBuilds[id]; ok {
		return err == nil
	}
	cov, extra := s.cov, s.extra
	s.cov = maps.Clone(cov) // the trial sets nothing
	s.trial++
	_, _, err := s.makeValue(a, "trial", key, mode)
	s.trial--
	s.cov, s.extra = cov, extra
	if s.armBuilds == nil {
		s.armBuilds = map[string]error{}
	}
	s.armBuilds[id] = err
	return err == nil
}

// maxStepCopies is the most copies of the resource that a step holds. A resource with a oneOf group
// at its top level (an alert has one arm for each type) sets one arm in a copy, so a step with
// copies sets many arms at once, and Terraform applies the copies together.
const maxStepCopies = 10

// sweepCopies makes the config of one step: a copy of the resource, and another while the next one
// sets a value or an arm that no config has set. A singleton has one copy, because the API holds
// one resource of it. The copies differ in their top-level strings: the name ends with the number
// of the copy.
func (s *accSynth) sweepCopies(res *tfResource) (string, []accCheck, error) {
	limit := maxStepCopies
	if s.file.StepCopies > 0 {
		limit = min(limit, s.file.StepCopies)
	}
	if res.CRUD.Singleton {
		limit = 1
	}
	var blocks []string
	var checks []accCheck
	s.stepNo++
	fixedNow := map[int]bool{}
	defer func() { s.prevFixed = fixedNow }()
	for n := 0; n < limit; n++ {
		before := len(s.cov)
		s.extra, s.element = 0, n
		s.usedFixedArm = false
		body, copyChecks, err := s.attrs(res.Attributes, "", "", accFull, true)
		s.element = 0
		if err != nil {
			return "", nil, fmt.Errorf("acceptance test: %w", err)
		}
		if len(s.cov) == before {
			break // this copy sets nothing new
		}
		fixedNow[n] = s.usedFixedArm
		number := s.copyNumber(n, s.usedFixedArm)
		name := "test"
		if number > 1 {
			name = "test_" + strconv.Itoa(number)
		}
		blocks = append(blocks, namedResourceBlock("coralogix_"+res.CRUD.TypeName, name, body))
		for _, c := range copyChecks {
			c.Copy = number
			checks = append(checks, c)
		}
	}
	return strings.Join(blocks, "\n\n"), checks, nil
}

// sweepSteps makes the configs that follow the full config in the values-and-choices subtest. The
// full config has set its values and arms already (s.cov).
func (s *accSynth) sweepSteps(res *tfResource) ([]*accStep, error) {
	if err := s.checkSkipLists(res.Attributes); err != nil {
		return nil, err
	}
	s.sweeping = true
	defer func() { s.sweeping = false }()
	var steps []*accStep
	for len(steps) < maxSweepSteps {
		before := len(s.cov)
		config, checks, err := s.sweepCopies(res)
		if err != nil {
			return nil, err
		}
		if len(s.cov) == before {
			if err := s.unmadeArms(); err != nil {
				return steps, err
			}
			return steps, s.leftOut(res.Attributes)
		}
		steps = append(steps, &accStep{N: len(steps) + 1, Config: config, Checks: checks})
	}
	return nil, fmt.Errorf("acceptance test: the values-and-choices sweep did not end after %d steps", maxSweepSteps)
}

// schemaChoices are the enums and the oneOf arms of a schema, by name, for the checks of the skip
// lists and of firstChoices.
type schemaChoices struct {
	enums   map[string]map[string]bool   // enum component -> accepted API value
	arms    map[string]map[string]bool   // component -> arm
	armKeys map[string]map[string]string // component -> arm -> the path of the arm attribute, "" when refused
}

// collectChoices walks the attributes for the enums and the optional oneOf arms that they hold.
func collectChoices(attrs []*tfAttr) schemaChoices {
	c := schemaChoices{enums: map[string]map[string]bool{}, arms: map[string]map[string]bool{}, armKeys: map[string]map[string]string{}}
	var walk func(attrs []*tfAttr, key string)
	walk = func(attrs []*tfAttr, key string) {
		for _, a := range attrs {
			if a.EnumSchema != "" {
				if c.enums[a.EnumSchema] == nil {
					c.enums[a.EnumSchema] = map[string]bool{}
				}
				for _, o := range choices(a) {
					c.enums[a.EnumSchema][o.API] = true
				}
			}
			if a.OneOfGroup != "" && !a.Required {
				c.addArm(a, joinPath(key, a.Name))
			}
			walk(a.Attributes, joinPath(key, a.Name))
		}
	}
	walk(attrs, "")
	return c
}

func (c schemaChoices) addArm(a *tfAttr, key string) {
	if c.arms[a.Component] == nil {
		c.arms[a.Component] = map[string]bool{}
		c.armKeys[a.Component] = map[string]string{}
	}
	c.arms[a.Component][a.Property] = true
	if refused(a) {
		key = ""
	}
	c.armKeys[a.Component][a.Property] = key
}

// checkSkipLists reports a skipValues, skipChoices, or firstChoices entry that names nothing in the
// schema, and a firstChoices arm that no config can take.
func (s *accSynth) checkSkipLists(attrs []*tfAttr) error {
	c := collectChoices(attrs)
	for _, name := range sortedStringKeys(s.file.SkipValues) {
		values, ok := c.enums[name]
		if !ok {
			return fmt.Errorf("%s: skipValues.%s: the schema has no enum %q. The enums: %s", acceptance.FileName, name, name, strings.Join(sortedStringKeys(c.enums), ", "))
		}
		for _, v := range s.file.SkipValues[name].Values {
			if !values[v] {
				return fmt.Errorf("%s: skipValues.%s: the enum has no accepted value %s", acceptance.FileName, name, strconv.Quote(v))
			}
		}
	}
	for _, name := range sortedStringKeys(s.file.SkipChoices) {
		props, ok := c.arms[name]
		if !ok {
			return fmt.Errorf("%s: skipChoices.%s: the schema has no oneOf group in the component %q. The components with one: %s", acceptance.FileName, name, name, strings.Join(sortedStringKeys(c.arms), ", "))
		}
		for _, choice := range s.file.SkipChoices[name].Choices {
			if !props[choice] {
				return fmt.Errorf("%s: skipChoices.%s: the component has no oneOf arm %s", acceptance.FileName, name, strconv.Quote(choice))
			}
		}
	}
	return s.checkFirstChoices(c)
}

// checkFirstChoices reports a firstChoices entry that names no group or no arm, an arm that
// skipChoices skips too, and an arm that the file skips or the resource refuses.
func (s *accSynth) checkFirstChoices(c schemaChoices) error {
	for _, name := range sortedStringKeys(s.file.FirstChoices) {
		choice := s.file.FirstChoices[name]
		props, ok := c.arms[name]
		if !ok {
			return fmt.Errorf("%s: firstChoices.%s: the schema has no oneOf group in the component %q. The components with one: %s", acceptance.FileName, name, name, strings.Join(sortedStringKeys(c.arms), ", "))
		}
		if !props[choice] {
			return fmt.Errorf("%s: firstChoices.%s: the component has no oneOf arm %s", acceptance.FileName, name, strconv.Quote(choice))
		}
		if slices.Contains(s.file.SkipChoices[name].Choices, choice) {
			return fmt.Errorf("%s: firstChoices.%s: the arm %s is in skipChoices too: the configs take it, so the test sets it", acceptance.FileName, name, strconv.Quote(choice))
		}
		if key := c.armKeys[name][choice]; key == "" || slices.Contains(s.file.Skip, key) {
			return fmt.Errorf("%s: firstChoices.%s: no config can take the arm %s: the file skips it, or the resource refuses it", acceptance.FileName, name, strconv.Quote(choice))
		}
	}
	return nil
}

func sortedStringKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

// unmadeArms reports the arms that the test cannot make a value for and that no skipChoices entry
// names. Each message says what the generator could not make.
func (s *accSynth) unmadeArms() error {
	var lines []string
	for _, id := range sortedStringKeys(s.armBuilds) {
		if err := s.armBuilds[id]; err != nil {
			_, component, property := splitArmKey(id)
			lines = append(lines, fmt.Sprintf("  %s: %s (%v)", component, property, err))
		}
	}
	if len(lines) == 0 {
		return nil
	}
	return fmt.Errorf("acceptance test: the values-and-choices subtest cannot make a value for %d oneOf arms. For each, add the arm to skipChoices in %s with a reason, or set the values that it needs in values:\n%s", len(lines), acceptance.FileName, strings.Join(lines, "\n"))
}

// leftOut fails when the sweep ended and an arm or an enum value that the API accepts is still in no
// config. A value that the file fixes in values, skips in skipValues or skipChoices, or leaves out
// with skip is the choice of the file. Anything else is a hole: a new arm or value would be in no
// test, and nobody would see it.
func (s *accSynth) leftOut(attrs []*tfAttr) error {
	lines := s.leftOutBelow(attrs, "")
	if len(lines) == 0 {
		return nil
	}
	slices.Sort(lines)
	lines = slices.Compact(lines)
	const shown = 40
	more := ""
	if len(lines) > shown {
		more = fmt.Sprintf("\n  and %d more", len(lines)-shown)
		lines = lines[:shown]
	}
	return fmt.Errorf("acceptance test: the values-and-choices subtest sets none of %d arms or values that the API accepts. For each, add it to skipChoices or skipValues in %s with a reason, or change the file so that the sweep reaches it:\n%s%s", len(lines), acceptance.FileName, strings.Join(lines, "\n"), more)
}

// leftOutBelow describes what the sweep did not set in the attributes and below them.
func (s *accSynth) leftOutBelow(attrs []*tfAttr, key string) []string {
	var lines []string
	taken := s.requiredArms(attrs, key, accFull, false)
	never := s.neverSetInArms(attrs)
	for _, a := range attrs {
		attrKey := joinPath(key, a.Name)
		if never[a.Name] {
			continue // no arm of the type sets it, so no config can set what is below it
		}
		if _, _, fixed := s.fileValue(attrKey); fixed || !s.include(a, attrKey, accFull, false) {
			continue // the file writes the value and what is below it, or the config leaves it out
		}
		if s.outOfSweep(a, attrKey, taken) {
			continue // the sweep never sets this arm, so nothing below it is left out
		}
		lines = append(lines, s.leftOutHere(a, attrKey)...)
		below := attrKey
		if a.Kind == "ListNested" || a.Kind == "SetNested" {
			below = attrKey + "[]"
		}
		lines = append(lines, s.leftOutBelow(a.Attributes, below)...)
		lines = append(lines, s.leftOutInArms(a, attrKey)...)
	}
	return lines
}

// neverSetInArms returns the names of the merged attributes of a typedArms object that no arm of its
// type sets in a config. A rule that wants exactly one of some attributes keeps the first, so the
// others are in no config. What is below such an attribute is set by no config either, so it counts
// for no gain: the sweep would pick the same arm for ever, hoping to reach it.
func (s *accSynth) neverSetInArms(attrs []*tfAttr) map[string]bool {
	i := slices.IndexFunc(attrs, func(a *tfAttr) bool { return a.Typed != nil })
	if i < 0 {
		return nil
	}
	typed := attrs[i]
	reached := map[string]bool{}
	for _, o := range choices(typed) {
		if !s.skippedValue(typed, o) {
			maps.Copy(reached, typed.Typed.fields(o.TF))
		}
	}
	never := map[string]bool{}
	for _, c := range typed.Typed.Attrs {
		if !reached[c.Name] {
			never[c.Name] = true
		}
	}
	return never
}

// leftOutInArms describes what the sweep did not set in the arms of a typedArms attribute. The
// merged attributes of its arms hold no validators, so each arm is checked with its own.
func (s *accSynth) leftOutInArms(a *tfAttr, attrKey string) []string {
	if a.Typed == nil {
		return nil
	}
	var lines []string
	parent := parentKey(a, attrKey)
	for _, o := range choices(a) {
		if s.skippedValue(a, o) {
			continue
		}
		for _, line := range s.leftOutBelow(typedArmAttrs(a.Typed, o.TF), parent) {
			lines = append(lines, line+fmt.Sprintf(" (for %s %q)", attrKey, o.TF))
		}
	}
	return lines
}

// outOfSweep reports whether the sweep never sets the arm: a required arm owns its group, or the file
// skips the arm, or the resource refuses it, or the test cannot make it.
func (s *accSynth) outOfSweep(a *tfAttr, attrKey string, taken map[string]bool) bool {
	return a.OneOfGroup != "" && !a.Required && (taken[a.OneOfGroup] || s.skippedArm(a) || refused(a) || !s.canMake(a, attrKey, accFull))
}

// leftOutHere describes the arm and the enum values of one attribute that the sweep did not set.
func (s *accSynth) leftOutHere(a *tfAttr, attrKey string) []string {
	var lines []string
	if a.OneOfGroup != "" && !a.Required && !s.cov[s.armKey(a, attrKey)] {
		lines = append(lines, fmt.Sprintf("  the oneOf arm %s (component %s, arm %s)", attrKey, a.Component, a.Property))
	}
	if len(choices(a)) != 0 && slices.Contains([]string{"String", "List", "Set"}, a.Kind) {
		for _, o := range choices(a) {
			if !s.cov[s.enumKey(a, attrKey, o.TF)] && !s.skippedValue(a, o) {
				lines = append(lines, fmt.Sprintf("  the value %q of %s", o.TF, attrKey))
			}
		}
	}
	return lines
}

func splitArmKey(id string) (kind, component, property string) {
	parts := strings.SplitN(id, "\x00", 3)
	for len(parts) < 3 {
		parts = append(parts, "")
	}
	return parts[0], parts[1], parts[2]
}

// maxSweepElements is the most elements that a step puts in one list or set. A step with many
// elements covers many arms at once, and a longer list needs more from the API than the test can
// know.
const maxSweepElements = 12

// maxStepElements is the most elements after the first that a whole step adds to its lists. The
// lists of a resource can hold lists (sections, rows, widgets), so a limit for each list alone would
// multiply.
const maxStepElements = 20

// sweepElements makes the list or set of objects of a sweep step. It makes an element, and another
// while the next one sets a value or an arm that no config has set. A list of widgets then holds a
// widget of each kind in one step. The list has at most as many elements as its size validators allow.
func (s *accSynth) sweepElements(a *tfAttr, tfPath, key string, mode accMode) (string, []accCheck, error) {
	if err := checkOneElement(a); err != nil {
		return "", nil, err
	}
	limit := min(maxSweepElements, sizeCap(a), s.distinctLimit(key))
	if n, ok := s.file.MaxElements[key]; ok {
		limit = min(limit, n)
	}
	outer := s.element
	defer func() { s.element = outer }()
	var elements []string
	var checks []accCheck
	for n := 0; n < limit; n++ {
		s.element = n
		before := len(s.cov)
		snapshot, arms, extra := maps.Clone(s.cov), maps.Clone(s.armsTaken), s.extra
		path := tfPath + "." + strconv.Itoa(n)
		if a.Kind == "SetNested" {
			path = tfPath + ".*" // the position of a set element is not known: the check finds it by its values
		}
		body, c, err := s.attrs(a.Attributes, path, key+"[]", mode, false)
		if err != nil {
			return "", nil, err
		}
		if n > 0 && (len(s.cov) == before || s.extra >= maxStepElements) {
			// This element sets nothing new, or the step has enough elements. Its HCL is dropped, so
			// what it marked as set (also in the lists below it) goes back: a later step sets it. So do
			// the arms that it took, which onlyWithChoices reads.
			restoreCoverage(s.cov, snapshot)
			s.armsTaken, s.extra = arms, extra
			break
		}
		if n > 0 {
			s.extra++
		}
		elements = append(elements, indentLines(objectHCL(body)+","))
		switch {
		case a.Kind != "SetNested":
			checks = append(checks, c...)
		case s.perPath:
			// A released resource keeps the checks of its committed tests.
			checks = append(checks, setElementCheck(path, c)...)
		}
	}
	checks = append([]accCheck{{Path: tfPath + ".#", Value: strconv.Itoa(len(elements))}}, checks...)
	return "[\n" + strings.Join(elements, "\n") + "\n]", checks, nil
}

// restoreCoverage takes from cov what it holds and the snapshot does not.
func restoreCoverage(cov, snapshot map[string]bool) {
	for key := range cov {
		if !snapshot[key] {
			delete(cov, key)
		}
	}
}

// sizeCap returns the most elements that the size validators of a collection allow.
func sizeCap(a *tfAttr) int {
	limit := math.MaxInt
	for _, v := range a.Validators {
		m := sizeCall.FindStringSubmatch(v)
		if m == nil {
			continue
		}
		var bounds []int
		for _, arg := range strings.Split(m[2], ",") {
			n, err := strconv.Atoi(strings.TrimSpace(arg))
			if err != nil {
				return 1
			}
			bounds = append(bounds, n)
		}
		switch {
		case m[1] == "SizeAtMost" && len(bounds) == 1:
			limit = min(limit, bounds[0])
		case m[1] == "SizeBetween" && len(bounds) == 2:
			limit = min(limit, bounds[1])
		}
	}
	return limit
}

// numbered puts the number of the element at the end of a made-up string of a sweep step, when the
// string stays inside its length limits and has no pattern to match.
func (s *accSynth) numbered(a *tfAttr, hcl, state string) (string, string) {
	if !s.sweeping || s.element == 0 || len(enumSpellings(a)) != 0 || patternOf(a) != nil || a.CustomType != "" {
		return hcl, state
	}
	_, high := lengthRange(a)
	next := state + "-" + strconv.Itoa(s.element+1)
	if high > 0 && len(next) > high {
		return hcl, state
	}
	return strconv.Quote(next), next
}
