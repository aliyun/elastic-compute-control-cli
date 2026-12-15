---
generated: true
generated_by: "website/scripts/gen-reference.mjs"
generated_command: "make build && npm --prefix website run gen:reference"
title: acr chart
sidebar_label: chart
description: "管理 ACR 企业版实例内的 Helm Chart 命名空间与仓库"
---

# acr chart

管理 ACR 企业版实例内的 Helm Chart 命名空间与仓库

运行 `ecctl acr chart <action> -h` 查看用法，或 `ecctl schema acr.chart.<action> --full` 获取该命令完整的结构化规格——每个参数与行为，便于 Agent 读取和填参。

## create

```bash
ecctl acr chart create [flags]
```

创建 Chart 命名空间或仓库

- 类型：`mutation` · 风险：medium

| API | 调用时机 | 用途 |
|---|---|---|
| `CreateChartNamespace` | `--chart-type` 等于 `namespace` 时 | 执行资源操作。 |
| `CreateChartRepository` | `--chart-type` 等于 `repository` 时 | 执行资源操作。 |
| `GetChartNamespace` | `--chart-type` 等于 `namespace` 时 | 读取资源视图。 |
| `GetChartRepository` | `--chart-type` 等于 `repository` 时 | 读取资源视图。 |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--chart-type` | string | ✓ | 要操作的 Chart 对象类型 |
| `--instance` | string | ✓ | ACR 企业版实例 ID（InstanceId） |
| `--name` | string | ✓ | Chart 命名空间名称或 Chart 仓库名称 |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--auto-create-repo` | boolean |  | 推送 Chart 时自动创建仓库（仅 namespace 类型） |
| `--default-repo-type` | string |  | 自动创建仓库的默认类型（仅 namespace 类型） |
| `--namespace` | string |  | 仓库所属的 Chart 命名空间名称（仅 repository 类型） |
| `--repo-type` | string |  | Chart 仓库可见性（仅 repository 类型） |
| `--summary` | string |  | Chart 仓库摘要（仅 repository 类型） |

## update

```bash
ecctl acr chart update <name> [flags]
```

更新 Chart 命名空间或仓库属性

- 类型：`mutation` · 风险：medium

| API | 调用时机 | 用途 |
|---|---|---|
| `UpdateChartNamespace` | `--chart-type` 等于 `namespace` 时 | 执行资源操作。 |
| `UpdateChartRepository` | `--chart-type` 等于 `repository` 时 | 执行资源操作。 |
| `GetChartNamespace` | `--chart-type` 等于 `namespace` 时 | 读取资源视图。 |
| `GetChartRepository` | `--chart-type` 等于 `repository` 时 | 读取资源视图。 |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--chart-type` | string | ✓ | 要操作的 Chart 对象类型 |
| `--instance` | string | ✓ | ACR 企业版实例 ID（InstanceId） |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--auto-create-repo` | boolean |  | 推送 Chart 时自动创建仓库（仅 namespace 类型） |
| `--default-repo-type` | string |  | 自动创建仓库的默认类型（仅 namespace 类型） |
| `--namespace` | string |  | 仓库所属的 Chart 命名空间名称（仅 repository 类型） |
| `--repo-type` | string |  | Chart 仓库可见性（仅 repository 类型） |
| `--summary` | string |  | Chart 仓库摘要（仅 repository 类型） |

## delete

```bash
ecctl acr chart delete <name> [flags]
```

删除 Chart 命名空间或仓库。未加 --force 时 CLI 逐页查询下层集合（命名空间查仓库、仓库查 Chart 版本），非空或无法确认为空时拒绝删除。空检查与删除是两次独立的 API 调用：即使不加 --force，也不是原子的「仅空才删」操作，检查与删除之间其他客户端新建的子对象仍可能被服务端级联删除。删除前请暂停面向该对象的写入者。--force 跳过 CLI 空检查，级联结果由删除 API 决定。

- 类型：`mutation` · 风险：high
- 同步：等待 `absent`（waiter `absent_after_delete_namespace`，超时 `300s`）；用 `--no-wait` 跳过等待。

| API | 调用时机 | 用途 |
|---|---|---|
| `ListChartRepository` | `--chart-type` 等于 `namespace` 且未指定 `--force` 且 `--force` 不等于 `true` 时 | 未加 --force 删除前，逐页确认 Chart 命名空间下没有仓库。 |
| `DeleteChartNamespace` | `--chart-type` 等于 `namespace` 且未指定 `--force` 时 | 执行资源操作。 |
| `DeleteChartNamespace` | `--chart-type` 等于 `namespace` 且指定 `--force` 时 | 执行资源操作。 |
| `GetChartRepository` | `--chart-type` 等于 `repository` 且未指定 `--force` 且 `--force` 不等于 `true` 时 | 解析仓库 RepoId，供 Chart 版本预检做客户端作用域复核。 |
| `ListChartRelease` | `--chart-type` 等于 `repository` 且未指定 `--force` 且 `--force` 不等于 `true` 时 | 未加 --force 删除前，逐页确认 Chart 仓库下没有 Chart 版本。 |
| `DeleteChartRepository` | `--chart-type` 等于 `repository` 且未指定 `--force` 时 | 执行资源操作。 |
| `DeleteChartRepository` | `--chart-type` 等于 `repository` 且指定 `--force` 时 | 执行资源操作。 |
| `GetChartNamespace` | `--chart-type` 等于 `namespace` 且未指定 `--no-wait` 时 | 轮询等待资源达到目标状态。（重复调用） |
| `GetChartRepository` | `--chart-type` 等于 `repository` 且未指定 `--no-wait` 时 | 轮询等待资源达到目标状态。（重复调用） |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--chart-type` | string | ✓ | 要操作的 Chart 对象类型 |
| `--instance` | string | ✓ | ACR 企业版实例 ID（InstanceId） |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--force` | boolean |  | 跳过空集合检查，级联结果由删除 API 决定（默认：`false`） |
| `--namespace` | string |  | 仓库所属的 Chart 命名空间名称（仅 repository 类型） |

## get

```bash
ecctl acr chart get <name> [flags]
```

获取 Chart 命名空间或仓库

- 类型：`read` · 风险：low

| API | 调用时机 | 用途 |
|---|---|---|
| `GetChartNamespace` | `--chart-type` 等于 `namespace` 时 | 读取资源视图。 |
| `GetChartRepository` | `--chart-type` 等于 `repository` 时 | 读取资源视图。 |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--chart-type` | string | ✓ | 要操作的 Chart 对象类型 |
| `--instance` | string | ✓ | ACR 企业版实例 ID（InstanceId） |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--fields` | string |  | 要包含的资源字段，使用逗号分隔 |
| `--namespace` | string |  | 仓库所属的 Chart 命名空间名称（仅 repository 类型） |

## list

```bash
ecctl acr chart list [flags]
```

列出 Chart 命名空间或仓库

- 类型：`read` · 风险：low

| API | 调用时机 | 用途 |
|---|---|---|
| `ListChartNamespace` | `--chart-type` 等于 `namespace` 时 | 读取资源视图。 |
| `ListChartRepository` | `--chart-type` 等于 `repository` 时 | 读取资源视图。 |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--chart-type` | string | ✓ | 要操作的 Chart 对象类型 |
| `--instance` | string | ✓ | ACR 企业版实例 ID（InstanceId） |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--fields` | string |  | 要包含的资源字段，使用逗号分隔 |
| `--filter` | key_value |  | 过滤表达式 key=value |
| `--limit` | integer |  | 最多返回 Chart 对象数量（默认：`100`） |
| `--namespace` | string |  | 仓库所属的 Chart 命名空间名称（仅 repository 类型） |
| `--page` | integer |  | 返回结果页码（默认：`1`） |
