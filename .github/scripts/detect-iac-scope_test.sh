#!/usr/bin/env bash
set -euo pipefail

script=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/detect-iac-scope.sh

expect() {
  local want=$1 got
  shift
  got=$(printf '%s\n' "$@" | bash "$script")
  if [[ $got != "slow=$want" ]]; then
    printf 'files %s: want slow=%s, got %s\n' "$*" "$want" "$got" >&2
    exit 1
  fi
}

expect false README.md docs/resources/alert.md internal/provider/alerts/resource_alert.go
expect false internal/provider/dashboards/dashboard.go examples/resources/coralogix_alert/resource.tf
expect true tools/iac-codegen/internal/generator/probe.go
expect true internal/provider/generated/dashboard/resource.go
expect true internal/provider/codegen.go
expect true manifests/quota_allocation_rule_set.json
expect true internal/clientset/clientset.go
expect true go.mod
expect true internal/provider/alerts/resource_alert.go go.sum
expect true .github/workflows/build.yml
# A renamed file lists its old path too. An empty list runs no slow job.
expect true internal/provider/alerts/a.go tools/iac-codegen/old.go
expect false
