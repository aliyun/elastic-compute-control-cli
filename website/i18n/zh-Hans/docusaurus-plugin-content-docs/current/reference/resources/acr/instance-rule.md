---
generated: true
generated_by: "website/scripts/gen-reference.mjs"
generated_command: "make build && npm --prefix website run gen:reference"
title: acr instance rule
sidebar_label: instance rule
description: "管理 ACR 企业版实例规则（扫描、云原生交付链、制品订阅、制品生命周期、镜像同步），由 --rule-type 选择类型"
---

# acr instance rule

管理 ACR 企业版实例规则（扫描、云原生交付链、制品订阅、制品生命周期、镜像同步），由 --rule-type 选择类型

运行 `ecctl acr instance rule <action> -h` 查看用法，或 `ecctl schema acr.instance.rule.<action> --full` 获取该命令完整的结构化规格——每个参数与行为，便于 Agent 读取和填参。

## create

```bash
ecctl acr instance rule create [flags]
```

创建所选 --rule-type 类型的实例规则

- 类型：`mutation` · 风险：medium

| API | 调用时机 | 用途 |
|---|---|---|
| `CreateScanRule` | `--rule-type` 等于 `scan` 时 | 执行资源操作。 |
| `GetScanRule` | `--rule-type` 等于 `scan` 时 | 读取资源视图。 |
| `CreateChain` | `--rule-type` 等于 `chain` 时 | 执行资源操作。 |
| `GetChain` | `--rule-type` 等于 `chain` 时 | 读取资源视图。 |
| `CreateArtifactSubscriptionRule` | `--rule-type` 等于 `subscription` 时 | 执行资源操作。 |
| `GetArtifactSubscriptionRule` | `--rule-type` 等于 `subscription` 时 | 读取资源视图。 |
| `CreateArtifactLifecycleRule` | `--rule-type` 等于 `lifecycle` 时 | 执行资源操作。 |
| `GetArtifactLifecycleRule` | `--rule-type` 等于 `lifecycle` 时 | 读取资源视图。 |
| `CreateRepoSyncRule` | `--rule-type` 等于 `sync` 时 | 执行资源操作。 |
| `ListRepoSyncRule` | `--rule-type` 等于 `sync` 时 | 在源实例同步规则分页中精确定位 SyncRuleId，再回读或删除。 |
| `ListRepoSyncRule` | `--rule-type` 等于 `sync` 时 | 执行资源操作。 |
| `ListRepoSyncRule` | `--rule-type` 等于 `sync` 时 | 读取资源视图。 |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | ACR 企业版实例 ID（InstanceId；sync 规则为源实例 ID） |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--rule-type` | string | ✓ | 要操作的规则类型 |
| `--accelerate` | boolean |  | 是否使用加速订阅链路（公测能力） |
| `--auto` | boolean |  | 生命周期规则是否按周期自动执行 |
| `--chain-config` | string |  | 交付链配置 JSON 字符串（透传，不逐节点建模） |
| `--description` | string |  | 交付链描述 |
| `--enable-delete-tag` | boolean |  | 开启生命周期版本清理（与 enable_delete_untagged_manifest 互斥） |
| `--enable-delete-untagged-manifest` | boolean |  | 开启无标签制品清理（与 enable_delete_tag 互斥） |
| `--link-id` | string |  | 自定义同步链路 ID |
| `--namespace` | string |  | 命名空间名称（chain RepoNamespaceName / subscription、lifecycle、sync NamespaceName） |
| `--namespace-filter` | string |  | 同步源命名空间过滤（仅 INSTANCE 范围有效） |
| `--namespaces` | string_array |  | 扫描规则作用的命名空间列表（JSON 数组） |
| `--override` | boolean |  | 订阅镜像是否覆盖已有镜像 |
| `--platform` | string_array |  | 订阅镜像平台列表（例如 linux/amd64） |
| `--priority` | integer |  | 同步规则优先级（1-5，云侧默认 3） |
| `--repo` | string |  | 仓库名称（RepoName） |
| `--repo-filter` | string |  | 同步源仓库过滤（INSTANCE/NAMESPACE 范围有效） |
| `--repo-names` | string_array |  | 扫描规则作用的仓库列表（JSON 数组） |
| `--repo-tag-filter-pattern` | string |  | 扫描规则仓库版本过滤表达式 |
| `--retention-tag-count` | integer |  | 保留的最新版本数量 |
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
| `--trigger-type` | string |  | 扫描触发方式 |

## update

```bash
ecctl acr instance rule update <id> [flags]
```

更新所选 --rule-type 类型的实例规则（sync 规则不支持更新，请删除后重建）

- 类型：`mutation` · 风险：medium

| API | 调用时机 | 用途 |
|---|---|---|
| `UpdateScanRule` | `--rule-type` 等于 `scan` 时 | 执行资源操作。 |
| `GetScanRule` | `--rule-type` 等于 `scan` 时 | 读取资源视图。 |
| `GetChain` | `--rule-type` 等于 `chain` 时 | 更新前读取现有交付链，以在全量替换时保留未指定的字段。 |
| `UpdateChain` | `--rule-type` 等于 `chain` 时 | 执行资源操作。 |
| `GetChain` | `--rule-type` 等于 `chain` 时 | 读取资源视图。 |
| `UpdateArtifactSubscriptionRule` | `--rule-type` 等于 `subscription` 时 | 执行资源操作。 |
| `GetArtifactSubscriptionRule` | `--rule-type` 等于 `subscription` 时 | 读取资源视图。 |
| `UpdateArtifactLifecycleRule` | `--rule-type` 等于 `lifecycle` 时 | 执行资源操作。 |
| `GetArtifactLifecycleRule` | `--rule-type` 等于 `lifecycle` 时 | 读取资源视图。 |
| `ListRepoSyncRule` | `--rule-type` 等于 `sync` 时 | 执行资源操作。 |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | ACR 企业版实例 ID（InstanceId；sync 规则为源实例 ID） |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--rule-type` | string | ✓ | 要操作的规则类型 |
| `--accelerate` | boolean |  | 是否使用加速订阅链路（公测能力） |
| `--auto` | boolean |  | 生命周期规则是否按周期自动执行 |
| `--chain-config` | string |  | 交付链配置 JSON 字符串（透传，不逐节点建模） |
| `--description` | string |  | 交付链描述 |
| `--enable-delete-tag` | boolean |  | 开启生命周期版本清理（与 enable_delete_untagged_manifest 互斥） |
| `--enable-delete-untagged-manifest` | boolean |  | 开启无标签制品清理（与 enable_delete_tag 互斥） |
| `--link-id` | string |  | 自定义同步链路 ID |
| `--namespace` | string |  | 命名空间名称（chain RepoNamespaceName / subscription、lifecycle、sync NamespaceName） |
| `--namespace-filter` | string |  | 同步源命名空间过滤（仅 INSTANCE 范围有效） |
| `--namespaces` | string_array |  | 扫描规则作用的命名空间列表（JSON 数组） |
| `--override` | boolean |  | 订阅镜像是否覆盖已有镜像 |
| `--platform` | string_array |  | 订阅镜像平台列表（例如 linux/amd64） |
| `--priority` | integer |  | 同步规则优先级（1-5，云侧默认 3） |
| `--repo` | string |  | 仓库名称（RepoName） |
| `--repo-filter` | string |  | 同步源仓库过滤（INSTANCE/NAMESPACE 范围有效） |
| `--repo-names` | string_array |  | 扫描规则作用的仓库列表（JSON 数组） |
| `--repo-tag-filter-pattern` | string |  | 扫描规则仓库版本过滤表达式 |
| `--retention-tag-count` | integer |  | 保留的最新版本数量 |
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
| `--trigger-type` | string |  | 扫描触发方式 |

## delete

```bash
ecctl acr instance rule delete <id> [flags]
```

删除所选 --rule-type 类型的实例规则，并等待其不存在

- 类型：`mutation` · 风险：high
- 同步：等待 `absent`（waiter `scan_absent_after_delete`，超时 `300s`）；用 `--no-wait` 跳过等待。

| API | 调用时机 | 用途 |
|---|---|---|
| `ListRepoSyncRule` | `--rule-type` 等于 `sync` 且未指定 `--no-wait` 时 | 在源实例同步规则分页中精确定位 SyncRuleId，再回读或删除。 |
| `ListRepoSyncRule` | `--rule-type` 等于 `sync` 且未指定 `--no-wait` 时 | 执行资源操作。 |
| `DeleteScanRule` | `--rule-type` 等于 `scan` 时 | 执行资源操作。 |
| `DeleteChain` | `--rule-type` 等于 `chain` 时 | 执行资源操作。 |
| `DeleteArtifactSubscriptionRule` | `--rule-type` 等于 `subscription` 时 | 执行资源操作。 |
| `DeleteArtifactLifecycleRule` | `--rule-type` 等于 `lifecycle` 时 | 执行资源操作。 |
| `DeleteRepoSyncRule` | `--rule-type` 等于 `sync` 时 | 执行资源操作。 |
| `GetScanRule` | `--rule-type` 等于 `scan` 且未指定 `--no-wait` 时 | 轮询等待资源达到目标状态。（重复调用） |
| `GetChain` | `--rule-type` 等于 `chain` 且未指定 `--no-wait` 时 | 轮询等待资源达到目标状态。（重复调用） |
| `GetArtifactSubscriptionRule` | `--rule-type` 等于 `subscription` 且未指定 `--no-wait` 时 | 轮询等待资源达到目标状态。（重复调用） |
| `GetArtifactLifecycleRule` | `--rule-type` 等于 `lifecycle` 且未指定 `--no-wait` 时 | 轮询等待资源达到目标状态。（重复调用） |
| `ListRepoSyncRule` | `--rule-type` 等于 `sync` 且未指定 `--no-wait` 时 | 轮询等待资源达到目标状态。（重复调用） |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | ACR 企业版实例 ID（InstanceId；sync 规则为源实例 ID） |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--rule-type` | string | ✓ | 要操作的规则类型 |

## get

```bash
ecctl acr instance rule get <id> [flags]
```

获取所选 --rule-type 类型的实例规则

- 类型：`mutation` · 风险：medium

| API | 调用时机 | 用途 |
|---|---|---|
| `GetScanRule` | `--rule-type` 等于 `scan` 时 | 读取资源视图。 |
| `GetChain` | `--rule-type` 等于 `chain` 时 | 读取资源视图。 |
| `GetArtifactSubscriptionRule` | `--rule-type` 等于 `subscription` 时 | 读取资源视图。 |
| `GetArtifactLifecycleRule` | `--rule-type` 等于 `lifecycle` 时 | 读取资源视图。 |
| `ListRepoSyncRule` | `--rule-type` 等于 `sync` 时 | 在源实例同步规则分页中精确定位 SyncRuleId，再回读或删除。 |
| `ListRepoSyncRule` | `--rule-type` 等于 `sync` 时 | 执行资源操作。 |
| `ListRepoSyncRule` | `--rule-type` 等于 `sync` 时 | 读取资源视图。 |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | ACR 企业版实例 ID（InstanceId；sync 规则为源实例 ID） |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--rule-type` | string | ✓ | 要操作的规则类型 |
| `--fields` | string |  | 要包含的资源字段，使用逗号分隔 |

## list

```bash
ecctl acr instance rule list [flags]
```

列出所选 --rule-type 类型的实例规则

- 类型：`mutation` · 风险：medium

| API | 调用时机 | 用途 |
|---|---|---|
| `ListScanRule` | `--rule-type` 不等于 `scan` 且指定 `--scan-type` 或 `--rule-type` 不等于 `lifecycle` 且指定 `--enable-delete-tag` 或 `--rule-type` 不等于 `sync` 且指定 `--target-instance` 或 `--rule-type` 不等于 `sync` 且指定 `--target-region` 或 `--rule-type` 不等于 `chain` 且 `--rule-type` 不等于 `sync` 且指定 `--namespace` 或 `--rule-type` 不等于 `chain` 且 `--rule-type` 不等于 `sync` 且指定 `--repo` 时 | 执行资源操作。 |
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
| `--limit` | integer |  | 最多返回规则数量（默认：`100`） |
| `--page` | integer |  | 返回结果页码（默认：`1`） |
