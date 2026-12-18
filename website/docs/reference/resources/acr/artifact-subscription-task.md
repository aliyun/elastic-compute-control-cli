---
generated: true
generated_by: "website/scripts/gen-reference.mjs"
generated_command: "make build && npm --prefix website run gen:reference"
title: acr artifact-subscription-task
sidebar_label: artifact-subscription-task
description: "Trigger and track artifact subscription tasks of an ACR Enterprise Edition instance"
---

# acr artifact-subscription-task

Trigger and track artifact subscription tasks of an ACR Enterprise Edition instance

Run `ecctl acr artifact-subscription-task <action> -h` for usage, or `ecctl schema acr.artifact-subscription-task.<action> --full` for the complete, agent-readable spec of every parameter and behavior.

## create

```bash
ecctl acr artifact-subscription-task create [flags]
```

Trigger one artifact subscription run from a subscription rule

- Kind: `mutation` · Risk: medium
- Synchronous: waits for `COMPLETED` (waiter `completed_after_create`, timeout `600s`); use `--no-wait` to skip.

| API | When called | Purpose |
|---|---|---|
| `CreateArtifactSubscriptionTask` | Every time the command runs. | Perform the resource operation. |
| `GetArtifactSubscriptionTask` | When `--no-wait` is not specified. | Poll until the resource reaches the target state. (repeated) |
| `GetArtifactSubscriptionTask` | When `--no-wait` is not specified. | Return the final resource view. (cached; no additional request) |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | ACR Enterprise Edition instance ID (InstanceId) |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--rule` | string | ✓ | artifact subscription rule ID that triggers the task (RuleId) |

## get

```bash
ecctl acr artifact-subscription-task get <id> [flags]
```

Get a subscription task, optionally with every per-tag result

- Kind: `read` · Risk: low

| API | When called | Purpose |
|---|---|---|
| `GetArtifactSubscriptionTask` | Every time the command runs. | Read the resource view. |
| `GetArtifactSubscriptionTaskResult` | When `--with-results` is specified. | Aggregate every per-tag subscription result of the task across result pages. (repeated) |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | ACR Enterprise Edition instance ID (InstanceId) |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--fields` | string |  | comma-separated resource fields to include |
| `--with-results` | boolean |  | include every per-tag subscription result of the task |

## list

```bash
ecctl acr artifact-subscription-task list [flags]
```

List subscription tasks of an instance

- Kind: `read` · Risk: low

| API | When called | Purpose |
|---|---|---|
| `ListArtifactSubscriptionTask` | Every time the command runs. | Read the resource view. |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | ACR Enterprise Edition instance ID (InstanceId) |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--fields` | string |  | comma-separated resource fields to include |
| `--limit` | integer |  | maximum subscription tasks to return (default: `100`) |
| `--page` | integer |  | results page to return (default: `1`) |
