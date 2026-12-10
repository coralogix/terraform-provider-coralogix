package secretthing

import (
	"context"
	"fmt"
	"math/big"
	"strings"
	"testing"

	frameworkresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"example.com/iac-test-sdk/go/openapi/gen/secret_things_service"
)

type secretTypes struct {
	root      tftypes.Object
	overrides tftypes.List
	override  tftypes.Object
	message   tftypes.Object
	fields    tftypes.Set
	field     tftypes.Object
}

func newResource(t *testing.T) (*Resource, frameworkresource.SchemaResponse, secretTypes) {
	t.Helper()
	ctx := context.Background()
	secret_things_service.Created, secret_things_service.Replaced, secret_things_service.Stored = nil, nil, nil
	r := &Resource{client: &secret_things_service.SecretThingsServiceAPIService{}}
	var schemaResp frameworkresource.SchemaResponse
	r.Schema(ctx, frameworkresource.SchemaRequest{}, &schemaResp)
	var ts secretTypes
	ts.root = schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	ts.overrides = ts.root.AttributeTypes["overrides"].(tftypes.List)
	ts.override = ts.overrides.ElementType.(tftypes.Object)
	ts.message = ts.override.AttributeTypes["message"].(tftypes.Object)
	ts.fields = ts.message.AttributeTypes["fields"].(tftypes.Set)
	ts.field = ts.fields.ElementType.(tftypes.Object)
	return r, schemaResp, ts
}

// overrides is one override whose message has a field per name=template pair.
func (ts secretTypes) overridesValue(pairs ...string) tftypes.Value {
	var fields []tftypes.Value
	for _, pair := range pairs {
		name, template, _ := strings.Cut(pair, "=")
		fields = append(fields, tftypes.NewValue(ts.field, map[string]tftypes.Value{
			"field_name": tftypes.NewValue(tftypes.String, name),
			"template":   tftypes.NewValue(tftypes.String, template),
		}))
	}
	message := tftypes.NewValue(ts.message, map[string]tftypes.Value{"fields": tftypes.NewValue(ts.fields, fields)})
	override := tftypes.NewValue(ts.override, map[string]tftypes.Value{
		"label":   tftypes.NewValue(tftypes.String, nil),
		"message": message,
	})
	return tftypes.NewValue(ts.overrides, []tftypes.Value{override})
}

// thing is the resource with the overrides, the write-only map, and the versions. A nil map is null.
func (ts secretTypes) thing(id tftypes.Value, overrides tftypes.Value, secrets map[string]string, versions map[string]int64) tftypes.Value {
	secretType := ts.root.AttributeTypes["templates_wo"]
	versionType := ts.root.AttributeTypes["templates_wo_versions"]
	secretValue := tftypes.NewValue(secretType, nil)
	if secrets != nil {
		values := map[string]tftypes.Value{}
		for k, v := range secrets {
			values[k] = tftypes.NewValue(tftypes.String, v)
		}
		secretValue = tftypes.NewValue(secretType, values)
	}
	versionValue := tftypes.NewValue(versionType, nil)
	if versions != nil {
		values := map[string]tftypes.Value{}
		for k, v := range versions {
			values[k] = tftypes.NewValue(tftypes.Number, big.NewFloat(float64(v)))
		}
		versionValue = tftypes.NewValue(versionType, values)
	}
	return tftypes.NewValue(ts.root, map[string]tftypes.Value{
		"id":                    id,
		"name":                  tftypes.NewValue(tftypes.String, "thing"),
		"overrides":             overrides,
		"templates_wo":          secretValue,
		"templates_wo_versions": versionValue,
	})
}

// sentFields returns the field name=template pairs of the first override of a request.
func sentFields(thing *secret_things_service.SecretThing) map[string]string {
	out := map[string]string{}
	if thing == nil || len(thing.Overrides) == 0 || thing.Overrides[0].Message == nil {
		return out
	}
	for _, f := range thing.Overrides[0].Message.Fields {
		out[*f.FieldName] = *f.Template
	}
	return out
}

// stateFields returns the field names in the first override of the state, and the state.
func stateFields(t *testing.T, state tfsdk.State) map[string]string {
	t.Helper()
	var root map[string]tftypes.Value
	if err := state.Raw.As(&root); err != nil {
		t.Fatal(err)
	}
	if !root["templates_wo"].IsNull() {
		t.Fatalf("templates_wo in state = %v, want null", root["templates_wo"])
	}
	var overrides []tftypes.Value
	if err := root["overrides"].As(&overrides); err != nil || len(overrides) != 1 {
		t.Fatalf("overrides in state = %v, want one", root["overrides"])
	}
	var override, message map[string]tftypes.Value
	_ = overrides[0].As(&override)
	_ = override["message"].As(&message)
	var fields []tftypes.Value
	_ = message["fields"].As(&fields)
	out := map[string]string{}
	for _, f := range fields {
		var attrs map[string]tftypes.Value
		_ = f.As(&attrs)
		var name, template string
		_ = attrs["field_name"].As(&name)
		_ = attrs["template"].As(&template)
		out[name] = template
	}
	return out
}

func versionsOf(t *testing.T, state tfsdk.State) tftypes.Value {
	t.Helper()
	var root map[string]tftypes.Value
	if err := state.Raw.As(&root); err != nil {
		t.Fatal(err)
	}
	return root["templates_wo_versions"]
}

// Create sends the write-only template as a field of the override, and the state never holds it.
// Read gets every template back from the API, and drops the one that the versions name. An Update
// that changes only the version sends the template again.
func TestWriteOnlyTemplateLifecycle(t *testing.T) {
	ctx := context.Background()
	r, schemaResp, ts := newResource(t)
	s := schemaResp.Schema
	overrides := ts.overridesValue("body=hello")
	secrets := map[string]string{"0.headers": "Bearer secret"}
	config := ts.thing(tftypes.NewValue(tftypes.String, nil), overrides, secrets, map[string]int64{"0.headers": 1})
	plan := ts.thing(tftypes.NewValue(tftypes.String, tftypes.UnknownValue), overrides, nil, map[string]int64{"0.headers": 1})

	createResp := &frameworkresource.CreateResponse{State: tfsdk.State{Schema: s, Raw: plan}}
	r.Create(ctx, frameworkresource.CreateRequest{Config: tfsdk.Config{Schema: s, Raw: config}, Plan: tfsdk.Plan{Schema: s, Raw: plan}}, createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatal(createResp.Diagnostics)
	}
	if got := sentFields(secret_things_service.Created[0].Thing); got["headers"] != "Bearer secret" || got["body"] != "hello" || len(got) != 2 {
		t.Fatalf("create sent %v, want body and headers", got)
	}
	if got := stateFields(t, createResp.State); len(got) != 1 || got["body"] != "hello" {
		t.Fatalf("state after create = %v, want only body", got)
	}
	if v := versionsOf(t, createResp.State); v.IsNull() {
		t.Fatal("versions after create are null, want the planned versions")
	}

	readResp := &frameworkresource.ReadResponse{State: createResp.State}
	r.Read(ctx, frameworkresource.ReadRequest{State: createResp.State}, readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatal(readResp.Diagnostics)
	}
	if got := stateFields(t, readResp.State); len(got) != 1 || got["body"] != "hello" {
		t.Fatalf("state after read = %v, want only body", got)
	}

	id := tftypes.NewValue(tftypes.String, "thing-1")
	rotated := map[string]string{"0.headers": "Bearer rotated"}
	config = ts.thing(tftypes.NewValue(tftypes.String, nil), overrides, rotated, map[string]int64{"0.headers": 2})
	plan = ts.thing(id, overrides, nil, map[string]int64{"0.headers": 2})
	updateResp := &frameworkresource.UpdateResponse{State: tfsdk.State{Schema: s, Raw: plan}}
	r.Update(ctx, frameworkresource.UpdateRequest{
		Config: tfsdk.Config{Schema: s, Raw: config},
		Plan:   tfsdk.Plan{Schema: s, Raw: plan},
		State:  readResp.State,
	}, updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatal(updateResp.Diagnostics)
	}
	if len(secret_things_service.Replaced) != 1 {
		t.Fatalf("replace calls = %d, want 1: a new version sends the template again", len(secret_things_service.Replaced))
	}
	if got := sentFields(secret_things_service.Replaced[0].Thing); got["headers"] != "Bearer rotated" {
		t.Fatalf("update sent %v, want the rotated headers", got)
	}
	if got := stateFields(t, updateResp.State); len(got) != 1 || got["body"] != "hello" {
		t.Fatalf("state after update = %v, want only body", got)
	}
}

// A configuration without the write-only map sends and stores the plain fields, as before.
func TestWithoutWriteOnlyTemplates(t *testing.T) {
	ctx := context.Background()
	r, schemaResp, ts := newResource(t)
	s := schemaResp.Schema
	overrides := ts.overridesValue("body=hello", "headers=plain")
	config := ts.thing(tftypes.NewValue(tftypes.String, nil), overrides, nil, nil)
	plan := ts.thing(tftypes.NewValue(tftypes.String, tftypes.UnknownValue), overrides, nil, nil)
	resp := &frameworkresource.CreateResponse{State: tfsdk.State{Schema: s, Raw: plan}}
	r.Create(ctx, frameworkresource.CreateRequest{Config: tfsdk.Config{Schema: s, Raw: config}, Plan: tfsdk.Plan{Schema: s, Raw: plan}}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	if got := stateFields(t, resp.State); len(got) != 2 || got["headers"] != "plain" {
		t.Fatalf("state = %v, want body and headers", got)
	}
	if v := versionsOf(t, resp.State); !v.IsNull() {
		t.Fatalf("versions = %v, want null", v)
	}
}

func TestWriteOnlyTemplateValidation(t *testing.T) {
	ctx := context.Background()
	r, schemaResp, ts := newResource(t)
	for name, tc := range map[string]struct {
		secrets  map[string]string
		versions map[string]int64
		want     string
	}{
		"missing version":    {map[string]string{"0.headers": "x"}, map[string]int64{}, "Missing write-only version"},
		"orphan version":     {map[string]string{}, map[string]int64{"0.headers": 1}, "Version without a write-only value"},
		"no index":           {map[string]string{"headers": "x"}, map[string]int64{"headers": 1}, "has to be <index>.<field_name>"},
		"bad index":          {map[string]string{"01.headers": "x"}, map[string]int64{"01.headers": 1}, "is no list index"},
		"index out of range": {map[string]string{"1.headers": "x"}, map[string]int64{"1.headers": 1}, "overrides has no item 1: it has 1"},
		"set both ways":      {map[string]string{"0.body": "x"}, map[string]int64{"0.body": 1}, "already has an item with field_name \"body\""},
	} {
		t.Run(name, func(t *testing.T) {
			config := ts.thing(tftypes.NewValue(tftypes.String, nil), ts.overridesValue("body=hello"), tc.secrets, tc.versions)
			resp := &frameworkresource.ValidateConfigResponse{}
			r.ValidateConfig(ctx, frameworkresource.ValidateConfigRequest{Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: config}}, resp)
			if !resp.Diagnostics.HasError() {
				t.Fatalf("no error, want %q", tc.want)
			}
			var text []string
			for _, d := range resp.Diagnostics {
				text = append(text, d.Summary()+": "+d.Detail())
			}
			if joined := strings.Join(text, "\n"); !strings.Contains(joined, tc.want) {
				t.Fatalf("diagnostics:\n%s\nwant %q", joined, tc.want)
			}
		})
	}
	// A valid configuration passes, and so does one whose overrides are still unknown.
	for name, overrides := range map[string]tftypes.Value{
		"valid":   ts.overridesValue("body=hello"),
		"unknown": tftypes.NewValue(ts.overrides, tftypes.UnknownValue),
	} {
		config := ts.thing(tftypes.NewValue(tftypes.String, nil), overrides, map[string]string{"0.headers": "x"}, map[string]int64{"0.headers": 1})
		resp := &frameworkresource.ValidateConfigResponse{}
		r.ValidateConfig(ctx, frameworkresource.ValidateConfigRequest{Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: config}}, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("%s: %v", name, resp.Diagnostics)
		}
	}
}

// The configuration check skips the pairs while a map is unknown. When the apply resolves a value
// without a version, Create stops before the API call: the read would not drop the item, so the
// secret would stay in the state.
func TestWriteOnlyPairsCheckedBeforeCreate(t *testing.T) {
	ctx := context.Background()
	r, schemaResp, ts := newResource(t)
	s := schemaResp.Schema
	overrides := ts.overridesValue("body=hello")
	config := ts.thing(tftypes.NewValue(tftypes.String, nil), overrides, map[string]string{"0.headers": "Bearer secret"}, map[string]int64{})
	plan := ts.thing(tftypes.NewValue(tftypes.String, tftypes.UnknownValue), overrides, nil, map[string]int64{})
	resp := &frameworkresource.CreateResponse{State: tfsdk.State{Schema: s, Raw: plan}}
	r.Create(ctx, frameworkresource.CreateRequest{Config: tfsdk.Config{Schema: s, Raw: config}, Plan: tfsdk.Plan{Schema: s, Raw: plan}}, resp)
	if !resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(resp.Diagnostics), "Missing write-only version") {
		t.Fatalf("diagnostics = %v, want a missing version error", resp.Diagnostics)
	}
	if len(secret_things_service.Created) != 0 {
		t.Fatalf("create sent %d requests, want none", len(secret_things_service.Created))
	}
}
