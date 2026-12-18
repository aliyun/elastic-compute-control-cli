---
generated: true
generated_by: "website/scripts/gen-reference.mjs"
generated_command: "make build && npm --prefix website run gen:reference"
title: acr instance privatelink-endpoint
sidebar_label: instance privatelink-endpoint
description: "Manage PrivateLink endpoint connections that access an ACR Enterprise Edition instance through a private endpoint service"
---

# acr instance privatelink-endpoint

Manage PrivateLink endpoint connections that access an ACR Enterprise Edition instance through a private endpoint service

Run `ecctl acr instance privatelink-endpoint <action> -h` for usage, or `ecctl schema acr.instance.privatelink-endpoint.<action> --full` for the complete, agent-readable spec of every parameter and behavior.

## create

```bash
ecctl acr instance privatelink-endpoint create [flags]
```

Create a PrivateLink endpoint connection in a client VPC

- Kind: `mutation` · Risk: medium
- Synchronous: waits for `RUNNING` (waiter `running_after_create`, timeout `300s`); use `--no-wait` to skip.

| API | When called | Purpose |
|---|---|---|
| `CreatePrivateLinkEndpoint` | Every time the command runs. | Perform the resource operation. |
| `GetPrivateLinkEndpoint` | When `--no-wait` is not specified. | Poll until the resource reaches the target state. (repeated) |
| `GetPrivateLinkEndpoint` | When `--no-wait` is not specified. | Return the final resource view. (cached; no additional request) |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | ACR Enterprise Edition instance ID (InstanceId) |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--service` | string | ✓ | PrivateLink endpoint service ID (ServiceId) |
| `--sg` | string | ✓ | security group ID associated with the endpoint (SecurityGroupId) |
| `--vpc` | string | ✓ | VPC ID where the endpoint is created (VpcId) |
| `--zone` | object | ✓ | zone mappings of the endpoint; each item binds a zone to a vSwitch |

## delete

```bash
ecctl acr instance privatelink-endpoint delete <id> [flags]
```

Delete a PrivateLink endpoint connection

- Kind: `mutation` · Risk: high
- Synchronous: waits for `absent` (waiter `absent_after_delete`, timeout `300s`); use `--no-wait` to skip.

| API | When called | Purpose |
|---|---|---|
| `DeletePrivateLinkEndpoint` | Every time the command runs. | Perform the resource operation. |
| `GetPrivateLinkEndpoint` | When `--no-wait` is not specified. | Poll until the resource reaches the target state. (repeated) |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | ACR Enterprise Edition instance ID (InstanceId) |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--service` | string | ✓ | PrivateLink endpoint service ID (ServiceId) |

## get

```bash
ecctl acr instance privatelink-endpoint get <id> [flags]
```

Get a PrivateLink endpoint connection

- Kind: `read` · Risk: low

| API | When called | Purpose |
|---|---|---|
| `GetPrivateLinkEndpoint` | Every time the command runs. | Read the resource view. |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | ACR Enterprise Edition instance ID (InstanceId) |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--service` | string | ✓ | PrivateLink endpoint service ID (ServiceId) |
| `--fields` | string |  | comma-separated resource fields to include |

## list

```bash
ecctl acr instance privatelink-endpoint list [flags]
```

List PrivateLink endpoint connections of an instance

- Kind: `read` · Risk: low

| API | When called | Purpose |
|---|---|---|
| `ListPrivateLinkEndpoints` | Every time the command runs. | Read the resource view. |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | ACR Enterprise Edition instance ID (InstanceId) |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--fields` | string |  | comma-separated resource fields to include |
| `--filter` | key_value |  | filter expression key=value |
| `--limit` | integer |  | maximum endpoint connections per page (1-30) (default: `30`) |
| `--next-token` | string |  | token for the next result page |
