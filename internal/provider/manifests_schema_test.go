// Copyright 2026 Coralogix Ltd.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package provider

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	resourceschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/defaults"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/coralogix/terraform-provider-coralogix/manifests"
)

// manifestFile is the part of a manifest that the schema check reads.
type manifestFile struct {
	Component string `json:"component"`
	Target    struct {
		Type string `json:"type"`
		Name string `json:"name"`
	} `json:"target"`
	Fields []struct {
		Path       string             `json:"path"`
		Target     string             `json:"target"`
		Omit       string             `json:"omit"`
		Collection string             `json:"collection"`
		Default    json.RawMessage    `json:"default"`
		Enum       map[string]*string `json:"enum"`
		Secret     *struct {
			StandIn string `json:"standIn"`
		} `json:"secret"`
	} `json:"fields"`
}

// resourceSchemas returns the schema of each framework resource of the provider, by type name.
func resourceSchemas(t *testing.T) map[string]resourceschema.Schema {
	t.Helper()
	ctx := context.Background()
	out := map[string]resourceschema.Schema{}
	for _, factory := range NewCoralogixProvider().Resources(ctx) {
		r := factory()
		var meta resource.MetadataResponse
		r.Metadata(ctx, resource.MetadataRequest{ProviderTypeName: "coralogix"}, &meta)
		var schema resource.SchemaResponse
		r.Schema(ctx, resource.SchemaRequest{}, &schema)
		out[meta.TypeName] = schema.Schema
	}
	return out
}

// attributeAt returns the attribute at a manifest target path in the attributes of a schema, and the
// attributes of its items or object. A step "[]" or "{}" says that the attribute holds items or
// values.
func attributeAt(attrs map[string]resourceschema.Attribute, target string) (resourceschema.Attribute, bool) {
	steps := strings.Split(target, ".")
	var found resourceschema.Attribute
	for i, step := range steps {
		name := strings.TrimSuffix(strings.TrimSuffix(step, "[]"), "{}")
		attr, ok := attrs[name]
		if !ok {
			return nil, false
		}
		found = attr
		if i == len(steps)-1 {
			break
		}
		if attrs, ok = nestedAttributes(attr); !ok {
			return nil, false
		}
	}
	return found, true
}

func nestedAttributes(attr resourceschema.Attribute) (map[string]resourceschema.Attribute, bool) {
	switch a := attr.(type) {
	case resourceschema.SingleNestedAttribute:
		return a.Attributes, true
	case resourceschema.ListNestedAttribute:
		return a.NestedObject.Attributes, true
	case resourceschema.SetNestedAttribute:
		return a.NestedObject.Attributes, true
	case resourceschema.MapNestedAttribute:
		return a.NestedObject.Attributes, true
	}
	return nil, false
}

func isComputedOnly(attr resourceschema.Attribute) bool {
	return attr.IsComputed() && !attr.IsOptional() && !attr.IsRequired()
}

// requiredPaths returns the paths of the required attributes of a schema, in the form of a manifest
// target path without the "[]" and "{}" steps.
func requiredPaths(attrs map[string]resourceschema.Attribute, prefix string, out map[string]bool) {
	for name, attr := range attrs {
		path := prefix + name
		if attr.IsRequired() {
			out[path] = true
		}
		if nested, ok := nestedAttributes(attr); ok {
			requiredPaths(nested, path+".", out)
		}
	}
}

// TestManifestsMatchTheProviderSchema checks every manifest against the schema of its resource, so
// that a renderer that follows a manifest writes configuration that the provider accepts.
func TestManifestsMatchTheProviderSchema(t *testing.T) {
	schemas := resourceSchemas(t)
	paths, err := filepath.Glob(filepath.Join("..", "..", "manifests", "*.json"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("no manifests found: %v", err)
	}
	for _, path := range paths {
		name := strings.TrimSuffix(filepath.Base(path), ".json")
		t.Run(name, func(t *testing.T) {
			data, ok := manifests.Get(name)
			if !ok {
				t.Fatalf("manifests.Get(%q) finds no manifest: the file is not embedded", name)
			}
			disk, err := os.ReadFile(path)
			if err != nil || string(disk) != string(data) {
				t.Fatalf("the embedded manifest differs from %s", path)
			}
			var m manifestFile
			if err := json.Unmarshal(data, &m); err != nil {
				t.Fatal(err)
			}
			if m.Target.Type != "resource" || m.Target.Name != "coralogix_"+name {
				t.Fatalf("the manifest targets %+v, want the resource coralogix_%s", m.Target, name)
			}
			schema, ok := schemas[m.Target.Name]
			if !ok {
				t.Fatalf("the provider has no framework resource %s", m.Target.Name)
			}
			shown := map[string]bool{}
			for _, f := range m.Fields {
				if f.Target == "" {
					continue
				}
				shown[strings.NewReplacer("[]", "", "{}", "").Replace(f.Target)] = true
				checkShownField(t, schema, f.Path, f.Target, f.Collection, f.Default, f.Secret != nil)
				checkEnumSpellings(t, schema, f.Path, f.Target, f.Enum)
			}
			// A required attribute that the manifest does not show gives a configuration that the
			// provider rejects.
			required := map[string]bool{}
			requiredPaths(schema.Attributes, "", required)
			for path := range required {
				if !shown[path] {
					t.Errorf("the schema requires %s, and the manifest shows no field for it", path)
				}
			}
		})
	}
}

func checkShownField(t *testing.T, schema resourceschema.Schema, apiPath, target, collection string, def json.RawMessage, secret bool) {
	t.Helper()
	attr, ok := attributeAt(schema.Attributes, target)
	if !ok {
		t.Errorf("%s: the schema has no attribute %s", apiPath, target)
		return
	}
	if isComputedOnly(attr) {
		t.Errorf("%s: %s is computed-only, so a configuration cannot set it", apiPath, target)
	}
	switch collection {
	case "set":
		if _, isSet := attr.(resourceschema.SetAttribute); !isSet {
			if _, isSetNested := attr.(resourceschema.SetNestedAttribute); !isSetNested {
				t.Errorf("%s: the manifest says set, and %s is %T", apiPath, target, attr)
			}
		}
	case "list":
		if _, isList := attr.(resourceschema.ListAttribute); !isList {
			if _, isListNested := attr.(resourceschema.ListNestedAttribute); !isListNested {
				t.Errorf("%s: the manifest says list, and %s is %T", apiPath, target, attr)
			}
		}
	}
	if secret && !attr.IsSensitive() {
		t.Errorf("%s: the manifest marks %s as a secret, and the schema does not mark it sensitive", apiPath, target)
	}
	checkDefault(t, apiPath, target, attr, def)
}

// checkDefault checks a static default of the schema against the default of the manifest. The
// manifest can state a default that only a read gives, so an attribute without a schema default
// passes.
func checkDefault(t *testing.T, apiPath, target string, attr resourceschema.Attribute, def json.RawMessage) {
	t.Helper()
	ctx := context.Background()
	switch a := attr.(type) {
	case resourceschema.StringAttribute:
		if a.Default == nil || def == nil {
			return
		}
		var resp defaults.StringResponse
		a.Default.DefaultString(ctx, defaults.StringRequest{}, &resp)
		var got string
		if json.Unmarshal(def, &got) != nil || got != resp.PlanValue.ValueString() {
			t.Errorf("%s: the manifest default %s differs from the schema default %q of %s", apiPath, def, resp.PlanValue.ValueString(), target)
		}
	case resourceschema.BoolAttribute:
		if a.Default == nil || def == nil {
			return
		}
		var resp defaults.BoolResponse
		a.Default.DefaultBool(ctx, defaults.BoolRequest{}, &resp)
		var got bool
		if json.Unmarshal(def, &got) != nil || got != resp.PlanValue.ValueBool() {
			t.Errorf("%s: the manifest default %s differs from the schema default %t of %s", apiPath, def, resp.PlanValue.ValueBool(), target)
		}
	}
}

// checkEnumSpellings runs each enum spelling of the manifest through the validators of the attribute:
// a renderer writes the spelling, so Terraform must accept it. A value that a read shows but a
// configuration rejects belongs in enumRefused.
func checkEnumSpellings(t *testing.T, schema resourceschema.Schema, apiPath, target string, enum map[string]*string) {
	t.Helper()
	attr, ok := attributeAt(schema.Attributes, target)
	if !ok {
		return
	}
	str, ok := attr.(resourceschema.StringAttribute)
	if !ok {
		return
	}
	for api, spelling := range enum {
		if spelling == nil {
			continue
		}
		for _, v := range str.Validators {
			var resp validator.StringResponse
			v.ValidateString(context.Background(), validator.StringRequest{ConfigValue: types.StringValue(*spelling)}, &resp)
			if resp.Diagnostics.HasError() {
				t.Errorf("%s: the manifest spells %s as %q, and a validator of %s rejects it: %s", apiPath, api, *spelling, target, resp.Diagnostics)
			}
		}
	}
}
