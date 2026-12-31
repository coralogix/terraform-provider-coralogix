# Unreleased

#### resource/coralogix_saved_pathway
- CHORE: Regenerate from the API contract of Management SDK `v1.9.4-0.20261229093222-40524d1fcfc7`.

#### resource/coralogix_saved_heatmap
- CHORE: Regenerate from the API contract of Management SDK `v1.9.4-0.20261229093222-40524d1fcfc7`.

#### resource/coralogix_saved_funnel
- CHORE: Regenerate from the API contract of Management SDK `v1.9.4-0.20261229093222-40524d1fcfc7`.

# Release 3.38.0

#### resource/coralogix_group
- DOCS: `display_name` now documents the characters the groups API rejects (`<`, `>`, `&`, `"`, `'`, `` ` `` and control characters U+0000 to U+001F, U+007F to U+009F), and that the rule applies only on create and rename.

#### data-source/coralogix_configuration_group
- FIX: A `metadata` map, or an `agent_selector.attributes` map, without items reads as null instead of `{}`, so an expression such as `length()` on it needs a null check.
- FEAT: Add `family.agent_status_counts`, `family.agent_status_counts.applied`, `family.agent_status_counts.applying`, `family.agent_status_counts.failed`, `family.agent_status_counts.unmanaged` from the API contract of Management SDK `v1.9.4-0.20261223142852-c45f1a4234c8`.
- FEAT: Add `family.preset.agent_selector_override` from the API contract of Management SDK `v1.9.4-0.20261227152234-1c5767c15f62`.

#### resource/coralogix_configuration_group
- FIX: Importing a group that has no `family.preset.metadata`, `family.raw.metadata`, or `agent_selector.attributes` no longer plans a change from `{}` to null.
- FEAT: Add `family.agent_status_counts`, `family.agent_status_counts.applied`, `family.agent_status_counts.applying`, `family.agent_status_counts.failed`, `family.agent_status_counts.unmanaged` from the API contract of Management SDK `v1.9.4-0.20261223142852-c45f1a4234c8`.
- FEAT: Add `family.preset.agent_selector_override` from the API contract of Management SDK `v1.9.4-0.20261227152234-1c5767c15f62`.

#### resource/coralogix_view
- FIX: Importing a view that has a filter without `selected_values` no longer plans a change from `{}` to null.

#### provider
- CHORE: Pin Management SDK `v1.9.4-0.20261222154641-d1c1dfe50862`. No generated resource changes. Handwritten resources that read API data with the SDK types, such as the `content_json` of `coralogix_dashboard`, use this version.

#### data-source/coralogix_dashboard
- FEAT: Add `layout.sections.rows.widgets.definition.dynamic.visualization.table.settings.column_sort`, `layout.sections.rows.widgets.definition.dynamic.visualization.table.settings.column_sort.field`, `layout.sections.rows.widgets.definition.dynamic.visualization.table.settings.column_sort.field.keypath`, `layout.sections.rows.widgets.definition.dynamic.visualization.table.settings.column_sort.field.scope`, `layout.sections.rows.widgets.definition.dynamic.visualization.table.settings.column_sort.order_direction` from the API contract of Management SDK `v1.9.4-0.20261222135219-44be98956639`.
- DOCS: List the Terraform values of every enum attribute. Some descriptions named only the API values, which the provider rejects.

#### resource/coralogix_dashboard
- FEAT: Add `annotations.reference`, a link to an annotation of another dashboard, and `annotations.source.built_in`, the built-in deployments and custom events annotations. `annotations.name` is optional on an annotation with `reference`.
- FEAT: Add `layout.sections.rows.widgets.definition.dynamic.visualization.table.settings.column_sort`, `layout.sections.rows.widgets.definition.dynamic.visualization.table.settings.column_sort.field`, `layout.sections.rows.widgets.definition.dynamic.visualization.table.settings.column_sort.field.keypath`, `layout.sections.rows.widgets.definition.dynamic.visualization.table.settings.column_sort.field.scope`, `layout.sections.rows.widgets.definition.dynamic.visualization.table.settings.column_sort.order_direction` from the API contract of Management SDK `v1.9.4-0.20261222135219-44be98956639`.
- DOCS: List the Terraform values of every enum attribute. Some descriptions named only the API values, which the provider rejects.
- CHORE: Regenerate from the API contract of Management SDK `v1.9.4-0.20261223142852-c45f1a4234c8`.

#### data-source/coralogix_alert
- FEAT: Add `case_settings.overrides.auto_resolve`, `case_settings.overrides.auto_resolve.enabled`, `case_settings.overrides.auto_resolve.inactive_period`, `case_settings.overrides.resolution_snooze_period`, `case_settings.overrides.suppression_period` from the API contract of Management SDK `v1.9.4-0.20261222135219-44be98956639`.
- FEAT: Add `type_definition.olly_watcher`, `type_definition.olly_watcher.environments`, `type_definition.olly_watcher.no_data_policy`, `type_definition.olly_watcher.no_data_policy.auto_retire_seconds`, `type_definition.olly_watcher.no_data_policy.state`, `type_definition.olly_watcher.services` from the API contract of Management SDK `v1.9.4-0.20261223142852-c45f1a4234c8`.

#### resource/coralogix_alert
- FEAT: Add `case_settings.overrides.auto_resolve`, `case_settings.overrides.auto_resolve.enabled`, `case_settings.overrides.auto_resolve.inactive_period`, `case_settings.overrides.resolution_snooze_period`, `case_settings.overrides.suppression_period` from the API contract of Management SDK `v1.9.4-0.20261222135219-44be98956639`.
- FEAT: Add `type_definition.olly_watcher`, `type_definition.olly_watcher.environments`, `type_definition.olly_watcher.no_data_policy`, `type_definition.olly_watcher.no_data_policy.auto_retire_seconds`, `type_definition.olly_watcher.no_data_policy.state`, `type_definition.olly_watcher.services` from the API contract of Management SDK `v1.9.4-0.20261223142852-c45f1a4234c8`.

#### data-source/coralogix_ip_access
- FEAT: Add `vpc_endpoint_access`, `vpc_endpoint_access.enabled`, `vpc_endpoint_access.name`, `vpc_endpoint_access.scopes`, `vpc_endpoint_access.vpc_endpoint_id` from the API contract of Management SDK `v1.9.4-0.20261222124141-e4a347261351`.
- DOCS: List the Terraform values of every enum attribute. Some descriptions named only the API values, which the provider rejects.

#### resource/coralogix_ip_access
- FEAT: Add `vpc_endpoint_access`, `vpc_endpoint_access.enabled`, `vpc_endpoint_access.name`, `vpc_endpoint_access.scopes`, `vpc_endpoint_access.vpc_endpoint_id` from the API contract of Management SDK `v1.9.4-0.20261222124141-e4a347261351`.
- DOCS: List the Terraform values of every enum attribute. Some descriptions named only the API values, which the provider rejects.

#### data-source/coralogix_slo_v2
- DOCS: List the Terraform values of every enum attribute. Some descriptions named only the API values, which the provider rejects.

#### resource/coralogix_slo_v2
- DOCS: List the Terraform values of every enum attribute. Some descriptions named only the API values, which the provider rejects.

# Release 3.37.0

#### resource/coralogix_saved_pathway
- CHORE: Regenerate from the API contract of Management SDK `v1.9.4-0.20261221140235-d61c23b5136c`.

#### resource/coralogix_saved_heatmap
- CHORE: Regenerate from the API contract of Management SDK `v1.9.4-0.20261221140235-d61c23b5136c`.

#### resource/coralogix_saved_funnel
- CHORE: Regenerate from the API contract of Management SDK `v1.9.4-0.20261221140235-d61c23b5136c`.

#### resource/coralogix_product_analytics_settings
- CHORE: Regenerate from the API contract of Management SDK `v1.9.4-0.20261221140235-d61c23b5136c`.

#### resource/coralogix_alert
- BREAKING: `type_definition.analytics_threshold` and `type_definition.analytics_result_count` (preview) are now `type_definition.dataprime_threshold` and `type_definition.dataprime_result_count`. Rename the blocks in your configuration. Existing alerts need no change in Coralogix: the next refresh reads them under the new names.
- BREAKING: In `dataprime_threshold`, `operator` and `target_column` move into each rule as `rules[].condition.operator` and `rules[].condition.target_expression`, and `use_rows_as_permutations` is removed.
- BREAKING: `evaluation_period_minutes` of both types moves to the new alert-level `evaluation_schedule.periodic.evaluation_period_minutes`.
- FEAT: Add `evaluation_schedule`, and the read-only `effective_evaluation_period_minutes` of `dataprime_threshold` and `dataprime_result_count`.

#### data-source/coralogix_alert
- BREAKING: Same renames and moves as the resource.
- FEAT: Add `evaluation_schedule` and `effective_evaluation_period_minutes`.

#### resource/coralogix_dashboard
- CHORE: Regenerate from the API contract of Management SDK `v1.9.4-0.20261221114350-16c773d59fdd`.

#### data-source/coralogix_ip_access
- FEAT: Add `ip_access.scopes` from the API contract of Management SDK `v1.9.4-0.20261221104028-5d9251729b7e`.

#### resource/coralogix_ip_access
- FEAT: Add `ip_access.scopes` from the API contract of Management SDK `v1.9.4-0.20261221104028-5d9251729b7e`.

#### data-source/coralogix_configuration_group
- FEAT: Add `family.upgrade`, `family.upgrade.batched`, `family.upgrade.batched.step_percent`, `family.upgrade.simple` from the API contract of Management SDK `v1.9.4-0.20261221060820-b0a9ecfba66a`.

#### resource/coralogix_configuration_group
- FEAT: Add `family.upgrade`, `family.upgrade.batched`, `family.upgrade.batched.step_percent`, `family.upgrade.simple` from the API contract of Management SDK `v1.9.4-0.20261221060820-b0a9ecfba66a`.

#### data-source/coralogix_case_settings
- BREAKING: Change `global_indicator_settings.filtering_conditions.entity_labels.values.items` (Read-Only Attributes List to Read-Only Attributes Set), `global_indicator_settings.filtering_conditions.priorities.values.items` (Read-Only List of String to Read-Only Set of String) from the API contract of Management SDK `v1.9.4-0.20261221060820-b0a9ecfba66a`.

#### resource/coralogix_case_settings
- BREAKING: Change `global_indicator_settings.filtering_conditions.entity_labels.values.items` (Optional Attributes List to Optional Attributes Set), `global_indicator_settings.filtering_conditions.priorities.values.items` (Optional List of String to Optional Set of String) from the API contract of Management SDK `v1.9.4-0.20261221060820-b0a9ecfba66a`.

# Release 3.36.0

#### data-source/coralogix_connector
- FEAT: Add `allow_destination_overrides` from the API contract of Management SDK `v1.9.4-0.20261217111122-c143d7530eb6`.

#### resource/coralogix_connector
- FEAT: Add `allow_destination_overrides` from the API contract of Management SDK `v1.9.4-0.20261217111122-c143d7530eb6`.

# Release 3.35.0

#### data-source/coralogix_case_settings
- FEAT: Add `data.coralogix_case_settings`, generated from the API contract.

#### resource/coralogix_case_settings
- FEAT: Add `coralogix_case_settings`, generated from the API contract.
- CHORE: Regenerate from the API contract of Management SDK `v1.9.4-0.20261217082321-4d4f35588dbb`.

#### provider
- CHORE: Pin Management SDK `v1.9.4-0.20261215162135-7246281228c0`. No generated resource changes. Handwritten resources that read API data with the SDK types, such as the `content_json` of `coralogix_dashboard`, use this version.
- CHORE: Pin Management SDK `v1.9.4-0.20261216104329-1dd43346e5d1`. No generated resource changes. Handwritten resources that read API data with the SDK types, such as the `content_json` of `coralogix_dashboard`, use this version.

#### resource/coralogix_alert
- CHORE: Regenerate from the API contract of Management SDK `v1.9.4-0.20261215130601-c3e6430bc63a`.

#### resource/coralogix_integration
- DOCS: Clarify the 16-character minimum before `@` and the company ID suffix in the AWS Metrics and Infrastructure Explorer examples.

# Release 3.34.0

#### provider
- CHORE: The manifests of `coralogix_tco_policies_traces` and `coralogix_tco_policies_rum` show the read-only policy fields (`companyId`, `createdAt`, `updatedAt`, `deleted`, `priorityOverrideStatus`) as `omit: computed`, because the contract marks them read-only. The manifest of `coralogix_tco_policies_traces` also shows `targets` as computed, because the API adds a `spans` target to every span policy. The manifest of `coralogix_global_router` shows the `id` of its target items as `omit: computed`, because the contract marks it read-only. The resource generator has a `serverOwned` key for a skipped field that the server fills and the contract does not mark read-only. No Terraform resource changes.

#### resource/coralogix_integration
- DOCS: Update the example to the current `aws-metrics-collector` and `aws-resource-catalog` revision `1.1.0`. `aws-metrics-collector` requires `ExternalId`, `AwsRegions`, `Statistics`, `DiscoverNamespaces`, and `IncludeLinkedAccounts`. `aws-resource-catalog` requires `ExternalId`, `AwsRegions`, and at least one scan option such as `ScanEc2Instances = true`. The API no longer creates integrations on retired revisions such as `0.1.0`.

#### resource/coralogix_dashboard
- CHORE: Regenerate from the API contract of Management SDK `v1.9.4-0.20261214114658-8aa418f066b7`.

# Release 3.33.1

#### resource/coralogix_custom_role
- FIX: `permissions` accepts an empty set, for a role that only inherits the permissions of its parent role. The API and the Kubernetes operator already accept it.

#### provider
- SECURITY: Bump `golang.org/x/net` to `v0.65.0` (fixes CVE-2026-97044 and CVE-2026-97047).

#### provider
- CHORE: Pin Management SDK `v1.9.4-0.20261210153649-a2ff4113f68a`. No generated resource changes. Handwritten resources that read API data with the SDK types, such as the `content_json` of `coralogix_dashboard`, use this version.

# Release 3.33.0

#### resource/coralogix_slo_v2
- CHORE: Regenerate from the API contract of Management SDK `v1.9.4-0.20261210110544-8e95dfd3dc5e`.

#### provider
- CHORE: The resource generator pins a Management SDK `iac` model that prefers the operation that is not deprecated when two operations play one role. A PATCH Update next to a deprecated PUT generates the PATCH. No existing resource changes.
- CHORE: The generated acceptance test sets a real value in an enum attribute that has no `OneOf` validator, for a released resource with `validators.inferred: false`. It takes the value from the validator, then the `enums` line, then the enum of the API contract. Before, it made up a text, and the API rejected it. A list or set of the enum gets the same values. No resource changes.
- CHORE: The generated acceptance test can keep the main arm of a oneOf (`firstChoices` in `acceptance.yaml`), so the sweep still creates the other arms. An example of the API contract or of an `examples` knob can read an environment variable of the test (`@{env.NAME}`), and `envOffline` gives the offline tests a value that the validators accept. No resource changes.
- CHORE: The generated failure-path test (`TestFailurePaths<Name>Generated`) no longer skips when a variable of `env` in `acceptance.yaml` is not set. It uses the offline value of the variable (`envOffline`, else `offline`), so CI runs it without a tenant. No resource changes.
- CHORE: The resource generator has a `writeOnlyInto` key for a write-only map of strings in `extraAttributes`. The generated resource sends each value as an item of a set of objects, keeps it out of state, and checks the keys, so no handwritten hook is needed. No existing resource changes.
- CHORE: Pin Management SDK `v1.9.4-0.20261209161105-477c658660b6`. No generated resource changes. Handwritten resources that read API data with the SDK types, such as the `content_json` of `coralogix_dashboard`, use this version.
- CHORE: The resource generator writes the manifest of a resource whose API wraps a value in an object that the `unwrap` list collapses: the wrapper is part of the API path of the entry (`teamId.id`). `coralogix_team` has a manifest now. No Terraform resource changes.
- CHORE: The resource generator writes manifests of format version 2 for the overwrite collections `coralogix_tco_policies_traces` and `coralogix_tco_policies_rum`: an inline entry for the objects that a policy shows beside its own fields, `joinedBy` for the rule names that the API holds as one string, `keyedBy` for the span tags that Terraform shows as a map, and the `api` block that a renderer needs to build the model. It pins the SDK `iac` module `v0.0.0-20261210110544-8e95dfd3dc5e`. `coralogix_tco_policies_logs` has no manifest yet: its read drops the target that the API adds to a policy that has its own priority. No Terraform resource changes.

#### resource/coralogix_preset
- FEAT: Add `config_overrides_templates_wo` and `config_overrides_templates_wo_versions` to send a template that holds a credential without storing it in state. The key is `<index>.<field_name>`, for example `0.headers`. Requires Terraform 1.11 or later. Existing configurations plan no change.

#### resource/coralogix_webhook
- CHORE: The generated acceptance test keeps the custom webhook as its main config and now creates an `event_bridge` webhook in its values-and-choices step. The handwritten EventBridge tests are removed. No resource changes.

#### resource/coralogix_api_key
- CHORE: `acceptance.yaml` gives `TEST_TEAM_ID` the offline value `12345`, because the provider sends `team_id` as a number. The offline tests of the generated test use it in place of `offline`. No resource changes.

# Release 3.32.2

#### resource/coralogix_saved_pathway
- CHORE: Regenerate from the API contract of Management SDK `v1.9.4-0.20261208154837-53d7e10f2e28`.

#### resource/coralogix_saved_heatmap
- CHORE: Regenerate from the API contract of Management SDK `v1.9.4-0.20261208154837-53d7e10f2e28`.

#### resource/coralogix_ai_evaluation
- CHORE: Regenerate from the API contract of Management SDK `v1.9.4-0.20261208154837-53d7e10f2e28`.

#### resource/coralogix_saved_funnel
- FIX: `definition.steps[*].label` reads as `""` when the API leaves it out, so a configuration without it plans no change.
- CHORE: Regenerate from the API contract of Management SDK `v1.9.4-0.20261208154837-53d7e10f2e28`.

#### provider
- CHORE: The generated acceptance test has a defaults step after the minimal step: it sets each optional object or list that holds a value with a declared server default, and checks the default. The minimal step still leaves the object out. The tests of `coralogix_alert` (`case_settings.overrides.kpi.thresholds`) and `coralogix_view` (`search_query`) gain the step. No resource changes.
- CHORE: The resource generator reads where an existing resource takes the id in its Update. Without `updateIDInBody`, an Update path with no id parameter takes the id in the body. An extra attribute can have both `inUpdate` and `maskPaths`, and the kind of the Update picks one. A mask path can name a field that an attribute shows. In an update mask with dotted paths, an object with a Terraform-only attribute is compared as a whole. An Update body without the `requestWrapper` property, next to a Create body that has it, is the resource itself. One behavior-overrides file then generates a resource before and after its API moves from a PUT with the id in the body to a PATCH. No existing resource changes.
- CHORE: The resource generator makes a nested object, list, or set of a new generated resource optional and computed when the API always returns it and the requests may leave it out. The generator refuses the same shape inside a list, set, or map item or a oneOf at check time. Such a resource plans no change when the configuration changes nothing. A field of a released resource that has no line in its behavior-overrides file follows the same rule, and the change probe tries it. No existing resource changes.
- CHORE: The resource generator keeps the server ids of list and set items on update, for a new generated resource whose Update item component takes the id back: an item that does not change sends its stored id, so the server does not reissue it. The id may be a string, an int32, or an int64, and the generator refuses it for a collection inside a list, set, or map item. No existing resource changes.
- CHORE: The resource generator checks a planned create or update with the API during `terraform plan`, for a generated resource whose Create or Update takes the optional `validate_only` query parameter. It sends the planned request with `validate_only=true`, and the API stores nothing. A request that fails is a plan error. No request is sent when the configuration has an unknown value. The check then runs when Terraform plans again during apply. A plan that replaces the resource sends no Update check. No existing resource changes.
- CHORE: The resource generator warns during `terraform plan` when it cannot check a planned create or update with the API, for a generated resource whose Create or Update takes the optional `validate_only` query parameter. This happens when a configured value is known only after apply, such as the id of a resource that the same run creates. The warning names the attribute. The check then runs when Terraform plans again during apply. No existing resource changes.
- CHORE: Pin Management SDK `v1.9.4-0.20261207124838-b76221f0ef6b`. No generated resource changes. Handwritten resources that read API data with the SDK types, such as the `content_json` of `coralogix_dashboard`, use this version.
- CHORE: Pin Management SDK `v1.9.4-0.20261207165652-2c54752448de`. No generated resource changes. Handwritten resources that read API data with the SDK types, such as the `content_json` of `coralogix_dashboard`, use this version.
- CHORE: A generated resource that reads itself from the List of its collection asks for 100 items on every page when the List has an integer `page_size` parameter, follows up to 1000 pages instead of 100, and stops at an empty page. Only `coralogix_user` reads this way.
- CHORE: The resource generator reads a nested or top-level value that the API leaves out as its declared server default, in resources, data sources, and set items. A refresh replaces a null in state with the default. The generated acceptance test checks the declared server default of a nested value that its minimal config leaves out. CI accepts a golden that only gains lines when `test-edits-allowed.txt` names each added line.
- CHORE: Pin Management SDK `v1.9.4-0.20261209115613-e9968ca9e8a8`. No generated resource changes. Handwritten resources that read API data with the SDK types, such as the `content_json` of `coralogix_dashboard`, use this version.
- CHORE: The resource generator sets a bool field of an existing singleton that no write request holds with two operations of its own (`api.switch`), after the write of Create and Update. No existing resource changes.
- CHORE: The resource generator replaces a resource when the plan selects another arm of its top-level oneOf (`replaceOnArmChange`), for an API whose Update refuses another arm. A change inside the selected arm stays an update. No existing resource changes.
- CHORE: A generated acceptance test no longer sends an enum value that `skipValues` lists where it takes the default value of the enum. It takes the first value that the file does not skip. No generated test changes.
- CHORE: The resource generator accepts a `keyedBy` object whose key is an enum written as `allOf` of one `$ref`, as the OpenAPI generator writes an enum with a description or an example. No existing resource changes.

#### resource/coralogix_action
- CHORE: Regenerate from the API contract of Management SDK `v1.9.4-0.20261204101105-983b80750449`.

#### resource/coralogix_alert
- FIX: `type_definition.analytics_result_count.rules[*].condition.count_threshold` accepts 0, the value the API uses when it is left out. A configured 0 plans no change after apply, and removing it changes nothing.

#### resource/coralogix_api_key
- CHORE: Regenerate from the API contract of Management SDK `v1.9.4-0.20261204101105-983b80750449`.

#### resource/coralogix_custom_role
- CHORE: Regenerate from the API contract of Management SDK `v1.9.4-0.20261204101105-983b80750449`.

#### resource/coralogix_events2metric
- FIX: `name` accepts any text, spaces included. The name check rejected an events2metric made in the UI with a space in its name, so `terraform plan` failed after an import.
- FIX: `metric_fields[*].aggregations.histogram.buckets` is optional. The API returns a histogram with no buckets for a metric field that has none, so an imported configuration omits it, and `terraform plan` failed with "Missing Configuration for Required Attribute".

#### resource/coralogix_global_router
- CHORE: Regenerate from the API contract of Management SDK `v1.9.4-0.20261204101105-983b80750449`.

#### resource/coralogix_quota_allocation_rule_set
- CHORE: Regenerate from the API contract of Management SDK `v1.9.4-0.20261204101105-983b80750449`.

#### resource/coralogix_slo_v2
- CHORE: Regenerate from the API contract of Management SDK `v1.9.4-0.20261204101105-983b80750449`.
- FIX: `sli_definition.window_based.missing_data_strategy` reads as `uncounted` when the API leaves it out, so a configuration without it plans no change.

#### resource/coralogix_tco_policies_logs
- CHORE: Regenerate from the API contract of Management SDK `v1.9.4-0.20261204101105-983b80750449`.

#### resource/coralogix_tco_policies_rum
- CHORE: Regenerate from the API contract of Management SDK `v1.9.4-0.20261204101105-983b80750449`.

#### resource/coralogix_tco_policies_traces
- CHORE: Regenerate from the API contract of Management SDK `v1.9.4-0.20261204101105-983b80750449`.

#### resource/coralogix_user
- FIX: An import, or a read without `user_name` in state, fails with "read 100 pages of the user List without finding the item" in a team with more than 10,000 users, inactive users included. The read now follows up to 1000 pages of 100 users, and an update that searches the whole team does the same.

#### resource/coralogix_view
- CHORE: Regenerate from the API contract of Management SDK `v1.9.4-0.20261204101105-983b80750449`.
- FIX: `is_compact_mode` and `search_query.syntax_type` read as their server defaults, `false` and `SYNTAX_TYPE_LUCENE`, when the API leaves them out, so a configuration without them plans no change.

#### data-source/coralogix_parsing_rules
- FEAT: Add `rule_subgroups.rules.extract_timestamp.timezone` from the API contract of Management SDK `v1.9.4-0.20261203153123-8e0c1065d7ce`.

#### resource/coralogix_parsing_rules
- FEAT: Add `rule_subgroups.rules.extract_timestamp.timezone` from the API contract of Management SDK `v1.9.4-0.20261203153123-8e0c1065d7ce`.
- CHORE: Regenerate from the API contract of Management SDK `v1.9.4-0.20261204080839-368ede667c52`.
- CHORE: Regenerate from the API contract of Management SDK `v1.9.4-0.20261204101105-983b80750449`.

#### resource/coralogix_dashboard
- CHORE: Regenerate from the API contract of Management SDK `v1.9.4-0.20261203153123-8e0c1065d7ce`.
- FEAT: Add `slug_name`, the URL alias of the dashboard, unique within the company. Removing the attribute keeps the current alias.
- FEAT: Add `go_to_dashboard_action` to `custom_actions`, an action that opens another dashboard. Set it or `url`.
- FIX: A dashboard made in the Coralogix UI whose dynamic widget holds the deprecated top-level `query` can be read and imported. The widget takes `query`, `query_definitions`, or both.
- FIX: A widget action that opens another dashboard is no longer dropped from the read.
- FEAT: Add `is_locked`. An update no longer unlocks a dashboard locked in the UI, and a change or delete refused because another user holds the lock fails with an error that names the lock. Removing the attribute keeps the current lock; set it to `false` to unlock.
- FEAT: Add widget `layout_columns`, the widget width that the API uses. The deprecated `width` now points to it. Removing the attribute keeps the current width.
- FIX: Legend column `simple_value` set in the UI reads back as `simple_value` instead of `unspecified`, and can be configured.
- FEAT: Allow `none` as `order_direction` of data table `order_by` and multi-bar `sort_order`, and as `values_order_direction` of legacy `multi_select` variables. The API rejects `none` in the `order_by` of a data table with a logs query.

#### data-source/coralogix_dashboard
- FEAT: Add `slug_name`, `go_to_dashboard_action`, and the deprecated dynamic widget `query`.
- FEAT: Read `is_locked` and widget `layout_columns`.

#### resource/coralogix_alert
- CHORE: Regenerate from the API contract of Management SDK `v1.9.4-0.20261202135428-484a88dd0f91`.
- CHORE: Regenerate from the API contract of Management SDK `v1.9.4-0.20261204101105-983b80750449`.
- FEAT: Add `notification_group_excess`, the additional notification groups that the Coralogix UI can set. Each item takes the attributes of `notification_group`.
- FIX: `metric_threshold` and `metric_anomaly` alerts no longer fail with `Provider produced inconsistent result after apply` on `group_by` when the API infers the keys from the PromQL. An unconfigured `group_by` is planned unknown whenever the alert changes, so an alert saved before the API read its query shape (state holds null) takes the inferred keys on its first update. Removing `group_by` from the configuration still keeps the API-inferred keys.
- CHORE: `group_by` is planned the same for every alert type that the API can fill it in for, with no list of those types. When the configuration leaves it out, it is unknown whenever the alert changes and the state value when nothing changes. Only the alert types that the API never fills `group_by` in for (`logs_*`, `analytics_result_count`, `tracing_immediate`) keep the configured value, so removing `group_by` still clears it there. A plan of a `slo_threshold`, `tracing_threshold`, `flow`, or `logs_new_value` alert shows `group_by` as known after apply whenever the alert changes, not only when its query or rules change.
- FIX: `case_settings.overrides.kpi.thresholds[*].enabled` reads as `false` when the API leaves it out, so a configuration without it plans no change.
- CHORE: Regenerate from the API contract of Management SDK `v1.9.4-0.20261208154837-53d7e10f2e28`.
- CHORE: `type_definition.analytics_result_count.rules[*].condition.count_threshold` reads as `0`, the threshold that the API stores, when the configuration leaves it out. Before, the state held null.
- FEAT: `notification_group.destinations[].preset_id` and `notification_group_excess.destinations[].preset_id` are optional. A destination without a preset uses the default preset of the connector type, and removing the attribute removes the preset.

#### data-source/coralogix_alert
- FEAT: Add `notification_group_excess`.

#### resource/coralogix_webhook
- FEAT: Add `ibm_event_notifications`. An IBM Event Notifications webhook made in the Coralogix UI can be read and imported.
- FEAT: Add `slack.digests`, one attribute per Slack notification type with `is_active`, generated from the API contract. It also holds a notification that is switched off, as the Coralogix UI can store it. A webhook made in the UI imports into `digests` and plans no change.
- FIX: An update of a webhook that does not set `slack.notify_on` no longer drops the Slack notifications that the webhook has in Coralogix, switched-off ones included. Such a webhook reads `slack.notify_on` as null, so notifications switched on in the UI no longer plan a change.
- DEPRECATION: `slack.notify_on` is deprecated in favor of `slack.digests`, and cannot be set together with it. A webhook that sets it keeps the released behavior and reads `slack.digests` as null. An import reads `slack.digests` and leaves `slack.notify_on` null.
- FIX: `slack.attachments` keeps the configured order when the API returns the attachments in another order. Before, an apply with more than one attachment could fail with `Provider produced inconsistent result after apply`.
- FIX: Changing the type of a webhook, for example from `custom` to `slack`, replaces it. Before, the apply failed with "Webhook type mismatch", because the API cannot change the type of a webhook.

#### data-source/coralogix_webhook
- FEAT: Add `ibm_event_notifications`. The data source no longer fails on an IBM Event Notifications webhook.
- FEAT: Add `slack.digests`.

#### resource/coralogix_preset
- CHORE: Regenerate from the API contract of Management SDK `v1.9.4-0.20261202095008-f7b72a36fb95`.
- CHORE: Regenerate from the API contract of Management SDK `v1.9.4-0.20261203053605-cc8b9a6582f7`.

#### resource/coralogix_connector
- CHORE: Regenerate from the API contract of Management SDK `v1.9.4-0.20261202095008-f7b72a36fb95`.
- CHORE: Regenerate from the API contract of Management SDK `v1.9.4-0.20261203053605-cc8b9a6582f7`.
- CHORE: Regenerate from the API contract of Management SDK `v1.9.4-0.20261203170022-a5671480787e`.

#### resource/coralogix_slo
- DOC: Add the migration guide from `coralogix_slo` to `coralogix_slo_v2`, `docs/guides/slo-migration-guide.md`. It lists what migrates, what has no equivalent, and how to run both SLOs side by side.

#### resource/coralogix_archive_metrics
- FEAT: Add `disabled` to stop and restart metrics archiving through the enable and disable API calls, generated from the API contract. Leaving it out keeps the current state of the archive. Destroying the resource still does not disable archiving.

#### resource/coralogix_archive_logs
- FEAT: Add `role_arn` and `external_id`. A role set outside Terraform is kept and sent back on update, and removing the attributes does not remove it.
- FEAT: Add read-only `format`.
- FIX: An update no longer removes a role that was set outside Terraform.

#### data-source/coralogix_archive_metrics, data-source/coralogix_archive_logs
- FEAT: Read `disabled`, and `role_arn`, `external_id` and `format`.

# Release 3.32.1

#### provider
- FIX: A data source that finds an item by `name` no longer fails when the API lists another item with an enum value that this provider version does not know. Before, one such item failed the lookup for all items. This applies to `coralogix_preset`, `coralogix_connector`, `coralogix_global_router`, `coralogix_webhook`, `coralogix_view_folder`, and `coralogix_dashboards_folder`.

# Release 3.32.0

#### resource/coralogix_alert
- FEAT: Add `schedule.active_on.time_zone`, an IANA time zone name. The days of the week, the start time and the end time are then local time in that zone, and daylight saving time is applied by the API. Without it, the times keep being read with `utc_offset`.

#### data-source/coralogix_alert
- FEAT: Add `schedule.active_on.time_zone`.

#### data-source/coralogix_dashboard
- FEAT: Add `color_overrides`, `color_overrides.preset`, `layout.sections.rows.widgets.definition.bar_chart.color_overrides`, `layout.sections.rows.widgets.definition.bar_chart.color_overrides.preset`, `layout.sections.rows.widgets.definition.dynamic.visualization.horizontal_bars.color_overrides`, `layout.sections.rows.widgets.definition.dynamic.visualization.horizontal_bars.color_overrides.preset`, `layout.sections.rows.widgets.definition.dynamic.visualization.horizontal_bars_multi.color_overrides`, `layout.sections.rows.widgets.definition.dynamic.visualization.horizontal_bars_multi.color_overrides.preset`, `layout.sections.rows.widgets.definition.dynamic.visualization.pie_chart.color_overrides`, `layout.sections.rows.widgets.definition.dynamic.visualization.pie_chart.color_overrides.preset`, `layout.sections.rows.widgets.definition.dynamic.visualization.time_series_bars.color_overrides`, `layout.sections.rows.widgets.definition.dynamic.visualization.time_series_bars.color_overrides.preset`, `layout.sections.rows.widgets.definition.dynamic.visualization.time_series_lines.color_overrides`, `layout.sections.rows.widgets.definition.dynamic.visualization.time_series_lines.color_overrides.preset`, `layout.sections.rows.widgets.definition.dynamic.visualization.time_series_lines_multi.query_display_settings.color_overrides`, `layout.sections.rows.widgets.definition.dynamic.visualization.time_series_lines_multi.query_display_settings.color_overrides.preset`, `layout.sections.rows.widgets.definition.dynamic.visualization.vertical_bars.color_overrides`, `layout.sections.rows.widgets.definition.dynamic.visualization.vertical_bars.color_overrides.preset`, `layout.sections.rows.widgets.definition.dynamic.visualization.vertical_bars_multi.color_overrides`, `layout.sections.rows.widgets.definition.dynamic.visualization.vertical_bars_multi.color_overrides.preset`, `layout.sections.rows.widgets.definition.horizontal_bar_chart.color_overrides`, `layout.sections.rows.widgets.definition.horizontal_bar_chart.color_overrides.preset`, `layout.sections.rows.widgets.definition.line_chart.query_definitions.color_overrides`, `layout.sections.rows.widgets.definition.line_chart.query_definitions.color_overrides.preset`, `layout.sections.rows.widgets.definition.pie_chart.color_overrides`, `layout.sections.rows.widgets.definition.pie_chart.color_overrides.preset` from the API contract of Management SDK `v1.9.4-0.20261130163347-d38e81f41456`.

#### resource/coralogix_dashboard
- FEAT: Add `color_overrides`, `color_overrides.preset`, `layout.sections.rows.widgets.definition.bar_chart.color_overrides`, `layout.sections.rows.widgets.definition.bar_chart.color_overrides.preset`, `layout.sections.rows.widgets.definition.dynamic.visualization.horizontal_bars.color_overrides`, `layout.sections.rows.widgets.definition.dynamic.visualization.horizontal_bars.color_overrides.preset`, `layout.sections.rows.widgets.definition.dynamic.visualization.horizontal_bars_multi.color_overrides`, `layout.sections.rows.widgets.definition.dynamic.visualization.horizontal_bars_multi.color_overrides.preset`, `layout.sections.rows.widgets.definition.dynamic.visualization.pie_chart.color_overrides`, `layout.sections.rows.widgets.definition.dynamic.visualization.pie_chart.color_overrides.preset`, `layout.sections.rows.widgets.definition.dynamic.visualization.time_series_bars.color_overrides`, `layout.sections.rows.widgets.definition.dynamic.visualization.time_series_bars.color_overrides.preset`, `layout.sections.rows.widgets.definition.dynamic.visualization.time_series_lines.color_overrides`, `layout.sections.rows.widgets.definition.dynamic.visualization.time_series_lines.color_overrides.preset`, `layout.sections.rows.widgets.definition.dynamic.visualization.time_series_lines_multi.query_display_settings.color_overrides`, `layout.sections.rows.widgets.definition.dynamic.visualization.time_series_lines_multi.query_display_settings.color_overrides.preset`, `layout.sections.rows.widgets.definition.dynamic.visualization.vertical_bars.color_overrides`, `layout.sections.rows.widgets.definition.dynamic.visualization.vertical_bars.color_overrides.preset`, `layout.sections.rows.widgets.definition.dynamic.visualization.vertical_bars_multi.color_overrides`, `layout.sections.rows.widgets.definition.dynamic.visualization.vertical_bars_multi.color_overrides.preset`, `layout.sections.rows.widgets.definition.horizontal_bar_chart.color_overrides`, `layout.sections.rows.widgets.definition.horizontal_bar_chart.color_overrides.preset`, `layout.sections.rows.widgets.definition.line_chart.query_definitions.color_overrides`, `layout.sections.rows.widgets.definition.line_chart.query_definitions.color_overrides.preset`, `layout.sections.rows.widgets.definition.pie_chart.color_overrides`, `layout.sections.rows.widgets.definition.pie_chart.color_overrides.preset` from the API contract of Management SDK `v1.9.4-0.20261130163347-d38e81f41456`.

# Release 3.31.0

#### resource/coralogix_alerts_scheduler

- FEAT: `time_zone` now accepts IANA time zone names, such as `Asia/Jerusalem`, next to the fixed offsets (`UTC`, `UTC+2`, `UTC-5`). An IANA name follows daylight saving time. Existing configurations stay valid.

#### resource/coralogix_archive_metrics
- FEAT: Add a `gcs` block with `bucket` to archive metrics into Google Cloud Storage. Set exactly one of `s3`, `ibm` or `gcs`. A tenant that already archives into GCS no longer fails to read. Before, a refresh returned "unsupported storage backend". The API models only the bucket for GCS, so the resource has no region or credentials attribute. Only GCP environments (US3) accept `gcs`, and they do not accept `s3`.

#### resource/coralogix_archive_logs
- DOCS: Describe how to archive logs into Google Cloud Storage in a GCP environment (US3): set `bucket` to the GCS bucket, and leave `region` out or set it to the environment's region (`us-central1` on US3); the API rejects any other value. The API stores a GCS bucket in the same fields as an S3 bucket, so the schema is unchanged.

# Release 3.30.0

#### resource/coralogix_webhook

- FEAT: Add `url_wo` and `url_wo_version` to the `custom`, `slack`, `microsoft_teams`, `opsgenie`, and `demisto` blocks. Use `url_wo` when the URL holds a credential: Terraform sends it to Coralogix and never writes it to state. In `opsgenie` and `demisto`, `url` is now optional, and exactly one of `url` and `url_wo` is required. Existing configurations stay valid.

#### resource/coralogix_integration

- FEAT: Add `parameters_wo` and `parameters_wo_versions`. Use `parameters_wo` for a parameter that holds a credential, such as an API key: Terraform sends it to Coralogix as a string parameter and never writes it to state. A key is in `parameters` or in `parameters_wo`, not in both.

#### resource/coralogix_connector

- FEAT: Add `config_overrides_templates_wo` and `config_overrides_templates_wo_versions`. Use `config_overrides_templates_wo` when a config override template holds a credential. The key is `<entity_type>.<field_name>`. Terraform sends the template to Coralogix and never writes it to state.

#### resource/coralogix_alert

- FIX: `analytics_threshold.use_rows_as_permutations` is no longer sent to the API. The Coralogix API derives it from the DataPrime query and overrides a value that disagrees. A configured value stays in state as before.

#### provider

- DOCS: The guide "Keeping Secrets Out of Terraform State" lists the new write-only attributes.

# Release 3.29.1

#### resource/coralogix_alert

- FIX: `analytics_threshold.use_rows_as_permutations` set in the configuration no longer fails the apply with "Provider produced inconsistent result after apply" when the API derives another value from the DataPrime query. The state keeps the configured value and ignores the derived one; an omitted value still takes the API value. The attribute stays deprecated.

# Release 3.29.0

#### resource/coralogix_alert

- FIX: `analytics_threshold` plans `group_by` as computed when the configuration leaves it out. The Coralogix API now infers the keys from the group-by keys of the DataPrime query on every save, so an update plans them as `(known after apply)` and sends none; an alert that does not change keeps them. Before, an apply of a grouped query without `group_by` failed with "Provider produced inconsistent result after apply". Upgrade the provider before you apply such an alert, because older versions fail with that error.
- DEPRECATION: `analytics_threshold.use_rows_as_permutations` is deprecated and now Optional and Computed. The Coralogix API derives it from the query: true when the query has group-by keys. When it is left out, every update derives it again. A configured value that disagrees with the query is rejected by the API.

#### resource/coralogix_user

- FIX: The create accepts only the batch result that echoes the requested `user_name`, as the released resource insisted: a response whose result belongs to another user fails with `create returned no result for` the requested `user_name` instead of adopting a stranger's id.

#### provider
- DOCS: A new guide, "Keeping Secrets Out of Terraform State", explains the difference between a `sensitive` and an `ephemeral` variable. It shows how to pass a secret to a write-only attribute of `coralogix_connector` and `coralogix_webhook`. The examples of both resources use an ephemeral variable for the secret.

# Release 3.28.0

#### data-source/coralogix_product_analytics_settings
- FEAT: Add `data.coralogix_product_analytics_settings`, generated from the API contract.

#### resource/coralogix_product_analytics_settings
- FEAT: Add `coralogix_product_analytics_settings`, generated from the API contract.

#### data-source/coralogix_saved_heatmap
- FEAT: Add `data.coralogix_saved_heatmap`, generated from the API contract.

#### resource/coralogix_saved_heatmap
- FEAT: Add `coralogix_saved_heatmap`, generated from the API contract.

#### data-source/coralogix_saved_pathway
- FEAT: Add `data.coralogix_saved_pathway`, generated from the API contract.

#### resource/coralogix_saved_pathway
- FEAT: Add `coralogix_saved_pathway`, generated from the API contract.

#### data-source/coralogix_saved_funnel
- FEAT: Add `data.coralogix_saved_funnel`, generated from the API contract.

#### resource/coralogix_saved_funnel
- FEAT: Add `coralogix_saved_funnel`, generated from the API contract.

#### provider
- FIX: A generated resource that has a set of oneOf items keeps an explicit empty set inside a chosen arm, such as an empty `filters` list in a condition, instead of failing with an inconsistent-result error.

#### data-source/coralogix_alert
- FEAT: Add `case_settings.overrides`, `case_settings.overrides.kpi`, `case_settings.overrides.kpi.thresholds`, `case_settings.overrides.kpi.thresholds.enabled`, `case_settings.overrides.kpi.thresholds.priority`, `case_settings.overrides.kpi.thresholds.threshold`, `case_settings.overrides.kpi.thresholds.type`, `case_settings.overrides.priority_escalation`, `case_settings.overrides.priority_escalation.enabled`, `case_settings.overrides.priority_escalation.rules`, `case_settings.overrides.priority_escalation.rules.from_priority`, `case_settings.overrides.priority_escalation.rules.period`, `case_settings.overrides.priority_escalation.rules.to_priority` from the API contract of Management SDK `v1.9.4-0.20261123163026-0c61264a7f60`.

#### resource/coralogix_alert
- FIX: Importing an alert with empty case settings lists no longer plans an update to add empty lists.
- FEAT: Add `case_settings.overrides`, `case_settings.overrides.kpi`, `case_settings.overrides.kpi.thresholds`, `case_settings.overrides.kpi.thresholds.enabled`, `case_settings.overrides.kpi.thresholds.priority`, `case_settings.overrides.kpi.thresholds.threshold`, `case_settings.overrides.kpi.thresholds.type`, `case_settings.overrides.priority_escalation`, `case_settings.overrides.priority_escalation.enabled`, `case_settings.overrides.priority_escalation.rules`, `case_settings.overrides.priority_escalation.rules.from_priority`, `case_settings.overrides.priority_escalation.rules.period`, `case_settings.overrides.priority_escalation.rules.to_priority` from the API contract of Management SDK `v1.9.4-0.20261123163026-0c61264a7f60`.

#### resource/coralogix_user

- FEAT: `coralogix_user` is generated from the Users API contract. The schema is the released one: `id`, `user_name`, `name` (`given_name`, `family_name`), `active`, and `groups`, with `allowed_login_mode` added — the login modes the released resource kept in private state and echoed on every update now sit in state, so a configuration can manage them. The state keeps the order and the repetitions of the configuration: the backend answers the modes in its own order, and the read matches the configuration against that answer, so a configuration that lists the modes the other way round plans no change. The read pages the Search with the page size of 100, and stops when the page token stops moving forward.
- NOTE: `emails` stays the read-only set it was: exactly one primary work email whose value is the `user_name`, derived because the Users API has no email collection; the state upgrade keeps it.
- NOTE: `name` keeps the form of the released resource: a read without a prior state (an import, a data source) writes an empty string — not null — for the one component the API does not hold, and a configuration whose component is explicitly empty keeps its own form.
- FEAT: `access_type` is configurable: a configuration can set `permanent_access`, or `temporary_access` with an `expire_at`, as the API stores it. The released resource kept the access type in private state and sent it unchanged; a configuration that leaves it out keeps the access the user has.
- NOTE: Importing by `user_name` (an email) resolves the name through the Search `username` filter to the user id, and the generated import reads by that id; an id-shaped import passes through unchanged. The resolution is a handwritten wrapper, because the generated import cannot express a filter lookup (the V6 generator follow-up).
- FIX: A refresh of a user renamed outside Terraform keeps the resource in state and reports the name drift, as the released read did: the filtered Search that misses is retried without the filter before the user is removed. Before, the user was removed from state and the next plan proposed a create that fails with "already exists".
- FIX: An update of a user the API no longer has fails with "Resource no longer exists" instead of the generated "Missing Resource State After Update".
- FIX: Destroy deactivates the user through the status operation of the API (`PATCH /aaa/users/v2:updateStatuses`) instead of echoing the user's values in a PUT.
- FIX: The errors of a failed create keep the wording of the released resource: a create the API refused names the refusing status (`CREATE_USER_STATUS_…`), an account that already exists says to import it, an invitation that was never accepted says the user has no id, and the message the API sends follows the status.

#### data-source/coralogix_user

- FEAT: `data.coralogix_user` is generated from the Users API contract, and reads by `id` or by `user_name`, exactly one of the two set, as the released data source did. The lookup sends the configured name as the server-side `username` filter of the Search and matches the answer case-insensitively; the state keeps the case of the configuration. The resolution is a handwritten wrapper, because the generated data source cannot express a filter lookup (the V6 generator follow-up).
- FEAT: `data.coralogix_user` shows `access_type` and `allowed_login_mode`, the login modes and access configuration the Users API holds and the released data source did not show.
- NOTE: `emails` stays the read-only set it was, as on the resource: exactly one primary work email whose value is the `user_name`.

# Release 3.27.0

#### resource/coralogix_alert
- FIX: `type_definition.analytics_result_count` can set a count threshold: `rules` (up to 5, each with `override.priority` and a `condition` of an optional `count_threshold` of at least 1 and an optional `expression`; `condition = {}` counts every row) and `operator`. Without them, the alert fires on any result row. `operator` is required when `rules` is set. Without rules, leave it out: it defaults to `MORE_THAN`, the value the API stores, so alerts created with 3.26.1 plan no change.
- FIX: The deprecation warning on `priority` shows for `analytics_result_count` only when it sets `rules`. Without rules, the alert fires at `priority`.
- CHORE: Regenerate from the API contract of Management SDK `v1.9.4-0.20261123072503-75a7da38cc8f`.

#### data-source/coralogix_alert
- FIX: Read `rules` and `operator` of `type_definition.analytics_result_count`, the same attributes as on the resource.

#### resource/coralogix_slo_v2
- FEAT: Add `sli_definition`, the SLI definition of the API: request-based or window-based, from custom metric queries or from APM. It replaces the deprecated `sli`. Exactly one of `sli` or `sli_definition` must be set.
- CHORE: `sli` is optional and computed. The API fills it from `sli_definition` when the SLI can be expressed with it, and fills `sli_definition` from `sli` for every SLO. A configuration that sets `sli` plans no change.

#### data-source/coralogix_slo_v2
- FEAT: Add `sli_definition`, the same attribute as on the resource.

#### tools/iac-codegen
- FIX: The server default of an enum that the overrides map to Terraform values is in the Terraform spelling. The plan modifier compares it with the state, which holds that spelling, so before this change the API spelling never matched, and every plan proposed an update for an attribute that left the value out.
- FEAT: `keepUnsetComputedState: true` makes the generated `ModifyPlan` plan no change when the plan differs from the state only in unknown values that the configuration does not set. It is for an API that fills a field from another field. An attribute with a server default is skipped, so a dropped value still plans a change, and the key refuses a server default inside a set of objects.
- FEAT: An exclusive numeric bound is read as the inclusive bound that accepts the same values, when the values are the multiples of a step (`multipleOf`, or 1 for an integer). `exclusiveMinimum: 0` with `multipleOf: 0.001` is read as `minimum: 0.001`, and an integer `exclusiveMaximum: 11` as `maximum: 10`. Before, the generator rejected every exclusive bound with `NUMERIC_EXCLUSIVE_BOUND_UNSUPPORTED`. A number with no `multipleOf` is still rejected. Generator version `v0.1.0-beta.92`.

# Release 3.26.1

#### resource/coralogix_alert
- BREAKING: `type_definition.analytics_immediate` (preview) is now `type_definition.analytics_result_count`. The alert counts the rows that the DataPrime query returns. Rename the block in your configuration. The field numbers of the API are unchanged: only the name changes.
- BREAKING: `type_definition.analytics_result_count.use_rows_as_permutations` (preview) is removed. `type_definition.analytics_threshold.use_rows_as_permutations` is unchanged.
- CHORE: Regenerate from the API contract of Management SDK `v1.9.4-0.20261119102756-8205440d2722`.

#### data-source/coralogix_alert
- BREAKING: Same rename and removal as the resource: `type_definition.analytics_immediate` is `type_definition.analytics_result_count`, and `use_rows_as_permutations` is removed from it.

#### resource/coralogix_slo_v2
- FEAT: `window.slo_time_frame` accepts `calendar_month`.
- DEPRECATION: `sli.apm_sli`, `sli.request_based_metric_sli`, and `sli.window_based_metric_sli` carry the deprecation warning of the API. They still work.
- CHORE: Regenerate from the API contract of Management SDK `v1.9.4-0.20261119102756-8205440d2722`. The API's new `sliDefinition` is not an attribute yet.

#### data-source/coralogix_slo_v2
- FEAT: `window.slo_time_frame` can read `calendar_month`.

#### tools/iac-codegen
- FEAT: The generated `minimal-lifecycle` acceptance test has a plan-only import step. It fails when an import reads an empty list or object (`[]`, `{}`) where the minimal config has none, which an import with `ImportStateVerify` cannot show. Generator version `v0.1.0-beta.91`.

#### resource/coralogix_tco_policies_traces
- FIX: An import plans no change for a policy without `tags`. Since 3.24.0, the read returned `tags = {}` for the empty list of the API. It now returns null, as the handwritten resource did.

#### resource/coralogix_dashboard
- FIX: An imported dashboard plans no change again for an empty `keypath` of a table column or a table rule scope, an empty `value_display_options` of a `variables_v2` query, and an empty `multi_string.list.values`. Since 3.26.0, the read returned `keypath = []`, `value_display_options = {}`, and a null `values`, so a configuration that 3.25.0 imported without a diff planned an update. The read now returns null, null, and `[]`, as 3.25.0 did.

# Release 3.26.0

#### data-source/coralogix_parsing_rules
- DOC: The same `order` description as `coralogix_parsing_rules`.

#### data-source/coralogix_alert
- FEAT: Add `case_settings.destinations.connector_config_overrides`, `case_settings.destinations.connector_config_overrides.field_name`, `case_settings.destinations.connector_config_overrides.template` from the API contract of Management SDK `v1.9.4-0.20261118150732-288a531562ab`.

#### tools/iac-codegen
- FEAT: `readAfterWrite: true` in `behavior-overrides.yaml` (with `getHooks: true`) makes Create and Update read the resource with Get after a write whose response holds the resource, so `AfterGet` runs after a write too and the state after a write equals the state after a Read. A write that already reads back, or a line without `getHooks`, is an error.
- FIX: A `behavior-overrides.yaml` field line on a component that the Get response does not reach, such as an item that only a request sends, fails with `OVERRIDE_UNUSED`. Before, the generator accepted it and ignored it.
- FEAT: `skipTests` in `acceptance.yaml` generates inline skips for named live subtests with required reasons. Unknown names fail generation; other tests stay active.
- FEAT: A one-of group, a `typedArms` object, and a sibling `exactlyOneOf` or `conflictsWith` line are checked by one validator of the parent object. A validator on each arm walked the whole configuration for each sibling, so plan time grew with the number of objects.
- FEAT: Keys `keepPriorArm` (group), `unsupportedArms` for a plain field with the hook `AllowUnsupported`, `unsupportedIfEmpty`, `durationFormat`, `enumAs`, the validator `unsupported`, `readNullAs` for an enum, a top-level `readEmptyAs`, place lines with every field key, `defaultFromSibling`, string extra attributes with a default inside list items, and `validators` on a `distributeTo` line.
- FEAT: A new value of an enum in the API contract is accepted without a line in `behavior-overrides.yaml`. The accepted values are the contract values without the zero value and without `rejected`, so the `values` key is gone. A new value takes the style of the `names` entries of its enum, or the generator stops with `ENUM_NAME_UNDECIDED` and asks for a `names` entry.
- FEAT: Each generated acceptance test has a `values-and-choices` subtest. It sends every enum value and every `oneOf` arm to the API, in few steps with copies of the resource and several list elements. `skipValues` and `skipChoices` in `acceptance.yaml` leave out what the tenant refuses, each with a reason.
- FEAT: Each generated acceptance test file has a `TestFailurePaths<Name>Generated` test that needs no tenant. A local server answers every request with an error, and the test checks create, read, update, and delete of the resource: no state after a failed create, a resource that the API says is gone leaves the state on read, and every other failure is an error.
- FEAT: Each generated acceptance test file has a `TestConfigsValidate<Name>Generated` test that needs no tenant and no API key. It checks that every config of the file passes the validators of the schema. A `maxElements` key in `acceptance.yaml` limits the elements of a list in the `values-and-choices` subtest, and the subtest sets only the fields that the type of a `typedArms` object names.
- FIX: The `values-and-choices` subtest sets every enum value of a field that only one arm of a `typedArms` object has, such as `aggregation_type` of a spans metric. Before, it set the first value only. It also fails when such a value is in no config.
- FEAT: A field that the API contract marks `deprecated: true` gets a deprecation warning in the schema without a `deprecation` line. A `deprecation` line wins. A Required attribute gets no warning.
- FEAT: Support a released API whose Create is a PUT and whose Update is a POST (`api.methods`; an Update by POST has no update mask and needs `updateMask: omit`), a Create response that holds only an integer id, a `oneOf` of the Create request that a `skip` line reduces to one arm, and `equality: caseInsensitive` on a list or set of strings.
- FEAT: `inline` works for a PATCH Update with an update mask when the Create and Update bodies already hold the inlined fields flat and only the response holds them in the object. The mask names the flat fields. Before, `INLINE_UNSUPPORTED`.
- FEAT: An `extraAttributes` entry can be a set of objects (`type: set` with `attributes`), can have a static `default` that is an object or `[]` (as a field line does), and can have the validators `sizeAtMost`, `valuesAre`, and `lengthBetween`. The validators of an extra attribute are now checked when the file is read, as those of a field line are.
- FEAT: `maskPaths` on an `extraAttributes` entry of a resource whose Update is a PATCH with an update mask makes a change of that attribute put the named API fields in the mask, for a Terraform-only object that a `BeforeWrite` hook sends through fields that a `skip` line removed.
- FEAT: `api.getFromList` for an existing resource that no call reads by its id: the generated Get lists the collection once and selects the item with the id of the resource. Update takes the id in its path or in its body. A List that pages is refused. Needs the SDK `iac` module that has the key.
- FEAT: `descriptionSuffix` on a field line of `behavior-overrides.yaml` adds Terraform-only text after the description that the API contract gives the field, instead of replacing it as `description` and `markdownDescription` do. A field without a contract description, a line that also has `description` or `markdownDescription`, and an empty suffix are errors.

#### provider
- FIX: Validation of a config of `coralogix_slo_v2` and `coralogix_tco_policies_logs`, `_rum` and `_traces` is faster. The rules are the same. The error text of an invalid config names the object that holds the attributes, for example `These attributes cannot be configured together: `dpxl_expression` and `severities`.`

#### resource/coralogix_ai_custom_evaluation
- CHORE: The resource is generated from the API contract. The schema, the import, and the state are the same, except as listed below. A new field of the custom evaluation in the API contract is a new attribute without a hand edit. A field that the API adds to an example of `criteria` makes the read fail, because the resource shows the conversation and the score only.
- FIX: A destroy no longer treats every 404 as success: a 404 of a route that does not exist is an error, and only a 404 for the custom evaluation itself is a custom evaluation that is gone already.
- FIX: A refresh no longer removes the resource from state when the API route is missing. Before, a 404 of the list route read as a deleted custom evaluation. Now a missing custom evaluation is one that the list lacks, and a 404 of the list is an error.
- FIX: An update sends one `PATCH` with an update mask that names the fields that changed. Before, it sent every field, and a second `PATCH` cleared the examples whenever the plan had none. A change of only `applications` sends no `PATCH`.
- FIX: Removing the examples of `criteria` no longer needs a second request, so a failure of that request can no longer leave the other fields changed and the state unchanged.
- FIX: An update of a custom evaluation whose linked application was renamed outside Terraform no longer fails with `Provider produced inconsistent result after apply` for `applications`. The state keeps the configured selector while the linked ids are the same.
- CHORE: API errors read `Unable to create ai_custom_evaluation`, `Unable to update ai_custom_evaluation`, and so on. A missing custom evaluation on refresh reads `Resource disappeared during read`, and an update of a missing one reads `Resource no longer exists`.

#### resource/coralogix_alert
- FEAT: Plan shows a warning when `evaluation_period_minutes` of `type_definition.analytics_immediate` or `type_definition.analytics_threshold` is longer than its `timeframe_minutes`. The API accepts such an alert, but data between two evaluations is not evaluated.
- FIX: The state after create or update holds the `access_policy` that Coralogix writes for an alert created without one, as a read or an import does. Before, an alert created without `access_policy` had a null value in state until the next refresh, and an import of the same alert showed the policy. Create and update read the alert once more to get it. A policy that lists only some permissions is no longer reported as changed when Coralogix stores the others as `deny`. A configured `access_policy = ""` stays in state after create and update.
- FIX: Validation of an alert config is faster: 0.4 s against 32 s in 3.25.0 for 221 configs, offline. Plan time is the same.
- CHORE: Regenerate from the API contract of Management SDK `v1.9.4-0.20261116113014-362e16dcfafe`.
- FIX: `type_definition.logs_ratio_threshold.group_by_for = "Both"` no longer needs `group_by`. `"Numerator Only"` and `"Denominator Only"` still need a non-empty `group_by`, because the API stores `"Both"` for an alert without group-by keys.
- FIX: An alert with a webhook in `notification_group.webhooks_settings` that sets only `integration_id` or `recipients` no longer shows a perpetual in-place update that sets `notify_on` and `retriggering_period` to `(known after apply)`.
- FEAT: Add `case_settings.destinations.connector_config_overrides`, `case_settings.destinations.connector_config_overrides.field_name`, `case_settings.destinations.connector_config_overrides.template` from the API contract of Management SDK `v1.9.4-0.20261118150732-288a531562ab`.

#### resource/coralogix_dashboard
- FEAT: Show a deprecation warning for attributes that the API deprecates: `highlighted` of a widget, `show_inner_arc` and `show_outer_arc` of a gauge, `value_field` of the gauge of a dynamic widget, `resolution` of a line chart query definition, and `value` of a spans field value in a variable query.
- CHORE: The resource is generated from the API contract. The schema, the import, the state versions 1 to 3, and the requests are the same, except as listed below. A plan of a dashboard that 3.25.0 created from the same configuration is empty.
- FIX: Plan and validate time of a dashboard is not slower than in 3.25.0. The generated one-of checks run once for each object.
- FIX: A 404 for a missing API route is an error. Before, a refresh removed the dashboard from state.
- FIX: A state upgrade of a dashboard that the API no longer has fails with an error that names `terraform state rm`. Before, it warned and wrote no state.
- FIX: Removing a widget or a section from the configuration no longer ends with an inconsistent result.
- CHORE: API errors read `Unable to create dashboard`, `Unable to update dashboard`, and so on. A missing dashboard on refresh reads `Resource disappeared during read`.
- CHORE: An invalid combination of arms, such as `definition` with `reference` on a widget, reports `Invalid Attribute Combination` on the object that holds them.
- CHORE: A `not_equals` operator with an empty `selected_values` is accepted at plan and fails at apply, in the provider, with `The selection_type "all" is not one of list`. Before, it failed at plan.
- CHORE: These invalid configs fail at apply, with the text of the API, instead of at plan: `highlighted = true` on a widget that has only a `reference`, `display_full_row = true` on a variable that is not a textbox, and a `value_display_options` without `value_regex` or `label_regex`.
- FIX: A dashboard that `content_json` manages reads even when the typed schema cannot show a value in it, such as a dashboard without a time frame or a legend column that the schema does not accept. Before, the typed read ran first and failed.
- CHORE: A failed read after a create leaves the new dashboard in state as tainted. Before, the provider deleted it. The next apply replaces it.
- FEAT: New optional attributes: `query_id` of a custom action, `description` of a legacy variable, `data_mode_type` of a logs and a spans annotation, `interval_resolution` of a metrics annotation, `observation_field` of a spans filter, `group_by` and `group_bys` of a table grouping, `all_region_config` and `ibm_region_config` of a geomap, `field_name` of a logs and a spans variable query, and the deprecated `single_string` and `single_numeric` defaults of a textbox variable.
- FEAT: The resource has a generated acceptance test.

#### data-source/coralogix_dashboard
- CHORE: The data source is generated with the resource and has the same attributes.

#### resource/coralogix_scope
- CHORE: Generate the resource from the API contract. Keep the schema, state version, string `team_id`, ordered filters, import by id, and API-key permissions.
- FIX: An explicitly empty `description` stays empty after apply and refresh, instead of becoming null and causing an inconsistent result or a recurring plan.
- FIX: Empty `filters` stay an empty list after apply and refresh, instead of becoming null and causing an inconsistent result or a recurring plan.
- FIX: A Delete that gets a 404 for a missing API route returns an error and keeps state. A confirmed missing scope still counts as deleted.
- CHORE: Use generated CRUD diagnostics. Successful configurations keep their behavior; API errors and missing-resource warnings use the generator's message wording.

#### data-source/coralogix_scope
- CHORE: Generate the data source with the resource. Keep lookup by id, the shared schema, and the same scopes API call.

#### resource/coralogix_custom_role
- CHORE: The resource and its data source are generated from the API contract. The schema, the import, and the requests are the same, except as listed below. A plan of the roles that 3.24.0 created from the same configuration shows no change. The data source reads a role by name with the list and then with Get, where it used the list only; both calls need the same permission, `team-roles:ReadConfig`.
- FIX: Changing `parent_role` plans a replacement: the role is deleted and created again with a new id. Before, the plan accepted the change, Update did not send it, and the apply failed with `Provider produced inconsistent result`.
- FIX: A role that the API no longer finds at update fails with `Resource no longer exists` and says to refresh. Before, the provider removed it from the state during the update, and the framework failed with `Missing Resource State After Update`.
- FIX: When Get fails after a role was created, the role stays in the state with its id, marked as tainted, so the next apply replaces it. Before, the role was lost from the state, and the next apply tried to create it again and failed with `409`.
- FIX: Importing an id that is not a number fails with `Invalid import ID`. Before, the import succeeded with an empty state.
- FIX: The data source shows the permissions that the role owns for a lookup by name, as it does for a lookup by id. Before, a lookup by name showed them together with the permissions of the parent role.
- FIX: The data source accepts `name = ""` and finds the role with the empty name, which the API allows. Before, it failed with `id or name must be provided`.

#### resource/coralogix_ip_access
- CHORE: Generate the resource from the API contract while keeping the existing set schema and enum values. API descriptions now appear on the matching resource and data-source attributes. Replace omits the optional `id` body field; Get flattens API map values into the Terraform set.
- FIX: An omitted `ip_access[].name` now round-trips the API's empty-string default without inconsistent results or a non-empty plan.
- FIX: An omitted customer-support access setting retains the value returned by Get instead of planning `unspecified` and drifting to `disabled`.
- FIX: Omitting `ip_access` no longer causes a Terraform value-conversion error. Create omits the field; Replace omits it and clears the rules, as the API does.
- FIX: An Update 404 returns an error and keeps prior state. Before, the handwritten resource removed state and Terraform followed with `Missing Resource State After Update`.
- FIX: A generic endpoint 404 during Delete is an error and keeps state. Before, the handwritten resource treated every 404 as successful deletion, including a missing API route.

#### data-source/coralogix_ip_access
- CHORE: Generate the data source with the resource. An optional `id` is passed to the API's optional Get query parameter when configured.

#### tools/iac-codegen
- FEAT: `collection: set` supports a map-of-objects Get response with list-of-objects write requests, preserving each API operation's wire shape while exposing one Terraform set.
- CHORE: Bump the generator to `v0.1.0-beta.85`; its map-to-set generation is covered by a golden fixture.

#### resource/coralogix_parsing_rules
- DOC: `order` starts with the text of the API contract (the service renumbers it when a rule-group is deleted or the rule-groups are reordered in the UI, and groups can share one), so a change of the contract reaches the docs, and adds the Terraform advice after it: leave it out unless a fixed position is needed, because a configured value can drift. The example no longer sets it.

#### resource/coralogix_rules_group
- DOC: The same `order` description and example change as `coralogix_parsing_rules`.

# Release 3.25.0

#### provider
- FIX: Reject empty string response IDs, including required IDs, before writing or recovering state in generated resources.

#### tools/iac-codegen
- FEAT: Support existing-resource batch reads through `api.getByIDs`, released required fields that Create leaves optional, and computed integer attributes kept as strings with `terraformType: String`.

#### resource/coralogix_archive_retentions
- CHORE: The resource is generated from the API contract. The schema, the import, and the requests are the same, except as listed below. A plan of the retentions that 3.24.0 created from the same configuration shows no change.
- FIX: A retention whose `name` the configuration leaves out keeps its current name. Before, the provider sent an empty name and the API rejected it, at create and at every update after a name was removed from the configuration.
- FIX: An empty `name` fails at plan with `a retention name can't be empty`. Before, it failed at apply with a 400 from the API.
- FIX: A first retention `name` that is unknown at plan, such as a variable, no longer fails with `first retention's name can't be set`. Terraform checks it again once it is known.
- FIX: A 404 for a missing API route is an error. Before, a refresh removed the retentions from state.
- FIX: Importing with any id stores the fixed id `archive-retention-settings`.
- FIX: An update that cannot find a retention tag keeps the state and asks for a refresh and a retry. Before, the error said that the refresh removes the retentions and the plan creates them again.
- CHORE: API errors read `Unable to create archive_retentions`, `Unable to update archive_retentions`, and so on.
- CHORE: A flow group that lists the same alert twice with the same `not` value (an omitted `not` is false) is rejected at plan with `Duplicate Set Element`. The released provider rejected it at apply, before it called the API.
- FIX: A key without `alerts:ReadAccessPolicy` keeps the `access_policy` of the state when the alert is read. The API answers such a key with the access block, `canReadAccessPolicy: false`, and no policy (checked on EU2: no 403), and the provider read that as an alert without a policy and cleared the value, so every refresh showed a change that the key could not apply. The data source reads the same way.
- FEAT: The resource has a generated acceptance test, and an upgrade test from 3.24.0. CI runs it in the archive shard, one test at a time.

#### data-source/coralogix_archive_retentions
- CHORE: The data source is generated with the resource. Its `id` is `archive-retention-settings`, the id of the resource. Before, it was `""`.

#### resource/coralogix_team
- CHORE: The resource is generated from the API contract. The schema, the import by id, the state version, and the requests are the same, except as listed below. A plan of a team that 3.24.0 created from the same configuration shows no change.
- FIX: `daily_quota` reads back as the value that the API stores, a 32-bit float, at its shortest decimal. Before, the read rounded it to three decimals, so a quota such as `0.1234567` failed the apply with `Provider produced inconsistent result after apply`.
- FIX: An import id that is not an integer fails at the import. Before, the import succeeded and the next refresh failed.
- FIX: When Create succeeds but the read after it fails, the state keeps the id, so Terraform marks the team tainted and the next apply replaces it. Before, the state was empty and the team stayed outside Terraform.
- CHORE: API errors read `Unable to create team`, `Unable to update team`, `Unable to delete team`, and `Unable to read team` instead of `Error creating Team`, and so on. A refresh that finds the team gone warns `Resource disappeared during read`, and an update of a team that is gone fails with `Resource no longer exists`. The data source errors read `coralogix_team not found` and `Unable to read coralogix_team`.
- FEAT: The resource has a generated acceptance test, and an upgrade test from 3.24.0. The teams API needs an organization key, so CI runs them in a shard of their own with one. The example sets `daily_quota = 0.5`.

#### data-source/coralogix_team
- FEAT: Add the `coralogix_team` data source, generated with the resource. It reads a team by `id`.

#### resource/coralogix_api_key
- CHORE: The resource is generated from the API contract. The schema, the import by id, the state version, and the state upgrade from schema version 0 are the same, except as listed below. A plan of a key that 3.24.0 created from the same configuration shows no change.
- FIX: A key created with `active = false` is created inactive. Create cannot set `active`, so the key was active and the apply failed with `Provider produced inconsistent result after apply`; Create now follows with an Update when the configuration sets another value than `true`, so the key is active for a moment first.
- FIX: An `access_policy` that differs from the stored policy only by white space or key order plans no change. Before, it planned an update, and `hashed` and `value` showed as known after apply.
- FIX: An update of a key that was deleted outside Terraform fails with `Resource no longer exists`, and the next refresh removes it from state. Before, the resource removed itself from state during the update, and Terraform failed with `Missing Resource State After Update`.
- FIX: A key that version 0 of the provider created as hashed can be updated, and keeps its `value`. Before, every update failed with `ApiKey hashing can not be updated`, because `hashed` is computed and the plan held an unknown value.
- FIX: A 404 of a gateway that has no route for the key (`Not Found: Not Found`) is an error. Before, a refresh and an update read it as "the key is gone" and removed the key from state, and a destroy succeeded without deleting the key.
- FIX: When the read after an Update fails, the apply fails with the error. Before, the error was dropped and the state kept the old values.
- FIX: When Create succeeds but the read after it fails, the state keeps the id, so Terraform marks the key tainted and the next apply replaces it. Before, the state was empty, and the key and its secret were lost.
- CHORE: Update sends every attribute, not only the changed ones, as a full replace, except `access_policy`: it is sent only when the plan changes it, as the released resource did. A caller whose key may change a key but holds no permission on its access policy gets a 403 for any request that carries `access_policy`, also an empty one (recorded on EU2), so it can still rename a key, change its `active`, presets or permissions while the policy stays the same, and needs that permission only for a change of the policy.
- CHORE: `value` is read from the answer of Get, which returns it for every key that is not hashed (recorded on EU2), not from the answer of Create. The state keeps a `value` that it has when Get returns none, on refresh and update.
- CHORE: Create no longer sends `hashed = false`: `hashed` is computed, and the API reads an omitted value as `false` (recorded on EU2).
- CHORE: A change of any `owner` id replaces the key through one plan modifier on `owner`, not one on each id, so the plan names `owner` as the reason. The key is replaced in the same cases. The owner ids have a description.
- CHORE: An `access_policy` that no configuration states (an import, the data source) shows the text that the API returns, not the same JSON with sorted keys.
- CHORE: API errors read `Unable to create api_key`, `Unable to update api_key`, `Unable to delete api_key`, and `Unable to read api_key` instead of `Error creating coralogix_api_key`, and so on. A refresh that finds the key gone warns `Resource disappeared during read`. A `team_id` that is not an integer reads `Invalid id`.
- FEAT: The resource has a generated acceptance test, and an upgrade test from 3.24.0.

#### data-source/coralogix_api_key
- CHORE: The data source is generated with the resource. It reads a key by `id`, and a hashed key is still an error (`Key value is required`). `access_policy` has the description of the resource, which also says how to clear a policy, and the owner ids have a description. API errors read `Unable to read coralogix_api_key`, and a key that is gone reads `coralogix_api_key not found`.

#### resource/coralogix_archive_logs
- FIX: A response without the `s3` object no longer crashes the read. The fields of the object read as null, as the generator now reads any inlined object that the API leaves out.

#### resource/coralogix_alert
- CHORE: The resource is generated from the API contract. The schema, the import by id, the state version, and the requests are the same, except as listed below. A plan of an alert that 3.24.0 created from the same configuration shows no change. The handwritten code stays only for what the contract cannot state: the schedule (stored in UTC), `access_policy`, the `group_by` and `override.priority` plans, and the validations that the schema no longer holds.
- CHORE: Types that differ: `type_definition.logs_anomaly.percentage_of_deviation` and `type_definition.metric_anomaly.percentage_of_deviation` are 32-bit floats, `latency_threshold_ms` of `tracing_immediate` and `tracing_threshold` is an integer (a fraction or a negative value fails at validation, where the API refused it before). The descriptions come from the API contract, and the lists of valid values that some of them carried are gone. `type_definition` rejects a missing or a second type with one error per type instead of one error, and a webhook with both `integration_id` and `recipients` fails twice.
- CHORE: API errors read `Unable to create alert`, `Unable to update alert`, `Unable to delete alert`, and `Unable to read alert`, and a refresh that finds the alert gone warns `Resource disappeared during read`. A request omits the empty lists, the empty strings, and the zero enums that it sent before (`group_by`, `notification_payload_filter`, `priority = P5`, `lucene_query = ""`), which the API stores the same.
- CHORE: Read and Delete treat only the 404 of the alert itself (`Not Found: <message>`, which the alert API answers for an unknown, a malformed, and a deleted id) as "the alert is gone". A 404 of a route that does not exist, for example in a region without the service, is an error. Before, any 404 meant that the alert was gone.
- CHORE: `of_the_last = ""` of a metric alert is refused by the API (400) when the apply runs. Before, the apply succeeded and then failed as inconsistent.
- CHORE: An empty or doubled `type_definition` reports one error for each alert type (15), where the released resource reported one or two. A flow stage that lists the same alert twice in `alert_defs` is applied and then reported as inconsistent; before, it failed with `Duplicate Set Element`.
- CHORE: A state upgrade from schema version 1 or 2 reads the alert with the access policy (`include_access_permissions=true`, retried without it on a 403), so the upgraded state also has `access_policy`.
- FIX: An explicit empty collection (`group_by = []`, `notification_payload_filter`, label filters, tracing label filters, flow `stages`, groups, and `alert_defs`) round-trips. Before, the apply failed with `Provider produced inconsistent result after apply` and the next plan was not empty.
- FIX: `percentage_of_deviation` of a logs or metric anomaly alert reads back as the value that the API stores, a 32-bit float, at its shortest decimal. Before, `0.1` read back as `0.10000000149011612` and failed the apply.
- FIX: A span field in `tracing_label_filters.span_fields` without `filter_type` works. Before, the apply failed with a value conversion error.
- FIX: `no_data_policy.state` of a `logs_threshold` or `metric_threshold` alert keeps its value when only `auto_retire_seconds` is configured. Before, the plan showed the state as unknown, the API answered `UNSPECIFIED`, and every later plan showed a change.
- FIX: An update of an alert that was deleted outside Terraform fails with `Resource no longer exists` and the advice to refresh. Before, it failed with `Missing Resource State After Update`.
- FIX: The webhook `retriggering_period` that the configuration leaves out comes from the state webhook with the same `integration_id` or `recipients`. Before, it came from the webhook at the same position in the set, which gave a webhook the period of its neighbour.
- FIX: Removing `description` from the configuration clears it on the alert. The API keeps a stored description that an update omits, so an update now sends `description: ""` when the configuration has none, and an empty description reads back as null (a configured `description = ""` stays). Before, the apply failed with `Provider produced inconsistent result after apply` and the alert kept the old text.
- FEAT: The resource has a generated acceptance test, and an upgrade test from 3.24.0 (also for a schedule with a UTC offset).
- FEAT: Add `evaluation_period_minutes` to `type_definition.analytics_immediate` and `type_definition.analytics_threshold` (preview). It sets how often the alert is evaluated. When it is omitted, the API uses the smaller of 10 and `timeframe_minutes`, and the state keeps it null. The API checks the range and that the value does not exceed `timeframe_minutes`.

#### data-source/coralogix_alert
- CHORE: The data source is generated with the resource. It reads an alert by `id` with the schema of the resource, shows `access_policy` for a key that may read it, and fails with `coralogix_alert not found` for an id that does not exist.
- FEAT: Add `evaluation_period_minutes` to `type_definition.analytics_immediate` and `type_definition.analytics_threshold` (preview), the same attribute as on the resource.

#### tools/iac-codegen
- CHORE: Bump the generator to `v0.1.0-beta.71`. Every generated resource reads and writes its id through small helpers (`apiID`, `setAPIID`, `idStateValue`); the requests and the state are the same.
- FEAT: The id of an existing resource can be inside a one-property object that `unwrap` names, also in a Create response that holds only the id, as the teams API returns `{"teamId": {"id": 1}}`. A data source lookup by name reads the id in the same wrapper of the List item.
- FEAT: `terraformType: String` on an int64 resource id keeps a released String id: the state holds the decimal text, the calls parse it, and a non-integer import id is an error at the import. A data source lookup by name does not parse the id that it leaves null.
- FEAT: `storedAs: float32` on a double field reads a value that the API stores as a float32 as its shortest decimal, so `0.3` reads back as `0.3` instead of `0.30000001192092896`. A plan or state value of the same float32 stays, so a configured `0.123456789` does not make the apply inconsistent.
- CHORE: Bump `coralogix-management-sdk/iac` to the version that reads a resource id inside a one-property wrapper (coralogix-management-sdk#736). Before, `tfgen check` panicked on such an id.
- FEAT: `updateAs` on a field line names the path of a field in the Update body only, for an API that calls a value `newName` in Update and `name` in Create and Get. Create keeps the field name, or the `requestAs` path.
- FEAT: `updateDefault` on a field line gives the value that Create leaves in a field that only Update can set, when the contract cannot declare it as the Update default because an omitted value in Update keeps the stored value. The field is managed: Create follows with an Update when the configuration sets another value, and Update sends the value when the configuration no longer sets it. The line is refused where Create has the field, and unused when the contract declares the default.
- FEAT: An `unwrap` entry also collapses a wrapper that only Update holds (Create and Get hold a list, and Update holds it in a one-property object). Before, the check reported `FIELD_TYPE_INCONSISTENT`.
- FEAT: `itemName` on a list or set field shows a list of objects as the strings of one property of the items, for a response that holds each preset as `{name, permissions}` and requests that send the names.
- FEAT: `sensitive: true` on a field line marks the attribute sensitive.
- FEAT: `terraformType: String` works on any int64 field, not only the resource id, for example the `team_id` of an owner. The validators over other attributes follow the type; a contract limit of the number is refused.
- FEAT: `readNullAs: empty` also reads a missing string as `""`.
- FIX: A `required` or `optional` line on a field of the resource component is no longer reported as stale when no request body reaches the component: the required list of the Get response says nothing about a Create body of its own.
- CHORE: Bump `coralogix-management-sdk/iac` to the version that has `updateAs`, `updateDefault`, the request-only wrapper, and `itemName`.
- CHORE: Bump the generator to `v0.1.0-beta.76`. The generated packages are the same; only `versions.yaml` changes.
- CHORE: Bump the generator to `v0.1.0-beta.77`. The generated files of every resource are the same.
- CHORE: Bump the generator to `v0.1.0-beta.78`.
- FIX: The generated flatten reads an inlined object that the API leaves out (a field moved out of an optional object with `inline`) as an empty object, so its fields are null. Before, it read through the missing pointer and the provider crashed on refresh and import.
- FEAT: `inline` accepts an object that holds a `oneOf`. Its arms become top-level fields of the resource, and a `groups` line collects them as for any top-level `oneOf`. `required: true` on an `inline` line states that the API always has the object, for a contract that cannot write it (a message field of a request has no `required` list). Before, the generator stopped with `INLINE_UNSUPPORTED`.
- FEAT: `modifyPlan: true` adds a `ModifyPlan` hook to an existing resource. It runs after the generated plan steps (enum aliases, plan equals state, equality), is skipped on destroy and when a generated step failed, and sees the final plan, so a rule that no attribute modifier expresses, such as a planned value inside a set of objects, can be set there.
- FEAT: `extraAttributes` can be a `bool`, a `list`, or an `object` with nested `attributes`, and can be Optional+Computed (`optional: true` with `computed: true`) with a static `default`, `useStateForUnknown`, and, on a string, `equality: json` or `yaml`. They are Terraform-only: expand sends nothing, flatten starts them as a typed null, and a hook converts them. Before, an extra attribute was a plain optional string, set of strings, map, or dynamic value.
- FIX: An Optional and Computed child of a Terraform-only `extraAttributes` object that the configuration leaves out no longer makes the generated resource drop the whole object from the state. The planned object, with its unknown child, reaches `AfterFlatten`, which can set the child; a value that is still unknown after the hook is an error that names the attribute, before the state is written.
- FEAT: `default` on a field line takes `[]` on a list or set of objects, `null` on a list, set, map, or object, and an object (`{}` for an object of nulls, `{name: value, ...}` for one with values, nested objects included), for an Optional and Computed attribute that plans a static value when it is omitted. The values are checked against the attribute types, the enum values, and the validators of the lines, a default that differs from the `default` of an attribute inside the object is an error, and an extra attribute of the object is null. Before, only a string, a bool, a number, and `[]` on a list of plain values were defaults.
- FEAT: `requestValueBy` accepts an enum that the contract writes as `allOf` of one `$ref` with a description, as `requestValue` already did, so the value that Create and Update send can follow the object that is set without a handwritten table. Before, the generator stopped with `requestValueBy needs a string or a string enum`.
- FEAT: `terraformType: Int64` accepts a signed 64-bit number that the API sends as a string (the digit pattern `^-?[0-9]+$`), as it did for the unsigned one. The attribute is an Int64, expand sends its decimal text, and a read of a text that is no 64-bit number is an error. Before, the generator stopped with `integer format "int64" is not supported`.
- FEAT: `collection: set` on the list inside a wrapper that `unwrap` collapses makes the attribute a set (`{"recipients": {"emails": [..]}}` as a set of strings). Before, the line was reported as unused (`OVERRIDE_UNUSED`).
- FEAT: `asString: true` shows a oneOf of an enum and a string as one string attribute: a spelling of the enum selects the enum arm and any other text the string arm, and a read gives back whichever arm the API has. The validator is the union of the enum spellings and the `regexMatches` pattern of the line, and the generator refuses a pattern that matches a spelling. Before, the oneOf was a nested object with one attribute per arm.
- FEAT: A group of `types.<Type>.groups` can be `optional`, `computed`, and `useStateForUnknown`, for a released Optional and Computed object that the API has as plain fields, and `types.<Type>.useStateForUnknown` puts the modifier on the object of each item of a list or set. Inside a set item the group takes the state of the item that the planned item matches, not the item at the same index, so one group no longer takes the value of its neighbour. A group that the configuration sets from a value that is unknown at plan time stays unknown. Before, a group was always a required object.
- FIX: `requestValueBy` names an object that a top-level `groups` line holds, as the arms of a oneOf are in a group of the resource. Before, the generated code read the object from the model of the request and did not compile.
- FEAT: `getHooks: true` adds `Get` and `AfterGet` hooks to an existing resource and its data source. `Get` replaces the Execute step of the Get call and receives a factory of the generated request (with the context, the id, and the fixed query values already set), so it adds a query parameter or retries the call, for example without a parameter that a key may not use, and its errors are classified like the generated call's; `AfterGet` receives the whole Get response, with the values next to the resource, and the state that was written. Resources without the line are unchanged. Before, a read that needed a query parameter, a retry, or a sibling of the resource could not be generated.
- FEAT: `enumValuesInDescription: true` (top level, existing resources) appends the accepted Terraform values of an enum attribute to its description, as ` Valid values: ["A" "B"].`, so the generated docs list them as the handwritten docs did. The list is the one of the validator: the spellings of the `enums` line, and the zero value only when the validator accepts it. It applies to a string enum and to a list or set of one, also inside nested objects and items, and to the data source. A description that a field line states, one that already says `Valid values`, and an attribute without an enum validator stay as they are. A resource without the key is unchanged.

# Release 3.24.0

#### resource/coralogix_parsing_rules
- CHORE: The resource is generated from the API contract. The schema, the import by id, the state version, and the requests are the same, except as listed below. A rule group created without `active` is still created inactive, and one without `order` is still added last.
- FIX: An update of a rule group without `order` in the configuration keeps its place. Before, every update sent `order = 0`, which the API reads as "after every other group", so changing only the description moved the group to the end of the processing order. A new rule group without `order` is still added last. Removing `order` from the configuration now keeps the current order; set a value to move the group. When the same apply deletes a group before it, the update sends the order that the plan read, and the API lowered the orders after the deleted group, so the updated group can share its order with the next one. Set `order` to control the position exactly.
- FIX: Destroy of a rule group that was deleted outside Terraform succeeds. Before, it failed with the 404 of the API.
- FIX: `block.keep_blocked_logs` and `replace.replacement_string` are required. The API refuses a block rule without `keep_blocked_logs` and a replace rule without `replacement_string`, so a configuration without them always failed at apply with `Missing ...` from the API. Now the plan reports the missing attribute. `replacement_string = ""` still removes the match.
- FIX: An update of a rule group that was deleted outside Terraform fails with `Resource no longer exists`, and the next refresh removes it from state. Before, it failed with the raw 404 of the API.
- CHORE: A rule with no type, or with two, reports `Invalid Attribute Combination` at `block` instead of `parse`. The rule is the same: exactly one type per rule.
- CHORE: API errors read `Unable to create parsing_rules`, `Unable to update parsing_rules`, `Unable to delete parsing_rules`, and `Unable to read parsing_rules` instead of `Error creating coralogix_parsing_rules`, and so on. A refresh that finds the rule group deleted warns `Resource disappeared during read`.
- CHORE: A refresh that gets a 404 of a route that does not exist fails instead of removing the rule group from state. A severity, format standard, or destination field that the provider does not know fails the read instead of reading as `""`.
- CHORE: A read fails with `Invalid response from server` when the API returns a rule without parameters or with two kinds of parameters, or a matcher without exactly one of an application, subsystem, or severity. Before, the rule or the matcher was left out, and a matcher with two values was read twice. The API refuses a rule without parameters on write.
- CHORE: When Create succeeds but its response cannot be written to state, the state keeps the id, so Terraform marks the rule group tainted and the next apply replaces it, instead of leaving it outside Terraform.
- CHORE: Create and Update send the rule matchers grouped by kind: applications, then severities, then subsystems. The attributes are sets, so plans do not change.
- CHORE: A configuration without `rule_subgroups` sends `ruleSubgroups: null`, and `rule_subgroups = []` sends an empty list, instead of leaving the field out. The API refuses all three the same way: a rule group needs a rule.
- FEAT: The resource has a generated acceptance test, and an upgrade test from 3.23.0.

#### data-source/coralogix_parsing_rules
- CHORE: The data source is generated with the resource and uses its schema.
- FIX: A read of an id that does not exist fails with `coralogix_parsing_rules not found`. Before, it warned that the rule group would be recreated, which a data source cannot do, and returned no data.
- CHORE: API errors read `Unable to read coralogix_parsing_rules` instead of `Error reading coralogix_parsing_rules`.

#### resource/coralogix_archive_metrics
- CHORE: The resource is generated from the API contract. The requests are the same. A plan of a metrics archive that 3.23.0 created from the same configuration shows no change.
- FIX: `retention_policy` is no longer computed. A configuration without it now clears the retention policy, also one that was set outside Terraform or came with an import: the first plan after the upgrade shows `retention_policy` removed. Before, the plan showed no change and the API kept the policy. Add `retention_policy` to the configuration to keep it.
- CHORE: An import with any id stores `archive-metrics-settings`, the id that Create stores. Before, it kept the given id.
- FIX: A refresh that gets a 404 for a missing route fails. Before, it removed the resource from state as if the metrics archive were gone.
- CHORE: Destroy warns `Resource not deleted`: the API cannot remove the metrics archive, so it keeps its last configuration. Before, destroy was silent.
- CHORE: API errors read `Unable to create archive_metrics`, `Unable to update archive_metrics`, and `Unable to read archive_metrics` instead of `Error creating coralogix_archive_metrics`, and so on. A refresh that finds no metrics archive warns `Resource disappeared during read`.

#### data-source/coralogix_archive_metrics
- CHORE: The data source is generated with the resource and uses its schema. `id` reads `archive-metrics-settings`; before, it was empty.
- FIX: A read when no metrics archive exists fails with `coralogix_archive_metrics not found`. Before, it warned that the archive would be recreated, which a data source cannot do.
- CHORE: API errors read `Unable to read coralogix_archive_metrics` instead of `Error reading coralogix_archive_metrics`.

#### resource/coralogix_recording_rules_groups_set
- CHORE: The resource is generated from the API contract. The schema, `yaml_content`, the import by id, and the state version are the same, and a state of schema version 0 is upgraded by reading the set (its `yaml_content` is kept).
- FIX: A set without `name` can be created; the API names it after its id. Before, the unknown name was sent as `""` and the API refused it.
- CHORE: Create leaves out an `interval` or `limit` that the configuration does not set, and the API stores its default (60 and 0). Before, Create sent 60 and 0. As before, `interval` and `limit` are `Optional` and `Computed`: removing them, or changing them outside Terraform, keeps the stored value. Set them to change it.
- FIX: An `interval` or `limit` that the configuration does not set now becomes the API default (60 and 0). Before, removing it, or changing it outside Terraform, kept the stored value. A group that leaves either out and has another stored value, such as one set in the UI, plans an in-place update to the default on the first plan after the upgrade. Set `interval` or `limit` to keep a value.
- FIX: Changing a group whose rules leave out `labels`, or setting `rules = []`, no longer fails the apply with `Provider produced inconsistent result`. Reordering the rules of a group no longer copies the labels of one rule to another.
- FIX: An update of a set that was deleted outside Terraform fails with `Resource no longer exists`, and the next refresh removes it from state. Before, Terraform failed with `Missing Resource State After Update`.
- FIX: A 404 for a missing API route is an error. Before, the refresh removed the set from state. A set that the API does not find is still removed, with the warning `Resource disappeared during read`.
- FIX: When the read after a create fails, the state keeps the id of the new set, so Terraform marks it tainted instead of losing it, and the next apply deletes it and creates it again. Before, the set stayed in the API with no state, and every later apply failed with `duplicate_rule_group_set_name`.
- CHORE: A negative `limit` is an error at apply, before the request. Before, the API refused it.
- CHORE: `labels` stays `Optional` and `Computed`, as before: removing it does not clear the labels, and a change of another value of the rule keeps them. Set `labels = {}` to clear them. The labels are now matched to a rule by its group name and `record`, so reordering rules no longer moves them to another rule. A rule whose `record` changes keeps the labels of the rule that the group no longer has, when the group has as many new records as removed ones; they pair in order.
- CHORE: Upgrading a state of schema version 0 reads the set from the API. When the set was deleted outside Terraform, the upgrade fails with `Resource no longer exists`; run `terraform state rm` on its address, and the next plan creates it again. Before, the upgrade kept the state and the refresh removed it.
- CHORE: API errors read `Unable to create recording_rules_groups_set`, `Unable to update recording_rules_groups_set`, and so on, instead of `Error creating coralogix_recording_rule_groups`.

#### data-source/coralogix_recording_rules_groups_set
- CHORE: The data source is generated with the resource and uses its schema.
- FIX: A read of an id that does not exist fails with `coralogix_recording_rules_groups_set not found`. Before, it warned that the set would be recreated, which a data source cannot do.
- CHORE: A group without rules reads `rules` as `[]`, as the API returns it, instead of null.

#### resource/coralogix_webhook
- CHORE: The resource and data source use generated code. The released schema, ten webhook types, import, and write-only fields remain available.
- FIX: Empty email and Slack collections now produce a stable plan after apply.
- FIX: A failed read after Create keeps the new id in state. Terraform can then delete the partial resource.
- FIX: Delete succeeds when the webhook is already absent. An Update of an absent webhook keeps the prior state and returns an error. The next refresh can remove it.
- CHORE: The SDK sends empty strings for omitted fields that the API requires. The API rejects these configurations as before. A legacy Microsoft Teams webhook can still be read and imported. Its rejected update now reports that this type is deprecated.

#### resource/coralogix_action
- CHORE: The resource is generated from the API contract. The schema, the import by id, and the state version are the same. A plan with an action that was created by 3.22.1 shows no change.
- FIX: An update of an action that was deleted outside Terraform fails with `Resource no longer exists` and the next refresh removes it from state. Before, it printed a warning with a pointer instead of the id, and Terraform failed with `Missing Resource State After Update`.
- CHORE: The plan rejects what the API rejects at apply: a `name` of more than 50 characters, a `url` that does not start with `http://` or `https://`, and values over the API size limits (`description`, `dpxl_filter`, `applications`, `subsystems`, `url_fields`). Before, `url` accepted any text that parsed as a URL, so `ftp://example.com` failed at apply.
- CHORE: Update sends `description = ""` and `dpxl_filter = ""` when they are not set, so removing them from the configuration clears them (the API keeps a value that a request omits). Create omits them, as before. They still read back as null.
- CHORE: API errors read `Unable to create action`, `Unable to update action`, and `Unable to read action` instead of `Error creating coralogix_action`, and so on. A refresh that finds the action deleted warns `Resource disappeared during read`.

#### data-source/coralogix_action
- CHORE: The data source is generated with the resource and uses its schema.
- FIX: A read of an id that does not exist fails with `coralogix_action not found`. Before, it warned that the action would be recreated, which a data source cannot do.
- CHORE: API errors read `Unable to read coralogix_action` instead of `Error reading coralogix_action`.

#### resource/coralogix_integration
- CHORE: The resource is generated from the API contract. The schema, the requests, and the state are the same as before, including that a change of `version` updates in place and a change of `integration_key` replaces the resource.
- FIX: When the test call of Create or Update fails, the error shows the message of the API (`API responded with an error: 400 Bad Request — {...}`). Before, it showed only the status line.
- FIX: An update of an integration that was deleted outside Terraform fails with `Resource no longer exists`, and the next refresh removes it from state. Before, it failed with the raw 404 of the API.
- CHORE: Parameters are sent sorted by key. Before, their order was random.
- CHORE: API errors read `Unable to create integration`, `Unable to update integration`, `Unable to delete integration`, instead of `Error creating coralogix_integration`, `Error update coralogix_integration`, `Error deleting coralogix_integration`. A refresh that finds no integration warns `Resource disappeared during read`.
- FEAT: The resource has a generated acceptance test (`AWS_TEST_ROLE`, which the acceptance workflow already has, names a role that the tenant can assume).

#### data-source/coralogix_integration
- CHORE: The data source is generated with the resource. The schema, and the state of a read by id, are the same as before: every parameter of the backend, a secret as `<redacted>`.
- FIX: A read of an id that the API does not find fails with `coralogix_integration not found`. Before, it only warned and returned an empty result.
- CHORE: API errors read `Unable to read coralogix_integration` instead of `Error reading coralogix_integration`.

#### resource/coralogix_tco_policies_logs, resource/coralogix_tco_policies_traces, resource/coralogix_tco_policies_rum
- CHORE: The resources are generated from the API contract. The attributes, their types, the requests the API sees, and the state are the same as before; the changes are listed below. A plan (with refresh) of policies that were created by 3.23.0 shows no change; with `-refresh=false` it shows `id` being set, and that apply sends no write.
- CHORE: `id` holds the fixed id of the resource (`tco-policies-logs`, `tco-policies-traces`, `tco-policies-rum`). Before, it was null.
- CHORE: Create and Update read the policies back with Get after the write, so the state holds what the API stores.
- FIX: The warning about a `starts_with` or `includes` rule with more than one value names the attribute of the policy (`policies[0].subsystems`). Before, it named a top-level `subsystems` that does not exist.
- FIX: The `names` of `applications` and `subsystems`, and of `services` and `actions` of `coralogix_tco_policies_traces`, reject a value with any upper-case letter (`App-A`). The API lowercases these names. Before, only a value with no other character than upper-case letters was rejected, and a mixed-case value failed the apply with `inconsistent result` and planned a change every time. `services.names` had no such validator.
- FIX: The `names` of `applications`, `subsystems`, `services`, and `actions` reject a value with a comma (an empty value was already rejected). The API stores the names of a rule joined by commas, so such a value read back as two names and the apply failed with `inconsistent result`.
- FIX: A refresh that gets a 404 from the API fails with `Unable to read tco_policies_logs` and keeps the state. Before, it warned that the policies would be recreated and removed them from state, although the API never answers 404 for missing policies: a 404 means a wrong route.
- CHORE: API errors read `Unable to create tco_policies_logs`, `Unable to update tco_policies_logs`, and `Unable to read tco_policies_logs` (and the same for traces and RUM) instead of `Error creating coralogix_tco_policies_logs`, and so on.
- FIX: An empty `policies` list of `coralogix_tco_policies_traces`, and a policy with `tags = {}`, store what the configuration says. Before, the apply failed with `inconsistent result` and every plan showed a change.
- FEAT: The resources have generated acceptance tests, which also check that policies created by 3.23.0 plan no change. All TCO policy tests run in their own serial CI shard, because each source type has one list of policies per company.

#### data-source/coralogix_tco_policies_logs, data-source/coralogix_tco_policies_traces, data-source/coralogix_tco_policies_rum
- CHORE: The data sources are generated with the resources and use their schema.
- FIX: `coralogix_tco_policies_traces` with no policies reads `policies = []`, as the logs and RUM data sources do. Before, it read null.
- FIX: A read that gets a 404 from the API fails with `Unable to read coralogix_tco_policies_logs | id tco-policies-logs: 404 Not Found ...`. Before, it only warned and returned no result. The API never answers 404 for missing policies: a 404 means a wrong route.
- CHORE: API errors read `Unable to read coralogix_tco_policies_logs | id tco-policies-logs: ...` instead of `Error reading coralogix_tco_policies_logs`, and the same for traces and RUM.

#### resource/coralogix_slo_v2
- FEAT: New optional `sli.apm_sli.filters[].match_operator` (`is`, `starts_with`, `ends_with`, `includes`, or `unspecified`), from the new API contract. All items of a list use the same mode: all `unspecified` (the default, the legacy mode) or all set. The API returns `unspecified` for a filter that has none, so the attribute is computed with that default. The data source shows it too.
- CHORE: The generated acceptance test covers the APM SLI, with the service in `CORALOGIX_SLO_V2_APM_SERVICE`.
- FIX: Removing `ownership_tags` from the configuration of an APM SLO (a `coralogix_slo_v2` with `sli.apm_sli`) clears the tags. Before, the API kept them when a request left them out, and the apply failed with "Provider produced inconsistent result after apply: .ownership_tags: was null, but now ...". The provider now sends an empty `ownershipTags` with a request that has none; a metric SLO clears its tags the same way as before.

#### resource/coralogix_configuration_group
- DOCS: The descriptions of the attributes follow the new API contract.

#### provider
- CHORE: Bump `coralogix-management-sdk` to the version with the rule groups contract. The SDK holds required fields as values. The TCO policies still send `description` and `priority` on every create, with no change to plans. The new SDK leaves out the null `severities` next to a TCO `dpxl_expression`; the API reads it as empty.
- CHORE: Bump `coralogix-management-sdk` to the version with the recording rules contract: unordered `groups`, the defaults of `interval` (60) and `limit` ("0"), which the response requires, and `groups` required with at least one item in Create and Update.
- CHORE: Bump `coralogix-management-sdk` to the version with the actions contract: the defaults of `isHidden` and `isPrivate`, `createdBy` as output-only, and the description of the replace.
- CHORE: Bump `coralogix-management-sdk` to the version with the integrations contract. The SDK holds the required fields of `IntegrationMetadata` and `DeployedIntegrationInformation` as values; `coralogix_integration` adapts, with no change to plans. The dashboard tests answer a Get with the `permissions` object that the SDK now requires in the response.
- CHORE: Bump `golang.org/x/crypto` to v0.58.1-0.20261009181718-2f1f834330b2 to clear GO-2026-5932. The provider does not import `golang.org/x/crypto/openpgp`. No change to provider behavior.

#### data-source/coralogix_archive_logs
- FIX: A read that the API fails names the fixed id `archive-logs-settings` in its error. Before, it named `archive_logs`.

#### tools/iac-codegen
- FEAT: `api.overwrite` generates a collection resource: one write replaces every item of a kind, and one Get with fixed `getQuery` values lists them (the TCO policies). Create and Update send the write and read back with Get; Delete sends the write with no items. Before, `tfgen check` stopped with `UPSERT_SHAPE_UNSUPPORTED`. The data source sends the same query.
- FEAT: `types.<Type>.requestWrapper`, `requestAs` on a nested field, and `negate` describe a request item that holds the fields of the read item in a wrapper, under another name, or negated (`{policy: {disabled}}` for `{enabled}`). Before, `requestAs` worked only on a field of the resource component.
- FEAT: `inline: true` works on an object field of a nested component too: its fields are attributes of the component, in the response and in the request item that holds the same object. A missing oneOf arm reads as null fields. Before, inline applied only to a field of the resource component.
- FEAT: Validator lines `lengthAtMost` and `keysAre` (a pattern for each key of a map) state the released `stringvalidator.LengthAtMost` and `mapvalidator.KeysAre` validators.
- FEAT: `enums.<Enum>.zeroNull: true` reads the zero value (`*_UNSPECIFIED`) as null and does not accept it, for a released resource that did so, as a new resource does. Before, an enum line needed a `zero` value, so the zero read back as that value.
- FEAT: `split: ","` shows a string of comma-separated values as a set of strings, and a `regexMatches` validator line checks each element of a list or set of strings.
- CHORE: Bump the generator to `v0.1.0-beta.69`, and the SDK `iac` module to the commit with the collection resource and the TCO policies contract. Every generated resource is regenerated with it.
- FIX: The error of a singleton data source names the fixed id of the resource (`archive-logs-settings`). Before, it named the type name (`archive_logs`).
- FIX: Delete of an `api.overwrite` resource fails on a 404. The write never answers 404 for items that are gone already, so a 404 is a route that does not exist and the items can still exist. Before, Delete treated it as success.
- FIX: Create of an `api.overwrite` resource keeps the fixed id in state when the Get after the write fails, so Terraform marks the resource as tainted. Before, the state stayed empty and the next apply wrote the items again as a new resource.
- FIX: A `split` attribute rejects an element that is empty or holds the separator, which would read back as no element or two, and reads `""` from the API as an empty set, not a set of one empty string. The `""` server default that the contract implies for the string does not apply to the set, so `names` stays optional and removing it clears it. Before, both failed with `inconsistent result` after apply.
- FIX: A request path (`requestAs`, `requestWrapper`) or an `inline` line that goes through an optional object of the request leaves the object out when the configuration sets none of its attributes, also those that a `groups` line moves into a group: each object counts only the group fields that write to it. A configured `""`, `false`, `0`, or `{}` still sends it. Before, the request sent an empty object, which an API can read as a value.
- FIX: A list with `keepPriorOrder` compares its items through an optional object that expand left out, or that the API left out of an inlined response object, as an empty object. Before, the comparison read through the nil pointer and the refresh panicked.
- FIX: A package whose only prior-state reader is a `keepPriorOrder` list now gets the `priorItems` helper. Before, it did not compile.
- FIX: `inline` on an optional object of the response is refused when the object holds a required scalar, which would read back as `""`, `false`, or `0` instead of null when the API returns no object.
- FIX: An `inline` line on `C.f` inlines `f` in `C` and in the request components that only a request holds. Before, it also inlined a field of the same name and object in another response component. A line whose object two request components hold is refused, since its request counterpart is unclear.
- FIX: `negate` on a field of the resource component, `zeroNull` on an enum that a list or set holds, and `zeroNull` on an enum field with a `default` (a missing value reads as null, not the planned default) are refused. Before, the generator accepted them and ignored the line.
- FIX: A field line with `inline: true` refuses `requestAs`, `negate`, and `split` next to it, like any other key. Before, they were accepted and ignored.
- FEAT: An existing-resource Create body that is the resource itself, while only the Update body wraps it in `api.requestWrapper`, generates a flat Create request. Before, the wrapper applied to both bodies and the SDK check failed on Create. The model of the SDK `iac` module infers this from the spec, so no key is needed.
- CHORE: Bump the generator to `v0.1.0-beta.68`.
- FEAT: A nested server default inside a set works when the response requires the field, as the recording rules group sets do for `interval` and `limit`. Before, the generator refused every nested server default in a set.
- FIX: A nested server default inside a set reads the configuration of the set item that the planned item matches. Before, it read the item at the same index, which can be another item, so an item that set the field next to one that left it out planned the field as unknown on every plan, and the next apply reset it to the default.
- FEAT: A field line that only adds a text, a validator, or `terraformType` keeps the nested server default of the contract, as a top-level field already did. Before, any line removed it.
- FEAT: `terraformType: Int64` also applies to a uint64 that the API sends as a string, for a released Int64 attribute; the contract may then allow 20 digits, and flatten reports a value above the Int64 maximum. A skipped uint64 field is no longer checked for its length.
- CHORE: Bump `coralogix-management-sdk/iac` to the version that lets a request require more list items than the response declares (coralogix-management-sdk#729). No generated package changes.
- FEAT: A digit string (a 64-bit number that protoc-gen-openapiv3 writes as a string with a digit pattern and no format) is read as the integer that it holds only where a `terraformType: Int64` line names the field. Any other digit string stays a string, such as a company id that the API only validates as digits. No generated package changes.
- FEAT: A `type: string` extra attribute of the resource that is neither `computed` nor `writeOnly` keeps the value of the plan or the prior state, as a dynamic one does, for a text that a handwritten hook turns into request values. Before, the state read it as null.
- FIX: A state upgrade by refresh keeps the value of a dynamic or string extra attribute that the prior schema has. Before, the upgraded state had null, because the API holds no value of it, and a `RequiresReplace` on the attribute then replaced the resource.
- FIX: A `required: true` line on a nested component that no request body reaches (a response-only `OutRuleGroup`) is not reported as stale. Before, the check read the required list of the response, which binds no request.
- FIX: The check for a stale `required` or `optional` line reads only the requests of the resource's own Create and Update. Before, a component that another operation in the contract sends counted as requested, and the line was reported as stale.
- FIX: A `useStateForUnknown` or `useNonNullStateForUnknown` line on a nested field keeps the released behavior: no server-default modifier follows it and plans the removed value as unknown.
- FIX: A state upgrade by refresh restores a kept extra attribute of the prior state before `AfterFlatten`, so the hook can still replace it. Before, the prior value was written over the hook's.
- FIX: The server default inside a set item checks every attribute down to the set, so a set that the configuration leaves out inside a configured object is not read as a removal. Before, only the top-level attribute was checked.
- FEAT: A nested server default inside a set within another set is refused at generation, because the plan modifier can address only the outermost set in the configuration.
- FIX: The stale-line check of an upsert or a `delete: none` resource reads the Create and Update that `api.operations` names. Before, the model of such a contract could not be built before reshape, so the check read the requests of every operation, and a `required` line on a component that another operation sends was reported as stale.
- CHORE: Bump the generator to `v0.1.0-beta.54`.
- FEAT: `types.<Type>.extraAttributes` can set `dynamic: true` for a Terraform-only `DynamicAttribute` (a `types.Dynamic` model field), `required: true` for a required one, and `inUpdate: true` on an attribute of a resource whose Update replaces it, so that a change of only that attribute makes an Update. A handwritten `BeforeWrite` hook turns the value into request values. An extra attribute can take the name of a skipped API field. The API holds no value of it, so a Create, Update, or Read keeps the value of the plan or the prior state, with no hook.
- FEAT: `updatedValues` in `acceptance.yaml` gives the updated config of the generated acceptance test another expression for a field that `values` sets, for a value that the generator cannot change on its own, such as the object of a dynamic attribute. A line for an immutable or skipped field, or one that `values` does not set, is an error.
- FEAT: An existing resource whose Create and Update requests hold another component than the resource in their wrapper can map a field to its request path with `requestAs` on the field line (a renamed property, or one inside an object), and send the Update id beside the wrapper with `api.updateIDOutsideWrapper`.
- FEAT: `upgradeValues` in `acceptance.yaml` gives every config of the generated upgrade test another expression for a field that `values` sets, for a value that must differ from the lifecycle test's, such as a routing label that is unique across routers. A line without `upgradeFrom`, for a path that `values` does not set, or for a path that an `upgradeCases` entry also sets, is an error.

#### resource/coralogix_ip_access
- CHORE: Add a schema and lifecycle baseline for the handwritten resource, with an opt-in recorder for checking the API fake against a disposable tenant.

# Release 3.23.0

#### resource/coralogix_alert
- FEAT: New optional `access_policy` attribute: the alert's PBAC access-policy JSON, bringing alerts to parity with `coralogix_dashboard` and `coralogix_api_key`. Setting a value makes the provider own the policy and re-apply it whenever the alert is updated; `""` removes the remote policy; leaving it out leaves the policy unmanaged. While the attribute is set (including `""`), every update of the alert sends it and therefore requires the `alerts:UpdateAccessPolicy` API-key scope; reading it back needs `alerts:ReadAccessPolicy`. Changes made elsewhere show as drift for keys with the read scope; for keys without it, the policy is not re-checked on refresh and is only re-applied on the next update.

#### resource/coralogix_archive_logs
- CHORE: The resource is generated from the API contract. Create and Update set the archive target with the same call, as before.
- CHORE: `id` is always `archive-logs-settings`. Before, an import with another ID kept that ID.
- CHORE: `terraform destroy` warns that the API keeps the archive target. Before, it only wrote a log line.
- CHORE: A refresh that finds no archive target warns when it removes the resource from the state. Before, it removed it silently.
- FIX: A refresh that gets a 404 for a missing API route (`Not Found: Not Found` from the gateway) fails and keeps the resource in state. Before, it removed the resource from state with a warning, so the next apply set the target again.
- FIX: An update that gets a 404 fails with `Resource no longer exists`, and the next refresh removes the resource from state. Before, it removed the resource from state during the update, and Terraform failed with `Missing Resource State After Update`.
- CHORE: API errors read `Unable to create archive_logs` or `Unable to update archive_logs` instead of `Error replacing coralogix_archive_logs`.
- DOCS: `active` and `archiving_format_id` have descriptions.

#### data-source/coralogix_archive_logs
- CHORE: The data source is generated with the resource, so it uses the schema of the resource, and `active`, `archiving_format_id`, and `id` have descriptions.
- CHORE: `id` is `archive-logs-settings`, as in the resource. Before, it was empty.
- FIX: A read fails with an error when the company has no S3 archive target, or when the API returns a 404. Before, a 404 only warned, and a company without an S3 target got an empty result without a warning.
- CHORE: API errors read `Unable to read coralogix_archive_logs` instead of `Error reading coralogix_archive_logs`.

#### resource/coralogix_dashboard
- FIX: An empty `access_policy` returned by the API is read as null, the same as an omitted one. Before, the empty string went into state and import could not match it.

#### provider
- CHORE: Bump `golang.org/x/net` to v0.62.0 to clear CVE-2026-97045 and CVE-2026-78661. No change to provider behavior.
- CHORE: Bump `github.com/yuin/goldmark` to v1.7.17 to clear CVE-2026-5160. It is used only by the docs generator, not the provider binary. No change to provider behavior.
- CHORE: Bump `coralogix-management-sdk` to the version with the AI evaluations contract. `coralogix_dashboards_folder` and `coralogix_dashboard` adapt to its types: the folder name is a required string, and the dashboard of a replace request is optional. A `coralogix_dashboards_folder` without `name` now sends an empty name: the API still rejects it, now with "folder name cannot be empty".

#### tools/iac-codegen
- CHORE: Bump the generator to `v0.1.0-beta.50`.
- FEAT: An existing singleton data source can set `dataSource.queryID: true` to retain an optional `id` input and pass it to an optional string Get query parameter named `id`. Without the input, the API request leaves the query parameter unset.
- CHORE: Bump the generator to `v0.1.0-beta.49`.
- FEAT: `dataSource.description`, and `description` on a `dataSource.types.<Component>.fields.<field>` line without `show`, replace the description that the generated data source copies from the resource.
- FIX: A shown data source attribute (`show: true`) that has the Terraform name of an attribute of the item, or of another shown attribute, is an error. Before, it overwrote that attribute.
- FEAT: `dataSource.types.<Component>.fields.<field>.show: true`, with a `description`, adds a computed bool or string attribute to the items of a top-level list or set of objects of the generated data source: a field that the resource skips and the API returns.
- FEAT: `dataSourceSkip` in `acceptance.yaml` leaves attribute paths out of the data source comparison of the generated acceptance test, for a data source that shows more than the resource.
- FIX: A required attribute with no prior value, which only an import has, takes the value of the API, as a computed one does. A required list or set reads back as the empty one after an import, so `rules = []` needs no hook.
- FEAT: `api.operations` with `delete: none`, and `create` and `update` naming one POST, generates a singleton that a GET reads and a POST on the same path sets. Create and Update send the whole resource with the POST, and Delete makes no call and warns that the API keeps the resource.
- FEAT: An `inline: true` field line shows the fields of an object of the resource as top-level attributes. A response arm that is inlined, with the other arms skipped, means that the resource exists: Read removes a resource whose response has another arm. It needs an Update that sends the whole resource: a PUT, or the POST of `delete: none`.
- CHANGE: `singletonID` is an object with one key: `singletonID: {fixed: <id>}` gives the released fixed id, which the generated package exports as `SingletonID`, and `singletonID: true` is now `singletonID: {fromAPI: true}`.
- FIX: A `default` field line without `computed: true` is an error. Before, the generated schema had a default on an attribute that is not computed, which Terraform rejects. A default on a field that the contract requires also needs `optional: true` on the line.
- CHORE: The generated acceptance test is named after the Terraform resource type: `TestAccCoralogixResourceSloV2Generated`, `TestAccCoralogixResourceEvents2metricGenerated`, and `TestAccCoralogixResourceAlertsSchedulerGenerated` (and their `Upgrade` tests) replace the names taken from the API component.
- CHORE: Bump `golang.org/x/text` to v0.43.0 to clear CVE-2026-56851 and CVE-2026-56852, with `golang.org/x/tools` v0.51.0 and `golang.org/x/sync` v0.24.0 as its module requires. No change to generated code.
- FEAT: Generate `data_source.go` next to the resource. The data source reads one resource by id. Its schema is the resource schema, copied at run time with `utils.FrameworkDatasourceSchemaFromFrameworkResourceSchema`, so a new API field reaches the data source with no change. It runs the `BeforeFlatten` hook of the resource, and an id that the API does not find is an error.
- FEAT: A new resource always gets a data source, `DataSources()` in `registry.go`, and the docs example `examples/data-sources/coralogix_<type>/data-source.tf`. An existing resource gets a data source only with a `dataSource:` section in `behavior-overrides.yaml` (`dataSource: {}` when it has no line).
- FEAT: `dataSource.types.<Resource>.fields.<field>: {readEmptyAs: value}` shows the API value of a top-level string, also `""`, where the resource line reads `""` as null. A line on a nested component, a line without a resource `readEmptyAs: "null"` line, and `lookup: [id]`, which is the default, are errors.
- FEAT: The generated acceptance test reads the data source by the id of the resource in `full-lifecycle` and compares it with the resource.
- FEAT: The data source of a new resource also looks up the resource by `name` when the API has a usable List: its items have the id and a string `name`, and it is not paged. `id` and `name` are then optional, and the configuration sets exactly one of them. The List turns the name into an id, and Get reads the result. A name that no item has, or that more than one item has, is an error. Without a usable List, the data source looks up the id only.
- FEAT: `dataSource.lookup: [id, name]` turns on the lookup by name for an existing resource. The line is an error when the resource has no usable List, and the error says why. `api.operations.list` names a List that is not on the Create path.
- FEAT: `dataSource.duplicateNames: first` takes the first item with the name, in the order of the API, for a released data source that did so. Without `name` in `lookup`, the line is an error.
- FEAT: With name lookup, the generated acceptance test also reads the data source by the name of the resource and compares it with the resource.
- CHORE: Bump the `iac` module to the commit that adds the List operation to the model.
- CHORE: Bump the generator to `v0.1.0-beta.44`.
- CHORE: The header of a generated Go file has no generator version. `internal/provider/generated/versions.yaml` holds the version of each generated package, so a new version changes only that file and the files whose output changes. The generator still takes a file with the old header, which has the version, as its own.
- CHORE: Bump the generator to `v0.1.0-beta.42`.
- FEAT: `api.createResponseOnlyIDProperty` names the property of a Create response that holds only the id. The generated Create then reads the resource with Get, and keeps the id in the state when that read fails, so Terraform marks the resource as tainted. The SDK `iac` module reads the response shape.
- FEAT: The generated Update reads the resource with Get when the API answers it with an object that has no fields (existing mode), inside the `update` call, and puts the id of the state into the resource when Get leaves it out.
- CHORE: Bump the `iac` module to the commit that reads a Create response with only an id.

#### data-source/coralogix_configuration_group
- CHORE: The data source uses the generated data source of the resource.

#### data-source/coralogix_alerts_scheduler
- CHORE: The data source uses the generated data source of the resource.

#### data-source/coralogix_slo_v2
- CHORE: The data source uses the generated data source of the resource.
- FIX: An id that the API does not find is an error. Before, the data source returned a warning and no result.

#### data-source/coralogix_events2metric
- CHORE: The data source uses the generated data source of the resource. `description` still shows the stored value, also `""`.
- FIX: An id that the API does not find is an error. Before, the data source returned a warning and null attributes.

#### resource/coralogix_ai_evaluation
- CHORE: The resource is generated from the API contract. Create, Read, Update, and Delete use the generated client. Update still sends `config`, `is_enabled`, and `threshold` without an update mask, and `application`, `subsystem`, and `target` still replace the evaluation. An evaluation whose target is `CONVERSATION` still reads as `conversation`, and one with an unsupported config still fails the read with the released error.
- CHANGE: A config with no variant, or with two, reports the error on each variant instead of once. Error messages of failed API calls changed wording.
- CHORE: Add an upgrade test that creates evaluations with provider 3.21.0 and plans them with this build.

#### data-source/coralogix_connector
- CHORE: The data source uses the generated data source of the resource. It still finds a connector by `id` or by `name`, and takes the first connector with the name. The error for an id that the API does not find has new wording.

#### data-source/coralogix_global_router
- CHORE: The data source uses the generated data source of the resource. It still finds a global router by `id` or by `name`, and takes the first router with the name. The error for an id that the API does not find has new wording.

#### data-source/coralogix_preset
- CHORE: The data source uses the generated data source of the resource. It still finds a preset by `id` or by `name`, and takes the first preset with the name. The error for an id that the API does not find has new wording.

#### data-source/coralogix_view_folder
- CHORE: The data source uses the generated data source of the resource. It still finds a view folder by `id` or by `name`, and takes the first folder with the name. A read by id now gets the folder by its id instead of listing every folder. The errors for an id or a name that the API does not find have new wording.

#### resource/coralogix_dashboards_folder
- CHORE: The resource and the data source are generated from the API contract. Schema version stays 1, and existing state upgrades with no plan change.
- CHORE: `name` is required, and between 1 and 100 characters, as the API enforces: it rejects a folder without a name, with an empty name, or with a longer name. `parent_id` must be 36 characters, a UUID: the API rejects anything else.
- CHORE: Create no longer sends an id that the provider made up: the server assigns it, and Create reads the folder with that id. If that read fails, the folder stays in the state, and Terraform marks it as tainted.
- FIX: An update of a folder that no longer exists fails with "Resource no longer exists", which says that a refresh (`terraform apply` without `-refresh=false`) removes it from state.

#### data-source/coralogix_dashboards_folder
- CHORE: The data source is generated from the same contract as the resource. A lookup by `id` now reads the folder with a Get instead of scanning the list, and a folder that is not found ends with an error. A lookup by `name` still uses the list, and the first folder with that name wins, as before.
- FIX: A folder that is not found by `id` or `name` ends with an error and returns. Before, a folder without a name could stop the provider with a nil pointer, and the data source went on to write an empty state.

#### resource/coralogix_quota_allocation_rule_set
- CHORE: The resource is generated from the API contract. The schema, the import ids (`quota-allocation-rule-set` or the id of the rule set), the `unspecified` alias of `allocation_type`, and the handling of Coralogix-managed (`cx_managed`) rules are unchanged.
- CHORE: The data source is generated too. It still shows the rules that Coralogix manages next to the rules of the customer, with `rules[*].cx_managed` (a `show` line), it reads an unspecified allocation type as `percentage`, and it shows an empty rule set as `rules = []`, with the descriptions of the released data source. A read that the API answers with 404 is an error, where it removed the data source from the state before.
- FIX: Planning `allocation_type = "unspecified"` no longer plans `id` as known after apply on every run, and no longer sends an update when the stored rules already match.
- FIX: An update of a resource that no longer exists fails with "Resource no longer exists", which says that a refresh (`terraform apply` without `-refresh=false`) removes it from state. Before, it warned that Terraform removed it from state, and the apply then failed with "Missing Resource State After Update".
- CHORE: A destroy whose API call fails reports the error. The released resource ignored it when no rules of the customer remained, but the backend deletes in one transaction, so a failed call clears nothing.
- CHORE: A create over rules that the customer already has replaces them, as before. The released resource had an "import it first" error for a 409, but the API answers a create as a replace and never answers 409, so the error never showed.
- CHORE: The duplicate `entity_type` and `allocation` precision errors come from the generated checks, with a new text. The checks and their cases are the same.
- CHORE: `rules[*].allocation` is a float32 attribute. Configurations and state are the same numbers.

# Release 3.22.1

#### tools/iac-codegen
- CHORE: Bump the generator to `v0.1.0-beta.39`.
- CHORE: Bump the generator to `v0.1.0-beta.34`.
- FEAT: `requiresReplace: true` on a top-level field replaces the resource when the field changes, although Update accepts it. A PATCH Update does not send the field; a PUT Update still sends it, so an update of another field does not clear it. Combined with `computed: true`, or on a field that a PATCH Update body requires, it is an error.
- FEAT: `types.<Type>.unsupportedArms` with `unsupportedSummary` and `unsupportedDetail` keeps oneOf arms that a released resource never configured out of the schema and the requests, and flatten reports a response that selects one. Naming no arm, or removing every arm of a group that requires one, is an error.
- FEAT: `updateMask: omit` with `api.updateMaskInBody` sends no update mask, for a released resource that never sent one. An optional Update field that the body cannot clear is an error.
- FEAT: `enums.<Enum>.readRejected: lower` reads a rejected value in lower case instead of the API spelling.
- CHORE: The `evalthing` golden fixture covers the four keys.
- FEAT: `singletonID: true` for a singleton whose API resource has a server-set `id`: the id attribute holds that id, and a `Get` without an id falls back to the type name. A writable or numeric id, a default on it, or one that is not named `id` is an error.
- FEAT: `uniqueBy: <property>` on a top-level list or set of objects reports an item that repeats a string property, at validation and again before the write. A property whose enum has aliases is an error, because an alias and its target would count as two keys.
- FEAT: With `validators.inferred: true`, a float attribute, or a list, set, or map of floats, that the API would return as another float32 is reported before the write.
- FEAT: `enums.<Enum>.aliases` plans an accepted value as another value, for an alias that the API stores as its target, in the items of a set only (Terraform rejects a changed configured value elsewhere). A plan that equals the state after that plans no change.
- FEAT: `Hooks.ValidateConfig` adds checks that no key expresses.
- FIX: `validators.inferred` on an enum that has an `enums` line takes the Terraform values of that line, also for a list or set of the enum.

#### resource/coralogix_alert
- FIX: Changing `type_definition` in place to `metric_threshold` or `logs_threshold` with `no_data_policy` or `logs_filter` left out no longer fails with "inconsistent result after apply". Both attributes stay unknown in the plan when the previous type had no such block; alerts that already hold those objects in state keep planning no change.
- DOCS: Describe `phantom_mode`: the alert sends no notifications and opens no incident of its own, and the API rejects a phantom alert whose `notification_group` sets a notification target.

#### resource/coralogix_tco_policies_logs, resource/coralogix_tco_policies_traces, resource/coralogix_tco_policies_rum
- CHORE: Remove the unreachable 404 branch from Update. The overwrite API recreates deleted policies and never returns 404 for them.

#### resource/coralogix_quota_allocation_rule_set, data-source/coralogix_quota_allocation_rule_set
- DOCS: Stop listing entity types. The list included `olly`, which the API rejects. The descriptions now give examples and link to the Quota Rules documentation for the supported list.

# Release 3.22.0

#### resource/coralogix_connector, resource/coralogix_global_router, resource/coralogix_preset
- DOCS: Remove the "This resource is in Beta stage" note from the resource and data source descriptions. Notification Center connectors, global routers, and presets are generally available.

#### resource/coralogix_ai_evaluation
- CHORE: Add protocol baseline golden files against an in-memory evaluation API, checked against answers recorded from a real tenant.

#### resource/coralogix_alerts_scheduler
- CHORE: The resource is generated from the API contract. Schema version stays 0, every attribute keeps its type, and plans and state keep their values: `start_time` and `time_zone` keep their configured form (with or without `Z`, `UTC` or `UTC+0`), and `UTC` is sent as `UTC+0`.
- FIX: `schedule.recurring.dynamic.frequency.daily = {}` no longer fails with "inconsistent result after apply". The state keeps `daily = {}`, and the plan after a refresh is empty.
- FIX: `filter.alerts_unique_ids = []` no longer fails with "inconsistent result after apply". The state keeps `[]`; a filter without a selector still sends an empty `alertUniqueIds` and reads back as null.
- FIX: Update of a rule deleted outside Terraform (with `-refresh=false`) returns an error that says to apply with a refresh, which removes the rule from state. Before, it returned the raw API 404.
- FIX: `id` stays known in the plan of an update. Before, every update planned it as unknown, so resources that reference it planned a change too. The API keeps the id on update.
- FEAT: Validation requires `weekly.days` and `monthly.days`, and exactly one of `daily`, `weekly`, or `monthly` in `frequency`. Before, the API rejected such a rule at apply.
- CHORE: Update reads the rule from the replace response instead of a second read; the two differ only in a field that the resource does not manage. Attributes without a description show the API description.
- CHORE: Add the generated acceptance test, with an upgrade test that creates a rule with provider 3.21.0 and plans it with this build.

#### data-source/coralogix_alerts_scheduler
- CHORE: Uses the schema and the conversion of the generated resource.

#### resource/coralogix_alerts_scheduler
- CHORE: Add a protocol baseline of the resource (schema and lifecycle scenarios against an in-memory API), checked against a recording of the real API. Test-only; no behavior change.

#### provider
- CHORE: Build with Go 1.26.10.
- CHORE: Bump `coralogix-management-sdk` to the version with the alert suppression rule contract. The SDK holds required fields as values; `coralogix_alerts_scheduler`, `coralogix_events2metric`, and `coralogix_slo_v2` adapt, with no change to plans.
- CHORE: Bump `google.golang.org/grpc` to v1.83.2 to clear open security advisories (GHSA-vp52-pcj8-j9qc, GHSA-qc2q-p7wx-3px3, GHSA-2v4p-qf9q-27wj). Indirect `golang.org/x/*` and `google.golang.org/genproto` modules move up with it. No change to provider behavior.
- CHORE: Bump `golang.org/x/net` to v0.61.0 and `golang.org/x/crypto` to v0.58.0 to clear govulncheck findings. The provider does not call the affected code. No change to provider behavior.

#### resource/coralogix_dashboards_folder
- CHORE: Add protocol baseline golden files against an in-memory dashboard folders API, checked against answers recorded from a real tenant.

#### resource/coralogix_view
- FEAT: Add `coralogix_view` for a saved Explore view. `name` and `time_selection` are required, and `time_selection` needs exactly one of `quick_selection` or `custom_selection`. `search_query`, `filters`, `folder_id`, `view_type`, and `is_compact_mode` can be set, changed, and removed. An omitted `view_type`, `is_compact_mode`, or `search_query.syntax_type` reads back as the server default (`VIEW_TYPE_LOGS`, `false`, `SYNTAX_TYPE_LUCENE`), and removing one restores that default. A configured `is_compact_mode` is applied with a replace right after create, because create does not take it. `time_selection.quick_selection.caption` is computed. The API stores `time_selection.quick_selection.seconds` as the nearest preset, so set one of the listed presets.
- CHORE: Bump `coralogix-management-sdk` to the version with the views API contract.
- FEAT: Validation rejects a `time_selection.quick_selection.seconds` that is not a preset, and a `filters.filters[*].selected_values` entry set to `false`: the API stores the nearest preset and drops false values, so the read would disagree with the plan.
- FIX: An update of a resource that no longer exists fails with "Resource no longer exists", which says that a refresh (`terraform apply` without `-refresh=false`) removes it from state. Before, it warned that Terraform removed it from state, and the apply then failed with "Missing Resource State After Update".

#### resource/coralogix_view_folder
- CHORE: The resource is generated from the API contract. Schema version stays 1. `id` stays computed and keeps its value when the folder is renamed. `name` stays required and must be between 1 and 100 characters.
- FIX: An update of a resource that no longer exists fails with "Resource no longer exists", which says that a refresh (`terraform apply` without `-refresh=false`) removes it from state. Before, it warned that Terraform removed it from state, and the apply then failed with "Missing Resource State After Update".

#### resource/coralogix_slo_v2
- CHORE: The resource is generated from the API contract. Create, Read, Update, and Delete use the generated client. The schema, the plan, and the state are unchanged; only the wording of some messages and descriptions differs.
- FEAT: `window.slo_time_frame` accepts `1_day` and `30_days`. Before, they were rejected, and an SLO with such a window read back as `""`.
- FIX: Removing `description` clears it. Before, the API kept the stored description, because a replace without it leaves the stored value; the provider now sends `""`.
- CHORE: Add the generated acceptance test, and upgrade tests that create request-based, window-based, and APM SLOs with provider 3.21.0 and plan with this build. Add acceptance tests for the `1_day` and `30_days` time frames.
- CHORE: Bump `coralogix-management-sdk` to the SLO contract that marks server-set fields read-only and requires the APM latency `time_window`.
- FIX: An update of a resource that no longer exists fails with "Resource no longer exists", which says that a refresh (`terraform apply` without `-refresh=false`) removes it from state. Before, it warned that Terraform removed it from state, and the apply then failed with "Missing Resource State After Update".
- FIX: An imported SLO with a threshold, a percentile, or a target that a float32 cannot hold exactly, such as `0.2`, plans no change. Before, the import stored `0.20000000298023224`, and the next plan sent an update.

#### data-source/coralogix_slo_v2
- CHORE: Uses the schema and the conversion of the generated resource.

#### resource/coralogix_configuration_group
- FIX: An update of a resource that no longer exists fails with "Resource no longer exists", which says that a refresh (`terraform apply` without `-refresh=false`) removes it from state. Before, it warned that Terraform removed it from state, and the apply then failed with "Missing Resource State After Update".

#### resource/coralogix_connector
- FIX: An update of a resource that no longer exists fails with "Resource no longer exists", which says that a refresh (`terraform apply` without `-refresh=false`) removes it from state. Before, it warned that Terraform removed it from state, and the apply then failed with "Missing Resource State After Update".

#### resource/coralogix_global_router
- FIX: An update of a resource that no longer exists fails with "Resource no longer exists", which says that a refresh (`terraform apply` without `-refresh=false`) removes it from state. Before, it warned that Terraform removed it from state, and the apply then failed with "Missing Resource State After Update".
- FIX: Upgrading the state of a router that no longer exists fails with "Resource no longer exists", which says to remove it with `terraform state rm`. Before, it warned that Terraform removed it from state, and the plan then failed with "Missing Upgraded Resource State".

#### resource/coralogix_preset
- FIX: An update of a resource that no longer exists fails with "Resource no longer exists", which says that a refresh (`terraform apply` without `-refresh=false`) removes it from state. Before, it warned that Terraform removed it from state, and the apply then failed with "Missing Resource State After Update".

#### tools/iac-codegen
- CHORE: Bump the generator to `v0.1.0-beta.33`.
- CHORE: Bump the generator to `v0.1.0-beta.32`.
- FEAT: An optional request scalar needs `x-coralogix-presence` only when it declares a default that is not its zero value and the zero value is valid, for example `false` next to a default of `true`. An enum never needs it. Without presence or a default, a scalar whose zero value is valid is handled as if it declared that zero value as its server default: it is `Optional + Computed`, and removing it resets it to zero. A scalar whose zero value is not valid, such as an integer with `minimum: 1`, reads zero as null.
- CHORE: Bump the generator to `v0.1.0-beta.31`.
- FEAT: `readEmptyAs: "null"` on a `keyedBy` map reads an empty API list as null.
- CHORE: A test renders the alerts scheduler from the pinned contract with a new top-level and nested field, and checks that the new attributes reach the schema, the model, expand, and flatten while every other generated line stays. The IaC generator CI job downloads the pinned SDK for it.
- FIX: A skipped empty arm of a top-level oneOf also leaves the resource validator. Before, the validator named an attribute that the schema did not have.
- FIX: `requestValueBy` is refused on a resource that Update patches with an update mask: the mask cannot hold a derived value, so a switch of the object that sets it could be ignored.
- FIX: `keyedBy` with `object: true` needs an arm for every accepted value when the items' oneOf requires an arm. Before, a value without one produced items without their required arm.
- FIX: An `atLeast` bound of an integer attribute must be a whole number in the attribute's range, as for `between`. Before, a bound past the range or past 2^53 rendered a different number.
- FIX: `readEmptyAs: "null"` also applies to a list or set that an `enums` line maps. Before, an empty list read as an empty set where there was no prior value, as in an import, a data source, or a refresh upgrade.
- FIX: `optional: true` on a map that the contract requires sends an empty map when Terraform leaves it out, as it does for a list. Before, the map was sent as null.
- CHORE: Bump the generator to `v0.1.0-beta.29`.
- CHORE: Bump the generator to `v0.1.0-beta.28`.
- FEAT: A new resource gets its docs example, `import.sh`, acceptance test, and registration in `internal/provider/generated/registry.go`. `acceptance.yaml` is optional for it. `make codegen RESOURCE=X OUT=x` runs the generator and the docs. `--out` must be a directory in `internal/provider/generated`.
- FEAT: The generated acceptance test supports immutable fields below the top level.
- FIX: `make generate` works in a directory that is not named `terraform-provider-coralogix`.
- CHORE: Bump the generator to `v0.1.0-beta.27`.
- FEAT: `groups` in `behavior-overrides.yaml` makes required Terraform objects that hold top-level fields of the resource, for a released resource that nests fields the API holds at the top level. The arms of a top-level oneOf in a group check each other like the arms of a nested oneOf; `requireOne: true` makes them ExactlyOneOf, and needs a group that holds the arms of one oneOf and no other field. Flatten fails with "Invalid response from server" unless the response has exactly one of them.
- FEAT: Generation fails when a `groups` name is also the name of a top-level attribute.
- FEAT: `typeName` names the released resource type when it is not the OpenAPI component (`slo_v2` for `Slo`).
- FEAT: `enums.<Enum>.trimPrefix` removes a prefix from each value before the Terraform value is made (`SLO_TIME_FRAME_7_DAYS` is `7_days`).
- FEAT: Field lines take `useNonNullStateForUnknown`, and the validators `between`, `exactlyOneOf`, and `atLeastOneOf`. A `between` bound of an integer attribute must be a whole number that the validator states exactly.
- FEAT: `readEmptyAs: "null"` works on a list or set of strings.
- FEAT: `sendNullAsEmpty: true` sends `""` for a null string, for an API that keeps a stored value that the request omits. It needs `readEmptyAs: "null"`.
- FEAT: `Hooks.BeforeFlatten` changes the API value before flatten, for a value that only an older record has.
- FIX: A component that a request shares with the response keeps its read-only fields in flatten. Before, the read-only field was missing from the shared conversion object, and the apply failed with a value conversion error.
- FEAT: `createAs` on a field line folds top-level Create fields into an object field that Update and Get hold, for example `quota: {createAs: {limit: limitValue}}`. Create sends each property of the object as its flat field.
- FEAT: `optional: true` on a field line makes a field optional that a request of the contract requires.
- FEAT: `collection: set` on a field line makes a list a set, for a released resource whose attribute is a set while the contract has a list.
- FEAT: An `enums` line applies to a list or set of the enum too: each element is mapped, the zero value included, and `enum: true` validates each element. `names` gives an accepted value its released Terraform spelling, for example `SEVERITY_DEBUG: Debug`.
- FEAT: `keyedBy: {key, value}` on a field line shows a list of objects as a map keyed by a string property, for example the events2metric `metric_fields` keyed by `target_base_metric_name`. With `value`, the map holds that one string property, as `metric_labels` does. The API order of the items does not show as a change.
- FEAT: `keyedBy` with `object: true` shows a list of objects keyed by an enum as an object with an attribute per enum value, such as the events2metric `aggregations` (`min`, `max`, `samples`, ...). `arms` keeps in each attribute only the oneOf arm of its value, and `keyAs` sends the attribute name as a property of the item.
- FEAT: An object of a keyedBy object, and a nested attribute of a `computed: true` line, are optional and computed.
- FEAT: `requestValueBy` on a field line sends an API value that the resource derives from the object field that is set, for example the events2metric `type` from `logs_query` or `spans_query`. The field is not a Terraform attribute.
- FEAT: An `atLeast` validator on a field line keeps a released `AtLeast` of a number.
- FEAT: A `regexMatches: {pattern, message}` validator on a field line keeps a released `stringvalidator.RegexMatches` with its message.
- FEAT: `name` on a field line sets the Terraform attribute name of the field, for a released resource whose attribute name differs from the JSON name, for example `applicationnameFilters: {name: applications}`.
- FEAT: A `readOnly: true` line works on a field of a nested component. A `computed: true` line on a field that Get requires allows Create to leave it optional while Update requires it.
- FEAT: `skip` can name an empty object arm of a `oneOf` group that allows no arm, such as an `Empty` marker.
- FIX: The SDK constant of an enum value has "_" between a digit and the letter after it, as openapi-generator writes it (`E2M_TYPE_LOGS2METRICS` is `E2MTYPE_E2_M_TYPE_LOGS2_METRICS`). Before, the SDK check reported the constant missing.
- FIX: An object that a `computed: true` line makes optional and computed is a `types.Object` in the model, as a response-only object is. Before, it was a pointer to a struct, and Create failed with "Received unknown value" when the configuration left the object to the server. Create and Update send it when it is known, and `createAs` and `requestValueBy` read it.
- FEAT: `requireOne` on an arm of a top-level oneOf makes the resource validator ExactlyOneOf. On a field that holds no oneOf, the line is an error; before, it changed nothing.
- FEAT: The attributes of a `keyedBy` object take the `useStateForUnknown` or `useNonNullStateForUnknown` of its line.
- FEAT: The generated acceptance test supports a oneOf group among the top-level fields: it sets the first arm that the file does not skip.
- FIX: A list that the contract requires and an `optional` line relaxes is sent as `[]`, not `null`, when the configuration leaves it out.
- FIX: A `keyedBy` object inside a list or map item generates. Before, the converter looked for an SDK type of the object, which it does not have.
- FIX: The relaxation for a field that Create leaves optional and Update requires needs `computed: true` and a plan modifier that keeps the state value (`useStateForUnknown` or `useNonNullStateForUnknown`). Before, a change of another attribute planned the field unknown, and Update left out a field that it requires.
- FIX: `createAs` makes the object required when Create requires a flat field that it holds, and it refuses two lines that send one flat field. A `createAs` line outside the resource component is refused.
- FIX: `optional` needs a list or a map, and its staleness is checked against the Create and Update requests of the resource. `keyedBy` needs a required `value`, and its object form needs an `enums` line for the key that accepts each value of `arms`. Two `name` lines cannot choose one name.
- FIX: A skip line can name a required property that the request marks read-only, and the empty marker arm of a type that only has the arms of one group.
- FIX: Flatten reads a `format: float` number, alone or in a list, set, or map, as the shortest decimal of the float32, so `0.1` stays `0.1` also on a read without a prior value, such as an import. Before, an import stored `0.10000000149011612`, and the next plan showed an update. The attribute stays a Float32: its semantic equality already kept the configured value after an apply.
- FIX: The contract checks read the resource of a response property written as `allOf: [$ref]`. Before, they read the `allOf` schema, found no Get field, and refused every field of the resource.
- FIX: A skipped top-level field has no lifecycle, so a value that Replace echoes in its body but Create does not have, such as an internal flag, can be skipped. A request that requires a skipped field is an error (`SKIP_REQUIRED_FIELD`).
- FEAT: In existing-resource mode, a response can hold other values next to the resource, such as the ids of objects that the call also changed. The generated code reads only the resource.
- FEAT: `api.serverSetID: true` accepts a server-set id that the Get response does not require, because the request shares the schema. The generated flatten fails when the id is missing. The id must be read-only, or absent, in the Create and Update bodies, also when a body is `allOf: [$ref]`.
- FIX: An Update with the id in its body sends a server-set id, in the resource that the body wraps or in the body itself. Before, no Update field sent it, so the update request had no id.
- FEAT: In existing-resource mode, Create and Update can take one request body type, and a response can hold the resource in a required (value) field.
- FEAT: In existing-resource mode, a read-only field inside a component that the request shares with the response is computed, and the request does not send it. Before, it was an attribute that the user could set, or generation failed.
- FIX: A request body, or a `requestWrapper` property, written as `allOf: [$ref]` reads as the referenced schema in validation and in the model. Before, `clientSetID` and `updateIDInBody` reported the id missing, and the model sent none of the fields.
- FIX: A field line on a component that the user sets in one place gives a read-only copy of that component only its text. Before, `required: true` and `computed: false` failed generation with "required: true needs a field that the user sets", and a `default` or `useStateForUnknown` planned a value the server does not set.
- FEAT: An existing resource whose Update sends the id only in the body (`updateIDInBody`) can have a Create body without the id. The id is computed, and Update sends the value from state.
- FIX: An inline request body gets the `1` suffix only when a component of the same name is in the same per-tag SDK package, as openapi-generator names it, including components that only a parameter of the tag uses.
- FIX: Generated Read, Update, and Delete treat only a resource-not-found 404 (`cxsdk.IsNotFound`) as a missing resource. A 404 of a route that does not exist, for example in a region without the service, is now an error and no longer removes the resource from state. This applies to every generated resource: `coralogix_configuration_group`, `coralogix_connector`, `coralogix_global_router`, `coralogix_preset`, `coralogix_view`, and `coralogix_view_folder`.
- FEAT: A server default can sit next to an enum `$ref`, and Get can state it with the same default instead of `required`. An omitted value then reads as null.
- FEAT: A field that only Update and Get have, with a declared Update default, is managed. The generated Create follows with an Update when the configuration sets another value. An omitted field that Create stored differently is reset to the default, and an unknown configured value stops Create before the API call.
- FEAT: A new resource supports a scalar server default on an optional nested field. The attribute is Optional and Computed, a request does not send its unknown value, and an object whose attributes are empty, `""`, or their default reads as the omitted object.
- FEAT: `validators.inferred: true` keeps the contract limits as validators in existing mode, and a `required: true` line states the presence of a required number in a nested component.
- FEAT: A nested server default also applies to an existing-mode field without a line.
- FEAT: `validators.rejectUnknown: true` gives an existing-mode resource without a released version the unknown-value check of a new resource. `coralogix_view` sets it.
- FIX: A `$ref` with a sibling other than `default`, a descriptive keyword, `x-coralogix-presence`, or a foreign `x-` extension is an error. Before, the type came from the target and the sibling, such as `pattern`, `prefixItems`, or `x-coralogix-collection`, was lost. A default next to a `$ref` is checked against the type and limits of the target.
- FIX: Only an object that holds an attribute with a server default reads `""` or that default as empty. Before, every object did once the resource had a nested default.
- FIX: A server default that Get does not require keeps a configured default when a read omits the value, at the top level and in a nested object. Before, the read stored null and the apply was inconsistent.
- FIX: The Update that follows Create for an Update-only field sends the state id in the body when only the server sets the id, as the normal Update does.
- FIX: A configured value that is still unknown stops Create and Update, also for a nested field with a server default. Before, the request dropped it as if it were omitted.
- FIX: A nested server default inside a set is an error. Flatten cannot match a set element that a read returns without the default to the configured element, so it could not keep the configured default.
- FIX: The unknown-value check and the change check drop server-set values inside a set of objects, as they do in a list or map. Before, an unknown server-set child of a set element blocked Create and Update.
- FIX: A generated Update that gets a resource-not-found 404 returns an error that says the resource no longer exists and that a refresh removes it from state. A state upgrade that reads the resource returns an error that names `terraform state rm`, because a refresh runs the upgrade first. Neither calls `RemoveResource` any more, which the Framework does not allow there. Read still warns and removes the resource, and Delete still treats the 404 as deleted.
- FEAT: `api.idProperty` names the property that holds the id when it is not named like the path parameter, for example `uniqueIdentifier` for `{alert_scheduler_rule_id}`.
- FIX: The SDK check expects a snake_case path parameter in lower camel case, as the Go SDK writes it. Before, it rejected the SDK of any resource with such a parameter.
- FEAT: A field line `valueNames` keeps released names for the numbers of an integer list or set, for example `Sunday` for day `1`.
- FEAT: A field line `asBool` keeps a released bool for an object without fields, for example `always_active = true` for the oneOf arm `alwaysActive: {}`.
- FIX: With `api.idProperty`, an id property that Create does not send is classified as the server-set id, as a path-parameter id is. Before, it was an unsupported field lifecycle. An `idProperty` that names the path parameter is reported as unneeded.
- FIX: A `name` line can take the name of a field without an attribute (skipped, or a `requestValue`), and such fields take part in no name collision.
- FEAT: `types.<Type>.groups` makes required Terraform objects that hold fields of a nested component, as `groups` does for top-level fields, for example `frequency` around the daily, weekly, and monthly arms of a recurring schedule.
- FIX: A renamed top-level field with a server default or an Update-only value keeps its released name in the omitted-default and follow-up Update paths, and in the merged request and response conversion.
- FEAT: `readEmptyAs: "null"` also works on a list or set of strings inside wrapper objects (`unwrap`), for example `alertUniqueIds: {value: []}`.
- FIX: `enums.<Enum>.names` and `zero` cannot give a value the spelling of a rejected value that `readRejected` reads back. `defaultArm` needs a full-replace Update, and expand does not send the default arm while another arm is unknown.
- FIX: A nested group whose model struct name is also the model of a component, the resource, or another group is an error. Before, the group used the other model, and the generated code did not compile.
- FIX: `types.<Type>.groups` of a type that is no component, or no object of the resource, is an error. Before, a misspelled type name dropped the group without a word. `requireOne` on a nested group needs the arms of one oneOf, as on a top-level group; before, it was accepted and the next read failed.
- FIX: A `names` entry that gives the spelling the enum has anyway (lower case, `trimPrefix`, or `verbatim`) is an error, so a rename that a contract change makes stale does not stay unnoticed.
- FIX: A `name` line on a `requestValue` field is an error: the field is no Terraform attribute, so the name changes nothing.
- FEAT: A field line `terraformType: Int64` keeps the released Int64 type of an int32 field, or of a list or set of int32. Expand converts to int32 and reports a value outside its range.
- FEAT: A field line `defaultArm` sends an empty arm when the configuration sets no arm of a oneOf that the API requires, for example `alertUniqueIds: {}` for a released filter without a selector. The arm must be a list of strings in wrapper objects with `readEmptyAs: "null"`, and is sent as the empty outer wrapper (`{}`), not as a wrapper of an empty value (`{"value": []}`). An object arm is refused: it would read back as an object of nulls where the plan has null.

#### resource/coralogix_global_router
- CHORE: The acceptance test compares imported `rules[*].targets` without their order, because the API returns them in no fixed order and an import has no prior order to keep.

#### resource/coralogix_events2metric
- CHORE: Add protocol baseline golden files against an in-memory events2metrics API, checked against answers recorded from a real tenant.
- CHORE: The resource is generated from the API contract. Schema version stays 1, and the HCL does not change. `permutations.limit` is an Int32 and `buckets` a list of Float32, the API types; both stay Terraform numbers, so state and configuration are unchanged.
- FIX: Leaving out `permutations` no longer sends a limit of 0. The API now stores its default of 30000, and an events2metric with `metric_labels` and no `permutations` can be created; before, the API refused it.
- FIX: Removing `description` clears it. Before, the API kept the stored description, and the apply failed with an inconsistent result. Create and Replace now send `""` for a description that is not set, which reads back as null.
- FIX: Switching from `logs_query` to `spans_query`, or back, applies. Before, `lucene` of the new query planned null and the API returned `""`, so the apply failed with an inconsistent result.
- FIX: A `permutations` block without `limit` (`permutations = {}`) no longer sends a limit of 0. Create leaves the limit out, so the API stores its default of 30000, and Replace sends the stored limit. Before, Create and Replace sent 0. Removing `limit` keeps the stored value, as before.
- FIX: State of schema version 0 is upgraded by reading the events2metric from the API. Before, the upgrade kept every metric field under the key `""`, with no source field. An events2metric that no longer exists makes the upgrade fail with "Resource no longer exists", which says to remove it with `terraform state rm`.
- FIX: An events2metric without metric fields or labels reads them as null in the data source and in the v0 state upgrade, as the released resource does. The API returns `[]` for none.
- CHORE: Migration tests also start from provider 3.21.0, and the generated acceptance and 3.21.0 upgrade tests are added.

#### data-source/coralogix_events2metric
- CHORE: Uses the schema and the conversion of the generated resource. `description` still shows the stored value, `""` included, as before.

#### resource/coralogix_scope
- FIX: The provider no longer crashes when a scope can't be read. A scope deleted outside Terraform is removed from state and recreated on the next apply; other API errors are reported and the scope stays in state.
- FIX: `Create`, `Update` and `Read` report an error instead of writing an empty id to state when the API returns no scope id.
- FIX: `Update` reports API errors instead of removing the scope from state, which failed the apply with "Missing Resource State After Update". Errors from building the request are no longer dropped.

#### data-source/coralogix_scope
- FIX: No longer crashes on a failed lookup. A missing scope is an error.

# Release 3.21.0

#### resource/coralogix_configuration_group
- BREAKING (Beta): `coralogix_fleet_configuration_group` is renamed `coralogix_configuration_group`. Remove the old resource from state and import the group under the new name.
- BREAKING (Beta): The resource is generated from the API contract. A family is either `raw` (its own `remote_configurations`) or `preset` (generated from a configuration template); `remote_configuration` is renamed `remote_configurations`, `agent_selector` holds an `attributes` map, `priority_order` is an Int32, and `chart_name` values are `chart_name_otel_integration`, `chart_name_otel_ecs_ec2`, and `chart_name_otel_{linux,windows,macos}_standalone`.
- FEAT: Preset families: `chart_name`, `chart_version`, `metadata`, and `observability_features`; `integration_version` is resolved by the API when omitted.
- BREAKING (Beta): `name` is required. The family-level `collector_version` is removed: set `family.raw.collector_version`, and read `family.preset.collector_version`, which the API derives from `chart_version`. When `raw.collector_version` is set, every `agent_selector` must include a matching `service.version`.
- FEAT: Read-only `archived` attribute.
- FEAT: `raw_configuration` and `observability_features` compare as YAML and JSON documents, so a change of format plans no change.

#### data-source/coralogix_configuration_group
- BREAKING (Beta): `coralogix_fleet_configuration_group` is renamed `coralogix_configuration_group` and uses the schema of the generated resource.

#### resource/coralogix_preset
- CHORE: Adapt to the management SDK, where preset `name`, `connector_type`, and `entity_type` are required values.
- FIX: An omitted `description` reads back as absent. Before, it read back as `""`, because the API returns an empty string. A configured empty `description` stays `""`.
- CHORE: The resource is generated from the API contract. Create, Read, Update, and Delete use the generated client. Changing `id` still recreates the resource.

#### resource/coralogix_connector
- CHORE: Generated upgrade test covers a connector that already uses `field_values_wo`.
- CHORE: Bump `coralogix-management-sdk` so Connector required fields and unordered field sets come from the OpenAPI contract.
- CHORE: The resource is generated from the API contract. Create, Read, Update, and Delete use the generated client. Write-only `connector_config.field_values_wo` is a generated extra attribute (`WriteOnly: true`); handwritten code only merges secrets into the request and restores versions after read.
- CHORE: Add protocol baseline golden files against an in-memory connector API.
- FIX: Creating a connector without `description` no longer fails.
- FIX: Deleting a connector that the API has already removed succeeds.

#### resource/coralogix_alert
- DOCS: Describe `notification_group.group_by_keys` (combined vs. separate cases).

#### resource/coralogix_global_router
- FIX: A change of `id` replaces the router. Before, the plan showed an in-place update, and the apply failed with `Missing Resource State After Update`.

#### tools/iac-codegen
- CHORE: Bump the generator to `v0.1.0-beta.24`.
- FIX: A `requestValue` field is not in the Create or Update check lists. Those lists read Terraform attributes. A field that the request schema does not mark read-only stayed in the lists, so every Create and every Update failed.
- CHORE: Bump the generator to `v0.1.0-beta.23`.
- FIX: Presence, default, read-only, and schema checks walk a schema that is only `allOf` of one `$ref`. Required fields are the union of the required lists, so a required field inside the ref is not optional.
- FIX: A field that Create requires needs no `x-coralogix-presence` in Update. Terraform requires it, so Update always sends a value.
- FIX: The fields inside a skipped field need no `x-coralogix-presence`, because the field is never sent.
- CHORE: Bump the generator to `v0.1.0-beta.22`.
- FEAT: `enumExceptZero: true` accepts the enum values and leaves out the zero value. `enum: true` still accepts the zero value. The conversion maps still contain it.
- CHORE: Bump the generator to `v0.1.0-beta.21`.
- FIX: A computed-only attribute, and every attribute inside it, has no validators and no document plan modifier. A field line on a component that is also managed no longer copies those checks onto the computed-only place. A computed `id` still keeps `UseStateForUnknown`.
- FIX: `behavior-overrides.yaml` rejects a Delete operation named in both `api.delete.operation` and `api.operations.delete`. Before, `api.operations` chose the operation id while `api.delete` still turned on POST-action delete checks.
- FEAT: `readEmptyAs: null` on a string reads an omitted value as null. A configured `""` stays `""`.
- FIX: `requestValue` on a nested read-only field is sent on create and update.
- FEAT: `api.operations` stores the four operation ids, so `tfgen generate` needs no operation flags.
- FEAT: `requestValue` sends a fixed API value on create and update. The field is not a Terraform attribute.
- FEAT: `readNullAs: empty` reads a missing list or set of objects as an empty collection.
- FEAT: `requireOne` emits `ExactlyOneOf` for the arms of a oneOf.
- FEAT: `readRejected: true` reads a rejected enum value as the API spelling. Without it, that value fails the read.
- FIX: Remove `promote`. `unwrap` shows a one-property wrapper as the plain attribute. A missing enum stays null, including one marked with presence. A string `default` is what that resource reads a missing value as.
- FIX: A `date-time` field of a component has one type in every place of the component: `timetypes.RFC3339` when a request sends it in some place, otherwise a plain string. Before, a field inside a computed value always became `timetypes.RFC3339`, so a response-only time in a component that is also managed elsewhere failed generation with "has a computed object field in one place and a managed one in another".
- FIX: The error for a component that needs another model struct in each place names the field and its Go type in each place.
- CHORE: Bump the generator to `v0.1.0-beta.20`.
- CHORE: Bump the generator to `v0.1.0-beta.19`.
- CHORE: Bump the generator to `v0.1.0-beta.18`.
- FEAT: `unwrap` in `behavior-overrides.yaml` shows a value that the API holds in a one-property wrapper object as the plain value, for example `{"query": {"value": "error"}}` as `query = "error"`. A top-level list names the wrapper components, and an `unwrap: true` or `unwrap: false` field line decides one place. The value can be a scalar, an enum, a list, an object, or a oneOf, a wrapper inside a wrapper, or the items of a list.
- FEAT: Existing mode accepts `api.updateMaskInBody: true` when PATCH `updateMask` is an optional JSON body property. The generated update builds the same body and the same changed-field mask as a query-parameter mask, then sets that mask on the body. The schema has no mask attribute. A mask that names only top-level fields still cannot change a nested oneOf.
- FIX: `api.updateMaskInBody: true` on a full replace (PUT) is an error. Before, generation ignored the key and produced a replace that does not set a mask.
- CHORE: Bump the generator to `v0.1.0-beta.17`.
- FEAT: A `date-time` field that Create or Update sends, alone or in a list or set, is supported. It is a `timetypes.RFC3339` attribute that must be in UTC (`Z`). A time that only the response has stays a plain string.
- CHORE: Bump the generator to `v0.1.0-beta.16`.
- FEAT: A string `pattern` in Create, Update, and the response becomes a `stringvalidator.RegexMatches` validator, also on list items and map values. Only a pattern that Go cannot compile, such as a lookahead, or a pattern on an enum blocks generation. The acceptance test builds a matching value when its made-up string does not match, and generation stops when no value fits.
- FEAT: A Delete can return `google.protobuf.Empty`, which the OpenAPI fork writes as an inline object with no fields.
- CHORE: Bump the generator to `v0.1.0-beta.15`.
- FEAT: `upgradeCases` in `acceptance.yaml` adds extra upgrade subtests. An extraAttribute is included when `values` or a case supplies its HCL, so a write-only map can use a real field name instead of a made-up `key`.
- CHORE: Bump the generator to `v0.1.0-beta.13`.
- FEAT: Support nested objects whose Create, Update, and response schemas differ. A nested field that only the response has is computed. A nested field that Create has and Update does not is immutable. A type mismatch now names the exact nested field. A nested one-of can require an arm in Create and allow no arm in Update and the response.
- FIX: An immutable nested value that holds computed fields no longer replaces the resource on every change. The replace check now compares only the values that Create sends.
- FEAT: A missing `required` list means that no field is required. The OpenAPI fork cannot write an empty list, so an all-optional message, such as a PATCH body, was ineligible. A `required: []` line in `behavior-overrides.yaml` is now unused and reported.
- FEAT: A string `pattern` that only the resource response has, for example on a server-set `id`, no longer blocks generation.
- FIX: Reject an immutable value that holds an optional and computed field from `behavior-overrides.yaml`. An omitted one would replace the resource on every change.
- FIX: The generated acceptance test treats an immutable value with server-set fields as immutable. Before, it could expect an update where the plan replaces the resource.
- FEAT: A field with a server default no longer needs the default on its Update schema. The generated resource reads only the Create default. An Update default that differs from the Create default is still rejected.
- FEAT: `equality: yaml` or `equality: json` on a string field compares its value as a document, so a reformatted YAML or JSON value does not plan a change.
- FIX: A resource in existing mode keeps the configured form of an empty list, set, or map. An omitted list or map that the API returns empty no longer fails the apply with `was null, but now` an empty value.
- FEAT: `keepPriorOrder` works on a list whose request items use another component than its response items, such as a Create item without the server-set id and hash. The items pair on the fields that the request sends.
- CHORE: Bump the generator to `v0.1.0-beta.12`.
- FEAT: A `default` line in `behavior-overrides.yaml` accepts a number for an `Int64`, `Int32`, `Float64`, or `Float32` attribute, for example `{computed: true, default: 0}`. Before, it accepted only a string or a bool.
- FIX: In existing mode, a top-level field with a server default in the contract uses that default when `behavior-overrides.yaml` has no `default` or `computed: false` line for it. Before, the field became plain `Optional`, and an apply without it failed with `was null, but now` the default.
- CHORE: Bump the generator to `v0.1.0-beta.6`.
- CHORE: Bump the generator to `v0.1.0-beta.7`.
- CHORE: Bump the generator to `v0.1.0-beta.8`.
- CHORE: Bump the generator to `v0.1.0-beta.11`.
- CHORE: Bump the generator to `v0.1.0-beta.10`.
- FIX: The generated acceptance test leaves out `types.<Type>.extraAttributes`. A made-up map key such as `key` is not an API field.
- CHORE: Bump the generator to `v0.1.0-beta.9`.
- FEAT: `types.<Type>.extraAttributes` declares Terraform-only map attributes, including `writeOnly: true`. The archived-thing golden fixture covers the shape.
- FEAT: Existing-resource `NewResource` takes `Hooks{BeforeWrite, AfterRead}` so overlays pass write-only logic at construction instead of package `init`.
- FEAT: Existing-resource `lengthAtLeast` keeps a released non-empty string validator.
- FEAT: Existing-resource mode accepts a custom-method lifecycle: Get and Delete each carry the id, and Update keeps the id in the body.
- FEAT: `verbatim` on an enum keeps the API spelling as the Terraform value.
- FEAT: Generate unordered sets of objects. The Thing golden fixture includes a set of objects.
- FIX: Namespaced OpenAPI components such as `notification_center.ConnectorConfigField` render as valid Go model types.
- FIX: A nested object collection marked `x-coralogix-collection: set` now flattens as a set in the generated attr.Type map, matching the schema.
- FIX: A client-set `id` (`clientSetID: true`) has `RequiresReplace`. Before, a change of `id` planned an in-place update that the API answered with 404.
- FEAT: A `useStateForUnknown` key that the generator already applies, for example on a client-set `id`, is reported as `OVERRIDE_UNUSED`.
- CHORE: Bump the generator to `v0.1.0-beta.14`.

# Release 3.20.0

#### resource/coralogix_alert
- NOTE: The API now rejects an alert when `notification_group.router.notify_on` differs from `incidents_settings.notify_on`. Set both to the same value. If `router` is set without `notify_on`, the provider sends `"Triggered Only"`, so an alert with `incidents_settings.notify_on = "Triggered and Resolved"` fails too. Set `router.notify_on = "Triggered and Resolved"` for such alerts.

#### resource/coralogix_grafana_folder
- FIX: Handle out-of-band folder deletion on read — `terraform plan` now warns and recreates instead of erroring.
- FIX: Mark uid as ForceNew. The Grafana API cannot update a folder's uid, so a uid change now replaces the folder, which also deletes the dashboards inside it.

#### tools/iac-codegen
- FEAT: Add the fail-closed beta generator and local candidate eligibility checks for complete Terraform Plugin Framework resources.
- FEAT: Add existing-resource mode. A `behavior-overrides.yaml` file lists where a released resource differs from the API contract, and the generator keeps that behavior. A line that matches nothing in the contract is an error.
- FEAT: Generate an acceptance test (`acceptance_test.go`) from an `acceptance.yaml` file. It creates, imports, updates, and sets the minimal config of the resource, and can test the upgrade from a released provider.

#### resource/coralogix_global_router
- CHORE: The resource is generated from the API contract. The schema, the docs text, and the behavior are unchanged, except for the changes below.
- FIX: A rule without `entity_type` no longer fails. The provider sends no value, and the API uses `ALERTS`. Before, the provider sent `unspecified`, and the API refused it.
- FIX: A router without `description` no longer fails with "inconsistent result after apply". `description` is now `Optional` and `Computed`. To clear it, set `description = ""`.
- FIX: `fallback` and `fallback_targets` keep the order of the configuration when the API returns the same items in another order. Before, a reorder failed the apply.
- FIX: Removing `rules` from the configuration keeps the existing rules, as removing `entity_labels` does. Before, it removed all rules. To remove all rules, set `rules = []`.
- FEAT: Add the computed attributes `create_time` and `update_time`.
- CHORE: Error messages have new wording.

#### data-source/coralogix_global_router
- FEAT: Add the computed attributes `create_time` and `update_time`.

#### resource/coralogix_alert
- FEAT: Add `case_settings` (preview) so case settings (auto-resolve mode, enrichment query, case destinations) can be managed in Terraform and are kept across updates. Also flows through to `data-source/coralogix_alert`.

# Release 3.19.0

#### resource/coralogix_events2metric
- FIX: Histogram `buckets` no longer show a perpetual diff (and Replace) for decimals like `0.0003`. Flatten now maps each float32 bucket back to its shortest round-tripping decimal, so state converges to the configured value instead of drifting.

#### resource/coralogix_user
- CHORE: Migrate off SCIM to the Users OpenAPI (`/aaa/users/v2`). HCL is unchanged: same attributes, and `id` stays the user UUID, so existing state refreshes without a migration and import by id still works.
- CHORE: `emails` is derived from `user_name` as one primary `work` entry, which is what SCIM returned. `groups` comes from the user's group ids.
- CHORE: Create sends no login mode. Update and destroy send back the login modes and access type the user already has, so they are never wiped.
- CHORE: Destroy deactivates the user, as the SCIM delete did.
- CHORE: API-key permissions are unchanged. The Users API checks `team-members:ReadConfig` and `team-members:Manage`, the same permissions SCIM user provisioning needed.
- FEAT: Import by email as well as by user id: `terraform import coralogix_user.example someone@example.com`. Import by email takes one lookup.

#### data-source/coralogix_user
- CHORE: Read users through the Users OpenAPI instead of SCIM. Lookup by `id` or by `user_name` is unchanged, and `user_name` matching stays exact and case-insensitive.

#### resource/coralogix_data_set
- FIX: A file read error in `uploaded_file` returns a diagnostic instead of crashing the provider.
- FIX: Import rejects non-numeric IDs.

#### resource/coralogix_alert
- FEAT: Add support for the `type_definition.analytics_immediate` and `type_definition.analytics_threshold` alert types (preview), which trigger off a DataPrime query. Also flows through to `data-source/coralogix_alert`.

#### resource/coralogix_enrichment
- FIX: Roll back enrichments when the Add fails after the Delete during an update. The update deletes the existing enrichments and re-adds the new set in two separate calls; if the Add failed, the resource was left with all of its enrichments removed while state still showed them. The old set is now best-effort re-added on Add failure, the original Add error is still returned, and a rollback failure is reported as a separate diagnostic. The enrichments to delete are now taken from the pre-change configuration, so emptying or shrinking a fields set actually removes those enrichments from the backend.

# Release 3.18.0

#### provider
- FIX: Report an error instead of crashing when an API call returns no HTTP response, for example on a network error or an import with a malformed ID. Affects `coralogix_dashboards_folder`, `coralogix_scope`, `coralogix_ip_access`, `coralogix_action`, `coralogix_tco_policies_logs`, `coralogix_tco_policies_traces`, `coralogix_data_enrichments`, `coralogix_integration`, `coralogix_webhook`, `coralogix_archive_logs`, `coralogix_archive_metrics`, `coralogix_global_router`, `coralogix_preset`, `coralogix_parsing_rules`, `coralogix_recording_rules_groups_set`, and `coralogix_slo_v2` resources and data sources.

#### resource/coralogix_alert
- FIX: Add `notification_group.router.id`. Import and refresh now read the router ID, and a change to it shows in the plan. Before, every update silently set the ID to `""`, which moved the alert to label-based Global Router matching.
- NOTE: `router = {}` still means label-based matching (`id = ""`), as in 3.5.0. After the upgrade, an alert that still uses `router_default` plans `id: "router_default" -> ""`. To keep that router, set `id = "router_default"`. This affects alerts last applied with 2.0.18 to 3.4.2, and alerts whose router was set outside Terraform.
- NOTE: This fix does not restore router IDs that an earlier apply already set to `""`. Set `id` again where the alert must use a specific router.

#### data-source/coralogix_alert
- FEAT: Expose `notification_group.router.id`.

#### resource/coralogix_global_router
- FIX: Keep `rules[*].targets` in configuration order. The API can return targets in a different order, which failed applies with "Provider produced inconsistent result" and showed reorder-only diffs on the next plan. Targets with the same `connector_id` and `preset_id` are told apart by `custom_details`.

#### resource/coralogix_recording_rules_groups_set
- FEAT: Add support for `groups[*].rules[*].evaluation_delay_ms`, an optional delay (in milliseconds, `0`-`1800000`) that holds off a rule's evaluation so late-arriving data is ingested first. Removing it from the configuration clears the delay, and an explicit `0` is a real value distinct from unset. Also fixes a read-path gap: a delay set outside Terraform was previously dropped from state and silently stripped on the next apply.
- DOCS: Note in `yaml_content` that keys must be all-lowercase and unseparated (`evaluationdelayms`), since unrecognized keys are ignored without a diagnostic.

#### resource/coralogix_rules_group
- DOCS: Add a complete guide to migrate to `coralogix_parsing_rules` without replacing the remote rule group.

#### data-source/coralogix_rules_group
- DOCS: Document the new data-source type, output shape, field rename, and canonical enum values.

#### resource/coralogix_parsing_rules
- FIX: Preserve rule subgroup IDs in state.

#### data-source/coralogix_parsing_rules
- FIX: Preserve rule subgroup IDs in state.

#### resource/coralogix_custom_role
- FIX: Read no longer errors when the API returns a different set of permissions than the plan/state. Permissions are reconciled from the API response, so drift caused by UI edits or partial failures is surfaced in the plan and corrected on the next apply.

#### resource/coralogix_dashboard
- FEAT: Report backend validation issues as warnings during `terraform plan`. The create API only validates structure, so problems such as stale variable references or duplicate widget ids used to surface only when the dashboard was rendered. Issues never fail a plan. Set `CORALOGIX_DASHBOARD_VALIDATION=false` to turn validation off, or `CORALOGIX_DASHBOARD_VALIDATION_TIMEOUT` to change the 5s call timeout.

#### resource/coralogix_enrichment
- DOCS: Add a complete guide to migrate to `coralogix_data_enrichments` without replacing the remote enrichment.
- FIX: Send the public `aws.fields.resource` value when the legacy AWS enrichment resource creates or updates a field.

#### data-source/coralogix_enrichment
- DOCS: Document the new data-source type and output shape.

#### resource/coralogix_data_enrichments
- FIX: Keep imported enrichment type IDs unique and load only the requested custom field mappings after a numeric custom-enrichment import.
- FIX: Allow `enriched_field_name` to be absent so legacy enrichments with a null API value can be migrated without changing them.
- FIX: Preserve field mappings when an update changes only custom enrichment data or metadata.
- FIX: Keep parallel custom enrichment create and update responses isolated by numeric custom-enrichment ID.
- FIX: Recover the canonical resource ID after a failed update leaves a null ID in state.
- FIX: Keep each Geo IP field's `with_asn` value independent when multiple fields are configured.
- FIX: Recover enrichment types from state blocks when a failed update leaves a null resource ID.
- FIX: Deduplicate legacy enrichment type IDs during read so repeated mappings do not duplicate state fields.
- FIX: Require `custom_enrichment_data` when a `custom` block is configured, and guard against nil pointer dereference panics in `Create` and `Update` when it is omitted; validation defers when `custom` or `custom_enrichment_data` is not yet known at plan time.
- FIX: Restore the removed enrichments on a best-effort basis when `AddEnrichments` fails during an update, so a partial failure does not leave the enrichments deleted.

#### data-source/coralogix_data_enrichments
- FIX: Preserve the configured lookup ID, load only the requested custom field mappings for a numeric ID, and correct the example IDs.

#### resource/coralogix_data_set
- DOCS: Map every resource field to `coralogix_data_enrichments`, including both CSV input forms.

#### data-source/coralogix_data_set
- DOCS: Document the replacement data source and every output path, and point the deprecation message to `coralogix_data_enrichments`.

#### resource/coralogix_archive_retentions
- FIX: Guard `httpResponse` against nil in `Read` to prevent a nil pointer dereference panic when the API call returns a transport error.
- FIX: Prevent an index-out-of-range panic in `Create` when the backend returns fewer archive retentions than the configuration declares; the mismatch now surfaces an error diagnostic instead.

#### resource/coralogix_connector
- FIX: Guard `httpResponse` against nil in `Read` and `Update` to prevent a nil pointer dereference panic when the API call returns a transport error. Mirrors the archive_retentions fix (#722).
- DOCS: Document the optional `additionalDetail` connector_config field for the `eventbridge` connector type.

#### resource/coralogix_custom_role
- FIX: Panic on transport errors during read and update.
- FIX: Panic when the create response omits the role ID.

#### resource/coralogix_view_folder
- FEAT: New resource for View Folders, the containers that group saved views in the Explore screen. Supports `name` (required, 1-100 characters), the computed `id`, full CRUD with in-place rename, and import by ID.

#### data-source/coralogix_view_folder
- FEAT: New data source resolving a view folder by either `id` or `name`.

#### resource/coralogix_action
- FEAT: Add support for `description`. Removing it from the configuration clears the value.
- FEAT: Add support for `dpxl_filter`, a DPXL expression that scopes when the action is offered. The expression must include a `<v1> ` version prefix (consistent with the other DPXL fields in the provider). Removing it from the configuration clears the value.
- FEAT: Add support for `url_fields`, an ordered list of `{name, required}` declarations for the `{{placeholder}}` slots in `url`.

#### data-source/coralogix_action
- FEAT: Expose `description`, `dpxl_filter` and `url_fields`. The data source echoes the backend values, so `dpxl_filter` reads back with its `<v1> ` prefix.

# Release 3.17.0

#### resource/coralogix_archive_metrics
- FIX: Prevent a nil pointer dereference panic in `Read`/`Create` when the backend returns an empty tenant configuration or one using an unsupported storage backend; both now surface an error diagnostic.
- FIX: Persist a partial state carrying the resource ID after a successful create mutation before the follow-up read, so a failing read no longer orphans a resource that already exists in the backend.

#### resource/coralogix_fleet_configuration_group
- FIX: Keep `family.remote_configuration` in configuration order when the API returns remotes in a different order.

#### resource/coralogix_slo_v2
- FEAT: Add support for `sli.apm_sli`, a third SLI branch that builds the SLO from an APM Service Catalog service instead of PromQL, with `services`, `error_config`, `latency_config` (`time_window`, `threshold`, `quantile.percentile`, `average`), `filters` and `grouping_keys`. APM SLOs can now also be read and imported; a read used to fail outright.
- FEAT: Add support for `product_type` (`unspecified`, `apm`). It is `Optional+Computed`, so removing it from the configuration keeps the last applied value - set `product_type = "unspecified"` to reset it.
- FEAT: Add support for `ownership_tags`, with independent `service`, `environment` and `team` dimensions carrying `static_values` or `label_keys` plus the computed `resolved_values`. Removing the block clears the tags.
- FEAT: Add support for `sli.window_based_metric_sli.missing_data_strategy` (`uncounted`, `good`, `bad`). It is `Optional+Computed`, so removing it from the configuration keeps the last applied value - set `missing_data_strategy = "uncounted"` to reset it.
- FEAT: Add the computed `apm_sli_metadata`, the backend's read-only copy of `sli.apm_sli`.
- FIX: Reject `unspecified` for `sli.window_based_metric_sli.window` and `sli.apm_sli.latency_config.time_window`. The backend has no implementation for that value and fails the create with an HTTP 500; the error now surfaces at plan time instead.
- FIX: Require exactly one of `sli.apm_sli.latency_config.quantile` or `sli.apm_sli.latency_config.average`. Setting neither was rejected by the API with `Latency query type must be specified`, and setting both failed to serialize; both now fail at plan time.
- FIX: Require exactly one of `sli.apm_sli.error_config` or `sli.apm_sli.latency_config`. Setting neither was rejected by the API with `Unsupported APM SLI type: undefined`, and setting both failed to serialize; both now fail at plan time.

# Release 3.16.0

#### resource/coralogix_archive_logs
- FIX: Guard `httpResponse` against nil in `Read` and `Update` to prevent a nil pointer dereference panic when the API call returns a transport error.


#### resource/coralogix_alert
- FIX: Omitting `labels` now clears them on update. The attribute was `Optional+Computed` with `UseStateForUnknown()`, so removing it from HCL copied the prior map into the plan and Replace kept the old labels. An explicit empty map (`labels = {}`) is rejected at plan; omit the attribute to clear.

#### resource/coralogix_alerts_scheduler
- FIX: `description` is now Optional+Computed with a default of `""`, so omitting or removing it produces a zero-diff plan instead of perpetual drift.

#### resource/coralogix_tco_policies_traces
- FEAT: Add support for `policies[*].dpxl_expression`, a DataPrime matcher that is mutually exclusive with `services`, `actions`, `tags`, `applications` and `subsystems`.
- FEAT: Add support for `policies[*].quota_based_priority_override`, an ordered list of `usage_tiers` that reassigns the policy's priority as its daily quota is consumed. `priority` is the fallback once all tiers are exhausted.

#### resource/coralogix_tco_policies_logs
- FIX: `policies[*].dpxl_expression` now conflicts with `applications` and `subsystems` at plan time, matching the API which rejects the combination.

#### resource/coralogix_tco_policies_rum
- FIX: `policies[*].dpxl_expression` now conflicts with `applications` and `subsystems` at plan time, matching the API which rejects the combination.

#### data-source/coralogix_api_key
- FIX: `access_policy` docs no longer describe the resource-only empty-string clear contract.

#### resource/coralogix_api_key
- FIX: Destroy converges when the backend answers `404 Not Found`.
- FIX: Clearing `access_policy` now requires setting it explicitly to an empty string (`""`); omitting the attribute preserves the existing policy. The empty string is sent to the backend to clear the policy, and this contract is documented in the attribute description.
- FIX: `access_policy` JSON that differs only in whitespace or key order no longer fails apply with "inconsistent result after apply". State keeps the configured text when it is JSON-equivalent to the backend value.
- FIX: `Read` now emits a warning before removing the resource from state when the backend returns `404 Not Found`, so a silently-recreated key is surfaced to the user.
- FIX: `coralogix_api_key` update now applies `access_policy` changes and clears a removed policy, while omitting the field (rather than clearing it) when the planned value is unknown.
- FIX: `coralogix_api_key` guard nil HTTP response on update
- FIX: `coralogix_api_key` keep state when read fails with a transient error, only recreate on 404

#### resource/coralogix_custom_role
- FIX: Destroy converges when the backend answers `404 Not Found`.

#### resource/coralogix_scope
- FIX: Destroy converges when the backend answers `404 Not Found`.

#### resource/coralogix_team
- FIX: Destroy converges when the backend answers `404 Not Found`.

#### resource/coralogix_ip_access
- FIX: Destroy converges when the backend answers `404 Not Found`.

#### resource/coralogix_dashboards_folder
- FIX: Destroy converges when the backend answers `404 Not Found`.

#### resource/coralogix_slo_v2
- FIX: Destroy converges when the backend answers `404 Not Found`.

#### resource/coralogix_integration
- FIX: Destroy converges when the backend answers `404 Not Found`.

#### resource/coralogix_preset
- FIX: Destroy converges when the backend answers `404 Not Found`.

#### resource/coralogix_global_router
- FIX: Destroy converges when the backend answers `404 Not Found`.

#### resource/coralogix_recording_rules_groups_set
- FIX: Destroy converges when the backend answers `404 Not Found`.

#### resource/coralogix_data_enrichments
- FIX: Destroy converges when the backend answers `404 Not Found`. The delete error message also correctly reads "Error deleting" instead of "Error reading".

#### resource/coralogix_user
- FIX: Destroy converges when the backend answers `404 Not Found`.

#### resource/coralogix_group
- FIX: Destroy converges when the backend answers `404 Not Found`.

# Release 3.15.0

#### resource/coralogix_alert
- FIX: Destroying an alert that was already deleted outside Terraform failed the apply. A delete that the backend answers with `404 Not Found` now converges instead of raising a blocking diagnostic. The delete error message also correctly reads "Error deleting alert" instead of "Error reading alert".

#### resource/coralogix_fleet_configuration_group
- FEAT: Add private preview (Beta) `coralogix_fleet_configuration_group` resource and data source for Fleet Manager configuration groups. Destroy deactivates the latest family and then archives the group. Omitting `family.collector_version` keeps the existing remote value.
- DOC: Example loads collector YAML from files and includes agent plus cluster-collector remotes.

#### resource/coralogix_action
- DEPRECATE: Warn that `is_hidden` is a per-user UI preference, not a property of the action, and will be removed in a future version.
- FIX: Nil pointer dereference when a network failure interrupts a read or an update. A DNS failure, dial timeout, or connection refused leaves the HTTP response nil, which the not-found check dereferenced; the provider now reports the transport error as a diagnostic and keeps the resource in state instead of crashing.
- FIX: Destroying an action that was already deleted outside Terraform failed the apply. A delete that the backend answers with `404 Not Found` now converges instead of raising a blocking diagnostic.

#### data-source/coralogix_action
- DEPRECATE: Document that `is_hidden` is a per-user UI preference, not a property of the action, and will be removed in a future version.

#### data-source/coralogix_rules_group
- DEPRECATE: Warn that this data source is deprecated and will be removed in a future version. Use `coralogix_parsing_rules` instead.

#### resource/coralogix_rules_group
- DOC: The deprecation warning now says the resource will be removed in a future version.

#### resource/coralogix_enrichment
- DOC: The deprecation warning now says the resource will be removed in a future version.

#### data-source/coralogix_enrichment
- DOC: The deprecation warning now says the data source will be removed in a future version.

#### resource/coralogix_data_set
- DOC: The deprecation warning now says Data Sets will be removed in a future version.

#### resource/coralogix_alert
- FIX: Nil pointer dereference when a network failure interrupts a read or an update. A DNS failure, dial timeout, or connection refused leaves the HTTP response nil, which the not-found check dereferenced; the provider now reports the transport error as a diagnostic and keeps the resource in state instead of crashing.

# Release 3.14.1

#### provider
- CHORE: Bump `coralogix-management-sdk`. The OpenAPI ClientSet now exposes Identity and Users clients, which the `coralogix_user` migration off SCIM needs. No user-facing behaviour changes.

# Release 3.14.0

#### resource/coralogix_connector
- FEAT: A connector field's value can be supplied write-only, so the secret is sent to the API and never written to state. Set it in `connector_config.field_values_wo`, keyed by field name, with a matching entry in `connector_config.field_values_wo_versions`; leave that field out of `fields`. Terraform holds no copy of a write-only value, so it cannot notice that a secret changed: increment the version to send a rotated one. Requires Terraform 1.11 or later. Existing configurations are unaffected. Note that importing a connector brings the secret into state, because an import has neither configuration nor prior state to say which field is managed this way; one apply afterwards removes it again. This reduces what is stored in state and does not replace securing the state file. Reading the same connector through `data.coralogix_connector` still returns the value, because a data source reads from the API and has no configuration telling it which value is managed write-only.
- FEAT: Warn when a field value that looks like a secret is set through `connector_config.fields` rather than `field_values_wo`, naming the field to move. Importing a connector warns too, since the import is the point at which a secret is written to state.
- FIX: Reject a null `connector_config.field_values_wo_versions` entry. It recorded nothing, so a later change to the secret alone was never sent. An empty `field_values_wo` no longer requires a versions map either, which a module passing a variable hits on its default. A null `field_values_wo` value is rejected as well, rather than aborting the apply with a value conversion error.
#### resource/coralogix_webhook
- FEAT: A webhook credential can be supplied write-only, so the secret is sent to Coralogix and never written to state. Use `jira.api_token_wo` with `jira.api_token_wo_version`, `pager_duty.service_key_wo` with `pager_duty.service_key_wo_version`, or `custom.headers_wo` with `custom.headers_wo_versions` for individual secret headers. Terraform holds no copy of a write-only value, so it cannot notice that a secret changed: increment the version to send a rotated one. Requires Terraform 1.11 or later. Existing configurations are unaffected. Note that importing a webhook brings the secret into state, because an import has neither configuration nor prior state to say which value is managed this way; one apply afterwards removes it again. This reduces what is stored in state and does not replace securing the state file. Reading the same webhook through `data.coralogix_webhook` still returns these values, because a data source reads from the API and has no configuration telling it which value is managed write-only.
- FEAT: Warn when a credential is set through an ordinary attribute rather than its write-only counterpart, naming the attribute to use instead. Importing a webhook warns too, since the import is the point at which a credential is written to state.
- FIX: Accept an empty `custom.headers_wo` without requiring `custom.headers_wo_versions`, which a module passing a variable hits on its default. Mismatched keys are still rejected. A plan no longer reports a missing version when only one of the two maps is still unknown; the comparison waits until both resolve. A null version entry is rejected: it records nothing, so a later change to the secret alone would never be sent. A null `custom.headers_wo` value is rejected as well, rather than being sent as an empty header.

#### resource/coralogix_quota_allocation_rule_set
- FEAT: Allow `rules = []` to clear all customer-managed quota allocation rules.
- FEAT: Document the full known entity-type list (including `browserLogs/v2`) and note that the list is additive.
- FEAT: Document `locked_units`, the percentage pool after locked units, `cx_managed` filtering, and delete semantics.
- FIX: Keep `allocation_type = "unspecified"` as a compatible alias of `percentage`, and normalize it during planning. API `UNSPECIFIED` still flattens to `percentage`.
- FIX: Stop sending Coralogix-managed rules on create/replace/delete. Customer requests now include only customer rules; the API preserves `cx_managed` rules.

#### data-source/coralogix_quota_allocation_rule_set
- FEAT: Document known entity types, `locked_units` vs percentage pool (including bundle-unit fit), and `cx_managed` semantics.

# Release 3.13.0

#### resource/coralogix_dashboard
- FEAT: A widget takes `custom_actions`, each opening a URL from that widget. The Coralogix UI offers these in the widget's settings panel and the API stores them, but the provider had no attribute, so a dashboard using them could not be written and an imported one lost them. The API keeps them on the dashboard, each tagged with the id of the widget it belongs to; they are nested under the widget here because that is where the UI offers them and because a widget id is usually generated, so it cannot be referenced from elsewhere in the same configuration. `data_source` is required: the API requires it, rejects its unspecified value, and does not check it against the widget, so set it to match the widget's own query. Omit the attribute rather than setting an empty list, which is rejected because the API stores no actions and an empty list would read back as null.
- FEAT: A layout section takes a `repetitive_var`, repeating the section once per selected value of a dashboard variable. The Coralogix UI offers this as "Add Repetition" and the API stores it, but the provider had no attribute, so a repeated section could not be written and an imported one lost the setting.
- FEAT: `content_json` now warns about fields the provider does not recognise, naming each one by its JSON path. Such fields were silently discarded, so a misspelled field looked applied but never reached the API. The check mirrors the decoder's own field matching, including its acceptance of both `camelCase` and `snake_case` spellings, so it does not warn about anything the provider actually keeps. It is a warning rather than an error, because a field can also be newer than the Coralogix SDK the provider is built against, which a configuration change cannot fix.
- FIX: A section whose options use the API's unnamed-default arm now round-trips. The Coralogix UI stores that arm for a dashboard whose sections were never named, and the provider read the whole options block back as absent, so the next apply cleared it. Express it as `options = { internal = {} }`. `name` is optional now so that arm is writable; a section that is not `internal` still requires a name, which the schema enforces because the API rejects an otherwise empty one.
- FIX: A metric annotation keeps its `orientation`. The Coralogix UI offers `vertical` and `horizontal` on a metrics-source annotation and the API stores the choice, but the provider had no attribute, so a horizontal annotation read back as vertical and the next apply reset it. Manual and Dataprime annotations already had the attribute. Omit it to accept what the API returns, which is `vertical`.
- CHORE: Correct two stale entries in the dashboard API branch-coverage manifest. The bar chart `xaxis.time_buckets` branch was still recorded as unsupported although it shipped earlier, and the section options unnamed-default branch was recorded as deliberately ignored. The manifest only failed on a missing entry, never on an untrue one, so both went unnoticed.

#### provider
- FIX: A malformed `domain` is now reported as a configuration error instead of becoming a malformed API host. A value such as `" "` used to produce the gRPC target `ng-api-grpc.:443` and fail later as an opaque dial error. The check is structural only — it rejects what cannot be a host at all, and accepts AWS PrivateLink hosts, customer-specific private hosts, and internal names that use underscores or non-ASCII labels — and it covers the `domain` argument and the `CORALOGIX_DOMAIN` environment variable on both halves of the muxed provider.
- FIX: The `domain` argument's conflict rule named `domain` instead of `env`, so it never emitted anything. Setting `env` and `domain` together was already rejected by `env`'s own rule; both attributes now report the conflict.

# Release 3.12.0

#### resource/coralogix_dashboard
- FIX: An annotation keeps its `color`. The Coralogix UI offers a swatch per colour and the API stores the choice, but the provider had no attribute, so a copy of a red annotation was created as unspecified and the colour was silently lost. Valid values are `default`, `green`, `cyan`, `blue`, `purple`, `magenta`, `red`, `orange` and `yellow`. Omit the attribute for an annotation with no colour chosen: that is what the API returns, and it reads back as no value.
- FEAT: An annotation takes a `description`. The API stores one, 0 to 4096 characters, and the Coralogix UI offers it next to the annotation name, so a dashboard built in the UI could not be expressed in Terraform.
- FIX: A metrics annotation `strategy` no longer requires `start_time`. The API models the strategy as a union with a single member, so a stored strategy can select nothing, which is what the UI writes when no start time metric is chosen. That annotation could not be written, and the provider sent the member regardless of the configuration. An omitted `start_time` now sends no member, and a stored strategy that selects nothing reads back with the block unset, so an imported annotation plans clean.
- FIX: A `variables_v2` value no longer requires `label`. The API leaves the label out for a value the user typed, a `regex` or a `lucene` value for example, so a variable built in the Coralogix UI could not be written in Terraform. `label` is now optional on `single_string`, `single_numeric`, `regex`, `lucene`, `interval` and on the entries of a `multi_string` list.
- FIX: A `variables_v2` query `value_display_options` that sets neither regex now reads as no value at all. The API returns an empty object there, which the provider stored as an object of nulls; the attribute requires at least one of `value_regex` and `label_regex`, so an imported dashboard produced a configuration that could not be planned.
- FEAT: A dashboard `filters` entry takes a `display_name` and an `id`. The Coralogix UI names the filter chip and the API stores the name, so a dashboard built in the UI could not be expressed in Terraform. The `id` identifies the filter inside the dashboard, the same way a section, a row and a widget already do: the API stores what it was created with and assigns none, so a filter used to lose its id on every apply. It is generated when omitted.
- FEAT: A dashboard `filters` entry takes a `scope`, either `all_widgets` or `specific_widgets` with `widget_ids`, the same shape an annotation already has. The Coralogix UI can restrict a filter to chosen widgets and the API stores that, so such a dashboard could not be expressed in Terraform.
- FIX: A dashboard-level `filters` entry with a `spans` source no longer requires `field`, and accepts an `observation_field`. The Coralogix UI writes a spans filter that names its target with an observation field alone. The widget-level filter source is unchanged: its shape is part of the frozen prior schemas, so the dashboard-level source is now its own schema.
- FIX: A widget's `spans` query `filters` no longer require `field`, and accept an `observation_field`, on `line_chart`, `data_table`, `gauge`, `bar_chart`, `horizontal_bar_chart`, `pie_chart` and `hexagon`. The Coralogix UI writes a spans filter that names its target with an observation field alone, so those widgets could not be written. The prior schema versions keep the old shape, because their types are frozen.
- FEAT: A `line_chart` query definition takes an `interval_resolution`, the same block a `bar_chart` x-axis already has. The Coralogix UI writes one on every line chart query.
- FEAT: A `hexagon` `metrics` query takes an `editor_mode`. The API stores which query editor the query was written with, and the Coralogix UI writes `builder`, so a copy of a hexagon built in the UI came out as a text query.
- FEAT: A `hexagon` takes a `decimal_precision`, and its `spans` query takes `group_bys`. The API stores both, and the UI writes them, so a hexagon built in the UI could not be expressed. `decimal_precision` is a wrapper value in the API, so `false` is a value and not an absence.
- FIX: A `gauge` keeps its `arc_display`, and a `gauge` `min` and `max` and a `data_table` column `width` no longer declare a static default. All three are wrapper values in the proto, so an omitted one is absent and not zero: the defaults of 0, 100 and 0 sent a value the dashboard never had, which showed up as a change on the first plan after an import. All three keep the value the API returns instead, so a dashboard created outside Terraform plans clean. Note on upgrade: a configuration that left `min`, `max` or a column `width` out and relied on the old defaults keeps the value already in state. Set the value explicitly to change it.
- FEAT: A dashboard `auto_refresh` accepts `one_minute` and `fifteen_minutes`. The API models five intervals, each as its own field, and the Coralogix UI offers all five, but the provider had only `off`, `two_minutes` and `five_minutes`. A dashboard set to one of the other two could not be written or read. The expand now clears all five fields before it sets one, so a change of interval cannot leave two set.
- FEAT: A widget takes a `highlighted` flag. The Coralogix UI marks a widget as highlighted for every user of the dashboard and the API stores it, so the flag was lost on every apply. The API returns a value for every widget, so the attribute is computed and keeps its last value: set `highlighted = false` to stop highlighting a widget, rather than deleting the line. The API rejects the flag on a widget that only holds a `reference`, so `highlighted = true` next to a `reference` is now rejected at plan time instead of failing the apply.
- FIX: A `horizontal_bar_chart` logs query now sends `group_names_fields` and `stacked_group_name_field`. The schema had both and the read filled them in, but the request never carried them, so a configuration that set either failed the apply with "provider produced inconsistent result after apply" and the value was silently never stored. The other five chart queries already sent them.
- FIX: A dashboard whose state is still at schema version 1 can be upgraded again. Version 1 is what a provider older than v1.13.1 wrote. The upgrader handed the stored `layout`, `variables`, `filters` and `annotations` to the current schema unchanged, but those attributes have a different type today, so the upgrade failed with a value conversion error and no plan was possible. Version 1 now refreshes the dashboard from the API and rebuilds every attribute at the current type, the same way version 2 and version 3 already do. A dashboard that no longer exists keeps a minimal state with a warning and is recreated on the next apply.

# Release 3.11.0

#### data-source/coralogix_user
- FEAT: A user can now be looked up by `user_name` — the email address — instead of only by `id`. Exactly one of the two must be set, and the match is case-insensitive, so a config does not have to track the letter case SSO login stored.
#### resource/coralogix_group
- FIX: Stop clearing group membership when `members` is not managed in configuration. Omitting the argument no longer empties the group on the next update: `members` is now `Optional` and `Computed`, so Terraform reads and stores the group's current members and leaves them alone. Whether membership is managed is decided by the configuration alone, never by what an earlier refresh happened to store, so the same configuration always means the same thing.
- BREAKING: Removing the `members` line from a `coralogix_group` no longer empties the group. Membership becomes unmanaged instead: Terraform reads and stores the group's current members and leaves them alone. Set `members = []` to remove everyone. A configuration that lists `members` keeps managing exactly that list and needs no change on upgrade. This also fixes the reverse case, which is why the change was made — a group whose membership is maintained in the Coralogix UI or by `coralogix_group_attachment` was being emptied on every apply, and `lifecycle { ignore_changes = [members] }` is no longer needed to prevent that.
#### resource/coralogix_rules_group
- FIX: An ambiguous `order` inside a rule-group is now rejected at plan time instead of silently producing duplicate sort indices. Within a rule-subgroup, `order` must be set on every rule or on none of them, and the values must be unique; the same rule applies to `rule_subgroups[*].order` within a rule-group. Previously a list where some rules set `order` and others left it out was sent to the API with two rules sharing one index, because the rules without an `order` were numbered by position over indices a sibling had already claimed. The resulting order was then whatever the API returned, so every subsequent plan could report changes nobody made. An `order` that is still unknown at plan time — derived from a variable or another resource — is checked again against the resolved configuration before the request is built, so it cannot bypass the rule. Note this rejects a configuration that used to plan: an existing rule-group whose `order` values are partially set or duplicated now fails until the configuration is corrected, which is also the point at which the ordering it actually gets becomes predictable.
- DOC: The rule-group level `order` documents that it must be unique across every rule-group in the account, and that Terraform cannot enforce it because rule-groups are separate resources planned in isolation.

#### resource/coralogix_parsing_rules
- DOC: Same rule-group level `order` uniqueness note as `coralogix_rules_group`. The subgroup and rule level `order` are read-only here, so they cannot collide.

#### resource/coralogix_alert
- FEAT: Add `EQUALS` and `NOT_EQUALS` condition types for logs and metric threshold alerts.

#### resource/coralogix_connector
- FEAT: Add support for the `eventbridge` connector type.
- FEAT: Add support for the `incident_io` connector type (preview).

#### resource/coralogix_preset
- FEAT: Add support for `eventbridge` as a `connector_type` value.
- FEAT: Add support for `incident_io` as a `connector_type` value (preview).

#### resource/coralogix_dashboard
- FIX: A bar chart whose x-axis groups by time is readable again. The Coralogix UI writes the interval resolution as `timeBuckets` and rewrites a stored `time` block to it on any save, even one that changes something unrelated such as a colour, after which the read failed with "unknown bar chart x axis type" and `plan`, `refresh`, `apply` and `import` all stopped working against that dashboard. An x-axis stored with no kind selected hit the same failure and is also readable now.
- FEAT: A bar chart x-axis takes `time_buckets`, the interval resolution the API and the Coralogix UI use: `auto` with a maximum number of data points and a minimum interval, or `manual` with a fixed interval, plus `use_advanced_limit`. Set at most one mode; omit both to leave the choice to the backend. Durations are written the way the API stores them, as a number of seconds with an `s` such as `900s`. A `maximum_data_points` beyond the API's 32-bit field is rejected at plan time rather than wrapping to a negative number. The older `xaxis.time` keeps working.
- DEPRECATION: `bar_chart.xaxis.time` warns at plan time when it is set. The Coralogix UI no longer writes it and rewrites it to `time_buckets` when the dashboard is saved, so a configuration using it can stop matching the dashboard it manages. It keeps working; `time_buckets.manual.interval` is the direct replacement for `time.interval`.
- FEAT: Add the `dynamic` widget, one widget type carrying all 15 visualizations — stat and stat card, table, time series, vertical and horizontal bars, gauge and pie, hexagon bins, heatmap and geomap. Exactly one visualization per widget. `query_definitions[*].id` is settable rather than read-only, which is what makes `time_series_lines_multi.query_display_settings[*].query_id` usable at all — it needs the id of the query it styles. The deprecated `stat` and `time_series_lines` are included deliberately: opening either in the Coralogix UI rewrites it to `stat_card` or `time_series_lines_multi`, and a release supporting only the replacement could not read the result.
- FIX: A `dynamic` `stat` widget opened in the Coralogix UI is rewritten to a `stat_card`. Releases 3.10.0 and 3.10.1 shipped `stat` without `stat_card`, so `plan`, `apply` and `destroy` all failed against such a dashboard. Upgrading fixes it with no configuration change.
- FEAT: Add the remaining `line_chart`, `bar_chart`, `horizontal_bar_chart`, `pie_chart`, `gauge` and `data_table` display and query fields, so a dashboard built in the Coralogix UI can be expressed in Terraform. Display formatting — custom units, decimal places, axis bounds and legends — plus query grouping and the PromQL editor settings. See the resource documentation for the full set.
- FEAT: Add `hash_colors` to `line_chart` query definitions, `bar_chart`, `horizontal_bar_chart` and `pie_chart`. Each series takes a colour from a hash of its name and `color_scheme` is ignored. The Coralogix UI calls this `Legend Color Hashing`.
- FEAT: A `dynamic` widget spans query filter takes an `observation_field`, and its `field` is no longer required. The Coralogix UI writes a filter that sets only the observation field, so such a dashboard could not be expressed: the plan failed with `attribute "field" is required`.
- FIX: A logs filter now accepts `field` together with `observation_field`. The Coralogix UI writes both, where `field` is the dot-joined form of the observation field, so a dashboard built in the UI could not be applied and an imported one could not be planned. Covers the logs `filters` list on every widget query and the dashboard-level filter source.
- FIX: `unit` accepts `percent` and `datetime_iso`, which the API supports but the shared unit map omitted; the gauge unit map was also missing `datetime_iso`. A widget saved with either unit read back as null and the next apply overwrote it with `unspecified`. Affects every widget type exposing a `unit`, not only `dynamic`.
- FIX: An enum the API sets itself no longer shows a spurious change on the first plan after upgrading, and an enum the API leaves unset now reads back as `unspecified` rather than an empty string. Set `unspecified` explicitly to hand the choice back to the API. `legend.placement` had the same problem and is fixed with them.
- FIX: A `decimal` or `decimal_precision` now rejects only a value the API's 32-bit integer field cannot hold. A fractional value such as `1.5` was truncated to `1` and a large value wrapped, so the request carried a number the user never wrote and the apply then failed with an inconsistent result. The documented 0 to 15 range is not enforced, because the API accepts values outside it and stores them unchanged.
- FIX: A widget can now set a `title` together with a `markdown` definition. The Coralogix UI always gives a markdown widget a title, so a dashboard exported from the UI failed to validate.
- FIX: Editing `content_json` updates the dashboard in place instead of recreating it, so it keeps its ID and existing links to it keep working.
- FIX: `data.coralogix_dashboard` no longer fails on a dashboard whose widgets use an attribute with a custom value type. Deriving the data-source schema from the resource's dropped `CustomType` for numeric attributes. Affects any resource whose data source derives its schema this way.
- DOC: A `dynamic` widget time-series visualization needs `promql_query_type = "range"` on its metrics query. An instant query returns a single point, so the chart renders empty while the configuration looks correct. Note this does not apply to the classic `line_chart`: the API has no such field on its metrics query, so only `unspecified` applies cleanly there and any other value fails the apply with an inconsistent result. That is long-standing rather than new, and is tracked separately.

# Release 3.10.1

#### resource/coralogix_dashboard
- FIX: Preserve the difference between filter selections that select all values and list selections that contain zero values.

# Release 3.10.0

#### resource/coralogix_connector
- FEAT: Add support for the `microsoft_teams` connector type.

#### resource/coralogix_preset
- FEAT: Add support for `microsoft_teams` as a `connector_type` value.

#### resource/coralogix_tco_policies_rum
- FEAT: Add `coralogix_tco_policies_rum` resource and data source for RUM TCO policies (severities/DPXL matching, quota-based priority override, application/subsystem rules, archive retention). RUM policies have no dataset `targets`.

#### provider
- CHORE: Bump `coralogix-management-sdk` to include OpenAPI required fields for dashboard `variables_v2`.

#### resource/coralogix_dashboard
- FIX: An `access_policy` the provider computes (import, data source, create without the attribute) is now stored in the shape `jsonencode` produces. A configuration that adopts the same policy with `jsonencode` then matches it, so plans stop reporting `auto_refresh = (known after apply)`. Configured text and existing state are unchanged.
- FIX: A dashboard managed with `content_json` no longer plans `auto_refresh = (known after apply)` on every run. A dashboard written as HCL can avoid the same diff by setting `auto_refresh` in the configuration.
- FIX: Adapt `variables_v2` expand/flatten to SDK required value types (`id`, `name`, `display_name`, `display_type`, `source`, `value`, static/query `all_option` / `values_order_direction`, static `values[].value`/`label`, logs `observation_field`, metrics `label_name`).

#### provider
- FIX: API error diagnostics now classify failures by HTTP status and include the backend's response body, instead of showing only the bare error text.
- FIX: gRPC error diagnostics now surface the attached `google.rpc` details (for example, per-field validation messages).
- FIX: Error diagnostics no longer echo the request payload, so credentials carried in a request body cannot leak into CLI or CI logs.
- FIX: Error diagnostics label the failing call `operation` instead of `url`, matching the value callers pass (`Read`, `Create`, `List`, …).
#### resource/coralogix_dashboard
- FEAT: Add typed HCL support for the `dynamic` widget definition: `query_definitions` with the logs/spans/metrics/data_prime query union, a top-level `time_frame` and `interpretation`, and the `stat` visualization at full fidelity. The remaining visualizations follow in later releases; a dynamic widget using one of them, or using the deprecated top-level `query` instead of `query_definitions`, fails the read with a clear diagnostic instead of writing state that silently drops it. Previously every `dynamic` widget failed import and data-source reads.
- DEPRECATION: Mark `dynamic.visualization.stat.value_field` as deprecated, matching the API. Use `value_fields`; the singular form is still read and written so existing dashboards import without losing it.
- FEAT: Add `variables_v2` with static, textbox, and query-backed dashboard variables.
- DEPRECATION: Mark `variables` as deprecated. Use `variables_v2` for new dashboard variables.
- FIX: Schema v2/v3→v4 state upgrade no longer fails with `Missing Upgraded Resource State` when the dashboard was deleted outside Terraform. The upgrader no longer removes the resource from state (illegal inside a state upgrader); it returns a valid v4 state carrying the prior `id`, `name`, `description` and `content_json`, so the following refresh detects the missing dashboard and plans a recreate.

#### resource/coralogix_team
- CHORE: Migrate from the deprecated gRPC Teams client to the OpenAPI Teams REST client. No functional change. Also affects `data.coralogix_team`.
- FIX: The "no longer exists in Coralogix backend" warning rendered the team ID with `%q`, which formats an integer as a character literal (team `12345` printed as `'〹'`). It now prints the numeric ID. Also affects `data.coralogix_team`.

#### resource/coralogix_enrichment
- FIX: Read no longer silently reports a wrong `custom_enrichment_id` when the resource or data-source ID is not a valid `uint32`. Malformed, negative and out-of-range IDs now return an error instead of being written to state as `0` or a mismatched value.

#### provider
- CHORE: Bump `golang.org/x/crypto` to v0.52.0, `golang.org/x/net` to v0.55.0, `google.golang.org/grpc` to v1.82.1 and `github.com/cloudflare/circl` to v1.6.3 to clear open security advisories. The minimum Go version for building from source is now **1.26**, aligning with `coralogix-management-sdk` and `coralogix-operator`.

# Release 3.9.0

#### resource/coralogix_api_key
- FIX: Schema v0→v1 state upgrade no longer fails with `Value Conversion Error ... Struct defines fields not found in object: organisation_id`. The upgrader now decodes prior state into a v0-shaped owner type, sets `owner.organisation_id` and `access_policy` to null, and tolerates an absent `owner`.

#### resource/coralogix_alert
- DOC: Document preferred `no_data_policy.state` values (`OK`, `ALERTING`, `KEEP_LAST`, `NO_DATA`) and that `auto_retire_seconds` is only honored for `ALERTING` / `KEEP_LAST` / `NO_DATA`.
- DEPRECATION: `no_data_policy.state = "UNSPECIFIED"` now emits a plan warning (still accepted and round-tripped in state); omit the block for equivalent legacy behavior.

#### resource/coralogix_tco_policies_logs
- FEAT: Add `targets` to route matched logs to specific named datasets. Each target requires its own `priority`. Policy-level `priority` is now optional; omit it when `targets` is set.
- FIX: `targets[*].priority_override.usage_tiers[*].daily_quota_percentage` is validated to `0`–`100`, matching the policy-level field.

#### resource/coralogix_dashboard
- FEAT: Add `reference` on widgets to reuse a widget from another dashboard by `dashboard_id` and `widget_id`. Exactly one of `definition` or `reference` must be set.
- CHORE: Use the shared SDK `dashboardjson.Unmarshal` helper for `content_json` (snake_case aliases, unknown-key discard) instead of a local copy. Create/replace no longer re-strip unknowns; that happens in Unmarshal, as in the operator.
- FIX: Adding a section, row, widget or annotation without an `id` no longer fails with "Provider produced inconsistent result after apply". Generated `id` fields (section, row, widget, line-chart `query_definitions[].id`, data-table aggregation, annotation) and widget `width` now use `UseNonNullStateForUnknown` so new nested elements stay `(known after apply)` instead of planning as null.
- FEAT: Add support for `dataprime` and `event_recurrence` annotation source types. Dashboards using DataPrime queries or recurring calendar events as annotation sources can now be authored and round-tripped through Terraform.
- FEAT: Add `scope` support to `annotations` — restrict an annotation to `all_widgets` or `specific_widgets`.
- FEAT: Add `query` and `category` to `bar_chart.colors_by` and `horizontal_bar_chart.colors_by`. Dashboards using either value can now be authored and read back through Terraform.
- FIX: `colors_by` now validates against the accepted values at plan time. Previously an unrecognized value was silently dropped from the request and then failed at apply with "Provider produced inconsistent result after apply", which never named the offending attribute.

#### resource/coralogix_events2metric
- CHORE: Migrate events2metric operations from the legacy gRPC client to the REST client.
- FIX: Create fails when `permutations` is omitted because the plan value is unknown.
- FIX: Empty `metric_fields.*.aggregations.histogram.buckets` no longer becomes null after apply.
- FIX: Schema v0→v1 state upgrade converts `permutations.limit` from string to int64 so pre-v1 state loads.
- FIX: Omitted `metric_fields.*.aggregations` children no longer fail after apply when the API returns the full aggregation set. Those attributes now use `UseNonNullStateForUnknown`.

#### data-source/coralogix_group
- CHORE: Lookup by `display_name` no longer uses the gRPC API.
- FIX: A group that is not on the first page of results can now be found by `display_name`.

#### resource/coralogix_group
- FIX: A group deleted outside Terraform is now removed from state on read instead of failing with an error.

#### resource/coralogix_user
- FIX: A user deleted outside Terraform is now removed from state on read instead of failing with an error.

#### resource/coralogix_grafana_folder
- FIX: A folder that is already gone is treated as deleted instead of failing with an error.

#### provider
- CHORE: Bump `terraform-plugin-framework` to v1.17.0.
- CHORE: SCIM users and groups now use `api.<domain>` instead of `ng-api-http.<domain>`.

# Release 3.8.0

#### resource/coralogix_parsing_rules
- FIX: A `json_extract` rule's `destination_field` now accepts values case-insensitively (e.g. the capitalized `Severity` shown in the Coralogix UI), maps them to the correct backend field instead of silently falling back to `category`, and preserves the user's casing on read so no perpetual plan diff arises.

#### resource/coralogix_alert
- FEAT: Add root-level `data_sources` block for associating an alert with existing data spaces/datasets.
- FEAT: Add `undetected_values_management` support to `logs_ratio_threshold`.
- FEAT: Add `retriggering_period_minutes` to `notification_group.destinations`.

#### resource/coralogix_dashboard

- CHORE: Migrate dashboard operations from the legacy gRPC client to the REST client.
- FEAT: Add support for DataPrime queries in `horizontal_bar_chart` widgets.
- PERF: Replace per-child oneof validators (e.g. `instant`/`range`, widget type selection) with a single cheaper validator attached to the parent object, reducing plan/apply time for dashboards with many widgets.

#### resource/coralogix_events2metric
- FEAT: Add support for `data_source` to target a specific `<namespace>/<dataset_name>` instead of the default logs/spans stream.

# Release 3.7.0

#### resource/coralogix_integration

- FIX: Surface the backend's human-readable validation message when creating or updating an integration is rejected, instead of printing the raw `*V1Failure` struct (e.g. `&{{0xc0004…} map[]}`). The diagnostic detail now shows `Failure.GetErrorMessage()`.
- FIX: Changing `version` now plans as an in-place update instead of forcing a destroy-and-recreate. The `RequiresReplace()` plan modifier was removed from `version`; version bumps flow through the existing `Update` method, preserving the integration's identity (and, for managed integrations, its provisioned service account) instead of deleting and re-provisioning it.

#### resource/coralogix_preset
- FEAT: Add `attachment_config` (`AUTO` / `ENABLED` / `DISABLED`, default `AUTO`) to control whether notification payloads include attachments.

#### resource/coralogix_connector
- FEAT: Add support for the `pagerduty_incidents` connector type.

#### resource/coralogix_global_router
- FEAT: Add `disabled` flag to disable a router without deleting it, and `fallback_targets` for per-entity-type fallback. The flat `fallback` attribute is now deprecated in favor of `fallback_targets`.

#### resource/coralogix_dashboard

- DOCS: Clarify when to use `observation_field` over the bare `field` string in logs filters, logs aggregations, and dashboard variables. `observation_field` is required for flat field identifiers whose name contains literal dots (e.g. `log.level`) and for disambiguating fields that share a name across multiple scopes; the bare `field` value is resolved by the backend via dot-split, which silently fails to match literal-dot identifiers.
- FEAT: Add support for the `manual` annotation source, allowing static `instant`/`range` threshold annotations with configurable `orientation`, `unit`, and `message_template`.

#### resource/coralogix_alert
- FIX: Stop perpetual `(known after apply)` drift on `no_data_policy.auto_retire_seconds` when the field is omitted from configuration.

#### provider
- CHORE: Bump `coralogix-management-sdk` and adapt OpenAPI-backed resources to the regenerated oneOf SDK models.

#### resource/coralogix_ai_custom_evaluation
- FIX: Correct example score mapping and clearing of empty `criteria.*.examples` lists.

#### resource/coralogix_dashboard

- FIX: Deprecate the dashboard variable `constant_value` attribute and fail fast on it. It maps to the API's deprecated `Constant` variant, which the backend rejects with an opaque `invalid variable definition: Constant(...)` error. A `DeprecationMessage` surfaces this at plan time, and the provider now returns a clear error (instead of letting the opaque API rejection through) directing users to a `multi_select` variable with a `constant_list` source and a single `selected_values` entry — the supported replacement.
- FIX: `folder.id` and `folder.path` no longer perpetually show `(known after apply)` on plans after a successful apply. Dropped `Computed: true` from both inner attributes (they remain `Optional` with the existing `ExactlyOneOf` mutual-exclusion validator) and updated `flattenDashboardFolder` to mirror whichever field the user set in config, so state matches config cleanly on every refresh. Users whose state was previously double-populated with both `folder.id` and `folder.path` by the buggy flatten will see a one-time diff on the first plan after upgrade as the unused field returns to null; the subsequent apply self-heals.

# Release 3.6.0

#### resource/coralogix_alert

- FIX: The `priority` deprecation warning is now type-aware — emitted only for the alert types that embed an `override` block, and suppressed for the types where top-level `priority` is the only mechanism and is therefore not deprecated.
- FIX: Preserve omitted `custom_evaluation_delay` as unset instead of defaulting it to `0`; existing omitted configurations previously stored as `0` will plan an update to unset the field on the next apply.

#### resource/coralogix_ai_evaluation

- FEAT: Add support for managing AI evaluations.

#### resource/coralogix_ai_custom_evaluation

- FEAT: Add support for managing AI custom evaluations.

#### resource/coralogix_dashboard

- DOCS: Document `folder.path` server-side auto-create side effect: when `path` references a folder hierarchy that does not yet exist, the dashboards backend implicitly creates the missing folders, but those folders are not tracked in Terraform state and are not removed on `terraform destroy`. The `folder.id` form (referencing a `coralogix_dashboards_folder` resource) is now called out as the recommended lifecycle-symmetric pattern in the schema descriptions and the example.
- FEAT: Add Optional `selection_type` to `variables[*].definition.multi_select` (`multi`, `single`); omit to use the API default (multi-select with the implicit "All" option).
- FEAT: Wire `threshold_type` (`absolute` / `relative` / `unspecified`) onto the gauge widget so the proto field `Gauge.threshold_type` (field 12) is no longer silently dropped on apply and reset to the proto default on refresh. Mirrors the existing hexagon plumbing; defaults to `unspecified` so pre-existing state round-trips clean.
- FIX: Every `*.query.logs.filters[*]` block (across all widget types — `data_table`, `line_chart`, `bar_chart`, `pie_chart`, `gauge`, `hexagon`, `horizontal_bar_chart`) and the top-level `filters[*].source.logs` block now accept `observation_field` as the sole filter target. `field` is `Optional` (was `Required`), and a `stringvalidator.ExactlyOneOf` on `field` keeps the field-vs-observation_field misconfiguration explicit. Configs copied from a `data "coralogix_dashboard"` whose backend filter used `observation_field` no longer fail validation with `Missing Configuration for Required Attribute`.
- FIX: `layout.sections[*].options.color` no longer flattens the proto zero-value (`SECTION_PREDEFINED_COLOR_UNSPECIFIED`) to the literal string `"unspecified"`. Sections with no color set now round-trip as `null`, which matches the resource schema's allowed `OneOf` values (cyan/green/blue/purple/magenta/pink/orange). Existing state containing the leaked `"unspecified"` value will refresh to `null` on the next plan; no state migration is required because the broken value was already non-applyable through the resource schema's validator.

# Release 3.5.0

#### resource/coralogix_dashboard

- FEAT: Add support for dashboard `access_policy`.
- FIX: Stop perpetual drift on the `line_chart.stacked_line` attribute when it is omitted from config. The attribute now defaults to `"unspecified"` (matching the sibling `scale_type` / `data_mode_type` pattern), so plans no longer mark it `(known after apply)` on every cycle.
- FIX: Eliminate "Provider produced inconsistent result after apply" on `layout.sections[*].id`, `layout.sections[*].rows[*].id`, and `layout.sections[*].rows[*].widgets[*].id` by marking the `id` attributes `Optional+Computed` so the provider-generated UUID can round-trip on first Create (#505).
- FIX: `layout.sections[*].options.collapsed` now reflects the API value instead of being forced to `null` whenever `description` is unset (typo in flatten nil-guard) (#505).
- FIX: Drop the `Default(0)` and add `UseStateForUnknown()` on the widget `width` attribute so an unset width no longer produces a perpetual `width = 0` drift after every apply. The field is deprecated and ignored by the API; a `DeprecationMessage` now surfaces this to users.

#### resource/coralogix_events2metric

- FIX: `Create` now returns immediately after `resp.Diagnostics.AddError` so a backend rejection no longer poisons state with an empty-ID record (which subsequently resolved server-side to an arbitrary unrelated E2M).

#### resource/coralogix_alert

- FIX: `schedule.active_on` now accepts overnight windows (e.g. `start_time = "22:00"`, `end_time = "08:00"`). The provider was rejecting them with "End time is before start time" because both values get parsed against Go's zero date, making any earlier-clock-time end_time appear "before" start_time. The Coralogix API has no such ordering constraint.
- FIX: `tracing_filter.latency_threshold_ms` no longer drifts to a rounded value after apply. The flatten path was using `big.ParseFloat` with a 10-bit precision argument, which silently rounded values whose mantissa exceeded 10 bits (e.g. `30000` → `30016`, `50000` → `49984`), causing "Provider produced inconsistent result after apply" on v2→v3 migrations. Switched to `strconv.ParseInt` + `big.Float.SetInt64`, matching the pattern already used in this file for `MaxUniqueCountPerGroupByKey` and `TimeframeMs`.
- FIX: Stop injecting `router.id = "router_default"` on the `notification_group.router` API request when the user omits an id from config. Empty `router = {}` now sends an empty-router block (no `id`), so the API performs label-based Global Router matching as documented. Previously the hard-coded default bypassed label-based routing entirely.
- FIX: `notification_group.{group_by_keys, destinations}` now actually clear on update. Removing either attribute from HCL (or the whole `notification_group` block) used to silently re-send the prior state value to the API because both attributes were `Optional+Computed` with `UseStateForUnknown()`. Dropped `Computed` and the plan modifier on both sub-attributes; an explicit empty literal (`group_by_keys = []` or `destinations = []`) is now rejected at plan time with `listvalidator.SizeAtLeast(1)` — omit the attribute or use the router-only form to clear. Re-applies #553, which was accidentally reverted by the recovery force-push on #549.

#### resource/coralogix_quota_allocation_rule_set, data_source/coralogix_quota_allocation_rule_set

- FEAT: Add support for managing and reading account-level quota allocation rule sets.
- FEAT: Support `allocation_type` on quota allocation rules and expose read-only `cx_managed` from the quota allocation data source.
- FIX: Treat delete as successful when the backend clears the singleton quota allocation rule set but returns an error response.

#### resource/coralogix_dashboard

- FIX: Avoid "provider produced inconsistent result after apply" when a `variables[*].definition.multi_select.source.query.query.metrics.label_value` block is configured without `label_filters` (or without `operator.selected_values`) — flatten now returns null for empty backend slices instead of an empty list.

# Release 3.4.2

#### provider

- FIX: When `domain` is an AWS PrivateLink management host (`api.private.<region>.coralogix.com`), dial gRPC on that host instead of `ng-api-grpc.<domain>` so dashboards and other gRPC resources work over PrivateLink.
- FIX: Route SCIM users and groups REST clients to the PrivateLink management host (`https://api.private.<region>.coralogix.com/scim/...`) instead of `ng-api-http.api.private...`.
- CHORE: Bump `coralogix-management-sdk` to latest master.

#### resource/coralogix_integration

- FIX: Support importing integrations when Terraform has not populated dynamic `parameters` state yet.

#### resource/coralogix_slo_v2

- FIX: Adapt SLO create to the renamed SDK request type (`SlosServiceReplaceSloRequest`).

# Release 3.4.1

#### resource/coralogix_api_key

- FIX: Preserve the `value` attribute across Create and refresh so it is available to downstream consumers (e.g. `aws_secretsmanager_secret_version`) on the same apply and does not drift on subsequent plans.

#### resource/coralogix_data_enrichments

- FIX: Multi-type updates no longer cause drift.

#### resource/coralogix_alerts_scheduler

- FIX: `monthly.days` int64 decode.
- DOCS: Update examples and documentation for all-alert suppression.

#### provider

- DOCS: Add Coralogix documentation links to resource and data source descriptions.

# Release 3.4.0

#### resource/coralogix_tco_policies_logs

- FEAT: Add `dpxl_expression` as an alternative to `severities` for matching logs, and `quota_based_priority_override` for dynamic priority reassignment based on daily quota tiers.

#### resource/coralogix_alert

- FEAT: Support permanent Always Active suppression rules.
- FIX: Stop persisting `webhooks_settings` after they are removed from configuration.

#### resource/coralogix_user

- FIX: Treat `user_name` as case-insensitive — backend case normalization (e.g. on SSO login) no longer causes spurious drift or apply errors.

#### resource/coralogix_dashboard

- FIX: Accept `observation_field` as an alternative to `field` in logs aggregation widget configurations.

#### resource/coralogix_parsing_rules

- FIX: Stop `Update` from creating duplicate rule groups.
- FIX: Normalize empty `description` on block rules so it no longer causes spurious drift on re-apply.

#### resource/coralogix_archive_retentions

- FIX: Prevent panic when retentions are sourced from a Terraform variable.

# Release 3.3.0

#### provider

- FEAT: Add support for US3 region

#### resource/coralogix_hosted_dashboard

- FIX: Resolve panic during terraform import

# Release 3.2.0

#### resource/coralogix_recording_rules

- FIX: Name attribute now accepts updates

## data_source/coralogix_webhook

- FIX: Nil pointer dereference panic when empty strings are passed for `id` or `name` attributes

#### resource/coralogix_alert_scheduler

- DOCS: Clarify what_expression field usage

#### resource/coralogix_dashboard

- FEAT: Support dataprime queries for dashboards

#### resource/coralogix_alert

- FIX: Repair 2 provider errors
- FIX: Allow disabling Advanced Notification for webhooks by making notify_on and retriggering_period optional

#### resource/coralogix_connector

- FEAT: Support email and serviceNow connector types

# Release 3.1.1

Fix:
* Don't send `maxUniqueCountPerGroupByKey` when optional field `max_unique_count_per_group_by_key` is not set in `logs_unique_count` alerts. Previously, the provider sent `"0"` causing API `400 Bad Request` errors.

# Release 3.1.0

**Internal:**

* Some more restructuring. Most of the clients are now based on REST APIs. 
* Improved request/response logging using `TF_LOG`

## resource/coralogix_parsing_rules, data_source/coralogix_parsing_rules

- New addition! These will replace `coralogix_rules_group`

## resource/coralogix_rules_group, data_source/coralogix_rules_group

- Deprecated in favor of the new `coralogix_parsing_rules` (Phase out date TBD)

## resource/coralogix_data_enrichments, data_source/coralogix_data_enrichments

- New addition! These will replace `coralogix_enrichment` **and** `coralogix_data_set`

## resource/coralogix_dashboard

- Fix: providing a dashboard folder id will now take precedence over name

## resource/coralogix_api_key

- Feat: Added support for PBAC.

## resource/coralogix_alert

- Feat: Added support for `no_data_policy`.
- Feat: Added support for `ignore_infinity`.
- Feat: Added support for `percentage_of_deviation`.
- Fix: Nil pointer dereference in alert import.

## resource/coralogix_custom_role

- Fix: Make permissions in custom roles case-insensitive

## resource/coralogix_events2metric

- Fix: E2M lucene null results in errors

# Release 3.0.1

## resource/coralogix_global_router

Fix:
- State upgrade issue was resolved

# Release 3.0.0

**Note** From now on, the provider will follow actual semver. 

**Internal:**
* Restructuring
* Some resources use a new backend for sending API requests
* Test race conditions fixed
* A range of smaller fixes across a variety of resources
  
## resource/coralogix_ip_access 
## data_source/coralogix_ip_access

Feat:
* Added!

## resource/coralogix_dashboard

Fix:
* Line Chart now actually supports data prime queries
* A state upgrade bug for v2 schemas that prevented upgrades.

## resource/coralogix_global_router

### Breaking:
* If no ID is provided, the router is now a custom router

Feat:
* Custom routers are now supported. 

## resource/coralogix_team
## data_source/coralogix_team

- Welcome back!

**Note:** Terraform destroy & apply with the same team resource may lead to an error. Contact support if that happens. 

## resource/coralogix_slo_v2

Fix:
- A bug prevented changes to `groups.labels` from the server to be correctly recognized

### Breaking:
- groups.labels is now read-only

## resource/coralogix_tco_policies_logs, resource/coralogix_tco_policies_traces

Fix:
- Enabling/disabling a policy wasn't correctly recognized.

# Release 2.2.3

Re-release

# Release 2.2.2

## resource/coralogix_hosted_dashboard
Fix: 
 * Recreate hosted dashboard when not found in backend 

# Release 2.2.1

## resource/coralogix_dashboard
Fix: 
 * Data Prime query was not recognized by model

# Release 2.2.0

## resource/coralogix_dashboard

Feat:
* Support for Gauge Threshold labels added
  
## resource/coralogix_alert
Change: Field `webhooks_settings.notify_on` changed from optional to mandatory.

## resource/coralogix_team
## data_source/coralogix_team

- Fully removed

## resource/coralogix_slo_v2

Feature: 
- activated the resource/data source

# Release 2.1.2

## resource/coralogix_dashboard

Fix: 
* Incorrect mapping for gauge widget units in dashboards, actually
* Incorrect mapping for layout color options in dashboards.

# Release 2.1.1

## provider

Fix:
* Fixed environment alias mapping to correctly handle both shorthand and longhand environment names (e.g., AP1/APAC1, EU1/EUROPE1, US1/USA1)

## resource/coralogix_slo_v2

Docs:
* Enhanced field documentation for some attributes

## resource/coralogix_dashboard

Fix: 
* Incorrect mapping for gauge widget units in dashboards 

* Incorrect mapping for gauge widget units in dashboards 

# Release 2.1.0

## data_source/coralogix_slo

- Deprecation notice

## resource/coralogix_slo

- Deprecation notice

## data_source/coralogix_slo_v2

Feature: 
- added new SLO type independent of APM

## resource/coralogix_slo_v2

Feature: 
- added new SLO type independent of APM

## resource/data_set

- Deprecation notice

## data_source/data_set

- Deprecation notice

## resource/coralogix_dashboard

Breaking: time_frame property of the Hexagon widget moved into the query for consistency with others

Feature: 
* time_frame is now supported by all widgets
* dataprime query type has been added to line charts
* gauge now has the "decimal" and "display series name" properties
* Stacked line is now available in line charts

Fix:
* JSON import won't fail on unknown keys
* resolve "Value Conversion Error" during variable generation with `selected_values`
* resolve "Inconsistent Result Error" in `promql_query_type`

## data_source/coralogix_dashboard_folder

Feature:
* Import by `name` is now available

## resource/coralogix_alert

Breaking: `output_schema_id` was renamed to `payload_id` for users of notification center alerts

Fix:
* fixing type conversion for `alert_type` using `foreach`
* setting the rule's priority to the alert's priority if not set.

## resource/coralogix_team

- Deprecation notice

# Release 2.0.20
## resource/coralogix_alert
Feature: adding support for dynamic duration format for metric alerts time-window (`of_the_last`).

# Release 2.0.19

## resource/coralogix_preset
Bug Fix:
changing `config_overrides.*.payload_type` to Computed (in addition to Optional) - Will be computed if not set.

# Release 2.0.18

## New resources and data-sources ()
* [coralogix_connector](docs/resources/connector.md) 
* [coralogix_global_router](docs/resources/global_router.md)
* [coralogix_preset](docs/resources/preset.md).

## resource/coralogix_alert
Feature:  adding support for `notification_group.destinations` 

## data_source/coralogix_custom_role 
Feature: adding support for import by name.

# Release 2.0.17

## resource/coralogix_dashboard

Fix: Allow for dashboard JSON to set folder

Docs: Update to reflect JSON incompatibility

# Release 2.0.16

## resource/coralogix_grafana_folder

Fix:
* Fixed 412 error for updating coralogix_grafana_folder

## resource/coralogix_dashboard

Feature: 
* allow to specify folder when creating a dashboard from json

## resource/coralogix_alert

Update:
* coralogix_alert `priority` is now optional

## General

Making CORALOGIX_ENV case-insensitive

# Release 2.0.15

## data-source/coralogix_group

Feature:
* Added support for searching by group `display_name`

## resource/coralogix_group_attachment

Feature:
* New resource for attaching users to groups

## resource/coralogix_alert

Fix:
* Alert overrides were not updated when top level property changed

# Release 2.0.14

Re-Release of 2.0.13 for the TF registry

# Release 2.0.13

## resource/coralogix_alert

Fix:
* Time zone math
* Default alert overrides are not automatically P5

## resource/coralogix_rules_groups

Feature: 
* Custom name for when loading a rule group set from yaml file

Internal:
* Fixed environment variable reading for old providers
* Docs updates

# Release 2.0.12

Internal:
* Updated SDK version
* Docs updates

# Release 2.0.11

Internal:
* Version constant update

# Release 2.0.10

## resource/coralogix_rules_groups

Fix: 
* Severities lookup

# Release 2.0.9

## resource/coralogix_recording_rules

Fix: 
* Recording rules attributes
* Remove validation for RuleGroupSet length

## resource/coralogix_archive_logs

Fix: 
* Invalid empty region

## resource/**

Fix:
* Replace when resource isn't found

# Release 2.0.8

## resource/coralogix_dashboard_folder

Fix:

* Do not fail on dashboards folder creation if the remote state differs

## resource/coralgoix_dashboard

Feature: 
* Hexagon Dashboard widget

Fix: 
* Added aggregation for spans in line charts

## resource/coralogix_slo

Fix: 
* SLO threshold operator issue

## resource/coralogix_alert

Feat:
* Custom_evaluation_delay

# Release 2.0.7

### resource/coralogix_alert

Fix:

* Add PhantomMode field

### resource/coralogix_integration

Fix:

* Add support for lists

# Release 2.0.6

### resource/coralogix_dashboard

Fix:

* Add promqlQueryType field to dashboard

# Release 2.0.5

Fix:

* Bumped SDK to 1.1.1

# Release 2.0.4

Fix:

* Fixed env parsing

# Release 2.0.3
### resource/coralogix_scope
* Fixed scope update

# Release 2.0.2
### resource/coralogix_scope
* Update scopes in place instead of creating new ones on update

# Release 2.0.1
### resource/coralogix_slo
* Various SLO fixes

# Release 2.0.0

The provider is now based on the Coralogix Management SDK with the latest APIs. This fixes a variety of issues and should be mostly transparent to the user. 

Breaking Changes:

#### resource/coralogix_alert

Revamped the structure of alerts in general. Please consult the guide v1-v2-migration-guide on how to migrate.

# Release 1.18.16

Feature:

* Add analytics header to requests

# Release 1.18.15

Fix:

* SLO issue when using variables

# Release 1.18.14

Fix:

* Fixed geo_ip enrichments

# Release 1.18.13

New features:

* added low severity alerts

# Release 1.18.12

Fix: 

* coralogix_integration with sensitive data didn't work
* coralogix_integration with additional default parameters didn't work
* documentation examples are now automatically generated

New Features

New Features:

* new endpoint: `[AP3, APAC3]`.

### resource/coralogix_dashboard 

* Support for auto generated IDs added

DEVELOPERS:

* go version was update to 1.23.x

# Release 1.18.7

New Features:

### data-source/coralogix_webhook
* Added support for searching by webhook name.

# Release 1.18.6

New Features:

### resource/coralogix_rules_group
* added support for `text` option for `json_extract` rule type.

# Release 1.18.5

Fix: 

### resource/coralogix_webhook
* Replaced depracated MS Teams webhook with MS Teams Workflow Webhook.

# Release 1.18.4

Fix: 

#### resource/coralogix_integration
* improved error messages for invalid parameters before creating 

### resource/coralogix_webhook
* Replaced depracated MS Teams webhook with MS Teams Workflow Webhook.

### resource/coralogix_alert
* removed regex validation from search query

New Features:

* endpoints can now specified in an abbreviated fashion: `[AP1, AP2, EU1, EU2, US1, US2]`.

# Release 1.18.3

**defunct**

# Release 1.18.2

Fix: Duplicate GRPC extension crash (actually)

# Release 1.18.1

Fix: Duplicate GRPC extension crash

# Release 1.18.0

New Features:
#### resource/coralogix_integration
* added integration support

#### resource/coralogix_sli
* removed, use `coralogix_slo` instead

#### resource/coralogix_traces_policy
* removed, use `coralogix_traces_policies` instead

#### resource/coralogix_logs_policy
* removed, use `coralogix_logs_policies` instead

# Release 1.17

New Features:
#### resource/coralogix_scope
* added Scope support

#### resource/coralogix_group
* added support for associated scopes

# Release 1.16.4
Bug fixing:
#### resource/coralogix_dashboard
* changing `pie_chart` and `horizontal_bar_chart` `query.logs.group_names` to Optional.

# Release 1.16.3
New Features:
#### resource/coralogix_dashboard
* added support for more than one `section`.
* added support for `query` option in `multi_select` variables.

# Release 1.16.2

New Features:
#### resource/coralogix_api_key
* added support for `Organisation_Id` owners.

#### resource/coralogix_dashboard
* added support for section options 

Bug fixing:
#### resource/coralogix_api_key
* HTTP 403 responses will now be displaying the actual error message

Various documentation fixes

Deprecation: `coralogix_sli` deprecated in favor of `coralogix_slo`

# Release 1.16.1
New Features:
#### resource/coralogix_alert
* adding `more_than_or_equal_usual` and `less_than_or_equal_usual` conditions to `metric.promql` alert.

# Release 1.16.0
Breaking Changes:
#### resource/coralogix_api_key
* Roles are replaced by "Presets" and "Permission" keys. Read more [here](https://coralogix.com/docs/api-keys/).

Various documentation upgrades

# Release 1.15.1
New Features:
#### resource/coralogix_alert
* adding `5Min` to `time_window` options for `unique_count` condition.

# Release 1.15.0
Breaking Changes:
#### resource/coralogix_alert
* `group_by` needs to be set instead of `group_by_keys` in case of `more_than_usual` condition.
* `time_window` was added for `more_than_usual` condition.

# Release 1.14.1
New Features:
#### resource/coralogix_dashboard
* adding units for `line_chart` query_definitions.

# Release 1.14.0
Breaking Changes:
#### coralogix_tco_policy_logs and coralogix_tco_policy_traces 
* Resources and Data Sources were deprecated. Use [coralogix_tco_policies_logs](https://github.com/coralogix/terraform-provider-coralogix/tree/master/docs/resources/tco_policies_logs.md) and [coralogix_tco_policies_traces](https://github.com/coralogix/terraform-provider-coralogix/tree/master/docs/resources/tco_policies_traces.md) instead.

Bug fixing:
#### resource/coralogix_dashboard
* fixing [issue](https://github.com/coralogix/terraform-provider-coralogix/issues/224).

# Release 1.13.6
Bug fixing:
#### resource/coralogix_dashboard
* replace in a case of not_found error in `coralogix_dashboard` resource.
* adding validations.

# Release 1.13.5
Bug fixing:
#### resource/coralogix_events2metric
* fixing conversion of `buckets` from `float32` to `float64`.

# Release 1.13.4
Breaking Changes:
* `org_key` and `CORALOGIX_ORG_KEY` were removed from the provider configuration. use `api_key` and `CORALOGIX_API_KEY` instead.

# Release 1.13.3
New Features:
#### resource/coralogix_webhook
* adding `attachments` to `slack` webhook type [attachments](docs/resources/webhook.md#nested-schema-for-slackattachments). fixing [issue](https://github.com/coralogix/terraform-provider-coralogix/issues/219).

# Release 1.13.2
Bug fixing:
#### resource/coralogix_alert
* fixing [runtime error: invalid memory address or nil pointer dereference](https://github.com/coralogix/terraform-provider-coralogix/issues/212).

# Release 1.13.1
Bug fixing:
#### resource/coralogix_dashboard
* adding schema upgrade v1 to v2 (for `annotations.source.metrics` field).

# Release 1.13.0
Breaking Changes:
#### resource/coralogix_dashboard
* `annotations.source.metric` was changed to `annotations.source.metrics`.

Bug fixing:
#### resource/coralogix_dashboard
* fixing [inconsistent result for color_scheme](https://github.com/coralogix/terraform-provider-coralogix/issues/217).

New Features:
#### resource/coralogix_dashboard
* adding `data_mode` for data_table widget.
* adding `logs` and `spans` options for `annotations.source`.
* adding `auto_refresh` for dashboard.

# Release 1.12.1
Bug fixing:
#### resource/coralogix_slo
* fixing `threshold_symbol_type` bug in ac ase of `greater_or_equal` and add `less_or_equal` option.

# Release 1.12.0
Breaking Changes:
#### resource/coralogix_sli
* `filters` was changed from `TypeList` to `TypeSet`.

# Release 1.11.13
Breaking Changes:
#### resource/coralogix_team and resource/coralogix_moving_quota
* `coralogix_moving_quota` was removed, and the `coralogix_team` resource was changed to support setting of daily-quota.

# Release 1.11.12
New Features:
#### resource/coralogix_dashboards_folder
* Adding support for `parent_id`.

# Release 1.11.11
Breaking Changes:
#### resource/coralogix_user, resource/coralogix_group and resource/coralogix_custom_role
* `team_id` was removed. managed by (team's) api-key with the right permissions.

Bug fixing:
#### resource/coralogix_events2metric
* fixing `buckets` type-conversion bug (from float32 to float64).
#### resource/coralogix_dashboard
* fixing `time_frame.relative.duration` flattening bug when set to `seconds:0`.

# Release 1.11.10
New Features:
#### resource/coralogix_custom_role
* Adding `coralogix_custom_role` [resource](https://github.com/coralogix/terraform-provider-coralogix/tree/master/docs/resources/custom_role.md) and [data-source](https://github.com/coralogix/terraform-provider-coralogix/tree/master/docs/data-sources/custom_role.md).

# Release 1.11.9
New Features:
#### resource/coralogix_user
* Adding `coralogix_user` [resource](https://github.com/coralogix/terraform-provider-coralogix/tree/master/docs/resources/user.md) and [data-source](https://github.com/coralogix/terraform-provider-coralogix/tree/master/docs/data-sources/user.md).
#### resource/coralogix_group
* Adding `coralogix_user_group` [resource](https://github.com/coralogix/terraform-provider-coralogix/tree/master/docs/resources/group.md) and [data-source](https://github.com/coralogix/terraform-provider-coralogix/tree/master/docs/data-sources/group.md).

# Release 1.11.8
New Features:
#### resource/coralogix_api_key
* Adding `coralogix_api_key` [resource](https://github.com/coralogix/terraform-provider-coralogix/tree/master/docs/resources/api_key.md) and [data-source](https://github.com/coralogix/terraform-provider-coralogix/tree/master/docs/data-sources/api_key.md).

# Release 1.11.7
Bug fixing:
#### resource/coralogix_dashboard
* fixing flatten of `json_content` field bug.

# Release 1.11.6
Bug fixing:
#### resource/coralogix_dashboard
* fixing DataTableSpansAggregationModel parsing bug.

# Release 1.11.5
Bug fixing:
#### resource/coralogix_slo
* fixing log messages and flattening update-response into schema.

# Release 1.11.4
New Features:
#### resource/coralogix_dashboards_folder
* Adding support for `coralogix_dashboards_folder` [resource](https://github.com/coralogix/terraform-provider-coralogix/tree/master/docs/resources/dashboards_folder.md) and [data-source](https://github.com/coralogix/terraform-provider-coralogix/tree/master/docs/data-sources/dashboards_folder.md).
#### resource/coralogix_dashboard
* Adding support for `folder`, `annotations` fields.
* Adding support for `data_prime` for `bar_chart`, `data_table` and `pie_chart` widgets.
* adding validation for `env` field.

# Release 1.11.3
Bug fixing:
* adding validation for `env` field.

# Release 1.11.1
New Features:
#### resource/coralogix_webhook
* Adding support for `event_bridge` webhook type.

Bug fixing:
#### resource/coralogix_team
* fixing log message when for permission denied error.

# Release 1.11.0
Breaking Changes:
#### resource/coralogix_alert
* `show_in_insights` was removed. use `incident_settings` or notification's `notify_on` and `retriggering_period_minutes` instead.
* exactly one of `incident_settings` or all of  `notifications_group.*.notification.*.` `notify_on` and `retriggering_period_minutes` must be set.

New Features:
#### resource/coralogix_alert
* Adding support for `metric.0.promql.0.condition.0.less_than_usual`.

Bug fixing:
* avoiding calling moving quota endpoint when moving quota is not needed.
* fixing `coralogix_alerts_scheduler` terraform lose track over the resource when `coralogix_alerts_scheduler` is change externally.

# Release 1.10.11
New Features:
#### resource/coralogix_slo 
* Adding support for `coralogix_slo` [resource](https://github.com/coralogix/terraform-provider-coralogix/tree/master/docs/resources/slo.md) and [data-source](https://github.com/coralogix/terraform-provider-coralogix/tree/master/docs/data-sources/slo.md).

# Release 1.10.10
New Features:
#### resource/coralogix_team
* Adding support for `coralogix_team` [resource](https://github.com/coralogix/terraform-provider-coralogix/tree/master/docs/resources/team.md)
### resource/coralogix_moving_quota
* Adding support for `coralogix_moving_quota` [resource](https://github.com/coralogix/terraform-provider-coralogix/tree/master/docs/resources/moving_quota.md)

# Release 1.10.9
New Features:
#### resource/coralogix_alerts_scheduler
* Adding support for `coralogix_alerts_scheduler` [resource](https://github.com/coralogix/terraform-provider-coralogix/tree/master/docs/resources/alerts_scheduler.md) and [data-source](https://github.com/coralogix/terraform-provider-coralogix/tree/master/docs/data-sources/alerts_scheduler.md).

# Release 1.10.7
New Features:
#### resource/coralogix_archive_logs
* Adding support for `coralogix_archive_logs` [resource](https://github.com/coralogix/terraform-provider-coralogix/tree/master/docs/resources/archive_logs.md) and [data-source](https://github.com/coralogix/terraform-provider-coralogix/tree/master/docs/data-sources/archive_logs.md).
* Adding support for `coralogix_archive_metrics` [resource](https://github.com/coralogix/terraform-provider-coralogix/tree/master/docs/resources/archive_metrics.md) and [data-source](https://github.com/coralogix/terraform-provider-coralogix/tree/master/docs/data-sources/archive_metrics.md).

# Release 1.10.6
New Features:
#### resource/coralogix_archive_retentions
* Adding support for `coralogix_archive_retentions` [resource](https://github.com/coralogix/terraform-provider-coralogix/tree/master/docs/resources/archive_retentions.md) and [data-source](https://github.com/coralogix/terraform-provider-coralogix/tree/master/docs/data-sources/archive_retentions.md).

# Release 1.10.4
Breaking Changes:
#### resource/coralogix_tco_policy_overrides
* the resource was deprecated and removed.

# Release 1.10.0
Breaking Changes:
#### resource/coralogix_recording_rules_groups_set
* `group` was changed to `groups` and from `TypeSet` to `SetNestedAttribute`. e.g. - `group { }` => `groups = [{ }]`.
* `group.rule` was changed to `groups.rules` and from `TypeList` to `ListNestedAttribute`. e.g. - `rule { }` => `rules = [{ }]`.
* this version contains a [State Upgrader](https://developer.hashicorp.com/terraform/plugin/framework/migrating/resources/state-upgrade#framework). It will upgrade the state to the new schema. Please make sure to back up your state before upgrading.

# Release 1.9.0
Breaking Changes:
#### resource/coralogix_webhook
* All webhook types changed from `TypeList` to `SingleNestedAttribute` e.g. - `slack { }` => `slack = { }`.
* Linkage between webhook and alert was changed from webhook's `id` to webhook's `external_id`. e.g.- `integration_id = coralogix_webhook.slack_webhook.id` => `integration_id = coralogix_webhook.slack_webhook.external_id`

# Release 1.8.11
New Features:
#### resource/coralogix_dashboard
* Adding support for `markdown` and `horizonal_bar_chart` widgets.
* Adding support for `color_scheme` and `sort_by` for `bar_chart`.

# Release 1.8.10
New Features:
#### resource/coralogix_dashboard
* Adding limitation for `layout.sections` length (will support few sections in the future).
* is_visible is true by default (for all is_visible fields).
* Removing `gauge.query.logs/spans.aggregation` from schema.

# Release 1.8.6
New Features:
#### resource/coralogix_alert
* Adding support for `flow.group_by`.

# Release 1.8.0
Breaking Changes:
#### resource/coralogix_dashboard
* schemas where changed to support the new dashboard widgets and more convenient schema.

# Release 1.7.0
Breaking Changes:
#### resource/coralogix_tco_policy was changed to coralogix_tco_policy_logs and contains the next changes:
* `subsystem_name` was changed to `subsystems` and have different structure e.g. - 
`subsystem_name {
  is    = true
  rules = ["mobile", "web"]
  }` => `subsystems = {
  rule_type = "is"
  names = ["mobile", "web"]
  }`
* `application_name` was changed to `applications` and have different structure e.g. - `application_name {
  starts_with = true
  rule        = "prod"
  }` => `applications = {
  rule_type = "starts_with"
  names        = ["prod"]
  }`

**Please note** - this version contains a [State Upgrader](https://developer.hashicorp.com/terraform/plugin/framework/migrating/resources/state-upgrade#framework). It will upgrade the state to the new schema. Please make sure to back up your state before upgrading.
(for upgrading the schemas the resource names have to be change manually to coralogix_tco_policy_logs before upgrading)

FEATURES:

#### resource/coralogix_tco_policy_traces
* new resource - _coralogix_tco_policy_traces_

DEVELOPERS:
#### resource/coralogix_tco_policy
* using grpc endpoint instead of the REST endpoint.
* moved to `plugin-framework`.

# Release 1.6.5

INTERNAL CHANGES:
#### resource/coralogix_tco_policy
* `tco_policy` and `tco_policy_override` endpoints were changed.

# Release 1.6.4

Breaking Changes:

#### resource/coralogix_alert

* `ratio` and `time_relative`'s `condition`'s `ignore_infinity` conflicts with `condition`'s `less_than`.

BUG FIXING:

#### resource/coralogix_tco_policy

* Fixing - getting panic on creation errors.

# Release 1.6.3

DEVELOPERS:

#### resource/coralogix_actions

* Resource and Data Source were moved to plugin-framework.

# Release 1.6.2

FEATURES:

#### resource/coralogix_tco_policy

* Adding support for `archive_retention_id`.

# Release 1.6.1

FEATURES:

#### resource/coralogix_alert

* Adding support for `more_than_usual` condition for `metric.promql` alert.

# Release 1.6.0

BREAKING CHANGES:

#### resource/coralogix_events2metric

**Please note** - this version contains
a [State Upgrader](https://developer.hashicorp.com/terraform/plugin/framework/migrating/resources/state-upgrade#framework)
. It will upgrade the state to the new schema. Please make sure to back up your state before upgrading.

* `logs_query` type was changed from `Block List, Max: 1` to `Attributes`.
* `spans_query` type was changed from `Block List, Max: 1` to `Attributes`.
* `metric_fields` type was changed from `Block Set` to `Attributes Map`, and `metric_fields`'s `target_base_metric_name`
  was changed to the map's key. e.g. - `metric_fields {target_base_metric_name = "metric_name" ...}`
  => `metric_fields = {"metric_name" = {...}}`.
* `metric_fields`'s `aggregations` type was changed from `Block List, Max: 1` to `Attributes`.
* All `aggregations`'s fields (`avg`, `count`, `histogram`, `max`, `min`, `samples`, `sum`) types where changed
  from `Block List, Max: 1` `Attributes`.
* `metric_labels` type was changed from `Block Set` to `Attributes Map`, and `metric_labels`'s `target_label_name` was
  changed to the map's key. e.g. - `metric_labels {target_label_name = "label_name" ...}`
  => `metric_labels = {"label_name" = {...}}`.

BUG FIXING:

#### resource/coralogix_events2metric

* Fixing
  - [`aggregations` cannot be updated after creation](https://github.com/coralogix/terraform-provider-coralogix/issues/115)
  .

# Release 1.5.9

BUG FIXING:

#### resource/coralogix_alert

* Fixing - tracing alert with `tracing.tag_filter` and `tracing.applications`/`tracing.services`/`tracing.services`
  filters doesn't work for 'equal' operator.

FEATURES:

#### resource/coralogix_alert

* Adding support for 'notEquals' operator for `tracing.tag_filter` and `tracing.applications`/`tracing.services`
  /`tracing.services` filters.

# Release 1.5.8

BREAKING CHANGES:

#### resource/coralogix_dashboard

* for all the new line chart widgets - `query`, `series_name_template`, `series_count_limit`, `unit` and `scale_type`
  fields were deprecated. They will be part of `query_definition` now.
* all lists of objects names' 's' suffix was removed (e.g. - `widgets` => `widget`).

# Release 1.5.7

BUG FIXING:

#### resource/alert

* Fixing - received an error when updating promql alert condition from less_than to more_than

# Release 1.5.6

#### resource/tco_policy

*
Fixing [TF doesn't detect manually deleted resources](https://coralogix-dev.slack.com/archives/C04CV0JG36H/p1683820712917899)

# Release 1.5.5

BREAKING CHANGES:

#### resource/recording_rules_group

* Deprecated, and replaced with [recording_rules_groups_set](./docs/resources/recording_rules_groups_set.md) .

# Release 1.5.4

FEATURES:

* Adding [tco_policy_override](docs/resources/tco_policy_override.md) resource and data source.

# Release 1.5.3

BREAKING CHANGES:

#### resource/tco_policy

* `severities` is now required.
* `order` is now required.

BUG FIXING:

#### resource/tco_policy

*
Fixing [TF doesn't detect manually deleted resources](https://coralogix-dev.slack.com/archives/C04CV0JG36H/p1683820712917899)
*
Fixing [Order of policies can't be manged by TF](https://coralogix-dev.slack.com/archives/C04CV0JG36H/p1681995853325159)

FEATURES:

* Adding [Custom Domain option](docs/index.md#private-domains)

DEVELOPERS:

* go version was update to 1.20.x

# Release 1.5.2

FEATURES:

#### resource/events2metric

* Adding [aggregations](docs/resources/events2metric.md#nested-schema-for-metric_fieldsaggregations) option
  to `metric_fields`.

# Release 1.5.0

BREAKING CHANGES:

#### resource/events2metric (~~logs2metric~~)

* resource and data-source name _logs2metric_ was changed to _events2metric_ and contains `logs_query` and `span_query`
  option.

# Release 1.4.4

BREAKING CHANGES:

#### resource/alert

* `notifications_group.group_by_fields` was changed from _TypeSet_ (doesn't keep order of declaration) to _TypeList_ (
  keeps order of declaration). This change can cause to diffs in state.

# Release 1.4.0

BREAKING CHANGES:

#### resource/alert

* `meta_labels` was changed to key-value map. (e.g.
  - `meta_labels {key = "alert_type" value = "security"} meta_labels {key = "security_severity" value = "high"}`
  => `meta_labels = {alert_type = "security" security_severity = "high" }`).
  ([example-usage](docs/resources/alert.md#standard-alert)).
* `scheduling.time_frames` was changed to `time_frame`.
* `standard.occurrences_threshold` and `tracing.occurrences_threshold` were changed to `threshold`.
* `ratio.queries_ratio` was changed to `ratio_threshold`.
* `notification` was changed to list of `notifications_group` and have entire different
  schema ([nested-schema-for-notifications](docs/resources/alert.md#nested-schema-for-notifications_group)).
* `notification.ignore_infinity` was moved to `ratio.condition.ignore_infinity`
  and `time_relative.condition.ignore_infinity`.
* `notification.notify_every_min` was changed to `notifications_group.notification.retriggering_period_minutes`.
* `notification.on_trigger_and_resolved` (boolean) was changed to `notifications_group.notification.notify_on` (string).
* `notification.recipients.webhook_id` replaced with `notifications_group.notification.integration_id` and should
  contain the integration's (webhook's) id instead of the integration's name.
* flow-alert's (`flow`) schema was fixed. Any earlier version contained wrong schema of
  flow-alert. ([nested-schema-for-flow](docs/resources/alert.md#nested-schema-for-flow)).
* `tracing.field_filters` was removed, and `tracing.applications`, `tracing.applications` and `tracing.services` were
  added instead.
* `tracing.tag_filters` was changed to `tracing.tag_filter` and contains only `field` and `values`.
* `tracing.tag_filter.values`, `tracing.applications`, `tracing.applications` and `tracing.services` have the same
  format as the other alerts' filters. ([example-usage](docs/resources/alert.md#tracing-alert)).
* `tracing.latency_threshold_ms` was changed to `latency_threshold_milliseconds`.

# Release 1.3.31

BREAKING CHANGES:

#### resource/alert

* `categories` ,`classes`, `computers`, `ip_addresses`, `methods` and `search_query` are not supported
  filters for tracing alert, Therefore they were deleted from the tracing-alert scheme.
* `applications`,`severities` and `subsystems` filters have currently different format in
  tracing-alert (`field_filters`),
  Therefore they were deleted from the tracing-alert scheme.

# Release 1.3.29

BREAKING CHANGES:

#### resource/alert

* `alert_severity` was changed to `severity`.
* `manage_undetected_values.disable_triggering_on_undetected_values` was omitted.
  Instead, it's possible to set `manage_undetected_values.enable_triggering_on_undetected_values = false`
  (`manage_undetected_values.auto_retire_ratio` is not allowed in that case).

# Release 1.3.27

BREAKING CHANGES:

#### resource/alert

* `webhook_ids` was changed to `webhooks`.

# Release 1.3.0

BREAKING CHANGES:

#### provider

* `url` was deleted. Instead, added `env` which defines the Coralogix environment. Also, can be set by environment
  variable `CORALOGIX_ENV` instead. Can be one of the following - `[APAC1, APAC2, EUROPE1, EUROPE2, USA1]`.
* `timeout` was deleted. Will be defined by a different timeout for each resource (internally).

#### resource/rule

* The resource `rule` was deleted. Use `rule_group` with single inner `rule` instead.

#### resource/coralogix_rules_group

* `enabled` changed to `active`.
* `rule_matcher` was deleted and `severity`, `applicationName` and `subsystemName` were moved out to previous level as
  separated lists of `severities`, `applications` and `subsystems`.
* `rules` was deleted and replaced by `rule_subgroups` (every `rule-subgroup` is list of `rule`s with 'or' (||)
  operation between).
* `rules.*.group` was deleted and replaced by `rule_subgroups.*.rules`.
* `rules.*.group.*.type` was deleted. Instead, every `rule` inside `rules` (`rule_subgroups.*.rules.*`) can be one of
    - `[parse, block, json_extract, replace, extract_timestamp, remove_fields, json_stringify, extract]`.
* All the other parameters inside `rules.*.group.*` were moved to the specific rule type schemas
  inside `rule_subgroups.*.rules.*`. Any specific rule type schemas contain only its relevant fields.

#### resource/alert

* `severity` changed to `alert_severity` and can be one of the following - `[Info, Warning, Critical, Error]`.
* `type` was removed. Instead, every alert must contain exactly one of
    - `[standard, ratio, new_value, unique_count, time_relative, metric, tracing, flow]`.
* `schedule` changed to `scheduling`.
* `schedule.*.days` changed to `scheduling.*.days_enabled` and can be one of the following
    - `[Monday, Tuesday, Wednesday, Thursday, Friday, Saturday, Sunday]`.
* `schedule.*.start` changed to `scheduling.*.start_time`.
* `schedule.*.end` changed to `scheduling.*.end_time`.
* All the other parameters inside `alert` were moved to the specific alert type schemas inside `alert`. Any specific
  alert type schemas contain only their relevant fields.

FEATURES:

* **New Resource:** `logs2metric`

IMPROVEMENTS:

#### provider

* `api_key` can be declared as environment variable `CORALOGIX_API_KEY` instead of to terraform configs.
* Add Acceptance Tests.
* Added retrying mechanism.

#### resource/coralogix_rules_group

* Add Acceptance Tests.
* Moved to Coralogix grpc endpoint.

#### resource/alert

* Add Acceptance Tests.
* Moved to Coralogix grpc endpoint.
