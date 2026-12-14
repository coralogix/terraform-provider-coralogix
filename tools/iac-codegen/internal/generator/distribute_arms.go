package generator

import (
	"fmt"
	"maps"
	"slices"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
	"github.com/coralogix/terraform-provider-coralogix/tools/iac-codegen/internal/overrides"
)

// distributeToArms applies the distributeTo.arms lines of the file: a top-level scalar that
// Terraform shows inside each arm of the oneOf of the resource, such as the url of a webhook.
// Each arm gets the extraAttributes that the line names, as if the file had them under the arm
// type, and attachExtraAttributes does the rest. An arm that has an extraAttributes entry named
// like the first attribute of the line keeps its own lines. The generator writes no code that moves
// the value: the hooks of the resource do. The field itself is a skipped field, so the generator
// has dropped it from the resource, and the skip handling reports a field that does not exist.
func distributeToArms(r *model.Resource, file *overrides.File) error {
	if file == nil {
		return nil
	}
	lines := file.DistributedArms()
	for _, name := range slices.Sorted(maps.Keys(lines)) {
		if err := distributeArms(r, file, lines[name]); err != nil {
			return fmt.Errorf("types.%s.fields.%s: %w", r.Name, name, err)
		}
	}
	return nil
}

func distributeArms(r *model.Resource, file *overrides.File, line *overrides.DistributeArms) error {
	arms := armSchemas(r)
	if len(arms) == 0 {
		return fmt.Errorf("distributeTo.arms needs a resource with a oneOf of objects, and %s has none", r.Name)
	}
	for _, schema := range line.Except {
		if !slices.Contains(arms, schema) {
			return fmt.Errorf("distributeTo.arms.except names %s, which is no arm type of the oneOf of %s (%v)", schema, r.Name, arms)
		}
	}
	for _, schema := range arms {
		if slices.Contains(line.Except, schema) {
			continue
		}
		addArmExtras(file, schema, line)
	}
	return nil
}

// armSchemas returns the component types of the arms of the oneOf groups of the resource, sorted.
// An arm that is no object of a component has no attributes to add to.
func armSchemas(r *model.Resource) []string {
	var out []string
	for _, g := range r.Groups {
		for _, arm := range g.Arms {
			i := slices.IndexFunc(r.Fields, func(f *model.ResourceField) bool { return f.Name == arm })
			if i < 0 || r.Fields[i].Type.Kind != model.Object || r.Fields[i].Type.Schema == "" {
				continue
			}
			out = append(out, r.Fields[i].Type.Schema)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// addArmExtras gives the arm type the extraAttributes of the line, unless it has its own lines for
// them.
func addArmExtras(file *overrides.File, schema string, line *overrides.DistributeArms) {
	t := file.Types[schema]
	if _, own := t.ExtraAttributes[line.Attributes[0]]; own {
		return
	}
	extras := maps.Clone(t.ExtraAttributes)
	if extras == nil {
		extras = map[string]overrides.ExtraAttribute{}
	}
	for _, attr := range line.Attributes {
		extras[attr] = file.Types[line.Like].ExtraAttributes[attr]
	}
	t.ExtraAttributes = extras
	file.Types[schema] = t
}
