package generator

import (
	"fmt"
	"slices"
	"strings"

	"github.com/coralogix/terraform-provider-coralogix/tools/iac-codegen/internal/overrides"
)

// writeOnlyInto is a write-only map of the resource whose values the request adds as items of a set
// of objects (the writeOnlyInto key of an extra attribute). writeonly.go does the work.
type writeOnlyInto struct {
	Secrets, SecretsModel   string // the write-only map: Terraform name and Go field
	Versions, VersionsModel string // the map of versions
	Root, RootModel         string // the attribute of the resource on the way to the set
	RootType                string // the Go type of RootModel: types.List or types.Set
	Steps                   []string
	Lists                   int // the lists on the way: a key has an index for each
	NameAttr, ValueAttr     string
	// FirstItemSet is the state path of the set in the first item of each list on the way, for
	// example config_overrides.0.message_config.fields. The acceptance test keys its values there.
	FirstItemSet string
	// ValueProperty is the API name of the value attribute. The acceptance test redacts it, because
	// the request holds the write-only value under it.
	ValueProperty string
}

// writeOnlyImportIgnore returns the state paths that an import cannot match when the acceptance
// file sets a write-only map: an import has no versions, so it reads every item of the set, the
// write-only ones too. The file keys its values on the first item of each list.
func writeOnlyImportIgnore(into []writeOnlyInto, values map[string]string) []string {
	var out []string
	for _, w := range into {
		if _, ok := values[w.Secrets]; ok {
			out = append(out, w.Versions, w.FirstItemSet)
		}
	}
	return out
}

// writeOnlyDataSourceSkip returns the counts that the data source checks do not compare with the
// resource: the data source reads the items that hold a write-only value, and the resource drops them.
func writeOnlyDataSourceSkip(into []writeOnlyInto, values map[string]string) []string {
	var out []string
	for _, w := range into {
		if _, ok := values[w.Secrets]; ok {
			out = append(out, w.FirstItemSet+".#")
		}
	}
	return out
}

// writeOnlyDescriptions replace the text that the data source copies from the resource: a data source
// reads every item of the set, the ones with a write-only value too, and has no write-only map.
func writeOnlyDescriptions(into []writeOnlyInto) []dsDescription {
	var out []dsDescription
	for _, w := range into {
		set := strings.ReplaceAll(w.FirstItemSet, ".0", "[]")
		out = append(out,
			dsDescription{Path: w.Secrets, Text: fmt.Sprintf("Always null in a data source. Every `%s` is in `%s`, also one that the resource sets with `%s`. A secret value is returned there.", w.ValueAttr, set, w.Secrets)},
			dsDescription{Path: w.Versions, Text: "Always null in a data source."})
	}
	return out
}

// writeOnlyValueFields returns the API names that hold a write-only value in a request.
func writeOnlyValueFields(into []writeOnlyInto) []string {
	out := make([]string, 0, len(into))
	for _, w := range into {
		out = append(out, w.ValueProperty)
	}
	return out
}

// attachWriteOnlyInto resolves the writeOnlyInto key of each extra attribute against the schema.
// It runs after every extra attribute is attached.
func attachWriteOnlyInto(out *tfResource, file *overrides.File) error {
	if file == nil {
		return nil
	}
	for _, component := range extraComponents(file) {
		extras := file.Types[component].ExtraAttributes
		for _, name := range extraNames(extras) {
			w := extras[name].WriteOnlyInto
			if w == nil {
				continue
			}
			location := fmt.Sprintf("types.%s.extraAttributes.%s.writeOnlyInto", component, name)
			if component != file.Resource {
				return fmt.Errorf("%s: applies to an attribute of the resource %s", location, file.Resource)
			}
			into, err := resolveWriteOnlyInto(out, file, name, w)
			if err != nil {
				return fmt.Errorf("%s: %w", location, err)
			}
			out.WriteOnlyInto = append(out.WriteOnlyInto, into)
		}
	}
	return nil
}

func resolveWriteOnlyInto(out *tfResource, file *overrides.File, name string, w *overrides.WriteOnlyInto) (writeOnlyInto, error) {
	if out.CRUD == nil || !out.CRUD.Existing {
		return writeOnlyInto{}, fmt.Errorf("needs mode: existing")
	}
	model := extraModel(out, file.Resource)
	into := writeOnlyInto{Secrets: name, Versions: w.Versions}
	if err := resolveWriteOnlyVersions(out, file, &into); err != nil {
		return into, err
	}
	set, err := resolveWriteOnlyPath(out.Attributes, w.Set, &into)
	if err != nil {
		return into, err
	}
	if err := resolveWriteOnlyItem(set, w, &into); err != nil {
		return into, err
	}
	for _, f := range model.Fields {
		switch f.TFName {
		case into.Secrets:
			into.SecretsModel = f.Name
		case into.Versions:
			into.VersionsModel = f.Name
		case into.Root:
			into.RootModel, into.RootType = f.Name, f.Type
		}
	}
	if into.RootType != "types.List" && into.RootType != "types.Set" {
		// An object of the resource is a Go struct in the model, which writeonly.go cannot walk.
		return into, fmt.Errorf("set %q starts at %s, which the model holds as %s: the first step must be a list of objects, or the set", w.Set, into.Root, into.RootType)
	}
	return into, nil
}

func resolveWriteOnlyVersions(out *tfResource, file *overrides.File, into *writeOnlyInto) error {
	versions, ok := file.Types[file.Resource].ExtraAttributes[into.Versions]
	if !ok {
		return fmt.Errorf("versions names %q, which is no extra attribute of the resource %s", into.Versions, file.Resource)
	}
	if versions.Type != "" || versions.ElementType != "int64" || versions.WriteOnly || versions.Computed || !versions.InUpdate {
		return fmt.Errorf("versions %q must be a map of int64 with inUpdate: true, not write-only or computed: a change of a version sends the values again", into.Versions)
	}
	if slices.ContainsFunc(out.WriteOnlyInto, func(o writeOnlyInto) bool { return o.Versions == into.Versions }) {
		return fmt.Errorf("versions %q already holds the versions of another write-only map", into.Versions)
	}
	// The API holds no version, so the state keeps the one of the plan or the prior state.
	out.CRUD.KeptExtras = append(out.CRUD.KeptExtras, keptExtra{TFName: into.Versions, Model: camelize(into.Versions), Type: "types.Map"})
	return nil
}

// resolveWriteOnlyPath finds the set of objects at the API path set. Each step before the set is
// an object or a list of objects. It returns the set.
func resolveWriteOnlyPath(attrs []*tfAttr, set string, into *writeOnlyInto) (*tfAttr, error) {
	steps := strings.Split(set, ".")
	var at *tfAttr
	for i, step := range steps {
		next := attrByProperty(attrs, step)
		if next == nil {
			return nil, fmt.Errorf("set %q: no attribute shows the API field %q", set, step)
		}
		if computedOnly(next) {
			return nil, fmt.Errorf("set %q: %s is computed-only, so the configuration never sets it", set, next.Name)
		}
		last := i == len(steps)-1
		switch {
		case last && next.ValueKind == "Set" && len(next.Attributes) != 0:
		case last:
			return nil, fmt.Errorf("set %q ends at %s, which is no set of objects", set, next.Name)
		case next.ValueKind == "List" && len(next.Attributes) != 0:
			into.Lists++
		case next.ValueKind == "Object":
		default:
			return nil, fmt.Errorf("set %q goes through %s, which is no object or list of objects: a key cannot name one item of it", set, next.Name)
		}
		if i == 0 {
			into.Root, into.FirstItemSet = next.Name, next.Name
		} else {
			into.Steps = append(into.Steps, next.Name)
			into.FirstItemSet += "." + next.Name
		}
		if next.ValueKind == "List" && !last {
			into.FirstItemSet += ".0"
		}
		at, attrs = next, next.Attributes
	}
	return at, nil
}

// resolveWriteOnlyItem checks the item of the set: the name and the value are plain strings, and
// no other attribute is required, because the added item has every other attribute null.
func resolveWriteOnlyItem(set *tfAttr, w *overrides.WriteOnlyInto, into *writeOnlyInto) error {
	for _, item := range set.Attributes {
		switch item.Property {
		case w.Name:
			into.NameAttr = item.Name
		case w.Value:
			into.ValueAttr, into.ValueProperty = item.Name, item.Property
		default:
			if item.Required {
				return fmt.Errorf("the items of %s require %s, which an added item cannot set", set.Name, item.Name)
			}
			continue
		}
		if item.ValueKind != "String" || item.CustomType != "" || computedOnly(item) {
			return fmt.Errorf("%s of the items of %s must be a plain string that the configuration sets", item.Name, set.Name)
		}
	}
	if into.NameAttr == "" || into.ValueAttr == "" {
		return fmt.Errorf("the items of %s need the properties %q and %q", set.Name, w.Name, w.Value)
	}
	return nil
}

func attrByProperty(attrs []*tfAttr, property string) *tfAttr {
	for _, a := range attrs {
		if a.Property == property && !a.Extra {
			return a
		}
	}
	return nil
}
