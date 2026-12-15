package generator

import (
	"os"
	"path/filepath"
	"strings"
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
	if f := entries["things[].stamp"]; f.Omit != manifest.OmitComputed {
		t.Errorf("a skipped field that the contract marks read-only: got %+v, want omit computed", f)
	}
}

// A serverOwned line on a field that the contract marks read-only repeats the contract: the
// generator rejects it, and says to delete the key.
func TestServerOwnedOnReadOnlyFieldIsStale(t *testing.T) {
	spec, err := os.ReadFile(filepath.Join("testdata", "manifestowned.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	over, err := os.ReadFile(filepath.Join("testdata", "manifestowned-overrides.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	text := strings.Replace(string(over), "stamp: {skip: true}", "stamp: {skip: true, serverOwned: true}", 1)
	if text == string(over) {
		t.Fatal("the stamp line is missing from the fixture")
	}
	_, err = validateOpenAPIWith(spec, "ThingList", model.OperationIDs{}, "sdk", "provider", mustParse(t, text))
	if err == nil {
		t.Fatal("serverOwned on a read-only field: got no error")
	}
	for _, want := range []string{`the contract already states that "stamp" is serverOwned`, "Delete only the key serverOwned. Keep skip"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q lacks %q", err, want)
		}
	}
}
