package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/source"
)

// The request-level fields of a write call are the idempotency key of Create and the validate-only
// flag of Create and Update. An API with a gRPC binding of body: "*" sends them in the JSON body
// (validatebodything). An API with body: "<resource>" sends them in the query (requestquerything).
// Neither is a field of the resource.

// requestLevelAccessors give the copy of the synthetic provider the client accessors of the two
// services. A copy takes them, not the shared testdata/provider, so that no existing test input
// changes.
const requestLevelAccessors = `package clientset

import (
	"example.com/iac-test-sdk/go/openapi/gen/request_query_things_service"
	"example.com/iac-test-sdk/go/openapi/gen/validate_body_things_service"
)

func (c *ClientSet) ValidateBodyThings() *validate_body_things_service.ValidateBodyThingsServiceAPIService {
	return &validate_body_things_service.ValidateBodyThingsServiceAPIService{}
}

func (c *ClientSet) RequestQueryThings() *request_query_things_service.RequestQueryThingsServiceAPIService {
	return &request_query_things_service.RequestQueryThingsServiceAPIService{}
}
`

// generateRequestLevelThing generates the new resource of the fixture <dir>.yaml.
func generateRequestLevelThing(t *testing.T, dir, resource string) (string, source.Input) {
	t.Helper()
	spec, err := os.ReadFile(filepath.Join("testdata", dir+".yaml"))
	if err != nil {
		t.Fatal(err)
	}
	input, loadDir := copiedSyntheticInput(t)
	if err := os.WriteFile(filepath.Join(loadDir, "internal", "clientset", "requestlevel.go"), []byte(requestLevelAccessors), 0o644); err != nil {
		t.Fatal(err)
	}
	input.OpenAPI = spec
	out := filepath.Join(t.TempDir(), dir)
	if err := generateFromInput(Options{Resource: resource, OutputDir: out}, input, loadDir); err != nil {
		t.Fatal(err)
	}
	return out, input
}

func checkRequestLevelGolden(t *testing.T, dir, resource, test string) string {
	t.Helper()
	out, _ := generateRequestLevelThing(t, dir, resource)
	golden := filepath.Join("testdata", "golden", dir)
	if *updateGolden {
		if err := os.RemoveAll(golden); err != nil {
			t.Fatal(err)
		}
		if err := copyDirectory(out, golden); err != nil {
			t.Fatal(err)
		}
	}
	if diff := compareDirectories(golden, out); diff != "" {
		t.Fatalf("golden output differs; run go test ./internal/generator -run %s -update:\n%s", test, diff)
	}
	return out
}

// The golden output of a new resource whose Create body has the idempotency key and whose Create
// and Replace bodies have the validate-only flag.
func TestGoldenOutputValidateBodyThing(t *testing.T) {
	checkRequestLevelGolden(t, "validatebodything", "ValidateBodyThing", "TestGoldenOutputValidateBodyThing")
}

// The golden output of a new resource whose Create takes the idempotency key and the validate-only
// flag in the query, and whose Update takes the flag in the query.
func TestGoldenOutputRequestQueryThing(t *testing.T) {
	checkRequestLevelGolden(t, "requestquerything", "RequestQueryThing", "TestGoldenOutputRequestQueryThing")
}

// A flag in the body is no attribute of the resource. The plan check sets it on a copy of the body
// and calls no builder setter. The real Create and Update never set it. The key in the body is set
// by Create only.
func TestBodyValidateOnlyIsNoAttributeAndNeverWritten(t *testing.T) {
	out, _ := generateRequestLevelThing(t, "validatebodything", "ValidateBodyThing")
	schema := strings.ToLower(readGenerated(t, out, "schema.go"))
	for _, name := range []string{"validate_only", "validateonly", "request_id", "requestid"} {
		if strings.Contains(schema, name) {
			t.Errorf("the schema has an attribute for %s", name)
		}
	}
	for _, file := range []string{"model.go", "convert.go", "resource.go"} {
		if strings.Contains(readGenerated(t, out, file), "ValidateOnly") {
			t.Errorf("%s names the validate-only flag: the real write must never send it", file)
		}
	}
	validate := readGenerated(t, out, "validate.go")
	for _, want := range []string{
		"body = withValidateOnlyCreateValidateBodyThingRequest(body)",
		"body = withValidateOnlyReplaceValidateBodyThingRequest(body)",
		"check := *body",
		"check.ValidateOnly = &validateOnly",
		".CreateValidateBodyThingRequest(*body).Execute()",
		".ReplaceValidateBodyThingRequest(*body).Execute()",
	} {
		if !strings.Contains(validate, want) {
			t.Errorf("validate.go does not contain %q", want)
		}
	}
	if strings.Contains(validate, ".ValidateOnly(true)") {
		t.Error("validate.go calls a builder setter for a flag of the body")
	}
	resource := readGenerated(t, out, "resource.go")
	if !strings.Contains(resource, "body.RequestId = &key") {
		t.Error("Create does not set the idempotency key of the body")
	}
}

// A key in the query is sent with the setter of the request builder, and is no attribute.
func TestQueryRequestIDUsesTheBuilderSetter(t *testing.T) {
	out, _ := generateRequestLevelThing(t, "requestquerything", "RequestQueryThing")
	if schema := strings.ToLower(readGenerated(t, out, "schema.go")); strings.Contains(schema, "request_id") || strings.Contains(schema, "validate_only") {
		t.Error("the schema has an attribute for a request-level field")
	}
	resource := readGenerated(t, out, "resource.go")
	for _, want := range []string{
		"v, err := r.create(ctx, body, key)",
		"func (r *Resource) create(ctx context.Context, body *request_query_things_service.CreateRequestQueryThingRequest, requestID string)",
		".CreateRequestQueryThingRequest(*body).RequestId(requestID).Execute()",
	} {
		if !strings.Contains(resource, want) {
			t.Errorf("resource.go does not contain %q", want)
		}
	}
	if strings.Contains(resource, "body.RequestId") {
		t.Error("Create sets a body field for a key in the query")
	}
	validate := readGenerated(t, out, "validate.go")
	for _, want := range []string{
		".CreateRequestQueryThingRequest(*body).ValidateOnly(true).Execute()",
		".UpdateRequestQueryThingRequest(*body).UpdateMask(mask).ValidateOnly(true).Execute()",
	} {
		if !strings.Contains(validate, want) {
			t.Errorf("validate.go does not contain %q", want)
		}
	}
}

// The generated resources run: the plan check sends the flag, the real write does not, and a
// Create sends one key on each attempt of one call.
func TestRequestLevelFieldsRuntimeSemantics(t *testing.T) {
	for _, c := range []struct{ dir, resource string }{
		{"validatebodything", "ValidateBodyThing"},
		{"requestquerything", "RequestQueryThing"},
	} {
		t.Run(c.dir, func(t *testing.T) {
			out, input := generateRequestLevelThing(t, c.dir, c.resource)
			semantics, err := os.ReadFile(filepath.Join("testdata", c.dir+"_semantics_test.go"))
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(out, "semantics_test.go"), semantics, 0o644); err != nil {
				t.Fatal(err)
			}
			compileGenerated(t, out, input)
		})
	}
}
