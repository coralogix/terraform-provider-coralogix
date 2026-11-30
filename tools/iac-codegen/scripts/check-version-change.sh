#!/usr/bin/env bash
# Fails when the generator produces something new and version.Current stays the same.
#
# The generator version names what produced the generated files. The check builds tfgen at the
# base commit and at HEAD, runs both on the same input, and compares what they produce:
#   - the files of every resource that internal/provider/codegen.go lists;
#   - the `tfgen check` report of every component of the pinned spec, and of every generated
#     resource with its behavior-overrides file;
#   - the golden files of the generator tests, which hold the output for the synthetic specs.
# A change of code that changes none of these needs no new version.
#
# usage: check-version-change.sh <base-commit>
# TFGEN_OLD and TFGEN_NEW name prebuilt binaries instead of building them, and SPEC names the
# spec instead of the pinned one (for the tests).
set -euo pipefail

base=${1:?usage: check-version-change.sh <base-commit>}
scripts=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
root=$(git rev-parse --show-toplevel)
cd "$root"

changed=$(git diff --name-only "$base"...HEAD -- tools/iac-codegen | grep -Ev '^tools/iac-codegen/scripts/' || true)
if [[ -z "$changed" ]]; then
  exit 0
fi

version_path=tools/iac-codegen/internal/version/version.go
version_at() {
  git show "$1:$version_path" 2>/dev/null | awk -F'"' '/^[[:space:]]*const Current = "[^"]+"[[:space:]]*$/ { print $2 }'
}

base_version=$(version_at "$base" || true)
head_version=$(version_at HEAD || true)
if [[ -z "$head_version" ]]; then
  printf '%s\n' 'Generator code changed, but version.Current is missing or invalid.' >&2
  exit 1
fi
if [[ "$base_version" != "$head_version" ]]; then
  exit 0 # a new version is always allowed, and a new generator has no base to compare
fi

fail() {
  printf 'The generator output changed, but version.Current is still %s. Give the generator a new version.\n' "$head_version" >&2
  printf '%s\n' "$@" >&2
  exit 1
}

golden=$(git diff --name-only "$base"...HEAD -- tools/iac-codegen/internal/generator/testdata/golden)
if [[ -n "$golden" ]]; then
  fail "The golden files changed:" "$golden"
fi

work=$(mktemp -d)
cleanup() {
  git worktree remove --force "$work/base" >/dev/null 2>&1 || true
  rm -rf "$work"
}
trap cleanup EXIT

# phase prints the seconds since the last phase, so a slow run shows which part is slow.
phase_start=$(date +%s)
phase() {
  local now
  now=$(date +%s)
  printf 'check-version-change: %s took %ss\n' "$1" "$((now - phase_start))" >&2
  phase_start=$now
}

old=${TFGEN_OLD:-}
new=${TFGEN_NEW:-}
if [[ -z "$old" ]]; then
  git worktree add --quiet --detach "$work/base" "$base"
  (cd "$work/base/tools/iac-codegen" && go build -o "$work/tfgen-old" ./cmd/tfgen)
  old=$work/tfgen-old
fi
if [[ -z "$new" ]]; then
  (cd tools/iac-codegen && go build -o "$work/tfgen-new" ./cmd/tfgen)
  new=$work/tfgen-new
fi

phase "build of both generators"
# Both binaries read the same input: a copy of HEAD each, so one cannot see the files of the other.
for side in old new; do
  mkdir -p "$work/$side-tree" "$work/$side-out/components" "$work/$side-out/resources"
  git archive HEAD | tar -x -C "$work/$side-tree"
done

phase "copy of both trees"
spec=${SPEC:-}
if [[ -z "$spec" ]]; then
  go mod download
  spec=$(go list -m -f '{{.Dir}}' github.com/coralogix/coralogix-management-sdk)/openapi.yaml
fi

# Each binary runs from the provider root, so it finds the pinned SDK from the provider go.mod.
generate() {
  local side=$1 binary=$2 resource=$3 out=$4
  (cd "$work/$side-tree" && "$binary" generate --resource "$resource" --out "internal/provider/generated/$out") \
    >"$work/$side-out/resources/$out.generate.txt" 2>&1 || echo "exit $?" >>"$work/$side-out/resources/$out.generate.txt"
}
# generate writes shared files (the registry and versions.yaml), so the resources of one side run in a
# row. The two sides have trees of their own, so they run at the same time.
"$scripts/codegen-list.sh" >"$work/resources"
generate_all() {
  local side=$1 binary=$2 resource out
  while read -r resource out; do
    generate "$side" "$binary" "$resource" "$out"
  done <"$work/resources"
}
generate_all old "$old" &
generate_old=$!
generate_all new "$new" &
generate_new=$!
wait "$generate_old" "$generate_new"
phase "generate of every resource"

check() {
  local side=$1 binary=$2 file=$3
  shift 3
  "$binary" check "$@" >"$file" 2>&1 || echo "exit $?" >>"$file"
}
# A check only reads, and writes a file of its own, so the checks run at the same time.
check_resource() {
  local dir=$1 resource=$2
  local overrides=internal/provider/generated/$dir/behavior-overrides.yaml
  check old "$old" "$work/old-out/resources/$dir.check.txt" --resource "$resource" --openapi "$spec" --overrides "$overrides"
  check new "$new" "$work/new-out/resources/$dir.check.txt" --resource "$resource" --openapi "$spec" --overrides "$overrides"
}
export -f check check_resource
export old new spec work
for overrides in internal/provider/generated/*/behavior-overrides.yaml; do
  printf '%s %s\n' "$(basename "$(dirname "$overrides")")" "$(awk '/^resource:/ { print $2; exit }' "$overrides")"
done | xargs -P 4 -L1 bash -c 'check_resource "$0" "$1"'
phase "check of every resource"

components() {
  awk '
    /^components:[[:space:]]*$/ { in_components = 1; next }
    in_components && /^[^[:space:]]/ { exit }
    in_components && /^  schemas:[[:space:]]*$/ { in_schemas = 1; next }
    in_schemas && /^  [^[:space:]]/ { exit }
    in_schemas && /^    [^[:space:]#][^:]*:[[:space:]]*$/ { sub(/^    /, ""); sub(/:[[:space:]]*$/, ""); gsub(/["\047]/, ""); print }
  ' "$spec"
}
# A binary with `check --all` reads the spec once and checks every component in one process. A base
# commit from before that flag still needs one process for each component.
check_components() {
  local side=$1 binary=$2 help
  # The help text of tfgen comes with exit status 2, which pipefail would turn into "no flag".
  help=$("$binary" check -h 2>&1 || true)
  if grep -q -- '-all' <<<"$help"; then
    "$binary" check --all --openapi "$spec" --out-dir "$work/$side-out/components"
    return
  fi
  export -f check
  export spec work side binary
  components | xargs -P 8 -I{} bash -c '
    name=$1 file=$(printf "%s" "$1" | tr "/" "_").txt
    check "$side" "$binary" "$work/$side-out/components/$file" --resource "$name" --openapi "$spec"
  ' _ {}
}
check_components old "$old" &
components_old=$!
check_components new "$new" &
components_new=$!
wait "$components_old" "$components_new"
phase "check of every component"

# tfgen writes into internal and examples. A diff that cannot compare also counts as a difference.
differences=""
for pair in "old-tree/internal new-tree/internal" "old-tree/examples new-tree/examples" "old-out new-out"; do
  read -r left right <<<"$pair"
  if [[ ! -e "$work/$left" && ! -e "$work/$right" ]]; then
    continue
  fi
  if ! found=$(diff -r --brief "$work/$left" "$work/$right" 2>&1); then
    differences+="$found"$'\n'
  fi
done
if [[ -n "$differences" ]]; then
  fail "The base and HEAD generators produce different output:" "${differences//$work\//}"
fi
