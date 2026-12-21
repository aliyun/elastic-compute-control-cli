# acr rule

资源：ACR 企业版规则（统一承载镜像仓库的「源码构建规则」「Webhook 触发器」，以及实例下的「扫描规则」「云原生交付链」「制品订阅规则」「制品生命周期规则」「镜像同步规则」，共七类，用 `--rule-type` 选择）

优先级：P1（ACR 扩展首批，承接 #147 / #243；并入已关闭的 #242 Webhook 范围，吸收 #244 实例规则与同步规则的已确认范围，#241/#245/#246/#247 已按 duplicate 并入 #244）

canonical ID：`acr.rule`（产品级资源，**无父资源**）。维护者 2026-12-14 决策将入口收敛为 `ecctl acr rule <action> --rule-type <type>`：由类型选择 API、作用域、必填项与分页，实例或仓库 ID 按各类型 API 作为普通定位参数，不再以 `repository`/`instance` 作父资源嵌套。本文件取代第一轮 `docs/design/acr/repository-rule.md`（build/trigger）与 #244 `docs/design/acr/instance-rule.md`（scan/chain/subscription/lifecycle/sync），只维护本设计与一个 Harness 审批。产品级规则资源先例：`specs/tag/associated-resource-rule.yaml`。

别名：无（`rule` 已足够短）。

API 产品码：`cr`；API 版本：`2018-12-01`；风格：RPC（query 参数，HTTP|HTTPS，GET|POST）。固定元数据锁 `aliyun/aliyun-openapi-meta@674230d8a80b7797a10cf5cebce4a5f529796577`（`internal/openapimeta/manifest.json`）已含 `cr/2018-12-01`，本资源 31 个目标 API 与前置 `GetRepoSourceCodeRepo` 全部在锁内，参数级定义已逐项与官方帮助文档核对一致。

kind：`regional`；identity.field：`id`；output_root：one=`rule`、many=`rules`；输出始终带 `rule_type` 判别字段。规则 ID 前缀随类型不同（见下表），前缀按类型校验，故 identity.prefix 不写死单一前缀。

本文件只描述 `ecctl acr rule` 的 interface 级命令设计：每个操作对应哪些 ACR API、按类型如何分流、参数契约与输出归一；不展开完整 flag 与输出结构。最终字段名与参数细节在资源 spec（`specs/acr/rule.yaml`，无 parent）中定义。

## 类型总览与作用域

| `--rule-type` | 管理对象 | 作用域 | 定位参数 | ID 参数 | ID 前缀 | API 族 |
| --- | --- | --- | --- | --- | --- | --- |
| `build` | 源码构建规则 | 仓库 | `--instance` + `--repository`(RepoId) | BuildRuleId | `crbr-` | Create/List/Update/DeleteRepoBuildRule |
| `trigger` | Webhook 触发器 | 仓库 | `--instance` + `--repository`(RepoId) | TriggerId | `crw-` | Create/List/Update/DeleteRepoTrigger |
| `scan` | 镜像扫描规则 | 实例 | `--instance` | ScanRuleId | `crscnr-` | Create/Get/List/Update/DeleteScanRule |
| `chain` | 云原生交付链 | 实例 | `--instance` | ChainId | `chi-` | Create/Get/List/Update/DeleteChain |
| `subscription` | 制品订阅规则 | 实例 | `--instance` | RuleId | `crasr-` | Create/Get/List/Update/DeleteArtifactSubscriptionRule |
| `lifecycle` | 制品生命周期规则 | 实例 | `--instance` | RuleId | `cralr-` | Create/Get/List/Update/DeleteArtifactLifecycleRule |
| `sync` | 镜像同步规则 | 实例（源） | `--instance`(源实例) | SyncRuleId | `crsr-` | Create/List/DeleteRepoSyncRule（无 Get/Update） |

- `--rule-type` 在所有操作必填，显式枚举 `build|trigger|scan|chain|subscription|lifecycle|sync`，无隐式默认；CLI 不按 ID 前缀推断类型。
- `--instance`（InstanceId，`cri-` 前缀）在所有操作必填（sync 为源实例 ID）。`--repository`（RepoId，`crr-` 前缀）仅 build/trigger 必填；其余类型不接受 `--repository`，按各自 API 用 `--namespace`/`--repo`（名称）等定位。
- `get/update/delete` 以位置参数 `<rule-id>` 定位规则，ID 前缀须与 `--rule-type` 一致，不符报客户端错误（exit 1）。
- build/trigger 的 `--repository` 只接受 RepoId（8 个仓库规则 API 均要求 RepoId，不支持 namespace+name 自然键）；用户可先经 `ecctl acr repository get/list` 取得 RepoId，本资源不做 name 对 → RepoId 的隐式解析。

命令形态示例：

```bash
ecctl acr rule list   --rule-type build   --instance <cri-id> --repository <crr-id> [--page N --limit N]
ecctl acr rule list   --rule-type trigger --instance <cri-id> --repository <crr-id>
ecctl acr rule list   --rule-type scan    --instance <cri-id> [--filter scan-type=VUL]
ecctl acr rule get    <crbr-id>  --rule-type build   --instance <cri-id> --repository <crr-id>
ecctl acr rule get    <crscnr-id> --rule-type scan   --instance <cri-id>
ecctl acr rule create --rule-type build   --instance <cri-id> --repository <crr-id> --push-type GIT_BRANCH --push-name master --image-tag v1
ecctl acr rule create --rule-type trigger --instance <cri-id> --repository <crr-id> --trigger-name t1 --trigger-url <isolated-webhook> --trigger-type ALL --trigger-tag '*'
ecctl acr rule create --rule-type sync    --instance <cri-id> --target-instance <cri-target-id> --target-region <target-region> --sync-scope REPO --namespace <ns> --repo <repo> --target-namespace <tns> --target-repo <trepo> --tag-filter '^<prefix>-.*' --rule-name s1 --sync-trigger INITIATIVE
ecctl acr rule update <crw-id>  --rule-type trigger --instance <cri-id> --repository <crr-id> --trigger-name t2 --trigger-url <isolated-webhook>
ecctl acr rule delete <cralr-id> --rule-type lifecycle --instance <cri-id>
```

不在本期范围：构建记录与触发执行类 API（`CreateBuildRecordByRule`/`GetRepoBuildRecord`/`ListRepoBuildRecord`/`StartRepoBuildByRule` 等）；加速镜像构建规则（`CreateArtifactBuildRule` 等，#248 不同资源）；源码仓库绑定主命令（`CreateRepoSourceCodeRepo`/`UpdateRepoSourceCodeRepo`，仅作 build 前置查询/校验）；同步任务、订阅任务、交付链执行记录、扫描任务/结果类 API（后续独立范围）；个人版实例（`cr/2016-06-07` ROA，不在固定元数据锁内）。

## 资源身份与类型路由

类型路由优先复用现有 spec 能力，不新增 action：每个操作用 `when: input.rule_type == <type>` 在条件工作流中选择该类型的 binding/probe，每次只调用选中类型的接口（条件工作流先例 `specs/acr/repository.yaml`、`specs/tag/associated-resource-rule.yaml`；`docs/design/resource-spec.md` §7 条件 step）。

按类型校验字段与 ID（spec schema 无法表达的值条件互斥/条件必填，用显式声明的 Go before hook `validate_rule_input`，先例 `specs/acr/namespace.go`）：

- ID 前缀：`get/update/delete` 位置参数前缀须匹配类型（见类型总览表），不符 exit 1。
- 字段适用性：传入非当前类型字段 exit 1，错误指明字段与所选类型。各类型字段集（schema 字段 → API 参数；未列出的字段对该类型不可用）：
  - 共用：`id`、`instance`、`rule_type`；`rule_name`（scan `RuleName` / chain `Name` / sync `SyncRuleName`）；`namespace`（chain `RepoNamespaceName` / subscription、lifecycle、sync `NamespaceName`）；`repo`（chain `RepoName` / subscription、lifecycle、sync `RepoName`）；`tag_regexp`（subscription、lifecycle `TagRegexp`）。
  - build：`push_type`（PushType，GIT_BRANCH/GIT_TAG）、`push_name`（PushName）、`image_tag`（ImageTag）、`dockerfile_location`（DockerfileLocation）、`dockerfile_name`（DockerfileName）、`build_args`（BuildArgs，repeatList key=value ≤20）、`platforms`（Platforms，repeatList 架构枚举）。
  - trigger：`trigger_name`（TriggerName）、`trigger_url`（TriggerUrl，敏感值见下）、`trigger_type`（TriggerType，ALL/TAG_LIST/TAG_REG_EXP）、`trigger_tag`（TriggerTag，形态随类型）。
  - scan：`scan_type`（VUL/SBOM）、`scan_scope`（INSTANCE/NAMESPACE/REPO）、`trigger_type`（MANUAL/AUTO）、`repo_tag_filter_pattern`（RepoTagFilterPattern）、`namespaces`/`repo_names`（JSON 字符串数组，`param_style=json`）。
  - chain：`description`、`chain_config`（JSON 字符串透传）、`scope_exclude`（字符串数组，repeatList）。
  - subscription：`source_provider`（DOCKER_HUB/GCR/QUAY）、`source_namespace`（SourceNamespaceName）、`source_repo`（SourceRepoName）、`tag_count`（TagCount）、`tag_list`（TagList，字符串数组 ≤10）、`override`、`accelerate`、`platform`（Platform，repeatList，枚举 linux/amd64、linux/arm64、linux/arm、windows/x86、windows/x86-64、*/*）。
  - lifecycle：`scope`（INSTANCE/NAMESPACE/REPO）、`auto`、`schedule_time`（WEEK/MONTH）、`retention_tag_count`（RetentionTagCount）、`enable_delete_tag`（EnableDeleteTag）、`enable_delete_untagged_manifest`（EnableDeleteUntaggedManifest）、`dry_run`（持久化语义随模式不同，见实测契约）。
  - sync：`target_region`（TargetRegionId）、`target_instance`（TargetInstanceId）、`target_namespace`（TargetNamespaceName）、`target_repo`（TargetRepoName）、`namespace_filter`（NamespaceNameFilter）、`repo_filter`（RepoNameFilter）、`tag_filter`（TagFilter）、`sync_scope`（REPO/NAMESPACE/INSTANCE）、`sync_trigger`（INITIATIVE/PASSIVE，无 CLI 默认，仅显式给出时转发）、`target_user_id`（TargetUserId）、`link_id`（LinkId）、`priority`（1-5，云侧默认 3）。
- `trigger_type` 为 trigger 与 scan 共用 schema 字段，但枚举随类型不同（trigger=ALL/TAG_LIST/TAG_REG_EXP，scan=MANUAL/AUTO），由 hook 按类型校验枚举。
- 条件必填用 spec `require_when`（值条件 `rule_type=<type>`）与 hook 协作：create 时 build 必填 push_type/push_name/image_tag，trigger 必填 trigger_name/trigger_url/trigger_type（trigger_tag 按类型必填：TAG_LIST/TAG_REG_EXP 须给对应 Tag 条件，ALL 按实测空 Tag），scan 必填 rule_name/scan_scope/trigger_type/repo_tag_filter_pattern，subscription 必填 source_provider/source_repo/namespace/repo/platform，sync 必填 target_region/target_instance/tag_filter/sync_scope/rule_name；按 scope/匹配方式的条件必填由 hook 校验（见各类型节）。
- trigger_tag 形态随 trigger_type 校验/归一（hook）：TAG_LIST 数组字面量字符串（如 `["v1","v2"]`）、TAG_REG_EXP 正则字符串，二者均须给对应 Tag 条件；ALL 按实测处理空 Tag（回读为空）。形态不符或 TAG_LIST/TAG_REG_EXP 缺 Tag 条件 exit 1。
- 只读输出字段按类型归一：`create_time`/`modified_time`（UNIX 毫秒整数原样透传）、chain `scope_id`/`scope_type`、subscription `source_domain`、lifecycle `next_time`/`policies`、sync `local_instance`/`local_namespace`/`local_repo`/`local_region`/`sync_direction`/`cross_user`、trigger `repo_event`（只读事件类型，仅列表返回）等。

### 实测契约（与官方元数据/文档口径不一致处以此为准）

来源：#243 live_e2e R1（trigger，证据 ecctl-243-live-r1）、#244 live_e2e R1（实例五类，证据 ecctl-244-live-r1）与 #243 build 验收 run1/diag2（证据 ecctl-243-live-r9/build-acceptance），cr/2018-12-01 实测，RequestId 见各证据目录。

- trigger update：服务端要求 `TriggerName` 与 `TriggerUrl` **同传**（仅 name→`InvalidTriggerURL`，仅 url→`InvalidTriggerName`；元数据「二选一/至少其一」口径不成立）。缺省 `TriggerType`/`TriggerTag` 会被重置为 `TAG_REG_EXP`/`".*"`，要保持原类型须显式同传 type+tag。
- trigger create：`TriggerName` 拒绝短划线（`InvalidTriggerName`），下划线/字母数字可用；`TriggerType=ALL` 回读 `TriggerTag=""`（规则视图省略），TAG_LIST 回读数组。
- scan/subscription/lifecycle 的「规则不存在」业务码分别为 `SCAN_RULE_NOT_EXIST` / `ARTIFACT_SUBSCRIPTION_RULE_NOT_EXIST` / `ARTIFACT_LIFECYCLE_RULE_NOT_EXIST`（不是统一的 `RULE_NOT_EXIST`），NotFound 归一按 API 族映射。
- lifecycle：`DryRun` 仅随 `EnableDeleteUntaggedManifest=true` 持久化；tag 保留规则（`EnableDeleteTag=true`）create/update 传 `DryRun=true` 被服务端忽略（回读 false，仅改 DryRun 的 update 返回 `ARTIFACT_LIFECYCLE_RULE_NOT_MODIFIED`）。untagged 规则 `RetentionTagCount` 回读 null，且不出现在 `ListArtifactLifecycleRule` 任何取值下。每仓库 untagged 规则限额 1 条（重复创建→`ARTIFACT_LIFECYCLE_RULE_LIMIT_EXCEED`）。
- lifecycle list：`EnableDeleteTag` 未设置即省略、值转布尔（raw 不带或 false→成功空列表，true→仅 tag 规则）；不得发送非法 `InvalidEnable`。
- scan update：测试身份已加白（实测成功 exit 0）；正向验收须在获准环境成功更新并回读，白名单拒绝 exit 2 透传仅用于错误透传验证，不以拒绝替代正向成功。
- 实例规格：`Enterprise_Basic` 不支持 chain 与 sync（`ListChain`/`CreateRepoSyncRule`/`ListRepoSyncRule`→`INSATNCE_UNSUPPORT_CAPABILITY`，服务端码拼写如此）。chain 需高级版；sync 源实例需标准版/高级版（目标可为经济版/基础版/标准版/高级版）。
- build 源码绑定硬前置：账号未绑定源码平台时 `CreateRepoSourceCodeRepo` GITHUB/GITLAB/CODE/CODEUP→`SOURCE_ACCOUNT_NOT_AVAILABLE`，GITEE→`InternalError`（服务端错误，不推断账号状态）；`GetRepoSourceCodeRepo` 未绑定→`SOURCE_REPO_NOT_EXIST`；对未绑定仓库调用 build create/update/delete→`InvalidRepoId`。绑定需控制台 OAuth，API 不可自建。
- build update：服务端要求显式 `PushType`（省略→`InvalidPushType`，官方文档/元数据「可选」口径不成立）；显式传原值后其余字段可部分更新（与 lifecycle update 服务端必填同型）。
- build list/get：`ListRepoBuildRule` 服务端忽略 `PageNo`/`PageSize`（2/10 条规则下任意页码/页大小均单页全量返回）；get 派生读恒为一次全量 List 内精确匹配，CLI 分页遍历 hook 行为正确、无需改动。
- build 限额：每仓库 build 规则限额 10 条（创建第 11 条→`BUILD_RULE_LIMIT_EXCEED`），「创建足量规则使目标落在非首页」的跨页验收路径不可达。

## `ecctl acr rule create`

按 `--rule-type` 选择 binding，创建后以 get 派生回读（见 get）返回规则视图作为 final。共用必填 `--instance`、`--rule-type`；build/trigger 另必填 `--repository`。

- build → [CreateRepoBuildRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createrepobuildrule)，返回 BuildRuleId。类型必填 push_type/push_name/image_tag；可选 dockerfile_location/dockerfile_name/build_args/platforms（默认 linux/amd64）。PushName 支持正则命名捕获（如 `release-(?<imageTag>\w*)`），ImageTag 可引用捕获内容；设置正则或模板后仅支持自动构建（触发不在本资源范围）。BuildArgs/Platforms 按元数据编码 `BuildArgs.N`/`Platforms.N`。仓库未绑定源码时服务端 `InvalidRepoId`，透传 exit 2，不归一 NotFound。
- trigger → [CreateRepoTrigger](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createrepotrigger)，返回 TriggerId。类型必填 trigger_name/trigger_url/trigger_type；trigger_tag 按类型必填（TAG_LIST/TAG_REG_EXP 须给对应 Tag 条件），ALL 按实测处理空 Tag。名称拒短划线（实测）；ALL 回读 tag 为空（实测）。
- scan → [CreateScanRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createscanrule)，回读 GetScanRule。必填 InstanceId/RuleName(1-256)/ScanScope/TriggerType/RepoTagFilterPattern；可选 ScanType（云侧默认 VUL）、Namespaces/RepoNames。条件必填（hook）：INSTANCE 时两者必须为空；NAMESPACE 时 Namespaces 非空且 RepoNames 为空；REPO 时 Namespaces 恰好一个且 RepoNames 非空。`id_from=$.ScanRuleId`。TriggerType=AUTO 会在镜像推送时自动扫描，E2E 对 INSTANCE 级用 MANUAL。
- chain → [CreateChain](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createchain)，回读 GetChain。必填 InstanceId/Name；RepoNamespaceName/RepoName 文档标可选但元数据 `doc_required=true` 且作用范围为命名空间+仓库，CLI 将 `--namespace`/`--repo` 设为 create 必填（实际接受度记 live 观察）。可选 Description/ChainConfig（JSON 字符串透传）/ScopeExclude（repeatList）。`id_from=$.ChainId`。前提：高级版实例。
- subscription → [CreateArtifactSubscriptionRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createartifactsubscriptionrule)，回读 GetArtifactSubscriptionRule。必填 InstanceId/SourceProvider/SourceRepoName/NamespaceName/RepoName/Platform。条件必填（hook）：SourceNamespaceName 在 DOCKER_HUB 时云侧默认 library，其他 provider 必填。匹配方式二选一（官方约束，hook）：传 TagList（≤10）逐个点查，不能同时传 TagRegexp/TagCount；不传 TagList 时 TagRegexp 与 TagCount 必须同时传。匹配方式创建后不可更改（删建）。可选 Override/Accelerate（公测，E2E 显式 false）。`id_from=$.RuleId`。
- lifecycle → [CreateArtifactLifecycleRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createartifactlifecyclerule)，回读 GetArtifactLifecycleRule。必填 InstanceId；RetentionTagCount 官方用户指南标必填（tag 保留模式），CLI 在 EnableDeleteTag=true 时设为必填，untagged 模式（EnableDeleteUntaggedManifest=true）不要求且回读 null（实测）。可选 Auto/ScheduleTime/NamespaceName/RepoName/TagRegexp（云侧默认 `.*`）/EnableDeleteTag/EnableDeleteUntaggedManifest/Scope/DryRun。条件约束（hook）：EnableDeleteTag 与 EnableDeleteUntaggedManifest 只能一个为 true；Auto=true 时 ScheduleTime 必填；Scope=REPO 时 namespace+repo 必填、NAMESPACE 时 namespace 必填、INSTANCE 时两者必须为空。`id_from=$.RuleId`。DryRun 持久化语义见实测契约。
- sync → [CreateRepoSyncRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createreposyncrule)，回读走列表精确匹配。必填 InstanceId(源)/TargetRegionId/TargetInstanceId/TagFilter/SyncScope/SyncRuleName。SyncTrigger 文档标可选、元数据 docREQ，支持 INITIATIVE/PASSIVE；CLI 不设默认，仅转发显式给出的 `--sync-trigger`，省略时不发送该参数保留服务端语义（离线 binding 单测断言请求级省略，隔离环境 live 验证）。条件必填（hook，按 SyncScope）：REPO 时源 namespace+repo 与目标 namespace+repo 必填；NAMESPACE 时源/目标 namespace 必填；INSTANCE 时 NamespaceNameFilter/RepoNameFilter 生效（NamespaceNameFilter 仅 INSTANCE 有效，RepoNameFilter 仅 INSTANCE/NAMESPACE 有效，官方原文）。可选 TargetUserId（跨账号必填，云侧约束）/LinkId/Priority。`id_from=$.SyncRuleId`。前提：源实例标准版/高级版。

七类 create 均为同步接口，返回规则 ID 后回读规则视图作为 final。

## `ecctl acr rule update`

按 `--rule-type` 选择 binding + get 派生回读。共用必填 `--instance`、`--rule-type`、位置参数 `<rule-id>`；build/trigger 另必填 `--repository`。

- build → [UpdateRepoBuildRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-updaterepobuildrule)。类型专属字段 push_type/push_name/image_tag/dockerfile_location/dockerfile_name/build_args/platforms 官方与元数据均标可选；CLI 不做隐式 read-modify-write，只发送用户显式提供的字段。
- trigger → [UpdateRepoTrigger](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-updaterepotrigger)。**显式完整更新（维护者口径＋实测）：TriggerName、TriggerUrl 与 TriggerType 须同传**，用 `require_when`（`rule_type=trigger` ⇒ trigger_name、trigger_url、trigger_type 均必填）强制，缺任一 exit 1 且无云调用。trigger_tag 按类型校验：TAG_LIST/TAG_REG_EXP 各自须给对应 Tag 条件，ALL 按实测处理空 Tag。云端缺省 TriggerType/TriggerTag 会重置为 TAG_REG_EXP/".*" 作为实测事实保留（见实测契约），故 CLI 要求显式完整更新、不隐式补齐。
- scan → [UpdateScanRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-updatescanrule)，回读 GetScanRule。官方原文「此 API 白名单开放，请提交工单获取支持」。全量替换语义：RuleName/ScanScope/TriggerType/RepoTagFilterPattern 均必填，CLI 全部 required，不隐式读改写；请求无 ScanType，扫描类型不可经 update 修改（删建，文档如实说明）。白名单拒绝时透传 exit 2 保留原始 code/message/request_id（仅用于错误透传验证）；CLI 校验错误 exit 1 无云调用。测试身份已加白，正向验收须成功更新并回读，不以拒绝替代正向成功。
- chain → [UpdateChain](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-updatechain)，回读 GetChain。API 必填 Name/ChainConfig，可选 Description/ScopeExclude；请求无 RepoName/RepoNamespaceName，作用范围创建后不可经 update 修改。按 #244 要求「更新时保留未修改的 ScopeExclude 等配置」：workflow 先 GetChain 回读，未显式传入的 rule_name/description/chain_config/scope_exclude 以当前值补齐后全量重发（读改写合并由 binding hook 完成），显式传入字段覆盖当前值。GetChain 的 ChainConfig 为对象、写接口为 JSON 字符串，回序列化保真度列 live 观察；若云侧拒绝回读配置，改为要求显式 `--chain-config` 并如实记录。
- subscription → [UpdateArtifactSubscriptionRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-updateartifactsubscriptionrule)，回读 GetArtifactSubscriptionRule。部分更新语义：除 InstanceId/RuleId 外全部可选，不隐式补齐。官方约束：TagList 仅当规则创建时按 TagList 匹配才可传，且不能同时传 TagRegexp/TagCount；不传或传空列表保留原有标签列表，不支持清空；匹配方式不可更改。hook 拒绝 tag_list 与 tag_regexp/tag_count 同传（exit 1）；匹配方式与创建不符由云侧拒绝透传（exit 2）。
- lifecycle → [UpdateArtifactLifecycleRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-updateartifactlifecyclerule)，回读 GetArtifactLifecycleRule。部分更新语义：除 InstanceId/RuleId 外全部可选，不隐式补齐；XOR 与 scope 条件约束同 create（对显式传入值校验）。DryRun 持久化与 NOT_MODIFIED 语义见实测契约。
- sync → 公开 API 无 UpdateRepoSyncRule。`update --rule-type sync` 在发出任何云请求前返回明确的不支持错误（exit 1，i18n 文案说明需删除旧规则并创建新规则）；规则修改由用户显式管理旧/新规则，CLI 不做隐式删建。

## `ecctl acr rule delete`

按 `--rule-type` 选择 binding。共用必填 `--instance`、`--rule-type`、位置参数 `<rule-id>`；build/trigger 另必填 `--repository`。

- build → [DeleteRepoBuildRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deleterepobuildrule)；trigger → [DeleteRepoTrigger](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deleterepotrigger)；scan → [DeleteScanRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deletescanrule)；chain → [DeleteChain](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deletechain)；subscription → [DeleteArtifactSubscriptionRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deleteartifactsubscriptionrule)；lifecycle → [DeleteArtifactLifecycleRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deleteartifactlifecyclerule)；sync → [DeleteRepoSyncRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deletereposyncrule)（InstanceId+SyncRuleId）。

安全语义：七类 delete 都只删除指定规则，无级联删除（不删除仓库/命名空间/镜像/其它规则/源码绑定/已同步或已订阅镜像），故无 `--force` 开关（先例 `ecs.keypair` delete 无级联即无 force）。删除是同步接口，默认等待 absent：scan/chain/subscription/lifecycle 等待对应 Get 返回 NotFound；build/trigger/sync 等待 get 派生匹配耗尽（见 get）。支持 `--no-wait`/`--timeout`。规则不存在时的业务码归一见「错误归一」。

## `ecctl acr rule get`

按 `--rule-type` 派生。共用必填 `--instance`、`--rule-type`；build/trigger 另必填 `--repository`；定位键为位置参数 `<rule-id>`。

- scan → [GetScanRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getscanrule)（InstanceId+ScanRuleId）；chain → [GetChain](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getchain)（InstanceId+ChainId）；subscription → [GetArtifactSubscriptionRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getartifactsubscriptionrule)（InstanceId+RuleId）；lifecycle → [GetArtifactLifecycleRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getartifactlifecyclerule)（InstanceId+RuleId）。云侧返回不存在业务码时归一 NotFound（exit 4）。
- build → [ListRepoBuildRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listrepobuildrule)，在同一 InstanceId+RepoId 的 BuildRules 中**精确匹配** BuildRuleId（遍历逻辑按页推进，但服务端忽略 PageNo/PageSize、实际单次全量返回，见实测契约；逻辑不变）。
- trigger → [ListRepoTrigger](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listrepotrigger)，在同一 InstanceId+RepoId 的无分页 Triggers 中**精确匹配** TriggerId。
- sync → [ListRepoSyncRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listreposyncrule)，在源实例的分页结果内按 SyncRuleId **跨页精确匹配**（公开 API 无 GetRepoSyncRule）。

派生语义（build/trigger/sync 一致）：在所属作用域内精确匹配规则 ID，命中即返回该规则视图；遍历耗尽仍缺失归一项目通用 NotFound（exit 4）。任一页/次查询失败（`Code != success` 或 `IsSuccess=false`，含 HTTP200 业务码形态）按失败透传，不得因 HTTP200 视为成功或误判 absent。跨仓库查找（build/trigger 规则 ID 属其它仓库）因扫描限定在当前 InstanceId+RepoId，自然命中缺失→NotFound（exit 4），满足「跨仓库查找拒绝」验收。

**实现落点（引擎扩展，需评审重点关注）**：现有 spec 引擎的 probe/binding 不支持「客户端跨页/列表精确匹配 + NotFound」的派生读。沿用本工作项候选已引入的**最小、opt-in 声明式 workflow `hook` step**：spec 以 `hook: find_rule` 声明派生读，配 `when`/`unless` 按类型路由、`api_calls` 透明登记实际调用的 List API、`not_found: error|empty` 复用现有 NotFound 语义；Go hook（`specs/acr/rule.go`）只承担跨页遍历/精确匹配这一 spec 无法表达的派生，经 `CallRaw` 调用并在 `actions[]` 留痕。该 step 通用、显式、仅声明时生效，不改动既有 probe/binding 行为，附边界测试证明零回归；create/update 的回读与 delete 的消失断言复用同一 hook。被拒替代方案：binding before-hook 预扫描+注入页码再重复调用 List API 取项——冗余调用、扫描与重取间竞态、match 机制本为批量写状态校验设计，属补偿性复杂度，不采用。

## `ecctl acr rule list`

按 `--rule-type` 选择 binding。共用必填 `--instance`、`--rule-type`；build/trigger 另必填 `--repository`。

分页方式（跟随底层 API）：

- build/scan/chain/subscription/lifecycle/sync：仅页码分页（PageNo/PageSize/TotalCount），锁内元数据均无 token 分页。暴露 `--limit`（映射 PageSize，默认 100 或 API 最大值）与 `--page`（映射 PageNo，默认 1），不暴露 `--next-token`。build 响应 TotalCount 为字符串，输出顶层 total 时转整数；各 API PageSize 实际上限留 live 核验。build 实测服务端忽略 PageNo/PageSize（见实测契约），CLI 仍按原样暴露并转发，不做客户端模拟分页。
- trigger：无分页，一次返回全部 Triggers（先例 `ack.version` list 全量返回）。不暴露 `--page`/`--limit`/`--next-token`，输出省略顶层 total/pagination，不用当前数量冒充 total。

筛选（所有筛选走 `--filter key=value`，不设独立筛选 flag；不适用于选中类型的 filter 由 hook exit 1 拒绝）：

- scan：`--filter scan-type=`（ScanType）。
- chain：`--filter namespace=`/`--filter repo=`（RepoNamespaceName/RepoName）。
- lifecycle：`--filter enable-delete-tag=`（EnableDeleteTag，未设置即省略、值转布尔，见实测契约；缺省与显式 false 是否在绑定中等价处理，待 live 核实实际 RPC 编码及结果）。
- sync：`--filter namespace=`/`repo=`/`target-instance=`/`target-region=`（NamespaceName/RepoName/TargetInstanceId/TargetRegionId）。
- build/trigger/subscription：List 请求无服务端业务过滤参数，不提供 `--filter` 服务端筛选；如需按字段过滤由调用方对输出做客户端过滤。

list 输出统一 `pagination.limit/returned`、`has_more` 与 `rules[]`（trigger 省略 pagination）；sync get 的翻页匹配对调用方透明，不暴露中间页。列表项字段与 get 视图一致。

## 错误归一（cr HTTP200 业务码）

cr/2018-12-01 大量错误以 HTTP200 + 响应体业务码返回，绕过 SDK 传输错误路径的 NotFound 归一（先例 `pkg/aliyun/acr_repository.go` per-product 业务码映射）。本资源沿用该模式，在候选内对业务码做显式归一，保留原始 code/message/request_id 到 `actions[]`（`ecerrors.WithRawCause` + `WithRequestID`）：

- get：原生 Get 类型按各族不存在码归一 NotFound（scan=`SCAN_RULE_NOT_EXIST`、subscription=`ARTIFACT_SUBSCRIPTION_RULE_NOT_EXIST`、lifecycle=`ARTIFACT_LIFECYCLE_RULE_NOT_EXIST`，chain 确切码留 live 复现）；build/trigger/sync 派生扫描耗尽缺失→客户端直接归一 NotFound（exit 4）。
- update/delete：明确引用规则 ID 且服务端返回「规则不存在」业务码→归一 NotFound（exit 4），按 API 族实证码映射，不得凭操作名臆测（build 未绑定仓库返回 `InvalidRepoId`，不是规则缺失码）。
- 前置/能力问题不归一 NotFound，按服务错误透传（exit 2）保留原始信息：`SOURCE_REPO_NOT_EXIST`（源码绑定缺失）、`InvalidRepoId`（build 仓库未绑定源码）、`SOURCE_ACCOUNT_NOT_AVAILABLE`（源码平台未绑定）、`INSATNCE_UNSUPPORT_CAPABILITY`（实例规格不支持 chain/sync，服务端拼写如此）。
- 客户端校验错误（类型/字段不匹配、条件必填缺失、sync update 不支持、trigger update 缺 name/url）exit 1 且不产生云调用；云侧拒绝（含 scan 白名单、chain 非高级版、订阅匹配方式不符）exit 2 原样透传。
- 其余业务码按 `openAPIBusinessError` 透传（exit 2）。各操作 `Code`/`IsSuccess` 实际类型与成功值（scan 文档 integer 0 vs 元数据 "success"）原样保留，成功判定以 HTTP 成功 + 资源 ID/视图返回为准，实际值记 live 观察。

## 敏感值处理（trigger Webhook 地址）

`--trigger-url` 是可能携带凭据/token 的 Webhook 回调地址，属敏感值。沿用项目现有脱敏机制（`pkg/aliyun/caller.go` 的 URL/赋值脱敏与 `e2e/internal/report/redact.go` 的报告脱敏），不新增脱敏分支；`actions[]`/报告中不回显完整敏感地址。E2E 用隔离、占位的 Webhook 目标（不指向真实生产回调），验收只验证配置回读一致、不实际触发回调。测试环境标识一律用占位符。

## 权限与计费前提

RAM 权限（逐 API 对照官方帮助文档「授权信息」表核实；**OpenAPI 操作名 ≠ RAM 授权项**，以官方授权表为准）：

- build：`cr:CreateRepositoryBuildRule` / `cr:ListRepositoryBuildRule` / `cr:UpdateRepositoryBuildRule` / `cr:DeleteRepositoryBuildRule`（资源类型 Repository，`acs:cr:{regionId}:{accountId}:repository/{instanceid}/{namespacename}/{repositoryname}`）。
- trigger：`cr:CreateWebHook` / `cr:ListWebHook` / `cr:UpdateWebHook` / `cr:DeleteWebHook`（资源类型 Repository，同上 ARN；授权项是 WebHook 而非 RepositoryTrigger）。
- scan：`cr:<ApiName>`，ARN `acs:cr:{region}:{account}:instance/{instanceId}/scanrule/*`；chain：`cr:<ApiName>`，ARN `acs:cr:{region}:{account}:instance/{instanceId}/chain/*`（UpdateChain 文档授权粒度为全部资源）；subscription/lifecycle/sync 按各文档授权表 `cr:<ApiName>`。
- build 前置查询/校验（非主命令）：`cr:GetSourceRepository`（资源类型 RepoSourceCodeRepo）；绑定创建 `cr:CreateSourceRepository`。

E2E 身份已实证持有 AdministratorAccess，覆盖上述权限。

计费：七类规则本身免费；付费前置是 run-scoped 新建企业版实例（维护者 2026-12-15 指示：E2E 的 ACR 实例也须新建、不复用已有资源）。build 验收补跑为唯一例外：按维护者 2026-12-16 指示复用已绑定源码平台的受保护实例（mode=lookup，零变更），无付费创建。经既有 `ecctl acr instance create`（BSS CreateInstance，Subscription 预付费、自动支付）新建两个本轮专用实例：源实例 `--spec advanced`（Enterprise_Advanced，同时满足 chain 高级版与 sync 源标准版/高级版要求）、sync 目标实例 `--spec basic`（目标可为基础版），周期均 1 个月；测完经 `ecctl acr instance delete`（BSS RefundInstance，ImmediatelyRelease=1）退订释放并回读。预算上限=2 个实例×1 个月订阅费用（实际金额以 BSS 订单为准）；退订仅退还实付金额、已用代金券不退、退订不可恢复。RefundInstance 仅支持直销客户且产品支持不保证：若返回产品支持限制，须维护者提交工单开通，期间按 RequestId 人工 Gate，不静默跳过。测试账号的下单/自动支付能力与退订可用性为 live 预检项，不可用时按 RequestId 交维护者。scan update 需白名单（提交工单开通，测试身份已加白）。subscription 的 Accelerate 为公测能力，CLI 默认不启用；订阅可能从公共源拉取镜像产生少量存储，E2E 限定 TagCount=1 或单标签并清理目标仓库。本资源只管理规则、不触发构建/回调/同步/订阅执行；build 绑定置 AutoBuild=false 避免自动触发构建。

## 兼容性

- 入口收敛为产品级 `acr.rule`（无父资源），取代本工作项候选已实现但**未合入 main、未推送**的 `acr.repository.rule`（build/trigger），并吸收 #244 候选 `acr.instance.rule`（scan/chain/subscription/lifecycle/sync）的已确认范围。两者均未公开发布，无废弃面；implement 阶段将 `specs/acr/repository-rule.yaml` 改名为 `specs/acr/rule.yaml`（去除 parent）、删除旧设计 `docs/design/acr/repository-rule.md` 与旧参考页/用例，统一为本资源。
- 不改动既有资源命令面；`acr.repository`/`acr.namespace`/`acr.instance` 不受影响。共享面（`specs/acr/product.yaml`、`pkg/spec/catalog_generated.go`、`e2e/coverage.yaml`）只追加不重写已交付内容；与 #244 候选不重复合并同一共享文件（本资源一次性追加 rule）。
- 唯一共享引擎变更是 opt-in workflow `hook` step（见 get），仅声明时生效、附边界测试证明对既有 spec 零回归；该扩展通用，不夹带 acr 专属逻辑，sync get 复用同一 step。
- 改 specs 后运行 `make generate` 并提交生成物；离线阶段跑 spec lint 与全能力面检查，确认既有 binding/probe 不受影响。
- 分支覆盖键随入口收敛为 `acr/rule`；live delta 仅本资源 5 个操作（create/get/list/update/delete，逐类型断言，sync update 为不支持负例）。`acr/instance` 资源级 E2E exclusion 维持不变（其 create/delete 不登记为该资源的自动化操作）；本资源 E2E 以 `ecctl acr instance create/delete` 作 run-scoped 付费前置，授权来源为维护者 2026-12-15「实例也须新建、不复用已有资源」指示与本设计批准，不登记 acr/instance 操作、不改写 exclusion 条目。caselint 允许跨资源依赖步骤引用 excluded 资源；实例 create 步骤须带 teardown，并在 `e2e/sweep.yaml` 为 `acr/instance` 登记 non_sweepable（unsafe-delete：付费退订不可恢复，run teardown + cleanup journal 为恢复路径）。
- 交付物：资源规格 `specs/acr/rule.yaml`、本设计、中文资源参考文档 `website/i18n/zh-Hans/docusaurus-plugin-content-docs/current/reference/resources/acr/rule.md`、生命周期 E2E 用例 `e2e/cases/acr/rule-lifecycle.yaml`；合并评审通知附中文资源文档链接。

## 验证与清理（E2E）

授权执行端、身份、地域：沿用本工作项既有授权（AdministratorAccess 测试身份、可信 STS pin、私有配置明确地域）。维护者已授权 #243 为 E2E 新建本轮专用临时测试仓库，测完删除，失败也按实际创建的资源清理并回读确认；维护者 2026-12-15 进一步指示 E2E 的 ACR 实例也须新建、不复用已有资源，故本轮实例亦为 run-scoped 自建自清（付费，见「权限与计费前提」）。run-scoped 资源用 run-id 前缀命名，public 面。

canonical 用例 `e2e/cases/acr/rule-lifecycle.yaml`（一个资源一个 canonical lifecycle case），surface public，按类型分组顺序执行七段独立生命周期断言。live 前先 `make -C e2e lint`；public 用例 runner 参数 `--ecctl-bin e2e/bin/ecctl-public --surface public`。

前置（环境标识用占位符，live 预检核实；实例为 run-scoped 新建，其余自建或按阻塞交维护者）：

- `acr.instance`（run-scoped 新建，付费）：源实例 `<cri-source-id>`（cn-beijing region profile，`ecctl acr instance create --spec advanced`，Enterprise_Advanced）承载全部七类（含 chain 高级版与 sync 源要求）；sync 目标实例 `<cri-target-id>`（`<target-region>`，`--spec basic`）。均等待 RUNNING 后使用，测完退订释放并回读。预检：测试账号下单/自动支付能力、RefundInstance 可用性（直销/产品支持）；创建或退订失败按 RequestId 人工 Gate 交维护者，不盲目重试。不复用任何既有实例（含原共享 Basic 实例）；唯一例外为 build 验收，按维护者 2026-12-16 指示复用已绑定受保护实例（mode=lookup，零变更，见下条 build 前置），其余六类不适用该例外。
- build 源码绑定（前置已按维护者 2026-12-16 指示解决）：测试账号自身未绑定源码平台账号（probe5 逐类型实测 CreateRepoSourceCodeRepo GITHUB/GITLAB/CODE/CODEUP→SOURCE_ACCOUNT_NOT_AVAILABLE、GITEE→InternalError；绑定需控制台 OAuth，API 不可自建），且维护者实测新建实例不继承既有绑定。维护者已指定一台已绑定源码平台的企业版实例 `<cri-bound-id>`（cn-beijing）作为受保护 lookup 前置：禁止退订、删除、改配置或变更既有绑定；并授权在其绑定源码组织内新建含最小 Dockerfile 的临时源码库（原交接库已实测删除，不再使用；该实例上账号级绑定已实证有效，探测越过绑定检查停在源码库存在性检查）。build 验收用本地变体用例执行：受保护实例 lookup + 本轮新建隔离命名空间/私有镜像仓库 + 绑定（AutoBuild=false，不触发实际构建）；环境标识（实例/账号/仓库路径/凭证）仅经执行端本地私有配置注入，不进入仓库与任何公开材料，原始证据仅留本地。临时源码库保留至最终公开验证轮结束后删除并回读；缺少可用源码库或权限时在 Harness 反馈维护者。build 全生命周期与全量列表精确匹配验收保留（跨页命中已实测服务端不可达，见实测契约）。
- chain 高级版：由 run 自建 advanced 源实例覆盖，无需独立 lookup 前置；预检 GetInstance 回读 `InstanceSpecification=Enterprise_Advanced`。不符则按 RequestId 交维护者，不静默跳过。
- sync 源/目标：源=run 自建 advanced 源实例（Basic 不支持，实测 INSATNCE_UNSUPPORT_CAPABILITY），目标=run 自建 basic 目标实例（`<target-region>`）；无需 lookup 前置。创建失败按 RequestId 交维护者。

本次运行专属依赖由执行 Agent 自建自清：实例 2 个（advanced 源 + basic 目标，付费，见「权限与计费前提」）；命名空间 + 仓库（build/trigger 作用仓库、scan/chain/lifecycle tag 模式作用仓库、lifecycle untagged 模式隔离仓库、subscription 隔离目标仓库、sync 源/目标仓库）免费，名称带 run 前缀；规则各 1-2 条（lifecycle 两模式共 2 条，untagged 每仓库限额 1 条用新建隔离仓库）。预算上限=2 实例×1 个月订阅 + 上述免费资源；subscription 源用 DOCKER_HUB library/nginx 单标签，最多拉取 1 个镜像到隔离目标仓库。

步骤与断言（每操作遵守三轮上限：复现、一次诊断重跑、最终公开验证）：

1. trigger：create ALL/隔离 Webhook（ALL 空 Tag）→ id 前缀 `crw-`、回读字段一致（ALL tag 为空）；get（列表精确匹配）；list 全量含该规则、无 pagination；update 显式完整更新同传 name+url+trigger-type（验证缺 name/url/type 任一→exit 1 无云调用；TAG_LIST/TAG_REG_EXP 各自校验 Tag 条件、ALL 空 Tag）→ 回读触发类型与条件一致；delete → get exit 4。负例：错误 rule-type/错误 ID 前缀/跨类型字段→exit 1；跨仓库 get→exit 4。云端省略 type/tag 重置为 TAG_REG_EXP/".*" 的实测事实保留（见实测契约）。
2. build（前置就绪后，仍 13 步）：create GIT_BRANCH/master/v1 → id 前缀 `crbr-`、回读一致；create 第二条规则（image-tag v2）；get 全量列表内精确匹配（断言 >=1 次 ListRepoBuildRule 调用且 id 命中；服务端忽略分页参数、单次全量返回，见实测契约）；list 断言成员唯一且 total 为整数；update 显式携带 `--push-type GIT_BRANCH` 改 image-tag/push-name（PushType 服务端必填，见实测契约）→ 回读一致；delete → get exit 4。原跨页两步（second page list + across pages get）1:1 替换为 list 全量断言（两条规则各唯一命中）+ 第二规则精确匹配 get（id 命中、>=1 次 List 调用）。
3. scan：create INSTANCE+MANUAL（pattern `^<prefix>-.*`）→ id 前缀 `crscnr-`、回读一致；get；list `--limit 1` 分页 + 默认成员断言；update 改名与 pattern（其余必填原值重发）→ 获准环境成功更新并回读新值（正向验收必须成功）；白名单拒绝 exit 2 透传仅作错误透传验证（独立负例/观察，不替代正向验收）；create NAMESPACE+AUTO+SBOM 验证条件参数（不支持 SBOM 时记录云错误后改 VUL 诊断重跑）；负例 NAMESPACE 缺 namespaces→exit 1 无云调用；delete → get exit 4。
4. chain（高级版前置就绪后）：run 自建 ns+repo 上 create 最小扫描节点配置 → id 前缀 `chi-`、回读 ScopeType/ScopeId；get/list（namespace/repo filter）；update 仅改 rule-name → 回读确认 ChainConfig/ScopeExclude 保留；delete → get exit 4。
5. subscription：create DOCKER_HUB library/nginx → 隔离目标 ns+repo，TagList=[latest]、Platform=[linux/amd64]、Accelerate=false、Override=false → id 前缀 `crasr-`、回读来源/目标/平台；get/list；update 改 tag-list（同匹配方式）→ 回读新标签；负例 tag-list 与 tag-regexp 同传→exit 1 无云调用；delete → get exit 4；清理目标仓库内已订阅镜像（随仓库删除）。
6. lifecycle（两模式分别测，均 Auto=false，全程不触发真实清理）：【tag 保留模式】create Scope=REPO（run 自建 ns+repo）、Auto=false、EnableDeleteTag=true、RetentionTagCount=1、DryRun=true → id 前缀 `cralr-`、回读 dry_run=false（tag 模式 DryRun 被忽略，实测）；get/list（enable-delete-tag=true filter）；update 改 retention-tag-count → 回读新值；delete → get exit 4。【untagged 模式，隔离仓库】create EnableDeleteUntaggedManifest=true、Auto=false、DryRun=true → 回读 dry_run=true（持久化，实测）；按 ID 查询；按实测不进入 list（任何 enable-delete-tag 取值）且回读保留数为 null；delete → get exit 4。负例：两个 enable 开关同真→exit 1 无云调用。EnableDeleteTag 缺省/显式 false/true 验证实际 RPC 编码及结果（确认缺省与 false 是否可在绑定中等价处理，记录实际）。
7. sync（run 自建 advanced 源 + basic 目标实例就绪后）：create REPO 级（源=run 自建 ns+repo，目标=run 自建目标实例 `<cri-target-id>`/`<target-region>` 的独立 ns，显式 SyncTrigger=INITIATIVE、TagFilter `^<prefix>-.*`）→ id 前缀 `crsr-`、列表匹配回读源/目标/范围；get（分页精确匹配）；list（target-instance filter）；update → exit 1 明确不支持且无云调用；delete → get exit 4。另在隔离 ns+repo 上省略 `--sync-trigger` 再 create 一条 REPO 级（CLI 不发送该参数），列表匹配回读并记录服务端实际 SyncTrigger 值（PASSIVE 仅文档示例值），随后 delete。全程不推镜像，即使服务端语义为 PASSIVE 也不产生同步流量。
8. 跨类型负例：`--rule-type scan` 携带 `--sync-scope`→exit 1 无云调用；get 不带 `--rule-type`→exit 1。

清理顺序：七类规则（trigger→build→scan→chain→subscription→lifecycle→sync，teardown 兜底）→ run 自建仓库（含订阅目标仓库与 sync 目标仓库，`--force`）→ run 自建命名空间（含目标实例上的 sync 目标 ns）→ run 自建实例（先目标后源，`ecctl acr instance delete` 退订释放，等待列表消失并 GetInstance 回读不存在）；cleanup journal 确认全部清理并回读（规则 get exit 4、仓库/命名空间删除后回读不存在、实例退订后回读不存在）。主用例不复用既有实例；本轮创建的实例必须全部退订释放。退订失败（产品支持限制等）保留 RequestId 人工 Gate 交维护者，journal 记录未退订状态，不静默跳过。build 绑定随仓库删除移除。build 验收补跑仅清理本轮新建的规则、镜像仓库与命名空间并回读确认；受保护 lookup 实例及其既有绑定/仓库零变更、不退订；临时源码库在最终公开验证轮结束后删除并回读。

门禁：离线检查整个匹配能力面，拒绝无效条目；live 仅跑变更操作（七类型各 create/get/list/update/delete，sync update 为不支持负例）及必要依赖（instance create/delete（付费前置）、namespace create/delete、repository create/delete、build 源码绑定 create/get），逐项 `live-pass`、无新增 `offline`/invalid（经批准的例外除外）、清理已确认。

## 待核实契约（live 观察项，不阻塞设计）

- build/trigger update/delete 对不存在规则 ID 的确切业务码（按类型，NotFound 归一依据）；chain get/delete absent 码；ListRepoBuildRule 对未绑定仓库的行为（空还是 InvalidRepoId）。
- 各 list API PageSize 实际上限与默认值；build TotalCount 字符串→整数；create 响应额外字段。
- 各操作 Code/IsSuccess 实际类型与成功值（scan 文档 integer 0 vs 元数据 "success"）。
- CreateChain 对 RepoNamespaceName/RepoName 的实际必填性；最小 ChainConfig 写形状；GetChain 回读 ChainConfig 回序列化后 UpdateChain 的接受度（失败则 update 改为要求显式 `--chain-config` 并更新文档）。
- subscription 创建后是否立即触发订阅拉取；TagList 点查实际行为。
- lifecycle Scope/ScheduleTime 完整枚举（元数据未列枚举，用户指南证实 INSTANCE/NAMESPACE/REPO 与每周/每月）；DryRun 回读与 NextTime 行为；EnableDeleteTag 缺省/显式 false/true 的实际 RPC 编码及结果（缺省与 false 是否可在绑定中等价处理）。
- sync 同账号跨实例 INITIATIVE 规则创建的实际约束；ListRepoSyncRule 的 SyncDirection/CrossUser 实际值；省略 `--sync-trigger` 时服务端实际 SyncTrigger 值。
- CreateTime/ModifiedTime 实际单位（文档 UNIX 毫秒）。
- BSS CreateInstance 下单/自动支付实际行为与到 RUNNING 时长；RefundInstance 退订受理、实付退款与产品支持限制（直销客户约束）；advanced 新实例上 chain/sync 能力回读（不应再现 INSATNCE_UNSUPPORT_CAPABILITY）。

## 暂不进入主命令面的 API

- 构建记录与触发执行：`CreateBuildRecordByRule`/`CreateBuildRecordByRecord`/`GetRepoBuildRecord`/`GetRepoBuildRecordStatus`/`ListRepoBuildRecord`/`ListRepoBuildRecordLog`/`CancelRepoBuildRecord`/`StartRepoBuildByRule`（单独执行对象）。
- 加速镜像构建规则：`CreateArtifactBuildRule`/`GetArtifactBuildRule`/`ListArtifactBuildTaskLog`/`CancelArtifactBuildTask`（#248 不同资源）。
- 源码绑定管理：`CreateRepoSourceCodeRepo`/`UpdateRepoSourceCodeRepo` 仅作 build 前置查询/校验（`GetRepoSourceCodeRepo`），不暴露主命令。
- 同步任务（CreateRepoSyncTask/GetRepoSyncTask/ListRepoSyncTask 等）、订阅任务（CreateArtifactSubscriptionTask/GetArtifactSubscriptionTask/ListArtifactSubscriptionTask/GetArtifactSubscriptionTaskResult）、交付链执行记录（ListChainInstance）、扫描任务/结果类 API：后续独立范围。
- 个人版（`cr/2016-06-07` ROA）：不在固定元数据锁，本期不支持。

## 来源

- GitHub [Issue #243](https://github.com/aliyun/elastic-compute-control-cli/issues/243)（统一范围，并入 [#242](https://github.com/aliyun/elastic-compute-control-cli/issues/242) Webhook）；[#244](https://github.com/aliyun/elastic-compute-control-cli/issues/244)（实例规则与同步规则已确认范围，#241/#245/#246/#247 已按 duplicate 并入）；承接 [#147](https://github.com/aliyun/elastic-compute-control-cli/issues/147)。维护者 2026-12-14 入口收敛决策（Harness 工作项评论）。
- [ACR OpenAPI cr/2018-12-01 概览](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-overview)
- build：[CreateRepoBuildRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createrepobuildrule) / [ListRepoBuildRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listrepobuildrule) / [UpdateRepoBuildRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-updaterepobuildrule) / [DeleteRepoBuildRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deleterepobuildrule)
- trigger：[CreateRepoTrigger](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createrepotrigger) / [ListRepoTrigger](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listrepotrigger) / [UpdateRepoTrigger](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-updaterepotrigger) / [DeleteRepoTrigger](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deleterepotrigger)
- scan：[CreateScanRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createscanrule) / [GetScanRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getscanrule) / [ListScanRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listscanrule) / [UpdateScanRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-updatescanrule) / [DeleteScanRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deletescanrule)
- chain：[CreateChain](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createchain) / [GetChain](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getchain) / [ListChain](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listchain) / [UpdateChain](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-updatechain) / [DeleteChain](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deletechain) / [创建云原生交付链（高级版前提）](https://help.aliyun.com/zh/acr/user-guide/create-a-delivery-chain)
- subscription：[CreateArtifactSubscriptionRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createartifactsubscriptionrule) / [GetArtifactSubscriptionRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getartifactsubscriptionrule) / [ListArtifactSubscriptionRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listartifactsubscriptionrule) / [UpdateArtifactSubscriptionRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-updateartifactsubscriptionrule) / [DeleteArtifactSubscriptionRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deleteartifactsubscriptionrule)
- lifecycle：[CreateArtifactLifecycleRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createartifactlifecyclerule) / [GetArtifactLifecycleRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getartifactlifecyclerule) / [ListArtifactLifecycleRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listartifactlifecyclerule) / [UpdateArtifactLifecycleRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-updateartifactlifecyclerule) / [DeleteArtifactLifecycleRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deleteartifactlifecyclerule) / [通过设置版本保留策略清理制品版本](https://help.aliyun.com/zh/acr/user-guide/delete-image-tags)
- sync：[CreateRepoSyncRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createreposyncrule) / [ListRepoSyncRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listreposyncrule) / [DeleteRepoSyncRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deletereposyncrule) / [同账号实例间镜像同步（源标准版/高级版前提）](https://help.aliyun.com/zh/acr/user-guide/replicate-images-between-instances-in-the-same-account)
- 前置：[GetRepoSourceCodeRepo](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getreposourcecoderepo) / [CreateRepoSourceCodeRepo](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createreposourcecoderepo) / [企业版镜像构建](https://help.aliyun.com/zh/acr/user-guide/build-images-on-container-registry-enterprise-edition-instances)
- 实例前置：`acr.instance` 既有 create/delete（BSS CreateInstance/RefundInstance，bssopenapi，见 `docs/design/acr/instance.md` 与 `specs/acr/instance.yaml`）；维护者 2026-12-15「E2E 的 ACR 实例也须新建、不复用已有资源」指示（Harness 工作项评论）。
- 以上页面均于 2026-12-14 经 waza:read 本地抓取核对；参数必填性/枚举/分页另与固定元数据锁 aliyun-openapi-meta@674230d8a80b7797a10cf5cebce4a5f529796577（cr/2018-12-01 canonical JSON）逐 API 比对。trigger/实例五类实测契约来源见「实测契约」节（#243/#244 live_e2e R1）。