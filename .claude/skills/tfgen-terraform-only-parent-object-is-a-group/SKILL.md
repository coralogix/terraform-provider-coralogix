---
name: tfgen-terraform-only-parent-object-is-a-group
description: "Use when a released attribute holds an API field inside an object that the API does not have, such as schedule.active_on for the alert activeOn, and a hook or an extraAttributes object builds it by hand."
---

# A Terraform-only parent object is a group

**Trigger:** The released schema shows an API field one level deeper than the API holds it (`schedule = { active_on = {...} }` for the field `activeOn`), and the generated resource uses `skip` plus a hand-written `extraAttributes` object and hooks to build it.

**Fix:** Use the existing `groups` key with one field. No new key is needed.

```yaml
groups:
  schedule:
    fields: [activeOn]
    optional: true            # the released parent is optional
    markdownDescription: ...
types:
  AlertDef:
    fields:
      activeOn: {required: true, markdownDescription: ...}  # required inside the parent, as released
```

Then delete the `skip` line and the `extraAttributes` object, and compare the generated schema block with the released one. Keep a Terraform-only value inside the object as an `extraAttributes` string of the nested component, with a `default`: flatten keeps it from the plan or the state, and a state upgrade copies it from the prior state.

**Why:** A group is a Terraform object that holds top-level fields of the resource. Expand and flatten move its fields into the API object that holds them, so a new API field in the nested component appears without a hand edit.
