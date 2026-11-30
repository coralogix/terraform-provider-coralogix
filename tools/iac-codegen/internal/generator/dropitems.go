package generator

import (
	"fmt"
	"strconv"

	"github.com/coralogix/coralogix-management-sdk/iac/sdkcheck"
	"github.com/coralogix/terraform-provider-coralogix/tools/iac-codegen/internal/overrides"
	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
)

// dropWhen is one dropItemWhen condition of the flatten of a list or set of objects: the item is
// left out when its SDK field, a pointer, holds the literal.
type dropWhen struct {
	SDK     string // Go field of the item
	Literal string // Go literal: true, false, or a quoted string
}

// Expr is the Go condition that holds when the item with the name has the dropped value.
func (d dropWhen) Expr(item string) string {
	field := item + "." + d.SDK
	switch d.Literal {
	case "true":
		return field + " != nil && *" + field
	case "false":
		return field + " != nil && !*" + field
	}
	return field + " != nil && *" + field + " == " + d.Literal
}

// dropPath is the ref path of the SDK field of a dropItemWhen line.
func dropPath(component, field string) string { return "drop." + component + "." + field }

// dropSDKNames adds an SDK ref for each field of a dropItemWhen line, so the SDK check finds out
// whether the SDK has it and whether it is a pointer. The model has no such field, because the
// resource skips it. The contract says its type, which must be the type of the value of the line.
func dropSDKNames(doc *v3.Document, refs []sdkcheck.Ref, file *overrides.File) ([]sdkcheck.Ref, error) {
	lines := file.DropLines()
	if len(lines) == 0 {
		return refs, nil
	}
	ix, err := indexRefs(refs)
	if err != nil {
		return nil, err
	}
	out := append([]sdkcheck.Ref(nil), refs...)
	for _, line := range lines {
		where := "types." + line.Component + ".fields." + line.Field
		owner, err := ix.schemaRef(line.Component)
		if err != nil {
			return nil, fmt.Errorf("%s: the resource has no object of component %s: %w", where, line.Component, err)
		}
		kind, err := plainFieldKind(doc, where, "dropItemWhen", line.Component, line.Field)
		if err != nil {
			return nil, err
		}
		if want := dropKind(line.Value); want != kind {
			return nil, fmt.Errorf("%s: dropItemWhen is a %s, and the field is a %s", where, want, kind)
		}
		out = append(out, sdkcheck.Ref{Path: dropPath(line.Component, line.Field), Kind: sdkcheck.KindField, Pkg: owner.Pkg, Owner: owner.Name,
			Name: goFieldName(line.Field), Want: "*" + lower(kind), WantValue: lower(kind), Rule: sdkcheck.RuleProperty})
	}
	return out, nil
}

func lower(kind string) string {
	if kind == "Bool" {
		return "bool"
	}
	return "string"
}

// dropKind is the contract kind (Bool or String) of the value of a dropItemWhen line.
func dropKind(value any) string {
	if _, ok := value.(bool); ok {
		return "Bool"
	}
	return "String"
}

// dropLiteral is the Go literal of the value of a dropItemWhen line.
func dropLiteral(value any) string {
	if b, ok := value.(bool); ok {
		return strconv.FormatBool(b)
	}
	return strconv.Quote(value.(string))
}

// dropWhen returns the conditions of the dropItemWhen lines of the item component of a list or
// set, and records that the lines are used.
func (b *convBuilder) dropWhen(component string) []dropWhen {
	var out []dropWhen
	for _, line := range b.file.DropLines() {
		if line.Component != component {
			continue
		}
		if b.dropsUsed == nil {
			b.dropsUsed = map[string]bool{}
		}
		b.dropsUsed[dropPath(line.Component, line.Field)] = true
		out = append(out, dropWhen{SDK: goFieldName(line.Field), Literal: dropLiteral(line.Value)})
	}
	return out
}

// checkDropsUsed reports a dropItemWhen line that no list or set of objects of the resource uses.
func (b *convBuilder) checkDropsUsed() error {
	for _, line := range b.file.DropLines() {
		if !b.dropsUsed[dropPath(line.Component, line.Field)] {
			return fmt.Errorf("types.%s.fields.%s: dropItemWhen drops the item of a list or set of %s objects, and the resource has none: %w",
				line.Component, line.Field, line.Component, errStaleOverrideKey)
		}
	}
	return nil
}
