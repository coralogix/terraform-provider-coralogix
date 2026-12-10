// Package overrides reads behavior-overrides.yaml. The file lists where a
// resource that users already have differs from the API contract. A new API
// field never needs a line.
//
// The reader is strict. An unknown key is an error. The generator also fails
// when a line matches nothing in the API contract, so a stale line cannot stay.
package overrides

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"reflect"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
	iacoverrides "github.com/coralogix/coralogix-management-sdk/iac/overrides"
	"go.yaml.in/yaml/v4"
)

// DeprecationText is the warning of an attribute that the contract marks deprecated.
const DeprecationText = "The Coralogix API deprecates this attribute. A future version may remove it."

// FileName is the name of the file. It sits in the output directory of the resource.
const FileName = "behavior-overrides.yaml"

// ModeExisting is the only mode. The file exists for a resource that users already have.
const ModeExisting = "existing"

// File is the content of behavior-overrides.yaml.
type File struct {
	// PlainNewValues makes FillEnum name a new enum value that no single style of the names entries
	// names by the plain rule (the value in lower case), where it would stop with UndecidedNames.
	// The tfgen commands set it, so an API that adds a value needs no edit of this file. It is not
	// a key of the file.
	PlainNewValues bool `yaml:"-"`
	// ReplaceOnArmChange makes a change of the selected arm of a oneOf at the top level of the
	// resource replace it, for an API that keeps the arm of a resource for its lifetime: its Update
	// refuses another arm (the type of a webhook). A change inside the selected arm stays an update.
	// Each arm must be an object.
	ReplaceOnArmChange bool `yaml:"replaceOnArmChange"`
	// AfterFlatten gives a released resource a hook that can project API fields into
	// Terraform attributes after the generated conversion. The data source runs it too.
	AfterFlatten bool `yaml:"afterFlatten"`
	// ModifyPlan gives a released resource a hook that runs at the end of the plan, for a planned
	// value that no plan modifier of one attribute can state: one that reads another attribute, or
	// that changes values inside the items of a set.
	ModifyPlan bool `yaml:"modifyPlan"`
	// KeepUnsetComputedState makes the plan equal the state when the two differ only in unknown
	// values that the configuration does not set. Terraform marks every computed attribute that the
	// configuration leaves out unknown as soon as anything changes, and for an optional and computed
	// object that the server fills (a copy of another field) it also plans a change from the state
	// to null, because a nested value that the user can set looks as if the configuration wrote it.
	// Without this key such an attribute shows "known after apply" on every plan.
	KeepUnsetComputedState bool `yaml:"keepUnsetComputedState"`
	// ReadEmptyAs: "null" reads an empty list or set of objects or strings as null in every object of the
	// resource, as a released resource did for the repeated fields of its API: the API cannot tell an
	// empty list from a missing one, and a configuration that leaves the attribute out must plan no
	// change for a dashboard whose list the API returns as []. A configured empty list keeps its form
	// through the prior value, as for a readEmptyAs line. A line of a field can still set readNullAs.
	ReadEmptyAs string `yaml:"readEmptyAs"`
	// GetHooks gives a released resource two hooks around its Get call: Get replaces the call, to
	// add a query parameter or to retry it, and AfterGet receives the whole Get response, with the
	// values that sit next to the resource. The data source runs them too. A singleton has no
	// such hooks.
	GetHooks bool `yaml:"getHooks"`
	// ReadAfterWrite makes Create and Update read the resource with Get after a write whose response
	// already holds the resource, so that AfterGet sees what a Read sees. Without it, the state after
	// a write holds no value that comes from the values next to the resource in the Get response,
	// and a later Read or import adds it, which makes an import check of the same state fail. A
	// failed read does not fail the write: the write response stands. It needs getHooks, and has no
	// effect on a call that already reads back (a Create response that holds only the id, an
	// Update response with no fields).
	ReadAfterWrite bool `yaml:"readAfterWrite"`
	// EnumValuesInDescription appends the accepted Terraform values of an enum attribute to its
	// description: ` Valid values: ["A" "B"].`, as the released handwritten resources wrote them.
	// The list is the one of the validator. A description that a field line states, or that
	// already says "Valid values", stays as it is.
	EnumValuesInDescription bool `yaml:"enumValuesInDescription"`
	// Resource is the OpenAPI component of the resource. It must match the
	// generator's --resource flag, so a file cannot be used for the wrong resource.
	Resource string `yaml:"resource"`
	// Mode is "existing".
	Mode string `yaml:"mode"`
	// MarkdownDescription is the released description of the resource.
	MarkdownDescription string `yaml:"markdownDescription"`
	// Schema is the Terraform schema version and how old state is upgraded.
	Schema Schema `yaml:"schema"`
	// API describes the parts of the HTTP contract that differ from a new resource.
	API API `yaml:"api"`
	// Validators says which validators the generated resource has.
	Validators Validators `yaml:"validators"`
	// Types has one entry per OpenAPI component.
	Types map[string]Type `yaml:"types"`
	// Enums has one entry per OpenAPI enum component.
	Enums map[string]Enum `yaml:"enums"`
	// Unwrap lists the components with one property that the released resource shows as the
	// value of that property, for example LuceneQuery in {"luceneQuery": {"value": "error"}}. It
	// applies in every place that has no unwrap key on its field line.
	Unwrap []string `yaml:"unwrap"`
	// Inlined is what the generator derives from the upsert and inline lines. It is not a key of
	// the file.
	Inlined *Inlined `yaml:"-"`
	// PlaceClones is what the generator derives from the at lines that inline a field: the copies of
	// components that the places hold. It is not a key of the file.
	PlaceClones []*PlaceClone `yaml:"-"`
	// Distributed is what the generator derives from the distributeTo lines: the lists that the
	// resource no longer holds. It is not a key of the file.
	Distributed []*Distribution `yaml:"-"`
	// TypeName is the released resource type name without the provider prefix, for example
	// "slo_v2" for coralogix_slo_v2. "" names the resource after its OpenAPI component.
	TypeName string `yaml:"typeName"`
	// SingletonID says where the id attribute of a singleton (Get has no path parameter) comes
	// from: fixed, the released fixed value, or fromAPI, the id field that only the server sets.
	// Without the key, the id is the resource type name.
	SingletonID *SingletonID `yaml:"singletonID"`
	// Groups are required Terraform objects that the API does not have. Each holds top-level
	// fields of the resource, for example sli = {request_based_metric_sli = ...} for the
	// requestBasedMetricSli field of the API.
	Groups map[string]Group `yaml:"groups"`
	// UpdateMask: "omit" sends no updateMask in the Update body (api.updateMaskInBody), as a
	// released resource that never sent one did. An Update that has no mask (api.methods.update:
	// POST) needs this line: the model records that there is no mask, and this line states which
	// fields the tool sends. The server then updates every field present in
	// the body, so removing an optional attribute from the configuration cannot clear it. The key
	// also states that the server replaces the whole value of each field in the body, nested
	// objects included: a removed nested attribute is cleared. A server that merged nested
	// objects would keep it, and the generator cannot check that.
	UpdateMask string `yaml:"updateMask"`
	// DataSource is the data source of the resource. Without it, a released resource gets no
	// generated data source.
	DataSource *DataSource `yaml:"dataSource"`
}

// UpdateMaskOmit is the updateMask value that sends no update mask.
const UpdateMaskOmit = "omit"

// API is the api section of the file: the API keys of the iac module.
type API struct {
	iacoverrides.API `yaml:",inline"`
	// Switch sets a bool field of the resource with two operations of its own, for an API whose
	// write requests do not hold the field: one operation sets it to true, the other to false.
	Switch *Switch `yaml:"switch"`
}

// Switch is the api.switch key: a top-level bool field of the resource response that no write
// request holds, and the operations that set it. Each operation is a POST that takes no parameter
// and no body, and returns an empty object. Terraform shows the field as an optional and computed
// attribute. After Create and Update, the resource calls the operation of the planned value when
// the read after the write returns the other value, and reads the resource again.
type Switch struct {
	// Field is the property of the resource response, for example disabled.
	Field string `yaml:"field"`
	// True is the operationId that sets the field to true, False the one that sets it to false.
	True  string `yaml:"true"`
	False string `yaml:"false"`
}

// updateByPOST reports whether api.methods.update is POST: an Update that has no update mask.
func (a API) updateByPOST() bool {
	return a.Methods != nil && a.Methods.Update == "POST"
}

// OperationNone is the api.operations.delete value of an API that cannot remove the resource.
const OperationNone = "none"

// Check checks the API keys. api.operations with delete: none is a singleton that one call sets,
// for example GET and POST on /logs/data-setup/v2: create and update name that call, and no other
// key names an operation or the id.
func (a API) Check() error {
	if err := a.API.Check(); err != nil {
		return err
	}
	if w := a.Switch; w != nil && (w.Field == "" || w.True == "" || w.False == "" || w.True == w.False) {
		return errors.New("api.switch needs field, and two different operations in true and false")
	}
	o := a.Operations
	if o == nil || o.Delete != OperationNone {
		return nil
	}
	if o.Create != o.Update {
		return errors.New("api.operations.delete: none is for a singleton that one call sets: create and update must name the same operation")
	}
	if a.RequestWrapper != "" || a.UpdateIDInBody || a.ClientSetID || a.ServerSetID || a.IDProperty != "" || a.CustomMethods || a.UpdateMaskInBody {
		return errors.New("api.operations with delete: none is a singleton that one call sets: it cannot have requestWrapper, updateIDInBody, clientSetID, serverSetID, idProperty, customMethods, or updateMaskInBody")
	}
	return nil
}

// Inlined is, for each inlined top-level field, the API object that holds it in the Create body,
// the Update body, and the resource response. The generator reads the contract with each inlined
// object replaced by its fields, so the model sees top-level fields; the renderer reads and writes
// them through the object.
type Inlined struct {
	Create, Update, Get map[string]Parent
	// Nested is, for each component other than the resource whose object field is inlined, the
	// object that holds each moved field: component, then field. A request component that holds the
	// same object under the same name is inlined too, so it has its own entry.
	Nested map[string]map[string]Parent
}

// Parent is the object field of the API that holds an inlined top-level field.
type Parent struct {
	Field  string // API property of the object, for example "s3"
	Schema string // component of the object
	// Arm: the object is an arm of a oneOf group of the resource response, and the file skips the
	// other arms. When Get returns no such object, the resource does not exist.
	Arm bool
	// Kept are the API properties of the other arms of that oneOf group, joined by a comma, which
	// stay beside the fields of the inlined arm (a nested component only). The fields of the arm
	// conflict with them. A string, so that a Parent stays comparable.
	Kept string
	// Same: a field of the object has the name of the object (a nested component only), so the
	// reference of the object needs a path of its own.
	Same bool
	// Always: the object is an arm of a oneOf group whose other arms the file skips, and the line
	// says that the API always has it (a nested component only). A request always sends it, even
	// when the configuration sets none of its fields.
	Always bool
}

// ObjectPath is the SDK reference path of the object that holds the moved fields, next to the field
// at path. A field of the object that has the name of the object takes the plain path, so the
// object gets another one.
func (p Parent) ObjectPath(path string) string {
	if p.Same {
		return path + "#object"
	}
	return path
}

// KeptArms are the API properties of the arms that stay beside the inlined arm.
func (p Parent) KeptArms() []string {
	if p.Kept == "" {
		return nil
	}
	return strings.Split(p.Kept, ",")
}

// Upserts reports whether the resource is a singleton that one call sets: api.operations with
// delete: none.
func (f *File) Upserts() bool {
	return f != nil && f.API.Operations != nil && f.API.Operations.Delete == OperationNone
}

// InlinedFields returns the fields of the resource that inline lines name, in order.
func (f *File) InlinedFields() []string {
	if f == nil {
		return nil
	}
	var out []string
	for _, field := range sortedKeys(f.Types[f.Resource].Fields) {
		if f.Types[f.Resource].Fields[field].Inline {
			out = append(out, field)
		}
	}
	return out
}

// NestedInlined returns the inlined fields of each component other than the resource, in order.
func (f *File) NestedInlined() map[string][]string {
	if f == nil {
		return nil
	}
	out := map[string][]string{}
	for _, name := range sortedKeys(f.Types) {
		if name == f.Resource {
			continue
		}
		for _, field := range sortedKeys(f.Types[name].Fields) {
			if f.Types[name].Fields[field].Inline {
				out[name] = append(out[name], field)
			}
		}
	}
	return out
}

// NestedParent returns the object that holds field of the component schema, when an inline line
// moved it there, or nil.
func (f *File) NestedParent(schema, field string) *Parent {
	if f == nil || f.Inlined == nil {
		return nil
	}
	parent, ok := f.Inlined.Nested[schema][field]
	if !ok {
		return nil
	}
	return &parent
}

// CarrySkips gives a component that received a field from an inlined object the skip line of the
// object's component: a field that an inline line of a nested component moved out of an object is
// skipped when the line of the object's component skips it, and the receiving component has no
// line for it. A line of the receiving component takes precedence.
func (f *File) CarrySkips() {
	if f == nil || f.Inlined == nil {
		return
	}
	for _, schema := range sortedKeys(f.Inlined.Nested) {
		for _, field := range sortedKeys(f.Inlined.Nested[schema]) {
			if _, ok := f.Types[schema].Fields[field]; ok || !f.skippedInObject(schema, field) {
				continue
			}
			t := f.Types[schema]
			if t.Fields == nil {
				t.Fields = map[string]Field{}
			}
			t.Fields[field] = Field{Field: iacoverrides.Field{Skip: true}}
			f.Types[schema] = t
		}
	}
}

// skippedInObject reports whether the line of a component on the chain of objects that hold field
// for schema skips it.
func (f *File) skippedInObject(schema, field string) bool {
	for _, parent := range f.NestedParents(schema, field) {
		if f.Types[parent.Schema].Fields[field].Skip {
			return true
		}
	}
	return false
}

// NestedObject returns the object whose API property is name, when an inline line of the component
// schema moved fields out of it, or nil. The object is no field of the component any more.
func (f *File) NestedObject(schema, name string) *Parent {
	if f == nil || f.Inlined == nil {
		return nil
	}
	parents := f.Inlined.Nested[schema]
	for _, field := range sortedKeys(parents) {
		if parents[field].Field == name {
			parent := parents[field]
			return &parent
		}
	}
	return nil
}

// NestedParents returns the objects that hold field of the component schema, the outer one first.
// An inline line of a component whose object has an inline line of its own for the same field makes
// a chain: the moved field is inside the object of the first line, which holds it inside the object
// of the second.
func (f *File) NestedParents(schema, field string) []Parent {
	var out []Parent
	for len(out) < maxInlineDepth {
		parent := f.NestedParent(schema, field)
		if parent == nil {
			break
		}
		out = append(out, *parent)
		schema = parent.Schema
	}
	return out
}

// maxInlineDepth bounds a chain of inline lines, so that a component that holds itself ends it.
const maxInlineDepth = 8

// ParentOf returns the object that holds field in root ("create", "update", or "get"), or nil.
func (f *File) ParentOf(root, field string) *Parent {
	if f == nil || f.Inlined == nil {
		return nil
	}
	m := map[string]map[string]Parent{"create": f.Inlined.Create, "update": f.Inlined.Update, "get": f.Inlined.Get}[root]
	parent, ok := m[field]
	if !ok {
		return nil
	}
	return &parent
}

// SingletonID is where the id attribute of a singleton comes from. Exactly one key is set.
type SingletonID struct {
	// Fixed is the released fixed id, for example "archive-logs-settings".
	Fixed string `yaml:"fixed"`
	// FromAPI: the API resource has an id field that only the server sets. The id attribute then
	// holds that value, and Create, Get, Update, and Delete still take no id. Mark the field
	// readOnly. The id must be a string.
	FromAPI bool `yaml:"fromAPI"`
}

// IDFromAPI reports whether the id attribute of the singleton is the id that the server sets.
func (f *File) IDFromAPI() bool { return f != nil && f.SingletonID != nil && f.SingletonID.FromAPI }

// FixedID returns the released fixed id of the singleton, or "" for the resource type name.
func (f *File) FixedID() string {
	if f == nil || f.SingletonID == nil {
		return ""
	}
	return f.SingletonID.Fixed
}

// Group is a required Terraform object that holds top-level fields of the resource.
type Group struct {
	// Fields are the API names of the top-level fields in the object.
	Fields []string `yaml:"fields"`
	// MarkdownDescription is the released description of the object.
	MarkdownDescription string `yaml:"markdownDescription"`
	// RequireOne: the fields are the arms of a oneOf of the resource, and the user must set one.
	// The arms then check each other with ExactlyOneOf instead of ConflictsWith.
	RequireOne bool `yaml:"requireOne"`
	// Optional makes the object optional, for a released attribute that the user may leave out and
	// that the API has as plain fields. Expand sends none of its fields when it is null, and
	// flatten reads it as null when the response has none of them, so every field must be one that
	// the SDK holds by pointer, or a list or a map. The fields inside stay as their lines say.
	Optional bool `yaml:"optional"`
	// Computed, with optional, makes the object Optional and Computed: the plan is unknown when
	// the configuration leaves it out, and the model holds it as a types.Object.
	Computed bool `yaml:"computed"`
	// UseStateForUnknown, with computed, keeps the state value of the object when the
	// configuration leaves it out.
	UseStateForUnknown bool `yaml:"useStateForUnknown"`
	// Groups, in a group of the resource, are groups inside the group: each holds one arm of a
	// oneOf whose other arms are fields of the group itself.
	Groups map[string]Group `yaml:"groups"`
	// TypedArms, in a group of the resource, shows the group, which holds every arm of a oneOf
	// of objects without fields, as one object: a type attribute that names the arm.
	TypedArms *TypedArms `yaml:"typedArms"`
	// KeepPriorArm keeps the arm that the user wrote. The API can answer another arm than the one
	// that the plan or the state has (it answers a folder path with a folder id). When the prior
	// value has a field that the response lacks, and the response has a field that the prior value
	// lacks, flatten keeps the prior value. With no prior value (an import), the response is used.
	KeepPriorArm bool `yaml:"keepPriorArm"`
}

// check checks the keys of a group that change its mode.
func (g Group) check() error {
	switch {
	case g.Computed && !g.Optional:
		return errors.New("computed needs optional: true: a required object cannot be computed")
	case g.UseStateForUnknown && !g.Computed:
		return errors.New("useStateForUnknown needs computed: true: only a computed object is unknown in a plan")
	case g.KeepPriorArm && (g.Computed || g.TypedArms != nil):
		return errors.New("keepPriorArm does not go with computed or typedArms: the prior value of those groups is not read")
	case g.KeepPriorArm && len(g.Fields)+len(g.Groups) < 2:
		return errors.New("keepPriorArm needs two or more fields: it keeps the arm that the API does not answer")
	}
	return nil
}

// checkInner checks a group inside a group of the resource: it holds the one arm of a oneOf,
// so the keys that give a group a mode of its own do not apply.
func (g Group) checkInner() error {
	switch {
	case g.Computed || g.UseStateForUnknown || g.RequireOne || len(g.Groups) != 0 || g.TypedArms != nil || g.KeepPriorArm:
		return errors.New("a group inside a group takes fields, optional, and markdownDescription only")
	}
	return nil
}

var tfNamePattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// GroupOf returns the group that holds the top-level field, or "". A field of a group inside a
// group is held by the outer group too.
func (f *File) GroupOf(field string) string {
	if f == nil {
		return ""
	}
	for _, name := range sortedKeys(f.Groups) {
		g := f.Groups[name]
		if slices.Contains(g.Fields, field) || g.InnerOf(field) != "" {
			return name
		}
	}
	return ""
}

// InnerOf returns the group inside the group that holds the field, or "".
func (g Group) InnerOf(field string) string {
	for _, name := range sortedKeys(g.Groups) {
		if slices.Contains(g.Groups[name].Fields, field) {
			return name
		}
	}
	return ""
}

// GroupPath returns the names of the groups that hold the top-level field, outer first, or nil.
func (f *File) GroupPath(field string) []string {
	group := f.GroupOf(field)
	if group == "" {
		return nil
	}
	if inner := f.Groups[group].InnerOf(field); inner != "" {
		return []string{group, inner}
	}
	return []string{group}
}

// GroupNames returns the group names in order.
func (f *File) GroupNames() []string {
	if f == nil {
		return nil
	}
	return sortedKeys(f.Groups)
}

func (f *File) checkGroups() error {
	if f.TypeName != "" && !tfNamePattern.MatchString(f.TypeName) {
		return fmt.Errorf("typeName %q is not a Terraform name: lower case letters, digits, and underscores", f.TypeName)
	}
	if err := checkGroupMap("groups", f.Groups); err != nil {
		return err
	}
	for _, name := range sortedKeys(f.Groups) {
		g := f.Groups[name]
		if err := g.checkTypedArms(); err != nil {
			return fmt.Errorf("groups.%s: %w", name, err)
		}
		if err := checkInnerGroups("groups."+name, g); err != nil {
			return err
		}
	}
	for _, name := range sortedKeys(f.Types) {
		if err := checkGroupMap("types."+name+".groups", f.Types[name].Groups); err != nil {
			return err
		}
		for _, group := range sortedKeys(f.Types[name].Groups) {
			g := f.Types[name].Groups[group]
			if len(g.Groups) != 0 || g.TypedArms != nil {
				return fmt.Errorf("types.%s.groups.%s: groups and typedArms are keys of a group of the resource", name, group)
			}
			if g.KeepPriorArm {
				return fmt.Errorf("types.%s.groups.%s: keepPriorArm is a key of a group of the resource", name, group)
			}
		}
	}
	return nil
}

// checkTypedArms checks the typedArms line of a type. A default is a key of the line of a group.
func (t Type) checkTypedArms() error {
	if t.TypedArms == nil {
		return nil
	}
	if t.TypedArms.Default != "" {
		return errors.New("typedArms: default is a key of the typedArms line of a group of the resource")
	}
	return t.TypedArms.check()
}

// checkTypedArms checks the typedArms line of a group of the resource. The group shows the arms as
// a type attribute, so the keys that need a value or fields in an arm, and the keys that stand for
// the arms as attributes, do not apply.
func (g Group) checkTypedArms() error {
	line := g.TypedArms
	if line == nil {
		return nil
	}
	switch {
	case line.Infer || line.AsList || line.Value != "":
		return errors.New("typedArms of a group takes field, names, and default only")
	case g.RequireOne:
		return errors.New("typedArms and requireOne cannot both be set: the type attribute is the one arm")
	case len(g.Groups) != 0:
		return errors.New("typedArms and groups cannot both be set: the group holds every arm")
	}
	return line.check()
}

// checkInnerGroups checks the groups inside the group at prefix: Terraform names, keys, and that no
// field is in the group and in a group inside it, or in two of them.
func checkInnerGroups(prefix string, g Group) error {
	if err := checkGroupMap(prefix+".groups", g.Groups); err != nil {
		return err
	}
	for _, name := range sortedKeys(g.Groups) {
		inner := g.Groups[name]
		if err := inner.checkInner(); err != nil {
			return fmt.Errorf("%s.groups.%s: %w", prefix, name, err)
		}
		for _, field := range inner.Fields {
			if slices.Contains(g.Fields, field) {
				return fmt.Errorf("%s.groups.%s: field %s is also in %s", prefix, name, field, prefix)
			}
		}
	}
	return nil
}

// checkGroupMap checks the groups at prefix: Terraform names, and each field in one group.
func checkGroupMap(prefix string, groups map[string]Group) error {
	seen := map[string]string{}
	for _, name := range sortedKeys(groups) {
		g := groups[name]
		if !tfNamePattern.MatchString(name) {
			return fmt.Errorf("%s.%s: the name is not a Terraform name: lower case letters, digits, and underscores", prefix, name)
		}
		if len(g.Fields) == 0 {
			return fmt.Errorf("%s.%s: fields is empty", prefix, name)
		}
		if err := g.check(); err != nil {
			return fmt.Errorf("%s.%s: %w", prefix, name, err)
		}
		for _, field := range g.Fields {
			if other, ok := seen[field]; ok {
				return fmt.Errorf("%s.%s: field %s is also in %s.%s", prefix, name, field, prefix, other)
			}
			seen[field] = name
		}
	}
	return nil
}

// Schema is the Terraform schema version of a released resource.
type Schema struct {
	// Version is the current schema version.
	Version int64 `yaml:"version"`
	// Upgrade has one entry per older version that users can still have in their state.
	Upgrade map[int64]Upgrade `yaml:"upgrade"`
}

// Upgrade is how state of an older schema version becomes current.
type Upgrade struct {
	// PriorSchema is the Go function that returns the frozen schema of that version:
	// the import path of its package, a dot, and the function name, for example
	// "github.com/acme/provider/internal/thing/schema.V0".
	PriorSchema string `yaml:"priorSchema"`
	// Strategy is "refresh": the upgrader reads the resource from the API, so one
	// upgrader serves every attribute that changed shape.
	Strategy string `yaml:"strategy"`
}

// PriorSchemaFunc splits PriorSchema into the import path and the function name.
func (u Upgrade) PriorSchemaFunc() (importPath, function string, ok bool) {
	i := strings.LastIndex(u.PriorSchema, ".")
	if i <= 0 || i == len(u.PriorSchema)-1 || !strings.Contains(u.PriorSchema[:i], "/") {
		return "", "", false
	}
	return u.PriorSchema[:i], u.PriorSchema[i+1:], true
}

// Validators is the validator policy of the resource.
type Validators struct {
	// Inferred: false means that no limit of the contract (minLength, maxLength,
	// minItems, ...) becomes a validator. A released provider did not check these
	// limits, and a new validator would reject configs that work today. The validators
	// of the released resource are written as field lines. true keeps the limits of the
	// contract as validators: for a resource without a released version, or one whose
	// released validators are exactly the limits of the contract. The key is required.
	Inferred *bool `yaml:"inferred"`
	// RejectUnknown: true stops Create and Update before the API call when a request value is
	// still unknown, as a new resource does. A released resource left an unknown computed
	// value out of the request, so only a resource without a released version sets it.
	RejectUnknown bool `yaml:"rejectUnknown"`
}

// Type overrides one OpenAPI object component.
type Type struct {
	// Required: [] says that the object declares no required list and means
	// "no field is required". Only the empty list is allowed.
	Required *[]string `yaml:"required"`
	// Fields overrides single fields of the object.
	Fields map[string]Field `yaml:"fields"`
	// ExtraAttributes are Terraform attributes that the API contract does not
	// have. The generator adds them to the schema and the model of this type.
	// Expand does not send them. Flatten writes a typed null. A handwritten
	// overlay reads them from configuration.
	ExtraAttributes map[string]ExtraAttribute `yaml:"extraAttributes"`
	// Groups are required Terraform objects that the API does not have, as the top-level groups,
	// each holding fields of this object, for example frequency = {daily = ...} for the daily
	// field of a recurring schedule.
	Groups map[string]Group `yaml:"groups"`
	// UnsupportedArms are oneOf arms of this object that the released resource does not
	// configure. They stay out of the schema, and flatten reports a response that selects one
	// with UnsupportedSummary and UnsupportedDetail. The three keys are set together.
	UnsupportedArms    []string `yaml:"unsupportedArms"`
	UnsupportedSummary string   `yaml:"unsupportedSummary"`
	UnsupportedDetail  string   `yaml:"unsupportedDetail"`
	// RequestWrapper is the property of the request objects of this nested component that holds
	// its fields, for a request item {"thing": {"name": ...}, "rules": ...} of a read item
	// {"name": ..., "rules": ...}. The requestAs lines of its fields are relative to it.
	RequestWrapper string `yaml:"requestWrapper"`
	// TypedArms shows this oneOf object as a type attribute plus the merged fields of its arms.
	TypedArms *TypedArms `yaml:"typedArms"`
	// UseStateForUnknown puts objectplanmodifier.UseStateForUnknown() on the object of each list
	// or set that holds this component, for a released schema that has it there. A modifier on
	// the item, unlike one on an attribute inside it, is not an attribute of the item.
	UseStateForUnknown bool `yaml:"useStateForUnknown"`
	// At states lines for the places of this component, for a component that the API uses in
	// several places and that Terraform shows differently by place: with another name for a field,
	// or with an object field inlined. The key is the API path of the holder: the component that
	// holds this one, a dot, and its field, such as `Filter.Source.metrics`.
	At map[string]Place `yaml:"at"`
}

// Place holds the field lines of a component at one place. A line is a field line: it can rename a
// field, inline it, or set any other key of a field line (required, terraformType, validators, ...)
// for this place only. A key that a line sets replaces the same key of the line of the field of the
// component.
type Place struct {
	Fields map[string]PlaceField `yaml:"fields"`
}

// PlaceField is a line of a field at a place. It has the keys of a field line.
type PlaceField = Field

// PlaceClone is a component at a place where an at line inlines a field. The generator gives the
// place a copy of the component, so that the inline line does not reach the other places. It is not
// a key of the file.
type PlaceClone struct {
	Component string // the component that the at line is on
	Holder    string // the API path of the field that holds it: Holder.field
	Name      string // the name of the copy
	Fields    map[string]PlaceField
}

// PlaceCloneOf returns the place that the copy of a component with this name is for, or nil.
func (f *File) PlaceCloneOf(name string) *PlaceClone {
	if f == nil {
		return nil
	}
	for _, c := range f.PlaceClones {
		if c.Name == name {
			return c
		}
	}
	return nil
}

// IsPlaceClone reports whether name is the name of the copy of a component at a place.
func (f *File) IsPlaceClone(name string) bool { return f.PlaceCloneOf(name) != nil }

// NeedsCopy reports whether the place needs a copy of its component: a line inlines a field, or
// sets a key other than the name. A line with a name only changes the model struct of the place.
func (p Place) NeedsCopy() bool {
	for _, f := range p.Fields {
		if f.Inline || len(f.keys()) > 1 || len(f.keys()) == 1 && f.Name == "" {
			return true
		}
	}
	return false
}

// isEmpty reports whether the type line sets nothing.
func (t Type) isEmpty() bool {
	return t.Required == nil && len(t.Fields) == 0 && len(t.ExtraAttributes) == 0 && len(t.Groups) == 0 && len(t.UnsupportedArms) == 0 &&
		t.UnsupportedSummary == "" && t.UnsupportedDetail == "" && t.RequestWrapper == "" && !t.UseStateForUnknown && t.TypedArms == nil && len(t.At) == 0
}

// TypedArms shows a oneOf object as one object. A required string attribute (Field) names the arm.
// The other attributes are the fields of all arms, merged by name, and all optional. The API
// spelling `aggregation: {percentile: {field: duration, percent: 95}}` is
// `{type = "percentile", field = "duration", percent = 95}` in Terraform.
type TypedArms struct {
	// Field is the Terraform name of the attribute that names the arm. The default is "type".
	Field string `yaml:"field"`
	// Names maps an arm (its API name) to the value of Field, for a released spelling that is not
	// the Terraform name of the arm, such as `average: avg`. Every arm has a value.
	Names map[string]string `yaml:"names"`
	// Value is the Terraform name of the attribute that holds an arm that is a scalar, such as a
	// string or an enum. The default is "value". Two scalar arms share it, so they have one type.
	Value string `yaml:"value"`
	// Infer makes the type attribute optional and computed, for a released resource whose users
	// leave it out. The plan then picks the first arm that has a field the configuration sets (a
	// list counts as set when it is not empty), and else the arm without fields. For a oneOf of
	// `all` (no fields) and `list` (values), no values mean `all`, and some values mean `list`.
	Infer bool `yaml:"infer"`
	// AsList shows a oneOf of an arm without fields and an arm with one list of strings as that
	// list: no values are the arm without fields, and some values are the list arm. No other key
	// goes with it, because there is no object, no type, and no merged field.
	AsList bool `yaml:"asList"`
	// Default is the value of the type attribute when the configuration leaves it out, for a
	// released attribute whose type is Optional and Computed with a default. It is a key of the
	// typedArms line of a group only.
	Default string `yaml:"default"`
}

// check checks the names of a typedArms line and that no two arms have one value.
func (t *TypedArms) check() error {
	if t.AsList && (t.Field != "" || t.Value != "" || len(t.Names) != 0 || t.Infer || t.Default != "") {
		return errors.New("typedArms.asList shows the oneOf as a list, so it takes no field, value, names, infer, or default")
	}
	if t.Default != "" && t.Infer {
		return errors.New("typedArms.default and typedArms.infer both choose the arm of an omitted type: set one")
	}
	for _, name := range []struct{ key, value string }{{"field", t.Field}, {"value", t.Value}} {
		if name.value != "" && !tfNamePattern.MatchString(name.value) {
			return fmt.Errorf("typedArms.%s %q must be lower case letters, digits, and _", name.key, name.value)
		}
	}
	if t.TypeField() == t.ValueField() {
		return fmt.Errorf("typedArms: field and value are both %q", t.TypeField())
	}
	seen := map[string]string{}
	for _, arm := range sortedKeys(t.Names) {
		value := t.Names[arm]
		if value == "" {
			return fmt.Errorf("typedArms.names.%s is empty", arm)
		}
		if other, ok := seen[value]; ok {
			return fmt.Errorf("typedArms.names: %s and %s are both %q", other, arm, value)
		}
		seen[value] = arm
	}
	return nil
}

// TypeField returns the Terraform name of the attribute that names the arm.
func (t *TypedArms) TypeField() string {
	if t.Field == "" {
		return "type"
	}
	return t.Field
}

// ValueField returns the Terraform name of the attribute that holds a scalar arm.
func (t *TypedArms) ValueField() string {
	if t.Value == "" {
		return "value"
	}
	return t.Value
}

// GroupOf returns the group of the type that holds field, or "".
func (t Type) GroupOf(field string) string {
	for name, g := range t.Groups {
		if slices.Contains(g.Fields, field) {
			return name
		}
	}
	return ""
}

// ExtraAttribute is one Terraform-only attribute of a generated object.
type ExtraAttribute struct {
	// Type is "string", "int64", or "bool" for a scalar, "set" or "list" for a collection of strings,
	// "set" with Attributes for a set of objects, or "object" for an object with the attributes
	// below. Without it, the attribute is a map. A
	// string of the resource that is not read-only or writeOnly keeps the value of the plan or the
	// prior state, as a dynamic one does, for a text that a handwritten hook turns into request
	// values, such as a document of the whole resource. So does an object of the resource.
	Type string `yaml:"type"`
	// ElementType is the map or set value type. A scalar or dynamic attribute has none.
	ElementType string `yaml:"elementType"`
	// Dynamic: true makes the attribute a DynamicAttribute (types.Dynamic) in place of a map,
	// for a value of any Terraform type that a handwritten hook turns into request values.
	Dynamic bool `yaml:"dynamic"`
	// Required: true makes a Terraform-only attribute Required.
	Required bool `yaml:"required"`
	// Computed makes a Terraform-only attribute read-only. A handwritten AfterFlatten hook
	// can set it from an API value of another type or at another path.
	Computed bool `yaml:"computed"`
	// InUpdate: true says that a handwritten BeforeWrite hook sends this attribute, so a change
	// of it makes an Update. Without it, a change of only this attribute plans an update that
	// sends no request. It needs a resource whose Update replaces the resource (PUT).
	InUpdate bool `yaml:"inUpdate"`
	// MaskPaths are the update mask paths that a handwritten BeforeWrite hook sends for this
	// attribute, on an Update that is a PATCH with an update mask: when the attribute changes, the
	// mask names these API fields, and the hook puts their values in the body. A path is an API
	// field that no attribute shows (a skipped field), such as the fields that a Terraform-only
	// object stands for, or a field that an attribute shows too, when the hook adds to its value.
	// A field that the body leaves out is cleared by the server.
	//
	// An attribute can have both inUpdate and maskPaths. The kind of the Update picks one: inUpdate
	// for an Update that replaces the resource, maskPaths for a PATCH. The same file then serves an
	// API that moves from PUT to PATCH.
	MaskPaths []string `yaml:"maskPaths"`
	// WriteOnly: Terraform sends the value and does not store it.
	WriteOnly bool `yaml:"writeOnly"`
	// WriteOnlyInto makes a write-only map of strings send each value as an item of a set of
	// objects in the request, and keeps that item out of the state. The generated resource does
	// it, so no hook is needed. See WriteOnlyInto.
	WriteOnlyInto *WriteOnlyInto `yaml:"writeOnlyInto"`
	// MarkdownDescription is the docs text of the attribute.
	MarkdownDescription string `yaml:"markdownDescription"`
	// Validators keep released checks on Terraform-only attributes.
	Validators []Validator `yaml:"validators"`
	// ElementValues limits the strings of a Terraform-only set.
	ElementValues []string `yaml:"elementValues"`
	// UseStateForUnknown keeps a computed value during a plan.
	UseStateForUnknown bool `yaml:"useStateForUnknown"`
	// Optional: true, with computed: true, makes the attribute Optional and Computed, for a value
	// that the user may set and that a handwritten hook fills in otherwise. Without computed, an
	// extra attribute is optional already.
	Optional bool `yaml:"optional"`
	// Default is the static default of an Optional and Computed attribute: a string, a bool, or an
	// int64; [] for a list, a set, or a set of objects; or the object value of an object, with the
	// forms of the default of a field line.
	Default any `yaml:"default"`
	// Equality is "json" or "yaml" for a string: the plan keeps the state value when the configured
	// document is equal to it, as the equality line of a field does.
	Equality string `yaml:"equality"`
	// Attributes are the attributes of an object (type: object) or of the elements of a set of
	// objects (type: set), by Terraform name. They take the
	// keys of an extra attribute, except dynamic, writeOnly, and inUpdate, and they are optional
	// unless they say required: true.
	Attributes map[string]ExtraAttribute `yaml:"attributes"`
}

// WriteOnlyInto names the set of objects that a write-only map of the resource adds items to. A map
// key is "<name>" when no list is on the way to the set, and "<index>.<name>" for each list on the
// way, the outer list first: "0.headers" is the item named headers in the set of item 0. Create and
// Update add an item with the name and the value of each entry to the set, and every other
// attribute of the item null. A read drops the items that the versions map names.
type WriteOnlyInto struct {
	// Set is the dotted API path from the resource to the set of objects, for example
	// configOverrides.messageConfig.fields. A step is an object or a list of objects.
	Set string `yaml:"set"`
	// Name is the string property of an item that the key names.
	Name string `yaml:"name"`
	// Value is the string property of an item that takes the write-only value.
	Value string `yaml:"value"`
	// Versions is the extra attribute of the resource with a version for each key: a map of int64
	// with inUpdate: true. A change of a version sends the write-only values again.
	Versions string `yaml:"versions"`
}

// Field overrides one field of an object. A field with a line keeps the released
// behavior that the line states. A field without a line follows the contract.
type Field struct {
	// Field has the keys that describe the API: skip, readOnly, optional, createAs, collection,
	// keyedBy, and unwrap.
	iacoverrides.Field `yaml:",inline"`
	// ValueNames shows a list or set of integers as the names of its values, for example the
	// weekdays 1 to 7 as Sunday to Saturday. Terraform holds strings; the API holds the numbers.
	ValueNames map[int64]string `yaml:"valueNames"`
	// Inline: true shows the fields of this object field of the resource as top-level
	// attributes, as the released resource did. The API sends and returns them inside the object.
	// The lines of those fields are lines of the resource component. With required: true, the
	// line says that the API always sends and returns the object, when the contract has no
	// required list that can say so; the line then has no attribute to make required.
	Inline bool `yaml:"inline"`
	// AsBool shows an object without fields as a bool, for example a oneOf arm alwaysActive: {}.
	// true sends the empty object, false is an error, and a response that has the object reads
	// as true; one without it reads as null.
	AsBool bool `yaml:"asBool"`
	// TimeOfDay shows an object of two integers, hours and minutes, as the string "HH:MM" of a 24
	// hour clock with a leading zero, for example a schedule time that the API holds as
	// {"hours": 9, "minutes": 5} and the released resource showed as "09:05". Expand reads the
	// text and sends the two numbers; flatten writes them back. A text that is no time is an error
	// on the attribute. A regexMatches validator of the line keeps a released pattern.
	TimeOfDay bool `yaml:"timeOfDay"`
	// AsString, on a field that holds a oneOf of an enum and a string, shows the oneOf as one
	// string: a Terraform spelling of the enum selects the enum arm, and any other value is the
	// string arm. Flatten reads the arm that the response has, so a released resource that took
	// "5_MINUTES" or "1h30m" in one attribute keeps it. A regexMatches validator of the line is
	// the check of the string arm: the validator of the attribute accepts a spelling of the enum
	// or a match of the pattern. enum: true alone accepts only the spellings of the enum, and a
	// line with neither accepts any string.
	AsString bool `yaml:"asString"`
	// TerraformType keeps the released Terraform type of an int32 field, or of a list or set of
	// int32: Int64. Expand converts the value and reports one outside the int32 range. On a
	// digit string (^[0-9]+$ or ^-?[0-9]+$) it reads the 64-bit number as an Int64. String keeps a
	// computed integer as decimal text, including a released int64 resource id: the state holds
	// the decimal text, and the calls parse it.
	TerraformType string `yaml:"terraformType"`
	// StoredAs: float32 on a double field says that the API stores the value as a float32 and
	// returns the float64 of that float32 (0.3 reads back as 0.30000001192092896). Flatten reads
	// the shortest decimal of the float32, so 0.3 reads back as 0.3.
	StoredAs string `yaml:"storedAs"`
	// DefaultArm: when the configuration sets no arm of the oneOf group of this arm, Create and
	// Update send this arm empty. The group then allows no arm in Terraform, for an API that
	// requires an arm and reads an empty one as "all", for example alertUniqueIds: {}. The arm
	// must be a list of strings in wrapper objects with readEmptyAs: "null".
	DefaultArm bool `yaml:"defaultArm"`
	// DropItemWhen, on a skipped field of an object that a list or set holds, drops the item when
	// the field has this value (a bool or a string), as a released resource kept the items that
	// the API manages out of its state. Flatten of the resource leaves the item out. The data
	// source shows the field with a show line, and then keeps the item.
	DropItemWhen any `yaml:"dropItemWhen"`
	// ServerOwned, on a skipped field, says that the server owns the value: the resource never
	// takes it as input, and the API still returns it. A manifest then shows the field as computed
	// instead of skipped. Terraform does not change: the field has no attribute either way.
	ServerOwned bool `yaml:"serverOwned"`
	// Description and MarkdownDescription are the released texts of the docs. An empty
	// string means that the released field had no description.
	Description         *string `yaml:"description"`
	MarkdownDescription *string `yaml:"markdownDescription"`
	// DescriptionSuffix is Terraform-only text for the docs of the attribute. The generator
	// appends it, after one space, to the description that the API contract gives the field (and
	// to the list of valid values that enumValuesInDescription adds). Unlike description and
	// markdownDescription it does not replace the contract text, so a change of the contract
	// shows in the docs. A field whose contract has no description cannot take it.
	DescriptionSuffix *string `yaml:"descriptionSuffix"`
	// Required: true makes the Terraform attribute Required, although the contract does not
	// require the field. The SDK type of the field does not change. Delete this key when the
	// contract requires the field.
	Required bool `yaml:"required"`
	// SchemaOptional keeps a released Terraform attribute optional while the API request
	// remains required. An omitted value is sent as the SDK zero value.
	SchemaOptional bool `yaml:"schemaOptional"`
	// Name is the Terraform attribute name of the field, when the released resource does not
	// use the name derived from the JSON name (applications for applicationnameFilters).
	Name string `yaml:"name"`
	// Deprecation is the released deprecation message. A field that the contract marks deprecated
	// gets DeprecationText without a line, so a line that says the same is stale.
	Deprecation string `yaml:"deprecation"`
	// Sensitive marks the Terraform attribute sensitive, as the released attribute was: Terraform
	// hides its value in plans and output. It is a Terraform fact that the contract does not state.
	Sensitive bool `yaml:"sensitive"`
	// Computed: true makes an optional field Optional+Computed. false makes it Optional.
	Computed *bool `yaml:"computed"`
	// UseStateForUnknown keeps the value in the state when the config has none.
	UseStateForUnknown bool `yaml:"useStateForUnknown"`
	// Join shows a list of strings that the API holds as one string with the elements joined by the
	// separator: `join: "/"` makes the list ["Team", "Sub"] the text "Team/Sub". Expand splits the
	// text at every separator, with no trimming, and flatten joins the elements.
	Join string `yaml:"join"`
	// ClientID: uuid makes a string the id that the client makes. The attribute is Optional and
	// Computed with UseNonNullStateForUnknown, so a new value plans unknown and an existing one keeps
	// its state. Expand sends a UUID that it makes for a value that is unknown, and the value that
	// the configuration or the state has otherwise.
	ClientID string `yaml:"clientID"`
	// DistributeTo, on a top-level list of objects, shows the items of the list inside the items of
	// another component, as a released resource showed the custom actions of a widget, which the
	// API keeps in one list of the dashboard. The list is not an attribute of the resource.
	// On a top-level scalar, distributeTo.arms shows the scalar inside the arms of a oneOf: see
	// DistributeArms.
	DistributeTo *Distribute `yaml:"distributeTo"`
	// DefaultFromSibling plans the value of a sibling attribute (its Terraform name) for a computed
	// string that the configuration leaves out, as a released label that was the value when omitted.
	// A sibling that is unknown makes the plan unknown, and a sibling that is null leaves it unknown
	// too. It needs computed: true.
	DefaultFromSibling string `yaml:"defaultFromSibling"`
	// UseNonNullStateForUnknown keeps a non-null value of the state when the config has none.
	// A null state value stays unknown, so the server can fill it in.
	UseNonNullStateForUnknown bool `yaml:"useNonNullStateForUnknown"`
	// Default is a static default in the schema: a string, a bool, a number, [] (an empty list or
	// set), null (NullDefault: a list, set, map, or object that plans null when omitted), or a map
	// ({} or {child: value, ...}: an object whose attributes get these values, the others null).
	Default any `yaml:"default"`
	// ReadEmptyAs: "null" reads an empty list or object from the API as null.
	ReadEmptyAs string `yaml:"readEmptyAs"`
	// ReadNullAs: a Terraform value reads a missing enum as that value, as a released resource did for an
	// enum that the API fills in. "empty" reads a missing string as "", and a missing list or set of objects as an
	// empty collection.
	ReadNullAs string `yaml:"readNullAs"`
	// CarrySiblings, on an object field that holds a oneOf, shows the object as the arms of the
	// oneOf: each arm attribute holds the other fields of the object (the siblings) next to the
	// fields of the arm, as a released resource that showed rule = {parse = {name, source_field,
	// regular_expression}} for a rule with a name, a source field, and parameters did. The lines
	// of the object give the siblings their behavior, in every arm.
	CarrySiblings *Carry `yaml:"carrySiblings"`
	// RequestPosition makes an integer field of a list item computed-only, and Create and Update
	// send the 1-based position of the item in its list, as a released resource that computed the
	// order of each rule did. The read shows the value of the API.
	RequestPosition bool `yaml:"requestPosition"`
	// ShowInverted shows a bool field as its opposite, as a released resource that showed
	// keep_source_field for the API flag deleteSource did. Expand sends the inverted value, and
	// flatten reads it inverted. A default on the line is a Terraform value. It differs from the
	// iac key negate, which sends the opposite of a read field under another request name.
	ShowInverted bool `yaml:"showInverted"`
	// SplitArms shows a top-level list or set whose items are each one arm of a oneOf as one
	// attribute per arm, holding the values of that arm, as a released resource that showed
	// applications, subsystems, and severities for a list of rule matchers did. Each arm must be a
	// string or an enum, also in a wrapper object (unwrap). computed and default on this line
	// apply to every arm attribute, because an arm of a oneOf has no lifecycle of its own. The
	// lines of the arms name the attributes and give their texts and validators. Create and
	// Update send one item per value, the arms in the order of the contract.
	SplitArms bool `yaml:"splitArms"`
	// SendUnknownAsZero sends the zero value of a scalar when its planned value is unknown, as a
	// released resource that converted the plan with ValueStringPointer and the like did. The API
	// stores that zero value (false, 0, ""), not the value that it gives an omitted field. It
	// needs computed: true, because only a computed attribute is unknown in a plan.
	SendUnknownAsZero bool `yaml:"sendUnknownAsZero"`
	// SendNullAsEmpty sends "" for a null string, for an API that keeps the stored value when a
	// request omits the field. Removing the value from the configuration then clears it. It needs
	// readEmptyAs: "null", so that the stored "" reads back as null.
	SendNullAsEmpty bool `yaml:"sendNullAsEmpty"`
	// UnsupportedIfEmpty makes a read fail when the response holds no value of the object field,
	// or an object whose fields are all unset: the typed schema cannot show it, and a state that
	// shows nothing would hide the data that the API holds. The resource reports the summary and the
	// detail. The AllowUnsupported hook turns the check off, as for unsupportedArms.
	UnsupportedIfEmpty *UnsupportedText `yaml:"unsupportedIfEmpty"`
	// RequireOne makes a oneOf that allows no arm use ExactlyOneOf. The released
	// resource required one arm even though the contract allows none.
	RequireOne bool `yaml:"requireOne"`
	// RequestValue is an API value that Create and Update always send. The field
	// is not a Terraform attribute.
	RequestValue string `yaml:"requestValue"`
	// RequestValueBy maps an object field of the same component to the API value that Create
	// and Update send when that field is set, for a released resource that derives the value
	// (type: logsQuery → E2M_TYPE_LOGS2METRICS). The field is not a Terraform attribute.
	RequestValueBy map[string]string `yaml:"requestValueBy"`
	// KeepPriorOrder returns the list items in the order of the plan or state, because
	// the API does not keep the order.
	KeepPriorOrder bool `yaml:"keepPriorOrder"`
	// Validators are the released validators of the field.
	Validators []Validator `yaml:"validators"`
	// Equality: "yaml" or "json" compares a string field as a YAML or JSON document. The API
	// returns the document normalized, so a change of format alone must not plan a change.
	// "caseInsensitive" is for a list or set of strings: it keeps the spelling of the prior element
	// when the API returns the element in another case.
	Equality string `yaml:"equality"`
	// RequiresReplace: a change of this top-level field replaces the resource, although Update
	// accepts it, as the released resource did. A PATCH Update does not send the field. A PUT
	// Update still sends it, so an update of another field does not clear it.
	RequiresReplace bool `yaml:"requiresReplace"`
	// UniqueBy names a property of the items of a top-level list or set of objects (entityType)
	// that must differ between the items. The generated resource reports a duplicate before the
	// request, for an API that rejects it.
	UniqueBy string `yaml:"uniqueBy"`
	// Split shows a string that the API holds as values joined by this separator, "a,b", as a set
	// of strings, as the released resource did. Expand joins the values; flatten splits the text.
	Split string `yaml:"split"`
	// DurationFormat keeps the released text of a duration that the API holds as a protobuf JSON
	// duration, such as 900s. protoText shows it as seconds:900 (minutes:15 is also accepted),
	// goDuration as the Go text 15m0s. Expand converts the text to the API value; flatten converts
	// it back. The field must be a plain string.
	DurationFormat string `yaml:"durationFormat"`
	// ValidatePattern: false keeps an attribute without the pattern validator of its contract field.
	// A released resource validates the contract pattern of an attribute that its upgrade attributes
	// file does not list. Use it for an attribute that a release already has, although that file,
	// which is the one of an older release, does not list it.
	ValidatePattern *bool `yaml:"validatePattern"`
	// EnumAs picks another spelling of the enum of the field: the entry "<Enum>@<EnumAs>" of the enums
	// section. A released resource spelled the same API enum in two ways in two places (the zero value
	// "high" in one block, "unspecified" in another), and one enums entry has one spelling.
	EnumAs string `yaml:"enumAs"`
}

// Distribute is a distributeTo line. Each item of the list names the component item that it
// belongs to: by.listField is the field of the list item that holds the id, and by.itemField is
// the field of the component that holds the same id. The component gets an attribute as, a list
// of the list items that name it. Expand collects the items of every component into the list,
// with the id of the component, and flatten groups the items of the response by that id.
type Distribute struct {
	// Item is the component whose items get the attribute.
	Item string `yaml:"item"`
	// As is the Terraform name of the attribute that the items of Item get.
	As string `yaml:"as"`
	// By says which fields hold the id: the item of the list names its component by ListField,
	// and the component has the id in ItemField. Both are strings.
	By DistributeBy `yaml:"by"`
	// Keep is a dotted path of API names in a list item, such as definition.customAction. Flatten
	// shows only the items whose value at the path is set, and leaves the other items out.
	Keep string `yaml:"keep"`
	// Arms is the second form of the line, for a top-level scalar that Terraform shows inside the
	// arms of a oneOf. It excludes item, as, by, and keep.
	Arms *DistributeArms `yaml:"arms"`
}

// DistributeArms is the arms form of a distributeTo line. The API keeps one value, such as the url
// of a webhook, on the resource, and Terraform shows it inside each arm of a oneOf. The hooks of
// the resource move the value: the generator writes no code for it. The generator gives each arm
// the attributes, so a new arm needs no line of its own.
//
// The field is no attribute of the resource, as with skip: true, so the generator takes the line as
// a skip. For each arm type that is not in Except, and that has no extraAttributes entry named
// Attributes[0] yet, the generator adds copies of the entries of the type Like that Attributes
// names, as if the file had them under the arm type. An arm type that has such an entry keeps its
// own lines: a released arm freezes its attributes.
type DistributeArms struct {
	// Like is the type whose extraAttributes are the copies. It must have every name of Attributes.
	Like string `yaml:"like"`
	// Attributes are the names of the extraAttributes of Like that a new arm gets. The first one
	// tells whether an arm has its own lines.
	Attributes []string `yaml:"attributes"`
	// Except are the arm types that get nothing, such as the arms that have no value.
	Except []string `yaml:"except"`
}

// listForm reports whether the line is the form that distributes a list.
func (d *Distribute) listForm() bool { return d != nil && d.Arms == nil }

// armsForm reports whether the line is the arms form.
func (d *Distribute) armsForm() bool { return d != nil && d.Arms != nil }

// DistributeBy names the fields that hold the id of a distributeTo line.
type DistributeBy struct {
	ListField string `yaml:"listField"`
	ItemField string `yaml:"itemField"`
}

// Distribution is a distributeTo line with the model that the generator took out of the resource:
// the list and the field of its items that names the component. The renderer reads them from the
// file, because the resource no longer has them.
type Distribution struct {
	Line Distribute
	// Field is the top-level list.
	Field *model.ResourceField
	// Hidden is the field of the list items that By.ListField names. The generated code sets it and
	// reads it, so it is no attribute.
	Hidden *model.Field
}

// check reports a distributeTo line that lacks a key, or names a bad one.
func (d *Distribute) check() error {
	if d.Arms != nil {
		return d.checkArms()
	}
	if d.Item == "" || d.As == "" || d.By.ListField == "" || d.By.ItemField == "" {
		return errors.New("distributeTo needs item, as, and by with listField and itemField")
	}
	if !validAttrName.MatchString(d.As) {
		return fmt.Errorf("distributeTo.as %q is not a Terraform attribute name: lower case letters, digits, and _", d.As)
	}
	if d.Keep == "" {
		return nil
	}
	for _, step := range strings.Split(d.Keep, ".") {
		if step == "" {
			return fmt.Errorf("distributeTo.keep %q is a dotted path of API names", d.Keep)
		}
	}
	return nil
}

// checkArms checks the arms form of a distributeTo line, except that Like names a type that has
// the attributes: the file check does that.
func (d *Distribute) checkArms() error {
	a := d.Arms
	if d.Item != "" || d.As != "" || d.By != (DistributeBy{}) || d.Keep != "" {
		return errors.New("distributeTo.arms shows a scalar inside the arms of a oneOf, so item, as, by, and keep cannot be set with it")
	}
	if a.Like == "" || len(a.Attributes) == 0 {
		return errors.New("distributeTo.arms needs like (a type) and attributes (names of its extraAttributes)")
	}
	for i, name := range a.Attributes {
		if slices.Contains(a.Attributes[:i], name) {
			return fmt.Errorf("distributeTo.arms.attributes names %s twice", name)
		}
	}
	if slices.Contains(a.Except, a.Like) {
		return fmt.Errorf("distributeTo.arms.except has %s, which is the type that the copies come from", a.Like)
	}
	return nil
}

// checkDistributeArms checks that each distributeTo.arms line names a type that has the attributes
// to copy.
func (f *File) checkDistributeArms() error {
	for _, name := range sortedKeys(f.Types[f.Resource].Fields) {
		line := f.Types[f.Resource].Fields[name]
		if line.DistributeTo == nil || line.DistributeTo.Arms == nil {
			continue
		}
		a := line.DistributeTo.Arms
		like, ok := f.Types[a.Like]
		if !ok {
			return fmt.Errorf("types.%s.fields.%s: distributeTo.arms.like names %s, which has no line in types", f.Resource, name, a.Like)
		}
		for _, attr := range a.Attributes {
			if _, ok := like.ExtraAttributes[attr]; !ok {
				return fmt.Errorf("types.%s.fields.%s: distributeTo.arms.like %s has no extraAttributes entry %s", f.Resource, name, a.Like, attr)
			}
		}
	}
	return nil
}

// DistributedArms returns the arms-form lines of the resource, by the name of the top-level field.
func (f *File) DistributedArms() map[string]*DistributeArms {
	out := map[string]*DistributeArms{}
	if f == nil {
		return out
	}
	for name, line := range f.Types[f.Resource].Fields {
		if line.DistributeTo != nil && line.DistributeTo.Arms != nil {
			out[name] = line.DistributeTo.Arms
		}
	}
	return out
}

// DistributedFields returns the top-level fields that distributeTo lines name, in order.
func (f *File) DistributedFields(resource string) []string {
	if f == nil {
		return nil
	}
	var out []string
	for _, name := range sortedKeys(f.Types[resource].Fields) {
		if f.Types[resource].Fields[name].DistributeTo.listForm() {
			out = append(out, name)
		}
	}
	return out
}

// DistributionOf returns the distribution of the top-level field, or nil.
func (f *File) DistributionOf(field string) *Distribution {
	if f == nil {
		return nil
	}
	for _, d := range f.Distributed {
		if d.Field.Name == field {
			return d
		}
	}
	return nil
}

// Carry is a carrySiblings line.
type Carry struct {
	// RequestValues leave a sibling out of an arm, and Create and Update send the API value in
	// that arm instead: arm → sibling → value, for a released arm that had no source field and
	// always sent "text".
	RequestValues map[string]map[string]string `yaml:"requestValues"`
	// Fold shows an arm as another arm with the same fields, chosen by a bool: folded arm →
	// fold. The flag is true for the arm Into, its default, and false for the folded arm.
	Fold map[string]Fold `yaml:"fold"`
}

// Fold is one arm of a carrySiblings oneOf that Terraform shows as the arm Into with Flag false.
type Fold struct {
	Into                string `yaml:"into"`
	Flag                string `yaml:"flag"`
	MarkdownDescription string `yaml:"markdownDescription"`
}

// check reports a fold without its arm, flag, or text, and a request value without a value.
func (c *Carry) check() error {
	for _, arm := range sortedKeys(c.Fold) {
		f := c.Fold[arm]
		if f.Into == "" || f.Flag == "" || f.MarkdownDescription == "" || f.Into == arm {
			return fmt.Errorf("carrySiblings.fold.%s needs into (another arm), flag, and markdownDescription", arm)
		}
		if !validAttrName.MatchString(f.Flag) {
			return fmt.Errorf("carrySiblings.fold.%s: flag %q is not a Terraform attribute name", arm, f.Flag)
		}
		if _, folded := c.Fold[f.Into]; folded {
			return fmt.Errorf("carrySiblings.fold.%s: the arm %s is folded itself", arm, f.Into)
		}
	}
	for _, arm := range sortedKeys(c.RequestValues) {
		for _, sibling := range sortedKeys(c.RequestValues[arm]) {
			if c.RequestValues[arm][sibling] == "" {
				return fmt.Errorf("carrySiblings.requestValues.%s.%s is empty", arm, sibling)
			}
		}
	}
	return nil
}

// Equality values of a field line.
const (
	EqualityYAML = "yaml"
	EqualityJSON = "json"
	// EqualityCaseInsensitive is for a list or set of strings that the API returns in another case
	// than the configuration wrote.
	EqualityCaseInsensitive = "caseInsensitive"
)

// Validator is one released validator. Exactly one key is set.
type Validator struct {
	OneOf       []string `yaml:"oneOf"`
	SizeAtLeast *int     `yaml:"sizeAtLeast"`
	// SizeAtMost is a released SizeAtMost validator of a list, set, or map.
	SizeAtMost *int `yaml:"sizeAtMost"`
	// ValuesAre is a released ValueStringsAre validator of a list or set of strings: each element
	// must satisfy the length limits.
	ValuesAre *ValuesAre `yaml:"valuesAre"`
	// LengthBetween is a released stringvalidator.LengthBetween: the minimum and the maximum.
	LengthBetween []int `yaml:"lengthBetween"`
	// LengthAtLeast and LengthAtMost are a released stringvalidator.LengthAtLeast and
	// stringvalidator.LengthAtMost.
	LengthAtLeast *int `yaml:"lengthAtLeast"`
	LengthAtMost  *int `yaml:"lengthAtMost"`
	// Enum: true accepts the Terraform values of the enum of the field, as the enums line of
	// the enum states them, including the zero value. The list of values has one source, so it
	// cannot drift.
	Enum bool `yaml:"enum"`
	// EnumExceptZero accepts the same values as Enum, except the zero value. The conversion
	// maps still contain the zero value, so a response that has it still converts. A user
	// cannot configure it.
	EnumExceptZero bool `yaml:"enumExceptZero"`
	// Between is a released numeric Between validator: the minimum and the maximum.
	Between []float64 `yaml:"between"`
	// ExactlyOneOf, AtLeastOneOf, AlsoRequires, and ConflictsWith name attributes, by their
	// Terraform names: a sibling of the attribute, or with a leading "../" for each level up, an
	// attribute of the object that holds the parent ("../title").
	ExactlyOneOf  []string `yaml:"exactlyOneOf"`
	AtLeastOneOf  []string `yaml:"atLeastOneOf"`
	AlsoRequires  []string `yaml:"alsoRequires"`
	ConflictsWith []string `yaml:"conflictsWith"`
	// Equals is a released boolvalidator.Equals of a bool: the only value that a configuration may
	// hold. The released marker bool rejects false at plan, where asBool alone rejects it at apply.
	Equals *bool `yaml:"equals"`
	// AtLeast is a released AtLeast validator of a number.
	AtLeast *float64 `yaml:"atLeast"`
	// RegexMatches is a released stringvalidator.RegexMatches with its message.
	RegexMatches *RegexMatches `yaml:"regexMatches"`
	// KeysAre is a released mapvalidator.KeysAre(stringvalidator.RegexMatches) of a map: each key
	// must match the pattern.
	KeysAre *RegexMatches `yaml:"keysAre"`
	// Unsupported rejects any configured value of a bool with this message, for an attribute that the
	// API never accepts at this place, as a released validator did.
	Unsupported string `yaml:"unsupported"`
}

// ValuesAre holds the limits that each element of a list or set of strings must satisfy.
type ValuesAre struct {
	LengthBetween []int `yaml:"lengthBetween"`
}

// RegexMatches is a released pattern validator of a string.
type RegexMatches struct {
	Pattern string `yaml:"pattern"`
	Message string `yaml:"message"`
}

// RejectedTFValue is the Terraform value that a rejected value reads back as: its API spelling,
// or the lower case with readRejected: lower.
func (e Enum) RejectedTFValue(v string) string {
	if e.ReadRejected == ReadRejectedLower {
		return strings.ToLower(v)
	}
	if e.ReadRejectedAs != "" {
		return e.ReadRejectedAs
	}
	return v
}

// ReadsRejected reports whether a rejected value reads back, by readRejected or by readRejectedAs.
func (e Enum) ReadsRejected() bool { return e.ReadRejected.On() || e.ReadRejectedAs != "" }

// checkUnsupported checks the unsupported arm keys: the three keys are set together, no arm is
// listed twice, and no unsupported arm has a field line, because the arm is not in the schema.
func (t Type) checkUnsupported() error {
	if len(t.UnsupportedArms) == 0 && t.UnsupportedSummary == "" && t.UnsupportedDetail == "" {
		return nil
	}
	if len(t.UnsupportedArms) == 0 || t.UnsupportedSummary == "" || t.UnsupportedDetail == "" {
		return errors.New("unsupportedArms, unsupportedSummary, and unsupportedDetail are set together")
	}
	for i, arm := range t.UnsupportedArms {
		if arm == "" || slices.Contains(t.UnsupportedArms[:i], arm) {
			return fmt.Errorf("unsupportedArms names %q twice or empty", arm)
		}
		if _, ok := t.Fields[arm]; ok {
			return fmt.Errorf("unsupported arm %q also has a field line, which changes nothing", arm)
		}
	}
	return nil
}

// UnsupportedText is the error that a read reports for a value that the typed schema cannot show.
type UnsupportedText struct {
	Summary string `yaml:"summary"`
	Detail  string `yaml:"detail"`
}

// checkAliases checks that each alias is an accepted Terraform value and has another accepted value
// as its target. The zero value is no target: the plan would replace a value with the API's
// unspecified one.
func (e Enum) checkAliases(name string) error {
	accepted := map[string]bool{}
	targets := map[string]bool{}
	if e.Zero != "" {
		accepted[e.Zero] = true
	}
	for _, v := range e.Values {
		accepted[e.TFValue(v)] = true
		targets[e.TFValue(v)] = true
	}
	for _, alias := range sortedKeys(e.Aliases) {
		target := e.Aliases[alias]
		switch {
		case !accepted[alias]:
			return fmt.Errorf("enums.%s.aliases: %q is not the zero value or a value of the enum, so no config can set it", name, alias)
		case !targets[target]:
			return fmt.Errorf("enums.%s.aliases: the target %q of %q is not a value of the enum", name, target, alias)
		case target == alias:
			return fmt.Errorf("enums.%s.aliases: %q maps to itself", name, alias)
		case e.Aliases[target] != "":
			return fmt.Errorf("enums.%s.aliases: the target %q of %q is an alias itself", name, target, alias)
		}
	}
	return nil
}

// TFValue is the Terraform value of the API value v of the enum: its names entry, the name that
// the style of the names entries gives a new value (styled), or the value without trimPrefix, in
// lower case unless the line is verbatim.
func (e Enum) TFValue(v string) string {
	if tf, ok := e.Names[v]; ok {
		return tf
	}
	if tf, ok := e.Styled[v]; ok {
		return tf
	}
	return e.defaultTFValue(v)
}

// defaultTFValue is the Terraform value of v without its names entry.
func (e Enum) defaultTFValue(v string) string {
	v = strings.TrimPrefix(v, e.TrimPrefix)
	if e.Verbatim {
		return v
	}
	return strings.ToLower(v)
}

// Enum overrides one enum component.
type Enum struct {
	// Zero is the Terraform value of the protobuf zero value (ENTITY_TYPE_UNSPECIFIED).
	// A new resource uses null for it. A released resource kept a value in its state.
	Zero string `yaml:"zero"`
	// ZeroNull: the released resource reads the zero value as null and does not accept it, as a new
	// resource does. It excludes Zero.
	ZeroNull bool `yaml:"zeroNull"`
	// ReadZeroAs: flatten reads the zero value, and a missing value, as this Terraform value, for a
	// released resource that read what the API stores for an unspecified value. The value is an
	// accepted value of the enum. Expand still accepts the Zero value, so the write map is the same.
	ReadZeroAs string `yaml:"readZeroAs"`
	// Values are the enum values that the resource accepts: the values of the contract, without
	// the zero value and without Rejected, in the order of the contract. The generator fills
	// them (FillEnum), so a value that the API adds is accepted at once. The Terraform value is
	// the lower case of the API value, unless Verbatim is set or the names entries have a style.
	Values []string `yaml:"-"`
	// RemovedValues only catches a values key of an older file, which Parse rejects.
	RemovedValues []string `yaml:"values"`
	// Styled gives each accepted value without a names entry the name that the names entries
	// have as a style (FillEnum). A value that has no name in that style is an error.
	Styled map[string]string `yaml:"-"`
	// Verbatim keeps the API spelling as the Terraform value. Attachment policies stay
	// AUTO, ENABLED, and DISABLED.
	Verbatim bool `yaml:"verbatim"`
	// TrimPrefix is removed from each value before the Terraform value is made, for example
	// SLO_TIME_FRAME_ for SLO_TIME_FRAME_7_DAYS, which is 7_days in Terraform.
	TrimPrefix string `yaml:"trimPrefix"`
	// Names gives an accepted API value its Terraform value, for a released resource that
	// spells it in another way (SEVERITY_DEBUG is Debug). It overrides the lower case and
	// Verbatim.
	Names map[string]string `yaml:"names"`
	// Aliases maps a Terraform value that the resource accepts to the Terraform value that the
	// plan replaces it with, for an alias that the API stores as another value (unspecified is
	// percentage). The alias is the zero value or one of the values, and its target is one of
	// the values.
	Aliases map[string]string `yaml:"aliases"`
	// CaseInsensitive accepts a Terraform value in any case, as a released resource whose
	// validator was OneOfCaseInsensitive did. Expand matches the value in any case, and flatten
	// keeps the spelling of the plan or the state when the API value differs only in case. A
	// scalar field of the enum only: a list or set has no prior value to keep per element.
	CaseInsensitive bool `yaml:"caseInsensitive"`
	// Rejected are the values of the contract that the resource does not accept. Every other value
	// of the contract is accepted, so a value that the API adds is accepted without a line.
	Rejected []string `yaml:"rejected"`
	// ReadRejected: a rejected value still reads back, as the API spelling (true) or in lower
	// case (lower, as a released resource that lowercased an unknown API value did). The write
	// map and the schema validator do not accept it. Without this key, a rejected value fails
	// the read.
	ReadRejected ReadRejected `yaml:"readRejected"`
	// ReadRejectedAs reads every rejected value as this one Terraform value, for a released resource
	// that read an API value that it did not accept as unspecified. The value need not be accepted.
	// "null" reads a rejected value as null, as a released switch that had no case for it did; it is
	// for a field, not for a list or set of the enum.
	ReadRejectedAs string `yaml:"readRejectedAs"`
}

// ReadRejected is how a rejected enum value reads back: not at all (""), as the API spelling
// (ReadRejectedAPI, from true), or in lower case (ReadRejectedLower, from lower).
type ReadRejected string

const (
	ReadRejectedAPI   ReadRejected = "api"
	ReadRejectedLower ReadRejected = "lower"
)

// On reports whether a rejected value reads back.
func (r ReadRejected) On() bool { return r != "" }

// UnmarshalYAML accepts true, false, or lower.
func (r *ReadRejected) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.ScalarNode {
		switch n.Value {
		case "true":
			*r = ReadRejectedAPI
			return nil
		case "false":
			*r = ""
			return nil
		case "lower":
			*r = ReadRejectedLower
			return nil
		}
	}
	return fmt.Errorf("line %d: readRejected is %q, want true, false, or lower", n.Line, n.Value)
}

// Parse reads the file. An unknown key or a wrong value is an error.
func Parse(data []byte) (*File, error) {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	var f File
	if err := dec.Decode(&f); err != nil {
		if errors.Is(err, io.EOF) {
			return nil, fmt.Errorf("%s is empty", FileName)
		}
		return nil, fmt.Errorf("%s: %w", FileName, err)
	}
	if err := markNullDefaults(data, &f); err != nil {
		return nil, fmt.Errorf("%s: %w", FileName, err)
	}
	if err := f.check(); err != nil {
		return nil, fmt.Errorf("%s: %w", FileName, err)
	}
	f.skipDistributedArms()
	return &f, nil
}

// skipDistributedArms makes the field of a distributeTo.arms line a skipped field, which is what it
// is: no attribute of the resource.
func (f *File) skipDistributedArms() {
	for name, line := range f.Types[f.Resource].Fields {
		if line.DistributeTo.armsForm() {
			line.Skip = true
			f.Types[f.Resource].Fields[name] = line
		}
	}
}

func (f *File) check() error {
	if f.ReadEmptyAs != "" && f.ReadEmptyAs != "null" {
		return fmt.Errorf("readEmptyAs is %q, want \"null\"", f.ReadEmptyAs)
	}
	if f.Resource == "" {
		return errors.New("resource is required")
	}
	if f.Mode != ModeExisting {
		return fmt.Errorf("mode is %q, want %q", f.Mode, ModeExisting)
	}
	if err := f.Schema.checkUpgrades(); err != nil {
		return err
	}
	if f.Validators.Inferred == nil {
		return errors.New("validators.inferred is required: false for a released resource, which does not turn contract limits into validators, and true for a resource without a released version")
	}
	if err := f.checkEnumKeys(); err != nil {
		return err
	}
	if err := iacoverrides.CheckUnwrap(f.Unwrap); err != nil {
		return err
	}
	if err := f.checkGroups(); err != nil {
		return err
	}
	if err := f.API.Check(); err != nil {
		return err
	}
	if f.UpdateMask != "" && f.UpdateMask != UpdateMaskOmit {
		return fmt.Errorf("updateMask is %q, want %q", f.UpdateMask, UpdateMaskOmit)
	}
	if f.UpdateMask != "" && !f.API.UpdateMaskInBody && !f.API.updateByPOST() {
		return errors.New("updateMask: omit needs api.updateMaskInBody (only a body mask can be left out) or api.methods.update: POST (an Update that has no mask)")
	}
	if s := f.SingletonID; s != nil && (s.Fixed == "") == !s.FromAPI {
		return errors.New("singletonID needs exactly one of fixed (the released fixed id) or fromAPI: true (the id that the server sets)")
	}
	if f.SingletonID != nil && (f.API.ClientSetID || f.API.ServerSetID || f.API.UpdateIDInBody) {
		return errors.New("singletonID is for a singleton, which has no id in a path: it cannot be combined with api.clientSetID, api.serverSetID, or api.updateIDInBody")
	}
	if f.DataSource != nil && f.DataSource.QueryID && (f.SingletonID == nil || !f.SingletonID.FromAPI) {
		return errors.New("dataSource.queryID needs singletonID: {fromAPI: true}: the query id must be distinct from the singleton's server-set resource id")
	}
	return f.checkSections()
}

// checkSections checks the dataSource section and the types section.
func (f *File) checkSections() error {
	if err := f.DataSource.check(); err != nil {
		return err
	}
	if err := f.checkTypes(); err != nil {
		return err
	}
	return f.checkDistributeArms()
}

// applyClientIDs makes the fields with a clientID line computed with UseNonNullStateForUnknown, as
// the key states. A line that sets either of them too is an error: the key says both.
func (t Type) applyClientIDs(component string) error {
	for _, field := range sortedKeys(t.Fields) {
		line := t.Fields[field]
		if line.ClientID == "" {
			continue
		}
		if line.ClientID != "uuid" {
			return fmt.Errorf("types.%s.fields.%s.clientID is %q, want \"uuid\"", component, field, line.ClientID)
		}
		if line.Computed != nil || line.UseNonNullStateForUnknown || line.UseStateForUnknown || line.Default != nil || line.ReadOnly || line.Skip {
			return fmt.Errorf("types.%s.fields.%s: clientID makes the attribute computed with useNonNullStateForUnknown, so the line sets no computed, default, useStateForUnknown, useNonNullStateForUnknown, readOnly, or skip", component, field)
		}
		computed := true
		line.Computed, line.UseNonNullStateForUnknown = &computed, true
		t.Fields[field] = line
	}
	return nil
}

// checkPlaces checks the at lines of a type: the key names a holder, and each field has a name.
func (t Type) checkPlaces() error {
	for _, place := range sortedKeys(t.At) {
		if !strings.Contains(place, ".") || strings.HasPrefix(place, ".") || strings.HasSuffix(place, ".") {
			return fmt.Errorf("at.%s: the key is the API path of the holder, such as Component.field", place)
		}
		if len(t.At[place].Fields) == 0 {
			return fmt.Errorf("at.%s has no fields", place)
		}
		for _, field := range sortedKeys(t.At[place].Fields) {
			line := t.At[place].Fields[field]
			switch {
			case line.Inline:
				if err := line.checkInlineKeys(); err != nil {
					return fmt.Errorf("at.%s.fields.%s: %w", place, field, err)
				}
			case len(line.keys()) == 0:
				return fmt.Errorf("at.%s.fields.%s sets nothing", place, field)
			case line.Name != "" && !tfNamePattern.MatchString(line.Name):
				return fmt.Errorf("at.%s.fields.%s.name %q must be lower case letters, digits, and _", place, field, line.Name)
			}
		}
	}
	return nil
}

// checkTypes checks the type lines: the required list, the field lines, and the extra attributes.
func (f *File) checkTypes() error {
	for name, t := range f.Types {
		if t.Required != nil && len(*t.Required) != 0 {
			return fmt.Errorf("types.%s.required: only the empty list [] is allowed", name)
		}
		if t.isEmpty() {
			return fmt.Errorf("types.%s has no override", name)
		}
		if err := t.checkUnsupported(); err != nil {
			return fmt.Errorf("types.%s: %w", name, err)
		}
		if err := t.checkTypedArms(); err != nil {
			return fmt.Errorf("types.%s.%w", name, err)
		}
		if t.RequestWrapper != "" && name == f.Resource {
			return fmt.Errorf("types.%s.requestWrapper: the resource component uses api.requestWrapper", name)
		}
		if err := t.checkPlaces(); err != nil {
			return fmt.Errorf("types.%s.%w", name, err)
		}
		if err := t.applyClientIDs(name); err != nil {
			return err
		}
		names := map[string]string{}
		for _, field := range sortedKeys(t.Fields) {
			line := t.Fields[field]
			if err := line.check(); err != nil {
				return fmt.Errorf("types.%s.fields.%s: %w", name, field, err)
			}
			if line.Join != "" && (line.Collection != "" || line.KeyedBy != nil || line.Split != "" || len(line.ValueNames) != 0 || line.ItemName != "" || line.SplitArms) {
				return fmt.Errorf("types.%s.fields.%s: join shows a list of strings as one string, so collection, keyedBy, split, valueNames, itemName, and splitArms cannot be set", name, field)
			}
			if line.DurationFormat != "" && line.DurationFormat != "protoText" && line.DurationFormat != "goDuration" {
				return fmt.Errorf("types.%s.fields.%s: durationFormat is protoText or goDuration, not %q", name, field, line.DurationFormat)
			}
			if line.Split != "" && (line.Collection != "" || line.KeyedBy != nil) {
				return fmt.Errorf("types.%s.fields.%s: split shows a string as a set, so collection and keyedBy cannot be set", name, field)
			}
			if len(line.CreateAs) != 0 && name != f.Resource {
				// Only the Create body of the resource has top-level fields to fold.
				return fmt.Errorf("types.%s.fields.%s: createAs works on a field of the resource component %s only", name, field, f.Resource)
			}
			if line.Name == "" {
				continue
			}
			if other, ok := names[line.Name]; ok {
				return fmt.Errorf("types.%s.fields.%s: name %q is also the name of %s", name, field, line.Name, other)
			}
			names[line.Name] = field
		}
		for field, extra := range t.ExtraAttributes {
			if err := extra.check(field); err != nil {
				return fmt.Errorf("types.%s.extraAttributes.%s: %w", name, field, err)
			}
			// A skipped API field is no attribute, so an extra attribute can take its name.
			if line, ok := t.Fields[field]; ok && !line.Skip {
				return fmt.Errorf("types.%s.extraAttributes.%s: the type already has a field override of that name", name, field)
			}
			if err := f.checkExtraOfResource(name, field, extra, t); err != nil {
				return err
			}
		}
	}
	return nil
}

// maskPathPattern is a path of an update mask that no attribute shows: a plain API field name.
var maskPathPattern = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)

// checkExtraOfResource checks the extra attributes that only the resource can have. The state keeps
// the value of a set of objects, and the mask is the one of the resource, so neither works on a
// nested component. A mask path is a plain API field name, and there must be a mask to send it in.
// The generator checks that the Update has the field.
func (f *File) checkExtraOfResource(component, name string, extra ExtraAttribute, t Type) error {
	location := fmt.Sprintf("types.%s.extraAttributes.%s", component, name)
	if extra.IsSetOfObjects() && component != f.Resource {
		return fmt.Errorf("%s: a set of objects applies to an attribute of the resource %s: the state keeps its value for the resource only", location, f.Resource)
	}
	if len(extra.MaskPaths) == 0 {
		return nil
	}
	if component != f.Resource {
		return fmt.Errorf("%s: maskPaths applies to an attribute of the resource %s", location, f.Resource)
	}
	if f.UpdateMask == UpdateMaskOmit {
		return fmt.Errorf("%s: maskPaths needs an update mask, and updateMask: omit sends none", location)
	}
	for _, p := range extra.MaskPaths {
		if !maskPathPattern.MatchString(p) {
			return fmt.Errorf("%s: maskPaths has %q, which is no plain field name", location, p)
		}
	}
	return nil
}

// checkUpgrades checks that each upgrade reads an older version through a prior schema function.
func (s Schema) checkUpgrades() error {
	for version, u := range s.Upgrade {
		if version >= s.Version {
			return fmt.Errorf("schema.upgrade.%d: the version must be older than schema.version %d", version, s.Version)
		}
		if _, _, ok := u.PriorSchemaFunc(); !ok || u.Strategy != "refresh" {
			return fmt.Errorf("schema.upgrade.%d: priorSchema must be <import path>.<Func>, and strategy must be \"refresh\"", version)
		}
	}
	return nil
}

// checkEnumKeys checks the enums lines without the contract: no values key (the generator takes
// the values from the contract), and keys that exclude each other.
func (f *File) checkEnumKeys() error {
	for _, name := range sortedKeys(f.Enums) {
		e := f.Enums[name]
		if e.RemovedValues != nil {
			return fmt.Errorf("enums.%s: the values key is not read any more. The accepted values are the values of the contract without the zero value and without rejected. Delete the key", name)
		}
		for _, v := range sortedKeys(e.Names) {
			if e.Names[v] == "" {
				return fmt.Errorf("enums.%s.names: %q has an empty name", name, v)
			}
		}
		if e.ZeroNull && e.Zero != "" {
			return fmt.Errorf("enums.%s: zeroNull reads the zero value as null, so it has no Terraform value: remove zero", name)
		}
		if e.ReadZeroAs != "" && (e.ZeroNull || e.Zero == "") {
			return fmt.Errorf("enums.%s: readZeroAs needs zero, and excludes zeroNull: it is the Terraform value that the zero value reads as", name)
		}
		if e.ReadRejected == ReadRejectedLower && e.Verbatim {
			return fmt.Errorf("enums.%s: readRejected: lower excludes verbatim", name)
		}
		if e.ReadRejectedAs != "" && e.ReadRejected.On() {
			return fmt.Errorf("enums.%s: readRejected and readRejectedAs cannot both be set", name)
		}
	}
	return nil
}

// UndecidedNames is the error of an enum that has names entries in no single style, and a value
// without an entry. The fix is a names entry for each value.
type UndecidedNames struct {
	Enum   string
	Values []string
	Reason string
}

func (u *UndecidedNames) Error() string {
	return fmt.Sprintf("enums.%s: no name for %s: %s", u.Enum, strings.Join(u.Values, ", "), u.Reason)
}

// HasZeroValue reports whether the first value of an enum of the contract is the protobuf zero
// value, which ends in _UNSPECIFIED.
func HasZeroValue(contract []string) bool {
	return len(contract) > 0 && strings.HasSuffix(contract[0], "_UNSPECIFIED")
}

// FillEnum sets the accepted values of the enums line name from the values of its contract
// enum: every value except the zero value and the rejected ones, in the order of the contract. It
// names each accepted value that the line gives no name, and checks the line against the values.
func (f *File) FillEnum(name string, contract []string) error {
	e := f.Enums[name]
	e.Values, e.Styled = nil, nil
	for i, v := range contract {
		if (i == 0 && HasZeroValue(contract)) || slices.Contains(e.Rejected, v) {
			continue
		}
		e.Values = append(e.Values, v)
	}
	if err := e.styleNewValues(name, f.PlainNewValues); err != nil {
		return err
	}
	if err := checkEnum(name, e); err != nil {
		return err
	}
	f.Enums[name] = e
	return nil
}

// styleNewValues gives each accepted value without a names entry its Terraform name. A line with
// trimPrefix, or without names, names such a value by the plain rule (the value without the
// prefix, in lower case). A line that has names entries and no trimPrefix has the style of the
// entries: its names are the style, so the generator finds the one style (lower, UPPER, or Title,
// after the prefix of the enum name) that reproduces every entry, and names the value with it.
//
// When plain is set, a value that no single style names keeps the plain rule instead of an error:
// the API can add a value with no edit of the file.
func (e *Enum) styleNewValues(name string, plain bool) error {
	if len(e.Names) == 0 || e.TrimPrefix != "" || e.Verbatim {
		return nil
	}
	var unnamed []string
	for _, v := range e.Values {
		if _, ok := e.Names[v]; !ok {
			unnamed = append(unnamed, v)
		}
	}
	if len(unnamed) == 0 {
		return nil
	}
	prefix := enumNamePrefix(name, e.Values)
	fit := e.fittingStyles(prefix)
	if len(fit) == 0 {
		if plain {
			return nil
		}
		return &UndecidedNames{Enum: name, Values: unnamed, Reason: "the names entries follow no single style (lower, UPPER, or Title), so the generator cannot guess the name"}
	}
	e.Styled = map[string]string{}
	for _, v := range unnamed {
		named := map[string]bool{}
		for _, style := range fit {
			named[style(strings.TrimPrefix(v, prefix))] = true
		}
		if len(named) != 1 {
			if plain {
				continue
			}
			return &UndecidedNames{Enum: name, Values: []string{v}, Reason: "more than one style fits the names entries, and they name this value in different ways"}
		}
		for n := range named {
			e.Styled[v] = n
		}
	}
	return nil
}

// fittingStyles returns the styles that reproduce every names entry of an accepted value.
func (e *Enum) fittingStyles(prefix string) []func(string) string {
	var fit []func(string) string
	for _, style := range enumStyles {
		ok := true
		for _, v := range sortedKeys(e.Names) {
			if slices.Contains(e.Values, v) && style(strings.TrimPrefix(v, prefix)) != e.Names[v] {
				ok = false
			}
		}
		if ok {
			fit = append(fit, style)
		}
	}
	return fit
}

var enumStyles = []func(string) string{
	strings.ToLower,
	strings.ToUpper,
	func(s string) string {
		if s == "" {
			return s
		}
		return strings.ToUpper(s[:1]) + strings.ToLower(s[1:])
	},
}

// enumNamePrefix is the prefix that protobuf puts before each value of an enum: the name of the
// enum in upper snake case (DayOfWeek gives DAY_OF_WEEK_). It is "" when a value does not have it.
func enumNamePrefix(component string, values []string) string {
	name := component[strings.LastIndex(component, ".")+1:]
	var b strings.Builder
	for i, r := range name {
		if i > 0 && r >= 'A' && r <= 'Z' {
			prev := name[i-1]
			nextLower := i+1 < len(name) && name[i+1] >= 'a' && name[i+1] <= 'z'
			if prev >= 'a' && prev <= 'z' || prev >= '0' && prev <= '9' || nextLower {
				b.WriteByte('_')
			}
		}
		b.WriteRune(r)
	}
	prefix := strings.ToUpper(b.String()) + "_"
	for _, v := range values {
		if !strings.HasPrefix(v, prefix) {
			return ""
		}
	}
	return prefix
}

// checkEnum checks the filled enums line against the accepted values: names give accepted values
// distinct Terraform values.
func checkEnum(name string, e Enum) error {
	if e.TrimPrefix != "" {
		for _, v := range e.Values {
			if !strings.HasPrefix(v, e.TrimPrefix) || v == e.TrimPrefix {
				return fmt.Errorf("enums.%s: trimPrefix %q is not a prefix of the accepted value %q. Add a names entry for it, or reject it", name, e.TrimPrefix, v)
			}
		}
	}
	for _, v := range sortedKeys(e.Names) {
		if !slices.Contains(e.Values, v) {
			return fmt.Errorf("enums.%s.names: %q is not an accepted value of the contract (it is not in the contract, it is the zero value, or it is rejected)", name, v)
		}
		if e.Names[v] == e.defaultTFValue(v) {
			return fmt.Errorf("enums.%s.names: %q is already the Terraform value of %q, so the entry changes nothing", name, e.Names[v], v)
		}
	}
	seen := map[string]string{}
	if e.Zero != "" {
		seen[e.Zero] = "zero"
	}
	if err := e.checkAliases(name); err != nil {
		return err
	}
	if e.ReadZeroAs != "" && !slices.ContainsFunc(e.Values, func(v string) bool { return e.TFValue(v) == e.ReadZeroAs }) {
		return fmt.Errorf("enums.%s.readZeroAs: %q is not the Terraform value of an accepted value of the enum", name, e.ReadZeroAs)
	}
	if e.ReadRejected.On() {
		// A rejected value reads back as its read spelling, so no accepted value can have it.
		for _, v := range e.Rejected {
			tf := e.RejectedTFValue(v)
			if previous, ok := seen[tf]; ok {
				return fmt.Errorf("enums.%s: %s and the rejected %q have the same Terraform value %q", name, previous, v, tf)
			}
			seen[tf] = "the rejected " + strconv.Quote(v)
		}
	}
	for _, v := range e.Values {
		tf := e.TFValue(v)
		if previous, ok := seen[tf]; ok {
			return fmt.Errorf("enums.%s: %q and %s have the same Terraform value %q", name, v, previous, tf)
		}
		seen[tf] = strconv.Quote(v)
	}
	return nil
}

// keys returns the names of the keys that the line sets, in the order of the file format.
func (l Field) keys() []string {
	var keys []string
	add := func(set bool, name string) {
		if set {
			keys = append(keys, name)
		}
	}
	add(l.Skip, "skip")
	add(len(l.ValueNames) != 0, "valueNames")
	add(l.AsBool, "asBool")
	add(l.TimeOfDay, "timeOfDay")
	add(l.AsString, "asString")
	add(l.TerraformType != "", "terraformType")
	add(l.StoredAs != "", "storedAs")
	add(l.DefaultArm, "defaultArm")
	add(l.Description != nil, "description")
	add(l.MarkdownDescription != nil, "markdownDescription")
	add(l.DescriptionSuffix != nil, "descriptionSuffix")
	add(l.ReadOnly, "readOnly")
	add(l.Required, "required")
	add(l.Optional, "optional")
	add(l.SchemaOptional, "schemaOptional")
	add(len(l.CreateAs) != 0, "createAs")
	add(l.Collection != "", "collection")
	add(l.Name != "", "name")
	add(l.Deprecation != "", "deprecation")
	add(l.Sensitive, "sensitive")
	add(l.Computed != nil, "computed")
	add(l.UseStateForUnknown, "useStateForUnknown")
	add(l.UseNonNullStateForUnknown, "useNonNullStateForUnknown")
	add(l.DefaultFromSibling != "", "defaultFromSibling")
	add(l.Default != nil, "default")
	add(l.ReadEmptyAs != "", "readEmptyAs")
	add(l.ReadNullAs != "", "readNullAs")
	add(l.SendNullAsEmpty, "sendNullAsEmpty")
	add(l.UnsupportedIfEmpty != nil, "unsupportedIfEmpty")
	add(l.SendUnknownAsZero, "sendUnknownAsZero")
	add(l.ValidatePattern != nil, "validatePattern")
	add(l.SplitArms, "splitArms")
	add(l.ShowInverted, "showInverted")
	add(l.RequestPosition, "requestPosition")
	add(l.CarrySiblings != nil, "carrySiblings")
	add(l.RequireOne, "requireOne")
	add(l.RequestValue != "", "requestValue")
	add(len(l.RequestValueBy) != 0, "requestValueBy")
	add(l.KeyedBy != nil, "keyedBy")
	add(l.KeepPriorOrder, "keepPriorOrder")
	add(len(l.Validators) != 0, "validators")
	add(l.Equality != "", "equality")
	add(l.Unwrap != nil, "unwrap")
	add(l.RequiresReplace, "requiresReplace")
	add(l.UniqueBy != "", "uniqueBy")
	add(l.RequestAs != "", "requestAs")
	add(l.UpdateAs != "", "updateAs")
	add(l.UpdateDefault != "", "updateDefault")
	add(l.ItemName != "", "itemName")
	add(l.Negate, "negate")
	add(l.Split != "", "split")
	add(l.DurationFormat != "", "durationFormat")
	add(l.EnumAs != "", "enumAs")
	add(l.Join != "", "join")
	add(l.ClientID != "", "clientID")
	add(l.DistributeTo != nil, "distributeTo")
	add(l.Inline, "inline")
	add(l.DropItemWhen != nil, "dropItemWhen")
	add(l.ServerOwned, "serverOwned")
	return keys
}

// statesPresence reports whether the line says how an omitted value behaves. A line that only
// changes a text, a validator, or the order does not: the contract must still state presence.
func (l Field) statesPresence() bool {
	return l.Skip || l.ReadOnly || l.Required || l.Computed != nil || l.Default != nil || l.ReadEmptyAs != "" || l.ReadNullAs != "" || l.Fixed()
}

// Fixed reports whether Create and Update send a value that the line states, so the field is
// not a Terraform attribute.
func (l Field) Fixed() bool { return l.RequestValue != "" || len(l.RequestValueBy) != 0 }

// replacesServerDefault reports whether the line states a mode that a server default of the
// contract cannot have: its own default, no computed value, or what an omitted value plans and
// sends (sendUnknownAsZero, useStateForUnknown, useNonNullStateForUnknown), or a Terraform value
// that is the opposite of the API value (showInverted). The server-default plan modifier would
// make a removal unknown on top of them, or compare the inverted state with the API default.
// required: true needs no check: a server default needs a field that Get requires, and then the
// line is unused.
func (l Field) replacesServerDefault() bool {
	return l.Default != nil || l.Computed != nil && !*l.Computed || l.SendUnknownAsZero || l.UseStateForUnknown || l.UseNonNullStateForUnknown || l.ShowInverted
}

// KeepsReleasedOmission reports whether the line decides how an omitted value behaves, so a
// server default of the contract does not apply: it states presence, its own default, no computed
// value, or that the plan keeps the state. A split line shows the string as a set, which reads an
// omitted or empty string as an empty set, so the string default of the contract does not apply
// either. A line that only changes a text, a validator, the order, or the Terraform type keeps the
// server default.
func (l Field) KeepsReleasedOmission() bool {
	return l.statesPresence() || l.replacesServerDefault() || l.UseStateForUnknown || l.UseNonNullStateForUnknown || l.Split != ""
}

func (e ExtraAttribute) check(name string) error {
	return e.checkAt(name, false)
}

// checkAt checks the attribute; nested says that it is inside an object extra attribute.
func (e ExtraAttribute) checkAt(name string, nested bool) error {
	if err := checkExtraName(name); err != nil {
		return err
	}
	if err := e.checkShape(); err != nil {
		return err
	}
	if err := e.checkMode(nested); err != nil {
		return err
	}
	if err := e.checkWriteOnlyInto(nested); err != nil {
		return fmt.Errorf("writeOnlyInto: %w", err)
	}
	if e.MarkdownDescription == "" {
		return errors.New("markdownDescription is required")
	}
	if err := checkValidators(e.Validators); err != nil {
		return err
	}
	for child, attribute := range e.Attributes {
		if err := attribute.checkAt(child, true); err != nil {
			return fmt.Errorf("attributes.%s: %w", child, err)
		}
	}
	return nil
}

// checkWriteOnlyInto checks the keys of writeOnlyInto that need no schema. The generator checks
// the path, the item, and the versions attribute against the schema.
func (e ExtraAttribute) checkWriteOnlyInto(nested bool) error {
	w := e.WriteOnlyInto
	if w == nil {
		return nil
	}
	if nested {
		return errors.New("an attribute inside an object cannot have it")
	}
	if !e.WriteOnly || e.Type != "" || e.ElementType != "string" {
		return errors.New("it needs a map of strings with writeOnly: true")
	}
	if w.Set == "" || w.Name == "" || w.Value == "" || w.Versions == "" {
		return errors.New("set, name, value, and versions are required")
	}
	if w.Name == w.Value {
		return errors.New("name and value must be two properties")
	}
	for _, step := range strings.Split(w.Set, ".") {
		if step == "" {
			return fmt.Errorf("set %q has an empty step", w.Set)
		}
	}
	return nil
}

// checkMode checks the keys that set how the attribute is planned: optional, default, equality,
// and what an object may hold.
func (e ExtraAttribute) checkMode(nested bool) error {
	if e.Optional && (!e.Computed || e.Required) {
		return errors.New("optional: true needs computed: true and no required: an extra attribute that is not computed is optional already")
	}
	if e.Optional && e.WriteOnly {
		return errors.New("optional: true cannot be combined with writeOnly")
	}
	if e.Default != nil && !e.Optional {
		return errors.New("default needs optional: true and computed: true: the Framework only allows a default on a computed attribute")
	}
	if e.UseStateForUnknown && !e.Computed {
		return errors.New("useStateForUnknown needs a computed attribute")
	}
	if nested && (e.Dynamic || e.WriteOnly || e.InUpdate || len(e.MaskPaths) != 0 || e.Equality != "") {
		return errors.New("an attribute inside an object cannot be dynamic, writeOnly, inUpdate, or have maskPaths or an equality line")
	}
	if nested && e.IsSetOfObjects() {
		return errors.New("an attribute inside an object cannot be a set of objects")
	}
	if err := checkDefaultValue("default", e.Default); err != nil {
		return err
	}
	if len(e.MaskPaths) != 0 {
		if e.WriteOnly || e.Computed && !e.Optional {
			return errors.New("maskPaths cannot be combined with writeOnly, and the attribute is set by the user")
		}
		for i, p := range e.MaskPaths {
			if p == "" || slices.Contains(e.MaskPaths[:i], p) {
				return fmt.Errorf("maskPaths has an empty or repeated path %q", p)
			}
		}
	}
	return e.checkEquality()
}

func (e ExtraAttribute) checkEquality() error {
	if e.Equality == "" {
		return nil
	}
	if e.Equality != "json" && e.Equality != "yaml" {
		return fmt.Errorf("equality is %q, want json or yaml", e.Equality)
	}
	if e.Type != "string" || e.Computed && !e.Optional || e.WriteOnly {
		return errors.New("equality needs a string that the user sets, and that is not writeOnly")
	}
	return nil
}

func checkExtraName(name string) error {
	if name == "" {
		return errors.New("the attribute name is empty")
	}
	for _, r := range name {
		if r != '_' && (r < 'a' || r > 'z') && (r < '0' || r > '9') {
			return fmt.Errorf("the attribute name %q must be a Terraform name (lowercase letters, digits, underscores)", name)
		}
	}
	if name[0] < 'a' || name[0] > 'z' {
		return fmt.Errorf("the attribute name %q must start with a letter", name)
	}
	return nil
}

func (e ExtraAttribute) checkShape() error {
	if e.Dynamic {
		return e.checkDynamic()
	}
	if err := e.checkType(); err != nil {
		return err
	}
	if e.Computed && !e.Optional && (e.Required || e.WriteOnly || e.InUpdate) {
		return errors.New("computed cannot be combined with required, writeOnly, or inUpdate")
	}
	if e.WriteOnly && e.InUpdate {
		return errors.New("inUpdate cannot be combined with writeOnly: a write-only value is not in the plan or the state, so a change of only that value cannot make an Update")
	}
	return nil
}

func (e ExtraAttribute) checkDynamic() error {
	if e.ElementType != "" || e.WriteOnly {
		return errors.New("a dynamic attribute has no elementType and cannot be writeOnly")
	}
	if e.Type != "" || e.Computed {
		return errors.New("a dynamic attribute has no type and cannot be computed")
	}
	return nil
}

func (e ExtraAttribute) checkType() error {
	if e.Type != "object" && !e.isSetOfObjects() && len(e.Attributes) != 0 {
		return errors.New("attributes belong to type: object, or to type: set for a set of objects")
	}
	switch e.Type {
	case "":
		if e.ElementType != "string" && e.ElementType != "int64" {
			return fmt.Errorf("elementType is %q, want string or int64", e.ElementType)
		}
	case "string", "int64", "bool":
		if e.ElementType != "" {
			return fmt.Errorf("a %s attribute has no elementType", e.Type)
		}
	case "set", "list":
		if e.isSetOfObjects() {
			return e.checkObject()
		}
		if e.ElementType != "string" {
			return fmt.Errorf("a %s attribute needs elementType string, got %q", e.Type, e.ElementType)
		}
	case "object":
		return e.checkObject()
	default:
		return fmt.Errorf("type is %q, want string, int64, bool, set, list, or object", e.Type)
	}
	return nil
}

// isSetOfObjects reports whether the attribute is a set whose elements are objects with the
// attributes below: type: set with attributes and no elementType.
func (e ExtraAttribute) isSetOfObjects() bool {
	return e.Type == "set" && len(e.Attributes) != 0
}

// IsSetOfObjects reports whether the extra attribute is a set of objects.
func (e ExtraAttribute) IsSetOfObjects() bool { return e.isSetOfObjects() }

// checkObject checks an object extra attribute, or a set of objects: the user sets it, and it has
// attributes.
func (e ExtraAttribute) checkObject() error {
	if e.ElementType != "" || len(e.Attributes) == 0 {
		return errors.New("an object attribute, or a set of objects, has attributes and no elementType")
	}
	if e.Computed && !e.Optional || e.WriteOnly {
		return errors.New("an object attribute is set by the user: it cannot be computed-only or writeOnly")
	}
	return nil
}

// hasTypeKey reports whether the line changes the Terraform type of the field: asBool, asString,
// timeOfDay, terraformType, or storedAs.
func (l Field) hasTypeKey() bool {
	return l.AsBool || l.AsString || l.TimeOfDay || l.TerraformType != "" || l.StoredAs != ""
}

func (l Field) empty() bool {
	return l.emptyMode() && l.emptyValue() && !l.ServerOwned
}

func (l Field) emptyMode() bool {
	return !l.Skip && !l.ReadOnly && l.Description == nil && l.MarkdownDescription == nil && l.DescriptionSuffix == nil && !l.Required && !l.Optional && !l.SchemaOptional && l.Name == "" && len(l.ValueNames) == 0 && !l.hasTypeKey() && !l.DefaultArm && l.Deprecation == "" && !l.Sensitive &&
		l.Computed == nil && !l.UseStateForUnknown && !l.UseNonNullStateForUnknown && !l.RequiresReplace && !l.Inline && !l.RequestPosition && !l.ReleasedLimits && l.DropItemWhen == nil && l.ValidatePattern == nil
}

func (l Field) emptyValue() bool {
	return l.Default == nil && len(l.CreateAs) == 0 && l.Collection == "" && l.KeyedBy == nil && l.ReadEmptyAs == "" && l.ReadNullAs == "" && !l.RequireOne && !l.Fixed() &&
		l.emptyShape()
}

// emptyShape reports whether the line sets none of the keys that change how a value is shown or
// compared.
func (l Field) emptyShape() bool {
	return !l.SendUnknownAsZero && !l.SplitArms && !l.ShowInverted && l.CarrySiblings == nil &&
		!l.KeepPriorOrder && len(l.Validators) == 0 && l.Equality == "" && l.Unwrap == nil && l.UniqueBy == "" && l.RequestAs == "" && l.UpdateAs == "" && l.UpdateDefault == "" && l.ItemName == "" && !l.Negate && l.Split == "" && l.DurationFormat == "" && l.EnumAs == "" && l.Join == "" && l.ClientID == "" && l.DistributeTo == nil && l.UnsupportedIfEmpty == nil
}

func (l Field) check() error {
	if l.empty() {
		return errors.New("the line sets nothing")
	}
	if l.ValidatePattern != nil && *l.ValidatePattern {
		return errors.New("validatePattern takes only false: a new attribute validates its contract pattern without a line")
	}
	if t := l.UnsupportedIfEmpty; t != nil && (t.Summary == "" || t.Detail == "") {
		return errors.New("unsupportedIfEmpty needs a summary and a detail")
	}
	if err := l.checkConflicts(); err != nil {
		return err
	}
	if err := l.checkDistributeTo(); err != nil {
		return err
	}
	if err := l.checkDefault(); err != nil {
		return err
	}
	if err := l.checkSplitArms(); err != nil {
		return err
	}
	if err := l.checkTimeOfDay(); err != nil {
		return err
	}
	if l.Required && l.Computed != nil && *l.Computed {
		return errors.New("a required field cannot be computed")
	}
	if l.Required && l.Optional {
		return errors.New("set required or optional, not both")
	}
	// With computed: true, a schemaOptional attribute is Optional+Computed and can retain values
	// returned by the API. The request field remains required.
	if l.SchemaOptional && (l.Required || l.Optional || l.Computed != nil && !*l.Computed) {
		return errors.New("schemaOptional cannot be combined with required, optional, or computed: false")
	}
	if l.RequiresReplace && l.Computed != nil && *l.Computed {
		// Optional+Computed with RequiresReplace: when the field is omitted, any other change
		// plans its value as unknown, and the unknown value replaces the resource.
		return errors.New("requiresReplace cannot be combined with computed: true")
	}
	if err := l.Field.Check(); err != nil {
		return err
	}
	if l.Name != "" && !validAttrName.MatchString(l.Name) {
		return fmt.Errorf("name %q is not a Terraform attribute name: lower case letters, digits, and _", l.Name)
	}
	if l.Description != nil && l.MarkdownDescription != nil {
		return errors.New("set description or markdownDescription, not both")
	}
	if err := l.checkDescriptionSuffix(); err != nil {
		return err
	}
	if l.Skip && (l.hasBehavior() || l.Name != "") && !l.DistributeTo.armsForm() {
		return errors.New("a skipped field has no other behavior")
	}
	if l.TerraformType != "" && !slices.Contains([]string{"Int64", "String", "Float64", "Number"}, l.TerraformType) {
		return fmt.Errorf("terraformType is %q, want \"Int64\", \"String\", \"Float64\", or \"Number\"", l.TerraformType)
	}
	if l.StoredAs != "" && l.StoredAs != "float32" {
		return fmt.Errorf("storedAs is %q, want \"float32\"", l.StoredAs)
	}
	if l.RequestValue != "" && l.Name != "" {
		return errors.New("a requestValue field is no Terraform attribute, so name changes nothing")
	}
	if err := checkValueNames(l.ValueNames); err != nil {
		return err
	}
	if err := l.checkInlineKeys(); err != nil {
		return err
	}

	return checkValidators(l.Validators)
}

// checkDescriptionSuffix checks descriptionSuffix. It adds to the contract text, so it cannot go
// with a key that states the whole text, and it needs a field that has an attribute and a text that
// joins the contract text with one space.
func (l Field) checkDescriptionSuffix() error {
	if l.DescriptionSuffix == nil {
		return nil
	}
	suffix := *l.DescriptionSuffix
	switch {
	case l.Description != nil || l.MarkdownDescription != nil:
		return errors.New("descriptionSuffix adds to the description of the contract, and description or markdownDescription replaces it: set one of them")
	case strings.TrimSpace(suffix) == "":
		return errors.New("descriptionSuffix is empty: delete the key, or write the text that follows the description of the contract")
	case strings.TrimSpace(suffix) != suffix:
		return errors.New("descriptionSuffix must not start or end with white space: the generator puts one space between the description of the contract and the suffix")
	case l.Skip || l.Fixed():
		return errors.New("descriptionSuffix needs a field that has a Terraform attribute, but a skip or requestValue field has none")
	}
	return nil
}

// inlineKeys are the keys that an inline line can have besides inline. required says that the API
// always has the object. The others state the type, the checks, or the text of the field of the object
// that has the name of the inlined field, when there is one: the line of an inlined field has no
// attribute of its own, and that field takes its name.
var inlineKeys = map[string]bool{"inline": true, "required": true, "terraformType": true, "validators": true, "description": true, "markdownDescription": true, "deprecation": true}

// checkInlineKeys checks the keys of an inline line.
func (l Field) checkInlineKeys() error {
	if !l.Inline {
		return nil
	}
	for _, key := range l.keys() {
		if !inlineKeys[key] {
			return errors.New("an inlined field has no attribute of its own, so the line sets only inline, and required when the API always has the object: put the other keys on the lines of its fields. An object that has a field of the same name takes terraformType, validators, description, markdownDescription, and deprecation for that field")
		}
	}
	return nil
}

func (l Field) checkConflicts() error {
	if l.DefaultFromSibling != "" {
		switch {
		case l.Computed == nil || !*l.Computed:
			return errors.New("defaultFromSibling needs computed: true: the plan sets the value of an omitted attribute")
		case l.Default != nil || l.UseStateForUnknown || l.UseNonNullStateForUnknown:
			return errors.New("defaultFromSibling cannot go with default, useStateForUnknown, or useNonNullStateForUnknown: the plan keeps the state value, but a value that follows its sibling must change with it")
		case !tfNamePattern.MatchString(l.DefaultFromSibling):
			return fmt.Errorf("defaultFromSibling %q is not a Terraform attribute name", l.DefaultFromSibling)
		}
	}
	if l.UseStateForUnknown && l.UseNonNullStateForUnknown {
		return errors.New("useStateForUnknown and useNonNullStateForUnknown cannot both be set")
	}
	if l.ReadEmptyAs != "" && l.ReadEmptyAs != "null" {
		return fmt.Errorf("readEmptyAs is %q, want \"null\"", l.ReadEmptyAs)
	}
	// "empty" reads a missing string or list as empty. Any other text is the Terraform value that a
	// missing enum reads as: the generator checks that the field is an enum.
	if l.ReadEmptyAs != "" && l.ReadNullAs != "" {
		return errors.New("readEmptyAs and readNullAs cannot both be set")
	}
	if l.SendNullAsEmpty && l.ReadEmptyAs != "null" {
		return errors.New("sendNullAsEmpty needs readEmptyAs: \"null\", or the stored \"\" reads back as \"\"")
	}
	if l.Skip && l.Fixed() {
		return errors.New("requestValue sends the field, so skip cannot be set")
	}
	if err := l.checkServerOwned(); err != nil {
		return err
	}
	if l.DropItemWhen != nil {
		if !l.Skip {
			return errors.New("dropItemWhen needs skip: true: the field only filters the items, and it is no attribute")
		}
		switch v := l.DropItemWhen.(type) {
		case bool:
		case string:
			if v == "" {
				return errors.New("dropItemWhen is a bool or a non-empty string")
			}
		default:
			return fmt.Errorf("dropItemWhen is a bool or a non-empty string, not %T", l.DropItemWhen)
		}
	}
	if err := l.checkReleasedKeys(); err != nil {
		return err
	}
	if l.RequiresReplace && l.Fixed() {
		return errors.New("a requestValue field is no Terraform attribute and Update always sends it, so requiresReplace cannot be set")
	}
	if l.RequestValue != "" && len(l.RequestValueBy) != 0 {
		return errors.New("requestValue and requestValueBy cannot both be set")
	}

	for _, field := range sortedKeys(l.RequestValueBy) {
		if field == "" || l.RequestValueBy[field] == "" {
			return errors.New("requestValueBy maps a field name to an API value")
		}
	}
	if l.Equality != "" && l.Equality != EqualityYAML && l.Equality != EqualityJSON && l.Equality != EqualityCaseInsensitive {
		return fmt.Errorf("equality is %q, want %q, %q, or %q", l.Equality, EqualityYAML, EqualityJSON, EqualityCaseInsensitive)
	}
	return nil
}

// checkDistributeTo checks a distributeTo line. The list is no attribute of the resource, so the
// line states only the attribute that the items of the component get: its texts.
func (l Field) checkDistributeTo() error {
	if l.DistributeTo == nil {
		return nil
	}
	if err := l.DistributeTo.check(); err != nil {
		return err
	}
	if l.DistributeTo.Arms != nil {
		// The field has no attribute, so the line says nothing else. skip: true is what the
		// generator takes the line as, so it may be written out.
		others := slices.DeleteFunc(l.keys(), func(key string) bool { return key == "distributeTo" || key == "skip" })
		if len(others) != 0 {
			return fmt.Errorf("distributeTo.arms makes the field no attribute, so the line sets nothing besides it, not %s", strings.Join(others, ", "))
		}
		return nil
	}
	others := slices.DeleteFunc(l.keys(), func(key string) bool {
		return key == "distributeTo" || key == "description" || key == "markdownDescription" || key == "validators"
	})
	if len(others) != 0 {
		return fmt.Errorf("distributeTo moves the list into another component, so the line sets only description, markdownDescription, and validators besides it, not %s", strings.Join(others, ", "))
	}
	return nil
}

// checkTimeOfDay rejects a key that cannot work on an object that Terraform shows as one text.
func (l Field) checkTimeOfDay() error {
	if !l.TimeOfDay {
		return nil
	}
	if l.AsBool || l.AsString || l.TerraformType != "" || l.StoredAs != "" {
		return errors.New("timeOfDay shows the object as a string, so asBool, asString, terraformType, and storedAs cannot be set")
	}
	if l.CarrySiblings != nil || l.SplitArms || l.Inline || l.KeyedBy != nil || l.Collection != "" || l.Unwrap != nil || l.Split != "" || l.Join != "" || l.DurationFormat != "" {
		return errors.New("timeOfDay shows the object as one string, so carrySiblings, splitArms, inline, keyedBy, collection, unwrap, split, join, and durationFormat cannot be set")
	}
	if l.RequireOne || l.Fixed() || len(l.ValueNames) != 0 || l.Equality != "" || l.KeepPriorOrder || l.ItemName != "" || l.EnumAs != "" || l.DistributeTo != nil {
		return errors.New("timeOfDay cannot be combined with requireOne, requestValue, requestValueBy, valueNames, equality, keepPriorOrder, itemName, enumAs, or distributeTo")
	}
	return nil
}

// checkAsString rejects a key that cannot work on a oneOf that Terraform shows as one string.
func (l Field) checkAsString() error {
	if !l.AsString {
		return nil
	}
	if l.AsBool {
		return errors.New("asString and asBool cannot both be set")
	}
	if l.CarrySiblings != nil || l.SplitArms || l.Inline || l.KeyedBy != nil || l.Collection != "" || l.Unwrap != nil {
		return errors.New("asString shows the oneOf as one string, so carrySiblings, splitArms, inline, keyedBy, collection, and unwrap cannot be set")
	}
	if l.RequireOne || l.Fixed() || l.TerraformType != "" || len(l.ValueNames) != 0 || l.Equality != "" || l.KeepPriorOrder {
		return errors.New("asString cannot be combined with requireOne, requestValue, requestValueBy, terraformType, valueNames, equality, or keepPriorOrder")
	}
	if slices.ContainsFunc(l.Validators, func(v Validator) bool { return v.EnumExceptZero }) {
		return errors.New("asString shows the zero value of the enum as a value of the string, so enumExceptZero cannot be set")
	}
	return nil
}

// checkDefault checks the type of a default: a string, a bool, a number, an empty list, null, or
// an object whose values are of those types.
func (l Field) checkDefault() error {
	return checkDefaultValue("default", l.Default)
}

func checkDefaultValue(where string, value any) error {
	switch d := value.(type) {
	case nil, nullDefaultValue, string, bool, int, float64:
	case []any:
		if len(d) != 0 {
			return fmt.Errorf("%s: a list default must be empty: []", where)
		}
	case map[string]any:
		for _, name := range sortedKeys(d) {
			if err := checkDefaultValue(where+"."+name, d[name]); err != nil {
				return err
			}
		}
	default:
		return fmt.Errorf("%s is %T, want a string, a bool, a number, [], null, or an object", where, value)
	}
	return nil
}

// nullDefaultValue is the type of NullDefault.
type nullDefaultValue struct{}

// NullDefault is the Default of a line that says default: null. A YAML null decodes as nil, the
// same as a missing key, so Parse finds the key in the YAML tree and sets this value in its place.
// It plans a null list, set, map, or object for an omitted Optional and Computed attribute, where
// it would plan an unknown value without a default.
var NullDefault any = nullDefaultValue{}

// IsNullDefault reports whether a default is NullDefault.
func IsNullDefault(value any) bool {
	_, ok := value.(nullDefaultValue)
	return ok
}

// markNullDefaults finds each `default: null` of a field line, which the struct decoder cannot tell
// from a missing key, and sets NullDefault on the line. A `default: null` anywhere else is an
// error: it would change nothing.
func markNullDefaults(data []byte, f *File) error {
	var root yaml.Node
	if err := yaml.Unmarshal(data, &root); err != nil {
		return err
	}
	if len(root.Content) == 0 {
		return nil
	}
	return walkNullDefaults(root.Content[0], nil, f)
}

func walkNullDefaults(n *yaml.Node, path []string, f *File) error {
	switch n.Kind {
	case yaml.SequenceNode:
		for i, child := range n.Content {
			if err := walkNullDefaults(child, append(slices.Clone(path), strconv.Itoa(i)), f); err != nil {
				return err
			}
		}
	case yaml.MappingNode:
		for i := 0; i+1 < len(n.Content); i += 2 {
			if err := walkNullDefaultsOf(n.Content[i].Value, n.Content[i+1], path, f); err != nil {
				return err
			}
		}
	}
	return nil
}

// walkNullDefaultsOf handles one key of a mapping: a null default, or a node to walk into.
func walkNullDefaultsOf(key string, value *yaml.Node, path []string, f *File) error {
	here := append(slices.Clone(path), key)
	atFields := len(path) == 3 && path[0] == "types" && path[2] == "fields" // key names a field
	atLine := len(path) == 4 && path[0] == "types" && path[2] == "fields"   // key is a key of a line
	if key != "default" || value.Kind != yaml.ScalarNode || value.ShortTag() != "!!null" || atFields {
		return walkNullDefaults(value, here, f)
	}
	if !atLine {
		return fmt.Errorf("%s: default: null changes nothing here: only a field line (types.<Type>.fields.<field>) takes it", strings.Join(here, "."))
	}
	t := f.Types[path[1]]
	line := t.Fields[path[3]]
	line.Default = NullDefault
	t.Fields[path[3]] = line
	return nil
}

// checkSplitArms rejects a key of a splitArms line that only the lines of the arms can use.
func (l Field) checkSplitArms() error {
	if !l.SplitArms {
		return nil
	}
	for _, key := range l.keys() {
		if key != "splitArms" && key != "collection" && key != "computed" && key != "default" {
			return fmt.Errorf("a splitArms field has no attribute of its own, so %s has no effect: put it on the lines of the arms", key)
		}
	}
	return nil
}

// checkReleasedKeys checks the keys that keep a released behavior: sendUnknownAsZero,
// requestPosition, carrySiblings, and showInverted.
func (l Field) checkReleasedKeys() error {
	if l.SendUnknownAsZero && (l.Computed == nil || !*l.Computed) {
		return errors.New("sendUnknownAsZero needs computed: true: only a computed attribute is unknown in a plan")
	}
	if l.SendUnknownAsZero && l.Default != nil {
		return errors.New("a default is never unknown, so sendUnknownAsZero changes nothing")
	}
	if l.RequestPosition && (l.Required || l.Optional || l.Computed != nil || l.Default != nil || l.Fixed() || len(l.Validators) != 0) {
		return errors.New("requestPosition makes the attribute computed-only and sends the position of the item, so it takes no mode, default, requestValue, or validator")
	}
	if l.ShowInverted && l.Fixed() {
		return errors.New("a requestValue field is no Terraform attribute, so showInverted changes nothing: send the API value")
	}
	if err := l.checkAsString(); err != nil {
		return err
	}
	return l.checkCarry()
}

// checkCarry checks a carrySiblings line. The siblings live in the arm block, and a response
// without an arm has no block to hold them, so the line needs requireOne: the read then fails
// instead of dropping their values.
func (l Field) checkCarry() error {
	if l.CarrySiblings == nil {
		return nil
	}
	if err := l.CarrySiblings.check(); err != nil {
		return err
	}
	if !l.RequireOne {
		return errors.New("carrySiblings needs requireOne: true: a response without an arm has no block to hold the siblings")
	}
	return nil
}

// checkValueNames checks that every number has a name, and that no two numbers have one name.
func checkValueNames(names map[int64]string) error {
	seen := map[string]int64{}
	for _, n := range sortedIntKeys(names) {
		name := names[n]
		if name == "" {
			return fmt.Errorf("valueNames: %d has an empty name", n)
		}
		if other, ok := seen[name]; ok {
			return fmt.Errorf("valueNames: %d and %d both have the name %q", other, n, name)
		}
		seen[name] = n
	}
	return nil
}

// SortedValueNames returns the numbers of a valueNames line in ascending order with their names.
func (l Field) SortedValueNames() []ValueName {
	out := make([]ValueName, 0, len(l.ValueNames))
	for _, n := range sortedIntKeys(l.ValueNames) {
		out = append(out, ValueName{Number: n, Name: l.ValueNames[n]})
	}
	return out
}

// ValueName is one number of a valueNames line and its Terraform name.
type ValueName struct {
	Number int64
	Name   string
}

func sortedIntKeys[V any](m map[int64]V) []int64 {
	keys := make([]int64, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

// hasBehavior reports whether the line sets a behavior that a skipped field cannot have.
func (l Field) hasBehavior() bool {
	return l.ReadOnly || l.Computed != nil || l.DefaultFromSibling != "" || l.Required || l.Optional || l.SchemaOptional || len(l.CreateAs) != 0 || l.Collection != "" || l.Name != "" || l.KeyedBy != nil || l.Default != nil || l.KeepPriorOrder ||
		l.ReadEmptyAs != "" || l.ReadNullAs != "" || l.RequireOne || l.Fixed() ||
		len(l.Validators) != 0 || l.Equality != "" || l.Unwrap != nil || len(l.ValueNames) != 0 || l.hasTypeKey() || l.DefaultArm ||
		l.RequiresReplace || l.UniqueBy != "" || l.Negate || l.Split != "" || l.DurationFormat != "" || l.Join != "" || l.ClientID != "" || l.DistributeTo != nil
}

// checkLengthBetween checks the minimum and the maximum of a length: two whole numbers in order.
func checkLengthBetween(key string, limits []int) error {
	if len(limits) != 2 || limits[0] < 0 || limits[0] > limits[1] {
		return fmt.Errorf("%s needs a minimum and a maximum length, in that order", key)
	}
	return nil
}

func checkValidators(validators []Validator) error {
	for _, v := range validators {
		set := 0
		if len(v.OneOf) != 0 {
			set++
		}
		if v.SizeAtLeast != nil {
			set++
		}
		if v.SizeAtMost != nil {
			set++
		}
		if v.ValuesAre != nil {
			set++
			if err := checkLengthBetween("valuesAre.lengthBetween", v.ValuesAre.LengthBetween); err != nil {
				return err
			}
		}
		if v.LengthBetween != nil {
			set++
			if err := checkLengthBetween("lengthBetween", v.LengthBetween); err != nil {
				return err
			}
		}
		if v.LengthAtLeast != nil {
			set++
		}
		if v.LengthAtMost != nil {
			set++
		}
		if v.Enum {
			set++
		}
		if v.EnumExceptZero {
			set++
		}
		if v.Between != nil {
			if len(v.Between) != 2 || v.Between[0] > v.Between[1] {
				return errors.New("between needs a minimum and a maximum, in that order")
			}
			set++
		}
		if len(v.ExactlyOneOf) != 0 {
			set++
		}
		if len(v.AtLeastOneOf) != 0 {
			set++
		}
		if len(v.AlsoRequires) != 0 {
			set++
		}
		if len(v.ConflictsWith) != 0 {
			set++
		}
		if v.Equals != nil {
			if !*v.Equals {
				return errors.New("equals is true only: a marker bool has one valid value")
			}
			set++
		}
		if v.AtLeast != nil {
			set++
		}
		if v.RegexMatches != nil {
			set++
			if _, err := regexp.Compile(v.RegexMatches.Pattern); err != nil || v.RegexMatches.Pattern == "" {
				return fmt.Errorf("regexMatches needs a pattern that Go compiles: %q", v.RegexMatches.Pattern)
			}
		}
		if v.KeysAre != nil {
			set++
			if _, err := regexp.Compile(v.KeysAre.Pattern); err != nil || v.KeysAre.Pattern == "" {
				return fmt.Errorf("keysAre needs a pattern that Go compiles: %q", v.KeysAre.Pattern)
			}
		}
		if v.Unsupported != "" {
			set++
		}
		if set != 1 {
			return errors.New("each validator sets exactly one of oneOf, sizeAtLeast, sizeAtMost, valuesAre, lengthBetween, lengthAtLeast, lengthAtMost, enum, enumExceptZero, between, exactlyOneOf, atLeastOneOf, alsoRequires, conflictsWith, equals, atLeast, regexMatches, keysAre, and unsupported")
		}
	}
	return nil
}

// Policy returns the rule set for the model: the rules that the API keys state, and the
// exceptions that the Terraform keys cover.
func (f *File) Policy() model.Policy {
	p := f.Exceptions().Policy()
	if f.Upserts() {
		// The generator names the operations of the reshaped contract (reshape.go).
		p.Operations = model.OperationIDs{}
	}
	p.EnumAnyPrefix = append(p.EnumAnyPrefix, sortedKeys(f.Enums)...)
	for _, name := range sortedKeys(f.Types) {
		t := f.Types[name]
		for _, field := range sortedKeys(t.Fields) {
			line := t.Fields[field]
			if line.Required {
				p.ClientRequired = append(p.ClientRequired, name+"."+field)
			}
			if line.Fixed() {
				p.FixedRequest = append(p.FixedRequest, name+"."+field)
			}
			if c := line.Computed; c != nil && *c {
				p.Computed = append(p.Computed, name+"."+field)
			}
			if line.UseStateForUnknown || line.UseNonNullStateForUnknown {
				p.KeepState = append(p.KeepState, name+"."+field)
			}
			if n := line.Name; n != "" {
				if p.Names == nil {
					p.Names = map[string]string{}
				}
				p.Names[name+"."+field] = n
			}
			if line.TerraformType == "Int64" {
				p.Int64 = append(p.Int64, name+"."+field)
			}
			if line.AsBool {
				p.Bools = append(p.Bools, name+"."+field)
			}
			if line.DefaultArm {
				p.DefaultArms = append(p.DefaultArms, name+"."+field)
			}
			// Exceptions.Policy already lists a skipped or readOnly field.
			if line.statesPresence() && !line.Skip && !line.ReadOnly {
				p.Released = append(p.Released, name+"."+field)
			}
			if line.replacesServerDefault() {
				p.Defaults = append(p.Defaults, name+"."+field)
			}
		}
	}
	for _, name := range sortedKeys(f.Enums) {
		e := f.Enums[name]
		for _, v := range e.Values {
			if p.EnumValues == nil {
				p.EnumValues = map[string][]model.EnumValue{}
			}
			p.EnumValues[name] = append(p.EnumValues[name], model.EnumValue{API: v, Name: e.TFValue(v)})
		}
	}
	return p
}

// Exceptions returns the keys of the file that describe the API.
func (f *File) Exceptions() iacoverrides.Exceptions {
	e := iacoverrides.Exceptions{API: f.API.API, Unwrap: f.Unwrap}
	for name, t := range f.Types {
		if t.RequestWrapper != "" {
			if e.RequestWrappers == nil {
				e.RequestWrappers = map[string]string{}
			}
			e.RequestWrappers[name] = t.RequestWrapper
		}
		for field, line := range t.Fields {
			if e.Fields == nil {
				e.Fields = map[string]map[string]iacoverrides.Field{}
			}
			if e.Fields[name] == nil {
				e.Fields[name] = map[string]iacoverrides.Field{}
			}
			api := line.Field
			if line.Default != nil && !IsNullDefault(line.Default) {
				// optional with a static default is a Terraform exception: Terraform always sends
				// the default, so the request still has the value that the contract requires,
				// which the SDK holds as a value. A null default sends nothing: the request
				// keeps its optional line, which sends an empty list for a required one.
				api.Optional = false
			}
			e.Fields[name][field] = api
		}
	}
	return e
}

// Lines returns one description per line of the file that the contract must match,
// in a stable order. The generator uses it to report a line that matches nothing.
func (f *File) Lines() []Line {
	file := f
	var out []Line
	for _, name := range sortedKeys(f.Enums) {
		out = append(out, Line{Kind: KindEnum, Component: name, EnumZero: f.Enums[name].Zero, EnumZeroNull: f.Enums[name].ZeroNull, EnumValues: f.Enums[name].Values, EnumRejected: f.Enums[name].Rejected})
	}
	for _, name := range sortedKeys(f.Types) {
		t := f.Types[name]
		if t.Required != nil {
			out = append(out, Line{Kind: KindEmptyRequired, Component: name})
		}
		for _, field := range sortedKeys(t.Fields) {
			f := t.Fields[field]
			out = append(out, Line{Kind: KindField, Component: name, Field: field, ReadOnly: f.ReadOnly, Required: f.Required, Optional: f.Optional, Collection: f.Collection, Name: f.Name, Deprecation: f.Deprecation, NoAttribute: t.noAttribute(), RequestValueBy: f.RequestValueBy, KeyedBy: f.KeyedBy, Accepted: file.accepted(f.KeyedBy), Equality: f.Equality, Inline: f.Inline, Keys: f.keys()})
		}
		for _, group := range sortedKeys(t.Groups) {
			out = append(out, Line{Kind: KindGroup, Component: name, Field: group, GroupFields: t.Groups[group].Fields})
		}
	}
	return out
}

// FieldKeys returns every key that a field line can set, in the names of the file. A tool that
// classifies the keys (the manifest writer) uses it to find a key that it does not know.
func FieldKeys() []string {
	var out []string
	var walk func(t reflect.Type)
	walk = func(t reflect.Type) {
		for i := 0; i < t.NumField(); i++ {
			field := t.Field(i)
			tag := field.Tag.Get("yaml")
			name, options, _ := strings.Cut(tag, ",")
			switch {
			case options == "inline":
				walk(field.Type)
			case name != "" && name != "-":
				out = append(out, name)
			}
		}
	}
	walk(reflect.TypeOf(Field{}))
	slices.Sort(out)
	return out
}

// checkServerOwned checks the serverOwned key: it says why a skipped field has no attribute, and a
// field that filters items is not owned by the server.
func (l Field) checkServerOwned() error {
	if !l.ServerOwned {
		return nil
	}
	if !l.Skip {
		return errors.New("serverOwned needs skip: true: it says why the field has no attribute")
	}
	if l.DropItemWhen != nil {
		return errors.New("serverOwned and dropItemWhen cannot both be set: a filter field is not owned by the server")
	}
	return nil
}

// DropLine is a dropItemWhen line: the items of a list or set of Component objects are dropped when
// Field has Value (a bool or a string).
type DropLine struct {
	Component, Field string
	Value            any
}

// DropLines returns the dropItemWhen lines, sorted by component and field.
func (f *File) DropLines() []DropLine {
	if f == nil {
		return nil
	}
	var out []DropLine
	for _, name := range sortedKeys(f.Types) {
		for _, field := range sortedKeys(f.Types[name].Fields) {
			if v := f.Types[name].Fields[field].DropItemWhen; v != nil {
				out = append(out, DropLine{Component: name, Field: field, Value: v})
			}
		}
	}
	return out
}

// noAttribute returns the fields of the type that have no Terraform attribute, in order: skipped
// fields and requestValue fields.
func (t Type) noAttribute() []string {
	var out []string
	for _, field := range sortedKeys(t.Fields) {
		if t.Fields[field].Skip || t.Fields[field].RequestValue != "" {
			out = append(out, field)
		}
	}
	return out
}

// Kind is the kind of a Line.
type Kind string

const (
	KindEnum          Kind = "enum"
	KindEmptyRequired Kind = "empty-required"
	KindField         Kind = "field"
	KindGroup         Kind = "group"
)

// Line is one place in the contract that the file refers to.
type Line struct {
	Kind       Kind
	Component  string
	Field      string
	EnumValues []string // for an enum line: the values that the resource accepts
	EnumZero   string   // for an enum line: the Terraform value of the zero value
	// EnumZeroNull: for an enum line, the zero value reads as null and has no Terraform value.
	EnumZeroNull bool
	// EnumRejected are the values of the contract that the resource does not accept.
	EnumRejected []string
	ReadOnly     bool   // for a field line: the file says that the server sets the field
	Equality     string // for a field line: "yaml" or "json" when the line compares the value as a document
	Required     bool   // for a field line: the file says that the field is required
	Optional     bool   // for a field line: the file says that the field is optional
	Collection   string // for a field line: "set" when the file shows a list as a set
	Name         string // for a field line: the Terraform attribute name
	Deprecation  string // for a field line: the deprecation message of the line
	// NoAttribute are, for a field line, the fields of the component without a Terraform
	// attribute: skipped fields and requestValue fields. A name line can take their name.
	NoAttribute []string
	Inline      bool // for a field line: the fields of the object are top-level attributes
	// RequestValueBy is, for a field line, the API value sent for each object field that is set.
	RequestValueBy map[string]string
	// KeyedBy is, for a field line, the key and value properties of a list shown as a map.
	KeyedBy *iacoverrides.KeyedBy
	// Accepted are, for a keyedBy object line, the accepted values of each enum that has an enums
	// line, with their Terraform values: the attributes that the object can have.
	Accepted map[string]map[string]string
	Keys     []string // for a field line: every key that the line sets
	// GroupFields are, for a group line (Field is the group name), the fields that the group holds.
	GroupFields []string
}

// String names the line as it is written in the file.
func (l Line) String() string {
	switch l.Kind {
	case KindEnum:
		return "enums." + l.Component
	case KindEmptyRequired:
		return "types." + l.Component + ".required"
	case KindGroup:
		return "types." + l.Component + ".groups." + l.Field
	default:
		return "types." + l.Component + ".fields." + l.Field
	}
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return slices.Clip(keys)
}

var validAttrName = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// accepted returns the accepted values of each enum that has an enums line, for a keyedBy object
// line, and nil for any other line.
func (f *File) accepted(k *iacoverrides.KeyedBy) map[string]map[string]string {
	if k == nil || !k.Object {
		return nil
	}
	out := map[string]map[string]string{}
	for name, e := range f.Enums {
		out[name] = map[string]string{}
		for _, v := range e.Values {
			out[name][v] = e.TFValue(v)
		}
	}
	return out
}

// TypedArmsOf returns the typedArms line of the component, or nil. A component without a line
// takes the line of the typedArms object that an inline line moved into it: the arms are then
// its own fields, and it shows them as that object does.
func (f *File) TypedArmsOf(component string) *TypedArms {
	if f == nil {
		return nil
	}
	if line := f.Types[component].TypedArms; line != nil {
		return line
	}
	return f.inlinedTypedArms(component)
}

// inlinedTypedArms returns the typedArms line of the object that an inline line moved into the
// component, or nil. The generator reports an object with an asList line, and a component that
// holds more than one such object or other fields (reshape.go), so the first one is the one.
func (f *File) inlinedTypedArms(component string) *TypedArms {
	if f.Inlined == nil {
		return nil
	}
	parents := f.Inlined.Nested[component]
	for _, field := range sortedKeys(parents) {
		if line := f.Types[parents[field].Schema].TypedArms; line != nil && !line.AsList {
			return line
		}
	}
	return nil
}
