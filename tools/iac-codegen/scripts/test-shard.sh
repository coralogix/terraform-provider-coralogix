#!/usr/bin/env bash
# Runs one part of the generator tests, so that CI can run the parts on several runners.
#
# The tests of internal/generator take most of the time. Part K of N runs the tests of that package
# whose position in the sorted test list has the remainder K-1 when divided by N. Part 1 also runs
# every other package, and `go vet`. Run the parts 1..N and every test runs once.
#
# usage: test-shard.sh K/N
set -euo pipefail

shard=${1:?usage: test-shard.sh K/N}
[[ $shard =~ ^([1-9][0-9]*)/([1-9][0-9]*)$ ]] || { printf 'The shard must be "K/N", not "%s".\n' "$shard" >&2; exit 2; }
part=${BASH_REMATCH[1]} parts=${BASH_REMATCH[2]}
(( part <= parts )) || { printf 'The shard %s has a part above its count.\n' "$shard" >&2; exit 2; }

cd "$(git rev-parse --show-toplevel)/tools/iac-codegen"

pattern=$(go test -list '^Test' ./internal/generator | grep '^Test' | sort |
  awk -v part="$part" -v parts="$parts" '(NR - 1) % parts == part - 1' | paste -sd'|' -)
if [[ -z $pattern ]]; then
  printf 'The shard %s has no test of internal/generator.\n' "$shard" >&2
  exit 2
fi
go test ./internal/generator -run "^($pattern)\$"

if (( part == 1 )); then
  others=$(go list ./... | grep -v '/internal/generator$')
  # shellcheck disable=SC2086
  go test $others
  go vet ./...
fi
