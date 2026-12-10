---
name: generator-key-needs-golden
description: "Use when adding a generator key or branch in tools/iac-codegen. Cover it with a golden fixture. Do NOT use for a resource-only override line."
---

# A new generator key needs a golden

**Trigger:** A new key or branch in `tools/iac-codegen` (a field line, an enum line, or a convert or schema branch).

**Fix:** Add or extend a fixture under `internal/generator/testdata`. `customthing` covers custom methods, root and nested `requestValue`, `readNullAs`, string `readEmptyAs`, `requireOne`, `readRejected`, unwrap, and a missing enum that reads as the field's string `default`. `sharedthing` covers the data source `readEmptyAs: value` line and `lookup: [id, name]` with a summary List and `duplicateNames: first`, `thing` covers the automatic name lookup of a full List, and `legacything` covers `dataSource: {}`, and `defaultthing` covers the object, null, and empty-list-of-objects defaults, and `getthing` covers `getHooks` (the `Get` and `AfterGet` hooks, in the resource and the data source). `secretthing` covers `writeOnlyInto` (a write-only map whose values go into a set inside a computed list), with a runtime test of Create, Read, Update, and the key checks. `iacthing` covers the `openapiv3_field.iac` knobs (`examples`, `required_by_api`, `conflicts_with`, `requires`, `arm_fixed`) in the generated acceptance test: run `go test ./internal/generator -run TestGoldenAcceptanceIaCThing -update`. Run `go test ./internal/generator -run TestGoldenOutput<Name> -update` and commit the golden. A second run without `-update` must pass.

**Why:** A key that only a resource's generated files show can change without a test noticing.
