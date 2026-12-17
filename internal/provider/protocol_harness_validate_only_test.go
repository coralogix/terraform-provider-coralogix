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
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// The fake backend never sees a validate-only request, whether the flag is in the query or in the
// body. Every other request reaches it with its body intact.
func TestRedirectTransportAnswersValidateOnly(t *testing.T) {
	var got []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		got = append(got, r.Method+" "+r.URL.RequestURI()+" "+string(body))
		w.WriteHeader(http.StatusTeapot)
	}))
	t.Cleanup(srv.Close)
	target, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Transport: redirectTransport{target: target, next: http.DefaultTransport}}

	for _, tc := range []struct {
		name, method, path, body string
		dryRun                   bool
	}{
		{"query snake case", http.MethodPost, "/things?validate_only=true", `{"name":"a"}`, true},
		{"query camel case", http.MethodPut, "/things/1?validateOnly=true", `{"name":"a"}`, true},
		{"body camel case", http.MethodPost, "/things", `{"name":"a","validateOnly":true}`, true},
		{"body snake case", http.MethodPatch, "/things/1", `{"validate_only": true}`, true},
		{"query false", http.MethodPost, "/things?validate_only=false", `{"name":"a"}`, false},
		{"body false", http.MethodPost, "/things", `{"name":"a","validateOnly":false}`, false},
		{"flag inside a field", http.MethodPost, "/things", `{"spec":{"validateOnly":true}}`, false},
		{"list body", http.MethodPost, "/things", `[{"validateOnly":true}]`, false},
		{"no body", http.MethodGet, "/things/1", ``, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got = nil
			var body io.Reader
			if tc.body != "" {
				body = strings.NewReader(tc.body)
			}
			req, err := http.NewRequest(tc.method, "https://api.example.com"+tc.path, body)
			if err != nil {
				t.Fatal(err)
			}
			resp, err := client.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			_ = resp.Body.Close()
			if tc.dryRun {
				if resp.StatusCode != http.StatusOK || len(got) != 0 {
					t.Fatalf("dry run: status %d, fake got %v; want 200 and no request", resp.StatusCode, got)
				}
				return
			}
			want := tc.method + " " + tc.path + " " + tc.body
			if resp.StatusCode != http.StatusTeapot || len(got) != 1 || got[0] != want {
				t.Fatalf("status %d, fake got %v; want the fake's answer to %q", resp.StatusCode, got, want)
			}
		})
	}
}
