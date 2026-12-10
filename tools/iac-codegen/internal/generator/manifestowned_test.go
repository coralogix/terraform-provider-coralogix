package generator

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/manifest"
	"github.com/coralogix/coralogix-management-sdk/iac/model"
)

// A skipped field that the API still returns is omit skipped. A serverOwned line says that the
// server owns the value, so the entry is omit computed. The resource does not change either way.
func TestManifestServerOwnedSkip(t *testing.T) {
	spec, err := os.ReadFile(filepath.Join("testdata", "manifestowned.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	over, err := os.ReadFile(filepath.Join("testdata", "manifestowned-overrides.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	validated, err := validateOpenAPIWith(spec, "ThingList", model.OperationIDs{}, "sdk", "provider", mustParse(t, string(over)))
	if err != nil {
		t.Fatal(err)
	}
	result, err := manifestForContract(validated.resource, validated.refs, validated.overrides, nil, validated.plain)
	if err != nil {
		t.Fatal(err)
	}
	if result.Manifest == nil {
		t.Fatalf("no manifest: %s", result.Report.Text("manifest"))
	}
	entries := map[string]manifest.Field{}
	for _, f := range result.Manifest.Fields {
		entries[f.Path] = f
	}
	if f := entries["things[].owner"]; f.Omit != manifest.OmitComputed {
		t.Errorf("a skipped field that the server owns: got %+v, want omit computed", f)
	}
	if f := entries["things[].note"]; f.Omit != manifest.OmitSkipped {
		t.Errorf("a skipped field: got %+v, want omit skipped", f)
	}
}
