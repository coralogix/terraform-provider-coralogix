package generator

import "github.com/coralogix/terraform-provider-coralogix/tools/iac-codegen/internal/overrides"

// markReadNew applies readNewValues of the behavior-overrides file. Without the key, the
// conversion is the one of a resource that fails the read of a value newer than the provider.
func markReadNew(conv *convData, attrs []*tfAttr, file *overrides.File) {
	if file == nil || !file.ReadNewValues {
		return
	}
	conv.ReadNew = true
	for _, m := range conv.EnumMaps {
		m.ReadNew = true
	}
	for _, obj := range conv.Objects {
		obj.ReadNew = true
	}
	markSendNewEnums(conv, attrs)
}

// markSendNewEnums lets expand send back an enum value that the provider does not know, for each
// field of a mapped enum whose Terraform attribute is computed and has no static default. Only
// such an attribute plans a value that the configuration did not write: the state value, which
// the API returned. An attribute with a default plans the default instead. A field is marked only
// when every attribute of its API field is such an attribute, so an attribute that plans the
// configuration keeps the error for a value that the map lacks.
func markSendNewEnums(conv *convData, attrs []*tfAttr) {
	computed := map[string]bool{}
	collectComputedEnums(attrs, computed)
	seen := map[*convObject]bool{}
	for _, obj := range conv.Objects {
		markSendNewEnumFields(obj, computed, seen)
	}
}

// collectComputedEnums records, for each API field of an enum attribute, whether every attribute
// of that API field is computed without a static default.
func collectComputedEnums(attrs []*tfAttr, computed map[string]bool) {
	for _, a := range attrs {
		if a.EnumSchema != "" && a.Component != "" {
			key := a.Component + "." + a.Property
			all, ok := computed[key]
			computed[key] = a.Computed && a.Default == "" && a.StructDefault == nil && (!ok || all)
		}
		collectComputedEnums(a.Attributes, computed)
		if a.Typed != nil {
			collectComputedEnums(a.Typed.Attrs, computed)
		}
	}
}

func markSendNewEnumFields(obj *convObject, computed map[string]bool, seen map[*convObject]bool) {
	if obj == nil || seen[obj] {
		return
	}
	seen[obj] = true
	for _, cf := range obj.Fields {
		markSendNewEnumField(cf, computed, seen)
	}
}

func markSendNewEnumField(cf *convField, computed map[string]bool, seen map[*convObject]bool) {
	if cf.EnumMap != nil && cf.EnumMap.NewAPIValue != "" && computed[cf.component+"."+cf.property] {
		cf.SendNewEnum = true
		cf.EnumMap.SendsNew = true
	}
	for _, inner := range cf.Fold {
		markSendNewEnumField(inner, computed, seen)
	}
	markSendNewEnumFields(cf.Object, computed, seen)
}
