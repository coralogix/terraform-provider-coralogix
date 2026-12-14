package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/coralogix/terraform-provider-coralogix/tools/iac-codegen/internal/overrides"
)

// The golden output of distributeTo.arms: the top-level prefix is no attribute, S3 keeps its own
// lines, Ibm is excepted, and Gcs, which has no line, gets the copy of the lines of S3.
func TestGoldenOutputDistributeArms(t *testing.T) {
	out := generateDistributeArms(t, filepath.Join("testdata", "distributearms-overrides.yaml"))
	golden := filepath.Join("testdata", "golden", "distributearmsthing")
	if *updateGolden {
		if err := os.RemoveAll(golden); err != nil {
			t.Fatal(err)
		}
		if err := copyDirectory(out, golden); err != nil {
			t.Fatal(err)
		}
	}
	if diff := compareDirectories(golden, out); diff != "" {
		t.Fatalf("golden output differs; run go test ./internal/generator -run TestGoldenOutputDistributeArms -update:\n%s", diff)
	}
}

// An arm that the oneOf has and the file does not name gets the attributes. The test takes the arm
// list from the fixture, never from a fixed list: the arm Ibm is excepted, so it gets none, and every
// other arm has them.
func TestDistributeArmsGivesAnArmTheAttributes(t *testing.T) {
	out := generateDistributeArms(t, filepath.Join("testdata", "distributearms-overrides.yaml"))
	schema, err := os.ReadFile(filepath.Join(out, "schema.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, arm := range []string{"s3", "gcs"} {
		block := armBlock(t, string(schema), arm)
		for _, attr := range []string{`"prefix"`, `"prefix_version"`} {
			if !strings.Contains(block, attr) {
				t.Errorf("the arm %s has no attribute %s", arm, attr)
			}
		}
	}
	if block := armBlock(t, string(schema), "ibm"); strings.Contains(block, `"prefix`) {
		t.Errorf("the excepted arm ibm has a prefix attribute")
	}
	if strings.Contains(topLevel(string(schema)), `"prefix": schema.`) {
		t.Errorf("the resource has a top-level prefix attribute")
	}
}

func TestDistributeArmsKeepsTheOwnLinesOfAnArm(t *testing.T) {
	out := generateDistributeArms(t, filepath.Join("testdata", "distributearms-overrides.yaml"))
	schema, err := os.ReadFile(filepath.Join(out, "schema.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(armBlock(t, string(schema), "s3"), "Key prefix of the S3 arm.") {
		t.Error("the arm s3 lost its own text of prefix")
	}
}

// armBlock returns the text of the schema from the attribute of the arm to the next arm.
func armBlock(t *testing.T, schema, arm string) string {
	t.Helper()
	start := strings.Index(schema, `"`+arm+`": schema.SingleNestedAttribute`)
	if start < 0 {
		t.Fatalf("the schema has no arm %s", arm)
	}
	rest := schema[start+1:]
	if end := strings.Index(rest, "SingleNestedAttribute{"); end >= 0 {
		if next := strings.Index(rest[end+1:], "SingleNestedAttribute{"); next >= 0 {
			return rest[:end+1+next]
		}
	}
	return rest
}

// topLevel returns the text of the schema before the first arm.
func topLevel(schema string) string {
	if i := strings.Index(schema, "SingleNestedAttribute"); i >= 0 {
		return schema[:i]
	}
	return schema
}

func TestDistributeArmsChecks(t *testing.T) {
	cases := map[string]struct {
		line string
		want string
	}{
		"list and arms together": {"{item: X, as: x, by: {listField: a, itemField: b}, arms: {like: S3, attributes: [prefix]}}", "item, as, by, and keep cannot be set"},
		"no like":                {"{arms: {attributes: [prefix]}}", "needs like"},
		"no attributes":          {"{arms: {like: S3}}", "needs like"},
		"unknown like":           {"{arms: {like: Nope, attributes: [prefix]}}", "names Nope, which has no line"},
		"missing attribute":      {"{arms: {like: S3, attributes: [prefix, nope]}}", "has no extraAttributes entry nope"},
		"twice":                  {"{arms: {like: S3, attributes: [prefix, prefix]}}", "names prefix twice"},
		"like in except":         {"{arms: {like: S3, attributes: [prefix], except: [S3]}}", "which is the type that the copies come from"},
		"unknown arm in except":  {"{arms: {like: S3, attributes: [prefix], except: [Nope]}}", "names Nope, which is no arm type"},
	}
	base, err := os.ReadFile(filepath.Join("testdata", "distributearms-overrides.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	line := "distributeTo:\n          arms:\n            like: S3\n            attributes: [prefix, prefix_version]\n            except: [Ibm]\n"
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "behavior-overrides.yaml")
			text := strings.Replace(string(base), "        "+line, "        distributeTo: "+c.line+"\n", 1)
			if text == string(base) {
				t.Fatal("the fixture has no distributeTo line to replace")
			}
			if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
			_, err := overrides.Parse([]byte(text))
			if err == nil {
				err = Check(CheckOptions{Resource: "StorageConfig", OpenAPIPath: filepath.Join("testdata", "storage.yaml"), OverridesPath: path})
			}
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("error = %v, want %q", err, c.want)
			}
		})
	}
}

func generateDistributeArms(t *testing.T, overrides string) string {
	t.Helper()
	spec, err := os.ReadFile(filepath.Join("testdata", "storage.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	input, loadDir := syntheticInput(t)
	input.OpenAPI = spec
	out := filepath.Join(t.TempDir(), "distributearmsthing")
	options := Options{Resource: "StorageConfig", OutputDir: out, OverridesPath: overrides}
	if err := generateFromInput(options, input, loadDir); err != nil {
		t.Fatal(err)
	}
	return out
}
