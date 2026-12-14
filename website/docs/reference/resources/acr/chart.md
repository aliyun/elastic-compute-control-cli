---
generated: true
generated_by: "website/scripts/gen-reference.mjs"
generated_command: "make build && npm --prefix website run gen:reference"
title: acr chart
sidebar_label: chart
description: "Manage Helm Chart namespaces and repositories in an ACR Enterprise Edition instance"
---

# acr chart

Manage Helm Chart namespaces and repositories in an ACR Enterprise Edition instance

Run `ecctl acr chart <action> -h` for usage, or `ecctl schema acr.chart.<action> --full` for the complete, agent-readable spec of every parameter and behavior.

## create

```bash
ecctl acr chart create [flags]
```

Create a chart namespace or repository

- Kind: `mutation` · Risk: medium

| API | When called | Purpose |
|---|---|---|
| `CreateChartNamespace` | When `--chart-type` equals `namespace`. | Perform the resource operation. |
| `CreateChartRepository` | When `--chart-type` equals `repository`. | Perform the resource operation. |
| `GetChartNamespace` | When `--chart-type` equals `namespace`. | Read the resource view. |
| `GetChartRepository` | When `--chart-type` equals `repository`. | Read the resource view. |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--chart-type` | string | ✓ | chart object type to operate on |
| `--instance` | string | ✓ | ACR Enterprise Edition instance ID (InstanceId) |
| `--name` | string | ✓ | chart namespace name or chart repository name |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--auto-create-repo` | boolean |  | automatically create a repository when a chart is pushed (namespace type only) |
| `--default-repo-type` | string |  | default repository type for automatic creation (namespace type only) |
| `--namespace` | string |  | chart namespace name that owns the repository (repository type only) |
| `--repo-type` | string |  | chart repository visibility (repository type only) |
| `--summary` | string |  | chart repository summary (repository type only) |

## update

```bash
ecctl acr chart update <name> [flags]
```

Update chart namespace or repository attributes

- Kind: `mutation` · Risk: medium

| API | When called | Purpose |
|---|---|---|
| `UpdateChartNamespace` | When `--chart-type` equals `namespace`. | Perform the resource operation. |
| `UpdateChartRepository` | When `--chart-type` equals `repository`. | Perform the resource operation. |
| `GetChartNamespace` | When `--chart-type` equals `namespace`. | Read the resource view. |
| `GetChartRepository` | When `--chart-type` equals `repository`. | Read the resource view. |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--chart-type` | string | ✓ | chart object type to operate on |
| `--instance` | string | ✓ | ACR Enterprise Edition instance ID (InstanceId) |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--auto-create-repo` | boolean |  | automatically create a repository when a chart is pushed (namespace type only) |
| `--default-repo-type` | string |  | default repository type for automatic creation (namespace type only) |
| `--namespace` | string |  | chart namespace name that owns the repository (repository type only) |
| `--repo-type` | string |  | chart repository visibility (repository type only) |
| `--summary` | string |  | chart repository summary (repository type only) |

## delete

```bash
ecctl acr chart delete <name> [flags]
```

Delete a chart namespace or repository. Without --force the CLI pages through the child collection (repositories for a namespace, chart releases for a repository) and refuses to delete when it is non-empty or cannot be confirmed empty. The empty check and the deletion are separate API calls: even without --force this is not an atomic delete-only-if-empty operation, and children created by other clients between the check and the deletion can still be cascade-deleted by the server. Pause writers that target this object before deleting it. --force skips the CLI empty check and lets the delete API decide the cascade result.

- Kind: `mutation` · Risk: high
- Synchronous: waits for `absent` (waiter `absent_after_delete_namespace`, timeout `300s`); use `--no-wait` to skip.

| API | When called | Purpose |
|---|---|---|
| `ListChartRepository` | When `--chart-type` equals `namespace` and `--force` is not specified and `--force` does not equal `true`. | Confirm across all pages that the chart namespace holds no repositories before deleting it without --force. |
| `DeleteChartNamespace` | When `--chart-type` equals `namespace` and `--force` is not specified. | Perform the resource operation. |
| `DeleteChartNamespace` | When `--chart-type` equals `namespace` and `--force` is specified. | Perform the resource operation. |
| `GetChartRepository` | When `--chart-type` equals `repository` and `--force` is not specified and `--force` does not equal `true`. | Resolve the repository RepoId so the release preflight can re-check scope client-side. |
| `ListChartRelease` | When `--chart-type` equals `repository` and `--force` is not specified and `--force` does not equal `true`. | Confirm across all pages that the chart repository holds no chart releases before deleting it without --force. |
| `DeleteChartRepository` | When `--chart-type` equals `repository` and `--force` is not specified. | Perform the resource operation. |
| `DeleteChartRepository` | When `--chart-type` equals `repository` and `--force` is specified. | Perform the resource operation. |
| `GetChartNamespace` | When `--chart-type` equals `namespace` and `--no-wait` is not specified. | Poll until the resource reaches the target state. (repeated) |
| `GetChartRepository` | When `--chart-type` equals `repository` and `--no-wait` is not specified. | Poll until the resource reaches the target state. (repeated) |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--chart-type` | string | ✓ | chart object type to operate on |
| `--instance` | string | ✓ | ACR Enterprise Edition instance ID (InstanceId) |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--force` | boolean |  | skip the empty-collection check and let the delete API decide the cascade result (default: `false`) |
| `--namespace` | string |  | chart namespace name that owns the repository (repository type only) |

## get

```bash
ecctl acr chart get <name> [flags]
```

Get a chart namespace or repository

- Kind: `read` · Risk: low

| API | When called | Purpose |
|---|---|---|
| `GetChartNamespace` | When `--chart-type` equals `namespace`. | Read the resource view. |
| `GetChartRepository` | When `--chart-type` equals `repository`. | Read the resource view. |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--chart-type` | string | ✓ | chart object type to operate on |
| `--instance` | string | ✓ | ACR Enterprise Edition instance ID (InstanceId) |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--fields` | string |  | comma-separated resource fields to include |
| `--namespace` | string |  | chart namespace name that owns the repository (repository type only) |

## list

```bash
ecctl acr chart list [flags]
```

List chart namespaces or repositories

- Kind: `read` · Risk: low

| API | When called | Purpose |
|---|---|---|
| `ListChartNamespace` | When `--chart-type` equals `namespace`. | Read the resource view. |
| `ListChartRepository` | When `--chart-type` equals `repository`. | Read the resource view. |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--chart-type` | string | ✓ | chart object type to operate on |
| `--instance` | string | ✓ | ACR Enterprise Edition instance ID (InstanceId) |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--fields` | string |  | comma-separated resource fields to include |
| `--filter` | key_value |  | filter expression key=value |
| `--limit` | integer |  | maximum chart objects to return (default: `100`) |
| `--namespace` | string |  | chart namespace name that owns the repository (repository type only) |
| `--page` | integer |  | results page to return (default: `1`) |
