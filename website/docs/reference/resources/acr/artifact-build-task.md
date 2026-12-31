---
generated: true
generated_by: "website/scripts/gen-reference.mjs"
generated_command: "make build && npm --prefix website run gen:reference"
title: acr artifact-build-task
sidebar_label: artifact-build-task
description: "Query details and build logs of accelerated artifact build tasks (ArtifactBuildTask) in an ACR Enterprise Edition instance and cancel a task; distinct from accelerated image build rules (BuildRuleId) and repository source build records (BuildRecordId)"
---

# acr artifact-build-task

Query details and build logs of accelerated artifact build tasks (ArtifactBuildTask) in an ACR Enterprise Edition instance and cancel a task; distinct from accelerated image build rules (BuildRuleId) and repository source build records (BuildRecordId)

Run `ecctl acr artifact-build-task <action> -h` for usage, or `ecctl schema acr.artifact-build-task.<action> --full` for the complete, agent-readable spec of every parameter and behavior.

## get

```bash
ecctl acr artifact-build-task get <build-task-id> [flags]
```

Get an accelerated image build task

- Kind: `read` · Risk: low

| API | When called | Purpose |
|---|---|---|
| `GetArtifactBuildTask` | Every time the command runs. | Read the resource view. |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | ACR Enterprise Edition instance ID (InstanceId) |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--fields` | string |  | comma-separated resource fields to include |

## cancel

```bash
ecctl acr artifact-build-task cancel <build-task-id> [flags]
```

Cancel an accelerated artifact build task; the provider decides whether the task can be canceled, and by default the task is read back after it reaches a contract terminal state (SUCCESS/FAILED/CANCELED)

- Kind: `mutation` · Risk: medium
- Synchronous: waits for `terminal` (waiter `terminal_after_cancel`, timeout `300s`); use `--no-wait` to skip.

| API | When called | Purpose |
|---|---|---|
| `CancelArtifactBuildTask` | Every time the command runs. | Perform the resource operation. |
| `GetArtifactBuildTask` | When `--no-wait` is not specified. | Poll until the resource reaches the target state. (repeated) |
| `GetArtifactBuildTask` | Every time the command runs. | Read the resource view. |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | ACR Enterprise Edition instance ID (InstanceId) |
| `--region` | string | ✓ | Alibaba Cloud region |

## logs

```bash
ecctl acr artifact-build-task logs <build-task-id> [flags]
```

Read build logs of an accelerated image build task with page-number pagination

- Kind: `read` · Risk: low

| API | When called | Purpose |
|---|---|---|
| `ListArtifactBuildTaskLog` | Every time the command runs. | Read the resource view. |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | ACR Enterprise Edition instance ID (InstanceId) |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--limit` | integer |  | maximum log entries to return per page (PageSize, provider upper bound 100) (default: `100`) |
| `--page` | integer |  | log page to return (Page) (default: `1`) |
