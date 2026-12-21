package generator

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"

	"github.com/coralogix/coralogix-management-sdk/iac/issue"
	"github.com/coralogix/coralogix-management-sdk/iac/manifest"
	"github.com/coralogix/coralogix-management-sdk/iac/model"
	iacoverrides "github.com/coralogix/coralogix-management-sdk/iac/overrides"
	"github.com/coralogix/coralogix-management-sdk/iac/sdkcheck"
	"github.com/coralogix/terraform-provider-coralogix/tools/iac-codegen/internal/overrides"
)

// manifestDir is the directory of the manifests, relative to the provider root. The file of a resource
// is <type_name>.json, in the provider module, not in the package directory.
const manifestDir = "manifests"

// manifestCodeUnsupported is the code of the issue that says why a resource has no manifest.
const manifestCodeUnsupported = "MANIFEST_UNSUPPORTED"

// manifestFor returns the manifest of a resource, or the reasons that the format cannot hold it.
// A resource that the manifest cannot describe gets no manifest: the report says why, and it is no
// failure of the run. A manifest that the format rejects is an error, because the writer is wrong.
// readHooks are the handwritten hooks that change what a read returns (readhooks.go).
func manifestFor(r *model.Resource, refs []sdkcheck.Ref, file *overrides.File, readHooks []string) (manifestResult, error) {
	return manifestForContract(r, refs, file, readHooks, nil)
}

// manifestForContract is manifestFor with the contract as a renderer builds its model from it. A
// manifest that uses a fact of format version 2 is checked against that model, because the model of
// the generator holds the fields that an inline line moved. Without it the manifest is checked
// against the model of the generator.
func manifestForContract(r *model.Resource, refs []sdkcheck.Ref, file *overrides.File, readHooks []string, plain *plainContract) (manifestResult, error) {
	data, err := buildTFResourceWith(r, "generated", file)
	if err != nil {
		return manifestResult{}, err
	}
	if data.Conv, err = buildConvWith(r, refs, file); err != nil {
		return manifestResult{}, err
	}
	if data.CRUD, err = buildCRUDWith(r, refs, file); err != nil {
		return manifestResult{}, err
	}
	if err := attachExtraAttributes(data, file); err != nil {
		return manifestResult{}, err
	}
	out := manifestResult{TypeName: data.CRUD.TypeName}
	b := &manifestBuilder{r: r, data: data, file: file, keys: fieldKeys(file), inlined: map[string]bool{}, plain: plain}
	m := b.build(readHooks)
	if len(b.problems) != 0 {
		out.Report = b.report()
		return out, nil
	}
	if report := validateManifest(m, r, plain); len(report) != 0 {
		return manifestResult{}, &EligibilityError{Report: report}
	}
	out.Manifest = m
	return out, nil
}

// validateManifest checks the manifest against the model that reads it. A manifest of format version
// 1 is checked against the model of the generator. A manifest of version 2 is checked only against
// the model that a renderer builds from the contract and the api block of the manifest: that is the
// model that reads the paths of an inline entry. The model of the generator is not checked for it.
func validateManifest(m *manifest.Manifest, r *model.Resource, plain *plainContract) issue.Report {
	if manifest.RequiredVersion(m) < 2 || plain == nil {
		return manifest.Validate(m, r)
	}
	policy := m.API.Apply(model.Policy{Existing: true})
	rendered, err := model.BuildWithPolicy(plain.doc, plain.component, plain.ids, policy)
	if err != nil {
		return issue.Report{{Code: manifestCodeUnsupported, Location: "manifest", Message: "The model that the api block of the manifest builds fails: " + err.Error() + ".",
			Remediation: "The manifest must hold every fact that its renderer needs to build the model."}}
	}
	return manifest.Validate(m, rendered)
}

// manifestResult is the manifest of a resource, or the report that says why it has none.
type manifestResult struct {
	Manifest *manifest.Manifest
	Report   issue.Report
	// TypeName is the type name of the resource without the provider prefix: the name of the file.
	TypeName string
}

type manifestBuilder struct {
	r        *model.Resource
	data     *tfResource
	file     *overrides.File
	keys     map[string][]string // the keys of each field line, by "Component.field"
	fields   []manifest.Field
	problems []string
	inlined  map[string]bool // the paths of the objects that have an inline entry
	plain    *plainContract  // the contract that says which skipped fields are read-only; nil when unknown
}

func (b *manifestBuilder) report() issue.Report {
	shown := b.problems
	more := ""
	if len(shown) > 3 {
		more = fmt.Sprintf(" (and %d more)", len(shown)-3)
		shown = shown[:3]
	}
	return issue.Report{{
		Code:        manifestCodeUnsupported,
		Location:    "manifest",
		Message:     "No manifest: " + strings.Join(shown, "; ") + more + ".",
		Remediation: "Give the generator a key for the shape, so the generated code and the manifest read the same data, or accept that the resource has no manifest.",
	}}
}

func (b *manifestBuilder) problem(format string, args ...any) {
	b.problems = append(b.problems, fmt.Sprintf(format, args...))
}

// fieldKeys returns the keys of each field line of the file, by "Component.field".
func fieldKeys(file *overrides.File) map[string][]string {
	out := map[string][]string{}
	if file == nil {
		return out
	}
	for _, line := range file.Lines() {
		if line.Kind == overrides.KindField {
			out[line.Component+"."+line.Field] = line.Keys
		}
	}
	return out
}

// shapeKeys are the keys of a field line that the manifest builder reads or that cannot change what
// a read shows. A key that is in neither list changes the shape of the shown value, so the resource
// has no manifest until the format has the shape.
var (
	manifestReadKeys = []string{"skip", "readOnly", "required", "optional", "schemaOptional", "computed", "name", "default",
		"readEmptyAs", "readNullAs", "collection", "enumAs", "sensitive", "equality", "storedAs", "terraformType",
		"dropItemWhen", "serverOwned", "requestValue", "requestValueBy"}
	manifestNeutralKeys = []string{"description", "markdownDescription", "descriptionSuffix", "deprecation", "validators",
		"useStateForUnknown", "useNonNullStateForUnknown", "requiresReplace", "uniqueBy", "keepPriorOrder",
		"sendNullAsEmpty", "sendUnknownAsZero", "requestAs", "updateAs", "updateDefault", "clientID",
		"defaultFromSibling", "requireOne", "negate", "createAs", "defaultArm", "requestPosition", "releasedLimits", "validatePattern"}
)

// tfAttrFields classifies the fields of tfAttr. A field that is set and not listed here makes the
// builder refuse the resource: a new field of the struct must be classified before a manifest can
// rely on it. "read" fields are the ones the builder reads. "neutral" fields cannot change what a
// read shows (texts, validators, plan modifiers).
var tfAttrRead = []string{"Name", "Kind", "ValueKind", "Required", "Optional", "Computed", "ElementType", "Default",
	"DefaultRaw", "Sensitive", "Attributes", "Component", "Property", "ObjectComponent", "OneOfGroup", "OneOfRequired",
	"RootArm", "EnumSchema", "EnumChoices", "Uint64", "AlwaysReturned"}

var tfAttrNeutral = []string{"Description", "PlainDescription", "VerbatimDescription", "DescriptionSuffix",
	"DeprecationMessage", "Validators", "GroupValidators", "ElemValidators", "ItemValidators", "EnumValueSets",
	"SiblingRules", "UpSteps", "ArmConflicts", "Modifiers", "ItemModifiers", "ServerDefault", "ServerFilled", "Example", "IaC",
	"ServerSetInRequest", "CustomType", "ContractEnum", "EnumZeroAPI", "EnumZeroChoice"}

// convFieldRead and convFieldNeutral classify the fields of convField as tfAttrRead does.
var convFieldRead = []string{"TFName", "Model", "SDK", "Conv", "Collection", "SDKType", "Object", "ElemType", "Enum",
	"EnumZero", "EnumMap", "ReadEmptyAsNull", "ReadNullAsEmpty", "Equality", "Value", "DropWhen", "Missing",
	"ReadNullAsValue", "ReadNullAsDefault", "EnumVariant", "CaseInsensitive", "RequestValue", "FixedValue"}

var convFieldNeutral = []string{"KeepPriorOrder", "PriorVia", "SetPrior", "ObjectValue", "FlattenOnly", "SendNullAsEmpty",
	"SendUnknownAsZero", "ZeroType", "UnknownValue", "SendEmpty", "SDKSliceType", "ClientID", "EchoID", "RequestValueBy", "Carried", "refPath", "Zero"}

// convObjectRead and convObjectNeutral classify the fields of convObject as tfAttrRead does. The rest
// regroups fields, or reports an unsupported arm on a read, which a manifest cannot say.
var convObjectRead = []string{"Func", "Model", "SDK", "Fields", "Expand", "Flatten", "AttrTypes", "AttrTypesFunc"}

var convObjectNeutral = []string{"NeedsPrior", "Same", "SameChecks", "ExtraFlatten", "DefaultArms", "Parents"}

// unclassified returns the names of the fields of v (a struct or a pointer to one) that are set and
// that read and neutral do not list.
func unclassified(v any, read, neutral []string) []string {
	rv := reflect.Indirect(reflect.ValueOf(v))
	var out []string
	for i := 0; i < rv.NumField(); i++ {
		name := rv.Type().Field(i).Name
		if rv.Field(i).IsZero() || slices.Contains(read, name) || slices.Contains(neutral, name) {
			continue
		}
		out = append(out, name)
	}
	return out
}

func (b *manifestBuilder) build(readHooks []string) *manifest.Manifest {
	b.resourceLevel(readHooks)
	root := b.data.Conv.Resource
	if root == nil {
		b.problem("the resource has no read conversion")
		return nil
	}
	b.checkObject("the resource", b.r.Name, root)
	arms := armNames(b.r.Groups)
	for _, f := range b.r.Fields {
		b.field(placeOf{prefix: "", target: "", component: b.r.Name, attrs: b.data.Attributes, conv: root, arms: arms}, f.Name, f.Type, 0)
	}
	b.skipped(b.r.Name, "", slices.Collect(func(yield func(string) bool) {
		for _, f := range b.r.Fields {
			if !yield(f.Name) {
				return
			}
		}
	}))
	if len(b.problems) != 0 {
		return nil
	}
	typeName := "coralogix_" + b.data.CRUD.TypeName
	return &manifest.Manifest{
		FormatVersion: manifest.FormatVersion,
		Component:     b.r.Name,
		Target:        manifest.Target{Type: manifest.TargetResource, Name: typeName},
		Fields:        b.fields,
		API:           b.api(),
	}
}

// api is the api block of the manifest: the facts that a renderer needs to build the model of the
// resource from the contract. Only an overwrite collection needs them (one write replaces every
// item, the Get has a fixed query, the items go in a request wrapper). A renderer builds every
// other resource with the contract alone, and the manifest stays at format version 1.
func (b *manifestBuilder) api() *manifest.API {
	if !b.r.Policy.Overwrite {
		return nil
	}
	return manifest.APIOf(b.r.Policy)
}

// resourceLevel refuses what changes a read outside the fields: a hook, a regrouping of fields, or
// an attribute that has no API field.
func (b *manifestBuilder) resourceLevel(readHooks []string) {
	if len(readHooks) != 0 {
		b.problem("handwritten hooks change what a read returns (%s)", strings.Join(readHooks, ", "))
	}
	if f := b.file; f != nil && f.API.Switch != nil {
		// The manifest has no write but the write request: it cannot say that other calls set a field.
		b.problem("api.switch sets %s with operations of its own", f.API.Switch.Field)
	}
	if f := b.file; f != nil {
		switch {
		case f.AfterFlatten:
			b.problem("the afterFlatten hook changes what a read returns")
		case f.GetHooks:
			b.problem("the getHooks hooks change what a read returns")
		case len(f.Groups) != 0:
			b.problem("the groups lines regroup the fields")
		case f.Upserts():
			b.problem("the upsert lines reshape the contract")
		case f.Inlined != nil && b.topInlined():
			b.problem("the inline lines move fields of the resource itself")
		}
	}
	b.extraAttributes(b.data.Attributes, "")
	c := b.data.Conv
	switch {
	case len(c.Distributions) != 0:
		b.problem("distributeTo moves list items into other objects")
	case len(c.KeyedObjects) != 0:
		b.problem("keyedBy shows a list as a map")
	case len(c.ItemProjections) != 0:
		b.problem("itemName shows objects as strings")
	case len(c.RootUnsupported) != 0:
		b.problem("unsupportedArms refuses arms of the resource")
	case len(c.Arms) != 0:
		b.problem("the response of the resource holds inlined arms")
	}
}

// topInlined reports whether an inline line moves a field out of an object of the resource itself.
// An inline line of a nested component is described by an inline entry. One of the resource is not.
func (b *manifestBuilder) topInlined() bool {
	i := b.file.Inlined
	return len(i.Create) != 0 || len(i.Update) != 0 || len(i.Get) != 0
}

// extraAttributes refuses an attribute that has no API field and that a configuration needs: a
// required one, or a write-only one, whose value the API never returns. An optional extra attribute
// is another way to write a value, so a manifest without it still gives a valid configuration.
func (b *manifestBuilder) extraAttributes(attrs []*tfAttr, parent string) {
	for _, a := range attrs {
		at := join(parent, a.Name)
		if a.Extra && (a.Required || a.WriteOnly) {
			b.problem("%s: an attribute that has no API field is required or write-only", at)
		}
		b.extraAttributes(a.Attributes, at)
	}
}

// checkObject refuses an object whose conversion does more than read its fields: it regroups them,
// or it makes the read fail for an arm that the provider does not support. A renderer that followed
// the manifest would drop the arm in silence, where the provider reports an error.
func (b *manifestBuilder) checkObject(where, component string, o *convObject) {
	if len(o.FlattenParents) != 0 && len(b.file.NestedInlined()[component]) != 0 {
		// The flatten reads the fields that an inline line moved out of the objects of the parents.
		// The inline entries of the manifest say the same.
		c := *o
		c.FlattenParents = nil
		o = &c
	}
	if len(o.Unsupported) != 0 {
		b.problem("%s: the provider refuses the oneOf arms %s on a read (unsupportedArms)", where, unsupportedNames(o.Unsupported))
	}
	if extra := unclassified(o, convObjectRead, convObjectNeutral); len(extra) != 0 {
		b.problem("%s: the read conversion of the object has %s, which the manifest does not describe", where, strings.Join(extra, ", "))
	}
}

func unsupportedNames(arms []unsupportedArm) string {
	names := make([]string, 0, len(arms))
	for _, a := range arms {
		names = append(names, a.SDK)
	}
	return strings.Join(names, ", ")
}

func armNames(groups []model.OneOfGroup) map[string]bool {
	arms := map[string]bool{}
	for _, g := range groups {
		for _, a := range g.Arms {
			arms[a] = true
		}
	}
	return arms
}

// placeOf is a place of the resource where fields are listed: the resource, an object, or the item
// of a list, set, or map.
type placeOf struct {
	prefix    string // the API path of the place, for example "rules[]"
	target    string // the target path of the place
	component string // the OpenAPI component of the place
	attrs     []*tfAttr
	conv      *convObject
	arms      map[string]bool // fields of the place that are oneOf arms
}

func join(prefix, name string) string {
	if prefix == "" {
		return name
	}
	return prefix + "." + name
}

const maxManifestDepth = 24

// field adds the entry of one field and the entries below it.
func (b *manifestBuilder) field(p placeOf, name string, t *model.Type, depth int) {
	prefix, ok := b.inlinePrefix(p, name)
	if !ok {
		return
	}
	path := join(prefix, name)
	if !b.shapeAllowed(path, t, depth) {
		return
	}
	if wrapper := t.WrapperPath(); wrapper != "" {
		path += "." + wrapper // the wrapper object is part of the path
	}
	b.checkKeys(path, p.component, name)
	attr, cf, ok := b.readSources(p, path, name, t)
	if !ok {
		return
	}
	entry := manifest.Field{Path: path, Target: join(p.target, attr.Name)}
	if !b.facts(&entry, p, name, t, attr, cf) {
		return
	}
	b.add(entry)
	b.below(p, entry, t, attr, cf, depth)
}

// shapeAllowed refuses the shapes that the format has no entry for.
func (b *manifestBuilder) shapeAllowed(path string, t *model.Type, depth int) bool {
	switch k := t.Keyed; {
	case depth > maxManifestDepth:
		b.problem("%s nests more than %d levels", path, maxManifestDepth)
	case t.Projected != nil:
		b.problem("%s: the target shows the objects as strings", path)
	case k != nil && (k.Value != "" || k.Object || k.KeyAs != "" || len(k.Values) != 0):
		b.problem("%s: the map takes its value from one property or from an attribute for each key", path)
	default:
		return true
	}
	return false
}

// readSources finds the schema attribute and the read conversion of a field. It adds the entry of a
// field that no value shows (computed or fixed), and returns false when nothing more is to be added.
func (b *manifestBuilder) readSources(p placeOf, path, name string, t *model.Type) (*tfAttr, *convField, bool) {
	attr := findAttr(p.attrs, p.component, name)
	if attr == nil {
		if b.file != nil && b.file.Types[p.component].Fields[name].Fixed() {
			b.add(manifest.Field{Path: path, Omit: manifest.OmitFixed})
			return nil, nil, false
		}
		b.problem("%s: the resource has no attribute for the field", path)
		return nil, nil, false
	}
	if extra := unclassified(attr, tfAttrRead, tfAttrNeutral); len(extra) != 0 {
		b.problem("%s: the schema attribute has %s, which the manifest does not describe", path, strings.Join(extra, ", "))
		return nil, nil, false
	}
	if computedOnly(attr) {
		b.add(manifest.Field{Path: path, Omit: b.computedReason(p, name, attr)})
		return nil, nil, false
	}
	cf := findConv(p.conv, attr.Name)
	if cf == nil {
		b.problem("%s: the read conversion has no field %s", path, attr.Name)
		return nil, nil, false
	}
	// A split, a keyed map, and a wrapper are described by the entry and its path. The conversion
	// holds the same facts as the model, so each one must be backed by the model.
	described := *cf
	described.Split, described.Keyed, described.Wrap = "", nil, nil
	if extra := unclassified(&described, convFieldRead, convFieldNeutral); len(extra) != 0 {
		b.problem("%s: the read conversion has %s, which the manifest does not describe", path, strings.Join(extra, ", "))
		return nil, nil, false
	}
	switch {
	case cf.Wrap != nil && len(t.Wrappers) == 0 && (t.Elem == nil || len(t.Elem.Wrappers) == 0):
		b.problem("%s: the read conversion unwraps a value that the model does not wrap", path)
	case cf.Keyed != nil && t.Keyed == nil:
		b.problem("%s: the read conversion keys a list that the model does not key", path)
	case cf.Conv == "fixed":
		b.add(manifest.Field{Path: path, Omit: manifest.OmitFixed})
	default:
		return attr, cf, true
	}
	return nil, nil, false
}

// checkKeys refuses a field whose line has a key that changes the shape of the shown value.
func (b *manifestBuilder) checkKeys(path, component, name string) {
	for _, key := range b.keys[component+"."+name] {
		if key == "split" || key == "keyedBy" {
			continue // the entry says them: joinedBy, and keyedBy with the key entry
		}
		if !slices.Contains(manifestReadKeys, key) && !slices.Contains(manifestNeutralKeys, key) {
			b.problem("%s: the key %s changes the shape of the shown value", path, key)
		}
	}
}

// computedReason says why a computed-only field is not shown. The id of the resource is its identity.
func (b *manifestBuilder) computedReason(p placeOf, name string, a *tfAttr) string {
	if p.prefix == "" && a.Name == "id" && (name == b.r.ID() || b.r.Singleton && b.file.IDFromAPI()) {
		return manifest.OmitIdentity
	}
	return manifest.OmitComputed
}

func (b *manifestBuilder) add(f manifest.Field) { b.fields = append(b.fields, f) }

func findAttr(attrs []*tfAttr, component, property string) *tfAttr {
	for _, a := range attrs {
		if a.Component == component && a.Property == property {
			return a
		}
	}
	return nil
}

func findConv(o *convObject, tfName string) *convField {
	if o == nil {
		return nil
	}
	for _, f := range o.Fields {
		if f.TFName == tfName {
			return f
		}
	}
	return nil
}

// below adds the fields of an object, and of the items of a list, set, or map of objects.
func (b *manifestBuilder) below(p placeOf, entry manifest.Field, t *model.Type, attr *tfAttr, cf *convField, depth int) {
	if t.Keyed != nil {
		b.keyedBelow(entry, t, attr, cf, depth)
		return
	}
	item, step := itemOf(t)
	if item == nil {
		return
	}
	prefix, target := entry.Path+step, entry.Target+step
	if wrapper := item.WrapperPath(); wrapper != "" && step != "" {
		// The path of an object field has its wrapper already. The wrapper around each item of a
		// collection comes after the step.
		prefix += "." + wrapper
	}
	if len(item.Fields) == 0 {
		return // an object with no fields: an arm that is set with {}
	}
	if cf.Object == nil {
		b.problem("%s: the read conversion has no object", entry.Path)
		return
	}
	b.checkObject(entry.Path, item.Schema, cf.Object)
	arms := armNames(item.Groups)
	if item.Kind == model.OneOf {
		for _, f := range item.Fields {
			arms[f.Name] = true
		}
	}
	next := placeOf{prefix: prefix, target: target, component: item.Schema, attrs: attr.Attributes, conv: cf.Object, arms: arms}
	have := make([]string, 0, len(item.Fields))
	for _, f := range item.Fields {
		b.field(next, f.Name, f.Type, depth+1)
		have = append(have, f.Name)
	}
	b.skipped(item.Schema, prefix, have)
}

// keyedBelow adds the fields of the items of a list that the target shows as a map. The API path goes
// through "[]" and the target path through "{}". The key property of the item is the key of the map,
// so it has an entry that omits it.
func (b *manifestBuilder) keyedBelow(entry manifest.Field, t *model.Type, attr *tfAttr, cf *convField, depth int) {
	elem := t.Elem
	if elem == nil || elem.Kind != model.Object || cf.Object == nil {
		b.problem("%s: the map has no object value", entry.Path)
		return
	}
	if elem.WrapperPath() != "" {
		b.problem("%s: a wrapper object around each item of the map", entry.Path)
		return
	}
	prefix, target := entry.Path+manifestElemItem, entry.Target+manifestElemValue
	b.add(manifest.Field{Path: join(prefix, t.Keyed.Key), Omit: manifest.OmitKey})
	b.checkObject(entry.Path, elem.Schema, cf.Object)
	next := placeOf{prefix: prefix, target: target, component: elem.Schema, attrs: attr.Attributes, conv: cf.Object, arms: armNames(elem.Groups)}
	have := []string{t.Keyed.Key}
	for _, f := range elem.Fields {
		b.field(next, f.Name, f.Type, depth+1)
		have = append(have, f.Name)
	}
	b.skipped(elem.Schema, prefix, have)
}

// inlinePrefix returns the API path of the object that holds the field at the place, and adds the
// inline entry of that object once. An inline line moved the field out of the object, so the model of
// the generator holds it at the place, and the API holds it inside the object.
func (b *manifestBuilder) inlinePrefix(p placeOf, name string) (string, bool) {
	chain := b.file.NestedParents(p.component, name)
	switch {
	case len(chain) == 0:
		return p.prefix, true
	case len(chain) > 1:
		b.problem("%s: the field is inside objects that inline lines nest", join(p.prefix, name))
		return "", false
	case chain[0].Kept != "" || chain[0].Same:
		b.problem("%s: the object %s keeps other arms beside the inlined fields, or has a field of its own name", join(p.prefix, name), chain[0].Field)
		return "", false
	}
	object := join(p.prefix, chain[0].Field)
	if !b.inlined[object] {
		b.inlined[object] = true
		b.add(manifest.Field{Path: object, Inline: true})
	}
	return object, true
}

// itemOf returns the object that holds the fields below a value, and the path step that leads to it:
// "" for an object, "[]" for the item of a list or set, "{}" for the value of a map. It returns nil
// for a value with no object below it.
func itemOf(t *model.Type) (*model.Type, string) {
	isObject := func(e *model.Type) bool { return e != nil && (e.Kind == model.Object || e.Kind == model.OneOf) }
	switch {
	case t.Kind == model.Object || t.Kind == model.OneOf:
		return t, ""
	case (t.Kind == model.List || t.Kind == model.Set) && isObject(t.Elem):
		return t.Elem, manifestElemItem
	case t.Kind == model.Map && isObject(t.Elem):
		return t.Elem, manifestElemValue
	}
	return nil, ""
}

// manifestElemItem and manifestElemValue are the path steps of a list or set item and of a map value.
const (
	manifestElemItem  = "[]"
	manifestElemValue = "{}"
)

// skipped adds an entry for each field of the component that a skip line removed from the model.
// The API still sends it. A dropItemWhen line makes it the filter of the item, and a serverOwned
// line, or a contract that marks the field read-only, says that the server owns the value, so the
// entry is computed.
func (b *manifestBuilder) skipped(component, prefix string, have []string) {
	for _, key := range b.r.Policy.Skip {
		i := strings.LastIndexByte(key, '.')
		if i < 0 || key[:i] != component || slices.Contains(have, key[i+1:]) {
			continue
		}
		field := key[i+1:]
		holder, ok := b.inlinePrefix(placeOf{prefix: prefix, component: component}, field)
		if !ok {
			continue
		}
		path := join(holder, field)
		line := overrides.Field{}
		if b.file != nil {
			line = b.file.Types[component].Fields[field]
		}
		if line.DropItemWhen == nil {
			omit := manifest.OmitSkipped
			if line.ServerOwned || b.contractReadOnly(component, field) {
				omit = manifest.OmitComputed
			}
			b.add(manifest.Field{Path: path, Omit: omit})
			continue
		}
		value, err := json.Marshal(line.DropItemWhen)
		if err != nil {
			b.problem("%s: dropItemWhen: %v", path, err)
			continue
		}
		b.add(manifest.Field{Path: path, Omit: manifest.OmitFilter, DropItemWhen: value})
	}
}

// contractReadOnly reports whether the contract marks the field of the component read-only.
func (b *manifestBuilder) contractReadOnly(component, field string) bool {
	if b.plain == nil || b.plain.doc == nil || b.plain.doc.Components == nil || b.plain.doc.Components.Schemas == nil {
		return false
	}
	proxy := b.plain.doc.Components.Schemas.GetOrZero(component)
	if proxy == nil {
		return false
	}
	schema, err := proxy.BuildSchema()
	if err != nil {
		return false
	}
	if schema.Properties == nil || schema.Properties.GetOrZero(field) == nil {
		return false
	}
	return iacoverrides.ContractReadOnly(schema, field)
}

// manifestReport is where a run says that a resource has no manifest.
var manifestReport io.Writer = os.Stderr

// manifestProviderFile returns the manifest file of the resource in the provider module. A resource
// that the format cannot describe has no manifest: the file that an earlier run wrote is removed, and
// the run reports why.
func manifestProviderFile(providerRoot, pkg string, validated *validatedResource) (providerFile, error) {
	hooks, err := readHooksOf(providerRoot, pkg)
	if err != nil {
		return providerFile{}, fmt.Errorf("read the hooks of the provider: %w", err)
	}
	result, err := manifestForContract(validated.resource, validated.refs, validated.overrides, hooks, validated.plain)
	if err != nil {
		return providerFile{}, fmt.Errorf("manifest: %w", err)
	}
	path := filepath.Join(providerRoot, manifestDir, result.TypeName+".json")
	if result.Manifest == nil {
		for _, problem := range result.Report {
			_, _ = fmt.Fprintf(manifestReport, "tfgen: %s: %s\n", pkg, problem.Message)
		}
		return providerFile{path: path}, nil
	}
	data, err := manifest.Write(result.Manifest)
	if err != nil {
		return providerFile{}, fmt.Errorf("manifest: %w", err)
	}
	return providerFile{path: path, data: data}, nil
}
