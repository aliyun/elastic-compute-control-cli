---
generated: true
generated_by: "website/scripts/gen-reference.mjs"
generated_command: "make build && npm --prefix website run gen:reference"
title: acr instance rule
sidebar_label: instance rule
description: "Manage ACR Enterprise Edition instance rules (scan, delivery chain, artifact subscription, artifact lifecycle, and image sync) selected by --rule-type"
---

# acr instance rule

Manage ACR Enterprise Edition instance rules (scan, delivery chain, artifact subscription, artifact lifecycle, and image sync) selected by --rule-type

Run `ecctl acr instance rule <action> -h` for usage, or `ecctl schema acr.instance.rule.<action> --full` for the complete, agent-readable spec of every parameter and behavior.

## create

```bash
ecctl acr instance rule create [flags]
```

Create an instance rule of the selected --rule-type

- Kind: `mutation` · Risk: medium

| API | When called | Purpose |
|---|---|---|
| `CreateScanRule` | When `--rule-type` equals `scan`. | Perform the resource operation. |
| `GetScanRule` | When `--rule-type` equals `scan`. | Read the resource view. |
| `CreateChain` | When `--rule-type` equals `chain`. | Perform the resource operation. |
| `GetChain` | When `--rule-type` equals `chain`. | Read the resource view. |
| `CreateArtifactSubscriptionRule` | When `--rule-type` equals `subscription`. | Perform the resource operation. |
| `GetArtifactSubscriptionRule` | When `--rule-type` equals `subscription`. | Read the resource view. |
| `CreateArtifactLifecycleRule` | When `--rule-type` equals `lifecycle`. | Perform the resource operation. |
| `GetArtifactLifecycleRule` | When `--rule-type` equals `lifecycle`. | Read the resource view. |
| `CreateRepoSyncRule` | When `--rule-type` equals `sync`. | Perform the resource operation. |
| `ListRepoSyncRule` | When `--rule-type` equals `sync`. | Page through source-instance sync rules to locate the exact SyncRuleId before reading or deleting it. |
| `ListRepoSyncRule` | When `--rule-type` equals `sync`. | Perform the resource operation. |
| `ListRepoSyncRule` | When `--rule-type` equals `sync`. | Read the resource view. |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | ACR Enterprise Edition instance ID (InstanceId; the source instance for sync rules) |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--rule-type` | string | ✓ | rule type to operate on |
| `--accelerate` | boolean |  | whether to use the accelerated subscription link (public preview) |
| `--auto` | boolean |  | whether the lifecycle rule runs automatically on a schedule |
| `--chain-config` | string |  | delivery chain configuration as a JSON string (passed through without per-node modeling) |
| `--description` | string |  | delivery chain description |
| `--enable-delete-tag` | boolean |  | enable lifecycle tag cleanup (mutually exclusive with enable_delete_untagged_manifest) |
| `--enable-delete-untagged-manifest` | boolean |  | enable untagged manifest cleanup (mutually exclusive with enable_delete_tag) |
| `--link-id` | string |  | custom sync link ID |
| `--namespace` | string |  | namespace name (chain RepoNamespaceName / subscription, lifecycle, sync NamespaceName) |
| `--namespace-filter` | string |  | sync source namespace filter (only effective for INSTANCE scope) |
| `--namespaces` | string_array |  | namespaces the scan rule applies to (JSON array) |
| `--override` | boolean |  | whether subscribed images override existing images |
| `--platform` | string_array |  | subscribed image platforms (for example linux/amd64) |
| `--priority` | integer |  | sync rule priority (1-5, cloud default 3) |
| `--repo` | string |  | repository name (RepoName) |
| `--repo-filter` | string |  | sync source repository filter (effective for INSTANCE/NAMESPACE scope) |
| `--repo-names` | string_array |  | repositories the scan rule applies to (JSON array) |
| `--repo-tag-filter-pattern` | string |  | scan rule repository tag filter pattern |
| `--retention-tag-count` | integer |  | number of latest tags to retain |
| `--rule-name` | string |  | rule name (scan RuleName / chain Name / sync SyncRuleName) |
| `--scan-scope` | string |  | scan rule scope |
| `--scan-type` | string |  | scan rule type (cloud default VUL; not modifiable via update) |
| `--schedule-time` | string |  | lifecycle automatic execution schedule (required when auto is true) |
| `--scope` | string |  | artifact lifecycle cleanup scope |
| `--scope-exclude` | string_array |  | repositories excluded from delivery chain execution |
| `--source-namespace` | string |  | artifact subscription source namespace (cloud default library for DOCKER_HUB; required for other providers) |
| `--source-provider` | string |  | artifact subscription source provider |
| `--source-repo` | string |  | artifact subscription source repository name |
| `--sync-scope` | string |  | sync rule scope |
| `--sync-trigger` | string |  | sync trigger mode; only forwarded when explicitly given, omitted to preserve server semantics |
| `--tag-count` | integer |  | number of latest tags to subscribe (used together with tag_regexp) |
| `--tag-filter` | string |  | sync tag filter regular expression |
| `--tag-list` | string_array |  | explicit tags to subscribe (at most 10; mutually exclusive with tag_regexp/tag_count) |
| `--tag-regexp` | string |  | tag regular expression (subscription/lifecycle TagRegexp) |
| `--target-instance` | string |  | sync target instance ID |
| `--target-namespace` | string |  | sync target namespace name |
| `--target-region` | string |  | sync target region ID |
| `--target-repo` | string |  | sync target repository name |
| `--target-user-id` | string |  | sync target account ID (required for cross-account sync) |
| `--trigger-type` | string |  | scan trigger type |

## update

```bash
ecctl acr instance rule update <id> [flags]
```

Update an instance rule of the selected --rule-type (sync rules cannot be updated; delete and recreate instead)

- Kind: `mutation` · Risk: medium

| API | When called | Purpose |
|---|---|---|
| `UpdateScanRule` | When `--rule-type` equals `scan`. | Perform the resource operation. |
| `GetScanRule` | When `--rule-type` equals `scan`. | Read the resource view. |
| `GetChain` | When `--rule-type` equals `chain`. | Read the existing chain so omitted fields are preserved during the full-replace update. |
| `UpdateChain` | When `--rule-type` equals `chain`. | Perform the resource operation. |
| `GetChain` | When `--rule-type` equals `chain`. | Read the resource view. |
| `UpdateArtifactSubscriptionRule` | When `--rule-type` equals `subscription`. | Perform the resource operation. |
| `GetArtifactSubscriptionRule` | When `--rule-type` equals `subscription`. | Read the resource view. |
| `UpdateArtifactLifecycleRule` | When `--rule-type` equals `lifecycle`. | Perform the resource operation. |
| `GetArtifactLifecycleRule` | When `--rule-type` equals `lifecycle`. | Read the resource view. |
| `ListRepoSyncRule` | When `--rule-type` equals `sync`. | Perform the resource operation. |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | ACR Enterprise Edition instance ID (InstanceId; the source instance for sync rules) |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--rule-type` | string | ✓ | rule type to operate on |
| `--accelerate` | boolean |  | whether to use the accelerated subscription link (public preview) |
| `--auto` | boolean |  | whether the lifecycle rule runs automatically on a schedule |
| `--chain-config` | string |  | delivery chain configuration as a JSON string (passed through without per-node modeling) |
| `--description` | string |  | delivery chain description |
| `--enable-delete-tag` | boolean |  | enable lifecycle tag cleanup (mutually exclusive with enable_delete_untagged_manifest) |
| `--enable-delete-untagged-manifest` | boolean |  | enable untagged manifest cleanup (mutually exclusive with enable_delete_tag) |
| `--link-id` | string |  | custom sync link ID |
| `--namespace` | string |  | namespace name (chain RepoNamespaceName / subscription, lifecycle, sync NamespaceName) |
| `--namespace-filter` | string |  | sync source namespace filter (only effective for INSTANCE scope) |
| `--namespaces` | string_array |  | namespaces the scan rule applies to (JSON array) |
| `--override` | boolean |  | whether subscribed images override existing images |
| `--platform` | string_array |  | subscribed image platforms (for example linux/amd64) |
| `--priority` | integer |  | sync rule priority (1-5, cloud default 3) |
| `--repo` | string |  | repository name (RepoName) |
| `--repo-filter` | string |  | sync source repository filter (effective for INSTANCE/NAMESPACE scope) |
| `--repo-names` | string_array |  | repositories the scan rule applies to (JSON array) |
| `--repo-tag-filter-pattern` | string |  | scan rule repository tag filter pattern |
| `--retention-tag-count` | integer |  | number of latest tags to retain |
| `--rule-name` | string |  | rule name (scan RuleName / chain Name / sync SyncRuleName) |
| `--scan-scope` | string |  | scan rule scope |
| `--scan-type` | string |  | scan rule type (cloud default VUL; not modifiable via update) |
| `--schedule-time` | string |  | lifecycle automatic execution schedule (required when auto is true) |
| `--scope` | string |  | artifact lifecycle cleanup scope |
| `--scope-exclude` | string_array |  | repositories excluded from delivery chain execution |
| `--source-namespace` | string |  | artifact subscription source namespace (cloud default library for DOCKER_HUB; required for other providers) |
| `--source-provider` | string |  | artifact subscription source provider |
| `--source-repo` | string |  | artifact subscription source repository name |
| `--sync-scope` | string |  | sync rule scope |
| `--sync-trigger` | string |  | sync trigger mode; only forwarded when explicitly given, omitted to preserve server semantics |
| `--tag-count` | integer |  | number of latest tags to subscribe (used together with tag_regexp) |
| `--tag-filter` | string |  | sync tag filter regular expression |
| `--tag-list` | string_array |  | explicit tags to subscribe (at most 10; mutually exclusive with tag_regexp/tag_count) |
| `--tag-regexp` | string |  | tag regular expression (subscription/lifecycle TagRegexp) |
| `--target-instance` | string |  | sync target instance ID |
| `--target-namespace` | string |  | sync target namespace name |
| `--target-region` | string |  | sync target region ID |
| `--target-repo` | string |  | sync target repository name |
| `--target-user-id` | string |  | sync target account ID (required for cross-account sync) |
| `--trigger-type` | string |  | scan trigger type |

## delete

```bash
ecctl acr instance rule delete <id> [flags]
```

Delete an instance rule of the selected --rule-type and wait until it is absent

- Kind: `mutation` · Risk: high
- Synchronous: waits for `absent` (waiter `scan_absent_after_delete`, timeout `300s`); use `--no-wait` to skip.

| API | When called | Purpose |
|---|---|---|
| `ListRepoSyncRule` | When `--rule-type` equals `sync` and `--no-wait` is not specified. | Page through source-instance sync rules to locate the exact SyncRuleId before reading or deleting it. |
| `ListRepoSyncRule` | When `--rule-type` equals `sync` and `--no-wait` is not specified. | Perform the resource operation. |
| `DeleteScanRule` | When `--rule-type` equals `scan`. | Perform the resource operation. |
| `DeleteChain` | When `--rule-type` equals `chain`. | Perform the resource operation. |
| `DeleteArtifactSubscriptionRule` | When `--rule-type` equals `subscription`. | Perform the resource operation. |
| `DeleteArtifactLifecycleRule` | When `--rule-type` equals `lifecycle`. | Perform the resource operation. |
| `DeleteRepoSyncRule` | When `--rule-type` equals `sync`. | Perform the resource operation. |
| `GetScanRule` | When `--rule-type` equals `scan` and `--no-wait` is not specified. | Poll until the resource reaches the target state. (repeated) |
| `GetChain` | When `--rule-type` equals `chain` and `--no-wait` is not specified. | Poll until the resource reaches the target state. (repeated) |
| `GetArtifactSubscriptionRule` | When `--rule-type` equals `subscription` and `--no-wait` is not specified. | Poll until the resource reaches the target state. (repeated) |
| `GetArtifactLifecycleRule` | When `--rule-type` equals `lifecycle` and `--no-wait` is not specified. | Poll until the resource reaches the target state. (repeated) |
| `ListRepoSyncRule` | When `--rule-type` equals `sync` and `--no-wait` is not specified. | Poll until the resource reaches the target state. (repeated) |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | ACR Enterprise Edition instance ID (InstanceId; the source instance for sync rules) |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--rule-type` | string | ✓ | rule type to operate on |

## get

```bash
ecctl acr instance rule get <id> [flags]
```

Get an instance rule of the selected --rule-type

- Kind: `mutation` · Risk: medium

| API | When called | Purpose |
|---|---|---|
| `GetScanRule` | When `--rule-type` equals `scan`. | Read the resource view. |
| `GetChain` | When `--rule-type` equals `chain`. | Read the resource view. |
| `GetArtifactSubscriptionRule` | When `--rule-type` equals `subscription`. | Read the resource view. |
| `GetArtifactLifecycleRule` | When `--rule-type` equals `lifecycle`. | Read the resource view. |
| `ListRepoSyncRule` | When `--rule-type` equals `sync`. | Page through source-instance sync rules to locate the exact SyncRuleId before reading or deleting it. |
| `ListRepoSyncRule` | When `--rule-type` equals `sync`. | Perform the resource operation. |
| `ListRepoSyncRule` | When `--rule-type` equals `sync`. | Read the resource view. |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | ACR Enterprise Edition instance ID (InstanceId; the source instance for sync rules) |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--rule-type` | string | ✓ | rule type to operate on |
| `--fields` | string |  | comma-separated resource fields to include |

## list

```bash
ecctl acr instance rule list [flags]
```

List instance rules of the selected --rule-type

- Kind: `mutation` · Risk: medium

| API | When called | Purpose |
|---|---|---|
| `ListScanRule` | When `--rule-type` does not equal `scan` and `--scan-type` is specified or `--rule-type` does not equal `lifecycle` and `--enable-delete-tag` is specified or `--rule-type` does not equal `sync` and `--target-instance` is specified or `--rule-type` does not equal `sync` and `--target-region` is specified or `--rule-type` does not equal `chain` and `--rule-type` does not equal `sync` and `--namespace` is specified or `--rule-type` does not equal `chain` and `--rule-type` does not equal `sync` and `--repo` is specified. | Perform the resource operation. |
| `ListScanRule` | When `--rule-type` equals `scan`. | Read the resource view. |
| `ListChain` | When `--rule-type` equals `chain`. | Read the resource view. |
| `ListArtifactSubscriptionRule` | When `--rule-type` equals `subscription`. | Read the resource view. |
| `ListArtifactLifecycleRule` | When `--rule-type` equals `lifecycle`. | Read the resource view. |
| `ListRepoSyncRule` | When `--rule-type` equals `sync`. | Read the resource view. |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | ACR Enterprise Edition instance ID (InstanceId; the source instance for sync rules) |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--rule-type` | string | ✓ | rule type to operate on |
| `--fields` | string |  | comma-separated resource fields to include |
| `--filter` | key_value |  | filter expression key=value |
| `--limit` | integer |  | maximum rules to return (default: `100`) |
| `--page` | integer |  | results page to return (default: `1`) |
