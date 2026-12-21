package generator

import (
	"fmt"
	"slices"
	"strconv"
)

// A list or a set of enum values can hold many values at once. The sweep of values-and-choices
// puts one value in it for each config, so a list with all its values is in no config. An API can
// treat such a list as another value: a list with every value can read back as empty. After the
// sweep, the all-values steps send each such list with all its values, in reverse order. The
// reverse order shows an API that sorts the list. A list with a size limit gets the most values
// that it allows. The maxElements knob of the acceptance file lowers that number, and 1 turns the
// step off for the list.

// allCoverKey is the key under which cov records that a config set the list with all its values.
// Every resource covers each list at each path.
func allCoverKey(key string) string { return "all\x00" + key }

// allValuesOf returns the values that the all-values step sends in the list or set, in the order
// that it sends them. It reports false when the attribute has no such step: it is no list of
// enum values, the acceptance file sets it, or fewer than two values are left. An attribute with
// an enum has no example, so the examples knob never applies here.
func (s *accSynth) allValuesOf(a *tfAttr, key string) ([]enumOption, bool) {
	if a.Kind != "List" && a.Kind != "Set" {
		return nil, false
	}
	all := choices(a)
	if len(all) == 0 {
		// No enums line and no validator: the contract values are the Terraform values, as in
		// enumSpellings.
		for _, v := range a.ContractEnum {
			all = append(all, enumOption{API: v, TF: v})
		}
	}
	if len(all) == 0 {
		return nil, false
	}
	if _, _, fixed := s.fileValue(key); fixed {
		return nil, false
	}
	if z := a.EnumZeroChoice; z != nil {
		// The zero value comes first in the contract, so the reverse loop sends it last.
		if accepted := enumValues(a); (len(accepted) == 0 || slices.Contains(accepted, z.TF)) &&
			!slices.ContainsFunc(all, func(o enumOption) bool { return o.TF == z.TF }) {
			all = append([]enumOption{*z}, all...)
		}
	}
	var values []enumOption
	for i := len(all) - 1; i >= 0; i-- {
		if !s.skippedValue(a, all[i]) {
			values = append(values, all[i])
		}
	}
	limit := sizeCap(a)
	if n, ok := s.file.MaxElements[key]; ok {
		limit = min(limit, n)
	}
	values = values[:min(len(values), limit)]
	return values, len(values) >= 2
}

// allValuesLeft reports whether the all-values step of the attribute is still to do.
func (s *accSynth) allValuesLeft(a *tfAttr, key string) bool {
	if !s.allValues || s.cov[allCoverKey(key)] {
		return false
	}
	_, ok := s.allValuesOf(a, key)
	return ok
}

// allValuesCollection makes the list or set of a step that sets all values of an enum list. It
// reports false when the attribute is not to be set that way now.
func (s *accSynth) allValuesCollection(a *tfAttr, tfPath, key string) (string, []accCheck, bool) {
	if !s.allValuesLeft(a, key) {
		return "", nil, false
	}
	values, _ := s.allValuesOf(a, key)
	var hcl, states []string
	s.cov[allCoverKey(key)] = true
	for _, o := range values {
		s.cov[s.enumKey(a, key, o.TF)] = true
		hcl, states = append(hcl, strconv.Quote(o.TF)), append(states, o.TF)
	}
	out, checks, _ := exampleCollection(a, tfPath, hcl, states)
	return out, checks, true
}

// valuesAndChoices makes the steps that follow the full config in the values-and-choices subtest:
// the sweep, then the all-values steps. It clears the coverage when it ends.
func (s *accSynth) valuesAndChoices(res *tfResource) ([]*accStep, error) {
	defer func() { s.cov = nil }()
	steps, err := s.sweepSteps(res)
	if err != nil {
		return nil, err
	}
	more, err := s.allValuesSteps(res, len(steps))
	if err != nil {
		return nil, err
	}
	return append(steps, more...), nil
}

// allValuesSteps makes the steps that follow the sweep of values-and-choices: each sets a list of
// enum values with all its values. They reuse the sweep, which now counts a list that is not set
// with all its values as something new. The step numbers continue after the sweep steps.
// A list that no step reaches is not an error: the step is an extra check.
func (s *accSynth) allValuesSteps(res *tfResource, after int) ([]*accStep, error) {
	s.sweeping, s.allValues = true, true
	defer func() { s.sweeping, s.allValues = false, false }()
	var steps []*accStep
	for len(steps) < maxSweepSteps {
		before := len(s.cov)
		config, checks, err := s.sweepCopies(res)
		if err != nil {
			return nil, err
		}
		if len(s.cov) == before {
			return steps, nil
		}
		steps = append(steps, &accStep{N: after + len(steps) + 1, Config: config, Checks: checks})
	}
	return nil, fmt.Errorf("acceptance test: the all-values steps did not end after %d steps", maxSweepSteps)
}
