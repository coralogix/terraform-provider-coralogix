package generator

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
	"github.com/coralogix/terraform-provider-coralogix/tools/iac-codegen/internal/overrides"
)

// The knobs of openapiv3_field.iac (x-coralogix-iac) change only the generated acceptance test, never
// the Terraform schema. The iac module reads them into model.IaCHints. A line of the acceptance file
// for the same path always wins over a knob.
//
//	examples        the made-up value of the field; [1] is the update value (exampleOfHints)
//	required_by_api the minimal config sets the field (include)
//	conflicts_with  no config sets both fields; the sweep sets each in a config of its own (conflictLosers)
//	requires        a config that sets the field also sets the required sibling (forcedByRequires)
//	value_requires  a config that sets the enum field to a value also sets the siblings that the value
//	                requires, or no config uses the value (untestable): forceByValue, untestableValue
//	arm_fixed       an update cannot switch to or from the arm: a sweep step uses a new resource (sweepCopies)

// findIaCHints returns the knobs of the fields of the resource, keyed "<component>.<property>" like the
// examples (findExamples): the component of the field in the resource response. A field has the hints
// of the response, the Create request, or the Update request (Field.IaC), the first that has any.
func findIaCHints(r *model.Resource) map[string]*model.IaCHints {
	out := map[string]*model.IaCHints{}
	seen := map[*model.Type]bool{}
	var walk func(t *model.Type)
	walk = func(t *model.Type) {
		if t == nil || seen[t] {
			return
		}
		seen[t] = true
		walk(t.Elem)
		for _, f := range t.Fields {
			if h := f.IaC(); h != nil && t.Schema != "" {
				out[t.Schema+"."+f.Name] = h
			}
			walk(f.Type)
		}
	}
	for _, f := range r.Fields {
		if h := f.IaC(); h != nil {
			out[r.Name+"."+f.Name] = h
		}
		walk(f.Type)
	}
	return out
}

// markIaC gives each attribute the knobs of its API field. A knob example replaces the example of the
// contract. It runs after markExamples, so it wins.
func markIaC(attrs []*tfAttr, hints map[string]*model.IaCHints, file *overrides.File) {
	if len(hints) == 0 {
		return
	}
	for _, a := range attrs {
		if h, ok := hints[contractField(a, file)]; ok && !a.Extra {
			a.IaC = h
			if e := exampleOfHints(h.Examples); e != nil {
				a.Example = e
			}
		}
		markIaC(a.Attributes, hints, file)
	}
}

// exampleOfHints turns the `examples` knob into the example that the acceptance test uses. A scalar
// or an array of scalars is an example. An object (a map example) is not: mapExampleKey reads it.
// nil when the knob has no example, or one that is not a scalar or an array of scalars.
func exampleOfHints(values []any) *contractExample {
	var items []exampleItem
	for _, v := range values {
		switch v := v.(type) {
		case []any:
			item := exampleItem{Array: true}
			for _, e := range v {
				ev, ok := exampleScalar(e)
				if !ok {
					return nil
				}
				item.Values = append(item.Values, ev)
			}
			items = append(items, item)
		default:
			ev, ok := exampleScalar(v)
			if !ok {
				return nil
			}
			items = append(items, exampleItem{Values: []exampleValue{ev}})
		}
	}
	if len(items) == 0 {
		return nil
	}
	return &contractExample{Items: items}
}

// exampleScalar writes a JSON scalar as the text and the YAML tag that the examples of the contract use.
func exampleScalar(v any) (exampleValue, bool) {
	switch v := v.(type) {
	case string:
		return exampleValue{Text: v, Tag: "!!str"}, true
	case bool:
		return exampleValue{Text: strconv.FormatBool(v), Tag: "!!bool"}, true
	case int:
		return exampleValue{Text: strconv.Itoa(v), Tag: "!!int"}, true
	case uint64:
		return exampleValue{Text: strconv.FormatUint(v, 10), Tag: "!!int"}, true
	case float64:
		return exampleValue{Text: strconv.FormatFloat(v, 'g', -1, 64), Tag: "!!float"}, true
	}
	return exampleValue{}, false
}

var hclIdentifier = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_-]*$`)

// mapExampleKey returns the key that the config of the mode gives the one entry of a map, and its HCL
// form. The key is the first key of the object in `examples` ([1] for the updated config when it
// exists). Without such an example, or with a key that cannot be a plain path step, it is "key".
func mapExampleKey(a *tfAttr, mode accMode) (key, hcl string) {
	key, hcl = "key", "key"
	if a.IaC == nil || len(a.IaC.Examples) == 0 {
		return
	}
	example := a.IaC.Examples[0]
	if mode == accUpdated && len(a.IaC.Examples) > 1 {
		example = a.IaC.Examples[1]
	}
	object, ok := example.(map[string]any)
	if !ok || len(object) == 0 {
		return
	}
	first := slices.Sorted(maps.Keys(object))[0]
	if first == "" || strings.ContainsAny(first, ".*[]\"\\$%{}") {
		return
	}
	if hclIdentifier.MatchString(first) {
		return first, first
	}
	return first, strconv.Quote(first)
}

// requiredBy returns the sibling attribute of the hints' target: the attribute of the object whose
// API field (Property) is the name.
func sibling(attrs []*tfAttr, property string) *tfAttr {
	for _, a := range attrs {
		if a.Property == property {
			return a
		}
	}
	return nil
}

// conflictGroups returns, for each attribute of the object that has a conflicts_with knob, the
// attributes that it conflicts with. A knob names the other field, so the pair is symmetric.
func conflictPeers(attrs []*tfAttr) map[*tfAttr][]*tfAttr {
	peers := map[*tfAttr][]*tfAttr{}
	for _, a := range attrs {
		if a.IaC == nil {
			continue
		}
		for _, name := range a.IaC.ConflictsWith {
			b := sibling(attrs, name)
			if b == nil || b == a {
				continue
			}
			peers[a] = append(peers[a], b)
			peers[b] = append(peers[b], a)
		}
	}
	return peers
}

const conflictWeight = 1000

func conflictCoverKey(key string) string { return "conflict\x00" + key }

// conflictLosers returns the attributes that the config leaves out because a field that they conflict
// with is set. Of a group of fields that conflict, one is set. The full config takes the first that
// it includes. A step of the sweep takes the field that gives the most gain, and the field that no
// config has set yet comes first, so each field is in a config of its own.
func (s *accSynth) conflictLosers(attrs []*tfAttr, key string, mode accMode, top bool, selected map[*tfAttr]bool) map[*tfAttr]bool {
	peers := conflictPeers(attrs)
	if len(peers) == 0 {
		return nil
	}
	losers := map[*tfAttr]bool{}
	for _, group := range conflictComponents(attrs, peers) {
		// Only a field that the config sets can win or lose. An arm that the group of its oneOf does not
		// take is not set, so it must not hold back a field that it conflicts with.
		var candidates []*tfAttr
		requiredIn := false
		for _, a := range group {
			switch {
			case !selected[a]:
			case a.Required:
				requiredIn = true // a required field is always set: the fields that conflict with it never are
			default:
				candidates = append(candidates, a)
			}
		}
		if requiredIn {
			for _, a := range candidates {
				losers[a] = true
				s.excuse(joinPath(key, a.Name)) // no config can set it: it always conflicts with a required field
			}
			continue
		}
		if len(candidates) < 2 {
			continue
		}
		winner := candidates[0]
		if s.sweeping {
			// A field with nothing new to set leaves the step: a config may set none of the group,
			// and a field that is always set would hold back the enum values that its requires fix.
			winner = nil
			best := 0
			for _, a := range candidates {
				g := s.gain(a, joinPath(key, a.Name))
				if !s.cov[conflictCoverKey(joinPath(key, a.Name))] {
					g += conflictWeight
				}
				if g > best {
					best, winner = g, a
				}
			}
		}
		for _, a := range candidates {
			if a != winner {
				losers[a] = true
			}
		}
		if winner != nil && s.cov != nil && s.trial == 0 {
			s.cov[conflictCoverKey(joinPath(key, winner.Name))] = true
		}
	}
	return losers
}

// excuse says that no config can set the attribute, so checkAllSet does not ask for one.
func (s *accSynth) excuse(path string) {
	if s.excused != nil {
		s.excused[path] = true
	}
}

// forcedConflicts adds to losers the fields that conflict with a field that a requires knob forces:
// the requirement wins, because the API needs the forced field. It returns the fields that it added.
// The caller then collects the requirements again, since a loser no longer requires anything.
func forcedConflicts(attrs []*tfAttr, forced map[*tfAttr]requiredValue, losers map[*tfAttr]bool) []*tfAttr {
	var added []*tfAttr
	peers := conflictPeers(attrs)
	for _, a := range attrs { // in the order of the object, so the result does not depend on the map
		if _, isForced := forced[a]; !isForced {
			continue
		}
		for _, p := range peers[a] {
			if _, alsoForced := forced[p]; !p.Required && !losers[p] && !alsoForced {
				losers[p] = true
				added = append(added, p)
			}
		}
	}
	return added
}

// conflictComponents groups the attributes that conflict, directly or through another, in the order
// of the object.
func conflictComponents(attrs []*tfAttr, peers map[*tfAttr][]*tfAttr) [][]*tfAttr {
	seen := map[*tfAttr]bool{}
	var groups [][]*tfAttr
	for _, a := range attrs {
		if seen[a] || len(peers[a]) == 0 {
			continue
		}
		member := map[*tfAttr]bool{}
		var walk func(x *tfAttr)
		walk = func(x *tfAttr) {
			if member[x] {
				return
			}
			member[x], seen[x] = true, true
			for _, p := range peers[x] {
				walk(p)
			}
		}
		walk(a)
		var group []*tfAttr
		for _, x := range attrs {
			if member[x] {
				group = append(group, x)
			}
		}
		groups = append(groups, group)
	}
	return groups
}

// requiredValue is the attribute that a requires knob forces into the config, with the value it
// must have ("" Equals: any value).
type requiredValue struct {
	Equals    any
	HasEquals bool
}

// forcedByRequires returns the attributes of the object that a config sets because an included
// attribute requires them. Only one step is followed: a requirement of a forced attribute does not add
// another.
func (s *accSynth) forcedByRequires(attrs []*tfAttr, key string, mode accMode, top bool, losers map[*tfAttr]bool, picks map[string]*tfAttr) map[*tfAttr]requiredValue {
	forced := map[*tfAttr]requiredValue{} // never nil: forceByValue adds to it
	emitted := s.emittedAttrs(attrs, key, mode, top, losers, picks)
	for _, a := range attrs {
		if a.IaC == nil || len(a.IaC.Requires) == 0 || !emitted[a] {
			continue
		}
		for _, r := range a.IaC.Requires {
			forced = forceSibling(attrs, a, r, emitted, forced)
		}
	}
	return forced
}

// forceSibling adds the sibling that the requirement names to forced, when a config can set it. It
// returns the map, made when it was nil.
func forceSibling(attrs []*tfAttr, a *tfAttr, r model.IaCRequires, emitted map[*tfAttr]bool, forced map[*tfAttr]requiredValue) map[*tfAttr]requiredValue {
	b := sibling(attrs, r.Field)
	if b == nil || b == a || (!b.Required && !b.Optional) || refused(b) {
		return forced
	}
	if b.OneOfGroup != "" && !b.Required && !emitted[b] {
		return forced // an arm that the group does not take cannot be forced: the group has its arm already
	}
	if forced == nil {
		forced = map[*tfAttr]requiredValue{}
	}
	forced[b] = requiredValue{Equals: r.Equals, HasEquals: r.HasEquals}
	return forced
}

// emittedAttrs returns the attributes that the config of the object sets by its own rules, before the
// attributes that a requires knob forces: an included attribute that no conflict removes, and, of a
// oneOf group, only the arm that the config takes (the same choice as takeArm, without its effects). A
// requires knob of an arm that the config leaves out must not force anything.
func (s *accSynth) emittedAttrs(attrs []*tfAttr, key string, mode accMode, top bool, losers map[*tfAttr]bool, picks map[string]*tfAttr) map[*tfAttr]bool {
	armTaken := s.requiredArms(attrs, key, mode, top)
	out := map[*tfAttr]bool{}
	for _, a := range typedFirst(attrs) {
		if losers[a] || !s.include(a, joinPath(key, a.Name), mode, top) || s.sideOff(a, joinPath(key, a.Name)) {
			continue
		}
		if a.OneOfGroup != "" && !a.Required {
			if refused(a) || armTaken[a.OneOfGroup] {
				continue
			}
			if pick, ok := picks[a.OneOfGroup]; ok && pick != a {
				continue
			}
			armTaken[a.OneOfGroup] = true
		}
		out[a] = true
	}
	return out
}

// forcedLiteral writes the value of a requires knob for the attribute: the HCL, and the state text.
// An enum takes the Terraform value of the API value. ok is false when the attribute has no plain
// literal for the value; the config then makes up a value as for any other attribute.
func forcedLiteral(a *tfAttr, r requiredValue) (hcl, state string, ok bool) {
	if !r.HasEquals {
		return "", "", false
	}
	if len(choices(a)) != 0 {
		if api, isString := r.Equals.(string); isString {
			for _, o := range choices(a) {
				if o.API == api {
					return strconv.Quote(o.TF), o.TF, true
				}
			}
		}
		return "", "", false
	}
	v, ok := exampleScalar(r.Equals)
	if !ok {
		return "", "", false
	}
	return exampleLiteral(a.Kind, v)
}

// sweepsFixedArm says that the attribute is an arm that an update cannot switch to or from.
func fixedArm(a *tfAttr) bool { return a.IaC != nil && a.IaC.ArmFixed }

func (s *accSynth) noteFixedArm(a *tfAttr) {
	if fixedArm(a) && s.trial == 0 {
		s.usedFixedArm = true
	}
}

// copyNumber returns the number of the copy n (from 0) of a sweep step. A copy that sets a fixed arm,
// or that followed one, takes a number that no other step uses, so Terraform creates a new resource
// instead of an update that switches the arm.
func (s *accSynth) copyNumber(n int, fixedNow bool) int {
	if fixedNow || s.prevFixed[n] {
		return n + 1 + 10*s.stepNo
	}
	return n + 1
}

// valueRequiresOf returns the value_requires entry of the enum attribute for the API value, or nil.
func valueRequiresOf(a *tfAttr, api string) *model.IaCValueRequires {
	if a.IaC == nil {
		return nil
	}
	for i := range a.IaC.ValueRequires {
		if a.IaC.ValueRequires[i].Value == api {
			return &a.IaC.ValueRequires[i]
		}
	}
	return nil
}

// apiValue returns the API value of a Terraform value of the enum attribute.
func apiValue(a *tfAttr, tf string) string {
	for _, o := range choices(a) {
		if o.TF == tf {
			return o.API
		}
	}
	return tf
}

// untestableValue says that a value_requires knob marks the Terraform value as one that no test can
// use. No config sets it: not the sweep, and not the full or the update config.
func untestableValue(a *tfAttr, tf string) bool {
	e := valueRequiresOf(a, apiValue(a, tf))
	return e != nil && e.Untestable != ""
}

// valueFirst puts the attributes that have a value_requires knob first, after the type of a typedArms
// object: the config needs their value before it can force the siblings that the value requires. An
// attribute that another one of them requires goes after it, so a chain of enums (a requires b, b
// requires c) is made in the order of the chain. Without a chain, and when the chain is a cycle, the
// attributes keep their order. The other attributes keep their order too.
func valueFirst(attrs []*tfAttr) []*tfAttr {
	has := func(a *tfAttr) bool { return a.IaC != nil && len(a.IaC.ValueRequires) != 0 }
	if !slices.ContainsFunc(attrs, has) {
		return attrs
	}
	var head, tail []*tfAttr
	for _, a := range attrs {
		if has(a) && a.Typed == nil {
			head = append(head, a)
		} else {
			tail = append(tail, a)
		}
	}
	head = chainOrder(head)
	if len(tail) != 0 && tail[0].Typed != nil {
		return append(append([]*tfAttr{tail[0]}, head...), tail[1:]...)
	}
	return append(head, tail...)
}

// requiresSibling says that a value of the enum attribute requires the sibling.
func requiresSibling(a, b *tfAttr) bool {
	for _, e := range a.IaC.ValueRequires {
		for _, r := range e.Requires {
			if r.Field == b.Property {
				return true
			}
		}
	}
	return false
}

// chainOrder puts each attribute before the attributes that it requires. The rest of a cycle keeps
// its order: no order satisfies it.
func chainOrder(attrs []*tfAttr) []*tfAttr {
	remaining := slices.Clone(attrs)
	var out []*tfAttr
	for len(remaining) != 0 {
		i := slices.IndexFunc(remaining, func(b *tfAttr) bool {
			return !slices.ContainsFunc(remaining, func(a *tfAttr) bool { return a != b && requiresSibling(a, b) })
		})
		if i < 0 {
			return append(out, remaining...)
		}
		out = append(out, remaining[i])
		remaining = slices.Delete(remaining, i, i+1)
	}
	return out
}

// forceByValue adds to forced the siblings that the value of the enum attribute requires. hcl is the
// value that the config gave the attribute. Only one step is followed, as in forcedByRequires.
func (s *accSynth) forceByValue(attrs []*tfAttr, e *tfAttr, hcl, key string, mode accMode, top bool, losers map[*tfAttr]bool, picks map[string]*tfAttr, forced map[*tfAttr]requiredValue) {
	if e.IaC == nil || len(e.IaC.ValueRequires) == 0 {
		return
	}
	tf, err := strconv.Unquote(hcl)
	if err != nil {
		return // not a plain string: the value of a file line that holds an expression
	}
	entry := valueRequiresOf(e, apiValue(e, tf))
	if entry == nil || len(entry.Requires) == 0 {
		return
	}
	emitted := s.emittedAttrs(attrs, key, mode, top, losers, picks)
	for _, r := range entry.Requires {
		forceSibling(attrs, e, r, emitted, forced)
	}
	for _, a := range forcedConflicts(attrs, forced, losers) {
		s.excuse(joinPath(key, a.Name)) // a field that always loses to the field that a value requires
	}
}

// forcedValue makes the value that a requires knob gives the attribute: a plain literal, or an
// object or list that the knob states in JSON. ok is false when the config makes up the value.
func (s *accSynth) forcedValue(a *tfAttr, tfPath, key string, mode accMode, r requiredValue) (hcl string, checks []accCheck, ok bool, err error) {
	if hcl, state, ok := forcedLiteral(a, r); ok {
		return hcl, []accCheck{{Path: tfPath, Value: state}}, true, nil
	}
	if !r.HasEquals || !slices.Contains([]string{"SingleNested", "ListNested", "SetNested", "MapNested", "List", "Set", "Map"}, a.Kind) {
		return "", nil, false, nil
	}
	hcl, checks, err = s.jsonHCL(a, tfPath, key, mode, r.Equals)
	if err != nil {
		return "", nil, false, fmt.Errorf("the equals value of a requires knob: %w", err)
	}
	return hcl, checks, true, nil
}

// jsonHCL writes the HCL of a value that a knob states in JSON, for the attribute, and the checks of
// its state. The JSON names are API names: each is matched with the Property of an attribute. A value
// that the acceptance file states for the path wins over the knob, as it does for any attribute, and an
// enum value that the knob sets counts as set by this config (the sweep).
func (s *accSynth) jsonHCL(a *tfAttr, tfPath, key string, mode accMode, v any) (string, []accCheck, error) {
	if text, line, fixed := s.fileValue(key); fixed {
		hcl, checks := s.valueOfFile(a, tfPath, key, text, line, mode)
		return hcl, checks, nil
	}
	if slices.Contains([]string{"List", "Set", "Map"}, a.Kind) {
		return jsonCollectionHCL(a, tfPath, v)
	}
	if len(choices(a)) != 0 || len(a.Attributes) == 0 {
		hcl, state, ok := forcedLiteral(a, requiredValue{Equals: v, HasEquals: true})
		if !ok {
			return "", nil, fmt.Errorf("%s: %v is no value of a %s attribute", tfPath, v, a.Kind)
		}
		s.noteValue(a, key, state)
		if a.WriteOnly {
			return hcl, []accCheck{{Path: tfPath, Absent: true}}, nil
		}
		return hcl, []accCheck{{Path: tfPath, Value: state}}, nil
	}
	switch a.Kind {
	case "SingleNested":
		obj, ok := v.(map[string]any)
		if !ok {
			return "", nil, fmt.Errorf("%s: an object is expected", tfPath)
		}
		return s.jsonObjectHCL(a, tfPath, key, mode, obj)
	case "ListNested", "SetNested":
		items, ok := v.([]any)
		if !ok {
			return "", nil, fmt.Errorf("%s: a list is expected", tfPath)
		}
		return s.jsonListHCL(a, tfPath, key, mode, items)
	case "MapNested":
		entries, ok := v.(map[string]any)
		if !ok {
			return "", nil, fmt.Errorf("%s: an object is expected", tfPath)
		}
		return s.jsonMapHCL(a, tfPath, key, mode, entries)
	}
	return "", nil, fmt.Errorf("%s: the %s attribute kind has no value of this form", tfPath, a.Kind)
}

// jsonObjectHCL writes the object. key is the path of the object, in the form of the acceptance file:
// the attributes of an item of a list sit below key+"[]".
func (s *accSynth) jsonObjectHCL(a *tfAttr, tfPath, key string, mode accMode, obj map[string]any) (string, []accCheck, error) {
	var lines []string
	var checks []accCheck
	used := map[string]bool{}
	for _, c := range a.Attributes {
		item, ok := obj[c.Property]
		if !ok {
			if c.Required {
				return "", nil, fmt.Errorf("%s: the required field %q is missing", tfPath, c.Property)
			}
			continue
		}
		used[c.Property] = true
		if c.OneOfGroup != "" && !c.Required {
			s.noteArm(c, joinPath(key, c.Name)) // the object sets the arm, so the sweep has it
			s.noteFixedArm(c)                   // an arm that an update cannot switch to or from needs a new resource
		}
		hcl, cs, err := s.jsonHCL(c, tfPath+"."+c.Name, joinPath(key, c.Name), mode, item)
		if err != nil {
			return "", nil, err
		}
		lines = append(lines, c.Name+" = "+hcl)
		checks = append(checks, cs...)
	}
	for name := range obj {
		if !used[name] {
			return "", nil, fmt.Errorf("%s: the attribute has no field %q", tfPath, name)
		}
	}
	return objectHCL(strings.Join(lines, "\n")), checks, nil
}

func (s *accSynth) jsonListHCL(a *tfAttr, tfPath, key string, mode accMode, items []any) (string, []accCheck, error) {
	var elems []string
	var checks []accCheck
	if a.Kind == "ListNested" {
		checks = append(checks, accCheck{Path: tfPath + ".#", Value: strconv.Itoa(len(items))})
	}
	for i, item := range items {
		obj, ok := item.(map[string]any)
		if !ok {
			return "", nil, fmt.Errorf("%s: item %d is no object", tfPath, i)
		}
		hcl, cs, err := s.jsonObjectHCL(a, fmt.Sprintf("%s.%d", tfPath, i), key+"[]", mode, obj)
		if err != nil {
			return "", nil, err
		}
		elems = append(elems, hcl+",")
		if a.Kind == "ListNested" {
			checks = append(checks, cs...)
		}
	}
	return "[\n" + indentLines(strings.Join(elems, "\n")) + "\n]", checks, nil
}

// jsonCollectionHCL writes a list, a set, or a map of plain values that a knob states in JSON. A list
// checks each element, a set only its size, and a map each key.
func jsonCollectionHCL(a *tfAttr, tfPath string, v any) (string, []accCheck, error) {
	kind, ok := collectionElementKinds[a.ElementType]
	if !ok {
		return "", nil, fmt.Errorf("%s: elements of type %s are not supported", tfPath, a.ElementType)
	}
	element := func(path string, item any) (hcl string, check accCheck, err error) {
		ev, ok := exampleScalar(item)
		if !ok {
			return "", accCheck{}, fmt.Errorf("%s: %v is no plain value", path, item)
		}
		hcl, state, ok := exampleLiteral(kind, ev)
		if !ok {
			return "", accCheck{}, fmt.Errorf("%s: %v is no value of %s", path, item, a.ElementType)
		}
		return hcl, accCheck{Path: path, Value: state}, nil
	}
	if a.Kind == "Map" {
		m, ok := v.(map[string]any)
		if !ok {
			return "", nil, fmt.Errorf("%s: an object is expected", tfPath)
		}
		var entries []string
		var checks []accCheck
		for _, k := range sortedStringKeys(m) {
			hcl, check, err := element(tfPath+"."+k, m[k])
			if err != nil {
				return "", nil, err
			}
			entries = append(entries, strconv.Quote(k)+" = "+hcl)
			checks = append(checks, check)
		}
		return "{ " + strings.Join(entries, ", ") + " }", checks, nil
	}
	items, ok := v.([]any)
	if !ok {
		return "", nil, fmt.Errorf("%s: a list is expected", tfPath)
	}
	checks := []accCheck{{Path: tfPath + ".#", Value: strconv.Itoa(len(items))}}
	var elems []string
	for i, item := range items {
		hcl, check, err := element(fmt.Sprintf("%s.%d", tfPath, i), item)
		if err != nil {
			return "", nil, err
		}
		elems = append(elems, hcl)
		if a.Kind == "List" {
			checks = append(checks, check)
		}
	}
	return "[" + strings.Join(elems, ", ") + "]", checks, nil
}

// jsonMapHCL writes a map of objects. The objects sit directly below the key of the map: the path of
// an attribute below a map has no [] marker, as below a single nested object.
func (s *accSynth) jsonMapHCL(a *tfAttr, tfPath, key string, mode accMode, entries map[string]any) (string, []accCheck, error) {
	var lines []string
	var checks []accCheck
	for _, name := range sortedStringKeys(entries) {
		obj, ok := entries[name].(map[string]any)
		if !ok {
			return "", nil, fmt.Errorf("%s: the entry %q is no object", tfPath, name)
		}
		hcl, cs, err := s.jsonObjectHCL(a, tfPath+"."+name, key, mode, obj)
		if err != nil {
			return "", nil, err
		}
		lines = append(lines, strconv.Quote(name)+" = "+hcl)
		checks = append(checks, cs...)
	}
	return "{\n" + indentLines(strings.Join(lines, "\n")) + "\n}", checks, nil
}
