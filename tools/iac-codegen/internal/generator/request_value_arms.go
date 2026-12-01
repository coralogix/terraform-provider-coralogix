package generator

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/coralogix/coralogix-management-sdk/iac/issue"
	"github.com/coralogix/coralogix-management-sdk/iac/model"
	"github.com/coralogix/terraform-provider-coralogix/tools/iac-codegen/internal/overrides"
)

// completeArms lets a new arm of a oneOf join the group that holds the other arms, and gives it the
// API value that its requestValueBy line cannot name. It reports an arm that has no such value.
func completeArms(resource *model.Resource, file *overrides.File) issue.Report {
	extendGroupArms(resource, file)
	if err := completeRequestValues(resource, file); err != nil {
		return issue.Report{{Code: "OVERRIDE_INVALID", Location: overrides.FileName, Message: err.Error(),
			Remediation: "Name each enum value after its arm, or add the missing arm to the requestValueBy line."}}
	}
	return nil
}

// completeRequestValues gives a new arm of a oneOf the API value that its requestValueBy line cannot
// name. The line maps each arm to a value of a type enum (logsThreshold: ALERT_DEF_TYPE_LOGS_THRESHOLD),
// and Create and Update send the value of the arm that is set. A request of an arm with no value would
// leave the type out, and the server would read the zero value of the enum. So a line that covers two
// or more arms of a oneOf must cover every arm. The value of a new arm is the arm name in upper
// snake case after the prefix that the enum values share: serviceMonitoring is
// ALERT_DEF_TYPE_SERVICE_MONITORING. The enum must have exactly that value. When it does not, the
// generator stops and says so, never sends a request without a type.
func completeRequestValues(resource *model.Resource, file *overrides.File) error {
	if file == nil {
		return nil
	}
	top := armObject{schema: resource.Name, groups: resource.Groups, types: map[string]*model.Type{}}
	for _, f := range resource.Fields {
		top.types[f.Name] = f.Type
	}
	var errs []error
	complete := func(o armObject) {
		for _, name := range slices.Sorted(maps.Keys(file.Types[o.schema].Fields)) {
			if err := completeFieldValues(o, name, file); err != nil {
				errs = append(errs, err)
			}
		}
	}
	complete(top)
	walkObjects(resource, func(t *model.Type) {
		o := armObject{schema: t.Schema, groups: t.Groups, types: map[string]*model.Type{}}
		for _, f := range t.Fields {
			o.types[f.Name] = f.Type
		}
		complete(o)
	})
	return errors.Join(errs...)
}

// armObject is the resource or a nested object: its component, its oneOf groups, and the type of
// each field.
type armObject struct {
	schema string
	groups []model.OneOfGroup
	types  map[string]*model.Type
}

// completeFieldValues completes the requestValueBy line of the field name of the object o.
func completeFieldValues(o armObject, name string, file *overrides.File) error {
	line := file.Types[o.schema]
	by := line.Fields[name].RequestValueBy
	if len(by) == 0 {
		return nil
	}
	for _, g := range o.groups {
		if !coversTwo(by, g.Arms) {
			continue
		}
		for _, arm := range g.Arms {
			if _, ok := by[arm]; ok || slices.Contains(line.UnsupportedArms, arm) {
				continue
			}
			value, err := armRequestValue(o, name, arm, by)
			if err != nil {
				return err
			}
			by[arm] = value
		}
	}
	return nil
}

// coversTwo reports whether the line names two or more of the arms.
func coversTwo(by map[string]string, arms []string) bool {
	n := 0
	for _, arm := range arms {
		if _, ok := by[arm]; ok {
			n++
		}
	}
	return n >= 2
}

// armRequestValue returns the value that a request of the new arm sends in the field name.
func armRequestValue(o armObject, name, arm string, by map[string]string) (string, error) {
	f := o.types[name]
	at := fmt.Sprintf("types.%s.fields.%s.requestValueBy", o.schema, name)
	fix := fmt.Sprintf("Name the value in the enum of the API after the arm, or add `%s: <VALUE>` to %s in %s", arm, at, overrides.FileName)
	if f == nil || f.Kind != model.Enum {
		return "", fmt.Errorf("%s has no value for the new arm %s, and %s is not an enum, so no value can be derived. Without a value, a request of this arm is sent with no %s. %s", at, arm, name, name, fix)
	}
	if a := o.types[arm]; a == nil || a.Kind != model.Object {
		return "", fmt.Errorf("%s has no value for the new arm %s, and the arm is not an object, which requestValueBy needs. %s", at, arm, fix)
	}
	values := append([]string{f.EnumZero}, f.Values...)
	prefix := valuePrefix(values)
	want := prefix + upperSnake(arm)
	if prefix == "" || !slices.Contains(values, want) {
		return "", fmt.Errorf("%s has no value for the new arm %s, and the enum has no value %s that matches the arm. Without a value, a request of this arm is sent with no %s, and the server reads %s. %s", at, arm, want, name, f.EnumZero, fix)
	}
	for named, value := range by {
		if value == want {
			return "", fmt.Errorf("%s: the arm %s would send %s, which the arm %s already sends. %s", at, arm, want, named, fix)
		}
	}
	return want, nil
}

// valuePrefix returns the prefix, up to its last underscore, that every value shares. It is "" when
// the values have no prefix, or when there are fewer than two of them.
func valuePrefix(values []string) string {
	values = slices.DeleteFunc(slices.Clone(values), func(v string) bool { return v == "" })
	if len(values) < 2 {
		return ""
	}
	prefix := values[0]
	for _, v := range values[1:] {
		for !strings.HasPrefix(v, prefix) {
			prefix = prefix[:len(prefix)-1]
		}
	}
	i := strings.LastIndex(prefix, "_")
	if i < 0 {
		return ""
	}
	return prefix[:i+1]
}

// upperSnake writes an API name as an enum value: serviceMonitoring is SERVICE_MONITORING.
func upperSnake(name string) string { return strings.ToUpper(TerraformName(name)) }
