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

// The fake archive APIs for the protocol tests of coralogix_archive_metrics and
// coralogix_archive_logs. The company has one archive of each, so each fake holds one record.

package provider

import (
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync"
	"testing"
)

const (
	archiveMetricsPath = "/metrics/data-setup/v1"
	archiveLogsPath    = "/logs/data-setup/v2"
)

// archiveFake serves both archive APIs: the metrics archive and the logs target.
type archiveFake struct {
	mu       sync.Mutex
	requests []grRequest
	// metrics is the stored tenant config of the metrics archive, or nil.
	metrics map[string]any
	// metricsDisabled is the switch of the enable and disable calls.
	metricsDisabled bool
	// configureEnables makes ConfigureTenant enable the archive, a side effect that the resource
	// must undo when the plan keeps it disabled.
	configureEnables bool
	// logs is the stored logs target, or nil.
	logs map[string]any
}

func newArchiveFake(t *testing.T) *archiveFake {
	t.Helper()
	f := &archiveFake{}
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

func (f *archiveFake) takeRequests() []grRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := f.requests
	f.requests = nil
	return out
}

func (f *archiveFake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	raw, _ := io.ReadAll(r.Body)
	rec := grRequest{Method: r.Method, Path: r.URL.Path}
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &rec.Body)
	}
	// The clients send the paths under a gateway prefix such as /mgmt/openapi/5.
	path := r.URL.Path
	for _, base := range []string{archiveMetricsPath, archiveLogsPath} {
		if i := strings.Index(path, base); i >= 0 {
			path = path[i:]
		}
	}
	rec.Path = path
	status, body := f.handle(r.Method, path, rec.Body)
	rec.Status = status
	f.requests = append(f.requests, rec)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func (f *archiveFake) handle(method, path string, body any) (int, any) {
	in, _ := body.(map[string]any)
	if strings.HasPrefix(path, archiveLogsPath) {
		return f.handleLogs(method, path, in)
	}
	return f.handleMetrics(method, path, in)
}

func (f *archiveFake) handleMetrics(method, path string, in map[string]any) (int, any) {
	switch {
	case method == http.MethodPost && path == archiveMetricsPath:
		// ConfigureTenant replaces the storage and the retention policy.
		f.metrics = map[string]any{"tenantId": float64(42), "prefix": "cx_metrics/"}
		for _, k := range []string{"s3", "ibm", "gcs", "retentionPolicy"} {
			if v, ok := in[k]; ok {
				f.metrics[k] = v
			}
		}
		if f.configureEnables {
			f.metricsDisabled = false
		}
		return http.StatusOK, map[string]any{}
	case method == http.MethodGet && path == archiveMetricsPath:
		if f.metrics == nil {
			return grFail(http.StatusNotFound, "tenant config not found")
		}
		out := maps.Clone(f.metrics)
		// A proto3 bool that is false is left out of the response.
		if f.metricsDisabled {
			out["disabled"] = true
		}
		return http.StatusOK, map[string]any{"tenantConfig": out}
	case method == http.MethodPost && path == archiveMetricsPath+"/disable":
		f.metricsDisabled = true
		return http.StatusOK, map[string]any{}
	case method == http.MethodPost && path == archiveMetricsPath+"/enable":
		f.metricsDisabled = false
		return http.StatusOK, map[string]any{}
	}
	return grFail(http.StatusMethodNotAllowed, "unsupported "+method+" "+path)
}

func (f *archiveFake) handleLogs(method, path string, in map[string]any) (int, any) {
	switch {
	case method == http.MethodPost && path == archiveLogsPath:
		// SetTarget replaces the target: a role that the request leaves out is removed.
		s3, _ := in["s3"].(map[string]any)
		s3 = maps.Clone(s3)
		if _, ok := s3["region"]; !ok {
			s3["region"] = "eu-west-1"
		}
		active, _ := in["isActive"].(bool)
		f.logs = map[string]any{
			"archiveSpec": map[string]any{
				"archivingFormatId": "format-1", "isActive": active, "format": "TARGET_FORMAT_CX_DATA_V1",
			},
			"s3": s3,
		}
		return http.StatusOK, map[string]any{"target": f.logs}
	case method == http.MethodGet && path == archiveLogsPath:
		if f.logs == nil {
			return grFail(http.StatusNotFound, "target not found")
		}
		return http.StatusOK, map[string]any{"target": f.logs}
	}
	return grFail(http.StatusMethodNotAllowed, "unsupported "+method+" "+path)
}

func requestPaths(requests []grRequest) []string {
	out := make([]string, 0, len(requests))
	for _, r := range requests {
		out = append(out, r.Method+" "+r.Path)
	}
	return out
}

func requirePaths(t *testing.T, step grStep, want ...string) {
	t.Helper()
	if got := requestPaths(step.Requests); !slices.Equal(got, want) {
		t.Fatalf("%s: requests = %v, want %v", step.Step, got, want)
	}
}

func requireNoChange(t *testing.T, h *grHarness) {
	t.Helper()
	step := h.steps[len(h.steps)-1]
	if len(step.PlanDiags) != 0 || len(step.ValidateDiags) != 0 {
		t.Fatalf("%s: diagnostics validate=%v plan=%v", step.Step, step.ValidateDiags, step.PlanDiags)
	}
	if !step.NoChange {
		t.Fatalf("%s: the plan changes the resource: %v", step.Step, step.Plan)
	}
}

var archiveMetricsS3 = j{"bucket": "metrics-bucket", "region": "eu-north-1"}

// disabled can be set at create, changed both ways, and left out, which keeps the stored value.
func TestArchiveMetricsDisabledLifecycle(t *testing.T) {
	fake := newArchiveFake(t)
	h := newProtocolHarness(t, "coralogix_archive_metrics", fake)

	state := h.Apply("create disabled", h.null(), j{"s3": archiveMetricsS3, "disabled": true})
	requirePaths(t, lastStep(t, h), "POST "+archiveMetricsPath, "GET "+archiveMetricsPath,
		"POST "+archiveMetricsPath+"/disable", "GET "+archiveMetricsPath)
	if got := attrOf(t, toJSON(state), "disabled"); got != true {
		t.Fatalf("disabled = %v, want true", got)
	}

	state = h.Apply("enable", state, j{"s3": archiveMetricsS3, "disabled": false})
	requirePaths(t, lastStep(t, h), "GET "+archiveMetricsPath, "POST "+archiveMetricsPath+"/enable", "GET "+archiveMetricsPath)
	if fake.metricsDisabled {
		t.Fatal("the archive is still disabled")
	}

	state = h.Apply("disable", state, j{"s3": archiveMetricsS3, "disabled": true})
	requirePaths(t, lastStep(t, h), "GET "+archiveMetricsPath, "POST "+archiveMetricsPath+"/disable", "GET "+archiveMetricsPath)

	// Removing the line keeps the archive disabled.
	h.Apply("remove disabled", state, j{"s3": archiveMetricsS3})
	requireNoChange(t, h)

	// A storage change while disabled keeps it disabled, also when ConfigureTenant enables it.
	fake.configureEnables = true
	other := j{"bucket": "metrics-bucket-2", "region": "eu-north-1"}
	state = h.Apply("change the bucket", state, j{"s3": other})
	requirePaths(t, lastStep(t, h), "POST "+archiveMetricsPath, "GET "+archiveMetricsPath,
		"POST "+archiveMetricsPath+"/disable", "GET "+archiveMetricsPath)
	if !fake.metricsDisabled || attrOf(t, toJSON(state), "disabled") != true {
		t.Fatalf("disabled = %v (API %v), want true", attrOf(t, toJSON(state), "disabled"), fake.metricsDisabled)
	}

	// Destroy does not disable or change the archive.
	fake.metricsDisabled = false
	state = h.Refresh("refresh", state)
	h.Destroy("destroy", state)
	if step := h.steps[len(h.steps)-1]; len(step.Requests) != 0 || len(step.ApplyDiags) != 1 {
		t.Fatalf("destroy: requests %v, diagnostics %v; want no request and the not-deleted warning", step.Requests, step.ApplyDiags)
	}
	if fake.metricsDisabled || fake.metrics == nil {
		t.Fatal("destroy changed the archive")
	}
}

// A create without disabled keeps what the API has, and makes no switch call.
func TestArchiveMetricsCreateWithoutDisabled(t *testing.T) {
	fake := newArchiveFake(t)
	fake.metricsDisabled = true
	h := newProtocolHarness(t, "coralogix_archive_metrics", fake)
	state := h.Apply("create", h.null(), j{"s3": archiveMetricsS3})
	requirePaths(t, lastStep(t, h), "POST "+archiveMetricsPath, "GET "+archiveMetricsPath)
	if got := attrOf(t, toJSON(state), "disabled"); got != true {
		t.Fatalf("disabled = %v, want the API value true", got)
	}
	state = h.RefreshPlan("refresh", state)
	if step := lastStep(t, h); len(step.Drift) != 0 {
		t.Fatalf("drift %v", step.Drift)
	}
	_ = state
}

// The state of the released provider has no disabled. The refresh after the upgrade reads it, and
// the configuration of the released provider plans no change, for an enabled and a disabled archive.
func TestArchiveMetricsUpgradeFromReleasedState(t *testing.T) {
	for _, disabled := range []bool{false, true} {
		t.Run(map[bool]string{false: "enabled", true: "disabled"}[disabled], func(t *testing.T) {
			fake := newArchiveFake(t)
			fake.metrics = map[string]any{"tenantId": float64(42), "prefix": "cx_metrics/", "s3": map[string]any{"bucket": "metrics-bucket", "region": "eu-north-1"}}
			fake.metricsDisabled = disabled
			h := newProtocolHarness(t, "coralogix_archive_metrics", fake)
			released := `{"id":"archive-metrics-settings","prefix":"cx_metrics/","tenant_id":42,"s3":{"bucket":"metrics-bucket","region":"eu-north-1"},"ibm":null,"retention_policy":null}`
			state := h.UpgradeFrom("upgrade", 0, released)
			if step := h.steps[len(h.steps)-1]; len(step.ApplyDiags) != 0 {
				t.Fatalf("upgrade: %v", step.ApplyDiags)
			}
			state = h.Refresh("refresh", state)
			if got := attrOf(t, toJSON(state), "disabled"); got != disabled {
				t.Fatalf("disabled = %v, want %v", got, disabled)
			}
			h.Apply("plan the released config", state, j{"s3": archiveMetricsS3})
			requireNoChange(t, h)
		})
	}
}

// An archive disabled in the Coralogix UI imports with disabled, and its configuration without the
// attribute plans no change.
func TestArchiveMetricsImportDisabled(t *testing.T) {
	fake := newArchiveFake(t)
	fake.metrics = map[string]any{"tenantId": float64(42), "prefix": "cx_metrics/", "s3": map[string]any{"bucket": "metrics-bucket", "region": "eu-north-1"}}
	fake.metricsDisabled = true
	h := newProtocolHarness(t, "coralogix_archive_metrics", fake)
	state := h.Import("import", "archive-metrics-settings")
	if got := attrOf(t, toJSON(state), "disabled"); got != true {
		t.Fatalf("disabled = %v, want true", got)
	}
	h.Apply("plan without disabled", state, j{"s3": archiveMetricsS3})
	requireNoChange(t, h)
	h.Apply("plan with disabled", state, j{"s3": archiveMetricsS3, "disabled": true})
	requireNoChange(t, h)
}

var archiveLogsRole = "arn:aws:iam::123456789012:role/CoralogixArchive"

// role_arn and external_id are sent, changed, and kept when the configuration leaves them out.
func TestArchiveLogsRoleLifecycle(t *testing.T) {
	fake := newArchiveFake(t)
	h := newProtocolHarness(t, "coralogix_archive_logs", fake)

	state := h.Apply("create with a role", h.null(), j{"bucket": "logs-bucket", "role_arn": archiveLogsRole, "external_id": "external-1"})
	step := lastStep(t, h)
	s3, _ := step.Requests[0].Body.(map[string]any)["s3"].(map[string]any)
	if s3["roleArn"] != archiveLogsRole || s3["externalId"] != "external-1" {
		t.Fatalf("create sent %v", step.Requests[0].Body)
	}
	if _, found := step.Requests[0].Body.(map[string]any)["format"]; found {
		t.Fatalf("create sent the read-only format: %v", step.Requests[0].Body)
	}
	if got := attrOf(t, toJSON(state), "format"); got != "TARGET_FORMAT_CX_DATA_V1" {
		t.Fatalf("format = %v", got)
	}

	other := "arn:aws:iam::123456789012:role/Other"
	state = h.Apply("change the role", state, j{"bucket": "logs-bucket", "role_arn": other, "external_id": "external-2"})
	step = lastStep(t, h)
	s3, _ = step.Requests[0].Body.(map[string]any)["s3"].(map[string]any)
	if s3["roleArn"] != other || s3["externalId"] != "external-2" {
		t.Fatalf("update sent %v", step.Requests[0].Body)
	}

	// Removing the lines keeps the role: nothing to plan.
	h.Apply("remove the role lines", state, j{"bucket": "logs-bucket"})
	requireNoChange(t, h)

	// Another change sends the kept role back, so SetTarget does not remove it.
	state = h.Apply("deactivate", state, j{"bucket": "logs-bucket", "active": false})
	step = lastStep(t, h)
	s3, _ = step.Requests[0].Body.(map[string]any)["s3"].(map[string]any)
	if s3["roleArn"] != other || s3["externalId"] != "external-2" {
		t.Fatalf("update dropped the kept role: %v", step.Requests[0].Body)
	}
	if got := attrOf(t, toJSON(state), "role_arn"); got != other {
		t.Fatalf("role_arn = %v, want %v", got, other)
	}
}

// A target with a role set in the Coralogix UI: the released state upgrades, and an import reads
// the role. Neither plans its removal.
func TestArchiveLogsRoleSetOutsideTerraform(t *testing.T) {
	seed := func(f *archiveFake) {
		f.logs = map[string]any{
			"archiveSpec": map[string]any{"archivingFormatId": "format-1", "isActive": true, "format": "TARGET_FORMAT_CX_DATA_V1"},
			"s3":          map[string]any{"bucket": "logs-bucket", "region": "eu-west-1", "roleArn": archiveLogsRole, "externalId": "external-1"},
		}
	}

	t.Run("upgrade", func(t *testing.T) {
		fake := newArchiveFake(t)
		seed(fake)
		h := newProtocolHarness(t, "coralogix_archive_logs", fake)
		released := `{"id":"archive-logs-settings","active":true,"archiving_format_id":"format-1","bucket":"logs-bucket","enable_tags":null,"region":"eu-west-1"}`
		state := h.UpgradeFrom("upgrade", 0, released)
		state = h.Refresh("refresh", state)
		if got := attrOf(t, toJSON(state), "role_arn"); got != archiveLogsRole {
			t.Fatalf("role_arn = %v", got)
		}
		h.Apply("plan the released config", state, j{"bucket": "logs-bucket"})
		requireNoChange(t, h)
	})

	t.Run("import", func(t *testing.T) {
		fake := newArchiveFake(t)
		seed(fake)
		h := newProtocolHarness(t, "coralogix_archive_logs", fake)
		state := h.Import("import", "archive-logs-settings")
		got := toJSON(state)
		if attrOf(t, got, "role_arn") != archiveLogsRole || attrOf(t, got, "external_id") != "external-1" || attrOf(t, got, "format") != "TARGET_FORMAT_CX_DATA_V1" {
			t.Fatalf("imported %v", got)
		}
		h.Apply("plan without the role", state, j{"bucket": "logs-bucket"})
		requireNoChange(t, h)
		h.Apply("plan with the role", state, j{"bucket": "logs-bucket", "role_arn": archiveLogsRole, "external_id": "external-1"})
		requireNoChange(t, h)
	})
}
