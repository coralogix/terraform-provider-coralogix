package generator

import (
	"fmt"
	"io"
	"maps"
	"slices"
	"sort"
	"strings"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
	"github.com/coralogix/terraform-provider-coralogix/tools/iac-codegen/internal/overrides"
	"go.yaml.in/yaml/v4"
)

// The oneof-arm change reaches a oneOf that the model walk does not name. An object that an overrides
// line inlines (`alertDefProperties: {inline: true}`) has no component name in the model: its fields are
// top-level fields of the resource. Its oneOf is the oneOf of the resource, and its component is the
// one that File.Inlined records. This file adds those components as targets, and the enum values that
// a requestValueBy line needs for the new arm.

// probeExtras is what the oneof-arm change needs beyond the groups.
type probeExtras struct {
	// armEnums maps a component to the enums that hold the arms of its oneOf in a requestValueBy
	// line. The new arm needs a value in each of them, as a real API gives one.
	armEnums map[string][]string
	// edited, when it is not nil, collects the components that got an arm.
	edited map[string]bool
	// found, when it is not nil, collects the components that the contract has under the name of a group.
	found map[string]bool
}

// armName is the arm name that the probe adds to the group at index.
func armName(index int) string { return fmt.Sprintf("zzProbeArm%d", index) }

func (e *probeExtras) markFound(name string, found bool) {
	if e != nil && e.found != nil && found {
		e.found[name] = true
	}
}

func (e *probeExtras) markEdited(name string) {
	if e != nil && e.edited != nil {
		e.edited[name] = true
	}
}

// addArmValues adds a value for the new arm of the group at index to each enum that the group needs.
func (e *probeExtras) addArmValues(schemas *yaml.Node, group []string, index int) {
	if e == nil {
		return
	}
	var done []string
	for _, name := range group {
		for _, enum := range e.armEnums[name] {
			if !slices.Contains(done, enum) {
				done = append(done, enum)
				probeAddArmEnumValue(mapValue(schemas, enum), index)
			}
		}
	}
}

// probeAddArmEnumValue adds the value that the arm at index has in the enum, named as the code of the
// generator derives it: the prefix that the other values share, and the arm name in upper snake case.
func probeAddArmEnumValue(component *yaml.Node, index int) {
	values := mapValue(component, "enum")
	if values == nil || values.Kind != yaml.SequenceNode {
		return
	}
	var texts []string
	for _, item := range values.Content {
		if item.Kind != yaml.ScalarNode || item.Tag != "!!str" {
			return
		}
		texts = append(texts, item.Value)
	}
	prefix := valuePrefix(texts)
	if prefix == "" {
		return
	}
	values.Content = append(values.Content, probeScalar(prefix+upperSnake(armName(index))))
}

// probeInlinedTargets lists the components of the objects that the overrides inline. The response
// component and the request components of one object are one group, so they get one arm name. A
// request component is linked to its response component by the model: a nested object has both names.
func probeInlinedTargets(resource *model.Resource, inlined *overrides.Inlined) [][]string {
	if inlined == nil {
		return nil
	}
	c := &probeCollector{seenGroup: map[string]bool{}, seenEnum: map[string]bool{}, seen: map[*model.Type]bool{}}
	fields := map[string]bool{}
	for _, parents := range []map[string]overrides.Parent{inlined.Get, inlined.Create, inlined.Update} {
		for field := range parents {
			fields[field] = true
		}
	}
	for _, field := range slices.Sorted(maps.Keys(fields)) {
		c.addGroup(inlined.Get[field].Schema, inlined.Create[field].Schema, inlined.Update[field].Schema)
	}
	walkObjects(resource, func(t *model.Type) {
		for _, field := range slices.Sorted(maps.Keys(inlined.Nested[t.Schema])) {
			c.addGroup(inlined.Nested[t.Schema][field].Schema, inlined.Nested[t.CreateSchema][field].Schema, inlined.Nested[t.UpdateSchema][field].Schema)
		}
	})
	// A component that holds an inlined object and that the walk did not reach has its own group.
	grouped := map[string]bool{}
	for _, group := range c.groups {
		for _, name := range group {
			grouped[name] = true
		}
	}
	for _, schema := range slices.Sorted(maps.Keys(inlined.Nested)) {
		for _, field := range slices.Sorted(maps.Keys(inlined.Nested[schema])) {
			if name := inlined.Nested[schema][field].Schema; !grouped[name] {
				c.addGroup(name)
				grouped[name] = true
			}
		}
	}
	sort.Slice(c.groups, func(i, j int) bool { return strings.Join(c.groups[i], "+") < strings.Join(c.groups[j], "+") })
	return c.groups
}

// probeArmTargets returns the groups of the oneof-arm change: the groups of the walk, and the groups
// of the inlined objects whose components the walk does not hold already.
func probeArmTargets(fieldGroups, inlinedGroups [][]string) [][]string {
	covered := map[string]bool{}
	for _, group := range fieldGroups {
		for _, name := range group {
			covered[name] = true
		}
	}
	out := slices.Clone(fieldGroups)
	for _, group := range inlinedGroups {
		if rest := slices.DeleteFunc(slices.Clone(group), func(name string) bool { return covered[name] }); len(rest) != 0 {
			out = append(out, rest)
		}
	}
	return out
}

// oneOfUnit is a oneOf of the model, with the names of the components that hold it.
type oneOfUnit struct {
	names []string
}

func (u oneOfUnit) label() string { return strings.Join(u.names, "+") }

// probeOneOfUnits lists the oneOfs of the model. The resource has one when its groups are not empty. The
// component of an inlined object holds it then, not the resource itself.
func probeOneOfUnits(resource *model.Resource, inlined *overrides.Inlined) []oneOfUnit {
	var units []oneOfUnit
	seen := map[string]bool{}
	add := func(names ...string) {
		var kept []string
		for _, name := range names {
			if name != "" && name != "inline" && !slices.Contains(kept, name) {
				kept = append(kept, name)
			}
		}
		if len(kept) == 0 {
			kept = []string{"(no component)"}
		}
		if key := strings.Join(kept, "+"); !seen[key] {
			seen[key] = true
			units = append(units, oneOfUnit{names: kept})
		}
	}
	if len(resource.Groups) != 0 {
		if names := probeInlinedNames(inlinedTop(inlined)); len(names) != 0 {
			add(names...)
		} else if names, ok := probeTopLevel(resource); ok {
			add(names...)
		} else {
			add(resource.Name)
		}
	}
	walked := map[*model.Type]bool{}
	var walk func(t *model.Type)
	walk = func(t *model.Type) {
		if t == nil || walked[t] {
			return
		}
		walked[t] = true
		switch t.Kind {
		case model.Object, model.OneOf:
			if t.Kind == model.OneOf || len(t.Groups) != 0 {
				// An inlined object of the message can hold the oneOf: its component is one too.
				names := []string{t.Schema, t.CreateSchema, t.UpdateSchema}
				if inlined != nil {
					for _, schema := range []string{t.Schema, t.CreateSchema, t.UpdateSchema} {
						for _, field := range slices.Sorted(maps.Keys(inlined.Nested[schema])) {
							names = append(names, inlined.Nested[schema][field].Schema)
						}
					}
				}
				add(names...)
			}
			for _, f := range t.Fields {
				walk(f.Type)
			}
		case model.List, model.Set, model.Map:
			walk(t.Elem)
		}
	}
	for _, f := range resource.Fields {
		walk(f.Type)
	}
	return units
}

// inlinedTop returns the parents of the inlined top-level fields, or nil.
func inlinedTop(inlined *overrides.Inlined) []overrides.Parent {
	if inlined == nil {
		return nil
	}
	var out []overrides.Parent
	for _, parents := range []map[string]overrides.Parent{inlined.Get, inlined.Create, inlined.Update} {
		for _, field := range slices.Sorted(maps.Keys(parents)) {
			out = append(out, parents[field])
		}
	}
	return out
}

// probeInlinedNames lists the components of the parents, each once.
func probeInlinedNames(parents []overrides.Parent) []string {
	var names []string
	for _, parent := range parents {
		if parent.Schema != "" && !slices.Contains(names, parent.Schema) {
			names = append(names, parent.Schema)
		}
	}
	return names
}

// probeArmEnums finds, for each component whose oneOf a requestValueBy line covers, the enums of those
// lines. The model does not know the line, so it comes from the overrides. The component names are
// those of the resource or the nested object, and those of the inlined objects that hold its oneOf.
func probeArmEnums(resource *model.Resource, file *overrides.File) map[string][]string {
	if file == nil {
		return nil
	}
	out := map[string][]string{}
	complete := func(schema string, groups []model.OneOfGroup, types map[string]*model.Type, names []string) {
		for _, name := range slices.Sorted(maps.Keys(file.Types[schema].Fields)) {
			by := file.Types[schema].Fields[name].RequestValueBy
			field := types[name]
			if len(by) == 0 || field == nil || field.Kind != model.Enum || field.Schema == "" {
				continue
			}
			for _, g := range groups {
				if !coversTwo(by, g.Arms) {
					continue
				}
				for _, component := range names {
					if !slices.Contains(out[component], field.Schema) {
						out[component] = append(out[component], field.Schema)
					}
				}
			}
		}
	}
	top := map[string]*model.Type{}
	for _, f := range resource.Fields {
		top[f.Name] = f.Type
	}
	names := []string{resource.Name}
	if topNames, ok := probeTopLevel(resource); ok {
		names = topNames
	}
	names = append(names, probeInlinedNames(inlinedTop(file.Inlined))...)
	complete(resource.Name, resource.Groups, top, names)
	walkObjects(resource, func(t *model.Type) {
		types := map[string]*model.Type{}
		for _, f := range t.Fields {
			types[f.Name] = f.Type
		}
		names := []string{t.Schema, t.CreateSchema, t.UpdateSchema}
		if file.Inlined != nil {
			for _, schema := range []string{t.Schema, t.CreateSchema, t.UpdateSchema} {
				for _, parent := range file.Inlined.Nested[schema] {
					names = append(names, parent.Schema)
				}
			}
		}
		complete(t.Schema, t.Groups, types, names)
	})
	return out
}

// probeOneOfCoverage compares the oneOfs of the model with the ones that the oneof-arm change edits. It
// edits a copy of the contract to find out, and writes the count and each skipped oneOf as a warning.
func probeOneOfCoverage(w io.Writer, data []byte, validated *validatedResource, groups [][]string, extras *probeExtras) (units, edited int, skipped []string, err error) {
	counting := &probeExtras{armEnums: extras.armEnums, edited: map[string]bool{}, found: map[string]bool{}}
	if _, err = probeMutateWith(data, ProbeOneOfArm, groups, counting); err != nil {
		return 0, 0, nil, err
	}
	var inlined *overrides.Inlined
	if validated.overrides != nil {
		inlined = validated.overrides.Inlined
	}
	targeted := map[string]bool{}
	for _, group := range groups {
		for _, name := range group {
			targeted[name] = true
		}
	}
	all := probeOneOfUnits(validated.resource, inlined)
	for _, unit := range all {
		switch {
		case slices.ContainsFunc(unit.names, func(name string) bool { return counting.edited[name] }):
			edited++
		case !slices.ContainsFunc(unit.names, func(name string) bool { return targeted[name] }):
			skipped = append(skipped, fmt.Sprintf("%s: no oneof-arm target holds it", unit.label()))
		case !slices.ContainsFunc(unit.names, func(name string) bool { return counting.found[name] }):
			skipped = append(skipped, fmt.Sprintf("%s: the contract has no component of this name", unit.label()))
		default:
			skipped = append(skipped, fmt.Sprintf("%s: the contract component has no oneOf list or no properties", unit.label()))
		}
	}
	fmt.Fprintf(w, "tfgen: probe oneof-arm edits %d of %d oneOf components\n", edited, len(all))
	for _, line := range skipped {
		fmt.Fprintf(w, "tfgen: warning: probe oneof-arm skips %s\n", line)
	}
	return len(all), edited, skipped, nil
}
