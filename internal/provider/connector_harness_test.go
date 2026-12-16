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

// The fake connectors API for the connector protocol tests.
// It is not a baseline: the tests that use it assert in code, and no golden file is recorded.

package provider

import (
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"
)

const (
	connectorTypeName = "coralogix_connector"
	connectorBasePath = "/notifications/notification-center/v1/connectors"
)

// connectorFake is an in-memory backend for connectors. Like the real API, it returns every
// stored value on a read, including a template or a field value that a client sent as a secret.
type connectorFake struct {
	mu         sync.Mutex
	connectors map[string]map[string]any
	seq        int
	requests   []grRequest
}

func newConnectorFake(t *testing.T) *connectorFake {
	t.Helper()
	f := &connectorFake{connectors: map[string]map[string]any{}}
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	target, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	original := http.DefaultTransport
	http.DefaultTransport = redirectTransport{target: target, next: original}
	t.Cleanup(func() { http.DefaultTransport = original })
	return f
}

func newConnectorHarness(t *testing.T) *grHarness {
	h, _ := newConnectorHarnessWithFake(t)
	return h
}

func newConnectorHarnessWithFake(t *testing.T) (*grHarness, *connectorFake) {
	f := newConnectorFake(t)
	return newProtocolHarness(t, connectorTypeName, f), f
}

func (f *connectorFake) takeRequests() []grRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := f.requests
	f.requests = nil
	return out
}

func (f *connectorFake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	raw, _ := io.ReadAll(r.Body)
	rec := grRequest{Method: r.Method, Path: r.URL.Path}
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &rec.Body)
	}
	status, body := f.handle(r.Method, r.URL.Path, r.URL.Query(), rec.Body)
	rec.Status = status
	f.requests = append(f.requests, rec)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

// The update routes. The API has both: the deprecated PUT /connectors with the connector wrapped
// in the body, and PATCH /connectors/{id} with an update mask, an unwrapped body, and an unwrapped
// response. The generated resource uses whichever one the pinned SDK has.
func (f *connectorFake) handle(method, path string, query url.Values, body any) (int, any) {
	_, rest, ok := strings.Cut(path, connectorBasePath)
	if !ok {
		return grFail(http.StatusNotFound, "Not Found")
	}
	id := strings.TrimPrefix(rest, "/")
	in, _ := body.(map[string]any)
	connector, _ := in["connector"].(map[string]any)
	switch {
	case method == http.MethodPost && rest == "":
		f.seq++
		stored := maps.Clone(connector)
		if _, set := stored["id"]; !set {
			stored["id"] = "connector-" + strconv.Itoa(f.seq)
		}
		f.connectors[stored["id"].(string)] = stored
		return http.StatusOK, map[string]any{"connector": stored}
	case method == http.MethodPut && rest == "":
		id, _ = connector["id"].(string)
		if _, found := f.connectors[id]; !found {
			return grFail(http.StatusNotFound, "connector not found")
		}
		f.connectors[id] = maps.Clone(connector)
		return http.StatusOK, map[string]any{"connector": f.connectors[id]}
	case method == http.MethodPatch && id != "":
		return f.patch(id, query, in)
	case method == http.MethodGet && id != "":
		if c, found := f.connectors[id]; found {
			return http.StatusOK, map[string]any{"connector": c}
		}
		return grFail(http.StatusNotFound, "connector not found")
	case method == http.MethodDelete && id != "":
		delete(f.connectors, id)
		return http.StatusOK, map[string]any{}
	}
	return grFail(http.StatusMethodNotAllowed, "unsupported "+method+" "+path)
}

// connectorPatchFields are the fields that the update mask of the API accepts.
var connectorPatchFields = map[string]bool{
	"name": true, "description": true, "connectorConfig": true, "configOverrides": true, "allowDestinationOverrides": true,
}

// patch changes only the fields that the mask names, as the API does. A named field that the body
// leaves out is cleared. A path can be dotted (connectorConfig.fields).
func (f *connectorFake) patch(id string, query url.Values, body map[string]any) (int, any) {
	stored, found := f.connectors[id]
	if !found {
		return grFail(http.StatusNotFound, "connector not found")
	}
	mask := query.Get("updateMask")
	if mask == "" {
		mask = query.Get("update_mask")
	}
	if mask == "" || mask == "*" {
		return grFail(http.StatusBadRequest, "update_mask must name the fields to update")
	}
	next, _ := cloneJSON(stored).(map[string]any)
	for _, p := range strings.Split(mask, ",") {
		keys := strings.Split(p, ".")
		if !connectorPatchFields[keys[0]] {
			return grFail(http.StatusBadRequest, "update_mask: unknown field "+p)
		}
		value, set := jsonPathValue(body, keys)
		setJSONPath(next, keys, cloneJSON(value), set)
	}
	f.connectors[id] = next
	return http.StatusOK, next
}

func jsonPathValue(m map[string]any, keys []string) (any, bool) {
	for _, k := range keys[:len(keys)-1] {
		m, _ = m[k].(map[string]any)
	}
	v, set := m[keys[len(keys)-1]]
	return v, set
}

// setJSONPath sets the value at the path, or deletes it when set is false.
func setJSONPath(m map[string]any, keys []string, value any, set bool) {
	for _, k := range keys[:len(keys)-1] {
		child, ok := m[k].(map[string]any)
		if !ok {
			if !set {
				return
			}
			child = map[string]any{}
			m[k] = child
		}
		m = child
	}
	if set {
		m[keys[len(keys)-1]] = value
	} else {
		delete(m, keys[len(keys)-1])
	}
}

// storedOverrideTemplates returns the templates that the fake API holds for the connector.
func (f *connectorFake) storedOverrideTemplates(id string) map[string]string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return overrideTemplates(f.connectors[id])
}

// sentOverrideTemplates returns the templates of the last write request, keyed by
// "<API entity type>.<field name>".
func sentOverrideTemplates(t *testing.T, requests []grRequest) map[string]string {
	t.Helper()
	for i := len(requests) - 1; i >= 0; i-- {
		r := requests[i]
		body, _ := r.Body.(map[string]any)
		switch r.Method {
		case http.MethodPost, http.MethodPut:
			connector, _ := body["connector"].(map[string]any)
			return overrideTemplates(connector)
		case http.MethodPatch:
			return overrideTemplates(body)
		}
	}
	t.Fatalf("no write request in %v", requests)
	return nil
}

func overrideTemplates(connector map[string]any) map[string]string {
	overrides, _ := connector["configOverrides"].([]any)
	out := map[string]string{}
	for _, o := range overrides {
		override, _ := o.(map[string]any)
		fields, _ := override["fields"].([]any)
		for _, f := range fields {
			field, _ := f.(map[string]any)
			template, _ := field["template"].(string)
			out[override["entityType"].(string)+"."+field["fieldName"].(string)] = template
		}
	}
	return out
}
