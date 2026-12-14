// Copyright 2024 Coralogix Ltd.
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

package metrics

import (
	"context"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"sync"
	"unicode"

	ams "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/metrics_data_archive_service"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"

	"github.com/coralogix/terraform-provider-coralogix/internal/provider/generated/archivemetrics"
)

// ArchiveMetricsHooks are the handwritten steps of the generated coralogix_archive_metrics.
// A response with no storage arm of the schema is an error, as in the released resource: the
// generated flatten would read it as an archive without storage. An object field that the schema
// does not know, such as a new storage arm, is an error that names the field.
func ArchiveMetricsHooks() archivemetrics.Hooks {
	return archivemetrics.Hooks{BeforeFlatten: beforeFlattenArchiveMetrics}
}

func beforeFlattenArchiveMetrics(ctx context.Context, v *ams.TenantConfigV2) diag.Diagnostics {
	// disabled is a proto3 bool: a response leaves it out when it is false.
	if v.Disabled == nil {
		v.Disabled = ams.PtrBool(false)
	}
	return requireStorage(ctx, v)
}

func requireStorage(ctx context.Context, v *ams.TenantConfigV2) diag.Diagnostics {
	var diags diag.Diagnostics
	if unknown := unknownObjectFields(ctx, v); len(unknown) > 0 {
		diags.AddError("Error reading coralogix_archive_metrics",
			fmt.Sprintf("the tenant configuration has the storage backend or setting %s, which this provider version does not support; upgrade the provider", strings.Join(unknown, ", ")))
		return diags
	}
	arms := storageArmNames(ctx)
	if !anyArmSet(v, arms) {
		diags.AddError("Error reading coralogix_archive_metrics",
			fmt.Sprintf("the tenant configuration uses an unsupported storage backend; only %s are supported", joinArmNames(arms)))
	}
	return diags
}

// storageArmNames returns the storage arms of the generated schema, in the order of its
// ExactlyOneOf validator. The validator lists the attribute names as "[ibm,s3,gcs]" in its
// description, so a new arm of the API is in the list after regeneration.
func storageArmNames(ctx context.Context) []string {
	for _, validator := range archivemetrics.ConfigValidators() {
		description := validator.Description(ctx)
		open, closing := strings.LastIndex(description, "["), strings.LastIndex(description, "]")
		if open < 0 || closing < open {
			continue
		}
		return strings.FieldsFunc(description[open+1:closing], func(r rune) bool { return r == ',' || r == ' ' })
	}
	return nil
}

// anyArmSet reports whether the response sets at least one of the arms.
func anyArmSet(v any, arms []string) bool {
	value := reflect.ValueOf(v).Elem()
	for i := 0; i < value.NumField(); i++ {
		jsonName, _, _ := strings.Cut(value.Type().Field(i).Tag.Get("json"), ",")
		if jsonName == "" || !slices.Contains(arms, snakeCase(jsonName)) {
			continue
		}
		if field := value.Field(i); field.Kind() == reflect.Pointer && !field.IsNil() {
			return true
		}
	}
	return false
}

// joinArmNames writes the arm names in upper case: "IBM, S3 and GCS".
func joinArmNames(arms []string) string {
	names := make([]string, len(arms))
	for i, arm := range arms {
		names[i] = strings.ToUpper(arm)
	}
	if len(names) < 2 {
		return strings.Join(names, "")
	}
	return strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
}

var (
	schemaAttributesOnce sync.Once
	schemaAttributes     map[string]bool
)

// archiveMetricsAttributeNames returns the attribute names of the generated schema.
func archiveMetricsAttributeNames(ctx context.Context) map[string]bool {
	schemaAttributesOnce.Do(func() {
		var resp resource.SchemaResponse
		archivemetrics.NewResource(archivemetrics.Hooks{}).Schema(ctx, resource.SchemaRequest{}, &resp)
		schemaAttributes = map[string]bool{}
		for name := range resp.Schema.Attributes {
			schemaAttributes[name] = true
		}
	})
	return schemaAttributes
}

// unknownObjectFields returns, sorted, the names of the object fields of the response that are
// set and that the generated schema has no attribute for. A new storage arm of the SDK is one of
// them. The generated flatten would drop it and show an archive without storage.
func unknownObjectFields(ctx context.Context, v any) []string {
	known := archiveMetricsAttributeNames(ctx)
	value := reflect.ValueOf(v).Elem()
	var unknown []string
	for i := 0; i < value.NumField(); i++ {
		field := value.Type().Field(i)
		jsonName, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		isObject := field.Type.Kind() == reflect.Pointer && field.Type.Elem().Kind() == reflect.Struct
		if jsonName == "" || !isObject || value.Field(i).IsNil() {
			continue
		}
		if !known[snakeCase(jsonName)] {
			unknown = append(unknown, jsonName)
		}
	}
	slices.Sort(unknown)
	return unknown
}

// snakeCase turns a camelCase JSON name into the snake_case attribute name.
func snakeCase(name string) string {
	var b strings.Builder
	for i, r := range name {
		if unicode.IsUpper(r) && i > 0 {
			b.WriteByte('_')
		}
		b.WriteRune(unicode.ToLower(r))
	}
	return b.String()
}

// NewArchiveMetricsResource returns the generated coralogix_archive_metrics.
func NewArchiveMetricsResource() resource.Resource {
	return archivemetrics.NewResource(ArchiveMetricsHooks())
}

// NewArchiveMetricsDataSource returns coralogix_archive_metrics, the generated data source of the
// resource. It reads the one metrics archive of the company and takes no input.
func NewArchiveMetricsDataSource() datasource.DataSource {
	return archivemetrics.NewDataSource(ArchiveMetricsHooks())
}
