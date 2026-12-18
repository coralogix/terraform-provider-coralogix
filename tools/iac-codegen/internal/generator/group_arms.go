package generator

import (
	"maps"
	"slices"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
	"github.com/coralogix/terraform-provider-coralogix/tools/iac-codegen/internal/overrides"
)

// extendGroupArms puts a new arm of a oneOf in the group that holds the other arms, for the groups
// of the resource and for the types.<T>.groups of a nested object. A types.<T>.groups
// line lists the arms that the released resource has: frequency holds daily, weekly, and monthly.
// When the API adds an arm, the line cannot name it, so the arm joins the group that holds two or
// more arms of its oneOf. An arm that a line names (a field line or unsupportedArms), or that
// another group holds, stays where the lines put it. A group that holds one arm of a oneOf stands
// for that arm, so it takes no other.
func extendGroupArms(resource *model.Resource, file *overrides.File) {
	if file == nil {
		return
	}
	extendResourceGroups(resource, file)
	extendRequireOneArms(resource, file)
	if len(file.Types) == 0 {
		return
	}
	walkObjects(resource, func(t *model.Type) { extendTypeGroups(t, file) })
}

// walkObjects calls visit for each object type of the resource once, nested objects included.
func walkObjects(resource *model.Resource, visit func(t *model.Type)) {
	seen := map[*model.Type]bool{}
	var walk func(t *model.Type)
	walk = func(t *model.Type) {
		if t == nil || seen[t] {
			return
		}
		seen[t] = true
		switch t.Kind {
		case model.Object:
			visit(t)
			for _, f := range t.Fields {
				walk(f.Type)
			}
		case model.OneOf:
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
}

// extendResourceGroups does the same for the top-level groups of the resource. A groups line lists
// the arms of a top-level oneOf that the released resource has. When the API adds an arm, the line
// cannot name it, and the generator would stop with "must all be in one group". The arm joins the
// group that holds two or more arms of its oneOf. An arm that a field line of the resource names,
// that the resource lists in unsupportedArms, or that another group holds, stays where the lines
// put it. A group of one arm stands for that
// arm, so it takes no other.
func extendResourceGroups(resource *model.Resource, file *overrides.File) {
	if len(file.Groups) == 0 {
		return
	}
	line := overrides.Type{Groups: file.Groups}
	unsupported := file.Types[resource.Name].UnsupportedArms
	for _, o := range resource.Groups {
		holder := armHolder(line, o.Arms)
		if holder == "" {
			continue
		}
		for _, arm := range o.Arms {
			if _, named := file.Types[resource.Name].Fields[arm]; named || file.GroupOf(arm) != "" || slices.Contains(unsupported, arm) {
				continue
			}
			g := file.Groups[holder]
			g.Fields = append(slices.Clone(g.Fields), arm)
			file.Groups[holder] = g
		}
	}
}

func extendTypeGroups(t *model.Type, file *overrides.File) {
	line, ok := file.Types[t.Schema]
	if !ok || len(line.Groups) == 0 {
		return
	}
	for _, o := range t.Groups {
		holder := armHolder(line, o.Arms)
		if holder == "" {
			continue
		}
		for _, arm := range o.Arms {
			if _, named := line.Fields[arm]; named || line.GroupOf(arm) != "" || slices.Contains(line.UnsupportedArms, arm) {
				continue
			}
			g := line.Groups[holder]
			g.Fields = append(slices.Clone(g.Fields), arm)
			line.Groups[holder] = g
		}
	}
}

// armHolder returns the group that holds two or more of the arms, or "". A group holds an arm when
// the arm is one of its fields, or a field of a group inside it: the released oneOf can keep one arm
// in an inner group (`time_frame` holds one arm, and its group `relative` holds the other).
func armHolder(line overrides.Type, arms []string) string {
	for _, name := range slices.Sorted(maps.Keys(line.Groups)) {
		held := 0
		group := line.Groups[name]
		for _, arm := range arms {
			if slices.Contains(group.Fields, arm) || group.InnerOf(arm) != "" {
				held++
			}
		}
		if held >= 2 {
			return name
		}
	}
	return ""
}

// extendRequireOneArms makes a new arm of a top-level oneOf one of the arms that the user must
// choose from. Field lines with requireOne: true list the arms that the released resource has, and
// together they make one ExactlyOneOf. When the API adds an arm, no line names it, so the arm would
// stay out of the ExactlyOneOf. When two or more arms of a oneOf have a requireOne line, every arm
// of that oneOf that no line names gets requireOne too. An arm that a field line names without
// requireOne, that a group holds, or that unsupportedArms lists, stays as the lines put it. One
// requireOne line stands for its own arm, so it extends nothing.
func extendRequireOneArms(resource *model.Resource, file *overrides.File) {
	line, ok := file.Types[resource.Name]
	if !ok {
		return
	}
	for _, o := range resource.Groups {
		required := 0
		for _, arm := range o.Arms {
			if line.Fields[arm].RequireOne {
				required++
			}
		}
		if required < 2 {
			continue
		}
		for _, arm := range o.Arms {
			if _, named := line.Fields[arm]; named || file.GroupOf(arm) != "" || slices.Contains(line.UnsupportedArms, arm) {
				continue
			}
			line.Fields[arm] = overrides.Field{RequireOne: true}
		}
	}
}
