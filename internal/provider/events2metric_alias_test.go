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

const e2mBasePath = "/events2metrics/events2metrics/v2"

// e2mFake is an in-memory backend for events2metrics. Like the real API, it drops a field that a
// write leaves out.
type e2mFake struct {
	mu       sync.Mutex
	items    map[string]map[string]any
	seq      int
	requests []grRequest
}

func newE2MHarness(t *testing.T) *grHarness {
	t.Helper()
	f := &e2mFake{items: map[string]map[string]any{}}
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	target, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	original := http.DefaultTransport
	http.DefaultTransport = redirectTransport{target: target, next: original}
	t.Cleanup(func() { http.DefaultTransport = original })
	return newProtocolHarness(t, "coralogix_events2metric", f)
}

func (f *e2mFake) takeRequests() []grRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := f.requests
	f.requests = nil
	return out
}

func (f *e2mFake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	raw, _ := io.ReadAll(r.Body)
	rec := grRequest{Method: r.Method, Path: r.URL.Path}
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &rec.Body)
	}
	status, body := f.handle(r.Method, r.URL.Path, rec.Body)
	rec.Status = status
	f.requests = append(f.requests, rec)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func (f *e2mFake) handle(method, path string, body any) (int, any) {
	_, rest, ok := strings.Cut(path, e2mBasePath)
	if !ok {
		return grFail(http.StatusNotFound, "Not Found")
	}
	id := strings.TrimPrefix(rest, "/")
	in, _ := body.(map[string]any)
	switch {
	case method == http.MethodPost && rest == "":
		f.seq++
		id = fmt.Sprintf("00000000-0000-4000-8000-%012d", f.seq)
		f.items[id] = f.record(id, in)
		return http.StatusOK, map[string]any{"e2m": f.items[id]}
	case method == http.MethodPut && rest == "":
		id, _ = in["id"].(string)
		if _, found := f.items[id]; !found {
			return grFail(http.StatusNotFound, "e2m not found")
		}
		f.items[id] = f.record(id, in)
		return http.StatusOK, map[string]any{"e2m": f.items[id]}
	case method == http.MethodGet && id != "":
		if item, found := f.items[id]; found {
			return http.StatusOK, map[string]any{"e2m": item}
		}
		return grFail(http.StatusNotFound, "e2m not found")
	case method == http.MethodDelete && id != "":
		delete(f.items, id)
		return http.StatusOK, map[string]any{"id": id}
	}
	return grFail(http.StatusMethodNotAllowed, "unsupported "+method+" "+path)
}

func (f *e2mFake) record(id string, in map[string]any) map[string]any {
	out := maps.Clone(in)
	out["id"] = id
	if logs, ok := out["logsQuery"].(map[string]any); ok {
		out["type"] = "E2M_TYPE_LOGS2METRICS"
		// The API stores "" for an omitted lucene query.
		if _, found := logs["lucene"]; !found {
			logs = maps.Clone(logs)
			logs["lucene"] = ""
			out["logsQuery"] = logs
		}
	}
	return out
}

// The alias of a logs query can be set, changed, and removed. A removed alias is not sent, so the
// API clears it.
func TestEvents2MetricLogsQueryAlias(t *testing.T) {
	h := newE2MHarness(t)
	config := func(logs j) j { return j{"name": "e2m_alias", "logs_query": logs} }

	state := h.Apply("create with an alias", h.null(), config(j{"alias": "errors", "lucene": "error"}))
	lastStep(t, h)
	if got := attrOf(t, toJSON(state), "logs_query", "alias"); got != "errors" {
		t.Fatalf("alias = %v, want errors", got)
	}

	state = h.Apply("change the alias", state, config(j{"alias": "warnings", "lucene": "error"}))
	lastStep(t, h)
	if got := attrOf(t, toJSON(state), "logs_query", "alias"); got != "warnings" {
		t.Fatalf("alias = %v, want warnings", got)
	}

	state = h.Apply("remove the alias", state, config(j{"lucene": "error"}))
	step := lastStep(t, h)
	for _, request := range step.Requests {
		if raw, _ := json.Marshal(request.Body); strings.Contains(string(raw), `"alias"`) {
			t.Fatalf("the update sent an alias: %s", raw)
		}
	}
	if got := attrOf(t, toJSON(state), "logs_query", "alias"); got != nil {
		t.Fatalf("alias = %v, want null", got)
	}

	id, _ := attrOf(t, toJSON(state), "id").(string)
	h.api.(*e2mFake).mu.Lock()
	h.api.(*e2mFake).items[id]["logsQuery"].(map[string]any)["alias"] = "from the UI"
	h.api.(*e2mFake).mu.Unlock()
	imported := h.Import("import", id)
	if got := attrOf(t, toJSON(imported), "logs_query", "alias"); got != "from the UI" {
		t.Fatalf("imported alias = %v", got)
	}

	if diags := h.validate(h.config(config(j{"alias": ""}))); !hasError(diags) {
		t.Fatal("an empty alias passes validation")
	}
}
