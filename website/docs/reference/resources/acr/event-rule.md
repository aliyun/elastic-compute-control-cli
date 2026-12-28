---
generated: true
generated_by: "website/scripts/gen-reference.mjs"
generated_command: "make build && npm --prefix website run gen:reference"
title: acr event-rule
sidebar_label: event-rule
description: "Manage event center notification rules of an ACR Enterprise Edition instance by instance and RuleId (list rule summaries, derived get, update event type/scope/channel/config, delete, and attach event history)"
---

# acr event-rule

Manage event center notification rules of an ACR Enterprise Edition instance by instance and RuleId (list rule summaries, derived get, update event type/scope/channel/config, delete, and attach event history)

Run `ecctl acr event-rule <action> -h` for usage, or `ecctl schema acr.event-rule.<action> --full` for the complete, agent-readable spec of every parameter and behavior.

## update

```bash
ecctl acr event-rule update <id> [flags]
```

Update an event notification rule's name/event type/scope/channel/config, then read back its id and name

- Kind: `mutation` · Risk: medium
- Synchronous: waits for `present` (waiter `present_after_update`, timeout `300s`); use `--no-wait` to skip.

| API | When called | Purpose |
|---|---|---|
| `UpdateEventCenterRule` | Every time the command runs. | Perform the resource operation. |
| `ListEventCenterRuleName` | When `--no-wait` is not specified. | Poll until the resource reaches the target state. (repeated) |
| `ListEventCenterRuleName` | When `--no-wait` is not specified. | Read back the updated rule's id and name by exact RuleId match; the list API returns no other rule fields. (repeated) |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | ACR Enterprise Edition instance ID (InstanceId) |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--event-channel` | string |  | event channel (EventChannel); the only documented value is EVENT_BRIDGE |
| `--event-config` | string |  | event notification configuration as a JSON string (EventConfig); the top level must be a JSON object (null, arrays, and scalars are rejected) and notifyMethod must be http/https/dingding when present |
| `--event-scope` | string |  | event scope (EventScope); the API defaults to INSTANCE |
| `--event-type` | string |  | event type (EventType) |
| `--namespaces` | string |  | namespaces where the rule takes effect (Namespaces, JSON array; required for NAMESPACE/REPO scope) |
| `--repo-names` | string |  | repository names where the rule takes effect (RepoNames, JSON array; required for REPO scope) |
| `--repo-tag-filter-pattern` | string |  | repository tag filter regular expression (RepoTagFilterPattern) |
| `--rule-name` | string |  | rule name (RuleName) |

## delete

```bash
ecctl acr event-rule delete <id> [flags]
```

Delete the ACR rule only by default. Use --cleanup-eventbridge with a verified snapshot to remove the paired rule too. Joint cleanup verifies the fingerprint and then deletes the EventBridge rule by name; these are separate, non-atomic calls and the server offers no conditional delete. Only clean up this run's exclusive dedicated paired rule, with no concurrent edits, recreation, or name reuse (console, CLI, or automation) until joint cleanup is confirmed.

- Kind: `mutation` · Risk: high
- Synchronous: waits for `absent` (waiter `absent_after_delete`, timeout `300s`); use `--no-wait` to skip.

| API | When called | Purpose |
|---|---|---|
| `ListEventCenterRuleName` | When the preceding step did not produce `acr_already_absent` and `--force` does not equal `true`. | Confirm the event rule exists by exact RuleId match before deleting it without --force. |
| `DeleteEventCenterRule` | When the preceding step did not produce `acr_already_absent`. | Perform the resource operation. |
| `ListEventCenterRuleName` | When `--no-wait` is not specified. | Wait until the event rule is absent by exact RuleId match. (repeated) |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | ACR Enterprise Edition instance ID (InstanceId) |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--cleanup-eventbridge` | boolean |  | Also delete the verified EventBridge rule. Requires its original name and pre-update fingerprint. Incompatible with --no-wait and --force. Fingerprint verification and delete-by-name are not atomic: DeleteRule has no conditional-delete parameter, so a same-name replacement after the last check cannot be excluded. Use only this run's exclusive dedicated paired rule, with no concurrent edits, recreation, or name reuse (console, CLI, or automation) until joint cleanup is confirmed. |
| `--eventbridge-fingerprint` | string |  | Original pairing fingerprint from get --with-eventbridge |
| `--eventbridge-rule-name` | string |  | Original default bus rule name recorded before any ACR rename |
| `--force` | boolean |  | skip the CLI existence preflight and let the delete API decide the result (default: `false`) |

## get

```bash
ecctl acr event-rule get <id> [flags]
```

Get an event notification rule by exact RuleId match (derived from the rule list); --with-records attaches the rule's event history and is required for non-default --page/--limit

- Kind: `read` · Risk: low

| API | When called | Purpose |
|---|---|---|
| `ListEventCenterRuleName` | Every time the command runs. | Find the event rule by exact RuleId match within the instance. (repeated) |
| `ListEventCenterRecord` | When `--with-records` is specified. | Read the resource view. |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | ACR Enterprise Edition instance ID (InstanceId) |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--fields` | string |  | comma-separated resource fields to include |
| `--limit` | integer |  | maximum event history records to return per page; on get, non-default values require --with-records and are rejected otherwise (default: `100`) |
| `--page` | integer |  | event history results page to return; on get, non-default values require --with-records and are rejected otherwise (default: `1`) |
| `--with-eventbridge` | boolean |  | Verify the original same-name rule on the default bus before renaming. Return its fingerprint without target secrets. Requires a pinned account. |
| `--with-records` | boolean |  | attach the rule's event history to the get view |

## list

```bash
ecctl acr event-rule list [flags]
```

List event notification rule summaries, or event history records with --records; --filter is only valid with --records

- Kind: `read` · Risk: low

| API | When called | Purpose |
|---|---|---|
| `ListEventCenterRecord` | When `--records` is specified. | Read the resource view. |
| `ListEventCenterRuleName` | When `--records` is not specified. | Read the resource view. |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | ACR Enterprise Edition instance ID (InstanceId) |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--fields` | string |  | comma-separated resource fields to include |
| `--filter` | key_value |  | filter expression key=value for event history (event-type/rule-id/repo-namespace/repo); only valid with --records and rejected in rule-summary mode |
| `--limit` | integer |  | maximum event history records to return per page; on get, non-default values require --with-records and are rejected otherwise (default: `100`) |
| `--page` | integer |  | event history results page to return; on get, non-default values require --with-records and are rejected otherwise (default: `1`) |
| `--records` | boolean |  | list event history records instead of rule summaries |
