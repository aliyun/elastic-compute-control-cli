---
generated: true
generated_by: "website/scripts/gen-reference.mjs"
generated_command: "make build && npm --prefix website run gen:reference"
title: acr repository release
sidebar_label: repository release
description: "Manage Helm Chart releases (versions) in a Chart repository of an ACR Enterprise Edition instance"
---

# acr repository release

Manage Helm Chart releases (versions) in a Chart repository of an ACR Enterprise Edition instance

Run `ecctl acr repository release <action> -h` for usage, or `ecctl schema acr.repository.release.<action> --full` for the complete, agent-readable spec of every parameter and behavior.

## delete

```bash
ecctl acr repository release delete <release> [flags]
```

Delete a single chart version. Without --force the CLI pages through ListChartRelease to confirm the target (chart, release) exists: an exhausted scan that confirms the version is absent returns NotFound, while exhausting the page guard without confirming absence returns IncompletePagination. The preflight and the deletion are separate API calls: even without --force this is not an atomic delete-only-if-present operation, and a version recreated by another client between the check and the deletion can still be deleted by the server. Pause writers that push to this repository before deleting it. --force skips the CLI existence preflight and lets the delete API decide the result; it does not change the precise single-version deletion semantics.

- Kind: `mutation` · Risk: high
- Synchronous: waits for `absent` (waiter `absent_after_delete`, timeout `300s`); use `--no-wait` to skip.

| API | When called | Purpose |
|---|---|---|
| `ListChartRelease` | When `--force` does not equal `true`. | Confirm across all pages that the target (chart, release) exists before deleting it without --force. |
| `DeleteChartRelease` | Every time the command runs. | Perform the resource operation. |
| `ListChartRelease` | When `--no-wait` is not specified. | Wait until the target (chart, release) is absent by exact client-side tuple match across pages. (repeated) |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--chart` | string | ✓ | chart name that owns the version (Chart) |
| `--instance` | string | ✓ | ACR Enterprise Edition instance ID (InstanceId) |
| `--namespace` | string | ✓ | chart namespace name that owns the repository (RepoNamespaceName) |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--repository` | string | ✓ | chart repository name (RepoName) |
| `--force` | boolean |  | skip the existence preflight and let the delete API decide the result (default: `false`) |

## list

```bash
ecctl acr repository release list [flags]
```

List chart versions in a chart repository

- Kind: `read` · Risk: low

| API | When called | Purpose |
|---|---|---|
| `ListChartRelease` | Every time the command runs. | Read the resource view. |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | ACR Enterprise Edition instance ID (InstanceId) |
| `--namespace` | string | ✓ | chart namespace name that owns the repository (RepoNamespaceName) |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--repository` | string | ✓ | chart repository name (RepoName) |
| `--fields` | string |  | comma-separated resource fields to include |
| `--filter` | key_value |  | filter expression key=value |
| `--limit` | integer |  | maximum chart versions to return (default: `100`) |
| `--page` | integer |  | results page to return (default: `1`) |
