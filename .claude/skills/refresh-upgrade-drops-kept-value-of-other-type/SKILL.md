---
name: refresh-upgrade-drops-kept-value-of-other-type
description: "Use when you add an attribute to a hand-defined object (override `attributes:`) of a generated resource that upgrades old state by refresh, or when a state upgrade resets a kept value such as the alert schedule offset."
---

# A kept value of an older type must be rebuilt, not dropped

**Trigger:** you add a nested attribute (for example `schedule.active_on.time_zone`) to an object that `behavior-overrides.yaml` defines by hand. A prior schema (`alert_schema.V1`, `V2`) keeps the old object, so the kept value in the prior state has an older type.

**Fix:** leave the prior schemas frozen. The generated `keptAs` (template `resource.go.tmpl`) rebuilds the kept object in the current type: it copies the attributes that both types have and sets a new one to null. Nothing else to edit. Test every prior version with `TestAlertStateUpgrade` (`internal/provider/alert_state_upgrade_test.go`).

**Why:** the old code copied a kept object only when its type equalled the current type. A type that differed was skipped with no error, so a hook never saw the prior value, and the first plan after the upgrade showed a change.
