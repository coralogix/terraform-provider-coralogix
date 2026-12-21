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
	s.gatedConflict = map[string]bool{}
	walk = func(attrs []*tfAttr, key string) {
		peers := conflictPeers(attrs)
		for _, a := range attrs {
			attrKey := joinPath(key, a.Name)
			if _, ok := s.file.OnlyWithChoices[attrKey]; ok {
				s.gated[attrKey] = a
				s.gatedConflict[attrKey] = len(peers[a]) > 0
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

// gatedLast moves the attributes that onlyWithChoices names, and the attributes of their conflict
// groups, to the end of the level, so that the arms of the other attributes are known when the walk
// reaches them. Other levels keep their order.
func (s *accSynth) gatedLast(attrs []*tfAttr, key string) []*tfAttr {
	late := s.gatedGroups(attrs, key)
	if len(late) == 0 {
		return attrs
	}
	var head, tail []*tfAttr
	for _, a := range attrs {
		if late[a] {
			tail = append(tail, a)
		} else {
			head = append(head, a)
		}
	}
	return append(head, tail...)
}

// gatedGroups returns the attributes that onlyWithChoices names, with every attribute of their
// conflict groups: the walk chooses the winner of such a group only when it knows the arms of the copy.
func (s *accSynth) gatedGroups(attrs []*tfAttr, key string) map[*tfAttr]bool {
	if s.gated == nil {
		return nil
	}
	out := map[*tfAttr]bool{}
	for _, a := range attrs {
		if _, ok := s.gated[joinPath(key, a.Name)]; ok {
			out[a] = true
		}
	}
	if len(out) == 0 {
		return nil
	}
	for _, group := range conflictComponents(attrs, conflictPeers(attrs)) {
		if slices.ContainsFunc(group, func(a *tfAttr) bool { return out[a] }) {
			for _, a := range group {
				out[a] = true
			}
		}
	}
	return out
}

// beforeGated returns the selected attributes without the conflict groups of gatedGroups: their
// winner waits for settleGated.
func (s *accSynth) beforeGated(attrs []*tfAttr, key string, selected map[*tfAttr]bool) map[*tfAttr]bool {
	late := s.gatedGroups(attrs, key)
	if len(late) == 0 {
		return selected
	}
	out := map[*tfAttr]bool{}
	for a := range selected {
		if !late[a] {
			out[a] = true
		}
	}
	return out
}

// settleGated chooses the winners of the conflict groups of gatedGroups when the walk reaches the
// first of their attributes, at the end of the level: the arms of the copy are known then, so a gated
// attribute that the copy leaves out does not hold back the other attributes of its group.
func (s *accSynth) settleGated(settled *bool, a *tfAttr, attrs []*tfAttr, key string, mode accMode, top bool, selected, losers map[*tfAttr]bool) {
	late := s.gatedGroups(attrs, key)
	if *settled || !late[a] {
		return
	}
	*settled = true
	candidates := map[*tfAttr]bool{}
	for b := range late {
		if selected[b] && !s.offInCopy(b, joinPath(key, b.Name)) {
			candidates[b] = true
		}
	}
	for b := range s.conflictLosers(attrs, key, mode, top, candidates) {
		losers[b] = true
	}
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
			if s.gatedConflict[path] && !s.cov[conflictCoverKey(path)] {
				g += conflictWeight // only a copy with a listed arm can set it as the winner of its conflict
			}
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
