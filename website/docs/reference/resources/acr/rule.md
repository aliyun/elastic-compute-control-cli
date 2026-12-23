---
generated: true
generated_by: "website/scripts/gen-reference.mjs"
generated_command: "make build && npm --prefix website run gen:reference"
title: acr rule
sidebar_label: rule
description: "Manage ACR Enterprise Edition rules (repository build and webhook trigger; instance scan, delivery chain, artifact subscription, artifact lifecycle, image sync, and storage domain routing) selected by --rule-type"
---

# acr rule

Manage ACR Enterprise Edition rules (repository build and webhook trigger; instance scan, delivery chain, artifact subscription, artifact lifecycle, image sync, and storage domain routing) selected by --rule-type

Run `ecctl acr rule <action> -h` for usage, or `ecctl schema acr.rule.<action> --full` for the complete, agent-readable spec of every parameter and behavior.

## create

```bash
ecctl acr rule create [flags]
```

Create a rule of the selected --rule-type

- Kind: `mutation` · Risk: medium

| API | When called | Purpose |
|---|---|---|
| `CreateRepoBuildRule` | When `--rule-type` equals `build`. | Perform the resource operation. |
| `CreateRepoTrigger` | When `--rule-type` equals `trigger`. | Perform the resource operation. |
| `CreateScanRule` | When `--rule-type` equals `scan`. | Perform the resource operation. |
| `CreateChain` | When `--rule-type` equals `chain`. | Perform the resource operation. |
| `CreateArtifactSubscriptionRule` | When `--rule-type` equals `subscription`. | Perform the resource operation. |
| `CreateArtifactLifecycleRule` | When `--rule-type` equals `lifecycle`. | Perform the resource operation. |
| `CreateRepoSyncRule` | When `--rule-type` equals `sync`. | Perform the resource operation. |
| `CreateStorageDomainRoutingRule` | When `--rule-type` equals `storage-domain-routing`. | Perform the resource operation. |
| `GetScanRule` | When `--rule-type` equals `scan`. | Read the resource view. |
| `GetChain` | When `--rule-type` equals `chain`. | Read the resource view. |
| `GetArtifactSubscriptionRule` | When `--rule-type` equals `subscription`. | Read the resource view. |
| `GetArtifactLifecycleRule` | When `--rule-type` equals `lifecycle`. | Read the resource view. |
| `GetStorageDomainRoutingRule` | When `--rule-type` equals `storage-domain-routing`. | Read the resource view. |
| `ListRepoBuildRule` | When (`--rule-type` equals `build` or `--rule-type` equals `trigger` or `--rule-type` equals `sync`) and `--rule-type` equals `build`. | Read back the created build rule by exact BuildRuleId match across pages. (repeated) |
| `ListRepoTrigger` | When (`--rule-type` equals `build` or `--rule-type` equals `trigger` or `--rule-type` equals `sync`) and `--rule-type` equals `trigger`. | Read back the created trigger by exact TriggerId match. (repeated) |
| `ListRepoSyncRule` | When (`--rule-type` equals `build` or `--rule-type` equals `trigger` or `--rule-type` equals `sync`) and `--rule-type` equals `sync`. | Read back the created sync rule by exact SyncRuleId match across pages. (repeated) |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | ACR Enterprise Edition instance ID (InstanceId; the source instance for sync rules) |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--rule-type` | string | ✓ | rule type to operate on |
| `--accelerate` | boolean |  | whether to use the accelerated subscription link (public preview) |
| `--auto` | boolean |  | whether the lifecycle rule runs automatically on a schedule |
| `--build-args` | string |  | build argument key=value (repeatable, up to 20) |
| `--chain-config` | string |  | delivery chain configuration as a JSON string (passed through without per-node modeling) |
| `--description` | string |  | delivery chain description |
| `--dockerfile-location` | string |  | build context directory of the Dockerfile |
| `--dockerfile-name` | string |  | Dockerfile name |
| `--enable-delete-tag` | boolean |  | enable lifecycle tag cleanup (mutually exclusive with enable_delete_untagged_manifest) |
| `--enable-delete-untagged-manifest` | boolean |  | enable untagged manifest cleanup (mutually exclusive with enable_delete_tag) |
| `--image-tag` | string |  | target image tag produced by the build |
| `--link-id` | string |  | custom sync link ID |
| `--namespace` | string |  | namespace name (chain RepoNamespaceName / subscription, lifecycle, sync NamespaceName) |
| `--namespace-filter` | string |  | sync source namespace filter (only effective for INSTANCE scope) |
| `--namespaces` | string_array |  | namespaces the scan rule applies to (JSON array) |
| `--override` | boolean |  | whether subscribed images override existing images |
| `--platform` | string_array |  | subscribed image platforms (for example linux/amd64) |
| `--platforms` | string |  | target build image platform (repeatable) |
| `--priority` | integer |  | sync rule priority (1-5, cloud default 3) |
| `--push-name` | string |  | branch or tag name that triggers the build (supports regular expressions) |
| `--push-type` | string |  | source push type that triggers the build |
| `--repo` | string |  | repository name (RepoName) |
| `--repo-filter` | string |  | sync source repository filter (effective for INSTANCE/NAMESPACE scope) |
| `--repo-names` | string_array |  | repositories the scan rule applies to (JSON array) |
| `--repo-tag-filter-pattern` | string |  | scan rule repository tag filter pattern |
| `--repository` | string |  | image repository ID (RepoId; required for build and trigger rules only) |
| `--retention-tag-count` | integer |  | number of latest tags to retain (required when enable_delete_tag is true) |
| `--route` | object |  | storage domain routing entry to create (repeatable --route; inline key=value, JSON object, or @file); the natural key is (endpoint_type, instance_domain) |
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
| `--trigger-name` | string |  | webhook trigger name |
| `--trigger-tag` | string |  | tag match expression whose shape follows trigger-type (TAG_LIST JSON array string, TAG_REG_EXP regular expression, ALL empty) |
| `--trigger-type` | string |  | trigger match type (trigger ALL/TAG_LIST/TAG_REG_EXP) or scan trigger mode (scan MANUAL/AUTO); the enum follows --rule-type |
| `--trigger-url` | string |  | webhook callback URL (sensitive value) |

## update

```bash
ecctl acr rule update <id> [flags]
```

Update a rule of the selected --rule-type (sync rules cannot be updated; delete and recreate instead; storage-domain-routing reads current routes first and preserves unspecified entries from that preflight snapshot; the full route table is replaced non-atomically, so concurrent updates may overwrite each other — serialize updates to the same rule across CLI, console, and automation)

- Kind: `mutation` · Risk: medium

| API | When called | Purpose |
|---|---|---|
| `UpdateRepoBuildRule` | When `--rule-type` equals `build`. | Perform the resource operation. |
| `UpdateRepoTrigger` | When `--rule-type` equals `trigger`. | Perform the resource operation. |
| `UpdateScanRule` | When `--rule-type` equals `scan`. | Perform the resource operation. |
| `GetChain` | When `--rule-type` equals `chain`. | Read the existing chain so omitted fields are preserved during the full-replace update. |
| `UpdateChain` | When `--rule-type` equals `chain`. | Perform the resource operation. |
| `UpdateArtifactSubscriptionRule` | When `--rule-type` equals `subscription`. | Perform the resource operation. |
| `UpdateArtifactLifecycleRule` | When `--rule-type` equals `lifecycle`. | Perform the resource operation. |
| `GetStorageDomainRoutingRule` | When `--rule-type` equals `storage-domain-routing`. | Read the current routes before applying the requested + and - route changes. |
| `UpdateStorageDomainRoutingRule` | When `--rule-type` equals `storage-domain-routing`. | Perform the resource operation. |
| `GetScanRule` | When `--rule-type` equals `scan`. | Read the resource view. |
| `GetChain` | When `--rule-type` equals `chain`. | Read the resource view. |
| `GetArtifactSubscriptionRule` | When `--rule-type` equals `subscription`. | Read the resource view. |
| `GetArtifactLifecycleRule` | When `--rule-type` equals `lifecycle`. | Read the resource view. |
| `GetStorageDomainRoutingRule` | When `--rule-type` equals `storage-domain-routing`. | Read the resource view. |
| `ListRepoBuildRule` | When (`--rule-type` equals `build` or `--rule-type` equals `trigger` or `--rule-type` equals `sync`) and `--rule-type` equals `build`. | Read back the updated build rule by exact BuildRuleId match across pages. (repeated) |
| `ListRepoTrigger` | When (`--rule-type` equals `build` or `--rule-type` equals `trigger` or `--rule-type` equals `sync`) and `--rule-type` equals `trigger`. | Read back the updated trigger by exact TriggerId match. (repeated) |
| `ListRepoSyncRule` | When (`--rule-type` equals `build` or `--rule-type` equals `trigger` or `--rule-type` equals `sync`) and `--rule-type` equals `sync`. | Read back the updated sync rule by exact SyncRuleId match across pages. (repeated) |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | ACR Enterprise Edition instance ID (InstanceId; the source instance for sync rules) |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--rule-type` | string | ✓ | rule type to operate on |
| `--accelerate` | boolean |  | whether to use the accelerated subscription link (public preview) |
| `--auto` | boolean |  | whether the lifecycle rule runs automatically on a schedule |
| `--build-args` | string |  | build argument key=value (repeatable, up to 20) |
| `--chain-config` | string |  | delivery chain configuration as a JSON string (passed through without per-node modeling) |
| `--description` | string |  | delivery chain description |
| `--dockerfile-location` | string |  | build context directory of the Dockerfile |
| `--dockerfile-name` | string |  | Dockerfile name |
| `--enable-delete-tag` | boolean |  | enable lifecycle tag cleanup (mutually exclusive with enable_delete_untagged_manifest) |
| `--enable-delete-untagged-manifest` | boolean |  | enable untagged manifest cleanup (mutually exclusive with enable_delete_tag) |
| `--image-tag` | string |  | target image tag produced by the build |
| `--link-id` | string |  | custom sync link ID |
| `--namespace` | string |  | namespace name (chain RepoNamespaceName / subscription, lifecycle, sync NamespaceName) |
| `--namespace-filter` | string |  | sync source namespace filter (only effective for INSTANCE scope) |
| `--namespaces` | string_array |  | namespaces the scan rule applies to (JSON array) |
| `--override` | boolean |  | whether subscribed images override existing images |
| `--platform` | string_array |  | subscribed image platforms (for example linux/amd64) |
| `--platforms` | string |  | target build image platform (repeatable) |
| `--priority` | integer |  | sync rule priority (1-5, cloud default 3) |
| `--push-name` | string |  | branch or tag name that triggers the build (supports regular expressions) |
| `--push-type` | string |  | source push type that triggers the build |
| `--repo` | string |  | repository name (RepoName) |
| `--repo-filter` | string |  | sync source repository filter (effective for INSTANCE/NAMESPACE scope) |
| `--repo-names` | string_array |  | repositories the scan rule applies to (JSON array) |
| `--repo-tag-filter-pattern` | string |  | scan rule repository tag filter pattern |
| `--repository` | string |  | image repository ID (RepoId; required for build and trigger rules only) |
| `--retention-tag-count` | integer |  | number of latest tags to retain (required when enable_delete_tag is true) |
| `--route` | string |  | storage domain routing change (repeatable --route); + upserts an entry with endpoint-type, instance-domain and storage-domain, - removes the entry identified by endpoint-type and instance-domain; unspecified entries are preserved from the preflight read snapshot, and the full route table is replaced non-atomically (concurrent updates may overwrite each other; serialize updates to the same rule) |
| `--rule-name` | string |  | rule name (scan RuleName / chain Name / sync SyncRuleName) |
| `--scan-scope` | string |  | scan rule scope |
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
| `--trigger-name` | string |  | webhook trigger name |
| `--trigger-tag` | string |  | tag match expression whose shape follows trigger-type (TAG_LIST JSON array string, TAG_REG_EXP regular expression, ALL empty) |
| `--trigger-type` | string |  | trigger match type (trigger ALL/TAG_LIST/TAG_REG_EXP) or scan trigger mode (scan MANUAL/AUTO); the enum follows --rule-type |
| `--trigger-url` | string |  | webhook callback URL (sensitive value) |

## delete

```bash
ecctl acr rule delete <id> [flags]
```

Delete a rule of the selected --rule-type and wait until it is absent

- Kind: `mutation` · Risk: high
- Synchronous: waits for `absent` (waiter `scan_absent_after_delete`, timeout `300s`); use `--no-wait` to skip.

| API | When called | Purpose |
|---|---|---|
| `DeleteRepoBuildRule` | When `--rule-type` equals `build`. | Perform the resource operation. |
| `DeleteRepoTrigger` | When `--rule-type` equals `trigger`. | Perform the resource operation. |
| `DeleteScanRule` | When `--rule-type` equals `scan`. | Perform the resource operation. |
| `DeleteChain` | When `--rule-type` equals `chain`. | Perform the resource operation. |
| `DeleteArtifactSubscriptionRule` | When `--rule-type` equals `subscription`. | Perform the resource operation. |
| `DeleteArtifactLifecycleRule` | When `--rule-type` equals `lifecycle`. | Perform the resource operation. |
| `DeleteRepoSyncRule` | When `--rule-type` equals `sync`. | Perform the resource operation. |
| `DeleteStorageDomainRoutingRule` | When `--rule-type` equals `storage-domain-routing`. | Perform the resource operation. |
| `GetScanRule` | When `--rule-type` equals `scan` and `--no-wait` is not specified. | Poll until the resource reaches the target state. (repeated) |
| `GetChain` | When `--rule-type` equals `chain` and `--no-wait` is not specified. | Poll until the resource reaches the target state. (repeated) |
| `GetArtifactSubscriptionRule` | When `--rule-type` equals `subscription` and `--no-wait` is not specified. | Poll until the resource reaches the target state. (repeated) |
| `GetArtifactLifecycleRule` | When `--rule-type` equals `lifecycle` and `--no-wait` is not specified. | Poll until the resource reaches the target state. (repeated) |
| `GetStorageDomainRoutingRule` | When `--rule-type` equals `storage-domain-routing` and `--no-wait` is not specified. | Poll until the resource reaches the target state. (repeated) |
| `ListRepoBuildRule` | When (`--rule-type` equals `build` or `--rule-type` equals `trigger` or `--rule-type` equals `sync`) and `--no-wait` is not specified and `--rule-type` equals `build`. | Wait until the build rule is absent by exact BuildRuleId match across pages. (repeated) |
| `ListRepoTrigger` | When (`--rule-type` equals `build` or `--rule-type` equals `trigger` or `--rule-type` equals `sync`) and `--no-wait` is not specified and `--rule-type` equals `trigger`. | Wait until the trigger is absent by exact TriggerId match. (repeated) |
| `ListRepoSyncRule` | When (`--rule-type` equals `build` or `--rule-type` equals `trigger` or `--rule-type` equals `sync`) and `--no-wait` is not specified and `--rule-type` equals `sync`. | Wait until the sync rule is absent by exact SyncRuleId match across pages. (repeated) |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | ACR Enterprise Edition instance ID (InstanceId; the source instance for sync rules) |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--rule-type` | string | ✓ | rule type to operate on |
| `--repository` | string |  | image repository ID (RepoId; required for build and trigger rules only) |

## get

```bash
ecctl acr rule get <id> [flags]
```

Get a rule of the selected --rule-type (storage-domain-routing accepts an omitted rule ID to read the instance-level routes)

- Kind: `read` · Risk: low

| API | When called | Purpose |
|---|---|---|
| `GetScanRule` | When `--rule-type` equals `scan`. | Read the resource view. |
| `GetChain` | When `--rule-type` equals `chain`. | Read the resource view. |
| `GetArtifactSubscriptionRule` | When `--rule-type` equals `subscription`. | Read the resource view. |
| `GetArtifactLifecycleRule` | When `--rule-type` equals `lifecycle`. | Read the resource view. |
| `GetStorageDomainRoutingRule` | When `--rule-type` equals `storage-domain-routing`. | Read the resource view. |
| `ListRepoBuildRule` | When (`--rule-type` equals `build` or `--rule-type` equals `trigger` or `--rule-type` equals `sync`) and `--rule-type` equals `build`. | Find the build rule by exact BuildRuleId match across pages within the repository. (repeated) |
| `ListRepoTrigger` | When (`--rule-type` equals `build` or `--rule-type` equals `trigger` or `--rule-type` equals `sync`) and `--rule-type` equals `trigger`. | Find the trigger by exact TriggerId match within the repository. (repeated) |
| `ListRepoSyncRule` | When (`--rule-type` equals `build` or `--rule-type` equals `trigger` or `--rule-type` equals `sync`) and `--rule-type` equals `sync`. | Find the sync rule by exact SyncRuleId match across pages within the source instance. (repeated) |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | ACR Enterprise Edition instance ID (InstanceId; the source instance for sync rules) |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--rule-type` | string | ✓ | rule type to operate on |
| `--fields` | string |  | comma-separated resource fields to include |
| `--repository` | string |  | image repository ID (RepoId; required for build and trigger rules only) |

## list

```bash
ecctl acr rule list [flags]
```

List rules of the selected --rule-type (storage-domain-routing has no list API; use get instead)

- Kind: `read` · Risk: low

| API | When called | Purpose |
|---|---|---|
| `ListRepoBuildRule` | When `--rule-type` equals `build`. | Read the resource view. |
| `ListRepoTrigger` | When `--rule-type` equals `trigger`. | Read the resource view. |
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
| `--limit` | integer |  | maximum rules to return per page (paginated rule types only) (default: `100`) |
| `--page` | integer |  | results page to return (paginated rule types only) (default: `1`) |
| `--repository` | string |  | image repository ID (RepoId; required for build and trigger rules only) |
