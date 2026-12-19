---
generated: true
generated_by: "website/scripts/gen-reference.mjs"
generated_command: "make build && npm --prefix website run gen:reference"
title: acr repository artifact-build-rule
sidebar_label: repository artifact-build-rule
description: "管理 ACR 企业版实例内镜像仓库的加速镜像构建规则"
---

# acr repository artifact-build-rule

管理 ACR 企业版实例内镜像仓库的加速镜像构建规则

运行 `ecctl acr repository artifact-build-rule <action> -h` 查看用法，或 `ecctl schema acr.repository.artifact-build-rule.<action> --full` 获取该命令完整的结构化规格——每个参数与行为，便于 Agent 读取和填参。

## create

```bash
ecctl acr repository artifact-build-rule create [flags]
```

为镜像仓库创建加速镜像构建规则

- 类型：`mutation` · 风险：medium

| API | 调用时机 | 用途 |
|---|---|---|
| `CreateArtifactBuildRule` | 每次执行命令时 | 执行资源操作。 |
| `GetArtifactBuildRule` | 每次执行命令时 | 读取资源视图。 |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | ACR 企业版实例 ID（InstanceId） |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--repository` | string | ✓ | 规则作用域的仓库 ID（ScopeId） |
| `--parameters` | object |  | 附加参数，JSON 对象或 @file |

## get

```bash
ecctl acr repository artifact-build-rule get <id> [flags]
```

获取加速镜像构建规则

- 类型：`read` · 风险：low

| API | 调用时机 | 用途 |
|---|---|---|
| `GetArtifactBuildRule` | 每次执行命令时 | 读取资源视图。 |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | ACR 企业版实例 ID（InstanceId） |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--repository` | string | ✓ | 规则作用域的仓库 ID（ScopeId） |
| `--fields` | string |  | 要包含的资源字段，使用逗号分隔 |
