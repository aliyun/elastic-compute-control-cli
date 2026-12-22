---
generated: true
generated_by: "website/scripts/gen-reference.mjs"
generated_command: "make build && npm --prefix website run gen:reference"
title: acr artifact-subscription-task
sidebar_label: artifact-subscription-task
description: "触发并追踪 ACR 企业版实例的制品订阅任务"
---

# acr artifact-subscription-task

触发并追踪 ACR 企业版实例的制品订阅任务

运行 `ecctl acr artifact-subscription-task <action> -h` 查看用法，或 `ecctl schema acr.artifact-subscription-task.<action> --full` 获取该命令完整的结构化规格——每个参数与行为，便于 Agent 读取和填参。

## create

```bash
ecctl acr artifact-subscription-task create [flags]
```

按订阅规则触发一次制品订阅

- 类型：`mutation` · 风险：medium
- 同步：等待 `COMPLETED`（waiter `completed_after_create`，超时 `600s`）；用 `--no-wait` 跳过等待。

| API | 调用时机 | 用途 |
|---|---|---|
| `CreateArtifactSubscriptionTask` | 每次执行命令时 | 执行资源操作。 |
| `GetArtifactSubscriptionTask` | 未指定 `--no-wait` 时 | 轮询等待资源达到目标状态。（重复调用） |
| `GetArtifactSubscriptionTask` | 未指定 `--no-wait` 时 | 返回最终资源视图。（复用等待结果，不额外请求） |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | ACR 企业版实例 ID（InstanceId） |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--rule` | string | ✓ | 触发任务的制品订阅规则 ID（RuleId） |

## get

```bash
ecctl acr artifact-subscription-task get <id> [flags]
```

获取订阅任务，可附带全部逐版本结果

- 类型：`read` · 风险：low

| API | 调用时机 | 用途 |
|---|---|---|
| `GetArtifactSubscriptionTask` | 每次执行命令时 | 读取资源视图。 |
| `GetArtifactSubscriptionTaskResult` | 指定 `--with-results` 时 | 跨结果分页聚合该任务的全部逐版本订阅结果。（重复调用） |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | ACR 企业版实例 ID（InstanceId） |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--fields` | string |  | 要包含的资源字段，使用逗号分隔 |
| `--with-results` | boolean |  | 附带该任务的全部逐版本订阅结果 |

## list

```bash
ecctl acr artifact-subscription-task list [flags]
```

列出实例的订阅任务

- 类型：`read` · 风险：low

| API | 调用时机 | 用途 |
|---|---|---|
| `ListArtifactSubscriptionTask` | 每次执行命令时 | 读取资源视图。 |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | ACR 企业版实例 ID（InstanceId） |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--fields` | string |  | 要包含的资源字段，使用逗号分隔 |
| `--limit` | integer |  | 最多返回订阅任务数量（默认：`100`） |
| `--page` | integer |  | 返回结果页码（默认：`1`） |
