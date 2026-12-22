---
generated: true
generated_by: "website/scripts/gen-reference.mjs"
generated_command: "make build && npm --prefix website run gen:reference"
title: acr namespace
sidebar_label: namespace
description: "管理容器镜像服务企业版命名空间"
---

# acr namespace

管理容器镜像服务企业版命名空间

运行 `ecctl acr namespace <action> -h` 查看用法，或 `ecctl schema acr.namespace.<action> --full` 获取该命令完整的结构化规格——每个参数与行为，便于 Agent 读取和填参。

## create

```bash
ecctl acr namespace create [flags]
```

创建命名空间

- 类型：`mutation` · 风险：medium

| API | 调用时机 | 用途 |
|---|---|---|
| `CreateNamespace` | 每次执行命令时 | 执行资源操作。 |
| `GetNamespace` | 每次执行命令时 | 读取资源视图。 |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | ACR 企业版实例 ID |
| `--name` | string | ✓ | 命名空间名称 |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--auto-create-repo` | boolean |  | 推送镜像时自动创建仓库 |
| `--default-repo-configuration` | object |  | 默认仓库配置，JSON 对象或 @file |

## update

```bash
ecctl acr namespace update <name> [flags]
```

更新命名空间属性

- 类型：`mutation` · 风险：medium

| API | 调用时机 | 用途 |
|---|---|---|
| `UpdateNamespace` | 每次执行命令时 | 执行资源操作。 |
| `GetNamespace` | 每次执行命令时 | 读取资源视图。 |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | ACR 企业版实例 ID |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--auto-create-repo` | boolean |  | 推送镜像时自动创建仓库 |
| `--default-repo-configuration` | object |  | 默认仓库配置，JSON 对象或 @file |

## delete

```bash
ecctl acr namespace delete <name> [flags]
```

删除命名空间。空命名空间检查与删除是两次独立的 API 调用：即使不加 --force，也不是原子的「仅空才删」操作，检查与删除之间其他客户端新建的仓库或推送的镜像仍可能被服务端级联删除。删除前请暂停面向该命名空间的流水线、自动建仓与其他写入者。

- 类型：`mutation` · 风险：high
- 同步：等待 `absent`（waiter `absent_after_delete`，超时 `300s`）；用 `--no-wait` 跳过等待。

| API | 调用时机 | 用途 |
|---|---|---|
| `ListRepository` | 未指定 `--force` 时 | 未加 --force 删除前确认命名空间为空；确有仓库或无法证空时拒绝删除 |
| `DeleteNamespace` | 未指定 `--force` 时 | 执行资源操作。 |
| `DeleteNamespace` | 指定 `--force` 时 | 执行资源操作。 |
| `GetNamespace` | 未指定 `--no-wait` 时 | 轮询等待资源达到目标状态。（重复调用） |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | ACR 企业版实例 ID |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--force` | boolean |  | 允许级联删除命名空间下的仓库与镜像（默认：`false`） |

## get

```bash
ecctl acr namespace get <name> [flags]
```

获取命名空间

- 类型：`read` · 风险：low

| API | 调用时机 | 用途 |
|---|---|---|
| `GetNamespace` | 每次执行命令时 | 读取资源视图。 |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | ACR 企业版实例 ID |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--fields` | string |  | 要包含的资源字段，使用逗号分隔 |

## list

```bash
ecctl acr namespace list [flags]
```

列出命名空间

- 类型：`read` · 风险：low

| API | 调用时机 | 用途 |
|---|---|---|
| `ListNamespace` | 每次执行命令时 | 读取资源视图。 |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | ACR 企业版实例 ID |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--fields` | string |  | 要包含的资源字段，使用逗号分隔 |
| `--filter` | key_value |  | 过滤表达式 key=value |
| `--limit` | integer |  | 最多返回命名空间数量（默认：`100`） |
| `--page` | integer |  | 返回结果页码（默认：`1`） |
