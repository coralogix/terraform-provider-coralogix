#!/usr/bin/env bash
# Fails when a change to the generator edits, renames, or deletes an existing test.
#
# A generator change must keep every existing test as it is. A test that has to change shows that
# the change altered released behavior. A new test is allowed, in a new file or added to the end of
# an existing test file: no line of an existing test may be removed or changed.
#
# The check reads these paths:
#   - every *_test.go file (generated acceptance tests included): only added lines are allowed;
#   - the generator test inputs and goldens: tools/iac-codegen/internal/**/testdata/**: no change,
#     apart from a golden edit that test-edits-allowed.txt names (see below);
#   - the acceptance inputs of generated resources: internal/provider/generated/*/acceptance.yaml:
#     no change.
#
# A change that does not touch the generator (tools/iac-codegen, apart from its scripts) is not
# checked: a normal resource change may fix its own test.
#
# A new golden or a new version forces a version bump, and a bump edits the version line of the
# existing goldens. So do not add a golden for new behavior: add a Go test that holds its input.
#
# A golden may change only when the change removes at least one line and test-edits-allowed.txt names
# every removed line, or when it only adds lines and test-edits-allowed.txt names every added line as
# +<line>. A reviewer then sees each output change of an existing input. A golden that gains unnamed
# lines and removes none fails.
#
# usage: check-tests-unchanged.sh <base-commit>
set -euo pipefail

base=${1:?usage: check-tests-unchanged.sh <base-commit>}
root=$(git rev-parse --show-toplevel)
cd "$root"

changed=$(git diff --name-only "$base"...HEAD -- tools/iac-codegen | grep -Ev '^tools/iac-codegen/scripts/' || true)
if [[ -z "$changed" ]]; then
  exit 0
fi

# --no-renames shows a rename as a delete and an add, so a moved file is reported.
bad=""

# A test file: a deleted file, or a file with a removed or changed line.
# A removed line is allowed only when test-edits-allowed.txt names it: a test that asserts a gap of
# the future-change probe must change when the gap closes. Each line of the file is
# <path> <TAB> <the removed line, without its leading whitespace>, so a reviewer sees every edit.
allowed="$(dirname "${BASH_SOURCE[0]}")/test-edits-allowed.txt"
removed_lines_allowed() {
  local path=$1 line
  while IFS= read -r line; do
    line=${line#-}
    line=${line#"${line%%[![:space:]]*}"}
    grep -qxF "$path"$'\t'"$line" <(grep -v '^#' "$allowed" 2>/dev/null || true) || return 1
  done < <(git diff -U0 --no-renames "$base"...HEAD -- "$path" | grep -E '^-' | grep -vE '^---')
}
while IFS=$'\t' read -r added removed path; do
  [[ -z "$path" ]] && continue
  if [[ "$removed" != "0" ]] && ! removed_lines_allowed "$path"; then
    bad+="  edited   $path (${removed} line(s) removed or changed)"$'\n'
  fi
done < <(git diff --numstat --no-renames "$base"...HEAD -- ':(glob)**/*_test.go')

# A new generator version edits the version line of a golden versions.yaml. That file may change only in
# its version lines: "<name>: v<semver>".
only_version_lines() {
  local line
  while IFS= read -r line; do
    [[ "$line" =~ ^[-+][a-z0-9_-]+:\ v[0-9]+\.[0-9]+\.[0-9]+(-[a-z0-9.]+)?$ ]] || return 1
  done < <(git diff -U0 --no-renames "$base"...HEAD -- "$1" | grep -E '^[-+]' | grep -vE '^(---|\+\+\+)')
}

# Whether test-edits-allowed.txt names each added line of the file as <path> TAB +<line>.
added_lines_allowed() {
  local path=$1 line
  while IFS= read -r line; do
    line=${line#+}
    line=${line#"${line%%[![:space:]]*}"}
    grep -qxF "$path"$'\t+'"$line" <(grep -v '^#' "$allowed" 2>/dev/null || true) || return 1
  done < <(git diff -U0 --no-renames "$base"...HEAD -- "$path" | grep -E '^\+' | grep -vE '^\+\+\+')
}

# A golden edit that removes at least one line, and whose removed lines test-edits-allowed.txt names;
# or an edit that only adds lines, and whose added lines test-edits-allowed.txt names.
golden_edit_allowed() {
  local removed
  removed=$(git diff -U0 --no-renames "$base"...HEAD -- "$1" | grep -E '^-' | grep -cvE '^---' || true)
  if [[ $removed -gt 0 ]]; then
    removed_lines_allowed "$1"
  else
    added_lines_allowed "$1"
  fi
}

# Any file of a golden, test input, or acceptance input: no change, no delete.
while read -r status path; do
  [[ -z "$path" ]] && continue
  if [[ $status == M && $path == */golden/*/versions.yaml ]] && only_version_lines "$path"; then
    continue
  fi
  if [[ $status == M && $path == */testdata/golden/* && $path != */versions.yaml ]] && golden_edit_allowed "$path"; then
    continue
  fi
  bad+="  $([[ $status == D ]] && echo deleted || echo changed) $path"$'\n'
done < <(git diff --name-status --no-renames "$base"...HEAD -- \
  ':(glob)tools/iac-codegen/internal/**/testdata/**' \
  ':(glob)internal/provider/generated/*/acceptance.yaml' | grep -E '^[MD]' || true)

if [[ -n "$bad" ]]; then
  printf '%s\n' 'A generator change must not edit or delete an existing test, golden, or test input.' \
    'Keep the output of every existing input the same, and add new tests as new code:' >&2
  printf '%s' "$bad" >&2
  exit 1
fi
