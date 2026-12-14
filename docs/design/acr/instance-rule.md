# acr instance rule

资源：ACR 企业版实例规则（统一承载扫描规则、云原生交付链、制品订阅规则、制品生命周期规则、镜像同步规则五类）

优先级：P1（ACR 扩展首批，承接 #147；合并 #241/#245/#246/#247，本文件取代第一轮 acr.instance.scan-rule 设计）

canonical ID：`acr.instance.rule`（嵌套资源，parent=instance）；`kind=regional`；API 产品 `cr`，版本 `2018-12-01`，RPC 风格。依据固定元数据锁 aliyun-openapi-meta@674230d8a80b7797a10cf5cebce4a5f529796577（`internal/openapimeta/manifest.json`）与官方文档逐项核对，本资源 23 个 API 全部在锁内元数据中：

- scan：CreateScanRule/GetScanRule/ListScanRule/UpdateScanRule/DeleteScanRule
- chain：CreateChain/GetChain/ListChain/UpdateChain/DeleteChain
- subscription：CreateArtifactSubscriptionRule/GetArtifactSubscriptionRule/ListArtifactSubscriptionRule/UpdateArtifactSubscriptionRule/DeleteArtifactSubscriptionRule
- lifecycle：CreateArtifactLifecycleRule/GetArtifactLifecycleRule/ListArtifactLifecycleRule/UpdateArtifactLifecycleRule/DeleteArtifactLifecycleRule
- sync：CreateRepoSyncRule/ListRepoSyncRule/DeleteRepoSyncRule（公开 API 无 Get/UpdateRepoSyncRule，已核对锁内目录与 API 概览）

本文件描述 `ecctl acr instance rule` 的 interface 级命令设计：每个操作对应哪些 ACR API、参数契约与输出归一；不展开完整 flag 与输出结构。

## 资源身份与 CLI 作用域

- 命令形态：`ecctl acr instance rule <action> [rule-id] --instance <cri-id> --rule-type <type>`。命令、schema ID 与文档索引保留完整 `acr.instance.rule` 路径，不压平为 `acr.rule`；`rule` 不是父资源 `acr instance` 的 action，无 schema 歧义。资源名已足够短，不设别名。
- `--rule-type` 枚举 `scan|chain|subscription|lifecycle|sync`，所有操作必填；单条操作（get/update/delete）用位置参数 `[rule-id]`。ID 前缀随类型不同（见下表），CLI 不按前缀推断类型，类型必须显式指定（Issue 要求）。
- spec 文件 `specs/acr/instance-rule.yaml`（`resource: rule`、`parent: instance`，沿用 `specs/ack/policy-instance.yaml` 先例）；`specs/acr/product.yaml` 的 resources 列表追加 `instance-rule`。
- 身份：`identity.field=id`，无统一前缀；`output_root` one=`rule`、many=`rules`；输出始终带 `rule_type` 判别字段。

| `--rule-type` | 管理对象 | ID 参数 | ID 前缀 |
| --- | --- | --- | --- |
| `scan` | 镜像扫描/内容分析规则 | `ScanRuleId` | `crscnr-` |
| `chain` | 云原生交付链 | `ChainId` | `chi-` |
| `subscription` | 制品订阅规则 | `RuleId` | `crasr-` |
| `lifecycle` | 制品生命周期规则 | `RuleId` | `cralr-` |
| `sync` | 镜像同步规则 | `SyncRuleId` | `crsr-` |

- 父引用 `--instance` 在所有操作必填，映射 `InstanceId`（sync 为源实例 ID）。
- 生命周期：五类 create/update/delete 均为同步接口，无异步任务 ID。mutation 默认回读资源视图（sync 用列表精确匹配回读，见 sync 节）；delete 默认等待 absent，支持 `--no-wait`/`--timeout`。
- 用户可见文案走 `pkg/i18n` message ID；stdout snake_case，不泄漏 PascalCase 包装层。

## 类型路由与条件工作流

- 每类一组 binding/probe，operation workflow 用 `when: input.rule_type == <type>` 路由（`docs/design/resource-spec.md` §7 条件 step 先例；条件工作流资源先例 `specs/acr/repository.yaml`、`specs/tag/associated-resource-rule.yaml`）。每次执行只访问选中类型的 API。
- 类型/字段匹配校验：spec 的 `require_any`/`require_when`/`conflicts` 表达与类型无关的必填与互斥；「字段仅属于选中类型」「按 scope/匹配方式的条件必填」由显式声明的 Go before hook `validate_rule_input` 校验（spec 词表无 allowed_when，hook 先例 `specs/acr/namespace.go`）。不匹配的类型/字段组合在发出任何云请求前以 exit 1 拒绝，错误指明字段与所选类型。
- 各类型字段集（schema 字段 → API 参数；未列出的字段对该类型不可用）：
  - 共用：`id`、`instance`、`rule_type`；`rule_name`（scan `RuleName` / chain `Name` / sync `SyncRuleName`）；`namespace`（chain `RepoNamespaceName` / subscription、lifecycle、sync `NamespaceName`）；`repo`（chain `RepoName` / subscription、lifecycle、sync `RepoName`）；`tag_regexp`（subscription、lifecycle `TagRegexp`）。
  - scan：`scan_type`（VUL/SBOM）、`scan_scope`（INSTANCE/NAMESPACE/REPO）、`trigger_type`（MANUAL/AUTO）、`repo_tag_filter_pattern`、`namespaces`、`repo_names`、`description` 不适用。
  - chain：`description`、`chain_config`（JSON 字符串透传）、`scope_exclude`（字符串数组，repeatList）。
  - subscription：`source_provider`（DOCKER_HUB/GCR/QUAY）、`source_namespace`、`source_repo`、`tag_count`、`tag_list`（字符串数组，≤10）、`override`、`accelerate`、`platform`（字符串数组，枚举 linux/amd64、linux/arm64、linux/arm、windows/x86、windows/x86-64、*/*）。
  - lifecycle：`scope`（INSTANCE/NAMESPACE/REPO）、`auto`、`schedule_time`（WEEK/MONTH）、`retention_tag_count`、`enable_delete_tag`、`enable_delete_untagged_manifest`、`dry_run`（规则持久属性，见转译登记）。
  - sync：`target_region`、`target_instance`、`target_namespace`、`target_repo`、`namespace_filter`、`repo_filter`、`tag_filter`、`sync_scope`（REPO/NAMESPACE/INSTANCE）、`sync_trigger`（INITIATIVE/PASSIVE，无 CLI 默认，仅显式给出时转发）、`target_user_id`、`link_id`、`priority`（1-5，云侧默认 3）。
- 只读输出字段按类型归一：`create_time`/`modified_time`（UNIX 毫秒整数原样透传）、chain `scope_id`/`scope_type`、subscription `source_domain`、lifecycle `next_time`/`policies`、sync `local_instance`/`local_namespace`/`local_repo`/`local_region`/`sync_direction`/`cross_user` 等。

## scan：扫描规则

沿用第一轮已核对契约（原 instance-scan-rule 设计，证据并入本节）。

- create → [CreateScanRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createscanrule)，回读 GetScanRule。必填：`InstanceId`、`RuleName`（1-256 字符）、`ScanScope`、`TriggerType`、`RepoTagFilterPattern`；可选：`ScanType`（云侧默认 VUL）、`Namespaces`/`RepoNames`（JSON 字符串数组，`param_style=json`）。条件必填（hook 校验）：INSTANCE 时两者必须为空；NAMESPACE 时 Namespaces 非空且 RepoNames 为空；REPO 时 Namespaces 恰好一个且 RepoNames 非空。响应 `RequestId`/`Code`/`ScanRuleId`，`id_from=$.ScanRuleId`；官方示例 `Code: 0`（integer）与元数据示例 `"success"` 类型不一致，CLI 原样透传，成功判定以 HTTP 成功 + ScanRuleId 返回为准，实际值记入 live 观察。权限 `cr:CreateScanRule`，ARN `acs:cr:{region}:{account}:instance/{instanceId}/scanrule/*`。
- get → [GetScanRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getscanrule)（InstanceId+ScanRuleId）。
- list → [ListScanRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listscanrule)：PageNo/PageSize 分页，过滤 `ScanType`（`--filter scan-type=`）；响应 ScanRules/TotalCount。
- update → [UpdateScanRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-updatescanrule)，回读 GetScanRule。官方接口说明原文：「此 API 白名单开放，请提交工单获取支持。」API 为全量替换语义：`RuleName`/`ScanScope`/`TriggerType`/`RepoTagFilterPattern` 均必填，CLI 全部设为 required，不做隐式 read-modify-write；请求无 `ScanType`，扫描类型不可经 update 修改（删除后重建，文档如实说明）。白名单拒绝时原样透传云侧错误：exit 2，`actions[]` 保留原始 code/message/request_id；CLI 参数/校验错误为 exit 1 且无云调用，以此区分云侧权限限制与 CLI 错误。
- delete → [DeleteScanRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deletescanrule)，等待 GetScanRule 不存在。
- `TriggerType=AUTO` 会在镜像推送时自动发起扫描；E2E 对 INSTANCE 级规则使用 MANUAL，避免影响共享实例上的其他用例。

## chain：云原生交付链

- 前提：云原生交付链仅企业版实例的**高级版**支持（[官方用户指南](https://help.aliyun.com/zh/acr/user-guide/create-a-delivery-chain)原文）。预检用 GetInstance 回读 `InstanceSpecification=Enterprise_Advanced`（枚举见 docs/design/acr/instance.md）。
- create → [CreateChain](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createchain)，回读 GetChain。必填：`InstanceId`、`Name`；`RepoNamespaceName`/`RepoName` 文档标可选但元数据 `doc_required=true`，且交付链作用范围为命名空间+仓库（GetChain 回读 `ScopeType=REPOSITORY`、`ScopeId=crr-`），CLI 将 `--namespace`/`--repo` 设为 create 必填，实际接受度记入 live 观察。可选：`Description`、`ChainConfig`（JSON 化交付链描述实体，CLI 以 JSON 字符串透传，不逐节点建模）、`ScopeExclude`（不被交付链执行的仓库名集合，repeatList）。响应 `Code`/`IsSuccess`/`ChainId`/`RequestId`，`id_from=$.ChainId`。权限 `cr:CreateChain`，ARN `acs:cr:{region}:{account}:instance/{instanceId}/chain/*`。
- get → [GetChain](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getchain)（InstanceId+ChainId）：回读 ChainConfig（对象）、ScopeExclude、ScopeId/ScopeType、CreateTime/ModifiedTime。
- list → [ListChain](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listchain)：PageNo/PageSize 分页，过滤 RepoNamespaceName/RepoName（`--filter namespace=`/`--filter repo=`）；响应 Chains/TotalCount。
- update → [UpdateChain](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-updatechain)，回读 GetChain。API 必填 `Name`/`ChainConfig`，可选 `Description`/`ScopeExclude`；请求无 RepoName/RepoNamespaceName，作用范围创建后不可经 update 修改。Issue 明确要求「更新时保留未修改的 ScopeExclude 等配置」：workflow 先 GetChain 回读，未显式传入的 `rule_name`/`description`/`chain_config`/`scope_exclude` 以当前值补齐后全量重发（读改写合并由 binding hook 完成）；显式传入的字段覆盖当前值。GetChain 的 ChainConfig 为对象、写接口为 JSON 字符串，回序列化保真度列为 live 观察项；若云侧拒绝回读配置，改为要求显式 `--chain-config` 并如实记录（见待核实契约）。权限 `cr:UpdateChain`（文档授权粒度为全部资源）。
- delete → [DeleteChain](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deletechain)，等待 GetChain 不存在。删除交付链不删除作用仓库与镜像。
- 交付链节点含构建/扫描/同步/分发；E2E 用最小单扫描节点配置（官方 GetChain 示例的 VULNERABILITY_SCANNING 节点，ScanEngine=ACR_SCAN_SERVICE），不触发构建与分发。

## subscription：制品订阅规则

- create → [CreateArtifactSubscriptionRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createartifactsubscriptionrule)，回读 GetArtifactSubscriptionRule。必填：`InstanceId`、`SourceProvider`（枚举 DOCKER_HUB/GCR/QUAY）、`SourceRepoName`、`NamespaceName`（目标命名空间）、`RepoName`（目标仓库）、`Platform`（repeatList，枚举见上）。条件必填（hook 校验）：`SourceNamespaceName` 在 DOCKER_HUB 时云侧默认 library，其他 provider 必填。匹配方式二选一（官方文档原文约束，hook 校验）：传 `TagList`（≤10 个标签）时逐个点查，不能同时传 `TagRegexp`/`TagCount`；不传 `TagList` 时 `TagRegexp` 与 `TagCount` 必须同时传。匹配方式创建后不可更改，需删除后重建。可选：`Override`（镜像覆盖）、`Accelerate`（加速链路，公测中；E2E 显式 false）。响应 `Code`/`IsSuccess`/`RuleId`/`RequestId`，`id_from=$.RuleId`。
- get → [GetArtifactSubscriptionRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getartifactsubscriptionrule)（InstanceId+RuleId）：回读来源/目标/Tag 过滤/平台与 `SourceDomain`。
- list → [ListArtifactSubscriptionRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listartifactsubscriptionrule)：PageNo/PageSize 分页，无业务过滤参数；响应 Rules/TotalCount。
- update → [UpdateArtifactSubscriptionRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-updateartifactsubscriptionrule)，回读 GetArtifactSubscriptionRule。部分更新语义：除 InstanceId/RuleId 外全部可选，CLI 不隐式补齐未传字段。官方约束：`TagList` 仅当规则创建时按 TagList 匹配才可传，且不能同时传 TagRegexp/TagCount；不传或传空列表保留原有标签列表，不支持清空；匹配方式不可更改。CLI hook 拒绝 `tag_list` 与 `tag_regexp`/`tag_count` 同传（exit 1）；匹配方式与创建不符由云侧拒绝，原样透传（exit 2）。
- delete → [DeleteArtifactSubscriptionRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deleteartifactsubscriptionrule)，等待 GetArtifactSubscriptionRule 不存在。删除规则不删除已订阅到目标仓库的镜像。
- 订阅目标必须隔离：E2E 用本 run 自建命名空间+仓库作为目标，源用公共镜像（DOCKER_HUB library/nginx），不向共享仓库订阅。订阅任务（CreateArtifactSubscriptionTask 等）不在本资源范围。

## lifecycle：制品生命周期规则

- create → [CreateArtifactLifecycleRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createartifactlifecyclerule)，回读 GetArtifactLifecycleRule。必填：`InstanceId`；`RetentionTagCount` 官方用户指南标必填（保留最近推送的镜像数量），CLI 设为 create 必填。可选：`Auto`（是否自动执行）、`ScheduleTime`（执行周期，用户指南支持每周/每月，WEEK/MONTH）、`NamespaceName`/`RepoName`、`TagRegexp`（额外保留的版本正则，云侧默认 `.*`）、`EnableDeleteTag`（开启生命周期管理）、`EnableDeleteUntaggedManifest`（开启制品清理）、`Scope`（清理范围）、`DryRun`（默认关闭）。条件约束（hook 校验）：`EnableDeleteTag` 与 `EnableDeleteUntaggedManifest` 只能一个为 true（官方文档原文）；`Auto=true` 时 `ScheduleTime` 必填；Scope=REPO 时 namespace+repo 必填，Scope=NAMESPACE 时 namespace 必填，Scope=INSTANCE 时两者必须为空（清理范围语义见[用户指南](https://help.aliyun.com/zh/acr/user-guide/delete-image-tags)）。响应 `Code`/`IsSuccess`/`RuleId`/`RequestId`，`id_from=$.RuleId`。
- get → [GetArtifactLifecycleRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getartifactlifecyclerule)（InstanceId+RuleId）：回读 Auto/DryRun/Scope/RetentionTagCount/TagRegexp/NextTime/Policies 等。
- list → [ListArtifactLifecycleRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listartifactlifecyclerule)：PageNo/PageSize 分页，过滤 EnableDeleteTag（`--filter enable-delete-tag=`）；响应 Rules/TotalCount。
- update → [UpdateArtifactLifecycleRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-updateartifactlifecyclerule)，回读 GetArtifactLifecycleRule。部分更新语义：除 InstanceId/RuleId 外全部可选，不隐式补齐；XOR 与 scope 条件约束同 create（对显式传入值校验）。
- delete → [DeleteArtifactLifecycleRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deleteartifactlifecyclerule)，等待 GetArtifactLifecycleRule 不存在。删除规则不恢复已清理的镜像。
- `DryRun=true` 时仅执行生命周期任务扫描，不执行真实数据清理（官方文档原文）。E2E 全程 DryRun=true + Auto=false，且 Scope=REPO 限定本 run 自建仓库；任何真实清理只允许作用于运行专属镜像。

## sync：镜像同步规则

- create → [CreateRepoSyncRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createreposyncrule)，回读走列表精确匹配。必填：`InstanceId`（源实例）、`TargetRegionId`（目标地域）、`TargetInstanceId`（目标实例）、`TagFilter`、`SyncScope`（REPO/NAMESPACE/INSTANCE）、`SyncRuleName`。`SyncTrigger` 文档标可选、元数据 docREQ，支持 INITIATIVE（手动）与 PASSIVE（自动）；PASSIVE 是 OpenAPI 文档的示例值，不是已确认的服务端默认。CLI 不设默认：仅转发显式给出的 `--sync-trigger`，省略时不发送该参数，保留服务端语义；省略行为在隔离环境验证（见 E2E 步骤 5），请求级省略由离线 binding 单测断言。条件必填（hook 校验，按 SyncScope）：REPO 时源 namespace+repo 与目标 namespace+repo 必填；NAMESPACE 时源/目标 namespace 必填；INSTANCE 时 `NamespaceNameFilter`/`RepoNameFilter` 生效（NamespaceNameFilter 仅 INSTANCE 有效，RepoNameFilter 仅 INSTANCE/NAMESPACE 有效，官方文档原文）。可选：`TargetUserId`（跨账号同步必填，云侧约束）、`LinkId`（自定义同步链路）、`Priority`（1-5，默认 3）。响应 `Code`/`IsSuccess`/`SyncRuleId`/`RequestId`，`id_from=$.SyncRuleId`。
- get：公开 API 无 GetRepoSyncRule。CLI 在源实例的 [ListRepoSyncRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listreposyncrule) 分页结果内按 `SyncRuleId` 客户端精确匹配（翻页直到命中或耗尽）；命中返回单条规则视图，耗尽未命中归一 `NotFound`（exit 4）。
- list → ListRepoSyncRule：PageNo/PageSize 分页，过滤 NamespaceName/RepoName/TargetInstanceId/TargetRegionId（`--filter namespace=`/`repo=`/`target-instance=`/`target-region=`）；响应 SyncRules/TotalCount，条目含 LocalInstanceId/LocalRegionId/SyncDirection/CrossUser 等只读字段。
- update：公开 API 无 UpdateRepoSyncRule。`update --rule-type sync` 在发出任何云请求前返回明确的不支持错误（exit 1，i18n 文案说明需删除旧规则并创建新规则）；规则修改由用户显式管理旧/新规则，CLI 不做隐式删建。
- delete → [DeleteRepoSyncRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deletereposyncrule)（InstanceId+SyncRuleId），等待列表精确匹配不存在。删除规则不删除已同步的镜像与同步任务记录。
- 同步方向与目标：规则明确源实例（`--instance`）、同步范围（`--sync-scope` 及对应过滤）、目标实例与地域（`--target-instance`/`--target-region`）；E2E 主生命周期用显式 INITIATIVE（手动触发）避免创建即自动同步，省略 `--sync-trigger` 的服务端语义另用隔离规则验证（见 E2E 步骤 5），全程不做推镜像动作，不产生真实同步流量。同步任务（CreateRepoSyncTask 等）不在本资源范围。

## 统一分页契约

- 五类 list API 均为 PageNo/PageSize/TotalCount 页式分页，锁内元数据均未提供 token 分页；按项目契约选择 `limit/page` controls 映射 `PageSize/PageNumber`，默认 limit 100 或 API 最大值（各 API PageSize 上限为 live 观察项），不继承 10/30 条隐式默认。
- 所有筛选条件走 `--filter key=value`，不设独立筛选 flag；不适用于选中类型的 filter 由 hook 以 exit 1 拒绝。
- list 输出统一 `pagination.limit/returned`、`has_more` 与 `rules[]`；sync get 的翻页匹配对调用方透明，不暴露中间页。

## 错误与退出码

- 原始 OpenAPI code/message/request_id 默认透传进 `actions[]`；五类 API 的业务成功字段（`Code`/`IsSuccess`）原样保留，成功判定以 HTTP 成功 + 资源 ID/视图返回为准，逐操作实际成功值记入 live 观察。
- get/delete 明确请求 ID 且云侧返回不存在时归一 `NotFound`（exit 4）；sync get/delete 以列表匹配耗尽表达不存在。
- 客户端校验错误（类型/字段不匹配、条件必填缺失、sync update 不支持）exit 1 且不产生云调用；云侧拒绝（含 scan 更新白名单、chain 非高级版、订阅匹配方式不符）exit 2 原样透传。

## 转译登记（本设计审批即人工 review）

- sync get：无 Get API，delete/get 的 absent 判定与单条回读用 ListRepoSyncRule 分页 + SyncRuleId 客户端精确匹配。
- sync update：无 Update API，云请求前返回明确不支持错误；不隐式删建。
- sync `--sync-trigger`：无 CLI 默认，仅转发显式给出的值；省略时不发送 `SyncTrigger`，保留服务端语义（Issue 2026-12-14T03:55:34Z 新增验收）。
- chain update：API 全量替换且 Name/ChainConfig 必填，按 Issue 要求先 GetChain 回读、未显式传入字段以当前值补齐（读改写），保留未修改的 ScopeExclude 等配置。
- lifecycle `--dry-run`：映射 API `DryRun`，是创建/更新后持久化并可回读的规则属性（开启后仅扫描不清理），不是 CLI 预检 control；本资源不提供 ecs 式 `--dry-run` 预检语义，文档明确区分。
- scan 条件校验 hook：`validate_rule_input` 承载类型/字段匹配与 scope/匹配方式条件必填（spec 词表无法表达 allowed_when）。

## 权限与计费前提

- 前提：已有 ACR 企业版实例（付费资源）。本资源不创建、删除或变配实例；五类规则本身免费。chain 需高级版实例；scan update 需白名单（提交工单开通），测试身份未加白时按透传断言验收，不视为 CLI 缺陷。
- subscription 的 Accelerate 为公测能力，CLI 默认不启用；订阅可能从公共源拉取镜像产生少量存储，E2E 限定 TagCount=1 或单标签并清理目标仓库。
- RAM 权限点：各操作 `cr:<ApiName>`；scan/chain 资源级 ARN 见各节，subscription/lifecycle/sync 按文档授权表（UpdateChain 为全部资源粒度）。

## 兼容性

- 纯新增嵌套资源：不修改既有资源的 schema、flag、输出与错误行为；共享面（`specs/acr/product.yaml`、`pkg/spec/catalog_generated.go`、`e2e/coverage.yaml`）只追加不重写已交付内容。第一轮 `docs/design/acr/instance-scan-rule.md` 由本文件取代并删除，未交付过任何 scan-rule 代码，无废弃面。
- 改 specs 后运行 `make generate` 并提交生成物；离线阶段跑 spec lint 与全能力面检查，确认既有 binding/probe 不受影响。
- live delta 仅本资源 5 个新操作（create/get/list/update/delete，逐类型断言）；`acr/instance` 维持既有 E2E exclusion（付费 create/delete，维护者批准撤出自动化），本资源只复用 lookup-only 前置实例，不触碰该 exclusion。
- 交付物：资源规格、本设计、中文资源参考文档 `website/i18n/zh-Hans/docusaurus-plugin-content-docs/current/reference/resources/acr/instance-rule.md`、生命周期 E2E 用例；合并评审通知附中文资源文档链接。

## 验证与清理（E2E）

- canonical 用例 `e2e/cases/acr/instance-rule-lifecycle.yaml`（一个资源一个 canonical lifecycle case），surface public，按类型分组顺序执行五段独立生命周期断言。执行端：现有获准 E2E runner，与 namespace/repository 用例同一测试身份（可信 STS pin）、地域来自私有配置；live 前先 `make -C e2e lint`。
- 前置（lookup-only，环境标识用占位符，live 预检核实）：
  - `acr.instance`：既有受保护共享企业版实例 `<cri-id>`（cn-beijing region profile），永不创建/删除/变配。
  - chain 高级版：预检 GetInstance 回读 `InstanceSpecification`；共享实例非高级版时使用独立 lookup 前置 `<cri-advanced-id>`（e2e.local.yaml 声明）。两者均不可用则为真实前置阻塞，交维护者，不静默跳过。
  - sync 目标：独立 lookup 前置 `<cri-target-id>`（`<target-region>`），只读引用；不可用则为真实前置阻塞，交维护者。
- 本次运行专属依赖由执行 Agent 自建自清（均免费）：1 个命名空间 + 2 个仓库（scan/chain/lifecycle 作用仓库与 subscription 隔离目标仓库），名称带 run 前缀；规则各 1-2 条。预算上限即上述资源，无付费创建；subscription 源用 DOCKER_HUB library/nginx 单标签，最多拉取 1 个镜像到隔离目标仓库。
- 步骤与断言（每操作遵守三轮上限：复现、一次诊断重跑、最终公开验证）：
  1. scan：create INSTANCE+MANUAL 规则（pattern `^<prefix>-.*`）→ id 前缀 `crscnr-`、回读字段一致；get；list `--limit 1` 分页断言 + 默认 list 成员断言；update 改名与 pattern（其余必填原值重发）→ 成功回读新值，或白名单拒绝 exit 2 原始云错误（两种结局均满足验收，记录实际结局）；create NAMESPACE+AUTO+SBOM 规则验证条件参数（实例不支持 SBOM 时记录云错误后改 VUL 诊断重跑）；负例：NAMESPACE 缺 `--namespaces` → exit 1 无云调用；delete 两条 → get NotFound（exit 4）。
  2. chain：在 run 自建 ns+repo 上 create 最小扫描节点配置 → id 前缀 `chi-`、回读 ScopeType/ScopeId；get/list（namespace/repo filter）；update 仅改 `--rule-name` → 回读确认 ChainConfig/ScopeExclude 保留；负例：非高级版实例（如可得）exit 2 透传；delete → get NotFound。
  3. subscription：create DOCKER_HUB library/nginx → 隔离目标 ns+repo，TagList=[latest]、Platform=[linux/amd64]、Accelerate=false、Override=false → id 前缀 `crasr-`、回读来源/目标/平台；get/list；update 改 `--tag-list`（同匹配方式）→ 回读新标签；负例：`--tag-list` 与 `--tag-regexp` 同传 → exit 1 无云调用；delete → get NotFound；清理目标仓库内已订阅镜像（随仓库删除）。
  4. lifecycle：create Scope=REPO（run 自建 ns+repo）、DryRun=true、Auto=false、EnableDeleteTag=true、RetentionTagCount=1 → id 前缀 `cralr-`、回读 dry_run=true；get/list；update 改 `--retention-tag-count` → 回读新值；负例：两个 enable 开关同真 → exit 1 无云调用；delete → get NotFound。全程不触发真实清理。
  5. sync：create REPO 级规则（源=run 自建 ns+repo，目标=`<cri-target-id>`/`<target-region>` 的独立 ns，显式 SyncTrigger=INITIATIVE、TagFilter `^<prefix>-.*`）→ id 前缀 `crsr-`、列表匹配回读源/目标/范围；get（分页精确匹配）；list（target-instance filter）；update → exit 1 明确不支持且无云调用（负例断言）；delete → get NotFound。另在同一 run 自建隔离 ns+repo 上省略 `--sync-trigger` 再 create 一条 REPO 级规则（CLI 不发送该参数），列表匹配回读并记录服务端实际 SyncTrigger 值（PASSIVE 仅为文档示例值，实际值记入 live 观察），随后 delete。全程不推镜像，即使服务端语义为 PASSIVE 也不产生同步流量。
  6. 跨类型负例：`--rule-type scan` 携带 `--sync-scope` → exit 1 无云调用；get 不带 `--rule-type` → exit 1。
- 清理顺序：五类规则（scan→chain→subscription→lifecycle→sync）→ run 自建仓库（含订阅目标仓库）→ run 自建命名空间；cleanup journal 确认全部清理。sync/chain 前置实例为 lookup-only，不在清理范围。

## 待核实契约（live 观察项，不阻塞设计）

- 各操作 `Code`/`IsSuccess` 实际类型与成功值（scan 文档 integer 0 vs 元数据 "success"；其余族文档示例 "success"/true）。
- 各 list API PageSize 实际上限与默认值；不存在 ID 的云错误码（get/delete absent 归一依据）。
- CreateChain 对 RepoNamespaceName/RepoName 的实际必填性；最小 ChainConfig 写形状；GetChain 回读 ChainConfig 回序列化后 UpdateChain 的接受度（失败则 update 改为要求显式 `--chain-config` 并更新文档）。
- 测试身份 UpdateScanRule 白名单实际行为；共享实例 SBOM 支持与高级版规格。
- subscription 创建后是否立即触发订阅拉取；TagList 点查的实际行为。
- lifecycle Scope/ScheduleTime 的完整枚举（元数据未列枚举，用户指南证实 INSTANCE/NAMESPACE/REPO 与每周/每月）；DryRun 回读与 NextTime 行为。
- sync 同账号跨实例 INITIATIVE 规则创建的实际约束；ListRepoSyncRule 的 SyncDirection/CrossUser 实际值。
- 省略 `--sync-trigger` 时的服务端语义：省略创建规则的回读实际 SyncTrigger 值（PASSIVE 仅为 OpenAPI 文档示例值，不作预设断言）。
- CreateTime/ModifiedTime 实际单位（文档 UNIX 毫秒）。

## 暂不进入主命令面的 API

- 同步任务（CreateRepoSyncTask/GetRepoSyncTask/ListRepoSyncTask 等）、订阅任务（CreateArtifactSubscriptionTask/GetArtifactSubscriptionTask/ListArtifactSubscriptionTask/GetArtifactSubscriptionTaskResult）、交付链执行记录（ListChainInstance）与扫描任务/结果类 API 均属后续独立范围（Issue 明确），不在本资源暴露。

## 来源

- Issue：https://github.com/aliyun/elastic-compute-control-cli/issues/244（2026-12-14T03:28:36Z 更新为统一资源口径，2026-12-14T03:55:34Z 新增 `--sync-trigger` 显式转发验收；#241/#245/#246/#247 已按 duplicate 关闭）
- [ACR OpenAPI cr/2018-12-01 概览](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-overview)
- scan：[CreateScanRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createscanrule)、[GetScanRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getscanrule)、[ListScanRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listscanrule)、[UpdateScanRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-updatescanrule)、[DeleteScanRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deletescanrule)
- chain：[CreateChain](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createchain)、[GetChain](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getchain)、[ListChain](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listchain)、[UpdateChain](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-updatechain)、[DeleteChain](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deletechain)、[创建云原生交付链（高级版前提）](https://help.aliyun.com/zh/acr/user-guide/create-a-delivery-chain)
- subscription：[CreateArtifactSubscriptionRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createartifactsubscriptionrule)、[GetArtifactSubscriptionRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getartifactsubscriptionrule)、[ListArtifactSubscriptionRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listartifactsubscriptionrule)、[UpdateArtifactSubscriptionRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-updateartifactsubscriptionrule)、[DeleteArtifactSubscriptionRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deleteartifactsubscriptionrule)
- lifecycle：[CreateArtifactLifecycleRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createartifactlifecyclerule)、[GetArtifactLifecycleRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getartifactlifecyclerule)、[ListArtifactLifecycleRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listartifactlifecyclerule)、[UpdateArtifactLifecycleRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-updateartifactlifecyclerule)、[DeleteArtifactLifecycleRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deleteartifactlifecyclerule)、[通过设置版本保留策略清理制品版本](https://help.aliyun.com/zh/acr/user-guide/delete-image-tags)
- sync：[CreateRepoSyncRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createreposyncrule)、[ListRepoSyncRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listreposyncrule)、[DeleteRepoSyncRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deletereposyncrule)
- 以上页面均于 2026-12-14 经 waza:read 本地抓取核对；参数必填性/枚举/分页另与固定元数据锁 aliyun-openapi-meta@674230d8a80b7797a10cf5cebce4a5f529796577（`internal/openapimeta/manifest.json`，cr/2018-12-01 canonical JSON）逐 API 比对。
- 先例：`docs/design/acr/namespace.md`、`docs/design/acr/repository.md`、`docs/design/acr/instance.md`、`specs/ack/policy-instance.yaml`、`specs/acr/repository.yaml`、`specs/tag/associated-resource-rule.yaml`、`e2e/cases/acr/namespace-lifecycle.yaml`