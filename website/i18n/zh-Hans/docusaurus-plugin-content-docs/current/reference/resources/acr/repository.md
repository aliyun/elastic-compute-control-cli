---
generated: true
generated_by: "website/scripts/gen-reference.mjs"
generated_command: "make build && npm --prefix website run gen:reference"
title: acr repository
sidebar_label: repository
description: "管理 ACR 企业版实例内的镜像仓库"
---

# acr repository

管理 ACR 企业版实例内的镜像仓库

运行 `ecctl acr repository <action> -h` 查看用法，或 `ecctl schema acr.repository.<action> --full` 获取该命令完整的结构化规格——每个参数与行为，便于 Agent 读取和填参。

## create

```bash
ecctl acr repository create [flags]
```

创建镜像仓库

- 类型：`mutation` · 风险：medium

| API | 调用时机 | 用途 |
|---|---|---|
| `CreateRepository` | 每次执行命令时 | 执行资源操作。 |
| `GetRepository` | 每次执行命令时 | 读取资源视图。 |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | ACR 企业版实例 ID（InstanceId） |
| `--name` | string | ✓ | 仓库名称（RepoName） |
| `--namespace` | string | ✓ | 仓库命名空间名称（RepoNamespaceName） |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--repo-type` | string | ✓ | 仓库可见性 |
| `--summary` | string | ✓ | 仓库摘要 |
| `--detail` | string |  | 仓库详细描述 |
| `--tag-immutability` | boolean |  | 除 latest 外的镜像版本是否不可覆盖 |

## update

```bash
ecctl acr repository update <id> [flags]
```

更新镜像仓库

- 类型：`mutation` · 风险：medium

| API | 调用时机 | 用途 |
|---|---|---|
| `GetRepository` | 未指定 `&lt;id>` 且指定 `--namespace` 且指定 `--name` 时 | 更新仓库前，将命名空间与名称对解析为 RepoId。 |
| `UpdateRepository` | 每次执行命令时 | 执行资源操作。 |
| `GetRepository` | 每次执行命令时 | 读取资源视图。 |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | ACR 企业版实例 ID（InstanceId） |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--repo-type` | string | ✓ | 仓库可见性 |
| `--summary` | string | ✓ | 仓库摘要 |
| `--detail` | string |  | 仓库详细描述 |
| `--name` | string |  | 仓库名称（RepoName） |
| `--namespace` | string |  | 仓库命名空间名称（RepoNamespaceName） |
| `--tag-immutability` | boolean |  | 除 latest 外的镜像版本是否不可覆盖 |

## delete

```bash
ecctl acr repository delete <id> [flags]
```

删除镜像仓库。空仓库检查与删除是两次独立的 API 调用：即使不加 --force，也不是原子的「仅空才删」操作，检查与删除之间其他客户端推送的镜像仍可能被服务端级联删除。删除前请暂停向该仓库推送镜像的流水线与其他写入者。

- 类型：`mutation` · 风险：high

| API | 调用时机 | 用途 |
|---|---|---|
| `GetRepository` | 未指定 `&lt;id>` 且指定 `--namespace` 且指定 `--name` 时 | 删除仓库前，将命名空间与名称对解析为 RepoId。 |
| `ListRepoTag` | `--force` 不等于 `true` 时 | 未加 --force 删除前，逐页确认仓库内没有镜像。 |
| `DeleteRepository` | 每次执行命令时 | 执行资源操作。 |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | ACR 企业版实例 ID（InstanceId） |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--force` | boolean |  | 跳过空仓库检查，并确认删除仓库会一并删除其下所有镜像（默认：`false`） |
| `--name` | string |  | 仓库名称（RepoName） |
| `--namespace` | string |  | 仓库命名空间名称（RepoNamespaceName） |

## get

```bash
ecctl acr repository get <id> [flags]
```

获取镜像仓库

- 类型：`read` · 风险：low

| API | 调用时机 | 用途 |
|---|---|---|
| `GetRepository` | 每次执行命令时 | 读取资源视图。 |
| `ListRepoTag` | 指定 `--with-tags` 时 | 读取资源视图。 |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | ACR 企业版实例 ID（InstanceId） |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--fields` | string |  | 要包含的资源字段，使用逗号分隔 |
| `--name` | string |  | 仓库名称（RepoName） |
| `--namespace` | string |  | 仓库命名空间名称（RepoNamespaceName） |
| `--with-tags` | boolean |  | 附带仓库的镜像版本（Tag）列表 |

## list

```bash
ecctl acr repository list [flags]
```

列出镜像仓库

- 类型：`read` · 风险：low

| API | 调用时机 | 用途 |
|---|---|---|
| `ListRepository` | 每次执行命令时 | 读取资源视图。 |
| `ListRepoTag` | 指定 `--filter tag=` 时 | 对当前页每个仓库逐页调用 ListRepoTag，仅保留含有指定名称镜像版本的仓库。（重复调用） |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | ACR 企业版实例 ID（InstanceId） |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--fields` | string |  | 要包含的资源字段，使用逗号分隔 |
| `--filter` | key_value |  | 过滤表达式 key=value |
| `--limit` | integer |  | 最多返回仓库数量（默认：`100`） |
| `--next-token` | string |  | 下一页查询 Token |
