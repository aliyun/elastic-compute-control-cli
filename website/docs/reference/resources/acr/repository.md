---
generated: true
generated_by: "website/scripts/gen-reference.mjs"
generated_command: "make build && npm --prefix website run gen:reference"
title: acr repository
sidebar_label: repository
description: "Manage image repositories in an ACR Enterprise Edition instance"
---

# acr repository

Manage image repositories in an ACR Enterprise Edition instance

Run `ecctl acr repository <action> -h` for usage, or `ecctl schema acr.repository.<action> --full` for the complete, agent-readable spec of every parameter and behavior.

## create

```bash
ecctl acr repository create [flags]
```

Create repository

- Kind: `mutation` · Risk: medium

| API | When called | Purpose |
|---|---|---|
| `CreateRepository` | Every time the command runs. | Perform the resource operation. |
| `GetRepository` | Every time the command runs. | Read the resource view. |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | ACR Enterprise Edition instance ID (InstanceId) |
| `--name` | string | ✓ | repository name (RepoName) |
| `--namespace` | string | ✓ | repository namespace name (RepoNamespaceName) |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--repo-type` | string | ✓ | repository visibility |
| `--summary` | string | ✓ | repository summary |
| `--detail` | string |  | repository detail description |
| `--tag-immutability` | boolean |  | whether image tags other than latest are immutable |

## update

```bash
ecctl acr repository update <id> [flags]
```

Update repository

- Kind: `mutation` · Risk: medium

| API | When called | Purpose |
|---|---|---|
| `GetRepository` | When `&lt;id>` is not specified and `--namespace` is specified and `--name` is specified. | Resolve the namespace and name pair to a RepoId before updating the repository. |
| `UpdateRepository` | Every time the command runs. | Perform the resource operation. |
| `GetRepository` | Every time the command runs. | Read the resource view. |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | ACR Enterprise Edition instance ID (InstanceId) |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--repo-type` | string | ✓ | repository visibility |
| `--summary` | string | ✓ | repository summary |
| `--detail` | string |  | repository detail description |
| `--name` | string |  | repository name (RepoName) |
| `--namespace` | string |  | repository namespace name (RepoNamespaceName) |
| `--tag-immutability` | boolean |  | whether image tags other than latest are immutable |

## delete

```bash
ecctl acr repository delete <id> [flags]
```

Delete repository. The empty-repository check and the deletion are separate API calls: even without --force this is not an atomic delete-only-if-empty operation, and images pushed by other clients between the check and the deletion can still be cascade-deleted by the server. Pause pipelines and other clients that push images to this repository before deleting it.

- Kind: `mutation` · Risk: high

| API | When called | Purpose |
|---|---|---|
| `GetRepository` | When `&lt;id>` is not specified and `--namespace` is specified and `--name` is specified. | Resolve the namespace and name pair to a RepoId before deleting the repository. |
| `ListRepoTag` | When `--force` does not equal `true`. | Confirm the repository holds no images across all pages before deleting it without --force. |
| `DeleteRepository` | Every time the command runs. | Perform the resource operation. |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | ACR Enterprise Edition instance ID (InstanceId) |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--force` | boolean |  | skip the empty-repository check and confirm that deleting the repository also deletes all its images (default: `false`) |
| `--name` | string |  | repository name (RepoName) |
| `--namespace` | string |  | repository namespace name (RepoNamespaceName) |

## get

```bash
ecctl acr repository get <id> [flags]
```

Get repository

- Kind: `read` · Risk: low

| API | When called | Purpose |
|---|---|---|
| `GetRepository` | Every time the command runs. | Read the resource view. |
| `ListRepoTag` | When `--with-tags` is specified. | Read the resource view. |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | ACR Enterprise Edition instance ID (InstanceId) |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--fields` | string |  | comma-separated resource fields to include |
| `--name` | string |  | repository name (RepoName) |
| `--namespace` | string |  | repository namespace name (RepoNamespaceName) |
| `--with-tags` | boolean |  | include the repository image tags (versions) |

## list

```bash
ecctl acr repository list [flags]
```

List repositories

- Kind: `read` · Risk: low

| API | When called | Purpose |
|---|---|---|
| `ListRepository` | Every time the command runs. | Read the resource view. |
| `ListRepoTag` | When `--filter tag=` is specified. | Keep only repositories that hold an image tag with the requested name by paging ListRepoTag for each repository on the current page. (repeated) |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | ACR Enterprise Edition instance ID (InstanceId) |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--fields` | string |  | comma-separated resource fields to include |
| `--filter` | key_value |  | filter expression key=value |
| `--limit` | integer |  | maximum repositories to return (default: `100`) |
| `--next-token` | string |  | token for the next result page |
