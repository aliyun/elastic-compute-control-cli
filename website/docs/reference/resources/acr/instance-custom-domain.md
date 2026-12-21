---
generated: true
generated_by: "website/scripts/gen-reference.mjs"
generated_command: "make build && npm --prefix website run gen:reference"
title: acr instance custom-domain
sidebar_label: instance custom-domain
description: "Manage custom access domains and SSL certificate bindings for an ACR Enterprise Edition instance"
---

# acr instance custom-domain

Manage custom access domains and SSL certificate bindings for an ACR Enterprise Edition instance

Run `ecctl acr instance custom-domain <action> -h` for usage, or `ecctl schema acr.instance.custom-domain.<action> --full` for the complete, agent-readable spec of every parameter and behavior.

## create

```bash
ecctl acr instance custom-domain create <domain> [flags]
```

Bind a custom domain and SSL certificate to an instance module

- Kind: `mutation` · Risk: medium

| API | When called | Purpose |
|---|---|---|
| `CreateInstanceCustomizedDomain` | Every time the command runs. | Perform the resource operation. |
| `GetInstanceCustomizedDomain` | Every time the command runs. | Read the resource view. |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--cert-id` | string | ✓ | SSL certificate ID in the certificate service (CertId) |
| `--instance` | string | ✓ | ACR Enterprise Edition instance ID (InstanceId) |
| `--module` | string | ✓ | module name the domain applies to (ModuleName), for example Registry or Chart |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--cert-region-id` | string |  | region the SSL certificate belongs to (CertRegionId); pass explicitly when the certificate and instance are in different regions |

## update

```bash
ecctl acr instance custom-domain update <domain> [flags]
```

Rebind the SSL certificate of a custom domain. Requires cr:UpdateInstanceCustomizedDomain and cr:GetInstanceCustomizedDomain on the target instance; after the update succeeds the CLI always reads the binding back with GetInstanceCustomizedDomain.

- Kind: `mutation` · Risk: medium

| API | When called | Purpose |
|---|---|---|
| `UpdateInstanceCustomizedDomain` | Every time the command runs. | Perform the resource operation. |
| `GetInstanceCustomizedDomain` | Every time the command runs. | Read the resource view. |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--cert-id` | string | ✓ | SSL certificate ID in the certificate service (CertId) |
| `--instance` | string | ✓ | ACR Enterprise Edition instance ID (InstanceId) |
| `--module` | string | ✓ | module name the domain applies to (ModuleName), for example Registry or Chart |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--cert-region-id` | string |  | region the SSL certificate belongs to (CertRegionId); pass explicitly when the certificate and instance are in different regions |

## delete

```bash
ecctl acr instance custom-domain delete <domain> [flags]
```

Unbind a custom domain from an instance module. Requires only cr:DeleteInstanceCustomizedDomain on the target instance; a separate get to confirm the binding is gone additionally requires cr:GetInstanceCustomizedDomain.

- Kind: `mutation` · Risk: high

| API | When called | Purpose |
|---|---|---|
| `DeleteInstanceCustomizedDomain` | Every time the command runs. | Perform the resource operation. |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | ACR Enterprise Edition instance ID (InstanceId) |
| `--module` | string | ✓ | module name the domain applies to (ModuleName), for example Registry or Chart |
| `--region` | string | ✓ | Alibaba Cloud region |

## get

```bash
ecctl acr instance custom-domain get <domain> [flags]
```

Get a custom domain binding

- Kind: `read` · Risk: low

| API | When called | Purpose |
|---|---|---|
| `GetInstanceCustomizedDomain` | Every time the command runs. | Read the resource view. |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | ACR Enterprise Edition instance ID (InstanceId) |
| `--module` | string | ✓ | module name the domain applies to (ModuleName), for example Registry or Chart |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--fields` | string |  | comma-separated resource fields to include |
