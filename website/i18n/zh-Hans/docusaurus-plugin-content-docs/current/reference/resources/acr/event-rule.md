---
generated: true
generated_by: "website/scripts/gen-reference.mjs"
generated_command: "make build && npm --prefix website run gen:reference"
title: acr event-rule
sidebar_label: event-rule
description: "按企业版实例与 RuleId 管理 ACR 事件中心通知规则（规则摘要列表、派生详情、更新事件类型/范围/渠道/配置、删除，以及附加事件历史）"
---

# acr event-rule

按企业版实例与 RuleId 管理 ACR 事件中心通知规则（规则摘要列表、派生详情、更新事件类型/范围/渠道/配置、删除，以及附加事件历史）

运行 `ecctl acr event-rule <action> -h` 查看用法，或 `ecctl schema acr.event-rule.<action> --full` 获取该命令完整的结构化规格——每个参数与行为，便于 Agent 读取和填参。

## update

```bash
ecctl acr event-rule update <id> [flags]
```

更新事件通知规则的名称/事件类型/范围/渠道/配置，并回读其 ID 与名称

- 类型：`mutation` · 风险：medium
- 同步：等待 `present`（waiter `present_after_update`，超时 `300s`）；用 `--no-wait` 跳过等待。

| API | 调用时机 | 用途 |
|---|---|---|
| `UpdateEventCenterRule` | 每次执行命令时 | 执行资源操作。 |
| `ListEventCenterRuleName` | 未指定 `--no-wait` 时 | 轮询等待资源达到目标状态。（重复调用） |
| `ListEventCenterRuleName` | 未指定 `--no-wait` 时 | 按 RuleId 精确匹配回读更新后规则的 ID 与名称；列表接口不返回其它规则字段。（重复调用） |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | ACR 企业版实例 ID（InstanceId） |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--event-channel` | string |  | 事件渠道（EventChannel）；文档唯一取值 EVENT_BRIDGE |
| `--event-config` | string |  | 事件通知配置 JSON 字符串（EventConfig）；顶层须为 JSON 对象（null、数组、标量均拒绝），notifyMethod 若提供须为 http/https/dingding |
| `--event-scope` | string |  | 事件范围（EventScope）；API 默认 INSTANCE |
| `--event-type` | string |  | 事件类型（EventType） |
| `--namespaces` | string |  | 规则生效的命名空间（Namespaces，JSON 数组；NAMESPACE/REPO 范围必填） |
| `--repo-names` | string |  | 规则生效的仓库名称（RepoNames，JSON 数组；REPO 范围必填） |
| `--repo-tag-filter-pattern` | string |  | 仓库版本过滤正则表达式（RepoTagFilterPattern） |
| `--rule-name` | string |  | 规则名称（RuleName） |

## delete

```bash
ecctl acr event-rule delete <id> [flags]
```

默认仅删除 ACR 规则。清理 EventBridge 配对规则须提供已核验的快照并显式指定 --cleanup-eventbridge。联合清理先核验指纹再按名称删除 EventBridge 规则，两次调用并非原子操作，服务端没有条件删除保障。仅限清理本轮独占的专用配对规则；联合清理确认前，不得通过控制台、CLI 或自动化并发编辑、重建或复用其名称。

- 类型：`mutation` · 风险：high
- 同步：等待 `absent`（waiter `absent_after_delete`，超时 `300s`）；用 `--no-wait` 跳过等待。

| API | 调用时机 | 用途 |
|---|---|---|
| `ListEventCenterRuleName` | 前序步骤未生成 `acr_already_absent` 且 `--force` 不等于 `true` 时 | 未加 --force 删除前，按 RuleId 精确匹配确认事件通知规则存在。 |
| `DeleteEventCenterRule` | 前序步骤未生成 `acr_already_absent` 时 | 执行资源操作。 |
| `ListEventCenterRuleName` | 未指定 `--no-wait` 时 | 按 RuleId 精确匹配，等待事件通知规则不存在。（重复调用） |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | ACR 企业版实例 ID（InstanceId） |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--cleanup-eventbridge` | boolean |  | 同时清理经核验的 EventBridge 配对规则。须提供原名和更新前指纹，不能与 --no-wait 或 --force 合用。指纹核验与按名称删除并非原子操作：DeleteRule 没有条件删除参数，无法排除最后一次核验后的同名替换。仅限本轮独占的专用配对规则；联合清理确认前，不得通过控制台、CLI 或自动化并发编辑、重建或复用其名称。 |
| `--eventbridge-fingerprint` | string |  | get --with-eventbridge 返回的原始配对指纹 |
| `--eventbridge-rule-name` | string |  | ACR 改名前记录的 default 总线原规则名 |
| `--force` | boolean |  | 跳过 CLI 存在性预检，结果由删除 API 决定（默认：`false`） |

## get

```bash
ecctl acr event-rule get <id> [flags]
```

按 RuleId 精确匹配获取事件通知规则（由规则列表派生）；--with-records 附加该规则的事件历史，非默认 --page/--limit 须配合 --with-records

- 类型：`read` · 风险：low

| API | 调用时机 | 用途 |
|---|---|---|
| `ListEventCenterRuleName` | 每次执行命令时 | 在实例内按 RuleId 精确匹配查找事件通知规则。（重复调用） |
| `ListEventCenterRecord` | 指定 `--with-records` 时 | 读取资源视图。 |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | ACR 企业版实例 ID（InstanceId） |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--fields` | string |  | 要包含的资源字段，使用逗号分隔 |
| `--limit` | integer |  | 每页最多返回的事件历史记录数量；get 中非默认值须配合 --with-records，否则客户端拒绝（默认：`100`） |
| `--page` | integer |  | 返回的事件历史结果页码；get 中非默认值须配合 --with-records，否则客户端拒绝（默认：`1`） |
| `--with-eventbridge` | boolean |  | 改名前核验 default 总线同名规则，返回不含目标密钥的指纹。须固定账号身份。 |
| `--with-records` | boolean |  | 在详情中附加该规则的事件历史 |

## list

```bash
ecctl acr event-rule list [flags]
```

列出事件通知规则摘要；加 --records 列出事件历史记录（--filter 仅在 --records 模式有效）

- 类型：`read` · 风险：low

| API | 调用时机 | 用途 |
|---|---|---|
| `ListEventCenterRecord` | 指定 `--records` 时 | 读取资源视图。 |
| `ListEventCenterRuleName` | 未指定 `--records` 时 | 读取资源视图。 |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | ACR 企业版实例 ID（InstanceId） |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--fields` | string |  | 要包含的资源字段，使用逗号分隔 |
| `--filter` | key_value |  | 事件历史过滤表达式 key=value（event-type/rule-id/repo-namespace/repo）；仅在 --records 事件历史模式有效，规则摘要模式客户端拒绝 |
| `--limit` | integer |  | 每页最多返回的事件历史记录数量；get 中非默认值须配合 --with-records，否则客户端拒绝（默认：`100`） |
| `--page` | integer |  | 返回的事件历史结果页码；get 中非默认值须配合 --with-records，否则客户端拒绝（默认：`1`） |
| `--records` | boolean |  | 列出事件历史记录而非规则摘要 |
