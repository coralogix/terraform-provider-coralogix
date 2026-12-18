package generator

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/coralogix/terraform-provider-coralogix/tools/iac-codegen/internal/acceptance"
)

// distinctPlan holds the paths of the distinct key of the acceptance file, by the list that holds
// each field. A path names a scalar field below the items of a list, and the items of that list
// take other values of it.
type distinctPlan struct {
	// lists maps the path of a list to the paths of its fields.
	lists map[string][]string
	// fields maps the path of a field to the attribute and the path of its list.
	fields map[string]distinctField
}

type distinctField struct {
	attr *tfAttr
	list string
	// plain holds the values of a plain string field, from distinctValues. It is nil for an enum or an integer.
	plain []string
}

// distinctScope holds the values that the items of one list instance have taken, by field path.
type distinctScope struct{ used map[string]map[string]bool }

// newDistinctPlan reads the distinct paths against the schema. Each error names the line of the
// file and the fix.
func newDistinctPlan(res *tfResource, file *acceptance.File) (*distinctPlan, error) {
	plan := &distinctPlan{lists: map[string][]string{}, fields: map[string]distinctField{}}
	for i, path := range file.Distinct {
		where := fmt.Sprintf("%s: distinct[%d] %q", acceptance.FileName, i, path)
		field, list, listAttr, err := resolveDistinct(res.Attributes, path)
		if err != nil {
			return nil, fmt.Errorf("%s %w", where, err)
		}
		if slices.Contains(file.Skip, path) {
			return nil, fmt.Errorf("%s is also in skip, which leaves it out of every config. Fix: remove one of the two lines", where)
		}
		plain, err := plainDistinctValues(field, file.DistinctValues[path], where)
		if err != nil {
			return nil, err
		}
		have := len(distinctFieldValues(distinctField{attr: field, plain: plain}, nil))
		if have == 0 {
			return nil, fmt.Errorf("%s: the field has no usable value. Fix: check its range, or remove the line", where)
		}
		if need := minItems(listAttr); have < need {
			return nil, fmt.Errorf("%s: the list %s needs at least %d items, and the field has %d usable values. Fix: use a field with more values, or remove the line", where, list, need, have)
		}
		plan.lists[list] = append(plan.lists[list], path)
		plan.fields[path] = distinctField{attr: field, list: list, plain: plain}
	}
	return plan, nil
}

// plainDistinctValues returns the distinctValues list of a field. A plain string needs a list with at
// least as many values as a step puts items in a list. An enum or an integer takes none.
func plainDistinctValues(field *tfAttr, values []string, where string) ([]string, error) {
	if !plainStringField(field) {
		if len(values) != 0 {
			return nil, fmt.Errorf("%s: distinctValues also names it, but its values come from the schema. Fix: remove the distinctValues entry", where)
		}
		return nil, nil
	}
	if len(values) == 0 {
		return nil, fmt.Errorf("%s: the field is a plain string, not an enum or an integer, so its values are not in the schema. Fix: add distinctValues with at least %d values for it", where, maxSweepElements)
	}
	if len(values) < maxSweepElements {
		return nil, fmt.Errorf("%s: distinctValues has %d values. Fix: give at least %d, so that a list never runs out of values when an enum of the item gains values", where, len(values), maxSweepElements)
	}
	return values, nil
}

// plainStringField says that the field is a string with no enum.
func plainStringField(a *tfAttr) bool {
	return a.Kind == "String" && len(enumSpellings(a)) == 0
}

// resolveDistinct walks the path down the schema. It returns the field, the path of the list that
// holds its items, and the list.
func resolveDistinct(attrs []*tfAttr, path string) (field *tfAttr, list string, listAttr *tfAttr, err error) {
	segments := strings.Split(path, ".")
	for i, segment := range segments {
		name, isList := strings.CutSuffix(segment, "[]")
		a := attrByName(attrs, name)
		if a == nil {
			return nil, "", nil, fmt.Errorf("names no attribute: there is no %q at that place. Fix: write the path of an attribute of the resource, as in values", name)
		}
		last := i == len(segments)-1
		if err := checkDistinctSegment(a, isList, last); err != nil {
			return nil, "", nil, err
		}
		if isList {
			list = strings.TrimSuffix(strings.Join(segments[:i+1], "."), "[]")
			listAttr = a
		}
		if last {
			field = a
			break
		}
		attrs = a.Attributes
	}
	if listAttr == nil {
		return nil, "", nil, fmt.Errorf("is not below the items of a list or set. Fix: the key gives the items of a list other values of a field, so write a path with [] such as rules[].order")
	}
	if err := checkDistinctField(field); err != nil {
		return nil, "", nil, err
	}
	return field, list, listAttr, nil
}

// checkDistinctSegment checks one step of the path.
func checkDistinctSegment(a *tfAttr, isList, last bool) error {
	collection := a.Kind == "ListNested" || a.Kind == "SetNested"
	switch {
	case isList && !collection:
		return fmt.Errorf("writes [] after %q, which is not a list or set of objects. Fix: remove the [] or use the right path", a.Name)
	case !isList && !last && collection:
		return fmt.Errorf("goes below the list %q without []. Fix: write %s[]", a.Name, a.Name)
	case !isList && !last && a.Kind == "MapNested":
		return fmt.Errorf("goes below the map %q. Fix: the key works for the items of a list or set, not of a map", a.Name)
	case !last && len(a.Attributes) == 0:
		return fmt.Errorf("names no attribute: %q has no attributes below it. Fix: write the path of an attribute of the resource", a.Name)
	}
	return nil
}

// checkDistinctField checks the last attribute of the path.
func checkDistinctField(field *tfAttr) error {
	switch {
	case slices.Contains([]string{"ListNested", "SetNested", "SingleNested", "MapNested"}, field.Kind):
		return fmt.Errorf("names an object, not a field. Fix: name a string, an enum, or an integer field below it")
	case !field.Required && !field.Optional:
		return fmt.Errorf("names a field that the server sets: a config cannot set it. Fix: name a field that a user can set")
	case !distinctKind(field):
		return fmt.Errorf("names a field that is not a string, an enum or an integer. Fix: the key gives the items other values of a string, an enum, or an integer field only")
	}
	return nil
}

func attrByName(attrs []*tfAttr, name string) *tfAttr {
	for _, a := range attrs {
		if a.Name == name {
			return a
		}
	}
	return nil
}

// distinctKind says that the field is a string, an enum, or an integer.
func distinctKind(a *tfAttr) bool {
	switch a.Kind {
	case "String", "Int64", "Int32":
		return true
	}
	return false
}

// minItems is the least number of items that the size validators of a list require.
func minItems(a *tfAttr) int {
	least := 0
	for _, v := range a.Validators {
		m := sizeCall.FindStringSubmatch(v)
		if m == nil {
			continue
		}
		first, err := strconv.Atoi(strings.TrimSpace(strings.Split(m[2], ",")[0]))
		if err == nil && m[1] != "SizeAtMost" {
			least = max(least, first)
		}
	}
	return least
}

// distinctFieldValues returns the values that the items of a list can take for a distinct field. For a
// plain string they are the values of distinctValues, in the given order. Otherwise they come from
// the schema.
func distinctFieldValues(f distinctField, s *accSynth) []string {
	if f.plain != nil {
		return f.plain
	}
	return distinctValueNames(f.attr, s)
}

// distinctValueNames returns the values that the items of a list can take, in contract order. For an
// enum these are the Terraform spellings that the file does not skip, with the zero value
// "unspecified" last. For an integer they are the numbers from the minimum (or 1)
// up to the maximum, at most as many as a sweep puts in a list.
func distinctValueNames(a *tfAttr, s *accSynth) []string {
	if a.Kind != "String" {
		low, high := numberRange(a)
		first := int64(1)
		if !math.IsInf(low, -1) {
			first = int64(math.Ceil(low))
		} else if float64(first) > high {
			first = int64(math.Floor(high)) // no minimum, and a maximum below 1: start at the maximum
		}
		var out []string
		for n := first; len(out) < maxSweepElements && float64(n) <= high; n++ {
			out = append(out, strconv.FormatInt(n, 10))
		}
		return out
	}
	var values []string
	if all := choices(a); len(all) != 0 {
		for _, o := range all {
			if s == nil && untestableValue(a, o.TF) || s != nil && s.skippedValue(a, o) {
				continue
			}
			values = append(values, o.TF)
		}
	} else {
		for _, v := range enumSpellings(a) {
			if !untestableValue(a, v) {
				values = append(values, v)
			}
		}
	}
	// The zero value goes last: the API can refuse it, so an item takes it only when no other is left.
	slices.SortStableFunc(values, func(x, y string) int { return boolInt(x == "unspecified") - boolInt(y == "unspecified") })
	return values
}

// openDistinct opens the scope of one list instance, when a distinct path is below the list. The
// returned function closes it; it is nil when no path is below the list.
func (s *accSynth) openDistinct(list string) func() {
	if s.distinct == nil || len(s.distinct.lists[list]) == 0 {
		return nil
	}
	if s.distinctScopes == nil {
		s.distinctScopes = map[string]*distinctScope{}
	}
	previous, had := s.distinctScopes[list]
	s.distinctScopes[list] = &distinctScope{used: map[string]map[string]bool{}}
	return func() {
		if had {
			s.distinctScopes[list] = previous
		} else {
			delete(s.distinctScopes, list)
		}
	}
}

// distinctLimit is the most items that the values of the distinct fields of the list allow.
func (s *accSynth) distinctLimit(list string) int {
	limit := math.MaxInt
	if s.distinct != nil {
		for _, path := range s.distinct.lists[list] {
			limit = min(limit, len(distinctFieldValues(s.distinct.fields[path], s)))
		}
	}
	return limit
}

// distinctValue makes the value of a field that the distinct key names: a value that no earlier item
// of the list took. A sweep takes a value that no config has set first. ok is false for another field.
func (s *accSynth) distinctValue(a *tfAttr, tfPath, key string) (hcl string, checks []accCheck, ok bool, err error) {
	field, found := s.distinct.fieldAt(key)
	if !found {
		return "", nil, false, nil
	}
	scope := s.distinctScopes[field.list]
	if scope == nil {
		return "", nil, false, nil
	}
	if s.isPinned(key) {
		return "", nil, true, fmt.Errorf("a requires knob fixes the value of %s, so the items of %s cannot take other values. Fix: remove the distinct line", key, field.list)
	}
	if s.trial == 0 {
		if s.distinctSeen == nil {
			s.distinctSeen = map[string]bool{}
		}
		s.distinctSeen[key] = true
	}
	used := scope.used[key]
	if used == nil {
		used = map[string]bool{}
		scope.used[key] = used
	}
	var free []string
	for _, v := range distinctFieldValues(field, s) {
		if !used[v] {
			free = append(free, v)
		}
	}
	if len(free) == 0 {
		return "", nil, true, fmt.Errorf("the list %s has more items than %s has usable values", field.list, key)
	}
	chosen := free[0]
	if a.Kind == "String" {
		if s.sweeping {
			for _, v := range free {
				if !s.cov[s.enumKey(a, key, v)] {
					chosen = v
					break
				}
			}
		}
		s.noteValue(a, key, chosen)
		hcl = strconv.Quote(chosen)
	} else {
		hcl = chosen
	}
	if s.trial == 0 {
		used[chosen] = true
	}
	return hcl, []accCheck{{Path: tfPath, Value: chosen}}, true, nil
}

func (p *distinctPlan) fieldAt(key string) (distinctField, bool) {
	if p == nil {
		return distinctField{}, false
	}
	f, ok := p.fields[key]
	return f, ok
}

// checkDistinctUsed fails when a distinct path was never set by any config: its list or an object above
// it is left out, so the line would do nothing.
func (s *accSynth) checkDistinctUsed() error {
	if s.distinct == nil {
		return nil
	}
	for _, path := range s.file.Distinct {
		if !s.distinctSeen[path] {
			return fmt.Errorf("%s: distinct %q is not set by any config: the list or an object above it is left out, or a values line fixes it. Fix: remove the line, or leave the list in the configs", acceptance.FileName, path)
		}
	}
	return nil
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// readDistinct reads the distinct paths of the file against the schema.
func (s *accSynth) readDistinct(res *tfResource) error {
	if len(s.file.Distinct) == 0 {
		return nil
	}
	plan, err := newDistinctPlan(res, s.file)
	s.distinct = plan
	return err
}
