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

// Package manifests holds the manifests of the generated resources. A manifest says how the
// provider shows each API field of a resource: its name, its enum spellings, its defaults, and why
// a field is left out. A tool that renders configuration from API data reads it, so that its output
// agrees with the provider.
//
// The files are written by tfgen (tools/iac-codegen) when it generates a resource. Do not edit them.
// A resource whose shape the format cannot describe has no file.
//
// The package imports nothing else, so a consumer compiles no provider code.
package manifests

import (
	"embed"
	"strings"
)

//go:embed *.json
var files embed.FS

// Get returns the manifest of a resource. The name is the type name of the resource, with or
// without the provider prefix: "quota_allocation_rule_set" and "coralogix_quota_allocation_rule_set"
// are the same resource. The second result is false when the resource has no manifest.
func Get(name string) ([]byte, bool) {
	data, err := files.ReadFile(strings.TrimPrefix(name, "coralogix_") + ".json")
	if err != nil {
		return nil, false
	}
	return data, true
}
