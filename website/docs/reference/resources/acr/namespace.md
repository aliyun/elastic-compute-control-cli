---
generated: true
generated_by: "website/scripts/gen-reference.mjs"
generated_command: "make build && npm --prefix website run gen:reference"
title: acr namespace
sidebar_label: namespace
description: "Manage Container Registry enterprise edition namespaces"
---

# acr namespace

Manage Container Registry enterprise edition namespaces

Run `ecctl acr namespace <action> -h` for usage, or `ecctl schema acr.namespace.<action> --full` for the complete, agent-readable spec of every parameter and behavior.

## create

```bash
ecctl acr namespace create [flags]
```

Create a namespace

- Kind: `mutation` · Risk: medium

| API | When called | Purpose |
|---|---|---|
| `CreateNamespace` | Every time the command runs. | Perform the resource operation. |
| `GetNamespace` | Every time the command runs. | Read the resource view. |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | ACR enterprise edition instance ID |
| `--name` | string | ✓ | namespace name |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--auto-create-repo` | boolean |  | automatically create repositories on image push |
| `--default-repo-configuration` | object |  | default repository configuration as a JSON object or @file |

## update

```bash
ecctl acr namespace update <name> [flags]
```

Update namespace attributes

- Kind: `mutation` · Risk: medium

| API | When called | Purpose |
|---|---|---|
| `UpdateNamespace` | Every time the command runs. | Perform the resource operation. |
| `GetNamespace` | Every time the command runs. | Read the resource view. |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | ACR enterprise edition instance ID |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--auto-create-repo` | boolean |  | automatically create repositories on image push |
| `--default-repo-configuration` | object |  | default repository configuration as a JSON object or @file |

## delete

```bash
ecctl acr namespace delete <name> [flags]
```

Delete a namespace. The empty-namespace check and the deletion are separate API calls: even without --force this is not an atomic delete-only-if-empty operation, and repositories created or images pushed by other clients between the check and the deletion can still be cascade-deleted by the server. Pause pipelines, automatic repository creation, and other writers that target this namespace before deleting it.

- Kind: `mutation` · Risk: high
- Synchronous: waits for `absent` (waiter `absent_after_delete`, timeout `300s`); use `--no-wait` to skip.

| API | When called | Purpose |
|---|---|---|
| `ListRepository` | When `--force` is not specified. | Confirm the namespace is empty before deleting it without --force; reject responses that prove repositories exist or do not prove it empty |
| `DeleteNamespace` | When `--force` is not specified. | Perform the resource operation. |
| `DeleteNamespace` | When `--force` is specified. | Perform the resource operation. |
| `GetNamespace` | When `--no-wait` is not specified. | Poll until the resource reaches the target state. (repeated) |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | ACR enterprise edition instance ID |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--force` | boolean |  | allow cascading deletion of repositories and images in the namespace (default: `false`) |

## get

```bash
ecctl acr namespace get <name> [flags]
```

Get a namespace

- Kind: `read` · Risk: low

| API | When called | Purpose |
|---|---|---|
| `GetNamespace` | Every time the command runs. | Read the resource view. |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | ACR enterprise edition instance ID |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--fields` | string |  | comma-separated resource fields to include |

## list

```bash
ecctl acr namespace list [flags]
```

List namespaces

- Kind: `read` · Risk: low

| API | When called | Purpose |
|---|---|---|
| `ListNamespace` | Every time the command runs. | Read the resource view. |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | ACR enterprise edition instance ID |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--fields` | string |  | comma-separated resource fields to include |
| `--filter` | key_value |  | filter expression key=value |
| `--limit` | integer |  | maximum namespaces to return (default: `100`) |
| `--page` | integer |  | results page to return (default: `1`) |
