package generator

import (
	"fmt"
	"slices"
	"strings"

	"github.com/coralogix/coralogix-management-sdk/iac/issue"
	"github.com/coralogix/coralogix-management-sdk/iac/model"
	"github.com/coralogix/terraform-provider-coralogix/tools/iac-codegen/internal/overrides"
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
// resource states it with a line of the behavior-overrides file, and a field that has a line of its own
// is left as the line says: a field of a released resource that has no line follows the contract, as
// every other field without a line does, so the API can add such a field with no edit of the file.
//
// The rule covers a field of a nested object that is not inside a list, a set, a map, or a oneOf,
// and that is not an arm of a oneOf group of its object: a plan modifier of an item cannot address
// the item that the state holds, and an arm is the choice of the configuration. A top-level field
// is not covered: the contract check refuses it with FIELD_SERVER_DEFAULT_UNDECLARED before this
// step runs. The same shape inside a list, set, or map item or inside a oneOf would come out as
// plain Optional and fail the apply, so the returned report refuses it at check time.
func markServerFilled(r *model.Resource, file *overrides.File) issue.Report {
	w := &fillWalk{file: file, seen: map[fillVisit]bool{}, marked: map[*model.Field]bool{}}
	for _, f := range r.Fields {
		w.walk(r.Name, []string{f.Name}, f.Type, "")
	}
	// A component can be reused as a nested object and as a collection item. The walk decides every
	// place before it changes anything: marking a field first would make serverFilled false at the next
	// place, and the refusal of that place would be lost.
	for _, f := range w.fields {
		for _, a := range []*model.Attrs{&f.Attrs, f.Create, f.Update} {
			// The request views of the type read the attributes of their own request, as a computed
			// line sets them in the response and in each request.
			if a != nil {
				a.Computed = true
				a.KeepState = true
			}
		}
	}
	return w.report
}

// fillVisit is a type that the walk has visited, and the place that it was visited from.
type fillVisit struct {
	t      *model.Type
	inside string
}

// fillWalk holds what the walk of markServerFilled found.
type fillWalk struct {
	file *overrides.File // the behavior-overrides file of a released resource, or nil
	// match tells whether a field is one that the server fills in. markServerFilled looks for the
	// fields that nothing has marked yet; checkFilledAttributes looks for the shape, marked or not.
	match  func(*model.Field) bool
	seen   map[fillVisit]bool
	marked map[*model.Field]bool
	fields []*model.Field // the fields to mark, in the order found
	report issue.Report
}

// walk collects the fields under t that the server fills in, or reports them. inside names the place
// that makes the fields unmarkable ("a list, set, or map item" or "a oneOf"), or is "" where they can be
// marked. It changes no field.
func (w *fillWalk) walk(resource string, path []string, t *model.Type, inside string) {
	if t == nil {
		return
	}
	// A type is visited once from each kind of place, so a component that is reused in a nested
	// object and in an item is checked at both, and a recursive component ends.
	visit := fillVisit{t, inside}
	if w.seen[visit] {
		return
	}
	w.seen[visit] = true
	switch t.Kind {
	case model.Object:
		var arms []string
		for _, g := range t.Groups {
			arms = append(arms, g.Arms...)
		}
		for _, f := range t.Fields {
			child := append(slices.Clone(path), f.Name)
			if !slices.Contains(arms, f.Name) && serverFilled(f) && !hasFieldLine(w.file, t.Schema, f.Name) {
				if inside != "" {
					w.report = append(w.report, serverFilledInsideIssue(resource, child, inside))
				} else if !w.marked[f] {
					w.marked[f] = true
					w.fields = append(w.fields, f)
				}
			}
			w.walk(resource, child, f.Type, inside)
		}
	case model.OneOf:
		for _, f := range t.Fields {
			w.walk(resource, append(slices.Clone(path), f.Name), f.Type, "a oneOf")
		}
	case model.List, model.Set, model.Map:
		w.walk(resource, append(slices.Clone(path), "[]"), t.Elem, "a list, set, or map item")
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

// hasFieldLine reports whether the behavior-overrides file of a released resource has a line for the
// field of the component. The line states what the released resource did.
func hasFieldLine(file *overrides.File, component, field string) bool {
	if file == nil {
		return false
	}
	_, ok := file.Types[component].Fields[field]
	return ok
}

// serverFilled reports whether the nested field is an object, list, or set that the requests may
// omit and the response requires, and that nothing has marked computed yet.
func serverFilled(f *model.Field) bool {
	return !f.Attrs.Computed && fillShape(f)
}

// fillShape reports whether the contract has the shape of a field that the server fills in: an
// object, list, or set that the response requires and that Create and Update do not require. A
// field that is marked computed has the same shape, so the schema builder asks for it again.
func fillShape(f *model.Field) bool {
	switch f.Type.Kind {
	case model.Object, model.List, model.Set:
	default:
		return false
	}
	if f.Behavior != model.Normal || f.Attrs.ReadOnly || !f.Attrs.Required || f.Attrs.Default != nil {
		return false
	}
	if f.Create == nil || f.Create.Required || f.Create.ReadOnly || f.Create.Default != nil {
		return false
	}
	return f.Update == nil || (!f.Update.Required && !f.Update.ReadOnly && f.Update.Default == nil)
}

// checkFilledAttributes fails when the schema does not hold every field that the server fills in as an
// attribute that keeps the stored value. The contract states the fields, and markServerFilled and the
// schema builder must agree on them: a field that came out as plain Optional would fail the apply with
// "was null, but now ...". The change probe relies on this check, because plain Optional is no error
// of the contract.
func checkFilledAttributes(r *model.Resource, file *overrides.File, out *tfResource) error {
	var names []string
	for _, f := range r.Fields {
		names = fillPlacements(names, file, f.Type, "", map[*model.Type]bool{})
	}
	var count func(attrs []*tfAttr) int
	count = func(attrs []*tfAttr) int {
		n := 0
		for _, a := range attrs {
			if a.ServerFilled {
				n++
			}
			n += count(a.Attributes)
		}
		return n
	}
	if want, got := len(names), count(out.Attributes); want != got {
		return fmt.Errorf("the contract has %d nested fields that the server fills in (%s), and the schema keeps the stored value of %d: the others would fail the apply with \"was null, but now ...\"", want, strings.Join(names, ", "), got)
	}
	return nil
}

// fillPlacements appends the name of each place under t where a field has the shape of a field that the
// server fills in and no line of its own: a place, not a type, because a component that two fields refer
// to has an attribute in each. inside is "" where the field can be marked. onPath holds the types of the
// walk so far, so a recursive component ends.
func fillPlacements(names []string, file *overrides.File, t *model.Type, inside string, onPath map[*model.Type]bool) []string {
	if t == nil || onPath[t] {
		return names
	}
	onPath[t] = true
	defer delete(onPath, t)
	switch t.Kind {
	case model.Object:
		var arms []string
		for _, g := range t.Groups {
			arms = append(arms, g.Arms...)
		}
		for _, f := range t.Fields {
			if inside == "" && !slices.Contains(arms, f.Name) && fillShape(f) && !hasFieldLine(file, t.Schema, f.Name) {
				names = append(names, f.Name)
			}
			names = fillPlacements(names, file, f.Type, inside, onPath)
		}
	case model.OneOf:
		for _, f := range t.Fields {
			names = fillPlacements(names, file, f.Type, "a oneOf", onPath)
		}
	case model.List, model.Set, model.Map:
		names = fillPlacements(names, file, t.Elem, "a list, set, or map item", onPath)
	}
	return names
}
