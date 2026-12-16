---
generated: true
generated_by: "website/scripts/gen-reference.mjs"
generated_command: "make build && npm --prefix website run gen:reference"
title: acr instance endpoint
sidebar_label: instance endpoint
description: "Manage network access endpoints (internet / VPC) of an ACR Enterprise Edition instance"
---

# acr instance endpoint

Manage network access endpoints (internet / VPC) of an ACR Enterprise Edition instance

Run `ecctl acr instance endpoint <action> -h` for usage, or `ecctl schema acr.instance.endpoint.<action> --full` for the complete, agent-readable spec of every parameter and behavior.

## update

```bash
ecctl acr instance endpoint update <endpoint-type> [flags]
```

Update endpoint attributes (internet whitelist or linked VPCs)

- Kind: `mutation` · Risk: medium
- Synchronous: waits for `matched` (waiter `vpcs_linked`, timeout `300s`); use `--no-wait` to skip.

| API | When called | Purpose |
|---|---|---|
| `CreateInstanceEndpointAclPolicy` | When `&lt;endpoint-type>` equals `internet` and `--acl-entry` contains a value prefixed with `+`. | Perform the resource operation. |
| `DeleteInstanceEndpointAclPolicy` | When `&lt;endpoint-type>` equals `internet` and `--acl-entry` contains a value prefixed with `-`. | Perform the resource operation. |
| `CreateInstanceVpcEndpointLinkedVpc` | When `&lt;endpoint-type>` equals `vpc` and `--linked-vpc` contains a value prefixed with `+`. | Perform the resource operation. |
| `DeleteInstanceVpcEndpointLinkedVpc` | When `&lt;endpoint-type>` equals `vpc` and `--linked-vpc` contains a value prefixed with `-`. | Perform the resource operation. |
| `GetInstanceVpcEndpoint` | When `&lt;endpoint-type>` equals `vpc` and `--linked-vpc` contains a value prefixed with `+` and `--no-wait` is not specified. | Poll until the resource reaches the target state. (repeated) |
| `GetInstanceVpcEndpoint` | When `&lt;endpoint-type>` equals `vpc` and `--linked-vpc` contains a value prefixed with `-` and `--no-wait` is not specified. | Poll until the resource reaches the target state. (repeated) |
| `GetInstanceEndpoint` | When `&lt;endpoint-type>` equals `internet`. | Read the resource view. |
| `GetInstanceVpcEndpoint` | When `&lt;endpoint-type>` equals `vpc`. | Read the resource view. |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | ACR Enterprise Edition instance ID (InstanceId) |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--acl-entry` | string |  | internet whitelist change; prefix with + to add or - to remove a CIDR, inline object +entry=&lt;cidr>,comment=&lt;text> for a comment |
| `--create-dns-record` | boolean |  | only applies to vpc link additions; true creates the PrivateZone service-linked role if missing and automatically creates DNS records; false (default) skips creating the service-linked role, but DNS records are still created automatically when the role already exists |
| `--linked-vpc` | string |  | linked VPC change; prefix with + to link or - to unlink, as +vpc=&lt;vpc-id>,vswitch=&lt;vsw-id> |
| `--module` | string |  | access module the endpoint belongs to (default: `Registry`) |

## get

```bash
ecctl acr instance endpoint get <endpoint-type> [flags]
```

Get an instance endpoint

- Kind: `read` · Risk: low

| API | When called | Purpose |
|---|---|---|
| `GetInstanceEndpoint` | When `&lt;endpoint-type>` equals `internet`. | Read the resource view. |
| `GetInstanceVpcEndpoint` | When `&lt;endpoint-type>` equals `vpc`. | Read the resource view. |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | ACR Enterprise Edition instance ID (InstanceId) |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--fields` | string |  | comma-separated resource fields to include |
| `--module` | string |  | access module the endpoint belongs to (default: `Registry`) |

## list

```bash
ecctl acr instance endpoint list [flags]
```

List network access endpoints of an instance module

- Kind: `read` · Risk: low

| API | When called | Purpose |
|---|---|---|
| `ListInstanceEndpoint` | Every time the command runs. | Read the resource view. |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | ACR Enterprise Edition instance ID (InstanceId) |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--fields` | string |  | comma-separated resource fields to include |
| `--module` | string |  | access module the endpoint belongs to (default: `Registry`) |

## disable

```bash
ecctl acr instance endpoint disable [flags]
```

Disable the internet endpoint

- Kind: `mutation` · Risk: medium
- Synchronous: waits for `false` (waiter `internet_disabled`, timeout `300s`); use `--no-wait` to skip.

| API | When called | Purpose |
|---|---|---|
| `UpdateInstanceEndpointStatus` | Every time the command runs. | Perform the resource operation. |
| `GetInstanceEndpoint` | When `--no-wait` is not specified. | Poll until the resource reaches the target state. (repeated) |
| `GetInstanceEndpoint` | When `--no-wait` is not specified. | Read the resource view. |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | ACR Enterprise Edition instance ID (InstanceId) |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--module` | string |  | access module the endpoint belongs to (default: `Registry`) |

## enable

```bash
ecctl acr instance endpoint enable [flags]
```

Enable the internet endpoint

- Kind: `mutation` · Risk: medium
- Synchronous: waits for `true` (waiter `internet_enabled`, timeout `300s`); use `--no-wait` to skip.

| API | When called | Purpose |
|---|---|---|
| `UpdateInstanceEndpointStatus` | Every time the command runs. | Perform the resource operation. |
| `GetInstanceEndpoint` | When `--no-wait` is not specified. | Poll until the resource reaches the target state. (repeated) |
| `GetInstanceEndpoint` | When `--no-wait` is not specified. | Read the resource view. |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | ACR Enterprise Edition instance ID (InstanceId) |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--module` | string |  | access module the endpoint belongs to (default: `Registry`) |
