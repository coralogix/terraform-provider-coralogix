package generator

import (
	"encoding/json"
	"math"
	"slices"

	"github.com/coralogix/coralogix-management-sdk/iac/manifest"
	"github.com/coralogix/coralogix-management-sdk/iac/model"
	"github.com/coralogix/terraform-provider-coralogix/tools/iac-codegen/internal/overrides"
)

// manifestConvKinds are the conversions of a read that the manifest describes. Any other kind
// reshapes the value (a join, a time, a fold of arms), so the resource has no manifest.
var manifestConvKinds = []string{convString, convBool, convFloat64, convFloat32, convFloat64AsFloat32, convUint64,
	convInt64Wire, convInt32, convInt64, convInt32AsInt64, convEnum, convObj, convEmpty, convObjects, convObjectMap,
	convStrings, convScalars, convInts32AsInt64, convStringMap, convScalarMap, convUint64Map, convSplit, convKeyedObjects}

func isCollectionKind(k model.Kind) bool { return k == model.List || k == model.Set || k == model.Map }

func isScalarKind(k model.Kind) bool {
	switch k {
	case model.String, model.Bool, model.Number, model.Integer, model.Enum:
		return true
	}
	return false
}

// wireKindOf is the collection kind that the API JSON has.
func wireKindOf(t *model.Type) model.Kind {
	if t.WireKind != "" {
		return t.WireKind
	}
	return t.Kind
}

// facts fills the shape facts of a shown field. It returns false, with a reason, when the shape is
// one that the format cannot hold.
func (b *manifestBuilder) facts(e *manifest.Field, p placeOf, name string, t *model.Type, attr *tfAttr, cf *convField) bool {
	path := e.Path
	if !slices.Contains(manifestConvKinds, cf.Conv) {
		b.problem("%s: the read conversion %q reshapes the value", path, cf.Conv)
		return false
	}
	if reason := shapeProblem(t); reason != "" {
		b.problem("%s: %s", path, reason)
		return false
	}
	vt := t
	if isCollectionKind(t.Kind) && t.Elem != nil && isScalarKind(t.Elem.Kind) {
		vt = t.Elem
	}
	if vt.Kind == model.String && vt.Format == "date-time" {
		b.problem("%s: a time", path)
		return false
	}
	if cf.Conv == convSplit {
		// One API string that the target shows as a set of the pieces.
		e.Collection, e.JoinedBy = manifest.CollectionSet, cf.Split
	}
	if t.Keyed != nil {
		e.KeyedBy = t.Keyed.Key
	}
	if !b.absentWhenSet(e, p, cf) {
		return false
	}
	if t.Kind == model.List || t.Kind == model.Set {
		switch cf.Collection {
		case "List":
			e.Collection = manifest.CollectionList
		case "Set":
			e.Collection = manifest.CollectionSet
		default:
			b.problem("%s: the collection has no list or set conversion", path)
			return false
		}
	}
	if !b.scalarFacts(e, vt, attr, cf) {
		return false
	}
	return b.presenceFacts(e, p, name, t, vt, attr, cf)
}

// shapeProblem says why the format cannot hold the shape of a value, or returns "".
func shapeProblem(t *model.Type) string {
	switch {
	case wireKindOf(t) == model.Map && t.Kind != model.Map:
		return "the target shows a map as a " + string(t.Kind)
	case t.Elem != nil && isCollectionKind(wireKindOf(t.Elem)):
		return "a collection of collections"
	case t.Elem != nil && len(t.Elem.Wrappers) > 0 && isScalarKind(t.Elem.Kind):
		return "a collection of wrapped values"
	}
	return ""
}

// scalarFacts fills number, enum, equality, and secret.
func (b *manifestBuilder) scalarFacts(e *manifest.Field, vt *model.Type, attr *tfAttr, cf *convField) bool {
	path := e.Path
	switch vt.Kind {
	case model.Integer, model.Number:
		number, ok := numberOf(cf)
		if !ok || (vt.Kind == model.Integer) != (number == manifest.NumberInt) {
			b.problem("%s: the %s is read with the conversion %q, which the manifest cannot name", path, vt.Kind, cf.Conv)
			return false
		}
		e.Number = number
	case model.Enum:
		e.Enum, e.EnumRefused = enumFacts(cf, vt, isCollectionKind(wireKindOf(vt)) || cf.Collection != "")
		if accepted, ok := enumValidatorValues(attr); ok {
			e.Enum, e.EnumRefused = onlyAccepted(e.Enum, e.EnumRefused, accepted)
		}
	}
	if cf.Equality != "" {
		if cf.Equality != manifest.EqualityJSON && cf.Equality != manifest.EqualityYAML {
			b.problem("%s: the equality %q is not a document comparison", path, cf.Equality)
			return false
		}
		e.Equality = cf.Equality
	}
	if attr.Sensitive {
		if vt.Kind != model.String {
			b.problem("%s: a sensitive value that is not a string", path)
			return false
		}
		e.Secret = &manifest.Secret{StandIn: manifest.StandInVariable}
	}
	return true
}

// numberOf is the number fact of the conversion of a number or integer field.
func numberOf(cf *convField) (string, bool) {
	switch cf.Conv {
	case convFloat32, convFloat64AsFloat32:
		return manifest.NumberFloat32, true
	case convFloat64:
		return manifest.NumberFloat64, true
	case convInt32, convInt64, convUint64, convInt64Wire, convInt32AsInt64, convUint64Map, convInts32AsInt64:
		return manifest.NumberInt, true
	case convScalars, convScalarMap:
		switch cf.SDKType {
		case "int32", "int64":
			return manifest.NumberInt, true
		case "float32":
			return manifest.NumberFloat32, true
		case "float64":
			return manifest.NumberFloat64, true
		}
	}
	return "", false
}

// enumFacts maps each API value of the enum to the Terraform value that a read shows, from the same
// map that the generated flatten uses. A value that the flatten refuses, or that a read shows but a
// configuration does not accept (a rejected value that reads back), is in the refused map. In a
// list, set, or map, the zero value is refused: an element has no null.
func enumFacts(cf *convField, vt *model.Type, inCollection bool) (map[string]*string, map[string]string) {
	enum := map[string]*string{}
	spell := func(api, tf string) { enum[api] = &tf }
	switch m := cf.EnumMap; {
	case m != nil:
		for _, v := range m.Values {
			spell(v.API, v.FromTF())
		}
		for _, api := range m.NullAPIValues() {
			enum[api] = nil
		}
	default:
		for _, v := range vt.Values {
			spell(v, v)
		}
		if vt.EnumZero != "" && !inCollection {
			enum[vt.EnumZero] = nil
		}
	}
	refused := map[string]string{}
	if cf.EnumMap != nil {
		// A rejected value still reads back, but a configuration does not accept it: Terraform
		// would reject the text that a renderer wrote for it.
		for _, v := range cf.EnumMap.Read {
			refused[v.API] = "The provider reads this value, but a configuration does not accept it."
		}
	}
	for _, api := range append(slices.Clone(vt.Values), vt.EnumZero) {
		if _, ok := enum[api]; !ok && api != "" && refused[api] == "" {
			refused[api] = "The provider does not accept this value."
		}
	}
	if len(refused) == 0 {
		refused = nil
	}
	return enum, refused
}

// onlyAccepted moves each enum value that the validators of the attribute reject to the refused map.
// A read can show the value, but Terraform rejects the configuration that a renderer would write
// for it (for example the zero value, which an enumExceptZero line removes). A value that reads as
// null stays: it is no configuration.
func onlyAccepted(enum map[string]*string, refused map[string]string, accepted []string) (map[string]*string, map[string]string) {
	out := make(map[string]*string, len(enum))
	moved := map[string]string{}
	for api, spelling := range enum {
		if spelling != nil && !slices.Contains(accepted, *spelling) {
			moved[api] = "The provider reads this value, but a configuration does not accept it."
			continue
		}
		out[api] = spelling
	}
	if len(moved) == 0 {
		return enum, refused
	}
	if refused == nil {
		refused = map[string]string{}
	}
	for api, reason := range moved {
		refused[api] = reason
	}
	return out, refused
}

// presenceFacts fills absent and default.
func (b *manifestBuilder) presenceFacts(e *manifest.Field, p placeOf, name string, t, vt *model.Type, attr *tfAttr, cf *convField) bool {
	path := e.Path
	arm := p.arms[name]
	def, ok := b.defaultOf(e, vt, t, attr, cf)
	if !ok {
		return false
	}
	switch {
	case arm:
		if def != nil && string(def) != "null" {
			b.problem("%s: a oneOf arm has a default", path)
			return false
		}
	case def != nil:
		e.Default = def
	case e.Secret == nil && (attr.Required || cf.Value || cf.ReadNullAsEmpty):
		if vt.Kind == model.Enum && (vt.EnumZero == "" || e.Enum[vt.EnumZero] == nil) {
			break // a missing enum has no spelling to show
		}
		e.Absent = manifest.AbsentZero
	}
	return true
}

// defaultOf returns the value that a read gives when the API has none: the default that the flatten
// writes, else the default of the schema.
func (b *manifestBuilder) defaultOf(e *manifest.Field, vt, t *model.Type, attr *tfAttr, cf *convField) (json.RawMessage, bool) {
	path := e.Path
	read := cf.Missing
	if read == "" && cf.EnumMap != nil {
		read = cf.EnumMap.ReadZero
	}
	if read != "" {
		return b.checkedDefault(e, vt, read)
	}
	if cf.ReadNullAsDefault != "" {
		return b.checkedDefault(e, vt, cf.readNullDefault())
	}
	if attr.Default == "" {
		return nil, true
	}
	if attr.DefaultRaw == nil {
		b.problem("%s: the schema default %s has no value that the manifest can state", path, attr.Default)
		return nil, false
	}
	value := attr.DefaultRaw
	switch v := attr.DefaultRaw.(type) {
	case []any:
		if len(v) != 0 {
			b.problem("%s: the default is a list with values", path)
			return nil, false
		}
	case map[string]any:
		if len(v) != 0 {
			b.problem("%s: the default is an object with properties", path)
			return nil, false
		}
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) {
			b.problem("%s: the default is not a finite number", path)
			return nil, false
		}
	default:
		if overrides.IsNullDefault(v) {
			value = nil
		}
	}
	return b.checkedDefault(e, t, value)
}

// checkedDefault encodes a default and checks that it has the shape of the field.
func (b *manifestBuilder) checkedDefault(e *manifest.Field, t *model.Type, value any) (json.RawMessage, bool) {
	path := e.Path
	raw, err := json.Marshal(value)
	if err != nil {
		b.problem("%s: the default cannot be written as JSON: %v", path, err)
		return nil, false
	}
	switch t.Kind {
	case model.String:
		if _, ok := value.(string); !ok {
			b.problem("%s: the default is not a string", path)
			return nil, false
		}
	case model.Enum:
		text, ok := value.(string)
		if !ok {
			b.problem("%s: the default is not a string", path)
			return nil, false
		}
		shown := false
		for _, spelling := range e.Enum {
			shown = shown || spelling != nil && *spelling == text
		}
		if !shown {
			b.problem("%s: the default %q is not a value that a read shows", path, text)
			return nil, false
		}
	case model.Bool:
		if _, ok := value.(bool); !ok {
			b.problem("%s: the default is not a bool", path)
			return nil, false
		}
	}
	return raw, true
}

func rootSiblings(fields []*model.ResourceField) []siblingOf {
	out := make([]siblingOf, 0, len(fields))
	for _, f := range fields {
		out = append(out, siblingOf{f.Name, f.Type})
	}
	return out
}

// absentWhenSet adds the readNullWhenSet fact of a field to its entry.
func (b *manifestBuilder) absentWhenSet(e *manifest.Field, p placeOf, cf *convField) bool {
	if len(cf.NullWhenSet) == 0 {
		return true
	}
	paths, ok := b.nullWhenSetPaths(p, cf)
	e.AbsentWhenSet = paths
	return ok
}

// nullWhenSetPaths are the API paths of the siblings that a readNullWhenSet line names: the entries
// that say whether the API holds a value for them. A sibling that sits in an inlined object has the
// path of that object, and the path of an unwrapped value ends in its wrapper.
func (b *manifestBuilder) nullWhenSetPaths(p placeOf, cf *convField) ([]string, bool) {
	var paths []string
	for _, s := range cf.NullWhenSet {
		var found bool
		for _, f := range p.fields {
			attr := findAttr(p.attrs, p.component, f.Name)
			if attr == nil || attr.Name != s.TFName {
				continue
			}
			prefix := p.prefix
			if chain := b.file.NestedParents(p.component, f.Name); len(chain) == 1 {
				prefix = join(p.prefix, chain[0].Field)
			}
			path := join(prefix, f.Name)
			if wrapper := f.Type.WrapperPath(); wrapper != "" {
				path += "." + wrapper
			}
			paths = append(paths, path)
			found = true
			break
		}
		if !found {
			b.problem("%s: readNullWhenSet names %s, which has no field in the model", p.prefix, s.TFName)
			return nil, false
		}
	}
	return paths, true
}
