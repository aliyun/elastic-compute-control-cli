---
generated: true
generated_by: "website/scripts/gen-reference.mjs"
generated_command: "make build && npm --prefix website run gen:reference"
title: acr instance privatelink-endpoint
sidebar_label: instance privatelink-endpoint
description: "管理经 PrivateLink 终端节点服务私网访问 ACR 企业版实例的终端节点连接"
---

# acr instance privatelink-endpoint

管理经 PrivateLink 终端节点服务私网访问 ACR 企业版实例的终端节点连接

运行 `ecctl acr instance privatelink-endpoint <action> -h` 查看用法，或 `ecctl schema acr.instance.privatelink-endpoint.<action> --full` 获取该命令完整的结构化规格——每个参数与行为，便于 Agent 读取和填参。

## create

```bash
ecctl acr instance privatelink-endpoint create [flags]
```

在客户端 VPC 中创建 PrivateLink 终端节点连接

- 类型：`mutation` · 风险：medium
- 同步：等待 `RUNNING`（waiter `running_after_create`，超时 `300s`）；用 `--no-wait` 跳过等待。

| API | 调用时机 | 用途 |
|---|---|---|
| `CreatePrivateLinkEndpoint` | 每次执行命令时 | 执行资源操作。 |
| `GetPrivateLinkEndpoint` | 未指定 `--no-wait` 时 | 轮询等待资源达到目标状态。（重复调用） |
| `GetPrivateLinkEndpoint` | 未指定 `--no-wait` 时 | 返回最终资源视图。（复用等待结果，不额外请求） |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | ACR 企业版实例 ID（InstanceId） |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--service` | string | ✓ | PrivateLink 终端节点服务 ID（ServiceId） |
| `--sg` | string | ✓ | 终端节点关联的安全组 ID（SecurityGroupId） |
| `--vpc` | string | ✓ | 终端节点所在专有网络 ID（VpcId） |
| `--zone` | object | ✓ | 终端节点的可用区映射；每项将一个可用区绑定到一个交换机 |

## delete

```bash
ecctl acr instance privatelink-endpoint delete <id> [flags]
```

删除 PrivateLink 终端节点连接

- 类型：`mutation` · 风险：high
- 同步：等待 `absent`（waiter `absent_after_delete`，超时 `300s`）；用 `--no-wait` 跳过等待。

| API | 调用时机 | 用途 |
|---|---|---|
| `DeletePrivateLinkEndpoint` | 每次执行命令时 | 执行资源操作。 |
| `GetPrivateLinkEndpoint` | 未指定 `--no-wait` 时 | 轮询等待资源达到目标状态。（重复调用） |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | ACR 企业版实例 ID（InstanceId） |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--service` | string | ✓ | PrivateLink 终端节点服务 ID（ServiceId） |

## get

```bash
ecctl acr instance privatelink-endpoint get <id> [flags]
```

获取 PrivateLink 终端节点连接

- 类型：`read` · 风险：low

| API | 调用时机 | 用途 |
|---|---|---|
| `GetPrivateLinkEndpoint` | 每次执行命令时 | 读取资源视图。 |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | ACR 企业版实例 ID（InstanceId） |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--service` | string | ✓ | PrivateLink 终端节点服务 ID（ServiceId） |
| `--fields` | string |  | 要包含的资源字段，使用逗号分隔 |

## list

```bash
ecctl acr instance privatelink-endpoint list [flags]
```

列出实例的 PrivateLink 终端节点连接

- 类型：`read` · 风险：low

| API | 调用时机 | 用途 |
|---|---|---|
| `ListPrivateLinkEndpoints` | 每次执行命令时 | 读取资源视图。 |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | ACR 企业版实例 ID（InstanceId） |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--fields` | string |  | 要包含的资源字段，使用逗号分隔 |
| `--filter` | key_value |  | 过滤表达式 key=value |
| `--limit` | integer |  | 每页最多返回的终端节点连接数（1~30）（默认：`30`） |
| `--next-token` | string |  | 下一页查询 Token |
