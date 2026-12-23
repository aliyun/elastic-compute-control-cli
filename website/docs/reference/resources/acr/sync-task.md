---
generated: true
generated_by: "website/scripts/gen-reference.mjs"
generated_command: "make build && npm --prefix website run gen:reference"
title: acr sync-task
sidebar_label: sync-task
description: "Manage ACR Enterprise Edition image synchronization task execution records (manual or rule-triggered create, get, list, cancel)"
---

# acr sync-task

Manage ACR Enterprise Edition image synchronization task execution records (manual or rule-triggered create, get, list, cancel)

Run `ecctl acr sync-task <action> -h` for usage, or `ecctl schema acr.sync-task.<action> --full` for the complete, agent-readable spec of every parameter and behavior.

## create

```bash
ecctl acr sync-task create [flags]
```

Create an image sync task manually or by a manual sync rule, wait for a terminal state, and read the task back

- Kind: `mutation` · Risk: medium
- Synchronous: waits for `settled` (waiter `settled`, timeout `900s`); use `--no-wait` to skip.

| API | When called | Purpose |
|---|---|---|
| `CreateRepoSyncTask` | When `--rule` is not specified. | Perform the resource operation. |
| `GetRepoSyncTask` | When `--rule` is not specified and `--no-wait` is not specified. | Poll until the resource reaches the target state. (repeated) |
| `CreateRepoSyncTaskByRule` | When `--rule` is specified. | Perform the resource operation. |
| `GetRepoSyncTask` | When `--rule` is specified and `--no-wait` is not specified. | Poll until the resource reaches the target state. (repeated) |
| `GetRepoSyncTask` | When `--no-wait` is not specified. | Read the resource view. |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | source ACR Enterprise Edition instance ID (InstanceId) |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--repository` | string | ✓ | source image repository ID (RepoId) |
| `--tag` | string | ✓ | source image tag to synchronize (Tag) |
| `--override` | boolean |  | force overwrite an existing target image (Override); sent only when explicitly set |
| `--priority` | integer |  | execution priority 1-5 (Priority; server default 3; out-of-range values are rejected by the server) |
| `--rule` | string |  | manual sync rule ID (SyncRuleId; prefix crsr-); when set the task is created by rule |
| `--target-instance` | string |  | target instance ID (TargetInstanceId) |
| `--target-namespace` | string |  | target namespace name (TargetNamespace) |
| `--target-region` | string |  | target instance region (TargetRegionId; public cloud region) |
| `--target-repo` | string |  | target repository name (TargetRepoName) |
| `--target-tag` | string |  | target image tag (TargetTag) |
| `--target-user-id` | string |  | target instance owner account UID for cross-account sync (TargetUserId; passed through) |

## get

```bash
ecctl acr sync-task get <id> [flags]
```

Get an image sync task

- Kind: `read` · Risk: low

| API | When called | Purpose |
|---|---|---|
| `GetRepoSyncTask` | Every time the command runs. | Read the resource view. |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | source ACR Enterprise Edition instance ID (InstanceId) |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--fields` | string |  | comma-separated resource fields to include |

## list

```bash
ecctl acr sync-task list [flags]
```

List image sync tasks of a source instance

- Kind: `read` · Risk: low

| API | When called | Purpose |
|---|---|---|
| `ListRepoSyncTask` | Every time the command runs. | Read the resource view. |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | source ACR Enterprise Edition instance ID (InstanceId) |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--fields` | string |  | comma-separated resource fields to include |
| `--filter` | key_value |  | filter expression key=value (namespace, repo, tag, sync-record) |
| `--limit` | integer |  | maximum sync tasks to return (default: `100`) |
| `--page` | integer |  | results page to return (default: `1`) |

## cancel

```bash
ecctl acr sync-task cancel <id> [flags]
```

Cancel an image sync task, wait for CANCELED, and read the task back

- Kind: `mutation` · Risk: medium
- Synchronous: waits for `CANCELED` (waiter `canceled`, timeout `300s`); use `--no-wait` to skip.

| API | When called | Purpose |
|---|---|---|
| `CancelRepoSyncTask` | Every time the command runs. | Perform the resource operation. |
| `GetRepoSyncTask` | When `--no-wait` is not specified. | Poll until the resource reaches the target state. (repeated) |
| `GetRepoSyncTask` | When `--no-wait` is not specified. | Return the final resource view. (cached; no additional request) |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | source ACR Enterprise Edition instance ID (InstanceId) |
| `--region` | string | ✓ | Alibaba Cloud region |
