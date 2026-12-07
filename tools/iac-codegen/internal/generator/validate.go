package generator

import (
	"fmt"
	"slices"
)

// addValidatePlan adds validate.go when the Create or the Update call takes validate_only.
func addValidatePlan(data *tfResource, files map[string]string) {
	if !data.CRUD.ValidatePlan {
		return
	}
	files["validate.go"] = "validate.go.tmpl"
	data.ReplacePaths = replacePaths(data.Attributes, "tftypes.NewAttributePath()")
}

// replacePaths returns the Go expressions of the tftypes paths whose change replaces the resource.
// The resource-level ModifyPlan does not see the RequiresReplace of the attribute plan modifiers,
// so validate.go compares these paths itself. An immutable attribute outside a collection gives its
// own path. A list, set, or map that holds one gives the path of the collection: an item has no
// stable path. A change of the collection then counts as a replace, so the check is skipped, which
// is the safe side.
func replacePaths(attrs []*tfAttr, parent string) []string {
	var out []string
	for _, a := range attrs {
		at := fmt.Sprintf("%s.WithAttributeName(%q)", parent, a.Name)
		switch {
		case replaces(a):
			out = append(out, at)
		case a.Kind == "SingleNested":
			out = append(out, replacePaths(a.Attributes, at)...)
		case len(a.Attributes) > 0 && slices.ContainsFunc(a.Attributes, holdsReplace):
			out = append(out, at)
		}
	}
	return out
}

// holdsReplace reports whether a or a descendant of a replaces the resource when it changes.
func holdsReplace(a *tfAttr) bool {
	return replaces(a) || slices.ContainsFunc(a.Attributes, holdsReplace)
}
