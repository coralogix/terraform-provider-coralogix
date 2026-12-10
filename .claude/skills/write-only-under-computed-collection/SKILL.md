---
name: write-only-under-computed-collection
description: "Use when a credential sits inside a Computed list or a set (preset or connector config_overrides templates) and a nested _wo attribute fails the schema. Use a root writeOnlyInto map."
---

# Write-only value under a computed list or a set

**Trigger:** A secret field lives inside an Optional+Computed list of objects, or inside a set. A `WriteOnly` child there fails schema validation: the Framework rejects any write-only descendant of a Computed nested attribute or of a set.

**Fix:** Put a map of strings at the resource root and let the generator do the rest. In `behavior-overrides.yaml`:

```yaml
extraAttributes:
  config_overrides_templates_wo:
    elementType: string
    writeOnly: true
    writeOnlyInto: {set: configOverrides.messageConfig.fields, name: fieldName, value: template, versions: config_overrides_templates_wo_versions}
  config_overrides_templates_wo_versions: {elementType: int64, inUpdate: true}
```

The key is `<index>.<name>`, one index per list on the way. The generated resource merges before Create/Update, drops the items on read, and validates keys. Give `acceptance.yaml` values keyed on index 0.

**Why:** No hook means later API changes still regenerate with zero hand edits. The connector still uses its older handwritten hooks.
