# CLAUDE.md

Project guidance for AI coding agents (Claude Code, Codex, Cursor, etc.) working in this repository. `AGENTS.md` is a symlink to this file so vendor-neutral discovery works alongside Claude Code's documented entry point.

## Common commands

```bash
make build       # Compile the provider binary
make install     # Build and install into ~/.terraform.d/plugins/locally/debug/coralogix/1.5/<os_arch>
make test        # Unit tests (parallel, 120s timeout)
make testacc     # Acceptance tests (TF_ACC=1, 120m timeout) — hits real Coralogix APIs
make generate    # Regenerate docs/ via terraform-plugin-docs (note: `git checkout -- docs/guides` runs after)
```

Run a single test:
```bash
go test ./internal/provider/... -run TestAccCoralogixResourceAlert -v -timeout 30m
TF_ACC=1 go test ./internal/provider/alerts/... -run TestAccAlert -v
```

Acceptance tests use a shared Coralogix team. Jobs in one workflow run can run in parallel. Put tests that change the same account-wide resource collection in one shard. Check both legacy and framework test names when you change shard patterns.

Before a live test clears account-wide state that it does not own, require an explicit disposable-team opt-in. Check that the state has no enabled access settings before deleting it.

When a resource selector includes handwritten acceptance tests, report the environment inputs from those tests and their prechecks. Fail before a live run when an input is missing, so a skip cannot hide missing coverage.

**Which acceptance jobs a pull request runs.** Two buckets: the dashboard jobs, and every other job. `.github/scripts/detect-test-scope.sh` reads the changed files of the pull request.

```
only dashboard files           -> dashboard jobs, plus the jobs that use dashboard code
only files of other resources  -> every job except the dashboard jobs
any other file, or both        -> every job   (internal/utils, go.mod, .github/**, provider.go, shared test helpers)
push to master, nightly        -> every job
```

When a dashboard test starts to use a helper of a non-dashboard file, add that file to `shared` in the script.

Local end-to-end smoke against examples: `./exec_examples_locally.sh` (rewrites every `examples/resources/*.tf` to point at `locally/debug/coralogix` v1.5, runs `terraform plan`, then reverts).

The Makefile's `OS_ARCH=darwin_arm64` may need editing for non-Apple-Silicon dev machines. Pair `make install` with a `~/.terraformrc` dev-overrides block pointing at `~/.terraform.d/plugins/locally/debug/coralogix`.

## Required environment for running the provider

- `CORALOGIX_API_KEY` — required.
- Either `CORALOGIX_ENV` (e.g. `EU1`, `US1`, `AP3`, etc.) **or** `CORALOGIX_DOMAIN` (e.g. `coralogix.com`) — exactly one. Setting both is a configuration error. The full env→gRPC URL map lives in `internal/provider/provider.go`.

## Architecture

**Mux server (terraform-plugin-mux).** `main.go` combines two provider implementations behind one binary:
- `provider.OldProvider()` — legacy `terraform-plugin-sdk/v2` provider, upgraded via `tf5to6server`. Hosts the older resources still on SDKv2 (`coralogix_rules_group`, `coralogix_enrichment`, `coralogix_data_set`, `coralogix_hosted_dashboard`, `coralogix_grafana_folder`).
- `provider.NewCoralogixProvider()` — `terraform-plugin-framework` provider. Hosts everything else and is where new resources should be added.

Both implementations live in `internal/provider/provider.go`. To add a new resource/data source on the framework path, register it in the `Resources()` / `DataSources()` slices there.

**Resource packages.** Each Coralogix domain lives in its own subpackage under `internal/provider/<domain>/`, with `resource_*.go`, `data_source_*.go`, and `*_test.go` files. The cross-cutting `*_test.go` files at `internal/provider/` root are the acceptance-test entry points that import resource-specific fixtures from `examples/`.

**Client layer.** `internal/clientset/` is the single factory for backend clients. `clientset.NewClientSet(env, apiKey, grpcURL)` returns a struct holding ~30 typed clients (alerts, dashboards, SLOs, TCO, AAA, notifications, …). Most are OpenAPI clients from `coralogix-management-sdk`. A few still use REST (`rest/client.go`, `grafana-client.go`, `users_client.go` for SCIM users). `callPropertiesCreator.go` builds the auth/metadata for outgoing gRPC calls. The clientset is what `Configure` hands to every resource as `ResourceData`/`DataSourceData`.

**Shared helpers.** `internal/utils/` has constants and generic helpers (map/slice utilities, schema helpers) used across all resource packages.

**Docs are generated.** `docs/` is produced by `tfplugindocs` (`make generate`) from schema descriptions and `examples/`. Don't hand-edit files under `docs/resources/` or `docs/data-sources/` — edit the schema and example, then regenerate. `docs/guides/` is hand-written and explicitly preserved by the Makefile's `git checkout -- docs/guides`.

**Examples are public contract.** `examples/resources/coralogix_<name>/resource.tf` and `examples/data-sources/coralogix_<name>/data-source.tf` are pulled into generated docs and are smoke-tested by `exec_examples_locally.sh`. Keep them runnable.

## Pre-commit

`.pre-commit-config.yaml` runs Gitleaks, `gofmt`, `goimports`, `go vet`, `golangci-lint`, `go-cyclo` (limit 15), `go-mod-tidy`, `go-build`, and `go-unit-tests` on every commit.

## Adding API support / SDK considerations

The provider depends on the public Go SDK at [`coralogix/coralogix-management-sdk`](https://github.com/coralogix/coralogix-management-sdk). That SDK is the authoritative surface for "is this API field available to me?". This repo does not commit `.proto` files.

**To check whether a field exists in the pinned SDK:**

```bash
grep coralogix-management-sdk go.mod                       # find pinned version
grep -rn "FieldName" ~/go/pkg/mod/github.com/coralogix/coralogix-management-sdk@<version>/go/openapi/gen/<service>/
```

If the SDK's generated Go types don't include the field, an SDK release has to land first. If they do, wire the schema, model, extractor, and flatten in the relevant `internal/provider/<domain>/` package.

If generated SDK types are ambiguous about presence, defaults, validation, or required fields, do not guess from Go zero values alone. Verify behavior against the API before adding Terraform validators or schema defaults.

When the resource has a paired data source (`data_source_*.go`), check whether it delegates to the resource's `Schema()` method — many in this repo do, which means new attributes flow through automatically. Quick check: `grep "var r.*Resource" internal/provider/<domain>/data_source_*.go`.

**Verify empirically.** API behaviour can diverge from what the SDK's generated Go types suggest — runtime business rules (mutual exclusion, value bounds, defaults) often aren't expressed in the types. Always test against a real environment before encoding constraints in the schema. Wrong validators that block valid configs are harder to undo than missing ones. Examples that surfaced in this codebase:

- `LogRules.dpxl_expression` and `LogRules.severities` are mutually exclusive at the API even though the Go types don't enforce it.
- `UsageTier.daily_quota_percentage` is bounded to `0–100` even though the Go type is plain `float64`.

### Coralogix expression languages use a `<v1>` version prefix

Fields that take expressions — `coralogix_tco_policies_logs.dpxl_expression`, `coralogix_scope.default_expression`, `coralogix_scope.filters[*].expression` — require a version tag at the start of the string (e.g. `<v1> $d.severity == 'INFO'`, `<v1>true`). Bare expressions are rejected at API compile time. When adding a new expression-typed field, mention the prefix in `MarkdownDescription` and include it in test fixtures.

### Migrating an existing resource to a new API

Unchanged Terraform attributes are not a compatibility proof. Do these checks before the PR:

1. **HCL string identity.** For every string the old API accepted and returned (role names, enum labels, display names), confirm the new API lists that exact string. If it renamed values, get the full mapping from backend. Do not alias one name and assume the rest match.
2. **Read name.** Write can accept the old HCL string while GET returns a different canonical name. Confirm GET. Do not alias one name in the provider to hide that. If they differ, it is a backend gap: the next plan reports a change. Do not assume write-acceptance means round-trip identity.
3. **API-key permissions.** List every RPC the new create/update/read path calls. Map each to a permission in `mapRoleToPermission` (`internal/provider/aaa/resource_coralogix_api_key.go`). A new lookup on another service (name → id) needs that service's permission. Existing least-privilege keys that could do the old write will fail before the intended API. Prefer sending the name on the original service over a lookup on another service. If a lookup is required, document the extra permission as a breaking change. Acc tests with a full admin key do not catch this.

See `.claude/skills/api-migration-hcl-and-key-compat/SKILL.md`.

### Bumping the SDK in `go.mod`

A bump usually requires adapting many resource files to the new SDK API surface (renamed types, changed signatures). PR #506 touched 17 resource files alongside `go.mod`. That's expected — bundle the bump and the adaptations in the same PR; they're not separable. After the bump: `go mod tidy && go build ./... && go vet ./...`, then the relevant `make testacc` runs to catch behaviour drift the compiler can't.

## Changelog

Every PR must update `CHANGELOG.md`. The CI `changelog-check` workflow enforces this and will block merges if the file is untouched. Add a `skip changelog` label to the PR to bypass the check.

Exception: non-user-facing repository hygiene changes, such as pre-commit hook updates or CI-only changes, do not need a changelog entry unless the user explicitly asks for one.

Add your bullet points under `# Unreleased`. Don't bump the version or add a `# Release X.Y.Z` heading in a normal PR.

**Releases are on demand.** `make bump` (`make bump BUMP=minor` or `BUMP=major` for a bigger step) opens a "Release X.Y.Z" PR from `origin/master`, from any branch and without touching the current checkout. The PR sets the next version in `internal/clientset/version.go` and moves the `# Unreleased` entries under `# Release X.Y.Z`. `approve-release.yml` approves and merges the PR once every check on it is green, if it changes only `CHANGELOG.md` and the version line and passes the release check, so no human review is needed. It merges the PR itself rather than through auto-merge, which would merge on any approval while non-required checks still run, and then starts `release-provider.yml` by `workflow_dispatch`, because a merge by the Actions token starts no push workflow. `release-provider.yml` tags the commit, publishes the release, and waits for the Terraform Registry. Only `coralogix/team-eco-system` releases: `check-releaser.sh` makes both workflows refuse a release PR unless its author and the signer of every commit are listed in `.github/RELEASERS`, as it is on master. Keep that file in sync with the team; CODEOWNERS gives it to the team alone. The `version-bump` job of `changelog-check` fails a PR that adds a release heading by hand, skips a version, edits a released section, drops an entry that master has under `# Unreleased`, or bumps from an outdated base; for the last, close the release PR, delete its branch, and run `make bump` again.

Keep entries concise: one line per change, prefixed with the affected resource/data-source path when relevant. Examples:

```markdown
# Unreleased

#### resource/coralogix_alert
- FEAT: Add support for `no_data_policy` condition.
- FIX: Nil pointer dereference on import when `scheduling` is unset.

#### resource/coralogix_dashboard
- FIX: Incorrect unit mapping for gauge widgets.

#### provider
- FEAT: Add support for `AP4` region.
```

## Public-repo discipline

This is a public repo (`coralogix/terraform-provider-coralogix`). Internal ticket identifiers (`BUGV2-`, `CX-`, etc.) belong in **commit messages, PR descriptions, and branch names** — not in committed code, comments, doc strings, test fixtures, or example HCL. Use descriptive names instead.

A simple grep before committing catches leakage:

```bash
git diff master.. -- internal docs examples | grep -iE "BUGV2-|CX-[0-9]" || echo "✓ none"
```

## Review instructions

- **Set/unset semantics:** Check that removing an attribute from HCL really clears it when intended. Be suspicious of `Optional+Computed` plus `UseStateForUnknown()` on fields users may remove; it can silently preserve prior state. Also verify explicit empty lists are either accepted and round-trip, kept in their prior form when the API cannot tell them from a missing value (proto3 repeated fields and maps), or rejected with a clear validator.
- **What a read returns decides the schema shape:** Before choosing `Optional`, find out what the API returns for a resource created outside Terraform, from a real read and not from an assumption. If it never returns a value, plain `Optional` is right. If it always returns one, the attribute has to be `Optional+Computed`, or the apply fails with "was null, but now ...". If it returns one only sometimes, the plan modifier decides the rest: `UseNonNullStateForUnknown()` when a null in state must become unknown so the API can fill it in, and `UseStateForUnknown()` when a null in state means the value is truly absent and has to stay absent. A static default is never the answer for a proto wrapper field, because absent is not zero and the default sends a value the resource never had. The one exception: a live probe shows that the API stores and reads back an omitted field and its zero value the same way. Record the probe in the PR. Losing the ability to clear the value is the price of `Computed`: document how to change it, because deleting the line no longer clears it.
- **Plan/state round-trip:** For every schema field touched, trace schema → model → extract/expand → API → flatten → state. Watch for defaults that the API ignores, backend-generated IDs that need `Optional+Computed`, proto `UNSPECIFIED` enum values leaking into state, null vs empty list drift, and schema versions that were not updated together. If an API union treats an omitted or empty list as `all`, default and flatten it to the same known empty list; reject empty lists for branches that require values. A computed-only nested attribute must make every descendant computed-only and remove configuration validators.
- **Prior schema versions freeze every shape they reference:** A resource with `UpgradeState` keeps its old schemas so stored state can still be decoded. A helper that builds attributes is often shared between the current schema and those old ones, so adding or removing an attribute through that helper changes the type of state that is already on disk. Adding a new attribute to a shape that only the current version needs means giving the current version its own schema, model, attribute-type map, expand and flatten, and leaving the shared one alone. Making an attribute optional instead of required, or adding a validator, is safe: neither changes the type. When the current version's type stops matching a prior version's, every state upgrader that carried that value over unchanged has to rebuild it instead, with the new attribute set to null.
- **Import parity after a migration:** An import has no prior state, so the read alone decides each empty value: null, `[]`, or `{}`. The prior-form rule that hides the difference after an apply does not run. When a generated resource replaces a handwritten one, flatten the API response of a UI-made object and compare each empty value with the released read.
- **Empty values with no prior state:** The prior-form rule (`keepPriorEmpty`) runs only when a read has a prior state. A data source, an import, and a state upgrade have none, so flatten alone decides what an empty value reads as. It must read an empty list or map as null, as the resource does. A map of objects that reads as `{}` makes the data source differ from the resource, and makes the plan after a state upgrade show an update. A resource-wide `readEmptyAs: "null"` covers lists, sets, and maps of objects.
- **Null, unknown, and import safety:** Validators and extractors must tolerate `null`, `unknown`, and variable-derived values without panics. Import reads often start with only an ID, so dynamic or required-looking nested values must be hydrated from the backend before conversion.
- **CRUD error paths:** After `resp.Diagnostics.AddError`, return immediately. A failed create/update must not continue into flatten/state writes, because empty IDs or zero-value state can poison later reads and plans. `Delete` treats a confirmed resource-not-found response as success (return with no diagnostic; Framework then drops state). A 404 for a missing route is an error, not proof that the resource is gone. Nil-guard OpenAPI `httpResponse`. Read warns and calls `RemoveResource` only when the resource itself is missing. Update and UpgradeState must not call `RemoveResource`: the Framework then fails with "Missing Resource State After Update" or "Missing Upgraded Resource State". Update returns an error that says the resource no longer exists and that a refresh removes it from state. UpgradeState returns an error that names `terraform state rm`, because a refresh runs the upgrade first.
- **API behavior hidden by generated types:** Do not infer semantics from Go zero values alone. Check for exact numeric/string conversions, time windows that cross midnight, host/domain routing special cases, backend-only defaults, and hard-coded request values that users cannot express in schema.
- **Generator eligibility parity:** A pre-SDK check must run the same model, renderer, template, and generated-Go parsing checks as generation. Do not copy support rules into a separate checker. A missing or incomplete schema must return eligibility issues instead of panicking. A non-singleton Get response must require its path ID field, or refresh can erase the identity needed by later lifecycle calls.
- **Generated-name parity:** Name-collision validation and rendering must call the same normalization functions. Check Terraform field names, Go field names, and Go component type names. Check component names across the full resource graph. Include pairs such as `HTTPServer`/`httpServer` and `foo-bar`/`foo_bar` in collision tests.
- **New-resource Update identity:** Require a non-singleton Update or Replace operation to put its ID in the path. Treat body-only IDs as explicit future migration compatibility for older APIs, not as a default new-API contract.
- **New-resource response shape:** Require Create, Get, and Update REST responses to return the resource directly. Reject response wrappers. In protobuf APIs, use `google.api.http response_body` to expose the resource field directly.
- **Generated resource IDs:** Keep the ID type consistent in Get, Update, Delete, and the resource response. The generic generator supports string, `int32`, and `int64` IDs. Parse numeric import IDs with the matching width and reject invalid text.
- **Request requiredness across lifecycle operations:** Create-required and Update-optional is safe because Terraform still requires the configured value and can send it on every update. Reject Create-optional and Update-required because state can lack the value that every update must send.
- **Behavior overrides (existing-resource mode):** A line in `behavior-overrides.yaml` states released behavior, or a fact that the pinned SDK does not have yet (marked `PINNED-SDK`). A field without a line follows the contract. The generator fails on a line that matches nothing, so delete a `PINNED-SDK` line when the SDK bump makes it unused. Never add a line that keeps a confirmed bug: fix the bug in the generated resource, and list the fix in the changelog. A resource-wide `readEmptyAs: "null"` skips a list that has its own `optional: true` line, because that line sends `[]`. Such a list reads `[]` back, so state on its line how the released resource read an empty value.
- **New oneOf arms need no override line:** The overrides file lists the arms of the released resource. The generator completes it for a new arm of the API: the arm joins the `groups` line that holds two or more arms of its oneOf, and a `requestValueBy` line gives it the enum value that its name gives (`serviceMonitoring` sends `ALERT_DEF_TYPE_SERVICE_MONITORING`). Do not add the new arm to those lists by hand. When the enum has no value of that name, the generator stops with `OVERRIDE_INVALID`: name the enum value in the API after the arm, or add one `requestValueBy` entry. Never let a request leave out the type: the server reads the zero value.
- **Generator identity checks:** When generator behavior changes, compare the old and new semantic version values. A changed version file does not prove that the value changed.
- **Generator output parity:** Keep every generated package in `internal/provider/codegen.go` at the current generator version. Compare regenerated files with committed files on every PR. The version manifest alone does not prove that the generated logic is current.
- **Reused API components:** A generated component can appear in more than one Terraform schema path. When an override adds an attribute, update each schema path because the model and conversion are shared.
- **State projection order:** Restore Terraform-only values from the plan or prior state before an `AfterFlatten` hook runs. The hook must be able to replace them with values from the API before state is written.
- **Computed nested values:** A generated computed-only object or one-of field must use an unknown-capable Framework value such as `types.Object`. A Go struct pointer can represent null, but it cannot represent an unknown plan value and makes Create fail before the API call. For an empty API object with Terraform-only attributes, include those attributes in both the `types.Object` type map and value map.
- **Server values inside request values:** When a resource changes, the Framework plans every computed attribute without a configured value as unknown, also inside a managed object or list item. A change check, an update mask, or an unknown-value guard that compares whole plan and state values then sees a change, or an unknown value, that the user never made. Compare and check only the values that the request sends.
- **Generator request contracts:** Create, Update, and response schemas must be distinct. A missing `required` list means that no field is required: the OpenAPI fork writes the list with `omitempty`, so it cannot write `required: []`. Do not require an explicit list. A required string, list, or map must declare a minimum of 1. Require presence tracking when a required bool or number accepts its zero value. Require it on an optional scalar only when the scalar declares a default that is not its zero value and the zero value is valid (`false` next to a default of `true`): proto3 does not send a zero, so the server stores the default. An enum never needs it. The API returns a field without presence as its zero value, so without a declared default the generator uses the zero value as the server default when it is valid, and reads zero as null when it is not. Do not require a presence marker on a list, a map, or an object: proto3 cannot track presence on a list or map, and a message always has it. A request string pattern becomes a regular-expression validator: Create, Update, and the response must declare the same pattern, and Go (RE2) must compile it. Existing-resource mode ignores patterns, so a released resource gets no new validator. A time that a request sends is `timetypes.RFC3339` and must be in UTC, because the API returns UTC and an offset would read back as other text. A time that only the response has stays a plain string with no validator.
- **Enum and mask precision:** Treat only the exact first `<PREFIX>_UNSPECIFIED` enum value as zero. A nested one-of update requires dotted mask paths to the selected arm.
- **API migration compatibility:** When a resource switches backend (SCIM, REST, gRPC, OpenAPI) or create/update starts calling another service, "HCL unchanged" is not enough. Confirm every old round-trip string still exists on the new API. Write-acceptance of an old name is not enough if GET returns a different canonical name; do not alias in the provider to hide that. List every new RPC and map it to an API-key permission in `mapRoleToPermission`. Extra lookups (name → id) on another service break least-privilege keys even when schema and state stay the same. Acc tests with a full admin key miss this. See `.claude/skills/api-migration-hcl-and-key-compat/SKILL.md`.
- **Regression coverage:** Prefer tests that exercise apply → read → second plan, set → change → remove for optional fields, import, unknown/variable config, and API-returned optional blocks. Many past bugs only appeared on the second plan or on update/import, not on initial create.
- **A state upgrader cannot carry a value whose type changed:** A stored value keeps the type of the schema version that wrote it, so an upgrader that hands `layout`-style nested values to the current schema fails with a value conversion error, and a null value fails the same way. If the resource can read itself from the API, refresh and flatten instead of translating: the read rebuilds every attribute at the current type, so one upgrader serves every prior version and every attribute that changed shape. Test every wired prior version, not only the newest, because the version that breaks is the oldest one nobody exercises.

### Generator migration PRs

When a PR replaces a handwritten resource with a generated one, read and apply the
[generator migration review rubric](docs/generator-migration-review-rubric.md). It applies only to
generator migration PRs. Check the PR's latest head before giving an approval answer.

### API gap fixes

A gap fix makes a change of the management API generate. Use the `fix-api-pr-iac-gap` skill to write one and to review one. Two rules are hard. A gap fix that breaks one of them is wrong, even when every test passes:

- **The API goes first.** The generator is mature. When a new API does not generate, check the contract before the generator. A shape that a generator check refuses on purpose, that an API rule names, or that needs a fact only the backend knows is fixed in the API. The provider takes such a shape only when the API fix would break a stable API.
- **One fix for the shape.** Key the generator on the contract shape, never on a resource, component, or field name. Cover every placement of the shape (top level, nested object, list item, map value, oneOf arm). Test it with a golden contract that has generic names. A gap fix adds no `behavior-overrides.yaml` line, no override key, and no hook.

## Skill maintenance (dynamic)

Project skills live at `.claude/skills/<skill-name>/SKILL.md`. The directory is symlinked from `.cursor/skills` so Cursor users discover the same files; if a future tool needs them, add a similar symlink for that tool's convention rather than duplicating files.

Treat the skills directory as a living knowledge base — when a bug fix or issue reveals non-obvious, repeat-able knowledge, capture it as a skill so future sessions inherit it. Don't capture things already derivable from the code, git history, or this file.

**When to create a new skill** (after finishing the actual fix):
- A bug fix uncovered a footgun that's likely to bite again (e.g., a Plan-Modifier that *must* be set to avoid spurious diffs on a specific attribute type, an SDKv2-vs-framework gotcha, a gRPC enum mapping that breaks silently).
- A repeatable diagnostic procedure emerged (e.g., "to debug a `coralogix_dashboard` import panic, check X, then Y").
- A migration recipe applies to >1 resource (e.g., porting a resource from SDKv2 to plugin-framework).

**When to update an existing skill** instead of creating a new one:
- The fix is a new edge case of an already-documented pattern → append to the existing SKILL.md.
- A documented assumption is now wrong → correct it in place; don't leave stale guidance.

**When NOT to create a skill:**
- One-off fixes with no generalizable lesson.
- Anything covered by Go/Terraform docs or already in this file.
- Vague "be careful with X" advice without a concrete trigger and action.

**Keep skills short** — ~20 lines, index-entry sized. A fresh Claude should read it in 30 seconds and know what to do. If it needs >30 lines, it's probably two skills. Don't include current-state inventories ("attribute X still has the bug") — those rot fast and belong in PR descriptions.

**Skill file layout:**

```markdown
---
name: <kebab-case-name>
description: "Use when <concrete trigger — resource names, error strings, file paths, scenarios>. <One short clause on what it does.> Do NOT use for <obvious anti-pattern, when relevant>."
---

# <Title>

**Trigger:** <when this applies, in one line>

**Fix:** <what to do — code snippet if useful>

**Why:** <one sentence — the underlying reason, so future-you can judge edge cases>
```

**Description format** (frontmatter):
- Always quote the value (single line, in `"…"`). Strict YAML parsers choke on unquoted descriptions that contain colons, parentheses, or other punctuation.
- Start with `Use when …` so it matches the documented Anthropic Skills convention and other agents (Cursor, Codex) discover it consistently.
- Keep under ~200 characters. The description is what tools match against to decide relevance — be specific and concrete, avoid filler.

**Naming:** kebab-case, scoped to the problem, not the resource (e.g., `framework-plan-modifier-for-set-of-objects`, not `fix-alert-bug-2026-04`). A good name reads like an index entry.

**Public surface:** `.claude/skills/` is checked into a public repo and indexed by external tooling. No customer names, no internal-only ticket bodies, no non-public URLs. Treat skills like docs you'd be comfortable showing to anyone who reads the repo.

**Workflow at end of a bug-fix session:**
1. Ask: "did I just learn something a fresh Claude wouldn't?"
2. If yes, check `.claude/skills/` — is there an existing skill to extend?
3. Otherwise, create a new skill. Keep it tight; one specific lesson per skill beats a sprawling catch-all.
4. Commit the skill alongside the fix so reviewers can sanity-check the captured lesson.

## Repo map / where to look first

Use this map to choose the smallest useful reading set before opening broad directories.

- `main.go` wires the muxed provider binary. Read it only when changing provider startup, muxing, or protocol setup.
- `internal/provider/provider.go` is the provider registry and configuration entry point. Start here when adding/removing resources, data sources, provider-level config, or Coralogix region/domain behavior.
- `internal/provider/<domain>/resource_coralogix_<name>.go` and `data_source_coralogix_<name>.go` contain the Terraform schema, model conversion, CRUD/read logic, and flatten/expand behavior for one resource/data source family.
- `internal/provider/*_test.go` at the provider root are acceptance-test entry points. `internal/provider/<domain>/*_test.go` holds package-local tests and fixtures when they exist.
- `internal/clientset/` builds backend API clients and endpoint/auth call properties. Read it when changing SDK client construction, REST clients, region endpoints, provider version, or auth metadata.
- `internal/utils/` holds small shared helpers and constants. Check here before adding cross-resource utilities, but prefer local helpers for resource-specific behavior.
- `examples/resources/coralogix_<name>/resource.tf` and `examples/data-sources/coralogix_<name>/data-source.tf` are user-facing examples and generated-doc inputs. Update them with schema changes that affect configuration.
- `docs/resources/` and `docs/data-sources/` are generated from schemas/examples. Do not hand-edit them; run `make generate` after changing generated docs inputs.
- `docs/guides/` is hand-written documentation and is preserved by the docs generation workflow.
- `.claude/skills/<skill-name>/SKILL.md` stores short, reusable lessons for agent workflows and bug patterns; update or add one only when the fix teaches a repeatable non-obvious lesson.

Provider domain index:

- `aaa/` — API keys, users, teams, groups, group attachments, custom roles, scopes, and IP access.
- `actions/` — notification-center actions.
- `ai/` — AI evaluations and custom evaluations.
- `alerts/` — alerts and alerts scheduler.
- `apm/` — legacy SLO resource/data source (`coralogix_slo`).
- `dashboards/` — dashboards and dashboard folders.
- `data_exploration/` — hosted dashboards and Grafana folders.
- `dataengine/` — archive retentions.
- `dataplans/` — quota allocation rule sets and TCO policy resources.
- `enrichment_rules/` — enrichments, data enrichments, and data sets.
- `events2metrics/` — events-to-metric resources.
- `integrations/` — integrations and webhooks.
- `logs/` — log archive resources.
- `metrics/` — metric archive resources.
- `notifications/` — connectors, presets, and global router.
- `parsing_rules/` — parsing rules and rules groups.
- `recording_rules/` — recording rules group sets.
- `slo_mgmt/` — SLO v2 resource/data source (`coralogix_slo_v2`).

Quick navigation patterns:

```bash
rg "coralogix_<resource_name>" internal/provider examples
rg "NewClientSet|<client_or_service_name>" internal/clientset internal/provider
rg "<schema_attribute_name>" internal/provider/<domain> examples
```
