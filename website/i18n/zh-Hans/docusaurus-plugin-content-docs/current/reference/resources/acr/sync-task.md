---
generated: true
generated_by: "website/scripts/gen-reference.mjs"
generated_command: "make build && npm --prefix website run gen:reference"
title: acr sync-task
sidebar_label: sync-task
description: "管理 ACR 企业版镜像同步任务执行记录（手动或按规则创建、详情、列表、取消）"
---

# acr sync-task

管理 ACR 企业版镜像同步任务执行记录（手动或按规则创建、详情、列表、取消）

运行 `ecctl acr sync-task <action> -h` 查看用法，或 `ecctl schema acr.sync-task.<action> --full` 获取该命令完整的结构化规格——每个参数与行为，便于 Agent 读取和填参。

## create

```bash
ecctl acr sync-task create [flags]
```

手动或按手动同步规则创建镜像同步任务，等待终态并回读任务详情

- 类型：`mutation` · 风险：medium
- 同步：等待 `settled`（waiter `settled`，超时 `900s`）；用 `--no-wait` 跳过等待。

| API | 调用时机 | 用途 |
|---|---|---|
| `CreateRepoSyncTask` | 未指定 `--rule` 时 | 执行资源操作。 |
| `GetRepoSyncTask` | 未指定 `--rule` 且未指定 `--no-wait` 时 | 轮询等待资源达到目标状态。（重复调用） |
| `CreateRepoSyncTaskByRule` | 指定 `--rule` 时 | 执行资源操作。 |
| `GetRepoSyncTask` | 指定 `--rule` 且未指定 `--no-wait` 时 | 轮询等待资源达到目标状态。（重复调用） |
| `GetRepoSyncTask` | 未指定 `--no-wait` 时 | 读取资源视图。 |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | 源 ACR 企业版实例 ID（InstanceId） |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--repository` | string | ✓ | 源镜像仓库 ID（RepoId） |
| `--tag` | string | ✓ | 待同步的源镜像版本（Tag） |
| `--override` | boolean |  | 强制覆盖目标已存在镜像（Override）；仅显式指定时下发 |
| `--priority` | integer |  | 执行优先级 1~5（Priority；服务端默认 3；越界由服务端拒绝） |
| `--rule` | string |  | 手动同步规则 ID（SyncRuleId；crsr- 前缀）；指定时按规则创建任务 |
| `--target-instance` | string |  | 目标实例 ID（TargetInstanceId） |
| `--target-namespace` | string |  | 目标命名空间名称（TargetNamespace） |
| `--target-region` | string |  | 目标实例地域（TargetRegionId；公共云地域） |
| `--target-repo` | string |  | 目标镜像仓库名称（TargetRepoName） |
| `--target-tag` | string |  | 目标镜像版本（TargetTag） |
| `--target-user-id` | string |  | 跨账号同步时目标实例所属账号 UID（TargetUserId；原样透传） |

## get

```bash
ecctl acr sync-task get <id> [flags]
```

获取镜像同步任务详情

- 类型：`read` · 风险：low

| API | 调用时机 | 用途 |
|---|---|---|
| `GetRepoSyncTask` | 每次执行命令时 | 读取资源视图。 |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | 源 ACR 企业版实例 ID（InstanceId） |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--fields` | string |  | 要包含的资源字段，使用逗号分隔 |

## list

```bash
ecctl acr sync-task list [flags]
```

分页列出源实例的镜像同步任务

- 类型：`read` · 风险：low

| API | 调用时机 | 用途 |
|---|---|---|
| `ListRepoSyncTask` | 每次执行命令时 | 读取资源视图。 |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | 源 ACR 企业版实例 ID（InstanceId） |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--fields` | string |  | 要包含的资源字段，使用逗号分隔 |
| `--filter` | key_value |  | 过滤表达式 key=value（namespace、repo、tag、sync-record） |
| `--limit` | integer |  | 最多返回同步任务数量（默认：`100`） |
| `--page` | integer |  | 返回结果页码（默认：`1`） |

## cancel

```bash
ecctl acr sync-task cancel <id> [flags]
```

取消镜像同步任务，等待进入 CANCELED 并回读任务

- 类型：`mutation` · 风险：medium
- 同步：等待 `CANCELED`（waiter `canceled`，超时 `300s`）；用 `--no-wait` 跳过等待。

| API | 调用时机 | 用途 |
|---|---|---|
| `CancelRepoSyncTask` | 每次执行命令时 | 执行资源操作。 |
| `GetRepoSyncTask` | 未指定 `--no-wait` 时 | 轮询等待资源达到目标状态。（重复调用） |
| `GetRepoSyncTask` | 未指定 `--no-wait` 时 | 返回最终资源视图。（复用等待结果，不额外请求） |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | 源 ACR 企业版实例 ID（InstanceId） |
| `--region` | string | ✓ | Alibaba Cloud region |
