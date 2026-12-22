---
generated: true
generated_by: "website/scripts/gen-reference.mjs"
generated_command: "make build && npm --prefix website run gen:reference"
title: acr instance privatelink-endpoint-service
sidebar_label: instance privatelink-endpoint-service
description: "管理容器镜像服务企业版实例的 PrivateLink 终端节点服务"
---

# acr instance privatelink-endpoint-service

管理容器镜像服务企业版实例的 PrivateLink 终端节点服务

运行 `ecctl acr instance privatelink-endpoint-service <action> -h` 查看用法，或 `ecctl schema acr.instance.privatelink-endpoint-service.<action> --full` 获取该命令完整的结构化规格——每个参数与行为，便于 Agent 读取和填参。

## create

```bash
ecctl acr instance privatelink-endpoint-service create [flags]
```

开通实例的终端节点访问控制，创建 PrivateLink 终端节点服务

- 类型：`mutation` · 风险：medium
- 同步：等待 `RUNNING`（waiter `running_after_create`，超时 `1200s`）；用 `--no-wait` 跳过等待。

| API | 调用时机 | 用途 |
|---|---|---|
| `CreatePrivateLinkEndpointService` | 每次执行命令时 | 执行资源操作。 |
| `GetPrivateLinkEndpointService` | 未指定 `--no-wait` 时 | 轮询等待资源达到目标状态。（重复调用） |
| `GetPrivateLinkEndpointService` | 每次执行命令时 | 读取资源视图。 |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | ACR 企业版实例 ID |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--module-name` | string |  | 配置终端节点访问的模块；当前仅 Registry（默认：`Registry`） |

## delete

```bash
ecctl acr instance privatelink-endpoint-service delete <id> [flags]
```

删除终端节点服务。空终端节点检查与删除是两次独立的 API 调用：即使不加 --force，也不是原子的「仅空才删」操作，检查与删除之间其他客户端新建的终端节点仍由服务端删除行为决定。--force 跳过检查并显式接受该行为。

- 类型：`mutation` · 风险：high
- 同步：等待 `absent`（waiter `absent_after_delete`，超时 `300s`）；用 `--no-wait` 跳过等待。

| API | 调用时机 | 用途 |
|---|---|---|
| `ListPrivateLinkEndpoints` | 未指定 `--force` 时 | 未加 --force 删除前确认终端节点服务为空；确有终端节点或无法证空时拒绝删除 |
| `DeletePrivateLinkEndpointService` | 未指定 `--force` 时 | 执行资源操作。 |
| `DeletePrivateLinkEndpointService` | 指定 `--force` 时 | 执行资源操作。 |
| `GetPrivateLinkEndpointService` | 未指定 `--no-wait` 时 | 轮询等待资源达到目标状态。（重复调用） |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | ACR 企业版实例 ID |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--force` | boolean |  | 跳过空终端节点检查，接受服务端删除行为（默认：`false`） |

## get

```bash
ecctl acr instance privatelink-endpoint-service get <id> [flags]
```

获取终端节点服务

- 类型：`read` · 风险：low

| API | 调用时机 | 用途 |
|---|---|---|
| `GetPrivateLinkEndpointService` | 每次执行命令时 | 读取资源视图。 |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | ACR 企业版实例 ID |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--fields` | string |  | 要包含的资源字段，使用逗号分隔 |

## list

```bash
ecctl acr instance privatelink-endpoint-service list [flags]
```

列出实例的终端节点服务

- 类型：`read` · 风险：low

| API | 调用时机 | 用途 |
|---|---|---|
| `ListPrivateLinkEndpointServices` | 每次执行命令时 | 读取资源视图。 |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | ACR 企业版实例 ID |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--fields` | string |  | 要包含的资源字段，使用逗号分隔 |
| `--limit` | integer |  | 最多返回终端节点服务数量（默认：`30`） |
| `--next-token` | string |  | 下一页查询 Token |
