---
name: fix-api-pr-iac-gap
description: "Use when you are given an API PR (a PR URL from the management API repo) whose Terraform preview is red, or that needs provider work before Terraform can generate it: first decide if the API contract is the problem, then make one general generator fix that passes tfgen check, generate, and the targeted acceptance tests locally, open the provider PR, and post one gap-fix marker comment on the API PR. Also use it to review a gap-fix PR. Do NOT use when the fix belongs in the API proto (the backend owns that)."
---

# Fix an IaC gap for an API PR

**Trigger:** someone gives you an API PR URL. Its Terraform preview failed (cheap tier: `tfgen check`; full tier: generate, unit tests, or staging tests), or the field cannot reach Terraform without provider work.

**Input:** the API PR URL. Take the repository and the number only from that URL. Never write the URL, the PR number, a Jira key, or a DEV field name into this repository: no code, comment, commit message, changelog line, or provider PR body. This repository is public, and the API repository is private.

**Two hard rules.** A gap fix that breaks one of them is wrong, even when every test passes.

1. **The API goes first.** The generator is mature. When a new API does not generate, the contract is usually the problem. Fix the API, not the generator. Step 2 decides.
2. **One fix for the shape, not for the resource.** The next API with the same shape must generate with no provider work. Step 4 says how.

**Scope.** The rules hold for every change that makes an API reach Terraform: an API PR, a backend change with no PR, or a published API that a new PR exposes. With no API PR, follow the same steps and skip the marker. A migration of a released resource from handwritten to generated code is different. Step 2 still asks if the API should change. When the API is stable or deprecated and cannot, an override line or hook may state the released behavior: the "no new override line" rule of step 4 is for new surface. The migration follows its own rules, and `docs/generator-migration-review-rubric.md` applies. In an incident on a released resource, tell the user the API fix and a workaround. A stopgap here is the user's call.

## Steps

1. **Read the failure.** `gh pr view <API PR URL> --comments`. Use the newest comment that has the marker `<!-- terraform-dev-preview-comment -->`. Note the resource, the tier, the failing stage (`check`, generate, unit tests, or staging tests), and the failure codes (`CONTRACT_MISMATCH`, `IAC_HINT_INVALID`, `READ_DROPS_VALUE`, ...).
2. **Decide who owns the fix. Check the API first.** Answer these questions in order. The first "yes" means the API owns the fix.
	- **Does the generator refuse the shape on purpose?** A `check` code whose remediation names the contract is a rule, not a gap. Examples: `RESPONSE_WRAPPER_UNSUPPORTED`, `UPDATE_ID_IN_BODY_UNSUPPORTED`, `FIELD_SERVER_DEFAULT_UNDECLARED`, `FIELD_SERVER_FILLED_UNSUPPORTED`, `FIELD_ECHO_ON_UPDATE_UNSUPPORTED`. Never relax, skip, or add an exception to such a check for one API. A remediation that only says the shape is unsupported ("Use a resource shape that the renderer supports") names no rule: go on to the next questions.
	- **Does an API rule name the shape?** Read these sections of `CLAUDE.md` in the API repository: "IaC contract", "Server-chosen value", "Update contract", "Required presence", "Required value", and "Field contract". The shape is still an API shape when it passes the API lint only through a baseline line. Typical shapes:
		- Create or Update returns `{"widgetId": "..."}` or a wrapper, not the Get resource.
		- The id is in the body or the query, not in the path of Get.
		- Update takes a field (often a list item `id`) that Create does not take.
		- A request field has another name or shape in the response.
		- The server picks a value that the contract does not declare: `was null, but now "X"`.
		- A "not found" read answers with another status than 404.
	- **Is the owner of a staging failure `API`?** See the owner column in `tools/iac-codegen/README.md`, "Failure lines". The owner stays `API` even when provider code could hide the failure.
	- **Does the fix need a fact that only the backend knows?** Examples: a valid test value, a default, how the server matches list items, how it normalizes a value. The API states it in the contract, or in `iac/knobs.yaml` of the API repository. A new override key that a person must set for one resource (`matchBy`, `onePerValue`, `importIgnore`) is this case.
	- **Do you know that the same API needs a fix in more than one generator** (Terraform, operator, MCP, View as Code)? Then the contract is the problem.

	Three more facts for this step:

	- Read the rules of the API repository's current `master`, not of the API PR's branch. A rule can be newer than the PR.
	- Support in the generator does not make a shape valid. The generator can support a shape from before the API rule existed. For new surface, the API rule wins.
	- A fact can have nowhere to go: no contract field, extension, or knob can state it yet. Then the fix is a new knob in the API repository (our pipeline). Stop and tell the user.

	**Exception: the API fix would break a published API.** A DEV element can change freely, and a new field or a new API is DEV. So the API fix of new surface is never breaking. A stable shape cannot change in a way that breaks clients (`oasdiff breaking` fails it in the API repository): remove or rename a field, add a wrapper, move an id, make a client field `OUTPUT_ONLY`. A preview shape has no compatibility guarantee, but it changes only in an API PR of its own: ask the user. Look for a non-breaking API fix first. Example: keep the field, and add a read-only `effective<Name>` field for the value that the server picks. Only when no such fix exists does the provider take the shape. The fix is still general (step 4), and the PR body names the stable path and the break.

	- Breaking means anything that a client of the stable API can see: a removed, renamed, or retyped field, a moved property, a new required field, another status code or error.
	- A deprecated API (an operation with `deprecated: true`, or a `DEPRECATED` restriction) never changes. Treat it as stable.
	- A new path next to a deprecated old one is a new API, not a fix. Ask the user.
	- When the API PR already breaks the same stable path, ask the user to put the API fix into that break.
	- When the exception applies but the fix needs a per-resource fact, stop and ask the user.

	When the API owns the fix: **stop.** Tell the user the code, the JSON path, the rule that the shape breaks, and the API fix. Post nothing. Example:

	```text
	CONTRACT_MISMATCH: Create returns {"widgetId": "..."}, Get returns the widget.
	Rule: write-resource (Create and Update return the component that Get returns).
	API fix: response_body: "widget" on the Create binding. No provider change.
	```

	- Our pipeline in the API repository is wrong (OpenAPI generator, lint, preview script): **stop here too,** and tell the user. That fix happens in the API repository, and it posts its own marker there.
	- The provider is wrong or lacks support for a valid contract: continue. Example: a closed list in an overrides file (`groups`, `requestValueBy`) that a new oneOf arm or enum value outgrows (step 4).
3. **Reproduce locally.** Build the candidate spec of the API PR head as the API repository's Terraform preview does. Run `go run ./cmd/tfgen check --resource <r> --openapi <candidate>` from `tools/iac-codegen` first. Then reproduce the failure at the stage that the preview reported. It must fail the same way:
	- `check` (cheap tier): `tfgen check` fails.
	- Generate: `tfgen generate` for the resource fails. When generation needs SDK symbols that no release has, use the `tfgen-generate-against-candidate-sdk` skill.
	- Unit tests: `go build ./... && go vet ./...` or the resource's unit tests fail after generation.
	- Staging tests: the targeted `make testacc TESTARGS='-run=<test of the resource>'` fails.

	A later stage can fail while `tfgen check` passes. That is expected.
4. **Fix the shape in the generator.** Follow `CLAUDE.md` and the other skills.
	- **Name the shape first.** Write one sentence in contract words, with no resource name. Good: "an optional nested object that the response lists in `required`". Bad: "the `schedule` block of `coralogix_alert`".
	- **Key the code on the contract.** Decide from what the spec says: types, `required`, `readOnly`, `default`, the oneOf form, an `x-` extension. Never decide from a resource, component, operationId, path, or field name. No name heuristic such as `strings.Contains(name, "label")`. A name convention that the contract documents is part of the contract: `updateMask`, `requestId`, an enum value named after its oneOf arm. Guessing a meaning from part of a name is the heuristic.
	- **Cover every placement.** The shape can sit at the top level, in a nested object, in a list or set item, in a map value, and in a oneOf arm. Each placement generates right, or stops at `check` with a code. Nothing generates wrong in silence.
	- **One rule, every reader.** `check`, `generate`, and the change probe use the same model code (see "Generator eligibility parity" in `CLAUDE.md`). Never put a rule in only one of them.
	- **No new override line, override key, or hook.** A gap fix adds no line to `behavior-overrides.yaml` and no new key to `internal/overrides`. A line of `behavior-overrides.yaml` states released behavior only. A new key that a person must set per resource is a fact that the API must state (step 2). A line in `acceptance.yaml` is only for test setup that the API cannot state (a prerequisite resource, an environment variable). Adding an item to an existing line counts as a new line. A closed list in an overrides file (`groups`, `requestValueBy`) that a new oneOf arm or enum value outgrows is a generator gap: the generator completes the list from the contract. If you still think that you need one of these, stop and ask the user.
	- **Test with a made-up contract.** Add or extend a golden contract with generic names (`thing`, `widget`) in `internal/generator/testdata`. Do not copy the real resource. See the `generator-key-needs-golden` skill.
	- **Sweep the other resources.** Search the full spec of the API repository (`apidocs.swagger.json`, every tier) for other components with the same shape. Run `tfgen check` for each resource that has it. Each one passes, or fails for another reason that you state.
5. **Prove it passes locally.** All of these must pass:
	- `tfgen check` on the candidate spec.
	- `tfgen generate` for the resource, then `go build ./... && go vet ./...`.
	- `go test ./...` in `tools/iac-codegen` when the generator changed, and the golden diff check of its README.
	- The sweep of step 4.
	- No resource-specific name in the generator code: `git diff origin/master -- tools/iac-codegen ':!**/testdata/**' ':!**/*_test.go'` holds no resource, component, or field name of the API change.
	- The targeted `make testacc TESTARGS='-run=<test of the resource>'`. Record test names and pass/fail only.
6. **Open the provider PR.** Use the `create-pr` skill. The body describes the provider change in provider words, with nothing from the API PR (see **Input**). It has this section:

	```markdown
	## Generality
	- Shape: <one sentence in contract words>
	- Placements: top level, nested object, list item, map value, oneOf arm (each generated or refused at check)
	- Other resources with the shape: <released resource names, and the tfgen check result of each>
	- Why not the API: <the step 2 question that pointed here, or the stable path that the API fix would break>
	```

7. **Post one marker comment on the API PR.** See **Marker**. Show the comment to the user and wait for approval before you post it. When step 2 gave part of the change to the API, post the marker for the part that you fixed here, and tell the user about the rest.

## Review a gap-fix PR

Ask the questions in this order. The first "no" is a finding.

1. **Is this repository the right owner?** Apply the step 2 questions to the shape. If one says "API" and the API fix does not break a stable API, request the API fix instead. A passing build does not change this.
2. **Is the shape named?** The PR body has the **Generality** section, and the shape sentence names no resource.
3. **Is the code keyed on the contract?** No resource, component, operationId, path, or field name in the generator code, and no name heuristic.
4. **Is every placement covered?** Each one generates right or stops at `check`.
5. **No new override line, override key, or hook?**
6. **Is there a golden contract with generic names, and a sweep result?**

## Marker

Pick `where` from the files that the provider PR changes. If more than one applies, use the first one in this list:

| `where` | Files |
| --- | --- |
| `generator` | `tools/iac-codegen/**`, except `testdata/`, golden output, and `README.md` |
| `overrides` | A file in `internal/provider/generated/<r>/` that has no `Code generated ... DO NOT EDIT.` header (`behavior-overrides.yaml`, `acceptance.yaml`, `upgrade-attributes.yaml`), a hook, or other handwritten code under `internal/provider/` |

A PR that changes only generated files (files with the header), `go.mod`, `go.sum`, `CHANGELOG.md`, or docs gets no marker. That delivery needed no code change by us.

Post exactly this shape, with `gh pr comment <API PR URL> --body-file <file>`:

```markdown
<!-- iac-gap-fix:v1 {"tool":"terraform","pr":1044,"where":"generator","codes":["CONTRACT_MISMATCH"]} -->
IaC follow-up: terraform-provider-coralogix#1044 changes the generator so this change generates (CONTRACT_MISMATCH).
```

- One comment per provider PR. A second provider PR for the same API PR gets its own comment. The tracking counts all markers of one API PR and tool as one delivery, and takes the biggest `where` (`generator` before `overrides`).
- Post it when the provider PR opens. The merge time is read from GitHub later.
- No `@` mentions.

**Why:** the team tracks which API changes reached Terraform with no provider work, and which needed a generator or override change. Only the person who fixed the gap knows the cause for sure. The marker records it on the API PR, so this public repository holds nothing from that PR.
