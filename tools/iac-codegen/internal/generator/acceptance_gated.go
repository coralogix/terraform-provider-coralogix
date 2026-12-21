package generator

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/coralogix/terraform-provider-coralogix/tools/iac-codegen/internal/acceptance"
)

// noteGated finds the attributes that onlyWithChoices names, and fails when an entry names a path
// that is no attribute, or an arm that is no oneOf arm of the resource.
func (s *accSynth) noteGated(attrs []*tfAttr) error {
	if len(s.file.OnlyWithChoices) == 0 {
		return nil
	}
	s.gated = map[string]*tfAttr{}
	arms := map[string]bool{}
	var walk func(attrs []*tfAttr, key string)
	walk = func(attrs []*tfAttr, key string) {
		for _, a := range attrs {
			attrKey := joinPath(key, a.Name)
			if _, ok := s.file.OnlyWithChoices[attrKey]; ok {
				s.gated[attrKey] = a
			}
			if a.OneOfGroup != "" {
				arms[a.Name] = true
			}
			walk(a.Attributes, belowKey(a, attrKey))
		}
	}
	walk(attrs, "")
	for _, path := range sortedStringKeys(s.file.OnlyWithChoices) {
		if s.gated[path] == nil {
			return fmt.Errorf("%s: onlyWithChoices.%s: the schema has no attribute at this path", acceptance.FileName, path)
		}
		for _, name := range s.file.OnlyWithChoices[path] {
			if !arms[name] {
				return fmt.Errorf("%s: onlyWithChoices.%s: the schema has no oneOf arm %s. The arms: %s", acceptance.FileName, path, strconv.Quote(name), strings.Join(sortedStringKeys(arms), ", "))
			}
		}
	}
	return nil
}

// belowKey returns the key prefix of the attributes below a: a list or set adds [].
func belowKey(a *tfAttr, key string) string {
	if a.Kind == "ListNested" || a.Kind == "SetNested" {
		return key + "[]"
	}
	return key
}

// gatedLast moves the attributes that onlyWithChoices names to the end of the level, so that the
// arms of the other attributes are known when the walk reaches them. Other levels keep their order.
func (s *accSynth) gatedLast(attrs []*tfAttr, key string) []*tfAttr {
	if s.gated == nil {
		return attrs
	}
	var head, tail []*tfAttr
	for _, a := range attrs {
		if _, ok := s.gated[joinPath(key, a.Name)]; ok {
			tail = append(tail, a)
		} else {
			head = append(head, a)
		}
	}
	return append(head, tail...)
}

// gatedOut says that the config leaves the attribute out: onlyWithChoices names it, and none of its
// arms is taken in this copy of the resource.
func (s *accSynth) gatedOut(key string) bool {
	arms, ok := s.file.OnlyWithChoices[key]
	if !ok || s.immutables != nil {
		return false
	}
	return !slices.ContainsFunc(arms, func(name string) bool { return s.armsTaken[name] })
}

// noteArmTaken records an arm that the copy sets. A trial build sets nothing.
func (s *accSynth) noteArmTaken(a *tfAttr) {
	if a.OneOfGroup != "" && s.trial == 0 && s.armsTaken != nil {
		s.armsTaken[a.Name] = true
	}
}

// gatedGain counts what the copy gains when the arm lets it set a gated attribute: the sweep then
// prefers a listed arm while the attribute has enum values or arms that no config has set.
func (s *accSynth) gatedGain(arm *tfAttr) int {
	g := 0
	for _, path := range sortedStringKeys(s.gated) {
		if slices.Contains(s.file.OnlyWithChoices[path], arm.Name) {
			g += s.gain(s.gated[path], path)
		}
	}
	return g
}

// readChoiceRules reads the file lines that decide which arms a config takes, and the fields that
// depend on them: firstChoices, onlyWithChoices, and distinct.
func (s *accSynth) readChoiceRules(res *tfResource) error {
	s.noteFirstArms(res.Attributes)
	if err := s.noteGated(res.Attributes); err != nil {
		return err
	}
	return s.readDistinct(res)
}

// startCopy starts the arms of a new copy of the resource: a top-level walk makes one copy.
func (s *accSynth) startCopy(top bool) {
	if top && s.immutables == nil {
		s.armsTaken = map[string]bool{}
	}
}

// offInCopy says that the config leaves the attribute out, also when a requires knob forces it: the
// other side of a fold sets it (sideOff), or onlyWithChoices names it and the copy takes none of its
// arms (gatedOut).
func (s *accSynth) offInCopy(a *tfAttr, key string) bool {
	return s.sideOff(a, key) || s.gatedOut(key)
}
