package generator

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/coralogix/terraform-provider-coralogix/tools/iac-codegen/internal/acceptance"
	"github.com/coralogix/terraform-provider-coralogix/tools/iac-codegen/internal/overrides"
	"go.yaml.in/yaml/v4"
)

// Patterns that readPatterns leaves out: the one that the API generator adds to every string, and
// the digit strings of a 64-bit number, which the model reads as a number.
var skippedPatterns = []string{`^[\s\S]*$`, `^[0-9]+$`, `^-?[0-9]+$`}

// readPatterns returns the `pattern` of the plain string properties of the component schemas, keyed
// "<component>.<property>" like readExamples. The model of a released resource has no pattern, because
// a released attribute does not validate the limits of the contract, so markNewPatterns reads them
// here. A string with a format, a pattern in skippedPatterns, and a pattern that Go cannot compile are
// left out.
func readPatterns(spec []byte) map[string]string {
	var root yaml.Node
	if err := yaml.Unmarshal(spec, &root); err != nil || len(root.Content) == 0 {
		return nil
	}
	out := map[string]string{}
	schemas := mappingValue(mappingValue(root.Content[0], "components"), "schemas")
	for i := 0; schemas != nil && i+1 < len(schemas.Content); i += 2 {
		props := mappingValue(schemas.Content[i+1], "properties")
		for j := 0; props != nil && j+1 < len(props.Content); j += 2 {
			if pattern, ok := stringPattern(props.Content[j+1]); ok {
				out[schemas.Content[i].Value+"."+props.Content[j].Value] = pattern
			}
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// stringPattern returns the pattern of a plain string schema node.
func stringPattern(prop *yaml.Node) (string, bool) {
	kind, pattern := mappingValue(prop, "type"), mappingValue(prop, "pattern")
	if kind == nil || kind.Value != "string" || pattern == nil || mappingValue(prop, "format") != nil {
		return "", false
	}
	if slices.Contains(skippedPatterns, pattern.Value) {
		return "", false
	}
	if _, err := regexp.Compile(pattern.Value); err != nil {
		return "", false
	}
	return pattern.Value, true
}

// markNewPatterns gives each string attribute of a released resource that the upgrade attributes file
// (prior) does not list the pattern of its contract field as a validator. A released attribute keeps no
// validator of the contract, because a new one could reject a configuration that worked. An attribute
// that is new since the release has no such configuration, so it validates its pattern as an attribute
// of a new resource does. An attribute with a regular-expression validator of its own keeps only that
// one, and a validatePattern: false line keeps an attribute without it. prior is nil for a resource
// without an upgrade test, and for a render that does not read that test (check): it then has no new
// attributes. A validatePattern line on an attribute that would get no pattern is an error, because
// it does nothing.
func markNewPatterns(attrs []*tfAttr, patterns map[string]string, prior *acceptance.UpgradeAttributes, file *overrides.File) error {
	if prior == nil {
		return nil
	}
	schema := map[string]*tfAttr{}
	schemaAttrs(schema, "", attrs)
	for _, path := range slices.Sorted(maps.Keys(schema)) {
		a := schema[path]
		line := file.Types[a.Component].Fields[a.Property]
		pattern, ok := newPattern(path, a, patterns, prior, file)
		if line.ValidatePattern != nil {
			if !ok {
				return fmt.Errorf("types.%s.fields.%s: validatePattern: false does nothing: %s gets no pattern validator", a.Component, a.Property, path)
			}
			continue
		}
		if ok {
			a.Validators = append(a.Validators, patternValidator(pattern))
		}
	}
	return nil
}

// newPattern returns the contract pattern that a new attribute validates, and false for a released
// attribute, an attribute that is not a plain string, a field without a pattern, and an attribute
// with a regular-expression validator of its own.
func newPattern(path string, a *tfAttr, patterns map[string]string, prior *acceptance.UpgradeAttributes, file *overrides.File) (string, bool) {
	if a.Extra || a.Kind != "String" || a.CustomType != "" || a.EnumSchema != "" {
		return "", false
	}
	if _, released := prior.Attributes[path]; released {
		return "", false
	}
	pattern, ok := patterns[contractField(a, file)]
	if !ok || slices.ContainsFunc(a.Validators, func(v string) bool { return strings.HasPrefix(v, "stringvalidator.RegexMatches(") }) {
		return "", false
	}
	return pattern, true
}
