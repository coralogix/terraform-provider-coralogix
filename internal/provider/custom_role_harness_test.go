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

// The fake custom role API and the protocol tests of coralogix_custom_role for a role without
// permissions of its own.

package provider

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"
)

const (
	customRoleTypeName = "coralogix_custom_role"
	customRolePath     = "/aaa/custom-roles/v1"
)

// customRoleFake follows the custom role API and its gateway:
//   - Create is a PUT of the collection. Omitting permissions creates a role without permissions.
//   - Update is a POST of the role. An omitted newPermissions keeps the permissions. A
//     newPermissions object without permissions removes every permission.
//   - Get wraps the role and, as the gateway emits default values, returns "permissions": [] for a
//     role without permissions.
type customRoleFake struct {
	mu       sync.Mutex
	requests []grRequest
	nextID   int64
	roles    map[int64]map[string]any
}

func newCustomRoleFake(t *testing.T) *customRoleFake {
	t.Helper()
	f := &customRoleFake{nextID: 100, roles: map[int64]map[string]any{}}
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

func (f *customRoleFake) takeRequests() []grRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := f.requests
	f.requests = nil
	return out
}

// seed stores a role that was created outside Terraform and returns its id.
func (f *customRoleFake) seed(name string, permissions []string) int64 {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.store(j{"name": name, "description": "example description", "parentRoleName": "Standard User"}, permissions)
}

func (f *customRoleFake) store(role map[string]any, permissions []string) int64 {
	f.nextID++
	role["roleId"] = f.nextID
	role["permissions"] = toAnySlice(permissions)
	f.roles[f.nextID] = role
	return f.nextID
}

func toAnySlice(in []string) []any {
	out := make([]any, 0, len(in))
	for _, s := range in {
		out = append(out, s)
	}
	return out
}

func stringsOf(v any) []string {
	list, _ := v.([]any)
	out := make([]string, 0, len(list))
	for _, e := range list {
		s, _ := e.(string)
		out = append(out, s)
	}
	return out
}

func (f *customRoleFake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	raw, _ := io.ReadAll(r.Body)
	rec := grRequest{Method: r.Method}
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &rec.Body)
	}
	// The client sends the path under a gateway prefix.
	path := r.URL.Path
	if i := strings.Index(path, customRolePath); i >= 0 {
		path = path[i:]
	}
	rec.Path = path
	status, body := f.handle(r.Method, path, rec.Body)
	rec.Status = status
	f.requests = append(f.requests, rec)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func (f *customRoleFake) handle(method, path string, body any) (int, any) {
	in, _ := body.(map[string]any)
	if method == http.MethodPut && path == customRolePath {
		role := j{}
		for _, k := range []string{"name", "description", "parentRoleName"} {
			role[k] = in[k]
		}
		id := f.store(role, stringsOf(in["permissions"]))
		return http.StatusOK, j{"id": id}
	}
	id, err := strconv.ParseInt(strings.TrimPrefix(path, customRolePath+"/"), 10, 64)
	role, found := f.roles[id]
	if err != nil || !strings.HasPrefix(path, customRolePath+"/") || !found {
		return grFail(http.StatusNotFound, "role not found")
	}
	switch method {
	case http.MethodGet:
		return http.StatusOK, j{"role": role}
	case http.MethodPost:
		if v, ok := in["newName"]; ok {
			role["name"] = v
		}
		if v, ok := in["newDescription"]; ok {
			role["description"] = v
		}
		if v, ok := in["newPermissions"]; ok {
			wrapper, _ := v.(map[string]any)
			role["permissions"] = toAnySlice(stringsOf(wrapper["permissions"]))
		}
		return http.StatusOK, j{}
	case http.MethodDelete:
		delete(f.roles, id)
		return http.StatusOK, j{}
	}
	return grFail(http.StatusMethodNotAllowed, "unsupported "+method+" "+path)
}

func customRoleConfig(permissions []any) j {
	return j{
		"name":        "example-role",
		"description": "example description",
		"parent_role": "Standard User",
		"permissions": permissions,
	}
}

func requireSetAttr(t *testing.T, state any, attr string, want []string) {
	t.Helper()
	got, ok := attrOf(t, state, attr).([]any)
	if !ok {
		t.Fatalf("%s = %v, want a known set", attr, attrOf(t, state, attr))
	}
	if len(got) != len(want) {
		t.Fatalf("%s = %v, want %v", attr, got, want)
	}
	have := map[string]bool{}
	for _, e := range got {
		s, _ := e.(string)
		have[s] = true
	}
	for _, w := range want {
		if !have[w] {
			t.Fatalf("%s = %v, want %v", attr, got, want)
		}
	}
}

// A config with permissions = [] passes validation.
func TestCustomRoleEmptyPermissionsValidates(t *testing.T) {
	h := newProtocolHarness(t, customRoleTypeName, newCustomRoleFake(t))
	h.Validate("empty permissions", customRoleConfig(l{}))
	if step := h.steps[len(h.steps)-1]; len(step.ValidateDiags) != 0 {
		t.Fatalf("validation failed: %v", step.ValidateDiags)
	}
}

// Create with permissions = [] sends no permissions, stores an empty set, and plans no change.
func TestCustomRoleCreateWithoutPermissions(t *testing.T) {
	fake := newCustomRoleFake(t)
	h := newProtocolHarness(t, customRoleTypeName, fake)

	state := h.Apply("create", h.null(), customRoleConfig(l{}))
	step := lastStep(t, h)
	if len(step.Requests) != 2 || step.Requests[0].Method != http.MethodPut || step.Requests[1].Method != http.MethodGet {
		t.Fatalf("requests = %v, want PUT then GET", requestPaths(step.Requests))
	}
	body, _ := step.Requests[0].Body.(map[string]any)
	if perms, found := body["permissions"]; found && len(stringsOf(perms)) != 0 {
		t.Fatalf("create sent permissions %v", perms)
	}
	requireSetAttr(t, toJSON(state), "permissions", nil)

	// The gateway returns "permissions": [] on the read, and the next plan is empty.
	state = h.RefreshPlan("refresh", state)
	if step := lastStep(t, h); len(step.Drift) != 0 {
		t.Fatalf("drift %v", step.Drift)
	}
	requireSetAttr(t, toJSON(state), "permissions", nil)
	h.Apply("plan again", state, customRoleConfig(l{}))
	requireNoChange(t, h)
}

// Update to permissions = [] sends newPermissions as an object. A missing newPermissions would keep
// the old permissions.
func TestCustomRoleUpdateToNoPermissions(t *testing.T) {
	fake := newCustomRoleFake(t)
	h := newProtocolHarness(t, customRoleTypeName, fake)

	state := h.Apply("create", h.null(), customRoleConfig(l{"example.permission:Read"}))
	lastStep(t, h)

	state = h.Apply("remove every permission", state, customRoleConfig(l{}))
	step := lastStep(t, h)
	var update *grRequest
	for i := range step.Requests {
		if step.Requests[i].Method == http.MethodPost {
			update = &step.Requests[i]
		}
	}
	if update == nil {
		t.Fatalf("no update request: %v", requestPaths(step.Requests))
	}
	body, _ := update.Body.(map[string]any)
	wrapper, found := body["newPermissions"]
	if !found {
		t.Fatalf("update sent no newPermissions, so the API keeps the old permissions: %v", update.Body)
	}
	obj, ok := wrapper.(map[string]any)
	if !ok || len(stringsOf(obj["permissions"])) != 0 {
		t.Fatalf("newPermissions = %v, want an object without permissions", wrapper)
	}
	for _, role := range fake.roles {
		if got := stringsOf(role["permissions"]); len(got) != 0 {
			t.Fatalf("the API still holds permissions %v", got)
		}
	}
	requireSetAttr(t, toJSON(state), "permissions", nil)
	h.Apply("plan again", state, customRoleConfig(l{}))
	requireNoChange(t, h)
}

// An update with permissions that stay the same sends the same list.
func TestCustomRoleUpdateKeepsPermissions(t *testing.T) {
	fake := newCustomRoleFake(t)
	h := newProtocolHarness(t, customRoleTypeName, fake)

	permissions := l{"example.permission:Read", "example.permission:Write"}
	state := h.Apply("create", h.null(), customRoleConfig(permissions))
	lastStep(t, h)

	cfg := customRoleConfig(permissions)
	cfg["description"] = "changed description"
	state = h.Apply("change the description", state, cfg)
	step := lastStep(t, h)
	var update *grRequest
	for i := range step.Requests {
		if step.Requests[i].Method == http.MethodPost {
			update = &step.Requests[i]
		}
	}
	if update == nil {
		t.Fatalf("no update request: %v", requestPaths(step.Requests))
	}
	body, _ := update.Body.(map[string]any)
	obj, _ := body["newPermissions"].(map[string]any)
	got := stringsOf(obj["permissions"])
	if len(got) != 2 {
		t.Fatalf("newPermissions = %v, want the two permissions", body["newPermissions"])
	}
	requireSetAttr(t, toJSON(state), "permissions", []string{"example.permission:Read", "example.permission:Write"})
}

// A role without permissions that was made outside Terraform imports with an empty set.
func TestCustomRoleImportWithoutPermissions(t *testing.T) {
	fake := newCustomRoleFake(t)
	id := fake.seed("example-role", nil)
	h := newProtocolHarness(t, customRoleTypeName, fake)

	state := h.Import("import", strconv.FormatInt(id, 10))
	if step := h.steps[len(h.steps)-1]; len(step.ApplyDiags) != 0 {
		t.Fatalf("import: %v", step.ApplyDiags)
	}
	requireSetAttr(t, toJSON(state), "permissions", nil)
	h.Apply("plan the config", state, customRoleConfig(l{}))
	requireNoChange(t, h)
}
