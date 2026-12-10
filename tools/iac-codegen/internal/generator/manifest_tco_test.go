package generator

import (
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/manifest"
	"github.com/coralogix/coralogix-management-sdk/iac/model"
	"github.com/coralogix/coralogix-management-sdk/iac/source"
)

// pinnedContractManifest is pinnedManifest with the contract that a renderer builds its model from,
// so that a manifest of format version 2 is checked against that model.
func pinnedContractManifest(t *testing.T, input source.Input, component, pkg string, readHooks []string) manifestResult {
	t.Helper()
	file, err := readOverrides(filepath.Join(input.ModuleRoot, "internal", "provider", "generated", pkg, "behavior-overrides.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	validated, err := validateOpenAPIWith(input.OpenAPI, component, model.OperationIDs{}, input.SDKModule, input.Module, file)
	if err != nil {
		t.Fatal(err)
	}
	result, err := manifestForContract(validated.resource, validated.refs, validated.overrides, readHooks, validated.plain)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

// The three TCO resources show one API list of policies as an overwrite collection. The manifest of
// traces states every fact that the format has for it: the objects that a policy shows beside its own
// fields (inline), the strings that it shows as sets (joinedBy), the list that it shows as a map
// (keyedBy, and the key that the map holds), and the api block that rebuilds the model of the
// resource from the contract. It is checked against the model of a renderer, which holds the objects.
func TestManifestOfTheTCOTracesPolicies(t *testing.T) {
	input := pinnedInput(t)
	result := pinnedContractManifest(t, input, "GetCompanyPoliciesResponse", "tcopoliciestraces", nil)
	m := result.Manifest
	if m == nil {
		t.Fatalf("no manifest: %s", result.Report.Text("manifest"))
	}
	if got := manifest.RequiredVersion(m); got != 2 {
		t.Errorf("the manifest needs format version %d, want 2", got)
	}
	entries := map[string]manifest.Field{}
	for _, f := range m.Fields {
		entries[f.Path] = f
	}
	for path, want := range map[string]manifest.Field{
		"policies[].spanRules":                    {Path: "policies[].spanRules", Inline: true},
		"policies[].spanRules.tagRules[].tagName": {Path: "policies[].spanRules.tagRules[].tagName", Omit: manifest.OmitKey},
		"policies[].archiveRetention.id":          {Path: "policies[].archiveRetention.id", Target: "policies[].archive_retention_id"},
	} {
		if !reflect.DeepEqual(entries[path], want) {
			t.Errorf("%s: got %+v, want %+v", path, entries[path], want)
		}
	}
	if f := entries["policies[].spanRules.tagRules"]; f.KeyedBy != "tagName" || f.Target != "policies[].tags" || f.Collection != "" {
		t.Errorf("tagRules: got %+v, want a map keyed by tagName", f)
	}
	if f := entries["policies[].applicationRule.name"]; f.JoinedBy != "," || f.Collection != manifest.CollectionSet || f.Target != "policies[].applications.names" {
		t.Errorf("the application names: got %+v, want a set joined by a comma", f)
	}
	if f := entries["policies[].enabled"]; f.Negate || f.Target != "policies[].enabled" {
		t.Errorf("enabled: got %+v, the Terraform attribute is not negated (only the request is)", f)
	}
	api := m.API
	if api == nil || api.Overwrite == nil || api.Overwrite.GetQuery["source_type"] != "SOURCE_TYPE_SPANS" ||
		api.RequestWrappers["Policy"] != "policy" || !slices.Equal(api.RequestNegated, []string{"Policy.enabled"}) ||
		!slices.Equal(api.Unwrap, []string{"ArchiveRetention", "PriorityOverride"}) {
		t.Errorf("api block: %+v", api)
	}
}

// RUM has a manifest too. Logs has none while its read drops the target that the API adds to a policy
// that has its own priority (the BeforeFlatten hook): the format cannot say that, and a renderer
// that showed the target would write a priority at two levels.
func TestManifestOfTheTCORumAndLogsPolicies(t *testing.T) {
	input := pinnedInput(t)
	if result := pinnedContractManifest(t, input, "GetCompanyPoliciesResponse", "tcopoliciesrum", nil); result.Manifest == nil {
		t.Fatalf("rum has no manifest: %s", result.Report.Text("manifest"))
	}
	result := pinnedContractManifest(t, input, "GetCompanyPoliciesResponse", "tcopolicieslogs", []string{"BeforeFlatten"})
	if result.Manifest != nil {
		t.Fatal("logs has a manifest, and its read hook changes the targets")
	}
	if len(result.Report) != 1 || !strings.Contains(result.Report[0].Message, "BeforeFlatten") {
		t.Fatalf("got the report %v, want one issue that names the hook", result.Report)
	}
	// Without the hook, nothing else stops the manifest of logs: the hook is the only reason.
	if result := pinnedContractManifest(t, input, "GetCompanyPoliciesResponse", "tcopolicieslogs", nil); result.Manifest == nil {
		t.Fatalf("logs has no manifest without the hook: %s", result.Report.Text("manifest"))
	}
}

// The check of a contract (tfgen check, and the probe that runs it) builds the manifest as generation
// does, so a manifest of format version 2 is not reported as invalid for the model of the generator.
func TestCheckKeepsTheTCOManifestsValid(t *testing.T) {
	input := pinnedInput(t)
	c, err := loadContract(input.OpenAPI)
	if err != nil {
		t.Fatal(err)
	}
	for _, pkg := range []string{"tcopoliciestraces", "tcopoliciesrum"} {
		options := CheckOptions{Resource: "GetCompanyPoliciesResponse",
			OverridesPath: filepath.Join(input.ModuleRoot, "internal", "provider", "generated", pkg, "behavior-overrides.yaml")}
		if err := checkContract(c, options); err != nil && strings.Contains(err.Error(), "MANIFEST_INVALID") {
			t.Errorf("%s: %v", pkg, err)
		}
	}
}
