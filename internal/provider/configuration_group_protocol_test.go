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
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
)

const (
	configurationGroupTypeName = "coralogix_configuration_group"
	configurationGroupBasePath = "/fleet-management/configuration-groups/v1"
	configurationGroupID       = "01900000-0000-7000-8000-000000000001"
)

// configurationGroupFake is an in-memory backend for one configuration group. Like the public
// gateway, it writes every map that has no items as {}, also one that no request ever set.
type configurationGroupFake struct {
	mu       sync.Mutex
	group    map[string]any
	requests []grRequest
}

func newConfigurationGroupHarness(t *testing.T) *grHarness {
	t.Helper()
	f := &configurationGroupFake{}
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	target, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	original := http.DefaultTransport
	http.DefaultTransport = redirectTransport{target: target, next: original}
	t.Cleanup(func() { http.DefaultTransport = original })
	return newProtocolHarness(t, configurationGroupTypeName, f)
}

func (f *configurationGroupFake) takeRequests() []grRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := f.requests
	f.requests = nil
	return out
}

func (f *configurationGroupFake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	raw, _ := io.ReadAll(r.Body)
	rec := grRequest{Method: r.Method, Path: r.URL.Path}
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &rec.Body)
	}
	in, _ := rec.Body.(map[string]any)
	_, id, known := strings.Cut(r.URL.Path, configurationGroupBasePath)
	status, body := http.StatusOK, any(nil)
	switch {
	case known && r.Method == http.MethodPost && id == "":
		f.store(in)
		body = f.group
	case known && r.Method == http.MethodPatch && id == "/"+configurationGroupID && f.group != nil:
		f.store(in)
		body = f.group
	case known && r.Method == http.MethodGet && id == "/"+configurationGroupID && f.group != nil:
		body = f.group
	default:
		status, body = grFail(http.StatusNotFound, "Not Found")
	}
	rec.Status = status
	f.requests = append(f.requests, rec)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

// store keeps the fields of a request and adds what the server sets.
func (f *configurationGroupFake) store(in map[string]any) {
	if f.group == nil {
		f.group = map[string]any{"id": configurationGroupID, "archived": false, "priorityOrder": 0, "tags": []any{}}
	}
	for name, value := range in {
		f.group[name] = value
	}
	family := f.group["family"].(map[string]any)
	family["id"], family["version"], family["sources"] = "01900000-0000-7000-8000-000000000002", "1", []any{}
	if family["active"] == nil {
		family["active"] = false
	}
	if preset, ok := family["preset"].(map[string]any); ok {
		preset["collectorVersion"], preset["integrationVersion"] = "0.160.0", "0.9.0"
		preset["remoteConfigurations"] = []any{}
		printEmptyMap(preset, "metadata")
	}
	if raw, ok := family["raw"].(map[string]any); ok {
		printEmptyMap(raw, "metadata")
		for _, item := range raw["remoteConfigurations"].([]any) {
			remote := item.(map[string]any)
			remote["id"], remote["hash"] = "01900000-0000-7000-8000-000000000003", "hash"
			if selector, ok := remote["agentSelector"].(map[string]any); ok {
				printEmptyMap(selector, "attributes")
			}
		}
	}
}

func printEmptyMap(object map[string]any, name string) {
	if object[name] == nil {
		object[name] = map[string]any{}
	}
}

// presetGroup is a config whose only map is family.preset.metadata, left out unless metadata is set.
func presetGroup(metadata any) j {
	preset := j{"chart_name": "chart_name_otel_integration", "chart_version": "0.0.353", "observability_features": "{}"}
	if metadata != nil {
		preset["metadata"] = metadata
	}
	return j{"name": "group", "family": j{"preset": preset}}
}

// rawGroup is a config with two maps: family.raw.metadata, and the attributes of the selector of an
// item of a list. Each is left out unless it is set.
func rawGroup(metadata, attributes any) j {
	selector := j{}
	if attributes != nil {
		selector["attributes"] = attributes
	}
	raw := j{"remote_configurations": []any{j{"raw_configuration": "a: 1", "agent_selector": selector}}}
	if metadata != nil {
		raw["metadata"] = metadata
	}
	return j{"name": "group", "family": j{"raw": raw}}
}

// requireNoOpImport imports the only group and fails when cfg plans a change on the import. An
// import has no prior state, so the read alone decides whether an empty map is null or {}.
func requireNoOpImport(t *testing.T, h *grHarness, id string, cfg j) {
	t.Helper()
	state := h.Import("import", id)
	if state.IsNull() {
		t.Fatalf("import failed: %v", h.steps[len(h.steps)-1].ApplyDiags)
	}
	planned, _, diags := h.plan(state, h.config(cfg))
	h.fatalOnError(diags)
	if changes := diffPaths(state, planned); len(changes) != 0 {
		t.Fatalf("the plan after the import changes %v", changes)
	}
}

// The API returns {} for a map that the configuration leaves out.
func TestConfigurationGroupImportOfAnUnsetMapPlansNoChange(t *testing.T) {
	set := j{"team": "platform"}
	for name, cfg := range map[string]j{
		"preset metadata unset":   presetGroup(nil),
		"preset metadata set":     presetGroup(set),
		"raw metadata unset":      rawGroup(nil, set),
		"raw maps set":            rawGroup(set, set),
		"selector attributes too": rawGroup(nil, nil),
	} {
		t.Run(name, func(t *testing.T) {
			h := newConfigurationGroupHarness(t)
			h.Apply("create", h.null(), cfg)
			lastStep(t, h)
			requireNoOpImport(t, h, configurationGroupID, cfg)
		})
	}
}

// A configuration can set a map to {}. Create, a refresh, an update of another attribute, and the
// change from items to {} and to no map keep the form of the configuration.
func TestConfigurationGroupKeepsTheFormOfAnEmptyMap(t *testing.T) {
	set, empty := j{"team": "platform"}, j{}
	configs := map[string]func(m any) j{
		"preset": presetGroup,
		"raw":    func(m any) j { return rawGroup(m, m) },
	}
	for name, config := range configs {
		t.Run(name, func(t *testing.T) {
			h := newConfigurationGroupHarness(t)
			state := h.null()
			for _, step := range []struct {
				name string
				m    any
			}{{"create with {}", empty}, {"set items", set}, {"back to {}", empty}, {"remove", nil}, {"again {}", empty}} {
				state = h.Apply(step.name, state, config(step.m))
				lastStep(t, h)
				state = h.RefreshPlan(step.name+", refresh", state)
				if step := lastStep(t, h); len(step.Drift) != 0 {
					t.Fatalf("%s: the refresh changes %v", step.Step, step.Drift)
				}
			}
			cfg := config(empty)
			cfg["description"] = "changed"
			h.Apply("update another attribute", state, cfg)
			lastStep(t, h)
		})
	}
}
