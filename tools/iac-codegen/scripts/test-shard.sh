#!/usr/bin/env bash
# Runs one part of the generator tests, so that CI can run the parts on several runners.
#
# The tests of internal/generator take most of the time. The script gives each test to the part with
# the least load so far, slowest test first, with the seconds of test-durations.txt. Every part makes
# the same list, so the parts 1..N run every test once. Part 1 also runs every other package and
# `go vet`, and starts with a load for them.
#
# usage: test-shard.sh K/N
set -euo pipefail

shard=${1:?usage: test-shard.sh K/N}
[[ $shard =~ ^([1-9][0-9]*)/([1-9][0-9]*)$ ]] || { printf 'The shard must be "K/N", not "%s".\n' "$shard" >&2; exit 2; }
part=${BASH_REMATCH[1]} parts=${BASH_REMATCH[2]}
(( part <= parts )) || { printf 'The shard %s has a part above its count.\n' "$shard" >&2; exit 2; }

scripts=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
cd "$(git rev-parse --show-toplevel)/tools/iac-codegen"

durations=$(cd "$scripts" && pwd)/test-durations.txt
pattern=$(go test -list '^Test' ./internal/generator | grep '^Test' |
  awk 'NR == FNR { if ($1 ~ /^[0-9.]+$/) seconds[$2] = $1; next } { print ($1 in seconds ? seconds[$1] : 0.1), $1 }' "$durations" - |
  sort -k1,1nr -k2,2 |
  awk -v part="$part" -v parts="$parts" '
    BEGIN { load[1] = 10 }  # the other packages and go vet
    { best = 1
      for (i = 2; i <= parts; i++) if (load[i] < load[best]) best = i
      load[best] += $1
      if (best == part) print $2 }' |
  paste -sd'|' -)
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
