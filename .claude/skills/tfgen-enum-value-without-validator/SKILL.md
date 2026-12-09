---
name: tfgen-enum-value-without-validator
description: "Use when a generated acceptance test sends a made-up text such as \"acc-xxxx-priority\" to an enum field and the API answers 400 invalid value for enum field. Pick enum values from the contract, not from validators."
---

# An enum without a validator still holds an enum

**Trigger:** A staging test fails with `400 ... invalid value for enum field <name>: "acc-...-<name>"`. The attribute belongs to a released resource with `validators.inferred: false`, and its enum has no `enums` line, so the schema has no `OneOf` validator.

**Fix:** In `tools/iac-codegen`, decide that an attribute is an enum from the contract (`tfAttr.ContractEnum`, `tfAttr.EnumChoices`) through `enumSpellings`, never only from its validators (`enumValues`). Keep the contract values on the attribute where the type is read (`setType`, `collection`), and clear them where an attribute is shared by arms (`scalarArmChecks`).

**Why:** `inferred: false` removes the validators, but the API still parses the field as an enum. A cross-field rule (one value not accepted next to another) is an API fact: it goes in `iac/knobs.yaml` of the API repository (`valueRequires`, `examples`), not in the provider.
