---
generated: true
generated_by: "website/scripts/gen-reference.mjs"
generated_command: "make build && npm --prefix website run gen:reference"
title: acr repository release
sidebar_label: repository release
description: "管理 ACR 企业版实例内 Chart 仓库下的 Helm Chart 版本"
---

# acr repository release

管理 ACR 企业版实例内 Chart 仓库下的 Helm Chart 版本

运行 `ecctl acr repository release <action> -h` 查看用法，或 `ecctl schema acr.repository.release.<action> --full` 获取该命令完整的结构化规格——每个参数与行为，便于 Agent 读取和填参。

## delete

```bash
ecctl acr repository release delete <release> [flags]
```

删除单个 Chart 版本。未加 --force 时 CLI 逐页查询 ListChartRelease 确认目标 (chart, release) 存在：扫描穷尽确认版本不存在时返回 NotFound，页数守卫用尽仍无法确认不存在时返回 IncompletePagination。预检与删除是两次独立的 API 调用：即使不加 --force，也不是原子的「仅存在才删」操作，检查与删除之间其他客户端重建的版本仍可能被服务端删除。删除前请暂停向该仓库推送的写入者。--force 跳过 CLI 存在性预检，结果由删除 API 决定；不改变精确删除单个版本的语义。

- 类型：`mutation` · 风险：high
- 同步：等待 `absent`（waiter `absent_after_delete`，超时 `300s`）；用 `--no-wait` 跳过等待。

| API | 调用时机 | 用途 |
|---|---|---|
| `ListChartRelease` | `--force` 不等于 `true` 时 | 未加 --force 删除前，逐页确认目标 (chart, release) 存在。 |
| `DeleteChartRelease` | 每次执行命令时 | 执行资源操作。 |
| `ListChartRelease` | 未指定 `--no-wait` 时 | 跨页按 (chart, release) 二元组客户端精确匹配，等待目标版本不存在。（重复调用） |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--chart` | string | ✓ | 版本所属的 Chart 名称（Chart） |
| `--instance` | string | ✓ | ACR 企业版实例 ID（InstanceId） |
| `--namespace` | string | ✓ | 仓库所属的 Chart 命名空间名称（RepoNamespaceName） |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--repository` | string | ✓ | Chart 仓库名称（RepoName） |
| `--force` | boolean |  | 跳过存在性预检，删除结果由删除 API 决定（默认：`false`） |

## list

```bash
ecctl acr repository release list [flags]
```

列出 Chart 仓库下的 Chart 版本

- 类型：`read` · 风险：low

| API | 调用时机 | 用途 |
|---|---|---|
| `ListChartRelease` | 每次执行命令时 | 读取资源视图。 |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | ACR 企业版实例 ID（InstanceId） |
| `--namespace` | string | ✓ | 仓库所属的 Chart 命名空间名称（RepoNamespaceName） |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--repository` | string | ✓ | Chart 仓库名称（RepoName） |
| `--fields` | string |  | 要包含的资源字段，使用逗号分隔 |
| `--filter` | key_value |  | 过滤表达式 key=value |
| `--limit` | integer |  | 最多返回 Chart 版本数量（默认：`100`） |
| `--page` | integer |  | 返回结果页码（默认：`1`） |
