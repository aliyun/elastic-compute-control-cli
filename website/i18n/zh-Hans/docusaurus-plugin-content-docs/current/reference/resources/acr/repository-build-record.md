---
generated: true
generated_by: "website/scripts/gen-reference.mjs"
generated_command: "make build && npm --prefix website run gen:reference"
title: acr repository build-record
sidebar_label: repository build-record
description: "管理 ACR 企业版实例内镜像仓库的镜像构建执行（构建记录）"
---

# acr repository build-record

管理 ACR 企业版实例内镜像仓库的镜像构建执行（构建记录）

运行 `ecctl acr repository build-record <action> -h` 查看用法，或 `ecctl schema acr.repository.build-record.<action> --full` 获取该命令完整的结构化规格——每个参数与行为，便于 Agent 读取和填参。

## create

```bash
ecctl acr repository build-record create [flags]
```

按构建规则（--rule）触发镜像构建，或按已有构建记录（--from-record）重跑；默认等待构建进入终态并回读记录

- 类型：`mutation` · 风险：medium
- 同步：等待 `terminal`（waiter `terminal_after_create`，超时 `600s`）；用 `--no-wait` 跳过等待。

| API | 调用时机 | 用途 |
|---|---|---|
| `CreateBuildRecordByRule` | 指定 `--rule` 时 | 执行资源操作。 |
| `CreateBuildRecordByRecord` | 指定 `--from-record` 时 | 执行资源操作。 |
| `GetRepoBuildRecordStatus` | 未指定 `--no-wait` 时 | 轮询等待资源达到目标状态。（重复调用） |
| `GetRepoBuildRecord` | 未指定 `--no-wait` 时 | 读取资源视图。 |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | ACR 企业版实例 ID（InstanceId） |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--repository` | string | ✓ | 镜像仓库 ID（RepoId） |
| `--from-record` | string |  | 重跑来源构建记录 ID（BuildRecordId） |
| `--rule` | string |  | 触发构建的构建规则 ID（BuildRuleId） |

## get

```bash
ecctl acr repository build-record get <id> [flags]
```

获取构建记录详情；--with-status 附加权威构建状态

- 类型：`read` · 风险：low

| API | 调用时机 | 用途 |
|---|---|---|
| `GetRepoBuildRecord` | 每次执行命令时 | 读取资源视图。 |
| `GetRepoBuildRecordStatus` | 指定 `--with-status` 时 | 读取资源视图。 |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | ACR 企业版实例 ID（InstanceId） |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--fields` | string |  | 要包含的资源字段，使用逗号分隔 |
| `--repository` | string |  | 镜像仓库 ID（RepoId） |
| `--with-status` | boolean |  | 附加 GetRepoBuildRecordStatus 返回的权威构建状态（需要 --repository） |

## list

```bash
ecctl acr repository build-record list [flags]
```

按页码分页列出仓库下的构建记录

- 类型：`read` · 风险：low

| API | 调用时机 | 用途 |
|---|---|---|
| `ListRepoBuildRecord` | 每次执行命令时 | 读取资源视图。 |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | ACR 企业版实例 ID（InstanceId） |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--repository` | string | ✓ | 镜像仓库 ID（RepoId） |
| `--fields` | string |  | 要包含的资源字段，使用逗号分隔 |
| `--limit` | integer |  | 每页最多返回的构建记录数量（默认：`100`） |
| `--page` | integer |  | 返回结果页码（默认：`1`） |

## cancel

```bash
ecctl acr repository build-record cancel <id> [flags]
```

取消运行中的构建；默认等待构建进入终态并回读记录

- 类型：`mutation` · 风险：medium
- 同步：等待 `terminal`（waiter `canceled_after_cancel`，超时 `300s`）；用 `--no-wait` 跳过等待。

| API | 调用时机 | 用途 |
|---|---|---|
| `CancelRepoBuildRecord` | 每次执行命令时 | 执行资源操作。 |
| `GetRepoBuildRecordStatus` | 未指定 `--no-wait` 时 | 轮询等待资源达到目标状态。（重复调用） |
| `GetRepoBuildRecord` | 未指定 `--no-wait` 时 | 读取资源视图。 |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | ACR 企业版实例 ID（InstanceId） |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--repository` | string | ✓ | 镜像仓库 ID（RepoId） |

## logs

```bash
ecctl acr repository build-record logs <id> [flags]
```

按行偏移分页读取构建记录的构建日志

- 类型：`read` · 风险：low

| API | 调用时机 | 用途 |
|---|---|---|
| `ListRepoBuildRecordLog` | 每次执行命令时 | 读取资源视图。 |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | ACR 企业版实例 ID（InstanceId） |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--offset` | integer |  | 日志起始行偏移量（向后翻页使用上次偏移量加上返回的每页行数）（默认：`0`） |
| `--repository` | string |  | 镜像仓库 ID（RepoId） |
