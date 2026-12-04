package generator

import (
	"slices"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
)

// markServerFilled finds the nested objects, lists, and sets of a new resource that the requests
// may leave out and that the response always has: the server stores a value when the request omits
// the field, and every Get returns it. Terraform renders such a field as Optional and Computed with
// UseStateForUnknown, the way a released resource states it with a computed line. Plain Optional
// would fail the apply with "was null, but now ..." when the configuration omits the field.
//
// The contract states it in two places. Create and Update do not require the field, and the
// response requires it (it is in the "required" list of the response component). A field with a
// default is a server default instead, and a readOnly field is computed already. A released
// resource states it with a line of the behavior-overrides file, so only a new resource is marked.
//
// The rule covers a field of a nested object that is not inside a list, a set, a map, or a oneOf,
// and that is not an arm of a oneOf group of its object: a plan modifier of an item cannot address
// the item that the state holds, and an arm is the choice of the configuration. A top-level field
// is not covered.
func markServerFilled(r *model.Resource) {
	seen := map[*model.Type]bool{}
	for _, f := range r.Fields {
		walkServerFilled(f.Type, false, seen)
	}
}

func walkServerFilled(t *model.Type, protected bool, seen map[*model.Type]bool) {
	if t == nil {
		return
	}
	if !protected {
		if seen[t] {
			return
		}
		seen[t] = true
	}
	switch t.Kind {
	case model.Object:
		var arms []string
		for _, g := range t.Groups {
			arms = append(arms, g.Arms...)
		}
		for _, f := range t.Fields {
			if !protected && !slices.Contains(arms, f.Name) && serverFilled(f) {
				// The request views of the type read the attributes of their own request, as a
				// computed line sets them in the response and in each request.
				for _, a := range []*model.Attrs{&f.Attrs, f.Create, f.Update} {
					if a != nil {
						a.Computed = true
						a.KeepState = true
					}
				}
			}
			walkServerFilled(f.Type, protected, seen)
		}
	case model.OneOf:
		for _, f := range t.Fields {
			walkServerFilled(f.Type, true, seen)
		}
	case model.List, model.Set, model.Map:
		walkServerFilled(t.Elem, true, seen)
	}
}

// serverFilled reports whether the nested field is an object, list, or set that the requests may
// omit and the response requires.
func serverFilled(f *model.Field) bool {
	switch f.Type.Kind {
	case model.Object, model.List, model.Set:
	default:
		return false
	}
	if f.Behavior != model.Normal || f.Attrs.Computed || f.Attrs.ReadOnly || !f.Attrs.Required || f.Attrs.Default != nil {
		return false
	}
	if f.Create == nil || f.Create.Required || f.Create.ReadOnly || f.Create.Default != nil {
		return false
	}
	return f.Update == nil || (!f.Update.Required && !f.Update.ReadOnly && f.Update.Default == nil)
}
