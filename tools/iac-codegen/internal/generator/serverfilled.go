package generator

import (
	"fmt"
	"slices"
	"strings"

	"github.com/coralogix/coralogix-management-sdk/iac/issue"
	"github.com/coralogix/coralogix-management-sdk/iac/model"
)

// markServerFilled finds the nested objects, lists, and sets of a new resource that the requests
// may leave out and that the response always has: the server stores a value when the request omits
// the field, and every Get returns it. Terraform renders such a field as Optional and Computed with
// UseNonNullStateForUnknown, the way a released resource states it with a computed line. Plain
// Optional would fail the apply with "was null, but now ..." when the configuration omits the field.
//
// The contract states it in two places. Create and Update do not require the field, and the
// response requires it (it is in the "required" list of the response component). A field with a
// default is a server default instead, and a readOnly field is computed already. A released
// resource states it with a line of the behavior-overrides file, so only a new resource is marked.
//
// The rule covers a field of a nested object that is not inside a list, a set, a map, or a oneOf,
// and that is not an arm of a oneOf group of its object: a plan modifier of an item cannot address
// the item that the state holds, and an arm is the choice of the configuration. A top-level field
// is not covered: the contract check refuses it with FIELD_SERVER_DEFAULT_UNDECLARED before this
// step runs. The same shape inside a list, set, or map item or inside a oneOf would come out as
// plain Optional and fail the apply, so the returned report refuses it at check time.
func markServerFilled(r *model.Resource) issue.Report {
	seen := map[*model.Type]bool{}
	var report issue.Report
	for _, f := range r.Fields {
		walkServerFilled(r.Name, []string{f.Name}, f.Type, "", seen, &report)
	}
	return report
}

// walkServerFilled marks the fields under t, or reports them. inside names the place that makes the
// fields unmarkable ("a list, set, or map item" or "a oneOf"), or is "" where they can be marked.
func walkServerFilled(resource string, path []string, t *model.Type, inside string, seen map[*model.Type]bool, report *issue.Report) {
	if t == nil {
		return
	}
	if inside == "" {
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
			child := append(slices.Clone(path), f.Name)
			if !slices.Contains(arms, f.Name) && serverFilled(f) {
				if inside != "" {
					*report = append(*report, serverFilledInsideIssue(resource, child, inside))
				} else {
					// The request views of the type read the attributes of their own request, as a
					// computed line sets them in the response and in each request.
					for _, a := range []*model.Attrs{&f.Attrs, f.Create, f.Update} {
						if a != nil {
							a.Computed = true
							a.KeepState = true
						}
					}
				}
			}
			walkServerFilled(resource, child, f.Type, inside, seen, report)
		}
	case model.OneOf:
		for _, f := range t.Fields {
			walkServerFilled(resource, append(slices.Clone(path), f.Name), f.Type, "a oneOf", seen, report)
		}
	case model.List, model.Set, model.Map:
		walkServerFilled(resource, append(slices.Clone(path), "[]"), t.Elem, "a list, set, or map item", seen, report)
	}
}

// serverFilledInsideIssue refuses a field that the server would fill in inside a place where the
// generated schema cannot keep the stored value: it would be plain Optional, and an apply that
// leaves the field out would fail with "was null, but now ...".
func serverFilledInsideIssue(resource string, path []string, inside string) issue.Issue {
	dotted := strings.ReplaceAll(strings.Join(path, "."), ".[]", "[]")
	return issue.Issue{
		Code:        "FIELD_SERVER_FILLED_UNSUPPORTED",
		Location:    "components.schemas." + resource + "." + dotted,
		Message:     fmt.Sprintf("The field is optional in Create and Update but required in Get, so the server fills it in, and it is inside %s, where the schema cannot keep the stored value.", inside),
		Remediation: "Declare the exact OpenAPI default, take the field out of the response's required list, or make it required in Create and Update.",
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
