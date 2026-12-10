package generator

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/manifest"
	"github.com/coralogix/coralogix-management-sdk/iac/model"
)

// The ManifestThing fixture is a collection resource with generic names that uses every fact of a
// manifest of format version 2: inline, joinedBy, keyedBy, negate, the unwrap of a wrapper, and the
// api block that lets a renderer rebuild the model. The golden is the manifest that it writes, so
// these facts stay tested when the real resources that use them change.
func TestManifestThing(t *testing.T) {
	spec, err := os.ReadFile(filepath.Join("testdata", "manifestthing.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	over, err := os.ReadFile(filepath.Join("testdata", "manifestthing-overrides.yaml"))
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
	if f := entries["things[].aRules"]; !f.Inline {
		t.Errorf("aRules: got %+v, want an inline entry", f)
	}
	if f := entries["things[].aRules.values"]; f.JoinedBy != "," || f.Collection != manifest.CollectionSet || f.Target != "things[].names" {
		t.Errorf("values: got %+v, want a set joined by a comma", f)
	}
	if f := entries["things[].aRules.labelRules"]; f.KeyedBy != "labelName" || f.Target != "things[].labels" {
		t.Errorf("labelRules: got %+v, want a map keyed by labelName", f)
	}
	if f := entries["things[].aRules.labelRules[].labelName"]; f.Omit != manifest.OmitKey {
		t.Errorf("the label name: got %+v, want the key of the map", f)
	}
	if f := entries["things[].aRules.labelRules[].labelValue"]; f.JoinedBy != "," || f.Target != "things[].labels{}.names" {
		t.Errorf("the label value: got %+v, want a set joined by a comma", f)
	}
	if f := entries["things[].box.id"]; f.Target != "things[].box_id" {
		t.Errorf("the box: got %+v, want the plain value of the wrapper", f)
	}
	api := m.API
	if api == nil || api.Overwrite == nil || api.Overwrite.GetQuery["kind"] != "THING_KIND_A" ||
		api.RequestWrappers["Thing"] != "thing" || !slices.Equal(api.RequestNegated, []string{"Thing.enabled"}) ||
		!slices.Equal(api.Unwrap, []string{"Box"}) {
		t.Errorf("api block: %+v", api)
	}
	data, err := manifest.Write(m)
	if err != nil {
		t.Fatal(err)
	}
	golden := filepath.Join("testdata", "golden", "manifestthing-manifest.json")
	if *updateGolden {
		if err := os.WriteFile(golden, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(data); got != string(want) {
		t.Fatalf("the manifest differs from the golden; run go test ./internal/generator -run TestManifestThing -update:\n%s", strings.TrimSpace(got))
	}
}
