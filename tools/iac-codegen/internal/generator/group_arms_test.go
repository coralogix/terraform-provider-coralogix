package generator

import (
	"slices"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
	"github.com/coralogix/terraform-provider-coralogix/tools/iac-codegen/internal/overrides"
)

func groupArmsFile(types map[string]overrides.Type) *overrides.File {
	return &overrides.File{Types: types}
}

// A new arm of a oneOf joins the group that holds the other arms, so a new arm needs no line.
func TestNewOneOfArmJoinsTheGroupThatHoldsTheOtherArms(t *testing.T) {
	typ := &model.Type{Kind: model.Object, Schema: "Dynamic", Groups: []model.OneOfGroup{{Arms: []string{"daily", "weekly", "monthly", "yearly"}}}}
	file := groupArmsFile(map[string]overrides.Type{"Dynamic": {Groups: map[string]overrides.Group{"frequency": {Fields: []string{"daily", "weekly", "monthly"}}}}})
	extendTypeGroups(typ, file)
	if got, want := file.Types["Dynamic"].Groups["frequency"].Fields, []string{"daily", "weekly", "monthly", "yearly"}; !slices.Equal(got, want) {
		t.Fatalf("frequency = %v, want %v", got, want)
	}
}

// A group that holds one arm stands for that arm. An arm that a line names, or that another group
// holds, stays where the lines put it.
func TestNewOneOfArmStaysOutOfAGroupThatTheLinesDoNotMean(t *testing.T) {
	typ := &model.Type{Kind: model.Object, Schema: "Window", Groups: []model.OneOfGroup{{Arms: []string{"absolute", "relative", "other"}}}}
	file := groupArmsFile(map[string]overrides.Type{"Window": {Groups: map[string]overrides.Group{"relative": {Fields: []string{"relative"}, Optional: true}}}})
	extendTypeGroups(typ, file)
	if got := file.Types["Window"].Groups["relative"].Fields; !slices.Equal(got, []string{"relative"}) {
		t.Fatalf("a group of one arm took another arm: %v", got)
	}

	typ = &model.Type{Kind: model.Object, Schema: "Dynamic", Groups: []model.OneOfGroup{{Arms: []string{"a", "b", "c", "d", "e"}}}}
	file = groupArmsFile(map[string]overrides.Type{"Dynamic": {
		Fields: map[string]overrides.Field{"c": {}},
		Groups: map[string]overrides.Group{"both": {Fields: []string{"a", "b"}}, "alone": {Fields: []string{"d"}}},
	}})
	extendTypeGroups(typ, file)
	if got, want := file.Types["Dynamic"].Groups["both"].Fields, []string{"a", "b", "e"}; !slices.Equal(got, want) {
		t.Fatalf("both = %v, want %v: c has a line and d has a group", got, want)
	}
}

// A new arm of a top-level oneOf joins the group of the resource that holds the other arms, so the
// generator does not stop with "must all be in one group".
func TestNewTopLevelArmJoinsTheGroupThatHoldsTheOtherArms(t *testing.T) {
	resource := &model.Resource{Name: "Alert", Groups: []model.OneOfGroup{{Arms: []string{"logs", "metric", "tracing", "serviceMonitoring"}}}}
	file := &overrides.File{Groups: map[string]overrides.Group{"type_definition": {Fields: []string{"logs", "metric", "tracing"}, RequireOne: true}}}
	extendGroupArms(resource, file)
	if got, want := file.Groups["type_definition"].Fields, []string{"logs", "metric", "tracing", "serviceMonitoring"}; !slices.Equal(got, want) {
		t.Fatalf("type_definition = %v, want %v", got, want)
	}
}

// A group of one arm stands for that arm. An arm that a field line of the resource names, or that
// another group holds, stays where the lines put it.
func TestNewTopLevelArmStaysOutOfAGroupThatTheLinesDoNotMean(t *testing.T) {
	resource := &model.Resource{Name: "Alert", Groups: []model.OneOfGroup{{Arms: []string{"a", "b", "c", "d", "e"}}}}
	file := &overrides.File{
		Types:  map[string]overrides.Type{"Alert": {Fields: map[string]overrides.Field{"c": {}}}},
		Groups: map[string]overrides.Group{"both": {Fields: []string{"a", "b"}}, "alone": {Fields: []string{"d"}}},
	}
	extendGroupArms(resource, file)
	if got, want := file.Groups["both"].Fields, []string{"a", "b", "e"}; !slices.Equal(got, want) {
		t.Fatalf("both = %v, want %v: c has a line and d has a group", got, want)
	}
	if got := file.Groups["alone"].Fields; !slices.Equal(got, []string{"d"}) {
		t.Fatalf("a group of one arm took another arm: %v", got)
	}
}

// A resource that has no groups line, or a oneOf that no group holds two arms of, is unchanged.
func TestNoTopLevelGroupMeansNoChange(t *testing.T) {
	resource := &model.Resource{Name: "Alert", Groups: []model.OneOfGroup{{Arms: []string{"a", "b", "c"}}}}
	file := &overrides.File{Groups: map[string]overrides.Group{"one": {Fields: []string{"a"}}}}
	extendGroupArms(resource, file)
	if got := file.Groups["one"].Fields; !slices.Equal(got, []string{"a"}) {
		t.Fatalf("one = %v", got)
	}
	extendGroupArms(resource, &overrides.File{})
}

// An arm that the resource lists in unsupportedArms is removed from the resource later, so it must
// not join a group: the group would name a field that Terraform does not show.
func TestNewTopLevelArmThatIsUnsupportedStaysOutOfTheGroup(t *testing.T) {
	resource := &model.Resource{Name: "Alert", Groups: []model.OneOfGroup{{Arms: []string{"a", "b", "c", "d"}}}}
	file := &overrides.File{
		Types:  map[string]overrides.Type{"Alert": {UnsupportedArms: []string{"c"}}},
		Groups: map[string]overrides.Group{"kind": {Fields: []string{"a", "b"}}},
	}
	extendGroupArms(resource, file)
	if got, want := file.Groups["kind"].Fields, []string{"a", "b", "d"}; !slices.Equal(got, want) {
		t.Fatalf("kind = %v, want %v: c is unsupported", got, want)
	}
}
