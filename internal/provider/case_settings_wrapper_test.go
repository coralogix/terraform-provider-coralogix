package provider

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"gopkg.in/yaml.v3"

	"github.com/coralogix/coralogix-management-sdk/go/openapi/gen/case_settings_service"

	"github.com/coralogix/terraform-provider-coralogix/internal/provider/generated"
	"github.com/coralogix/terraform-provider-coralogix/internal/provider/generated/casesettings"
)

func caseSettingsState(t *testing.T) tfsdk.State {
	t.Helper()
	var resp resource.SchemaResponse
	casesettings.NewResource().Schema(context.Background(), resource.SchemaRequest{}, &resp)
	return tfsdk.State{Schema: resp.Schema, Raw: tftypes.NewValue(resp.Schema.Type().TerraformType(context.Background()), nil)}
}

func stateTime(t *testing.T, state tfsdk.State, name string) types.String {
	t.Helper()
	var v types.String
	if d := state.GetAttribute(context.Background(), path.Root(name), &v); d.HasError() {
		t.Fatal(d)
	}
	return v
}

// The state of a write holds the times at the precision that Get returns: microseconds, with the extra
// digits dropped.
func TestCutServerTimesCutsToMicroseconds(t *testing.T) {
	ctx := context.Background()
	state := caseSettingsState(t)
	for name, value := range map[string]string{
		"create_time": "2026-12-07T10:00:00.123456789Z",
		"update_time": "2026-12-07T10:00:00.999999999Z", // dropped, not rounded up
	} {
		if d := state.SetAttribute(ctx, path.Root(name), value); d.HasError() {
			t.Fatal(d)
		}
	}
	var diags diag.Diagnostics
	cutServerTimes(ctx, &state, &diags)
	if diags.HasError() {
		t.Fatal(diags)
	}
	if got := stateTime(t, state, "create_time").ValueString(); got != "2026-12-07T10:00:00.123456Z" {
		t.Errorf("create_time = %q", got)
	}
	if got := stateTime(t, state, "update_time").ValueString(); got != "2026-12-07T10:00:00.999999Z" {
		t.Errorf("update_time = %q", got)
	}
}

// A time that has microsecond precision or less, the same format that Get gives (the shortest form), is
// unchanged. A null or unknown time, and text that is no time, stay as they are.
func TestCutServerTimesLeavesOtherValues(t *testing.T) {
	ctx := context.Background()
	state := caseSettingsState(t)
	if d := state.SetAttribute(ctx, path.Root("create_time"), "2026-12-07T10:00:00.5Z"); d.HasError() {
		t.Fatal(d)
	}
	if d := state.SetAttribute(ctx, path.Root("update_time"), "not a time"); d.HasError() {
		t.Fatal(d)
	}
	var diags diag.Diagnostics
	cutServerTimes(ctx, &state, &diags)
	if diags.HasError() {
		t.Fatal(diags)
	}
	if got := stateTime(t, state, "create_time").ValueString(); got != "2026-12-07T10:00:00.5Z" {
		t.Errorf("create_time = %q", got)
	}
	if got := stateTime(t, state, "update_time").ValueString(); got != "not a time" {
		t.Errorf("update_time = %q", got)
	}
	empty := caseSettingsState(t)
	cutServerTimes(ctx, &empty, &diags)
	if diags.HasError() || !stateTime(t, empty, "create_time").IsNull() {
		t.Errorf("null time: diags = %v", diags)
	}
}

// After an error nothing is cut.
func TestCutServerTimesDoesNothingAfterAnError(t *testing.T) {
	ctx := context.Background()
	state := caseSettingsState(t)
	if d := state.SetAttribute(ctx, path.Root("create_time"), "2026-12-07T10:00:00.123456789Z"); d.HasError() {
		t.Fatal(d)
	}
	var diags diag.Diagnostics
	diags.AddError("failed", "the write failed")
	cutServerTimes(ctx, &state, &diags)
	if got := stateTime(t, state, "create_time").ValueString(); got != "2026-12-07T10:00:00.123456789Z" {
		t.Errorf("create_time = %q", got)
	}
}

// Only the Case Settings resource is wrapped, and the wrapper keeps the schema and the type name.
func TestWrapGeneratedResourcesWrapsOnlyCaseSettings(t *testing.T) {
	ctx := context.Background()
	constructors := generated.Resources()
	wrapped := wrapGeneratedResources(constructors)
	if len(wrapped) != len(constructors) {
		t.Fatalf("%d constructors, want %d", len(wrapped), len(constructors))
	}
	found := 0
	for i := range constructors {
		_, isWrapper := wrapped[i]().(*caseSettingsResource)
		var meta resource.MetadataResponse
		constructors[i]().Metadata(ctx, resource.MetadataRequest{ProviderTypeName: "coralogix"}, &meta)
		isCaseSettings := meta.TypeName == "coralogix_case_settings"
		if isWrapper != isCaseSettings {
			t.Errorf("constructor %d: wrapped = %v, case settings = %v", i, isWrapper, isCaseSettings)
		}
		if isWrapper {
			found++
			var before, after resource.SchemaResponse
			constructors[i]().Schema(ctx, resource.SchemaRequest{}, &before)
			wrapped[i]().Schema(ctx, resource.SchemaRequest{}, &after)
			if !before.Schema.Type().Equal(after.Schema.Type()) {
				t.Error("the wrapper changes the schema")
			}
		}
	}
	if found != 1 {
		t.Errorf("%d wrapped resources, want 1", found)
	}
}

// The wrapper has every optional framework interface that the generated resource has, because it
// delegates by name and a missing method would drop that behavior silently after a regeneration.
func TestCaseSettingsWrapperKeepsEveryInterfaceOfTheGeneratedResource(t *testing.T) {
	inner := casesettings.NewResource()
	wrapper := &caseSettingsResource{inner: inner}
	checks := []struct {
		name         string
		inner, outer bool
	}{
		{"ResourceWithConfigure", isA[resource.ResourceWithConfigure](inner), isA[resource.ResourceWithConfigure](wrapper)},
		{"ResourceWithConfigValidators", isA[resource.ResourceWithConfigValidators](inner), isA[resource.ResourceWithConfigValidators](wrapper)},
		{"ResourceWithImportState", isA[resource.ResourceWithImportState](inner), isA[resource.ResourceWithImportState](wrapper)},
		{"ResourceWithModifyPlan", isA[resource.ResourceWithModifyPlan](inner), isA[resource.ResourceWithModifyPlan](wrapper)},
		{"ResourceWithUpgradeState", isA[resource.ResourceWithUpgradeState](inner), isA[resource.ResourceWithUpgradeState](wrapper)},
		// The wrapper adds ValidateConfig (the default_codes check), so it is the one interface that it
		// has and the generated resource does not. It is not in this list.
		{"ResourceWithMoveState", isA[resource.ResourceWithMoveState](inner), isA[resource.ResourceWithMoveState](wrapper)},
		{"ResourceWithIdentity", isA[resource.ResourceWithIdentity](inner), isA[resource.ResourceWithIdentity](wrapper)},
	}
	for _, c := range checks {
		if c.inner != c.outer {
			t.Errorf("%s: generated resource has it = %v, wrapper has it = %v", c.name, c.inner, c.outer)
		}
	}
}

func isA[T any](v any) bool {
	_, ok := v.(T)
	return ok
}

// defaultCode is one element of the default_codes list.
type defaultCode struct {
	Enabled types.Bool   `tfsdk:"enabled"`
	Kind    types.String `tfsdk:"kind"`
	Order   types.Int32  `tfsdk:"order"`
}

var allDefaultKinds = []string{
	"SYSTEM_RESOLUTION_CODE_KIND_FALSE_POSITIVE", "SYSTEM_RESOLUTION_CODE_KIND_THRESHOLD_ADJUSTED",
	"SYSTEM_RESOLUTION_CODE_KIND_ALERT_RENEWED", "SYSTEM_RESOLUTION_CODE_KIND_ROOT_CAUSE_FIXED",
	"SYSTEM_RESOLUTION_CODE_KIND_WORKAROUND", "SYSTEM_RESOLUTION_CODE_KIND_AUTO_RESOLVED_INACTIVITY",
	"SYSTEM_RESOLUTION_CODE_KIND_NOT_REPRODUCIBLE", "SYSTEM_RESOLUTION_CODE_KIND_KNOWN_ISSUE",
	"SYSTEM_RESOLUTION_CODE_KIND_ALERT_RETIRED", "SYSTEM_RESOLUTION_CODE_KIND_SUPPRESSION_RULE",
}

// configWithDefaultCodes returns a config whose default_codes list holds the kinds. A nil kinds is a
// null list, and unknown is an unknown list.
func configWithDefaultCodes(t *testing.T, kinds []types.String, mode string) tfsdk.Config {
	t.Helper()
	state := caseSettingsState(t)
	var value any
	switch mode {
	case "null":
		return tfsdk.Config(state)
	case "unknown":
		value = types.ListUnknown(types.ObjectType{AttrTypes: map[string]attr.Type{"enabled": types.BoolType, "kind": types.StringType, "order": types.Int32Type}})
	default:
		codes := make([]defaultCode, len(kinds))
		for i, kind := range kinds {
			codes[i] = defaultCode{Enabled: types.BoolValue(true), Kind: kind, Order: types.Int32Value(int32(i))}
		}
		value = codes
	}
	if d := state.SetAttribute(context.Background(), defaultCodesPath, value); d.HasError() {
		t.Fatal(d)
	}
	return tfsdk.Config(state)
}

func kindsOf(names ...string) []types.String {
	out := make([]types.String, len(names))
	for i, n := range names {
		out[i] = types.StringValue(n)
	}
	return out
}

func validateKinds(t *testing.T, kinds []types.String, mode string) diag.Diagnostics {
	t.Helper()
	var diags diag.Diagnostics
	validateDefaultCodes(context.Background(), configWithDefaultCodes(t, kinds, mode), &diags)
	return diags
}

// A configured default_codes list names every built-in kind exactly once, because the server adds the
// kinds that a request leaves out.
func TestValidateDefaultCodesAcceptsTheFullList(t *testing.T) {
	if d := validateKinds(t, kindsOf(allDefaultKinds...), ""); d.HasError() {
		t.Fatal(d)
	}
}

func TestValidateDefaultCodesRejectsAPartialOrEmptyList(t *testing.T) {
	for name, kinds := range map[string][]types.String{
		"empty":   {},
		"partial": kindsOf(allDefaultKinds[:3]...),
		"one":     kindsOf(allDefaultKinds[0]),
	} {
		d := validateKinds(t, kinds, "")
		if !d.HasError() {
			t.Errorf("%s: no error", name)
			continue
		}
		if detail := d[0].Detail(); !strings.Contains(detail, "Missing: ") || !strings.Contains(detail, allDefaultKinds[9]) {
			t.Errorf("%s: detail = %q", name, detail)
		}
	}
}

func TestValidateDefaultCodesRejectsARepeatedKind(t *testing.T) {
	names := append(append([]string{}, allDefaultKinds...), allDefaultKinds[0])
	d := validateKinds(t, kindsOf(names...), "")
	if !d.HasError() || !strings.Contains(d[0].Detail(), "Repeated: "+allDefaultKinds[0]) {
		t.Fatalf("diags = %v", d)
	}
}

// A null or unknown list, and a list with an unknown kind, are not checked: Terraform validates again
// when the value is known.
func TestValidateDefaultCodesSkipsWhatItCannotKnow(t *testing.T) {
	if d := validateKinds(t, nil, "null"); d.HasError() {
		t.Errorf("null list: %v", d)
	}
	if d := validateKinds(t, nil, "unknown"); d.HasError() {
		t.Errorf("unknown list: %v", d)
	}
	if d := validateKinds(t, []types.String{types.StringUnknown()}, ""); d.HasError() {
		t.Errorf("unknown kind: %v", d)
	}
}

// The acceptance file lists the built-in kinds by hand, because the generator makes no value from an
// array of objects and the server adds the kinds that a request leaves out. The validation above reads
// the kinds from the SDK. When an SDK bump adds a kind, this test fails offline and says which kind to
// add to the acceptance file (both configs of it), instead of the live acceptance test failing later.
func TestCaseSettingsAcceptanceFileListsEveryBuiltInKind(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("generated", "casesettings", "acceptance.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		Values        map[string]string `yaml:"values"`
		UpdatedValues map[string]string `yaml:"updatedValues"`
	}
	if err := yaml.Unmarshal(data, &file); err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{}
	for _, kind := range case_settings_service.AllowedSystemResolutionCodeKindEnumValues {
		if kind != case_settings_service.SYSTEMRESOLUTIONCODEKIND_SYSTEM_RESOLUTION_CODE_KIND_UNSPECIFIED {
			want[string(kind)] = true
		}
	}
	kindPattern := regexp.MustCompile(`SYSTEM_RESOLUTION_CODE_KIND_[A-Z_]+`)
	for name, values := range map[string]map[string]string{"values": file.Values, "updatedValues": file.UpdatedValues} {
		list := values["case_lifecycle.resolution_codes.default_codes"]
		if list == "" {
			t.Errorf("acceptance.yaml %s has no case_lifecycle.resolution_codes.default_codes", name)
			continue
		}
		got := map[string]int{}
		for _, kind := range kindPattern.FindAllString(list, -1) {
			got[kind]++
		}
		for kind := range want {
			if got[kind] != 1 {
				t.Errorf("acceptance.yaml %s lists %s %d times: the server adds every built-in kind, so the list must name each kind once; edit default_codes in %s and regenerate the example", name, kind, got[kind], name)
			}
		}
		for kind := range got {
			if !want[kind] {
				t.Errorf("acceptance.yaml %s lists %s, which the SDK does not have", name, kind)
			}
		}
	}
}
