---
title: Resource Coverage
description: Public products, resources, and actions exposed by ecctl.
---

# Resource Coverage

This page reflects the public command surface listed by:

```bash
ecctl schema --list
ecctl capabilities --output json
```

The sections below list resources and actions by product. Run the command at
the beginning of a section to reproduce the corresponding list.

This page tracks the `main` branch. An installed release may expose a different
surface; run `ecctl schema --list <product>` with your installed ecctl to see the
resources and actions it actually supports.

## ACK

```bash
ecctl schema --list ack
```

| Resource | Actions |
|---|---|
| `ack` | `list`, `get`, `create`, `update`, `delete`, `upgrade` |
| `addon` | `list`, `get`, `create`, `update`, `delete`, `upgrade` |
| `alert` | `update` |
| `audit` | `get`, `update` |
| `check` | `list`, `get`, `create` |
| `inspect config` | `get`, `update`, `delete` |
| `audit control-plane-log` | `get`, `update` |
| `event` | `list` |
| `inspect` | grouping command |
| `policy instance` | `list`, `get`, `create`, `update`, `delete` |
| `kubeconfig` | `list`, `get`, `create`, `revoke` |
| `node` | `list`, `get`, `delete`, `attach` |
| `nodepool` | `list`, `get`, `create`, `update`, `delete`, `attach`, `detach`, `repair`, `upgrade` |
| `permission` | `list`, `get`, `update`, `delete` |
| `policy` | `list`, `get` |
| `region` | `list` |
| `inspect report` | `list`, `get`, `create` |
| `task` | `list`, `get`, `cancel`, `pause`, `resume` |
| `template` | `list`, `get`, `create`, `update`, `delete` |
| `trigger` | `list`, `get`, `create`, `delete` |
| `version` | `list` |
| `vuls` | `list`, `create` |

ACK cluster commands can use the short product-level form:

```bash
ecctl ack list --help
ecctl ack cluster list --help
```

## ACR

```bash
ecctl schema --list acr
```

| Resource | Actions |
|---|---|
| `artifact-build-task` | `get`, `cancel`, `logs` |
| `artifact-subscription-task` | `create`, `get`, `list` |
| `chart` | `list`, `get`, `create`, `update`, `delete` |
| `event-rule` | `list`, `get`, `update`, `delete` |
| `instance custom-domain` | `create`, `update`, `delete`, `get` |
| `instance` | `list`, `get`, `create`, `delete` |
| `instance endpoint` | `update`, `get`, `list`, `disable`, `enable` |
| `instance privatelink-endpoint-service` | `create`, `delete`, `get`, `list` |
| `namespace` | `list`, `get`, `create`, `update`, `delete` |
| `repository` | `list`, `get`, `create`, `update`, `delete` |
| `repository artifact-build-rule` | `create`, `get` |
| `repository build-record` | `list`, `get`, `create`, `cancel`, `logs` |
| `repository release` | `list`, `delete` |
| `rule` | `list`, `get`, `create`, `update`, `delete` |
| `sync-task` | `create`, `get`, `list`, `cancel` |

Instance `create` subscribes to a paid enterprise edition instance and `delete`
refunds and releases it; `delete --delete-option default-oss-bucket` optionally
cleans up the instance's empty default OSS bucket after release. See the
[instance reference](./resources/acr/instance.md) for billing, refund, and
cleanup details.

## AgentRun

```bash
ecctl schema --list agentrun
```

| Resource | Actions |
|---|---|
| `sandbox` | `list`, `get`, `create`, `delete`, `stop` |
| `template` | `list`, `get`, `create`, `update`, `delete`, `disable`, `enable` |

## ECS

```bash
ecctl schema --list ecs
```

| Resource | Actions |
|---|---|
| `assistant` | `get`, `update`, `install` |
| `auto-snapshot-policy` | `list`, `get`, `create`, `update`, `delete` |
| `command` | `list`, `get`, `create`, `update`, `delete`, `invoke`, `stop` |
| `disk` | `list`, `get`, `create`, `update`, `delete`, `attach`, `clone`, `detach`, `monitor`, `reinit`, `reset` |
| `eni` | `list`, `get`, `create`, `update`, `delete`, `attach`, `detach` |
| `image` | `list`, `get`, `create`, `update`, `delete`, `copy`, `export`, `import` |
| `instance` | `list`, `get`, `create`, `update`, `delete`, `exec`, `monitor`, `reboot`, `renew`, `sendfile`, `start`, `stop` |
| `keypair` | `list`, `get`, `create`, `delete` |
| `launch-template` | `list`, `get`, `create`, `update`, `delete` |
| `port-range-list` | `list`, `get`, `create`, `update`, `delete` |
| `prefix-list` | `list`, `get`, `create`, `update`, `delete` |
| `region` | `list` |
| `sg` | `list`, `get`, `create`, `update`, `delete`, `authorize`, `revoke` |
| `snapshot` | `list`, `get`, `create`, `update`, `delete`, `copy` |
| `snapshot-group` | `list`, `get`, `create`, `update`, `delete` |
| `zone` | `list` |

## Lingjun

```bash
ecctl schema --list lingjun
```

| Resource | Actions |
|---|---|
| `cluster` | `list`, `get`, `create`, `update`, `delete` |
| `eni` | `list`, `get`, `create`, `update`, `delete` |
| `er` | `list`, `get`, `create`, `update`, `delete` |
| `node-group` | `list`, `get`, `create`, `update`, `delete` |
| `subnet` | `list`, `get`, `create`, `update`, `delete` |
| `vpd` | `list`, `get`, `create`, `update`, `delete` |

## Resource Group

```bash
ecctl schema --list rg
```

| Resource | Actions |
|---|---|
| `admin-setting` | `get`, `update` |
| `associated-transfer` | `list`, `update`, `disable`, `enable` |
| `group` | `list`, `get`, `create`, `update`, `delete` |
| `notification` | `get`, `disable`, `enable` |
| `policy` | `list`, `get`, `create`, `delete`, `attach`, `detach` |
| `resource` | `list`, `update` |
| `role` | `list`, `get`, `create`, `update`, `delete` |
| `service-linked-role` | `create`, `delete` |
| `policy version` | `list`, `get`, `create`, `update`, `delete` |

## Sandbox

```bash
ecctl schema --list sandbox
```

| Resource | Actions |
|---|---|
| `sandbox` | `list`, `get`, `create`, `update`, `delete`, `fork`, `logs`, `metrics`, `pause`, `refresh`, `resume`, `snapshot` |
| `team` | `list`, `get`, `create`, `update`, `delete` |
| `quota` | `list`, `get`, `update`, `delete` |
| `template` | `list`, `get`, `create`, `update`, `delete`, `build-logs`, `build-status`, `publish`, `tag-assign`, `tag-delete`, `tag-list`, `unpublish` |
| `api-key` | `list`, `get`, `create`, `update`, `delete`, `reset` |
| `template-cache` | `list`, `get`, `create`, `delete` |
| `volume` | `list`, `get`, `create`, `update`, `delete` |

`sandbox team`, `sandbox quota`, and their `sbx` aliases use regional FCSandbox OpenAPI with Aliyun profile AK/STS. Quota maps a Team ID to CPU cores and memory GB; it supports get, token-paged list, update, and delete of the quota configuration. Template `create`, `get`, `list`, `update`, and `delete` also support native FCSandbox with explicit `--openapi` and a region; the default template route and sandbox operations retain E2B API-key and endpoint semantics. Native template create/update accept runtime/build configuration and wait for build readiness unless `--no-wait` is supplied.

## Tag

```bash
ecctl schema --list tag
```

| Resource | Actions |
|---|---|
| `associated-resource-rule` | `list`, `create`, `update`, `delete` |
| `policy` | `list`, `get`, `create`, `update`, `delete`, `attach`, `detach` |
| `resource` | `list`, `apply`, `remove` |

## VPC

```bash
ecctl schema --list vpc
```

| Resource | Actions |
|---|---|
| `vpc` | `list`, `get`, `create`, `update`, `delete` |
| `vswitch` | `list`, `get`, `create`, `update`, `delete` |
