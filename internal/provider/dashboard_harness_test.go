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

// The fake dashboards API for the dashboard protocol tests.
// It is not a baseline: the tests that use it assert in code, and no golden file is recorded.

package provider

import (
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
)

const dashboardBasePath = "/dashboards/dashboards/v1"

// dashboardFake is an in-memory backend for dashboards. Like the real API, it gives a dashboard
// without a slug name none: a dashboard made in the UI can still have one.
//
// It keeps the lock beside the dashboard, as the API does. A Create or Replace without isLocked
// leaves the dashboard unlocked, a Get leaves isLocked out of the response of an unlocked dashboard,
// and a Replace or Delete of a dashboard that another user locked fails with 403.
type dashboardFake struct {
	mu         sync.Mutex
	dashboards map[string]map[string]any
	// lockedBy holds the name of the user who locked each locked dashboard.
	lockedBy map[string]string
	// forbidden refuses every Replace and Delete with 403, as for a caller without the permission.
	forbidden bool
	seq       int
	requests  []grRequest
}

// dashboardFakeCaller is the name of the user of the API key that the provider calls with.
const dashboardFakeCaller = "terraform"

func newDashboardHarness(t *testing.T) *grHarness {
	t.Helper()
	f := &dashboardFake{dashboards: map[string]map[string]any{}, lockedBy: map[string]string{}}
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	target, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	original := http.DefaultTransport
	http.DefaultTransport = redirectTransport{target: target, next: original}
	t.Cleanup(func() { http.DefaultTransport = original })
	return newProtocolHarness(t, "coralogix_dashboard", f)
}

func (f *dashboardFake) takeRequests() []grRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := f.requests
	f.requests = nil
	return out
}

// seed stores a dashboard as the Coralogix UI made it.
func (f *dashboardFake) seed(id string, dashboard map[string]any) {
	f.mu.Lock()
	defer f.mu.Unlock()
	stored := maps.Clone(dashboard)
	stored["id"] = id
	f.dashboards[id] = stored
}

// lock locks a dashboard as the named user did in the UI. An empty name unlocks it.
func (f *dashboardFake) lock(id, user string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if user == "" {
		delete(f.lockedBy, id)
		return
	}
	f.lockedBy[id] = user
}

// setLock applies the isLocked of a Create or Replace request: the caller holds a lock it sets, and
// a request without the field unlocks the dashboard.
func (f *dashboardFake) setLock(id string, in map[string]any) {
	if locked, _ := in["isLocked"].(bool); locked {
		f.lockedBy[id] = dashboardFakeCaller
		return
	}
	delete(f.lockedBy, id)
}

// lockedByOther reports whether a user other than the caller holds the lock of a dashboard.
func (f *dashboardFake) lockedByOther(id string) bool {
	user, locked := f.lockedBy[id]
	return f.forbidden || locked && user != dashboardFakeCaller
}

func (f *dashboardFake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	raw, _ := io.ReadAll(r.Body)
	rec := grRequest{Method: r.Method, Path: r.URL.Path}
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &rec.Body)
	}
	status, body := f.handle(r.Method, r.URL.Path, rec.Body)
	rec.Status = status
	if !strings.HasSuffix(r.URL.Path, "/dashboards/check/v1") {
		f.requests = append(f.requests, rec)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func (f *dashboardFake) handle(method, path string, body any) (int, any) {
	if strings.HasSuffix(path, "/dashboards/check/v1") {
		return http.StatusOK, map[string]any{}
	}
	_, rest, ok := strings.Cut(path, dashboardBasePath)
	if !ok {
		return grFail(http.StatusNotFound, "Not Found")
	}
	id := strings.TrimPrefix(rest, "/")
	in, _ := body.(map[string]any)
	dashboard, _ := in["dashboard"].(map[string]any)
	switch {
	case method == http.MethodPost && rest == "":
		f.seq++
		id = fmt.Sprintf("dashboard%012d", f.seq)
		f.dashboards[id] = f.record(id, dashboard)
		f.setLock(id, in)
		return http.StatusOK, map[string]any{"dashboardId": id}
	case method == http.MethodPut && rest == "":
		id, _ = dashboard["id"].(string)
		if _, found := f.dashboards[id]; !found {
			return grFail(http.StatusNotFound, "dashboard not found")
		}
		if f.lockedByOther(id) {
			return grFail(http.StatusForbidden, "permission denied")
		}
		f.dashboards[id] = f.record(id, dashboard)
		f.setLock(id, in)
		return http.StatusOK, map[string]any{}
	case method == http.MethodGet && id != "":
		return f.get(id)
	case method == http.MethodDelete && id != "":
		return f.delete(id)
	}
	return grFail(http.StatusMethodNotAllowed, "unsupported "+method+" "+path)
}

func (f *dashboardFake) get(id string) (int, any) {
	d, found := f.dashboards[id]
	if !found {
		return grFail(http.StatusNotFound, "dashboard not found")
	}
	out := map[string]any{"dashboard": d, "permissions": map[string]any{
		"canRead": true, "canReadAccessPolicy": true, "canUpdate": true, "canUpdateAccessPolicy": true,
	}}
	if user, locked := f.lockedBy[id]; locked {
		out["isLocked"] = true
		out["lockerName"] = user
	}
	return http.StatusOK, out
}

func (f *dashboardFake) delete(id string) (int, any) {
	if _, found := f.dashboards[id]; !found {
		return grFail(http.StatusNotFound, "dashboard not found")
	}
	if f.lockedByOther(id) {
		return grFail(http.StatusForbidden, "permission denied")
	}
	delete(f.dashboards, id)
	delete(f.lockedBy, id)
	return http.StatusOK, map[string]any{}
}

// record stores the dashboard of a request. Dashboard ids have 21 characters.
func (f *dashboardFake) record(id string, dashboard map[string]any) map[string]any {
	out := maps.Clone(dashboard)
	out["id"] = id
	return out
}
