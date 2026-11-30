---
name: tfgen-manifest-fail-closed
description: "Use when a generated resource has no manifests/<type_name>.json, when TestManifestClassifies* fails, or when a field line key, tfAttr field, or convField field is added in tools/iac-codegen. Keeps the manifest builder fail-closed."
---

# A manifest never describes a read that it does not understand

**Trigger:** tfgen printed `MANIFEST_UNSUPPORTED`, or you added a key to a field line, or a field to `tfAttr` or `convField`.

**Fix:** Classify the new key or field in `internal/generator/manifest.go`: *read* (the builder uses it), *neutral* (it cannot change what a read shows), or *refused* (no manifest until the format has the shape). Update the lists in `TestManifestClassifiesEveryFieldKey` and `TestManifestClassifiesEveryConversionField`. To give a resource a manifest, state its behavior with a generator key that both the generated code and the manifest read. Example: `dropItemWhen` and `readZeroAs` replaced the quota hook.

**Why:** A hook is Go code that the generator cannot run. `readhooks.go` finds `BeforeFlatten`, `AfterFlatten`, `AfterGet`, `AfterRead`, and a wrapper that replaces `Read`, `Create`, `Update`, or `ImportState`. A manifest that ignored them would tell a renderer to print what the provider hides.

**Test input:** `check-tests-unchanged.sh` blocks edits of shared `testdata`. A fixture that needs a new SDK service adds it to a copy of the synthetic provider in the test (`dropThingInput`).
