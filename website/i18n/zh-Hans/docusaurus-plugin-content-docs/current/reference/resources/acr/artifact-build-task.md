---
generated: true
generated_by: "website/scripts/gen-reference.mjs"
generated_command: "make build && npm --prefix website run gen:reference"
title: acr artifact-build-task
sidebar_label: artifact-build-task
description: "查询 ACR 企业版实例内加速制品构建任务（ArtifactBuildTask）的详情与构建日志并取消任务；区别于加速镜像构建规则（BuildRuleId）与镜像仓库源码构建记录（BuildRecordId）"
---

# acr artifact-build-task

查询 ACR 企业版实例内加速制品构建任务（ArtifactBuildTask）的详情与构建日志并取消任务；区别于加速镜像构建规则（BuildRuleId）与镜像仓库源码构建记录（BuildRecordId）

运行 `ecctl acr artifact-build-task <action> -h` 查看用法，或 `ecctl schema acr.artifact-build-task.<action> --full` 获取该命令完整的结构化规格——每个参数与行为，便于 Agent 读取和填参。

## get

```bash
ecctl acr artifact-build-task get <build-task-id> [flags]
```

查询加速镜像构建任务详情

- 类型：`read` · 风险：low

| API | 调用时机 | 用途 |
|---|---|---|
| `GetArtifactBuildTask` | 每次执行命令时 | 读取资源视图。 |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | ACR 企业版实例 ID（InstanceId） |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--fields` | string |  | 要包含的资源字段，使用逗号分隔 |

## cancel

```bash
ecctl acr artifact-build-task cancel <build-task-id> [flags]
```

取消加速制品构建任务；是否允许取消由服务端裁定，默认等待任务到达契约终态（SUCCESS/FAILED/CANCELED）后回读

- 类型：`mutation` · 风险：medium
- 同步：等待 `terminal`（waiter `terminal_after_cancel`，超时 `300s`）；用 `--no-wait` 跳过等待。

| API | 调用时机 | 用途 |
|---|---|---|
| `CancelArtifactBuildTask` | 每次执行命令时 | 执行资源操作。 |
| `GetArtifactBuildTask` | 未指定 `--no-wait` 时 | 轮询等待资源达到目标状态。（重复调用） |
| `GetArtifactBuildTask` | 每次执行命令时 | 读取资源视图。 |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | ACR 企业版实例 ID（InstanceId） |
| `--region` | string | ✓ | Alibaba Cloud region |

## logs

```bash
ecctl acr artifact-build-task logs <build-task-id> [flags]
```

按页码分页读取加速镜像构建任务的构建日志

- 类型：`read` · 风险：low

| API | 调用时机 | 用途 |
|---|---|---|
| `ListArtifactBuildTaskLog` | 每次执行命令时 | 读取资源视图。 |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | ACR 企业版实例 ID（InstanceId） |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--limit` | integer |  | 每页最多返回的日志条数（PageSize，服务端上限 100）（默认：`100`） |
| `--page` | integer |  | 返回的日志页码（Page）（默认：`1`） |
