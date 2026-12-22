---
generated: true
generated_by: "website/scripts/gen-reference.mjs"
generated_command: "make build && npm --prefix website run gen:reference"
title: acr instance privatelink-endpoint-service
sidebar_label: instance privatelink-endpoint-service
description: "Manage PrivateLink endpoint services of Container Registry enterprise edition instances"
---

# acr instance privatelink-endpoint-service

Manage PrivateLink endpoint services of Container Registry enterprise edition instances

Run `ecctl acr instance privatelink-endpoint-service <action> -h` for usage, or `ecctl schema acr.instance.privatelink-endpoint-service.<action> --full` for the complete, agent-readable spec of every parameter and behavior.

## create

```bash
ecctl acr instance privatelink-endpoint-service create [flags]
```

Enable endpoint access control and create the PrivateLink endpoint service for an instance

- Kind: `mutation` · Risk: medium
- Synchronous: waits for `RUNNING` (waiter `running_after_create`, timeout `1200s`); use `--no-wait` to skip.

| API | When called | Purpose |
|---|---|---|
| `CreatePrivateLinkEndpointService` | Every time the command runs. | Perform the resource operation. |
| `GetPrivateLinkEndpointService` | When `--no-wait` is not specified. | Poll until the resource reaches the target state. (repeated) |
| `GetPrivateLinkEndpointService` | Every time the command runs. | Read the resource view. |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | ACR enterprise edition instance ID |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--module-name` | string |  | module whose endpoint access is configured; currently only Registry (default: `Registry`) |

## delete

```bash
ecctl acr instance privatelink-endpoint-service delete <id> [flags]
```

Delete the endpoint service. The empty-endpoint check and the deletion are separate API calls: even without --force this is not an atomic delete-only-if-empty operation, and endpoints created by other clients between the check and the deletion are still subject to the server-side delete behavior. --force skips the check and explicitly accepts that behavior.

- Kind: `mutation` · Risk: high
- Synchronous: waits for `absent` (waiter `absent_after_delete`, timeout `300s`); use `--no-wait` to skip.

| API | When called | Purpose |
|---|---|---|
| `ListPrivateLinkEndpoints` | When `--force` is not specified. | Confirm the endpoint service is empty before deleting it without --force; reject responses that prove endpoints exist or do not prove it empty |
| `DeletePrivateLinkEndpointService` | When `--force` is not specified. | Perform the resource operation. |
| `DeletePrivateLinkEndpointService` | When `--force` is specified. | Perform the resource operation. |
| `GetPrivateLinkEndpointService` | When `--no-wait` is not specified. | Poll until the resource reaches the target state. (repeated) |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | ACR enterprise edition instance ID |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--force` | boolean |  | skip the empty-endpoint check and accept the server-side delete behavior (default: `false`) |

## get

```bash
ecctl acr instance privatelink-endpoint-service get <id> [flags]
```

Get an endpoint service

- Kind: `read` · Risk: low

| API | When called | Purpose |
|---|---|---|
| `GetPrivateLinkEndpointService` | Every time the command runs. | Read the resource view. |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | ACR enterprise edition instance ID |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--fields` | string |  | comma-separated resource fields to include |

## list

```bash
ecctl acr instance privatelink-endpoint-service list [flags]
```

List endpoint services of an instance

- Kind: `read` · Risk: low

| API | When called | Purpose |
|---|---|---|
| `ListPrivateLinkEndpointServices` | Every time the command runs. | Read the resource view. |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | ACR enterprise edition instance ID |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--fields` | string |  | comma-separated resource fields to include |
| `--limit` | integer |  | maximum endpoint services to return (default: `30`) |
| `--next-token` | string |  | token for the next result page |
