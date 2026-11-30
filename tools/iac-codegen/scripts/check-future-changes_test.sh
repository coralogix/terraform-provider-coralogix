#!/usr/bin/env bash
set -euo pipefail

checker=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/check-future-changes.sh
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

# A fake generator. `probe` prints what $FAKE_PROBE holds, so a test chooses the gaps.
cat >"$work/tfgen" <<'FAKE'
#!/usr/bin/env bash
[[ $1 == probe ]] || exit 2
printf '%s\n' "$*" >>"${FAKE_ARGS:-/dev/null}"
printf '%b' "${FAKE_WARN:-}" >&2
printf '%b' "${FAKE_PROBE:-}"
FAKE
chmod +x "$work/tfgen"
printf 'openapi: 3.1.0\n' >"$work/spec.yaml"

repo=$work/repo
mkdir -p "$repo/internal/provider/generated/thing" "$repo/tools/iac-codegen/scripts"
git -C "$repo" init -q
printf '//go:generate make -C ../.. codegen RESOURCE=Thing OUT=thing\n' >"$repo/internal/provider/codegen.go"
printf 'resource: Thing\n' >"$repo/internal/provider/generated/thing/behavior-overrides.yaml"
cp "$(dirname "$checker")/codegen-list.sh" "$repo/tools/iac-codegen/scripts/"
cp "$checker" "$repo/tools/iac-codegen/scripts/"
script=$repo/tools/iac-codegen/scripts/check-future-changes.sh
export TFGEN=$work/tfgen SPEC=$work/spec.yaml

run() { (cd "$repo" && bash "$script" "$@") >"$work/out" 2>&1; }
gap='string-field\tFAIL\tOuter\tRENDERER_SHAPE_UNSUPPORTED x\nenum-value\tok\n'

# No gaps and an empty baseline pass.
printf '# header\n' >"$repo/tools/iac-codegen/probe-baseline.txt"
FAKE_PROBE='string-field\tok\nenum-value\tok\n' run || { cat "$work/out" >&2; echo "no gaps must pass" >&2; exit 1; }

# A gap that the baseline does not hold fails.
if FAKE_PROBE=$gap run; then echo "a new gap must fail" >&2; exit 1; fi
grep -q -F $'thing\tstring-field\tOuter' "$work/out"

# --update-baseline writes it, and then the same gap passes.
FAKE_PROBE=$gap run --update-baseline
grep -q -F $'thing\tstring-field\tOuter' "$repo/tools/iac-codegen/probe-baseline.txt"
FAKE_PROBE=$gap run || { cat "$work/out" >&2; echo "a known gap must pass" >&2; exit 1; }

# A gap that is fixed must leave the baseline.
if FAKE_PROBE='string-field\tok\nenum-value\tok\n' run; then echo "a fixed gap must fail until its line is deleted" >&2; exit 1; fi
grep -q -F 'Delete their lines' "$work/out"

# A resource that fails before any change is an ERROR line, and it fails the check.
printf '# header\n' >"$repo/tools/iac-codegen/probe-baseline.txt"
if FAKE_PROBE='' run; then echo "a probe with no output must fail" >&2; exit 1; fi
grep -q -F $'thing\tERROR' "$work/out"

# An attribute that no config sets is a line of the baseline: a new one fails, a known one passes.
warn='tfgen: warning: x: acceptance test: no config sets 2 attributes that a user can set, so they would ship untested:\n  a.b\n  c[].d\n'
printf '# header\n' >"$repo/tools/iac-codegen/probe-baseline.txt"
if FAKE_WARN=$warn FAKE_PROBE='string-field\tok\n' run; then echo "a new untested attribute must fail" >&2; exit 1; fi
grep -q -F $'thing\tuntested\tc[].d' "$work/out"
FAKE_WARN=$warn FAKE_PROBE='string-field\tok\n' run --update-baseline
grep -q -F $'thing\tuntested\ta.b' "$repo/tools/iac-codegen/probe-baseline.txt"
FAKE_WARN=$warn FAKE_PROBE='string-field\tok\n' run || { cat "$work/out" >&2; echo "a known untested attribute must pass" >&2; exit 1; }
if FAKE_PROBE='string-field\tok\n' run; then echo "a tested attribute must leave the baseline" >&2; exit 1; fi

# A shard runs only its resources, and compares only their gaps with the baseline.
printf '%s\n' '//go:generate make -C ../.. codegen RESOURCE=Thing OUT=thing' \
  '//go:generate make -C ../.. codegen RESOURCE=Dashboard OUT=dashboard' \
  '//go:generate make -C ../.. codegen RESOURCE=Other OUT=other' >"$repo/internal/provider/codegen.go"
mkdir -p "$repo/internal/provider/generated/dashboard" "$repo/internal/provider/generated/other"
printf '%s\n' '# header' $'thing\tstring-field\tOuter' \
  $'dashboard\tstring-field\tOuter' >"$repo/tools/iac-codegen/probe-baseline.txt"
shard() { PROBE_SHARD=$1 run; }
# The dashboard shard does not see the gap of thing, so it must not report it as fixed.
FAKE_PROBE=$gap shard dashboard || { cat "$work/out" >&2; echo "the dashboard shard must pass" >&2; exit 1; }
grep -q -F 'known gaps' "$work/out"
# Shard 1/2 holds thing, shard 2/2 holds other: the dashboard is in neither.
FAKE_PROBE=$gap shard 1/2 || { cat "$work/out" >&2; echo "shard 1/2 must pass" >&2; exit 1; }
FAKE_PROBE='string-field\tok\n' shard 2/2 || { cat "$work/out" >&2; echo "shard 2/2 has no baseline line and must pass" >&2; exit 1; }
# A shard still fails on a new gap of its own resources.
if FAKE_PROBE=$gap shard 2/2; then echo "a new gap in a shard must fail" >&2; exit 1; fi
grep -q -F $'other\tstring-field' "$work/out"
# A bad shard, and an update of a shard, are usage errors.
if PROBE_SHARD=x run; then echo "a bad shard must fail" >&2; exit 1; fi
if PROBE_SHARD=dashboard run --update-baseline; then echo "a shard must not update the baseline" >&2; exit 1; fi

# A part of the dashboard runs with --part, and compares only the changes that it ran.
printf '%s\n' '# header' $'dashboard\tstring-field\tOuter' $'dashboard\tbool-field\tOuter' >"$repo/tools/iac-codegen/probe-baseline.txt"
: >"$work/args"
# Part 1 ran string-field and left it a gap: the gap of bool-field belongs to another part.
FAKE_ARGS=$work/args FAKE_PROBE='string-field\tFAIL\tOuter\tx\n' shard dashboard:1/2 || { cat "$work/out" >&2; echo "dashboard part 1 must pass" >&2; exit 1; }
grep -q -F -- '--part 1/2' "$work/args"
# A part that ran bool-field and sees no gap has a gap that is fixed.
if FAKE_PROBE='bool-field\tok\n' shard dashboard:2/2; then echo "a fixed gap of the part must fail" >&2; exit 1; fi
grep -q -F $'dashboard\tbool-field' "$work/out"
if grep -q -F $'dashboard\tstring-field' "$work/out"; then echo "part 2 must not report a change that it did not run" >&2; exit 1; fi
if FAKE_PROBE='bool-field\tok\n' PROBE_SHARD=dashboard:3/2 run; then echo "a bad part must fail" >&2; exit 1; fi
grep -q -F 'needs a part' "$work/out"
