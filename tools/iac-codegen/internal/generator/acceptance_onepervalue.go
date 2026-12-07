package generator

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/coralogix/terraform-provider-coralogix/tools/iac-codegen/internal/acceptance"
)

// onePerValueElements makes the list of a onePerValue line of the acceptance file: one object for
// each value of the enum field `by`, in the order of the contract. The server adds an object for each
// value that a request leaves out, so a config with fewer objects reads back with more and the apply
// fails with an inconsistent result. The other fields of an object are made up as in any element, and
// the `numbered` field is the position of the object.
//
// A sweep step holds the same list: the values of `by` are all set by it, and the sweep sets the other
// enums of the objects as it does in any list.
func (s *accSynth) onePerValueElements(a *tfAttr, tfPath, key string, mode accMode, line acceptance.OnePerValue) (string, []accCheck, error) {
	by, numbered, err := onePerValueFields(a, line)
	if err != nil {
		return "", nil, fmt.Errorf("onePerValue.%s: %w", key, err)
	}
	if s.onePerValueUsed == nil {
		s.onePerValueUsed = map[string]bool{}
	}
	s.onePerValueUsed[key] = true
	element := key + "[]"
	s.pins = pinSet(s.pins)
	byKey := joinPath(element, by.Name)
	defer delete(s.pins, byKey)
	if numbered != nil {
		defer delete(s.pins, joinPath(element, numbered.Name))
	}
	outer := s.element
	defer func() { s.element = outer }()
	var elements []string
	var checks []accCheck
	for n, option := range choices(by) {
		s.element = n
		s.pins[byKey] = pin{value: option.API, strict: true}
		if numbered != nil {
			s.pins[joinPath(element, numbered.Name)] = pin{value: n, strict: true}
		}
		body, c, err := s.attrs(a.Attributes, tfPath+"."+strconv.Itoa(n), element, mode, false)
		if err != nil {
			return "", nil, err
		}
		elements = append(elements, indentLines(objectHCL(body)+","))
		checks = append(checks, c...)
	}
	checks = append([]accCheck{{Path: tfPath + ".#", Value: strconv.Itoa(len(elements))}}, checks...)
	return "[\n" + strings.Join(elements, "\n") + "\n]", checks, nil
}

// onePerValueFields finds the enum field and the numbered field of the objects of the list. The list
// must be a list: a set has no position, and the checks name the elements by their position.
func onePerValueFields(a *tfAttr, line acceptance.OnePerValue) (by, numbered *tfAttr, err error) {
	if a.Kind != "ListNested" {
		return nil, nil, fmt.Errorf("the attribute is %s: only a list of objects can be one-per-value", a.Kind)
	}
	if by = childNamed(a.Attributes, line.By); by == nil {
		return nil, nil, fmt.Errorf("by: the objects of the list have no field %q", line.By)
	}
	if by.Kind != "String" || len(choices(by)) == 0 {
		return nil, nil, fmt.Errorf("by: %q is no enum field: the list has no values to hold one object for", line.By)
	}
	if line.Numbered == "" {
		return by, nil, nil
	}
	if numbered = childNamed(a.Attributes, line.Numbered); numbered == nil {
		return nil, nil, fmt.Errorf("numbered: the objects of the list have no field %q", line.Numbered)
	}
	if numbered.Kind != "Int64" && numbered.Kind != "Int32" {
		return nil, nil, fmt.Errorf("numbered: %q is a %s field, and the position is an integer", line.Numbered, numbered.Kind)
	}
	return by, numbered, nil
}

func childNamed(attrs []*tfAttr, name string) *tfAttr {
	for _, c := range attrs {
		if c.Name == name {
			return c
		}
	}
	return nil
}

// checkOnePerValue fails when a onePerValue line names no attribute of the resource, or one that no
// config reached.
func (s *accSynth) checkOnePerValue() error {
	for _, path := range sortedStringKeys(s.file.OnePerValue) {
		if !s.known[path] {
			return fmt.Errorf("onePerValue: %q is not an attribute of the resource", path)
		}
		if !s.onePerValueUsed[path] {
			return fmt.Errorf("onePerValue: %q is set by no config: the attribute is skipped, computed, or in a oneOf arm that the test leaves out", path)
		}
	}
	return nil
}
