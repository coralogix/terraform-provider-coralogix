#!/usr/bin/env bash
# Pin the Management SDK at a ref, regenerate each resource of internal/provider/codegen.go whose
# SDK service changed since the previous pin, and the docs, and add a changelog entry for each
# resource whose generated files changed: its
# package under internal/provider/generated or its examples, the paths that
# check-generated-resources.sh compares.
# Usage: regenerate-from-sdk.sh <SDK ref: commit SHA, tag, or branch>
# Prints the Terraform name of each changed resource, one per line, and nothing when the
# generated code is unchanged. TFGEN can name a prebuilt generator.
# When the pin moves and no generated resource changes or fails, it adds a provider changelog
# entry for the pin alone: handwritten resources, such as the dashboard JSON, read API data with
# the SDK types, so a new pin alone can deliver an API field.
# A resource that the generator fails on keeps its committed files, and the regeneration goes on
# with the others. Its Terraform name goes to stderr and, one per line, to the file that
# FAILED_RESOURCES_FILE names.
set -euo pipefail

if [[ $# -ne 1 || -z $1 ]]; then
  printf '%s\n' 'usage: regenerate-from-sdk.sh <SDK ref>' >&2
  exit 2
fi
ref=$1
sdk=github.com/coralogix/coralogix-management-sdk

root=$(git rev-parse --show-toplevel)
cd "$root"
scripts=$root/tools/iac-codegen/scripts

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

# Progress goes to stderr: stdout is the list of changed resources.
previous=$(go list -m -f '{{.Version}}' "$sdk")
go get "$sdk@$ref" >&2
go mod tidy >&2
# The generator reads openapi.yaml of the pinned SDK from the module cache with GOPROXY=off.
go mod download >&2
version=$(go list -m -f '{{.Version}}' "$sdk")

if [[ -n "${TFGEN:-}" ]]; then
  binary=$TFGEN
else
  binary=$work/tfgen
  (cd tools/iac-codegen && go build -o "$binary" ./cmd/tfgen)
fi

# The SDK services whose generated Go package or spec differ between the previous pin and this one.
# The generator reads a resource only from its service, and an SDK sync regenerates the package
# and the spec of each service whose contract changed.
go mod download "$sdk@$previous" >&2
cache=$(go env GOMODCACHE)/github.com/coralogix/coralogix-management-sdk
for dir in go/openapi/gen specs; do
  [[ -d "$cache@$previous/$dir" && -d "$cache@$version/$dir" ]] || continue
  diff -rq "$cache@$previous/$dir" "$cache@$version/$dir" || true
done | sed -nE \
  -e 's#^Files .*/go/openapi/gen/([^/]+)/.* differ$#\1#p' \
  -e 's#^Only in .*/go/openapi/gen/([^/:]+)(/[^:]*)?: .*$#\1#p' \
  -e 's#^Only in .*/go/openapi/gen: (.+)$#\1#p' \
  -e 's#^Files .*/specs/([^/]+)\.json and .* differ$#\1#p' \
  -e 's#^Only in .*/specs: (.+)\.json$#\1#p' |
  sort -u >"$work/services"
printf 'SDK services changed since %s: %s\n' "$previous" "$(paste -sd, - <"$work/services")" >&2

# A generated resource uses the SDK services that its package imports.
"$scripts/codegen-list.sh" --names >"$work/resources"
: >"$work/selected"
while read -r resource out name; do
  { grep -hoE 'coralogix-management-sdk/go/openapi/gen/[A-Za-z0-9_]+' "internal/provider/generated/$out"/*.go || true; } |
    sed 's#.*/##' | sort -u >"$work/imports"
  if [[ -n $(comm -12 "$work/imports" "$work/services") ]]; then
    printf '%s %s %s\n' "$resource" "$out" "$name" >>"$work/selected"
  fi
done <"$work/resources"

failed=${FAILED_RESOURCES_FILE:-$work/failed}
: >"$failed"

# pin_only_entry adds the provider changelog entry of a new pin that changes no generated resource.
# A failed resource keeps its committed files, which the new pin does not match, so it adds none.
pin_only_entry() {
  if [[ $version != "$previous" && ! -s $failed ]]; then
    "$scripts/add-changelog-entry.sh" CHANGELOG.md "#### provider" \
      "- CHORE: Pin Management SDK \`$version\`. No generated resource changes. Handwritten resources that read API data with the SDK types, such as the \`content_json\` of \`coralogix_dashboard\`, use this version."
  fi
}

if [[ ! -s "$work/selected" ]]; then
  printf '%s\n' 'No generated resource uses a changed SDK service.' >&2
  pin_only_entry
  exit 0
fi
while read -r resource out name; do
  printf 'Generating %s into %s\n' "$resource" "$out" >&2
  if "$binary" generate --resource "$resource" --out "internal/provider/generated/$out" >&2 </dev/null; then
    continue
  fi
  # The generator can stop after it wrote some files: put back the committed ones.
  for path in "internal/provider/generated/$out" "examples/resources/$name" "examples/data-sources/$name"; do
    rm -rf "$path"
    # A resource without a data source has no committed data source example.
    if git cat-file -e "HEAD:$path" 2>/dev/null; then
      git checkout HEAD -- "$path"
    fi
  done
  printf 'The generator failed on %s. It keeps its committed files.\n' "$name" >&2
  printf '%s\n' "$name" >>"$failed"
done <"$work/selected"
# A failure on every one of several resources is a broken setup, such as a missing Go toolchain,
# not a contract that one resource cannot express yet.
if [[ $(wc -l <"$work/selected") -gt 1 && $(wc -l <"$failed") -eq $(wc -l <"$work/selected") ]]; then
  printf '%s\n' 'The generator failed on every changed resource.' >&2
  exit 1
fi
make generate >&2

# changelog_entries adds the entries of one doc kind (resources or data-sources) of a resource and
# counts them in entries. It is not called in a command substitution: there, set -e would not stop
# the script when an entry cannot be written, and bash 3.2 has no inherit_errexit.
changelog_entries() {
  local kind=$1 type_name=$2 version=$3 heading added removed breaking relaxed
  if [[ $kind == resources ]]; then
    heading="#### resource/coralogix_$type_name"
  else
    heading="#### data-source/coralogix_$type_name"
  fi
  git show "HEAD:docs/$kind/$type_name.md" >"$work/old.md" 2>/dev/null || : >"$work/old.md"
  "$scripts/schema-changes.sh" "$work/old.md" "docs/$kind/$type_name.md" >"$work/changes"

  # names prints the attributes of one kind of change as "`a`, `b`".
  names() { awk -F '\t' -v kind="$1" '$1 == kind { out = out sep "`" $2 "`"; sep = ", " } END { print out }' "$work/changes"; }
  # moves prints the changes of one kind as "`a` (Optional String to Required String), ...".
  moves() { awk -F '\t' -v kind="$1" '$1 == kind { out = out sep "`" $2 "` (" $3 " to " $4 ")"; sep = ", " } END { print out }' "$work/changes"; }
  # One assignment per line: a line of several takes the status of the last substitution only.
  added=$(names added)
  removed=$(names removed)
  breaking=$(moves breaking)
  relaxed=$(moves relaxed)

  if [[ -n $added ]]; then
    "$scripts/add-changelog-entry.sh" CHANGELOG.md "$heading" \
      "- FEAT: Add $added from the API contract of Management SDK \`$version\`."
    entries=$((entries + 1))
  fi
  if [[ -n $relaxed ]]; then
    "$scripts/add-changelog-entry.sh" CHANGELOG.md "$heading" \
      "- FEAT: Change $relaxed from the API contract of Management SDK \`$version\`."
    entries=$((entries + 1))
  fi
  if [[ -n $breaking ]]; then
    "$scripts/add-changelog-entry.sh" CHANGELOG.md "$heading" \
      "- BREAKING: Change $breaking from the API contract of Management SDK \`$version\`."
    entries=$((entries + 1))
  fi
  if [[ -n $removed ]]; then
    "$scripts/add-changelog-entry.sh" CHANGELOG.md "$heading" \
      "- BREAKING: Remove $removed, which the API contract of Management SDK \`$version\` no longer has."
    entries=$((entries + 1))
  fi
}

# A resource changed when its generated package or one of its examples did. The examples of a
# resource are under examples/resources/coralogix_<type> and examples/data-sources/coralogix_<type>.
awk '{ print $2, $3 }' "$work/resources" >"$work/names"
git status --porcelain --untracked-files=all -- internal/provider/generated examples |
  sed -nE 's#^.{3}(.*)$#\1#p' |
  while read -r path; do
    case $path in
      internal/provider/generated/*/*)
        out=${path#internal/provider/generated/}
        awk -v out="${out%%/*}" '$1 == out { print $2 }' "$work/names"
        ;;
      examples/resources/coralogix_*/* | examples/data-sources/coralogix_*/*)
        name=${path#examples/*/}
        name=${name%%/*}
        awk -v name="$name" '$2 == name { print $2 }' "$work/names"
        ;;
    esac
  done | sort -u >"$work/changed"

while read -r name; do
  type_name=${name#coralogix_}
  entries=0
  changelog_entries resources "$type_name" "$version"
  changelog_entries data-sources "$type_name" "$version"
  if [[ $entries -eq 0 ]]; then
    "$scripts/add-changelog-entry.sh" CHANGELOG.md "#### resource/$name" \
      "- CHORE: Regenerate from the API contract of Management SDK \`$version\`."
  fi
done <"$work/changed"
if [[ ! -s "$work/changed" ]]; then
  pin_only_entry
fi

cat "$work/changed"
