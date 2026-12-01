package generator

import (
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
	"github.com/coralogix/terraform-provider-coralogix/tools/iac-codegen/internal/overrides"
)

func typeEnum(values ...string) *model.Type {
	return &model.Type{Kind: model.Enum, EnumZero: "KIND_UNSPECIFIED", Values: values}
}

func armsResource(arms ...string) *model.Resource {
	r := &model.Resource{Name: "Alert", Groups: []model.OneOfGroup{{Arms: arms}}}
	r.Fields = append(r.Fields, &model.ResourceField{Name: "type", Type: typeEnum("KIND_LOGS_THRESHOLD", "KIND_METRIC_THRESHOLD", "KIND_SERVICE_MONITORING")})
	for _, arm := range arms {
		r.Fields = append(r.Fields, &model.ResourceField{Name: arm, Type: &model.Type{Kind: model.Object}})
	}
	return r
}

func armsFile(by map[string]string) *overrides.File {
	return &overrides.File{Types: map[string]overrides.Type{"Alert": {Fields: map[string]overrides.Field{"type": {RequestValueBy: by}}}}}
}

// A new arm sends the enum value that its name gives, so a new arm needs no requestValueBy entry.
func TestNewArmSendsTheEnumValueOfItsName(t *testing.T) {
	file := armsFile(map[string]string{"logsThreshold": "KIND_LOGS_THRESHOLD", "metricThreshold": "KIND_METRIC_THRESHOLD"})
	if err := completeRequestValues(armsResource("logsThreshold", "metricThreshold", "serviceMonitoring"), file); err != nil {
		t.Fatal(err)
	}
	if got, want := file.Types["Alert"].Fields["type"].RequestValueBy["serviceMonitoring"], "KIND_SERVICE_MONITORING"; got != want {
		t.Fatalf("serviceMonitoring sends %q, want %q", got, want)
	}
}

// An arm that the line names keeps its value, also one that the name does not give.
func TestNamedArmKeepsItsValue(t *testing.T) {
	file := armsFile(map[string]string{"logsThreshold": "KIND_UNSPECIFIED", "metricThreshold": "KIND_METRIC_THRESHOLD"})
	if err := completeRequestValues(armsResource("logsThreshold", "metricThreshold"), file); err != nil {
		t.Fatal(err)
	}
	if got := file.Types["Alert"].Fields["type"].RequestValueBy["logsThreshold"]; got != "KIND_UNSPECIFIED" {
		t.Fatalf("logsThreshold sends %q", got)
	}
}

// The generator never sends a request without a type: when the enum has no value of the arm's
// name, it stops and says what to do.
func TestNewArmWithoutAnEnumValueIsAnError(t *testing.T) {
	file := armsFile(map[string]string{"logsThreshold": "KIND_LOGS_THRESHOLD", "metricThreshold": "KIND_METRIC_THRESHOLD"})
	err := completeRequestValues(armsResource("logsThreshold", "metricThreshold", "flow"), file)
	if err == nil {
		t.Fatal("a new arm with no value was accepted")
	}
	for _, want := range []string{"types.Alert.fields.type.requestValueBy", "new arm flow", "KIND_FLOW", "sent with no type", "add `flow: <VALUE>`"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not say %q", err, want)
		}
	}
	if _, ok := file.Types["Alert"].Fields["type"].RequestValueBy["flow"]; ok {
		t.Error("a value was made up for flow")
	}
}

// Two arms must not send the same type: a name that gives a value that another arm sends is an error.
func TestNewArmValueThatAnotherArmSendsIsAnError(t *testing.T) {
	file := armsFile(map[string]string{"logsThreshold": "KIND_SERVICE_MONITORING", "metricThreshold": "KIND_METRIC_THRESHOLD"})
	err := completeRequestValues(armsResource("logsThreshold", "metricThreshold", "serviceMonitoring"), file)
	if err == nil || !strings.Contains(err.Error(), "already sends") {
		t.Fatalf("err = %v", err)
	}
}

// A line that names fewer than two arms of a oneOf does not stand for the arms, and an arm that the
// type lists as unsupported needs no value.
func TestRequestValuesAreLeftAloneWhenTheLineDoesNotCoverTheArms(t *testing.T) {
	file := armsFile(map[string]string{"logsThreshold": "KIND_LOGS_THRESHOLD"})
	if err := completeRequestValues(armsResource("logsThreshold", "metricThreshold", "flow"), file); err != nil {
		t.Fatal(err)
	}
	if got := len(file.Types["Alert"].Fields["type"].RequestValueBy); got != 1 {
		t.Fatalf("the line has %d entries", got)
	}

	file = armsFile(map[string]string{"logsThreshold": "KIND_LOGS_THRESHOLD", "metricThreshold": "KIND_METRIC_THRESHOLD"})
	typ := file.Types["Alert"]
	typ.UnsupportedArms = []string{"flow"}
	file.Types["Alert"] = typ
	if err := completeRequestValues(armsResource("logsThreshold", "metricThreshold", "flow"), file); err != nil {
		t.Fatal(err)
	}
}

// A field that is no enum has no value to derive.
func TestNewArmOfAStringTypeFieldIsAnError(t *testing.T) {
	r := armsResource("logsThreshold", "metricThreshold", "flow")
	r.Fields[0].Type = &model.Type{Kind: model.String}
	file := armsFile(map[string]string{"logsThreshold": "a", "metricThreshold": "b"})
	if err := completeRequestValues(r, file); err == nil || !strings.Contains(err.Error(), "is not an enum") {
		t.Fatalf("err = %v", err)
	}
}

func TestValuePrefix(t *testing.T) {
	for name, tc := range map[string]struct {
		values []string
		want   string
	}{
		"shared":            {[]string{"KIND_UNSPECIFIED", "KIND_A_B", "KIND_C"}, "KIND_"},
		"zero is an arm":    {[]string{"ALERT_DEF_TYPE_LOGS_IMMEDIATE_OR_UNSPECIFIED", "ALERT_DEF_TYPE_FLOW"}, "ALERT_DEF_TYPE_"},
		"cut at underscore": {[]string{"KIND_AB", "KIND_AC"}, "KIND_"},
		"no prefix":         {[]string{"A_B", "C_D"}, ""},
		"one value":         {[]string{"KIND_A"}, ""},
	} {
		if got := valuePrefix(tc.values); got != tc.want {
			t.Errorf("%s: valuePrefix(%v) = %q, want %q", name, tc.values, got, tc.want)
		}
	}
}
