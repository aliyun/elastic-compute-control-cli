---
generated: true
generated_by: "website/scripts/gen-reference.mjs"
generated_command: "make build && npm --prefix website run gen:reference"
title: acr rule
sidebar_label: rule
description: "管理 ACR 企业版规则（仓库源码构建与 Webhook 触发器；实例扫描、云原生交付链、制品订阅、制品生命周期、镜像同步、存储域名路由），由 --rule-type 选择类型"
---

# acr rule

管理 ACR 企业版规则（仓库源码构建与 Webhook 触发器；实例扫描、云原生交付链、制品订阅、制品生命周期、镜像同步、存储域名路由），由 --rule-type 选择类型

运行 `ecctl acr rule <action> -h` 查看用法，或 `ecctl schema acr.rule.<action> --full` 获取该命令完整的结构化规格——每个参数与行为，便于 Agent 读取和填参。

## create

```bash
ecctl acr rule create [flags]
```

创建所选 --rule-type 类型的规则

- 类型：`mutation` · 风险：medium

| API | 调用时机 | 用途 |
|---|---|---|
| `CreateRepoBuildRule` | `--rule-type` 等于 `build` 时 | 执行资源操作。 |
| `CreateRepoTrigger` | `--rule-type` 等于 `trigger` 时 | 执行资源操作。 |
| `CreateScanRule` | `--rule-type` 等于 `scan` 时 | 执行资源操作。 |
| `CreateChain` | `--rule-type` 等于 `chain` 时 | 执行资源操作。 |
| `CreateArtifactSubscriptionRule` | `--rule-type` 等于 `subscription` 时 | 执行资源操作。 |
| `CreateArtifactLifecycleRule` | `--rule-type` 等于 `lifecycle` 时 | 执行资源操作。 |
| `CreateRepoSyncRule` | `--rule-type` 等于 `sync` 时 | 执行资源操作。 |
| `CreateStorageDomainRoutingRule` | `--rule-type` 等于 `storage-domain-routing` 时 | 执行资源操作。 |
| `GetScanRule` | `--rule-type` 等于 `scan` 时 | 读取资源视图。 |
| `GetChain` | `--rule-type` 等于 `chain` 时 | 读取资源视图。 |
| `GetArtifactSubscriptionRule` | `--rule-type` 等于 `subscription` 时 | 读取资源视图。 |
| `GetArtifactLifecycleRule` | `--rule-type` 等于 `lifecycle` 时 | 读取资源视图。 |
| `GetStorageDomainRoutingRule` | `--rule-type` 等于 `storage-domain-routing` 时 | 读取资源视图。 |
| `ListRepoBuildRule` | （`--rule-type` 等于 `build` 或 `--rule-type` 等于 `trigger` 或 `--rule-type` 等于 `sync`）且 `--rule-type` 等于 `build` 时 | 跨页按 BuildRuleId 精确匹配回读新建的构建规则。（重复调用） |
| `ListRepoTrigger` | （`--rule-type` 等于 `build` 或 `--rule-type` 等于 `trigger` 或 `--rule-type` 等于 `sync`）且 `--rule-type` 等于 `trigger` 时 | 按 TriggerId 精确匹配回读新建的触发器。（重复调用） |
| `ListRepoSyncRule` | （`--rule-type` 等于 `build` 或 `--rule-type` 等于 `trigger` 或 `--rule-type` 等于 `sync`）且 `--rule-type` 等于 `sync` 时 | 跨页按 SyncRuleId 精确匹配回读新建的同步规则。（重复调用） |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | ACR 企业版实例 ID（InstanceId；sync 规则为源实例 ID） |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--rule-type` | string | ✓ | 要操作的规则类型 |
| `--accelerate` | boolean |  | 是否使用加速订阅链路（公测能力） |
| `--auto` | boolean |  | 生命周期规则是否按周期自动执行 |
| `--build-args` | string |  | 构建参数 key=value（可重复，最多 20 个） |
| `--chain-config` | string |  | 交付链配置 JSON 字符串（透传，不逐节点建模） |
| `--description` | string |  | 交付链描述 |
| `--dockerfile-location` | string |  | Dockerfile 所在的构建上下文目录 |
| `--dockerfile-name` | string |  | Dockerfile 文件名称 |
| `--enable-delete-tag` | boolean |  | 开启生命周期版本清理（与 enable_delete_untagged_manifest 互斥） |
| `--enable-delete-untagged-manifest` | boolean |  | 开启无标签制品清理（与 enable_delete_tag 互斥） |
| `--image-tag` | string |  | 构建产出的目标镜像版本 |
| `--link-id` | string |  | 自定义同步链路 ID |
| `--namespace` | string |  | 命名空间名称（chain RepoNamespaceName / subscription、lifecycle、sync NamespaceName） |
| `--namespace-filter` | string |  | 同步源命名空间过滤（仅 INSTANCE 范围有效） |
| `--namespaces` | string_array |  | 扫描规则作用的命名空间列表（JSON 数组） |
| `--override` | boolean |  | 订阅镜像是否覆盖已有镜像 |
| `--platform` | string_array |  | 订阅镜像平台列表（例如 linux/amd64） |
| `--platforms` | string |  | 构建目标镜像架构（可重复） |
| `--priority` | integer |  | 同步规则优先级（1-5，云侧默认 3） |
| `--push-name` | string |  | 触发构建的分支或 Tag 名称（支持正则） |
| `--push-type` | string |  | 触发构建的源码推送类型 |
| `--repo` | string |  | 仓库名称（RepoName） |
| `--repo-filter` | string |  | 同步源仓库过滤（INSTANCE/NAMESPACE 范围有效） |
| `--repo-names` | string_array |  | 扫描规则作用的仓库列表（JSON 数组） |
| `--repo-tag-filter-pattern` | string |  | 扫描规则仓库版本过滤表达式 |
| `--repository` | string |  | 镜像仓库 ID（RepoId；仅 build 与 trigger 规则必填） |
| `--retention-tag-count` | integer |  | 保留的最新版本数量（enable_delete_tag 为 true 时必填） |
| `--route` | object |  | 要创建的存储域名路由条目（可重复 --route；内联 key=value、JSON 对象或 @file）；自然键为 (endpoint_type, instance_domain) |
| `--rule-name` | string |  | 规则名称（scan RuleName / chain Name / sync SyncRuleName） |
| `--scan-scope` | string |  | 扫描规则作用范围 |
| `--scan-type` | string |  | 扫描规则类型（云侧默认 VUL；不可经 update 修改） |
| `--schedule-time` | string |  | 生命周期自动执行周期（auto 为 true 时必填） |
| `--scope` | string |  | 制品生命周期清理范围 |
| `--scope-exclude` | string_array |  | 不被交付链执行的仓库名列表 |
| `--source-namespace` | string |  | 制品订阅来源命名空间（DOCKER_HUB 云侧默认 library；其他来源必填） |
| `--source-provider` | string |  | 制品订阅来源平台 |
| `--source-repo` | string |  | 制品订阅来源仓库名称 |
| `--sync-scope` | string |  | 同步规则作用范围 |
| `--sync-trigger` | string |  | 同步触发方式；仅显式给出时转发，省略以保留服务端语义 |
| `--tag-count` | integer |  | 订阅的最新版本数量（与 tag_regexp 同时使用） |
| `--tag-filter` | string |  | 同步版本过滤正则表达式 |
| `--tag-list` | string_array |  | 显式订阅的版本列表（最多 10 个；与 tag_regexp/tag_count 互斥） |
| `--tag-regexp` | string |  | 版本正则表达式（subscription/lifecycle TagRegexp） |
| `--target-instance` | string |  | 同步目标实例 ID |
| `--target-namespace` | string |  | 同步目标命名空间名称 |
| `--target-region` | string |  | 同步目标地域 ID |
| `--target-repo` | string |  | 同步目标仓库名称 |
| `--target-user-id` | string |  | 同步目标账号 ID（跨账号同步必填） |
| `--trigger-name` | string |  | Webhook 触发器名称 |
| `--trigger-tag` | string |  | 版本匹配表达式，形态随 trigger-type 变化（TAG_LIST 为 JSON 数组字符串、TAG_REG_EXP 为正则、ALL 为空） |
| `--trigger-type` | string |  | 触发器匹配类型（trigger ALL/TAG_LIST/TAG_REG_EXP）或扫描触发方式（scan MANUAL/AUTO）；枚举随 --rule-type 变化 |
| `--trigger-url` | string |  | Webhook 回调地址（敏感值） |

## update

```bash
ecctl acr rule update <id> [flags]
```

更新所选 --rule-type 类型的规则（sync 规则不支持更新，请删除后重建；storage-domain-routing 先读取当前路由表，未指定的条目基于该预检快照保留；完整路由表为非原子替换，并发更新可能相互覆盖，请将同一规则的更新跨 CLI、控制台与自动化串行执行）

- 类型：`mutation` · 风险：medium

| API | 调用时机 | 用途 |
|---|---|---|
| `UpdateRepoBuildRule` | `--rule-type` 等于 `build` 时 | 执行资源操作。 |
| `UpdateRepoTrigger` | `--rule-type` 等于 `trigger` 时 | 执行资源操作。 |
| `UpdateScanRule` | `--rule-type` 等于 `scan` 时 | 执行资源操作。 |
| `GetChain` | `--rule-type` 等于 `chain` 时 | 更新前读取现有交付链，以在全量替换时保留未指定的字段。 |
| `UpdateChain` | `--rule-type` 等于 `chain` 时 | 执行资源操作。 |
| `UpdateArtifactSubscriptionRule` | `--rule-type` 等于 `subscription` 时 | 执行资源操作。 |
| `UpdateArtifactLifecycleRule` | `--rule-type` 等于 `lifecycle` 时 | 执行资源操作。 |
| `GetStorageDomainRoutingRule` | `--rule-type` 等于 `storage-domain-routing` 时 | 应用请求的 + 与 - 路由变更前读取当前路由表。 |
| `UpdateStorageDomainRoutingRule` | `--rule-type` 等于 `storage-domain-routing` 时 | 执行资源操作。 |
| `GetScanRule` | `--rule-type` 等于 `scan` 时 | 读取资源视图。 |
| `GetChain` | `--rule-type` 等于 `chain` 时 | 读取资源视图。 |
| `GetArtifactSubscriptionRule` | `--rule-type` 等于 `subscription` 时 | 读取资源视图。 |
| `GetArtifactLifecycleRule` | `--rule-type` 等于 `lifecycle` 时 | 读取资源视图。 |
| `GetStorageDomainRoutingRule` | `--rule-type` 等于 `storage-domain-routing` 时 | 读取资源视图。 |
| `ListRepoBuildRule` | （`--rule-type` 等于 `build` 或 `--rule-type` 等于 `trigger` 或 `--rule-type` 等于 `sync`）且 `--rule-type` 等于 `build` 时 | 跨页按 BuildRuleId 精确匹配回读更新后的构建规则。（重复调用） |
| `ListRepoTrigger` | （`--rule-type` 等于 `build` 或 `--rule-type` 等于 `trigger` 或 `--rule-type` 等于 `sync`）且 `--rule-type` 等于 `trigger` 时 | 按 TriggerId 精确匹配回读更新后的触发器。（重复调用） |
| `ListRepoSyncRule` | （`--rule-type` 等于 `build` 或 `--rule-type` 等于 `trigger` 或 `--rule-type` 等于 `sync`）且 `--rule-type` 等于 `sync` 时 | 跨页按 SyncRuleId 精确匹配回读更新后的同步规则。（重复调用） |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | ACR 企业版实例 ID（InstanceId；sync 规则为源实例 ID） |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--rule-type` | string | ✓ | 要操作的规则类型 |
| `--accelerate` | boolean |  | 是否使用加速订阅链路（公测能力） |
| `--auto` | boolean |  | 生命周期规则是否按周期自动执行 |
| `--build-args` | string |  | 构建参数 key=value（可重复，最多 20 个） |
| `--chain-config` | string |  | 交付链配置 JSON 字符串（透传，不逐节点建模） |
| `--description` | string |  | 交付链描述 |
| `--dockerfile-location` | string |  | Dockerfile 所在的构建上下文目录 |
| `--dockerfile-name` | string |  | Dockerfile 文件名称 |
| `--enable-delete-tag` | boolean |  | 开启生命周期版本清理（与 enable_delete_untagged_manifest 互斥） |
| `--enable-delete-untagged-manifest` | boolean |  | 开启无标签制品清理（与 enable_delete_tag 互斥） |
| `--image-tag` | string |  | 构建产出的目标镜像版本 |
| `--link-id` | string |  | 自定义同步链路 ID |
| `--namespace` | string |  | 命名空间名称（chain RepoNamespaceName / subscription、lifecycle、sync NamespaceName） |
| `--namespace-filter` | string |  | 同步源命名空间过滤（仅 INSTANCE 范围有效） |
| `--namespaces` | string_array |  | 扫描规则作用的命名空间列表（JSON 数组） |
| `--override` | boolean |  | 订阅镜像是否覆盖已有镜像 |
| `--platform` | string_array |  | 订阅镜像平台列表（例如 linux/amd64） |
| `--platforms` | string |  | 构建目标镜像架构（可重复） |
| `--priority` | integer |  | 同步规则优先级（1-5，云侧默认 3） |
| `--push-name` | string |  | 触发构建的分支或 Tag 名称（支持正则） |
| `--push-type` | string |  | 触发构建的源码推送类型 |
| `--repo` | string |  | 仓库名称（RepoName） |
| `--repo-filter` | string |  | 同步源仓库过滤（INSTANCE/NAMESPACE 范围有效） |
| `--repo-names` | string_array |  | 扫描规则作用的仓库列表（JSON 数组） |
| `--repo-tag-filter-pattern` | string |  | 扫描规则仓库版本过滤表达式 |
| `--repository` | string |  | 镜像仓库 ID（RepoId；仅 build 与 trigger 规则必填） |
| `--retention-tag-count` | integer |  | 保留的最新版本数量（enable_delete_tag 为 true 时必填） |
| `--route` | string |  | 存储域名路由变更（可重复 --route）；+ 按 endpoint-type、instance-domain、storage-domain 新增或更新条目，- 按 endpoint-type、instance-domain 删除条目；未指定的条目基于预检读取的快照保留，完整路由表为非原子替换（并发更新可能相互覆盖，请串行执行同一规则的更新） |
| `--rule-name` | string |  | 规则名称（scan RuleName / chain Name / sync SyncRuleName） |
| `--scan-scope` | string |  | 扫描规则作用范围 |
| `--schedule-time` | string |  | 生命周期自动执行周期（auto 为 true 时必填） |
| `--scope` | string |  | 制品生命周期清理范围 |
| `--scope-exclude` | string_array |  | 不被交付链执行的仓库名列表 |
| `--source-namespace` | string |  | 制品订阅来源命名空间（DOCKER_HUB 云侧默认 library；其他来源必填） |
| `--source-provider` | string |  | 制品订阅来源平台 |
| `--source-repo` | string |  | 制品订阅来源仓库名称 |
| `--sync-scope` | string |  | 同步规则作用范围 |
| `--sync-trigger` | string |  | 同步触发方式；仅显式给出时转发，省略以保留服务端语义 |
| `--tag-count` | integer |  | 订阅的最新版本数量（与 tag_regexp 同时使用） |
| `--tag-filter` | string |  | 同步版本过滤正则表达式 |
| `--tag-list` | string_array |  | 显式订阅的版本列表（最多 10 个；与 tag_regexp/tag_count 互斥） |
| `--tag-regexp` | string |  | 版本正则表达式（subscription/lifecycle TagRegexp） |
| `--target-instance` | string |  | 同步目标实例 ID |
| `--target-namespace` | string |  | 同步目标命名空间名称 |
| `--target-region` | string |  | 同步目标地域 ID |
| `--target-repo` | string |  | 同步目标仓库名称 |
| `--target-user-id` | string |  | 同步目标账号 ID（跨账号同步必填） |
| `--trigger-name` | string |  | Webhook 触发器名称 |
| `--trigger-tag` | string |  | 版本匹配表达式，形态随 trigger-type 变化（TAG_LIST 为 JSON 数组字符串、TAG_REG_EXP 为正则、ALL 为空） |
| `--trigger-type` | string |  | 触发器匹配类型（trigger ALL/TAG_LIST/TAG_REG_EXP）或扫描触发方式（scan MANUAL/AUTO）；枚举随 --rule-type 变化 |
| `--trigger-url` | string |  | Webhook 回调地址（敏感值） |

## delete

```bash
ecctl acr rule delete <id> [flags]
```

删除所选 --rule-type 类型的规则，并等待其不存在

- 类型：`mutation` · 风险：high
- 同步：等待 `absent`（waiter `scan_absent_after_delete`，超时 `300s`）；用 `--no-wait` 跳过等待。

| API | 调用时机 | 用途 |
|---|---|---|
| `DeleteRepoBuildRule` | `--rule-type` 等于 `build` 时 | 执行资源操作。 |
| `DeleteRepoTrigger` | `--rule-type` 等于 `trigger` 时 | 执行资源操作。 |
| `DeleteScanRule` | `--rule-type` 等于 `scan` 时 | 执行资源操作。 |
| `DeleteChain` | `--rule-type` 等于 `chain` 时 | 执行资源操作。 |
| `DeleteArtifactSubscriptionRule` | `--rule-type` 等于 `subscription` 时 | 执行资源操作。 |
| `DeleteArtifactLifecycleRule` | `--rule-type` 等于 `lifecycle` 时 | 执行资源操作。 |
| `DeleteRepoSyncRule` | `--rule-type` 等于 `sync` 时 | 执行资源操作。 |
| `DeleteStorageDomainRoutingRule` | `--rule-type` 等于 `storage-domain-routing` 时 | 执行资源操作。 |
| `GetScanRule` | `--rule-type` 等于 `scan` 且未指定 `--no-wait` 时 | 轮询等待资源达到目标状态。（重复调用） |
| `GetChain` | `--rule-type` 等于 `chain` 且未指定 `--no-wait` 时 | 轮询等待资源达到目标状态。（重复调用） |
| `GetArtifactSubscriptionRule` | `--rule-type` 等于 `subscription` 且未指定 `--no-wait` 时 | 轮询等待资源达到目标状态。（重复调用） |
| `GetArtifactLifecycleRule` | `--rule-type` 等于 `lifecycle` 且未指定 `--no-wait` 时 | 轮询等待资源达到目标状态。（重复调用） |
| `GetStorageDomainRoutingRule` | `--rule-type` 等于 `storage-domain-routing` 且未指定 `--no-wait` 时 | 轮询等待资源达到目标状态。（重复调用） |
| `ListRepoBuildRule` | （`--rule-type` 等于 `build` 或 `--rule-type` 等于 `trigger` 或 `--rule-type` 等于 `sync`）且未指定 `--no-wait` 且 `--rule-type` 等于 `build` 时 | 跨页按 BuildRuleId 精确匹配，等待构建规则不存在。（重复调用） |
| `ListRepoTrigger` | （`--rule-type` 等于 `build` 或 `--rule-type` 等于 `trigger` 或 `--rule-type` 等于 `sync`）且未指定 `--no-wait` 且 `--rule-type` 等于 `trigger` 时 | 按 TriggerId 精确匹配，等待触发器不存在。（重复调用） |
| `ListRepoSyncRule` | （`--rule-type` 等于 `build` 或 `--rule-type` 等于 `trigger` 或 `--rule-type` 等于 `sync`）且未指定 `--no-wait` 且 `--rule-type` 等于 `sync` 时 | 跨页按 SyncRuleId 精确匹配，等待同步规则不存在。（重复调用） |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | ACR 企业版实例 ID（InstanceId；sync 规则为源实例 ID） |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--rule-type` | string | ✓ | 要操作的规则类型 |
| `--repository` | string |  | 镜像仓库 ID（RepoId；仅 build 与 trigger 规则必填） |

## get

```bash
ecctl acr rule get <id> [flags]
```

获取所选 --rule-type 类型的规则（storage-domain-routing 可省略规则 ID 读取实例级路由）

- 类型：`read` · 风险：low

| API | 调用时机 | 用途 |
|---|---|---|
| `GetScanRule` | `--rule-type` 等于 `scan` 时 | 读取资源视图。 |
| `GetChain` | `--rule-type` 等于 `chain` 时 | 读取资源视图。 |
| `GetArtifactSubscriptionRule` | `--rule-type` 等于 `subscription` 时 | 读取资源视图。 |
| `GetArtifactLifecycleRule` | `--rule-type` 等于 `lifecycle` 时 | 读取资源视图。 |
| `GetStorageDomainRoutingRule` | `--rule-type` 等于 `storage-domain-routing` 时 | 读取资源视图。 |
| `ListRepoBuildRule` | （`--rule-type` 等于 `build` 或 `--rule-type` 等于 `trigger` 或 `--rule-type` 等于 `sync`）且 `--rule-type` 等于 `build` 时 | 在仓库内跨页按 BuildRuleId 精确匹配查找构建规则。（重复调用） |
| `ListRepoTrigger` | （`--rule-type` 等于 `build` 或 `--rule-type` 等于 `trigger` 或 `--rule-type` 等于 `sync`）且 `--rule-type` 等于 `trigger` 时 | 在仓库内按 TriggerId 精确匹配查找触发器。（重复调用） |
| `ListRepoSyncRule` | （`--rule-type` 等于 `build` 或 `--rule-type` 等于 `trigger` 或 `--rule-type` 等于 `sync`）且 `--rule-type` 等于 `sync` 时 | 在源实例内跨页按 SyncRuleId 精确匹配查找同步规则。（重复调用） |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | ACR 企业版实例 ID（InstanceId；sync 规则为源实例 ID） |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--rule-type` | string | ✓ | 要操作的规则类型 |
| `--fields` | string |  | 要包含的资源字段，使用逗号分隔 |
| `--repository` | string |  | 镜像仓库 ID（RepoId；仅 build 与 trigger 规则必填） |

## list

```bash
ecctl acr rule list [flags]
```

列出所选 --rule-type 类型的规则（storage-domain-routing 无列表接口，请使用 get）

- 类型：`read` · 风险：low

| API | 调用时机 | 用途 |
|---|---|---|
| `ListRepoBuildRule` | `--rule-type` 等于 `build` 时 | 读取资源视图。 |
| `ListRepoTrigger` | `--rule-type` 等于 `trigger` 时 | 读取资源视图。 |
| `ListScanRule` | `--rule-type` 等于 `scan` 时 | 读取资源视图。 |
| `ListChain` | `--rule-type` 等于 `chain` 时 | 读取资源视图。 |
| `ListArtifactSubscriptionRule` | `--rule-type` 等于 `subscription` 时 | 读取资源视图。 |
| `ListArtifactLifecycleRule` | `--rule-type` 等于 `lifecycle` 时 | 读取资源视图。 |
| `ListRepoSyncRule` | `--rule-type` 等于 `sync` 时 | 读取资源视图。 |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | ACR 企业版实例 ID（InstanceId；sync 规则为源实例 ID） |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--rule-type` | string | ✓ | 要操作的规则类型 |
| `--fields` | string |  | 要包含的资源字段，使用逗号分隔 |
| `--filter` | key_value |  | 过滤表达式 key=value |
| `--limit` | integer |  | 每页最多返回规则数量（仅分页规则类型）（默认：`100`） |
| `--page` | integer |  | 返回结果页码（仅分页规则类型）（默认：`1`） |
| `--repository` | string |  | 镜像仓库 ID（RepoId；仅 build 与 trigger 规则必填） |
