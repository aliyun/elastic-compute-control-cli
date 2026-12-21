---
title: 资源覆盖
description: ecctl 公开暴露的产品、资源和动作。
---

# 资源覆盖

本文反映以下命令列出的公开命令面：

```bash
ecctl schema --list
ecctl capabilities --output json
```

下文按产品列出资源和动作。每个章节开头的命令可用于重新生成对应列表。

本文以 `main` 分支为准。已安装版本的命令面可能不同；请用已安装的 ecctl 运行
`ecctl schema --list <product>` 查看其实际支持的资源与动作。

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
| `inspect` | 分组命令 |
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

ACK 集群命令可以使用产品级短写：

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

实例 `create` 为付费订阅企业版实例，`delete` 为退订释放；
`delete --delete-option default-oss-bucket` 可在释放后可选清理该实例的空默认
OSS Bucket。计费、退订与清理细节见[实例参考](./resources/acr/instance.md)。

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

## 灵骏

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

## 资源组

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

| 资源 | 操作 |
|---|---|
| `sandbox` | `list`, `get`, `create`, `update`, `delete`, `fork`, `logs`, `metrics`, `pause`, `refresh`, `resume`, `snapshot` |
| `team` | `list`, `get`, `create`, `update`, `delete` |
| `quota` | `list`, `get`, `update`, `delete` |
| `template` | `list`, `get`, `create`, `update`, `delete`, `build-logs`, `build-status`, `publish`, `tag-assign`, `tag-delete`, `tag-list`, `unpublish` |
| `api-key` | `list`, `get`, `create`, `update`, `delete`, `reset` |
| `template-cache` | `list`, `get`, `create`, `delete` |
| `volume` | `list`, `get`, `create`, `update`, `delete` |

`sandbox team`、`sandbox quota` 及其 `sbx` 别名使用地域 FCSandbox OpenAPI 和 Aliyun profile AK/STS。Quota 以团队 ID 标识配额，CPU 单位为核，内存单位为 GB；支持查询、token 分页列表、配置及删除配额配置。模板的 `create`、`get`、`list`、`update`、`delete` 可通过显式 `--openapi` 和地域调用原生 FCSandbox；默认模板路由与 sandbox 操作保持 E2B API Key 和端点语义。原生模板创建/更新支持运行时与构建配置，默认等待构建就绪，`--no-wait` 仅返回受理结果。

## 标签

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
