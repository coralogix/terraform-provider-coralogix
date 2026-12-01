---
name: refresh-upgrade-drops-kept-value-of-other-type
description: "Use when you add an attribute to a hand-defined object (override `attributes:`) of a generated resource that upgrades old state by refresh, and TestAlertStateUpgrade shows the schedule or another kept value reset."
---

# A kept value of an older type is dropped silently

**Trigger:** you add a nested attribute (for example `schedule.active_on.time_zone`) to an object that `behavior-overrides.yaml` defines by hand, and a prior schema (`alert_schema.V1`, `V2`) still has the old object. After the upgrade, values that a hook takes from the prior state (the `utc_offset` of the schedule) read as their defaults, and the first plan is not empty.

**Fix:** add the same attribute, as a plain `Optional`, to the object of every prior schema that has it. Old state JSON has no key for it and decodes it as null. Then the generated `setStateKept` finds the same type in the prior value and keeps it. Test every prior version with `TestAlertStateUpgrade` (`internal/provider/alert_state_upgrade_test.go`).

**Why:** `setStateKept` copies a kept object only when its type equals the current type. A type that differs is skipped with no error, so the hook runs without the prior value.
