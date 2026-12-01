---
page_title: "Migrate coralogix_slo to coralogix_slo_v2"
---

# Migrate `coralogix_slo` to `coralogix_slo_v2`

The `coralogix_slo` resource and data source are deprecated. They manage an APM Service SLO. Use `coralogix_slo_v2` instead. It manages the same kind of SLO in the SLO service.

`coralogix_slo_v2` creates a **new SLO**. It does not take over the old one. The new SLO has a new ID and starts with no history. You must rewrite the HCL by hand.

Legend: ✅ works the same, ⚠️ works but behaves differently, 🔴 no equivalent today.

## What you can migrate

| `coralogix_slo` | `coralogix_slo_v2` | |
|---|---|---|
| `type = "error"` | `sli_definition.request_based.apm.availability = {}`, plus a span kind filter | ⚠️ add the filter yourself, see [Error SLO](#error-slo) |
| `period = "7_days"`, `"14_days"`, `"30_days"` | `window.slo_time_frame` with the same value | ✅ |
| `filters` with `compare_type` `is`, `starts_with`, `ends_with`, `includes` | `selector.filters` with `match_operator` of the same name | ✅ |
| `service_name` | `selector.services = [...]` (exactly one service) | ✅ |
| `target_percentage` (0 to 99) | `target_threshold_percentage` | ✅ |
| `name`, `description` | `name`, `description` (optional in v2) | ✅ |
| `type = "latency"` with `threshold_symbol_type = "greater"` | `request_based.apm.latency.threshold_ms` | ⚠️ unit and rules differ |
| Filter `field` | Filter `key` | ⚠️ depends on your APM metric source |
| Create, update, import, destroy | The same | ✅ |
| Data source `coralogix_slo` | Data source `coralogix_slo_v2` | ✅ |

New in v2, with no v1 equivalent: targets with decimals (`99.9`, `99.99`; v1 allows whole numbers only) and the time frames `1_day`, `21_days`, `28_days` and `calendar_month`. The docs recommend 28 days for reporting. For a `30_days` or `7_days` v1 SLO, keep the same value in v2.

<!-- CONFIRM WITH BE before merge: latency mapping (request_based.apm.latency, from `greater`). -->

## What you cannot migrate

| `coralogix_slo` | Why | What to do |
|---|---|---|
| `target_percentage = 100` | v2 rejects a target of 100. The error budget would be zero. | Use a lower target, for example `99.99`. |
| More than 20 filters | v2 allows at most 20 filters and 50 values per filter. | Reduce the filters. |
| `threshold_symbol_type` other than `greater` | v2 latency has one meaning: a request is good when its latency is at or below the threshold. v1 on span metrics also accepts only `greater`. | There is no migration for the other symbols. |
| The `status` attribute | v1 always returns `unspecified`. v2 has no such field. | Remove it from your outputs. Use an SLO alert instead. |
| The `remaining_error_budget_percentage` attribute | v1 always returns `100`. v2 has no such field. | Remove it from your outputs. Use an SLO alert instead. |
| The old SLO ID and its history | The new SLO has a new ID. It does not copy past data. | Run both SLOs side by side. See [Roll out](#roll-out). |

## Fix before you migrate

- **A `service_name` that is not in the APM Service Catalog.** v1 accepted any name, so such an SLO never had data. v2 rejects it with "services not found in catalog". Correct the name, or delete the SLO.

## Rewrite the HCL

### Error SLO

Before:

```hcl
resource "coralogix_slo" "checkout" {
  name              = "checkout_errors"
  description       = "Errors of checkout"
  service_name      = "checkout"
  type              = "error"
  target_percentage = 99
  period            = "30_days"
}
```

After:

```hcl
resource "coralogix_slo_v2" "checkout" {
  name                        = "checkout_errors"
  description                 = "Errors of checkout"
  target_threshold_percentage = 99
  product_type                = "apm"
  sli_definition = {
    request_based = {
      apm = {
        selector = {
          services = ["checkout"]
          filters = [
            # Span metrics. On E2M, use key = "spanKind" and values = ["server", "consumer"].
            { key = "span_kind", match_operator = "is", values = ["SPAN_KIND_SERVER", "SPAN_KIND_CONSUMER"] },
          ]
        }
        availability = {}
      }
    }
  }
  window = {
    slo_time_frame = "30_days"
  }
}
```

Rules:

- v1 counted only server and consumer spans. It added this filter to every SLO without showing it. v2 availability counts all span kinds. Add the filter to keep the same numbers.
- If the v1 SLO already filters on span kind, v1 did not add the filter. Migrate your own span kind filter instead. In v1, that filter has `field = "span_kind"` (span metrics) or `field = "tags.span.kind"` (E2M).
- A latency SLO does not need this filter. v2 latency counts only server and consumer spans already.

### Filters

Before:

```hcl
filters = [
  { field = "operationname", compare_type = "starts_with", field_values = ["GET /api"] },
  { field = "env", compare_type = "is", field_values = ["prod", "staging"] },
]
```

After:

```hcl
selector = {
  services = ["checkout"]
  filters = [
    { key = "operationname", match_operator = "starts_with", values = ["GET /api"] },
    { key = "env", match_operator = "is", values = ["prod", "staging"] },
  ]
}
```

Rules:

- Set `match_operator` on **every** filter. v2 rejects one list that mixes filters with and without it.
- A v2 filter matches the text as it is. v1 put `starts_with`, `ends_with` and `includes` values into a regular expression. A value such as `a.b` can match more text in v1.
- The filter key depends on your APM metric source:
  - **Span metrics:** keep the old `field` as the `key`. v2 does not check the key. A wrong key gives no error. Check in the UI that the filter matches the spans you expect.
  - **E2M:** the `key` must be a label of the service catalog span duration metric. Replace every character that is not a letter, digit or `_` with `_`. For example, `tags.env` becomes `tags_env`. The API rejects an unknown key.

<!-- CONFIRM WITH BE before merge: the E2M error text. -->

### Latency SLO

Before:

```hcl
resource "coralogix_slo" "checkout_latency" {
  name                   = "checkout_latency"
  description            = "Latency of checkout"
  service_name           = "checkout"
  type                   = "latency"
  threshold_microseconds = 200000
  threshold_symbol_type  = "greater"
  target_percentage      = 99
  period                 = "7_days"
}
```

After:

```hcl
resource "coralogix_slo_v2" "checkout_latency" {
  name                        = "checkout_latency"
  description                 = "Latency of checkout"
  target_threshold_percentage = 99
  product_type                = "apm"
  sli_definition = {
    request_based = {
      apm = {
        selector = { services = ["checkout"] }
        latency  = { threshold_ms = 200 }
      }
    }
  }
  window = {
    slo_time_frame = "7_days"
  }
}
```

Rules:

- `threshold_ms` is `threshold_microseconds` divided by 1000. It allows at most 3 decimal places.
- On **span metrics**, the threshold must be a bucket bound of the service. The API error lists the allowed values, for example `1, 4, 10, 20, 50, 100, 200, 500, 1000, 2000, 5000` ms. v1 had the same rule, so a threshold that worked in v1 works in v2.
- On **E2M**, any threshold is accepted.

## Roll out

1. Add the `coralogix_slo_v2` resource next to the old one. Do not remove the old one yet.
2. Run `terraform apply`. The new SLO has a new ID.
3. Wait for one full SLO window. The new SLO collects data from the moment you create it. For a `7_days` SLO, wait 7 days.
4. Update the places that use the old ID, such as alerts. Use `coralogix_slo_v2.<name>.id`.
5. Remove the `coralogix_slo` block and run `terraform apply`. This deletes the old SLO.

Two SLOs can have the same name. You do not have to rename the new one.

## Check the result

After you create the new SLO, run `terraform plan`. The plan must show no change.

To bring an SLO that exists already under Terraform control, import it by ID:

```shell
terraform import coralogix_slo_v2.checkout <slo-id>
```
