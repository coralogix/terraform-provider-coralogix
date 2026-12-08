---
name: tfgen-unskip-oneof-arm
description: "Use when removing a skip or unsupportedArms line so a generated resource supports a oneOf arm that the UI can set. Lists the places that still hide or reject the new arm."
---

# Un-skipping a oneOf arm of a generated resource

**Trigger:** You delete `skip: true` or an `unsupportedArms` entry for an arm in `behavior-overrides.yaml`, regenerate, and the build passes.

**Fix:** Check these, in this order:
- A sibling arm that was `inline` + `required: true` must lose `required`, and the group needs a `validators: [{exactlyOneOf: [<new arm>]}]` line on the inlined field, or no rule requires one arm.
- Hand-written `exactlyOneOf` lists on each arm (the webhook style) must name the new arm: those validators fire on null arms too, so a config that sets only the new arm fails.
- A `distributeTo.keep` path that names the old arm makes flatten drop items of the new arm, and expand refuse them.
- A sibling field that was `required` because the old arm needed it (`query_definitions` next to a deprecated `query`) becomes optional with an `atLeastOneOf`.
- Hooks that switch on the arm (`releasedWebhookType`) or walk one fixed path (`notification_group`) need the new arm or path.
- Typed arms (`typedArms`, `inline` on a oneOf with a required `type`) cannot become optional: leave such an arm skipped.

Run the generated `TestConfigsValidate*Generated` tests: they set every arm and catch the first two.

**Why:** The skip line hid the arm in every place at once; removing it only changes the generated code, not the overrides and hooks that assumed the arm was absent.
