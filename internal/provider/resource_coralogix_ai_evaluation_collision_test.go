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

import "testing"

// The retry on a taken evaluation slot must match the API error also when Terraform wraps it.
func TestIsAIEvaluationCollision(t *testing.T) {
	for _, tc := range []struct {
		name    string
		message string
		want    bool
	}{
		{"one line", `error - 409 Conflict — {"code":409,"message":"Already Exists: An evaluation with these parameters already exists"}`, true},
		{"wrapped by Terraform", "error - 409 Conflict — {\"code\":409,\"message\":\"Already Exists: An evaluation\n        with these parameters already exists\"}", true},
		{"other error", `error - 400 Bad Request — {"code":400,"message":"invalid threshold"}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := isAIEvaluationCollision(tc.message); got != tc.want {
				t.Fatalf("isAIEvaluationCollision = %v, want %v", got, tc.want)
			}
		})
	}
}
