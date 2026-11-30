package generator

import (
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"

	"github.com/coralogix/coralogix-management-sdk/iac/issue"
	iacoverrides "github.com/coralogix/coralogix-management-sdk/iac/overrides"
	"github.com/coralogix/terraform-provider-coralogix/tools/iac-codegen/internal/overrides"
	"github.com/pb33f/libopenapi/datamodel/high/base"
	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
)

// A splitArms field shows the items of a list as one collection per arm. A collection holds a string
// or an enum. A carrySiblings field shows a oneOf as one object attribute per arm. Each arm is an object.
// So both shapes cannot show two things that the API may add to the oneOf message: a field next to the
// arms, and an arm of another kind. skipSplitItemGaps skips both, so a change of the API does not stop
// generation. A field or arm that has a line in the file keeps its line, so a released arm that the
// shape cannot hold is still an error.

// splitItemGaps holds the parts of a oneOf component, shown as its arms, that the arms cannot show.
type splitItemGaps struct {
	component string
	fields    []string // properties that are no arm of the oneOf
	arms      []string // arms of another kind than the shape holds
}

// skipSplitItemGaps adds a skip line for each part of such a oneOf that its arms cannot show, and
// warns about it. A second run changes nothing.
func skipSplitItemGaps(doc *v3.Document, file *overrides.File) {
	for _, gap := range splitGaps(doc, file) {
		var skipped []string
		for _, name := range slices.Concat(gap.fields, gap.arms) {
			if _, ok := file.Types[gap.component].Fields[name]; ok {
				continue
			}
			t := file.Types[gap.component]
			if t.Fields == nil {
				t.Fields = map[string]overrides.Field{}
			}
			t.Fields[name] = overrides.Field{Field: iacoverrides.Field{Skip: true}}
			file.Types[gap.component] = t
			skipped = append(skipped, name)
		}
		if len(skipped) != 0 {
			fmt.Fprintf(os.Stderr, "tfgen: warning: %s: the attributes of its arms cannot show %s. The resource skips them.\n", gap.component, strings.Join(skipped, ", "))
		}
	}
}

// waiveSkippedSplitArms drops the report of a skipped arm that skipSplitItemGaps skipped. Skipping the
// arm of a oneOf is an error in general, because the group would mean something else. Here the
// split shape has no attribute for the arm, so the group of the Terraform schema is complete.
func waiveSkippedSplitArms(report issue.Report, doc *v3.Document, file *overrides.File) issue.Report {
	if file == nil {
		return report
	}
	var waived []string
	for _, gap := range splitGaps(doc, file) {
		for _, arm := range gap.arms {
			waived = append(waived, "components.schemas."+gap.component+"."+arm)
		}
	}
	if len(waived) == 0 {
		return report
	}
	return slices.DeleteFunc(slices.Clone(report), func(i issue.Issue) bool {
		return i.Code == "ONEOF_ARM_SKIPPED" && slices.Contains(waived, i.Location)
	})
}

// splitGaps returns the gaps of the oneOf component of each splitArms and carrySiblings field of the
// file. It reads the contract only, so it gives the same answer after the skip lines are added.
func splitGaps(doc *v3.Document, file *overrides.File) []splitItemGaps {
	if file == nil || doc == nil || doc.Components == nil || doc.Components.Schemas == nil {
		return nil
	}
	var out []splitItemGaps
	seen := map[string]bool{}
	for _, name := range slices.Sorted(maps.Keys(file.Types)) {
		for _, field := range slices.Sorted(maps.Keys(file.Types[name].Fields)) {
			line := file.Types[name].Fields[field]
			var item string
			armOK := stringArm
			switch {
			case line.SplitArms:
				item = splitItemComponent(doc, name, field)
			case line.CarrySiblings != nil:
				item, armOK = propertyComponentOf(doc, name, field), objectArm
			}
			if item == "" || seen[item] {
				continue
			}
			seen[item] = true
			if gap, ok := splitItemGap(doc, file, item, armOK); ok {
				out = append(out, gap)
			}
		}
	}
	return out
}

// splitItemComponent returns the component of the items of the list property of a component.
func splitItemComponent(doc *v3.Document, component, property string) string {
	list := propertyOfComponent(doc, component, property)
	if list == nil {
		return ""
	}
	schema, err := list.BuildSchema()
	if err != nil || schema == nil || schema.Items == nil || !schema.Items.IsA() || schema.Items.A == nil {
		return ""
	}
	return propertyComponent(schema.Items.A)
}

// propertyComponentOf returns the component that a property of a component refers to.
func propertyComponentOf(doc *v3.Document, component, property string) string {
	if prop := propertyOfComponent(doc, component, property); prop != nil {
		return propertyComponent(prop)
	}
	return ""
}

// propertyOfComponent returns the schema of a property of a component.
func propertyOfComponent(doc *v3.Document, component, property string) *base.SchemaProxy {
	proxy := doc.Components.Schemas.GetOrZero(component)
	if proxy == nil {
		return nil
	}
	schema, err := proxy.BuildSchema()
	if err != nil || schema == nil || schema.Properties == nil {
		return nil
	}
	return schema.Properties.GetOrZero(property)
}

// splitItemGap reads the oneOf component: its first oneOf names the arms. A property that is no arm
// is a gap, and so is an arm that armOK refuses.
func splitItemGap(doc *v3.Document, file *overrides.File, component string, armOK func(*overrides.File, *base.SchemaProxy) bool) (splitItemGaps, bool) {
	proxy := doc.Components.Schemas.GetOrZero(component)
	if proxy == nil {
		return splitItemGaps{}, false
	}
	schema, err := proxy.BuildSchema()
	if err != nil || schema == nil || schema.Properties == nil {
		return splitItemGaps{}, false
	}
	arms := firstOneOfArms(schema)
	if len(arms) == 0 {
		return splitItemGaps{}, false
	}
	gap := splitItemGaps{component: component}
	for name, prop := range schema.Properties.FromOldest() {
		switch {
		case !slices.Contains(arms, name):
			gap.fields = append(gap.fields, name)
		case !armOK(file, prop):
			gap.arms = append(gap.arms, name)
		}
	}
	return gap, len(gap.fields) != 0 || len(gap.arms) != 0
}

// firstOneOfArms returns the arms of the first oneOf of the schema, in the schema or in its allOf.
func firstOneOfArms(schema *base.Schema) []string {
	schemas := []*base.Schema{schema}
	for _, proxy := range schema.AllOf {
		if s, err := proxy.BuildSchema(); err == nil && s != nil {
			schemas = append(schemas, s)
		}
	}
	for _, s := range schemas {
		if len(s.OneOf) == 0 {
			continue
		}
		var arms []string
		for _, entry := range s.OneOf {
			e, err := entry.BuildSchema()
			if err == nil && e != nil && e.Not == nil && len(e.Required) == 1 {
				arms = append(arms, e.Required[0])
			}
		}
		return arms
	}
	return nil
}

// stringArm reports whether the arm property holds a string or an enum, or an object that the file
// unwraps.
func stringArm(file *overrides.File, prop *base.SchemaProxy) bool {
	if component := propertyComponent(prop); component != "" && slices.Contains(file.Unwrap, component) {
		return true
	}
	schema, err := prop.BuildSchema()
	if err != nil || schema == nil {
		return false
	}
	if len(schema.AllOf) == 1 && len(schema.Type) == 0 {
		return stringArm(file, schema.AllOf[0])
	}
	return slices.Contains(schema.Type, "string")
}

// objectArm reports whether the arm property holds an object component.
func objectArm(_ *overrides.File, prop *base.SchemaProxy) bool {
	if propertyComponent(prop) == "" {
		return false
	}
	schema, err := prop.BuildSchema()
	if err != nil || schema == nil {
		return false
	}
	if len(schema.AllOf) == 1 && len(schema.Type) == 0 {
		return objectArm(nil, schema.AllOf[0])
	}
	return slices.Contains(schema.Type, "object") && (schema.AdditionalProperties == nil || (!schema.AdditionalProperties.IsA() && !schema.AdditionalProperties.B))
}
