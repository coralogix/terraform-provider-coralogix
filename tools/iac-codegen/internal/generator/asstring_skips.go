package generator

import (
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"

	"github.com/coralogix/terraform-provider-coralogix/tools/iac-codegen/internal/overrides"
	"github.com/pb33f/libopenapi/datamodel/high/base"
	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
	"go.yaml.in/yaml/v4"
)

// The same holds for a typedArms.asList message: a field beside its arms, and an arm other than the
// first arm without fields and the list arm, has no place in the list, so the contract loses it.

// A field with a timeOfDay line shows a message of hours and minutes as one string, "HH:MM", so a property
// that the API adds to that message is dropped in the same way.

// A field with an asString line shows a message as one string. The message is a oneOf of exactly two
// arms (an enum and a string), or of arms without fields. The string cannot show anything else, so a
// property that the API adds to the message has no place in the schema: a field beside the arms, and a
// new arm that is no enum, string, or empty object. dropStringArmExtras takes such properties out of
// the contract before the model reads it, so the message stays the oneOf that the line needs. Expand
// leaves the property unset, and flatten drops it, as for the extra fields of a typedArms.asList arm.

// dropStringArmExtras returns the contract without the properties that the messages of the asString
// lines cannot show, or nil when there is nothing to drop. It prints one warning for each message.
func dropStringArmExtras(doc *v3.Document, data []byte, file *overrides.File) ([]byte, error) {
	if file == nil || doc.Components == nil || doc.Components.Schemas == nil {
		return nil, nil
	}
	drops := map[string][]string{} // message component -> properties to drop
	listMessages := map[string]bool{}
	for _, container := range slices.Sorted(maps.Keys(file.Types)) {
		proxy := doc.Components.Schemas.GetOrZero(container)
		if proxy == nil {
			continue
		}
		for _, field := range slices.Sorted(maps.Keys(file.Types[container].Fields)) {
			line := file.Types[container].Fields[field]
			if !line.AsString && !line.TimeOfDay {
				continue
			}
			message := messageOfField(proxy, field)
			switch {
			case message == "" || drops[message] != nil:
			case line.TimeOfDay:
				drops[message] = extraTimeOfDayProperties(doc, file, message)
			default:
				drops[message] = extraStringArmProperties(doc, file, message)
			}
		}
	}
	// A typedArms.asList message is shown as one list. It keeps the arm without fields and the list arm.
	for _, message := range slices.Sorted(maps.Keys(file.Types)) {
		if line := file.Types[message].TypedArms; line != nil && line.AsList && drops[message] == nil {
			drops[message], listMessages[message] = extraListArmProperties(doc, file, message), true
		}
	}
	for _, message := range slices.Sorted(maps.Keys(drops)) {
		if len(drops[message]) == 0 {
			delete(drops, message)
			continue
		}
		shown := "as one string"
		if listMessages[message] {
			shown = "as one list"
		}
		fmt.Fprintf(os.Stderr, "tfgen: warning: %s: Terraform shows the message %s, so the schema skips %s\n", message, shown, strings.Join(drops[message], ", "))
	}
	if len(drops) == 0 {
		return nil, nil
	}
	var root yaml.Node
	if err := yaml.Unmarshal(data, &root); err != nil || len(root.Content) == 0 {
		return nil, fmt.Errorf("parse the contract: %w", err)
	}
	schemas := mapValue(mapValue(root.Content[0], "components"), "schemas")
	for message, names := range drops {
		dropSchemaProperties(mapValue(schemas, message), names)
	}
	return yaml.Marshal(&root)
}

// messageOfField returns the component of the field of the container schema, or "".
func messageOfField(container *base.SchemaProxy, field string) string {
	schema, err := container.BuildSchema()
	if err != nil || schema == nil || schema.Properties == nil {
		return ""
	}
	prop := schema.Properties.GetOrZero(field)
	if prop == nil {
		return ""
	}
	return propertyComponent(prop)
}

// extraStringArmProperties returns the properties of the message that the one string cannot show.
// The arms are the properties that the entries of the oneOf require, in the order of the entries: the
// API adds a new arm at the end. The shown arms are the first enum and the first plain string, or the
// arms without fields when the message has no such pair. A message that has neither returns nothing.
func extraStringArmProperties(doc *v3.Document, file *overrides.File, message string) []string {
	proxy := doc.Components.Schemas.GetOrZero(message)
	if proxy == nil {
		return nil
	}
	schema, err := proxy.BuildSchema()
	if err != nil || schema == nil || schema.Properties == nil {
		return nil
	}
	arms := oneOfArmOrder(schema)
	kinds := map[string]string{}
	for _, arm := range arms {
		if prop := schema.Properties.GetOrZero(arm); prop != nil {
			kinds[arm] = stringArmKind(prop)
		}
	}
	shown := map[string]bool{}
	enum, text := firstArm(arms, kinds, "enum"), firstArm(arms, kinds, "string")
	switch {
	case enum != "" && text != "":
		shown[enum], shown[text] = true, true
	default:
		for _, arm := range arms {
			if kinds[arm] == "empty" {
				shown[arm] = true
			}
		}
	}
	if len(shown) == 0 {
		return nil
	}
	var extra []string
	for name := range schema.Properties.KeysFromOldest() {
		// A property with a skip line of its own keeps it: the model already leaves it out.
		if !shown[name] && !file.Types[message].Fields[name].Skip {
			extra = append(extra, name)
		}
	}
	return extra
}

// extraTimeOfDayProperties returns the properties of a timeOfDay message besides hours and minutes,
// which the text "HH:MM" cannot show. A message without both returns nothing: the shape check reports it.
func extraTimeOfDayProperties(doc *v3.Document, file *overrides.File, message string) []string {
	proxy := doc.Components.Schemas.GetOrZero(message)
	if proxy == nil {
		return nil
	}
	schema, err := proxy.BuildSchema()
	if err != nil || schema == nil || schema.Properties == nil ||
		schema.Properties.GetOrZero("hours") == nil || schema.Properties.GetOrZero("minutes") == nil {
		return nil
	}
	var extra []string
	for name := range schema.Properties.KeysFromOldest() {
		if name != "hours" && name != "minutes" && !file.Types[message].Fields[name].Skip {
			extra = append(extra, name)
		}
	}
	return extra
}

// firstArm returns the first of the arms that has the kind, or "".
func firstArm(arms []string, kinds map[string]string, kind string) string {
	for _, arm := range arms {
		if kinds[arm] == kind {
			return arm
		}
	}
	return ""
}

// oneOfArmOrder returns the properties that one entry of the oneOf of the schema requires, in the order
// of the entries.
func oneOfArmOrder(schema *base.Schema) []string {
	var arms []string
	for _, entry := range schema.OneOf {
		s, err := entry.BuildSchema()
		if err != nil || s == nil || len(s.Required) != 1 || s.Not != nil {
			continue
		}
		arms = append(arms, s.Required[0])
	}
	return arms
}

// stringArmKind returns "enum", "string" (a plain string), "empty" (an object without fields), or ""
// for the property of an arm.
func stringArmKind(prop *base.SchemaProxy) string {
	s, err := prop.BuildSchema()
	if err != nil || s == nil {
		return ""
	}
	if len(s.Type) == 0 && len(s.Enum) == 0 && len(s.AllOf) == 1 {
		if s, err = s.AllOf[0].BuildSchema(); err != nil || s == nil {
			return ""
		}
	}
	switch {
	case len(s.Enum) != 0:
		return "enum"
	case slices.Contains(s.Type, "string") && s.Format == "":
		return "string"
	case (len(s.Type) == 0 || slices.Contains(s.Type, "object")) && (s.Properties == nil || s.Properties.Len() == 0) && len(s.OneOf) == 0 && len(s.AllOf) == 0 &&
		(s.AdditionalProperties == nil || s.AdditionalProperties.IsB() && !s.AdditionalProperties.B):
		return "empty"
	}
	return ""
}

// dropSchemaProperties removes the properties from the schema node, from its required list, and from
// the entries of its oneOf that require one of them, also inside the entry that allows no arm.
func dropSchemaProperties(schema *yaml.Node, names []string) {
	if schema == nil {
		return
	}
	if properties := mapValue(schema, "properties"); properties != nil {
		for _, name := range names {
			deleteMap(properties, name)
		}
	}
	if required := mapValue(schema, "required"); required != nil && required.Kind == yaml.SequenceNode {
		required.Content = slices.DeleteFunc(required.Content, func(n *yaml.Node) bool { return slices.Contains(names, n.Value) })
	}
	oneOf := mapValue(schema, "oneOf")
	if oneOf == nil || oneOf.Kind != yaml.SequenceNode {
		return
	}
	oneOf.Content = slices.DeleteFunc(oneOf.Content, func(entry *yaml.Node) bool { return requiresAny(entry, names) })
	for _, entry := range oneOf.Content {
		if anyOf := mapValue(mapValue(entry, "not"), "anyOf"); anyOf != nil && anyOf.Kind == yaml.SequenceNode {
			anyOf.Content = slices.DeleteFunc(anyOf.Content, func(n *yaml.Node) bool { return requiresAny(n, names) })
		}
	}
}

// requiresAny reports whether the schema node requires one of the names.
func requiresAny(node *yaml.Node, names []string) bool {
	required := mapValue(node, "required")
	if required == nil || required.Kind != yaml.SequenceNode {
		return false
	}
	return slices.ContainsFunc(required.Content, func(n *yaml.Node) bool { return slices.Contains(names, n.Value) })
}

// extraListArmProperties returns the properties of the typedArms.asList message that the one list
// cannot show: everything but the first arm without fields and the list arm. It returns nothing when
// the message has no such pair.
func extraListArmProperties(doc *v3.Document, file *overrides.File, message string) []string {
	listComponent, _ := listArmOthers(doc, file, message)
	proxy := doc.Components.Schemas.GetOrZero(message)
	if listComponent == "" || proxy == nil {
		return nil
	}
	schema, err := proxy.BuildSchema()
	if err != nil || schema == nil || schema.Properties == nil {
		return nil
	}
	list, empty := "", ""
	for _, arm := range oneOfArmOrder(schema) {
		prop := schema.Properties.GetOrZero(arm)
		switch {
		case prop == nil:
		case propertyComponent(prop) == listComponent:
			if list == "" {
				list = arm
			}
		case empty == "" && stringArmKind(prop) == "empty":
			empty = arm
		}
	}
	if list == "" || empty == "" {
		return nil
	}
	var extra []string
	for name := range schema.Properties.KeysFromOldest() {
		if name != list && name != empty && !file.Types[message].Fields[name].Skip {
			extra = append(extra, name)
		}
	}
	return extra
}
