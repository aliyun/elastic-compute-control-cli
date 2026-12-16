---
generated: true
generated_by: "website/scripts/gen-reference.mjs"
generated_command: "make build && npm --prefix website run gen:reference"
title: acr instance endpoint
sidebar_label: instance endpoint
description: "管理 ACR 企业版实例的网络访问入口（公网 / VPC）"
---

# acr instance endpoint

管理 ACR 企业版实例的网络访问入口（公网 / VPC）

运行 `ecctl acr instance endpoint <action> -h` 查看用法，或 `ecctl schema acr.instance.endpoint.<action> --full` 获取该命令完整的结构化规格——每个参数与行为，便于 Agent 读取和填参。

## update

```bash
ecctl acr instance endpoint update <endpoint-type> [flags]
```

更新入口属性（公网白名单或关联 VPC）

- 类型：`mutation` · 风险：medium
- 同步：等待 `matched`（waiter `vpcs_linked`，超时 `300s`）；用 `--no-wait` 跳过等待。

| API | 调用时机 | 用途 |
|---|---|---|
| `CreateInstanceEndpointAclPolicy` | `&lt;endpoint-type>` 等于 `internet` 且 `--acl-entry` 中包含以 `+` 为前缀的值时 | 执行资源操作。 |
| `DeleteInstanceEndpointAclPolicy` | `&lt;endpoint-type>` 等于 `internet` 且 `--acl-entry` 中包含以 `-` 为前缀的值时 | 执行资源操作。 |
| `CreateInstanceVpcEndpointLinkedVpc` | `&lt;endpoint-type>` 等于 `vpc` 且 `--linked-vpc` 中包含以 `+` 为前缀的值时 | 执行资源操作。 |
| `DeleteInstanceVpcEndpointLinkedVpc` | `&lt;endpoint-type>` 等于 `vpc` 且 `--linked-vpc` 中包含以 `-` 为前缀的值时 | 执行资源操作。 |
| `GetInstanceVpcEndpoint` | `&lt;endpoint-type>` 等于 `vpc` 且 `--linked-vpc` 中包含以 `+` 为前缀的值且未指定 `--no-wait` 时 | 轮询等待资源达到目标状态。（重复调用） |
| `GetInstanceVpcEndpoint` | `&lt;endpoint-type>` 等于 `vpc` 且 `--linked-vpc` 中包含以 `-` 为前缀的值且未指定 `--no-wait` 时 | 轮询等待资源达到目标状态。（重复调用） |
| `GetInstanceEndpoint` | `&lt;endpoint-type>` 等于 `internet` 时 | 读取资源视图。 |
| `GetInstanceVpcEndpoint` | `&lt;endpoint-type>` 等于 `vpc` 时 | 读取资源视图。 |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | ACR 企业版实例 ID（InstanceId） |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--acl-entry` | string |  | 公网白名单变更，+ 前缀添加或 - 前缀删除 CIDR；带说明用内联对象 +entry=&lt;cidr>,comment=&lt;text> |
| `--create-dns-record` | boolean |  | 仅在添加 VPC 关联时生效。默认值 false 表示不自动创建 PrivateZone 服务关联角色。若角色已存在，仍会自动创建 DNS 解析记录。设为 true 时，ACR 会按需创建该角色，并自动创建解析记录。 |
| `--linked-vpc` | string |  | 关联 VPC 变更，+ 前缀关联或 - 前缀解除关联，格式 +vpc=&lt;vpc-id>,vswitch=&lt;vsw-id> |
| `--module` | string |  | 入口所属的访问模块（默认：`Registry`） |

## get

```bash
ecctl acr instance endpoint get <endpoint-type> [flags]
```

获取实例访问入口

- 类型：`read` · 风险：low

| API | 调用时机 | 用途 |
|---|---|---|
| `GetInstanceEndpoint` | `&lt;endpoint-type>` 等于 `internet` 时 | 读取资源视图。 |
| `GetInstanceVpcEndpoint` | `&lt;endpoint-type>` 等于 `vpc` 时 | 读取资源视图。 |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | ACR 企业版实例 ID（InstanceId） |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--fields` | string |  | 要包含的资源字段，使用逗号分隔 |
| `--module` | string |  | 入口所属的访问模块（默认：`Registry`） |

## list

```bash
ecctl acr instance endpoint list [flags]
```

列出实例某模块的网络访问入口

- 类型：`read` · 风险：low

| API | 调用时机 | 用途 |
|---|---|---|
| `ListInstanceEndpoint` | 每次执行命令时 | 读取资源视图。 |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | ACR 企业版实例 ID（InstanceId） |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--fields` | string |  | 要包含的资源字段，使用逗号分隔 |
| `--module` | string |  | 入口所属的访问模块（默认：`Registry`） |

## disable

```bash
ecctl acr instance endpoint disable [flags]
```

关闭公网入口

- 类型：`mutation` · 风险：medium
- 同步：等待 `false`（waiter `internet_disabled`，超时 `300s`）；用 `--no-wait` 跳过等待。

| API | 调用时机 | 用途 |
|---|---|---|
| `UpdateInstanceEndpointStatus` | 每次执行命令时 | 执行资源操作。 |
| `GetInstanceEndpoint` | 未指定 `--no-wait` 时 | 轮询等待资源达到目标状态。（重复调用） |
| `GetInstanceEndpoint` | 未指定 `--no-wait` 时 | 读取资源视图。 |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | ACR 企业版实例 ID（InstanceId） |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--module` | string |  | 入口所属的访问模块（默认：`Registry`） |

## enable

```bash
ecctl acr instance endpoint enable [flags]
```

开启公网入口

- 类型：`mutation` · 风险：medium
- 同步：等待 `true`（waiter `internet_enabled`，超时 `300s`）；用 `--no-wait` 跳过等待。

| API | 调用时机 | 用途 |
|---|---|---|
| `UpdateInstanceEndpointStatus` | 每次执行命令时 | 执行资源操作。 |
| `GetInstanceEndpoint` | 未指定 `--no-wait` 时 | 轮询等待资源达到目标状态。（重复调用） |
| `GetInstanceEndpoint` | 未指定 `--no-wait` 时 | 读取资源视图。 |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | ACR 企业版实例 ID（InstanceId） |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--module` | string |  | 入口所属的访问模块（默认：`Registry`） |
