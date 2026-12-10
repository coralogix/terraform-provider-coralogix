package generator

import (
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
	"github.com/coralogix/coralogix-management-sdk/iac/sdkcheck"
	"github.com/coralogix/terraform-provider-coralogix/tools/iac-codegen/internal/overrides"
	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
)

// switchData is the api.switch key as the templates use it.
type switchData struct {
	Attr        string // Terraform attribute of the field
	TrueMethod  string // SDK method that sets the field to true
	FalseMethod string // SDK method that sets the field to false
}

// switchOf returns the api.switch key of a file, or nil.
func switchOf(file *overrides.File) *overrides.Switch {
	if file == nil {
		return nil
	}
	return file.API.Switch
}

// switchField returns the resource field of the api.switch key, or nil.
func switchField(r *model.Resource, file *overrides.File) *model.ResourceField {
	w := switchOf(file)
	if w == nil {
		return nil
	}
	i := slices.IndexFunc(r.Fields, func(f *model.ResourceField) bool { return f.Name == w.Field })
	if i < 0 {
		return nil
	}
	return r.Fields[i]
}

// switchIssue checks the api.switch key: a singleton, a top-level bool field of the resource
// response that no write request holds, and two operations that are each a POST with no
// parameter and no body. It returns nil without the key.
func switchIssue(doc *v3.Document, r *model.Resource, file *overrides.File) error {
	w := switchOf(file)
	if w == nil {
		return nil
	}
	if !r.Singleton {
		return fmt.Errorf("api.switch: %s is not a singleton; the switch operations take no id", r.Name)
	}
	f := switchField(r, file)
	if f == nil {
		return fmt.Errorf("api.switch: the resource %s has no field %q", r.Name, w.Field)
	}
	if f.Type == nil || f.Type.Kind != model.Bool {
		return fmt.Errorf("api.switch: the field %q is not a bool", w.Field)
	}
	if f.Create != nil || f.Update != nil {
		return fmt.Errorf("api.switch: a write request holds the field %q, so the write sets it", w.Field)
	}
	for _, id := range []string{w.True, w.False} {
		if err := switchOperationIssue(doc, id); err != nil {
			return fmt.Errorf("api.switch: %w", err)
		}
	}
	return nil
}

// switchOperationIssue checks that the operation is a POST with no parameter and no body.
func switchOperationIssue(doc *v3.Document, id string) error {
	if doc.Paths == nil || doc.Paths.PathItems == nil {
		return fmt.Errorf("the contract has no operation %q", id)
	}
	for _, item := range doc.Paths.PathItems.FromOldest() {
		for method, op := range item.GetOperations().FromOldest() {
			if op.OperationId != id {
				continue
			}
			if !strings.EqualFold(method, http.MethodPost) {
				return fmt.Errorf("the operation %q is a %s, not a POST", id, strings.ToUpper(method))
			}
			if len(op.Parameters) != 0 || len(item.Parameters) != 0 || op.RequestBody != nil {
				return fmt.Errorf("the operation %q takes a parameter or a body", id)
			}
			if !emptyOKResponse(op) {
				return fmt.Errorf("the operation %q does not return an empty object", id)
			}
			return nil
		}
	}
	return fmt.Errorf("the contract has no operation %q", id)
}

// switchPath is the ref path of a switch operation.
func switchPath(value bool) string { return fmt.Sprintf("switch.%t", value) }

// switchSDKNames adds the SDK refs of the two switch operations, so the SDK check finds out
// whether the client has their methods and whether each returns an empty object.
func switchSDKNames(refs []sdkcheck.Ref, file *overrides.File) ([]sdkcheck.Ref, error) {
	w := switchOf(file)
	if w == nil {
		return refs, nil
	}
	ix, err := indexRefs(refs)
	if err != nil {
		return nil, err
	}
	client, err := ix.typeRef("resource")
	if err != nil {
		return nil, err
	}
	out := slices.Clone(refs)
	for _, value := range []bool{true, false} {
		id := w.False
		if value {
			id = w.True
		}
		method := model.GoName(id)
		builder := "Api" + method + "Request"
		path := switchPath(value)
		out = append(out,
			sdkcheck.Ref{Path: path, Kind: sdkcheck.KindMethod, Pkg: client.Pkg, Owner: client.Name, Name: method,
				Want: "func(ctx context.Context) " + builder, Rule: sdkcheck.RuleOperationID},
			sdkcheck.Ref{Path: path, Kind: sdkcheck.KindType, Pkg: client.Pkg, Name: builder, Rule: sdkcheck.RuleOperationID},
			sdkcheck.Ref{Path: path, Kind: sdkcheck.KindMethod, Pkg: client.Pkg, Owner: builder, Name: "Execute",
				Want: "func() (map[string]interface{}, *http.Response, error)", Rule: sdkcheck.RuleEmptyObject})
	}
	return out, nil
}

// buildSwitch returns the template data of the api.switch key, or nil.
func buildSwitch(r *model.Resource, ix *refIndex, client string, file *overrides.File) (*switchData, error) {
	f := switchField(r, file)
	if f == nil {
		return nil, nil
	}
	out := &switchData{Attr: tfName(f.Name)}
	if line, ok := file.Types[r.Name].Fields[f.Name]; ok && line.Name != "" {
		out.Attr = line.Name
	}
	for _, value := range []bool{true, false} {
		method, err := ix.methodRef(switchPath(value), client)
		if err != nil {
			return nil, fmt.Errorf("api.switch: %w", err)
		}
		if value {
			out.TrueMethod = method.Name
		} else {
			out.FalseMethod = method.Name
		}
	}
	return out, nil
}

// markSwitch makes the attribute of the api.switch field optional and computed: the user can set
// it, and a configuration that leaves it out keeps the value that the resource has, so the plan
// keeps the state value.
func markSwitch(attrs []*tfAttr, r *model.Resource, file *overrides.File) error {
	f := switchField(r, file)
	if f == nil {
		return nil
	}
	name := tfName(f.Name)
	if line, ok := file.Types[r.Name].Fields[f.Name]; ok && line.Name != "" {
		name = line.Name
	}
	i := slices.IndexFunc(attrs, func(a *tfAttr) bool { return a.Name == name })
	if i < 0 {
		return fmt.Errorf("api.switch: the schema has no attribute %q", name)
	}
	a := attrs[i]
	a.Required, a.Optional, a.Computed = false, true, true
	if modifier := "boolplanmodifier.UseStateForUnknown()"; !containsString(a.Modifiers, modifier) {
		a.Modifiers = append(a.Modifiers, modifier)
	}
	return nil
}

// emptyOKResponse reports whether the 200 response of an operation is an object with no
// properties, as the OpenAPI fork writes google.protobuf.Empty.
func emptyOKResponse(op *v3.Operation) bool {
	if op.Responses == nil || op.Responses.Codes == nil {
		return false
	}
	ok := op.Responses.Codes.GetOrZero("200")
	if ok == nil || ok.Content == nil {
		return false
	}
	for _, media := range ok.Content.FromOldest() {
		if media.Schema == nil {
			return false
		}
		schema, err := media.Schema.BuildSchema()
		return err == nil && slices.Contains(schema.Type, "object") && (schema.Properties == nil || schema.Properties.Len() == 0) && len(schema.AllOf) == 0 && len(schema.OneOf) == 0
	}
	return false
}
