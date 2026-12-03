package generator

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
)

// A requires knob or a value_requires knob can state the value of a sibling, and its equals value can
// be an object, a list, or a map. The config does not write that value with a renderer of its own.
// It pins the value: it records the JSON for the path of the attribute (in the form of the acceptance
// file), and the normal synthesis does the rest. At a pinned path:
//
//   - a plain value or an enum takes the value of the pin;
//   - an object, a list, or a map of objects sets the attributes that the pin names. In the minimal
//     config and in the steps of the sweep, the other attributes of the object are left out (the
//     object stands for exactly that value). In the full and the updated config, they take their
//     normal values, so a field that the API adds later is in a config with no edit. A step of the
//     sweep keeps one of them only while it holds an enum value or a oneOf arm that no config has set;
//   - everything else is the normal walk of the attributes: the oneOf arms and the fixed arms, the
//     coverage of the sweep, the values of the acceptance file, the known paths of the file check.
//
// So a rule of the normal walk holds below a forced object too, without a copy of it.

// pin is a value that a knob states for one attribute path. strict: a value that the attribute cannot
// take is an error, not a made-up value (the attributes below a pinned object; the sibling of a
// requires knob keeps the made-up value, as before).
type pin struct {
	value  any
	strict bool
}

// pinValue pins the value of the attribute, runs the normal synthesis, and removes the pin.
func (s *accSynth) pinValue(a *tfAttr, tfPath, key string, mode accMode, v any) (string, []accCheck, error) {
	s.pins = pinSet(s.pins)
	s.pins[key] = pin{value: v}
	defer delete(s.pins, key)
	return s.value(a, tfPath, key, mode)
}

func pinSet(m map[string]pin) map[string]pin {
	if m == nil {
		return map[string]pin{}
	}
	return m
}

// pinnedPaths are the paths below base that a pin names, so an attribute at one of them is in the config
// whatever the mode (the minimal config leaves an optional attribute out otherwise).
func (s *accSynth) isPinned(key string) bool {
	_, ok := s.pins[key]
	return ok
}

// pinChildren pins the members of the object value below base, the path of the attributes of the
// object. The JSON names are API names: each is matched with the Property of an attribute. A name of a
// field that the behavior-overrides file skips is left out: the field has no attribute, so no config can
// set it, as forceSibling leaves out a sibling without an attribute. It fails for any other name that no
// attribute has. restrictedByPins then keeps only these attributes.
func (s *accSynth) pinChildren(a *tfAttr, base string, obj map[string]any) error {
	s.pins = pinSet(s.pins)
	if s.restricted == nil {
		s.restricted = map[string]bool{}
	}
	for name, v := range obj {
		i := slices.IndexFunc(a.Attributes, func(c *tfAttr) bool { return c.Property == name })
		if i < 0 && s.skips(a, name) {
			continue
		}
		if i < 0 {
			return fmt.Errorf("%s: the attribute has no field %q", base, name)
		}
		s.pins[joinPath(base, a.Attributes[i].Name)] = pin{value: v, strict: true}
	}
	s.restricted[base] = true
	return nil
}

// skips reports whether the behavior-overrides file skips the field name of the object a. The attributes
// of a name their component; an object whose attributes are all skipped falls back to its own component.
func (s *accSynth) skips(a *tfAttr, name string) bool {
	component := a.ObjectComponent
	if len(a.Attributes) != 0 {
		component = a.Attributes[0].Component
	}
	return component != "" && slices.Contains(s.skipped, component+"."+name)
}

func (s *accSynth) unpinChildren(a *tfAttr, base string) {
	for _, c := range a.Attributes {
		delete(s.pins, joinPath(base, c.Name))
	}
	delete(s.restricted, base)
}

// restrictedByPins returns the attributes of an object whose members a pin names. The full and the
// updated config keep every attribute: the walk sets the named ones from the pin, and the others as
// it sets them anywhere. The minimal config and a step of the sweep keep the attributes that the pin
// names, the required ones, and the ones that the acceptance file sets (a line of the file wins over
// a knob). A step of the sweep also keeps an attribute that holds an enum value or a oneOf arm that
// no config has set (gain): every config that sets the enum of the knob forces the object, so no other
// config can set that value. The others are left out of the config, but they stay known to the file checks.
func (s *accSynth) restrictedByPins(attrs []*tfAttr, key string, mode accMode) []*tfAttr {
	if !s.restricted[key] || (!s.sweeping && mode != accMinimal) {
		return attrs
	}
	var out []*tfAttr
	for _, a := range attrs {
		if s.keptByPins(a, joinPath(key, a.Name), mode) {
			out = append(out, a)
		}
	}
	// An attribute that a kept one requires (requires, value_requires) stays: the walk forces it. A kept
	// attribute can require another that comes earlier in the schema, so this repeats until nothing is added.
	for added := true; added; {
		added = false
		for _, a := range attrs {
			if !slices.Contains(out, a) && slices.ContainsFunc(out, func(k *tfAttr) bool { return forcesSibling(k, a) }) {
				out = append(out, a)
				added = true
			}
		}
	}
	for _, a := range attrs {
		if !slices.Contains(out, a) {
			s.noteAttr(a, joinPath(key, a.Name), false) // left out, but known to the file checks
		}
	}
	return keepOrder(attrs, out)
}

// keptByPins says that an object whose members a pin names keeps the attribute in the minimal config
// or in a step of the sweep (restrictedByPins).
func (s *accSynth) keptByPins(a *tfAttr, path string, mode accMode) bool {
	if s.isPinned(path) || a.Required || s.fileSets(path) {
		return true
	}
	return s.sweeping && mode != accMinimal && s.sweepGain(a, path) > 0
}

// sweepGain is what a step of the sweep gains when it sets the attribute: gain, and an arm that no
// config has set.
func (s *accSynth) sweepGain(a *tfAttr, path string) int {
	g := s.gain(a, path)
	if s.armToSweep(a, path) && !s.cov[s.armKey(a, path)] {
		g += sweepArmWeight
	}
	return g
}

// fileSets says that a value of the acceptance file is at the path or below it.
func (s *accSynth) fileSets(path string) bool {
	for p := range s.file.Values {
		if p == path || strings.HasPrefix(p, path+".") || strings.HasPrefix(p, path+"[]") {
			return true
		}
	}
	return false
}

// forcesSibling says that a knob of the attribute names the sibling in a requires entry: its own, or one
// of a value of its enum.
func forcesSibling(a, b *tfAttr) bool {
	if a.IaC == nil {
		return false
	}
	if slices.ContainsFunc(a.IaC.Requires, func(r model.IaCRequires) bool { return r.Field == b.Property }) {
		return true
	}
	return requiresSibling(a, b)
}

// keepOrder returns the attributes of keep in the order of all.
func keepOrder(all, keep []*tfAttr) []*tfAttr {
	var out []*tfAttr
	for _, a := range all {
		if slices.Contains(keep, a) {
			out = append(out, a)
		}
	}
	return out
}

// pinnedValue makes the value of an attribute that a pin names.
func (s *accSynth) pinnedValue(a *tfAttr, tfPath, key string, mode accMode, p pin) (string, []accCheck, error) {
	var hcl string
	var checks []accCheck
	var err error
	switch a.Kind {
	case "SingleNested":
		hcl, checks, err = s.pinnedObject(a, tfPath, key, mode, p.value)
	case "ListNested", "SetNested":
		hcl, checks, err = s.pinnedList(a, tfPath, key, mode, p.value)
	case "MapNested":
		hcl, checks, err = s.pinnedMap(a, tfPath, key, mode, p.value)
	case "List", "Set", "Map":
		hcl, checks, err = s.jsonCollectionHCL(a, tfPath, key, p.value)
	default:
		return s.pinnedScalar(a, tfPath, key, mode, p)
	}
	if err != nil {
		return "", nil, fmt.Errorf("the equals value of a requires knob: %w", err)
	}
	return hcl, checks, nil
}

func (s *accSynth) pinnedScalar(a *tfAttr, tfPath, key string, mode accMode, p pin) (string, []accCheck, error) {
	hcl, state, ok := forcedLiteral(a, requiredValue{Equals: p.value, HasEquals: true})
	if !ok {
		if p.strict {
			return "", nil, fmt.Errorf("the equals value of a requires knob: %s: %v is no value of a %s attribute", tfPath, p.value, a.Kind)
		}
		delete(s.pins, key) // the made-up value of the attribute, as for any other
		return s.value(a, tfPath, key, mode)
	}
	s.noteValue(a, key, state) // a pinned enum value counts as set by this config
	if a.WriteOnly {
		return hcl, []accCheck{{Path: tfPath, Absent: true}}, nil
	}
	return hcl, []accCheck{{Path: tfPath, Value: state}}, nil
}

func (s *accSynth) pinnedObject(a *tfAttr, tfPath, key string, mode accMode, v any) (string, []accCheck, error) {
	obj, ok := v.(map[string]any)
	if !ok {
		return "", nil, fmt.Errorf("%s: an object is expected", tfPath)
	}
	if err := s.pinChildren(a, key, obj); err != nil {
		return "", nil, err
	}
	defer s.unpinChildren(a, key)
	return s.singleNestedValue(a, tfPath, key, mode)
}

// pinnedList writes the items of a list or set of objects. A list checks each item at its position. A
// set checks each item with one element check, as nestedCollection does: the position is not known.
func (s *accSynth) pinnedList(a *tfAttr, tfPath, key string, mode accMode, v any) (string, []accCheck, error) {
	items, ok := v.([]any)
	if !ok {
		return "", nil, fmt.Errorf("%s: a list is expected", tfPath)
	}
	var elems []string
	checks := []accCheck{{Path: tfPath + ".#", Value: strconv.Itoa(len(items))}}
	for i, item := range items {
		obj, ok := item.(map[string]any)
		if !ok {
			return "", nil, fmt.Errorf("%s: item %d is no object", tfPath, i)
		}
		element := fmt.Sprintf("%s.%d", tfPath, i)
		if a.Kind == "SetNested" {
			element = tfPath + ".*"
		}
		body, cs, err := s.pinnedMember(a, element, key+"[]", mode, obj)
		if err != nil {
			return "", nil, err
		}
		elems = append(elems, body+",")
		if a.Kind == "SetNested" {
			cs = setElementCheck(element, cs)
		}
		checks = append(checks, cs...)
	}
	return "[\n" + indentLines(strings.Join(elems, "\n")) + "\n]", checks, nil
}

// pinnedMap writes the entries of a map of objects. The attributes of an entry sit directly below the
// key of the map: their path has no [] marker, as below a single nested object.
func (s *accSynth) pinnedMap(a *tfAttr, tfPath, key string, mode accMode, v any) (string, []accCheck, error) {
	entries, ok := v.(map[string]any)
	if !ok {
		return "", nil, fmt.Errorf("%s: an object is expected", tfPath)
	}
	var lines []string
	var checks []accCheck
	for _, name := range sortedStringKeys(entries) {
		obj, ok := entries[name].(map[string]any)
		if !ok {
			return "", nil, fmt.Errorf("%s: the entry %q is no object", tfPath, name)
		}
		body, cs, err := s.pinnedMember(a, tfPath+"."+name, key, mode, obj)
		if err != nil {
			return "", nil, err
		}
		lines = append(lines, strconv.Quote(name)+" = "+body)
		checks = append(checks, cs...)
	}
	return "{\n" + indentLines(strings.Join(lines, "\n")) + "\n}", checks, nil
}

// pinnedMember writes one object of a list or a map: the attributes that the pin names, by the normal walk
// of the attributes below base.
func (s *accSynth) pinnedMember(a *tfAttr, tfPath, base string, mode accMode, obj map[string]any) (string, []accCheck, error) {
	if err := s.pinChildren(a, base, obj); err != nil {
		return "", nil, err
	}
	defer s.unpinChildren(a, base)
	body, checks, err := s.attrs(a.Attributes, tfPath, base, mode, false)
	if err != nil {
		return "", nil, err
	}
	return objectHCL(body), checks, nil
}

// jsonCollectionHCL writes a list, a set, or a map of plain values that a knob states in JSON. A list
// checks each element, a set only its size, and a map each key.
func (s *accSynth) jsonCollectionHCL(a *tfAttr, tfPath, key string, v any) (string, []accCheck, error) {
	kind, ok := collectionElementKinds[a.ElementType]
	if !ok {
		return "", nil, fmt.Errorf("%s: elements of type %s are not supported", tfPath, a.ElementType)
	}
	element := func(path string, item any) (hcl string, check accCheck, err error) {
		if api, isString := item.(string); isString && len(choices(a)) != 0 {
			// An enum element is written with the Terraform value of the API value.
			i := slices.IndexFunc(choices(a), func(o enumOption) bool { return o.API == api })
			if i < 0 {
				return "", accCheck{}, fmt.Errorf("%s: %q is no value of the enum", path, api)
			}
			item = choices(a)[i].TF
		}
		ev, ok := exampleScalar(item)
		if !ok {
			return "", accCheck{}, fmt.Errorf("%s: %v is no plain value", path, item)
		}
		hcl, state, ok := exampleLiteral(kind, ev)
		if !ok {
			return "", accCheck{}, fmt.Errorf("%s: %v is no value of %s", path, item, a.ElementType)
		}
		s.noteValue(a, key, state) // an enum element counts as set by this config (the sweep)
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
