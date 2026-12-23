# acr sync-task

资源：容器镜像服务 ACR 企业版的镜像同步任务（单次镜像同步的执行记录）

优先级：P2（继承 acr 产品；承接 #147，关联 #241 的同步规则已由 `acr.rule --rule-type sync` 交付）

别名：`rst`（SyncTaskId 稳定前缀 `rst-`，如 `rst-zxjkiv5oil6f****`；ACR 产品内无冲突，现有 `repo`/`ns`/`creps`/`cd`；完整命令路径 `ecctl acr sync-task`，输入捷径如 `ecctl acr rst get <rst-id> --instance <cri-id>`；别名只作输入捷径，schema、自省和文档索引仍用 canonical 名）

canonical ID：`acr.sync-task`，产品级资源，**无父资源**。同步任务由「源实例 InstanceId + SyncTaskId」定位，目标实例/目标仓库是任务属性而非资源层级，故不嵌套在 `instance` 或 `repository` 下（先例：`specs/acr/rule.yaml` 亦为产品级资源，实例仅作作用域 flag）。

API 产品码：`cr`；API 版本：`2018-12-01`；风格：RPC（query 参数，HTTP|HTTPS，POST）。固定元数据锁 `aliyun/aliyun-openapi-meta@0ad5159c3f0438bd776df27582e6c70335f1cf9c`（`internal/openapimeta/manifest.json`，随 #288 基线前移）已含 `cr/2018-12-01`，本资源 5 个目标 API 全部在锁内；参数必填性、类型、响应字段已逐项与官方文档核对一致（2026-12-18 对旧锁 `aeefa2238d97` 离线核对 canonical JSON；2026-12-21 复核新旧锁中 5 个 API 的 canonical JSON 语义逐项一致，原核对结论继续有效）。

kind：`regional`；identity.field：`id`；identity.prefix：`rst-`；output_root：one=`sync_task`、many=`sync_tasks`。接入点为地域化 `cr.<region>.aliyuncs.com`，5 个 API 均无 `RegionId` 请求参数，地域由用户配置决定；`TargetRegionId` 是目标实例地域，属于任务属性，不参与本命令的端点解析。

本文件只描述 `ecctl acr sync-task` 的 interface 级命令设计：每个操作对应哪些 ACR API、参数分支与输出归一；不展开完整 flag 与输出结构。最终字段名与参数细节在资源 spec（`specs/acr/sync-task.yaml`）中定义。

## 设计目标与范围

覆盖 Issue #250 的五类能力：手动同步、按规则触发同步、任务详情、分页列表、取消，并按任务状态回读。

命令形态：

```bash
ecctl acr sync-task create --instance <cri-source-id> --repository <crr-id> --tag <tag> --target-region <region> --target-instance <cri-target-id> --target-namespace <ns> --target-repo <repo> --target-tag <tag> [--override] [--priority N]
ecctl acr sync-task create --instance <cri-source-id> --repository <crr-id> --tag <tag> --rule <crsr-id> [--priority N]
ecctl acr sync-task create --instance <cri-source-id> --repository <crr-id> --tag <tag> --rule <crsr-id> --no-wait
ecctl acr sync-task get <rst-id> --instance <cri-source-id>
ecctl acr sync-task list --instance <cri-source-id> [--filter namespace=<ns>] [--filter repo=<repo>] [--filter tag=<tag>] [--filter sync-record=<batch-id>] [--page N --limit M]
ecctl acr sync-task cancel <rst-id> --instance <cri-source-id>
```

命令面共 4 个 action：`create`、`get`、`list`、`cancel`（`cancel` 在 Action 词表内，语义为任务取消；先例 `ack task cancel`）。

`list` 的筛选组合有服务端条件依赖：`repo` 须同时给 `namespace`，`tag` 须同时给 `namespace` 与 `repo`（客户端 `require_when` 校验，详见 `list` 章节）。

不在本期范围：

- `update` / `delete`：`cr/2018-12-01` 无 `UpdateRepoSyncTask` / `DeleteRepoSyncTask`（锁内确认不存在）。同步任务是执行记录，不可修改、不可删除；记录随所属实例释放消失，清理路径是仓库/实例而非任务本身。
- 同步规则 CRUD：`CreateRepoSyncRule` / `ListRepoSyncRule` / `DeleteRepoSyncRule` 由已合入的 `acr.rule --rule-type sync` 承载，本资源只消费 `SyncRuleId`，不重复建设规则命令，也不修改 `acr.rule`。
- 自动触发（`TaskTrigger=PASSIVE`）任务的创建：只能由推送到源仓库的新镜像命中自动同步规则产生，无 OpenAPI 入口；CLI 只通过 `get`/`list` 观察这类任务。按规则触发（`CreateRepoSyncTaskByRule`）官方明确「限手动同步规则」，即规则须为 `SyncTrigger=INITIATIVE`。
- 镜像数据面（push/pull）与镜像版本管理：`GetAuthorizationToken`、`CreateRepoTag`、`DeleteRepoTag`、`ListRepoTag` 不进入本资源命令面，E2E 前置/回读经 `ecctl call` 使用。

## 资源建模与依赖

- spec：`specs/acr/sync-task.yaml`（`resource: sync-task`，无 parent，`aliases: [rst]`），并在 `specs/acr/product.yaml` 的 resources 列表追加 `sync-task`。
- 前置资源能力均已合入 main：`acr.instance`（实例 create/get/delete）、`acr.namespace`、`acr.repository`（含 `--tag-immutability`）、`acr.rule --rule-type sync`（手动同步规则）。本资源不新增对它们的改动。
- 共享文件只做增量：`pkg/spec/catalog_generated.go`（`make generate`）、`pkg/aliyun/acr_sync_task.go`（新增 per-product 业务码归一）、`docs/design/cli-design-rules.md` 第 7 节登记、`drift-baseline.json` 新增 binding/probe 条目、`e2e/coverage.yaml` 与 `e2e/cases/acr/sync-task-lifecycle.yaml`、website 中英文资源参考页（`gen:reference` 再生成）。
- 实施 base 为最新 `origin/main`：实现阶段先核对候选与 `testInputs` 并 rebase 到当时的最新 main，避免重复修改已交付的共享文件（本轮送审时 main 已含 #293 的 `pkg/schema` 探针 hook API 调用缓存修复；本资源 spec 未声明 `api_calls`，该修复不改变本资源的 schema 输出）。

## `ecctl acr sync-task create`

创建一个镜像同步任务，按 `--rule` 分流两个 API：

| 触发条件 | 调用 API | 回读 API |
| --- | --- | --- |
| 未给 `--rule`（默认，手动指定目标） | [CreateRepoSyncTask](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createreposynctask) | [GetRepoSyncTask](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getreposynctask) |
| 给定 `--rule <crsr-id>`（按同步规则触发） | [CreateRepoSyncTaskByRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createreposynctaskbyrule) | [GetRepoSyncTask](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getreposynctask) |

两个分支共用的必填参数（元数据与官方文档一致）：

| CLI flag | API 参数 | 说明 |
| --- | --- | --- |
| `--instance <cri-id>` | InstanceId | 源实例 ID，作用域 flag，所有 action 必填 |
| `--repository <crr-id>` | RepoId | 源实例镜像仓库 ID。两个 API 都只接受 RepoId，不接受 namespace+name 自然键；用户先经 `ecctl acr repository get/list` 取得 RepoId，本资源不做 name→ID 隐式解析（同 `acr.rule` build/trigger 的 `--repository` 口径） |
| `--tag <tag>` | Tag | 源实例待同步的镜像版本 |

手动分支（无 `--rule`）额外参数：

| CLI flag | API 参数 | 必填性 | 说明 |
| --- | --- | --- | --- |
| `--target-region <region>` | TargetRegionId | 必填 | 目标实例地域（公共云地域） |
| `--target-instance <cri-id>` | TargetInstanceId | 必填 | 目标实例 ID |
| `--target-namespace <ns>` | TargetNamespace | 必填 | 目标命名空间名称 |
| `--target-repo <name>` | TargetRepoName | 必填 | 目标镜像仓库名称 |
| `--target-tag <tag>` | TargetTag | 必填 | 目标镜像版本 |
| `--target-user-id <uid>` | TargetUserId | 可选 | 目标实例所属账号 UID（跨账号同步），透传不校验；不在本轮验收范围 |
| `--override` | Override | 可选 | 是否强制覆盖目标已存在镜像。仅显式给出时转发（`true`/`false` 都转发），省略则不下发该参数，保留云侧默认语义 |
| `--priority <1-5>` | Priority | 可选 | 执行优先级，云侧默认 3。spec schema 无数值区间表达，客户端不硬校验范围，越界由服务端拒绝 |

规则分支（有 `--rule`）额外参数：

| CLI flag | API 参数 | 必填性 | 说明 |
| --- | --- | --- | --- |
| `--rule <crsr-id>` | SyncRuleId | 必填 | 同步规则 ID（`crsr-`）。一等资源引用用资源名，不以 `-id` 结尾；官方限定必须是手动同步规则（`SyncTrigger=INITIATIVE`），是否合法由服务端裁定 |
| `--priority <1-5>` | Priority | 可选 | 同上 |

参数校验（客户端拒绝，exit 1，零云调用）：

- `--rule` 与 `--target-region`/`--target-instance`/`--target-namespace`/`--target-repo`/`--target-tag`/`--target-user-id`/`--override` 互斥，用 spec `conflicts` 表达（先例 `specs/acr/instance-endpoint.yaml`）。
- 手动分支缺任一 `--target-*` 必填项时拒绝。spec `require_when` 只能表达「字段存在/等于某值」的正向条件，无法表达「`--rule` 缺失」，因此该条件必填由 create 的 before hook 校验（先例 `specs/acr/rule.go` 的 `validate_rule_create`），属于 spec schema 无法表达的输入校验。

输出与回读：

- 两个 create API 的响应只有 `SyncTaskId`（`rst-` 前缀）与 `Code`/`IsSuccess`/`RequestId`，binding 以 `id_from: $.SyncTaskId` 取 ID。
- 同步默认：create 后等待任务到达终态，再经 `GetRepoSyncTask` 回读完整视图（`actions[]` 含 create 与回读调用）。终态集合为 `SUCCESS`/`ERROR`/`CANCELED`；过渡态含官方记载的 `PENDING`/`SYNCHRONIZING` 与实测补充的 `RECORDED`/`SECOND_PHASE`（见「状态机与等待语义」）。waiter 正向匹配终态：waiter 专用只读 probe `wait_status`（同一 `GetRepoSyncTask`，`response.fields` 仅 `id`/`status`）的 after hook `mark_sync_task_settled` 派生内部指示字段 `settled`，settled waiter 用既有 `match.fields: {settled: "true"}` 单值相等判定（机制决策见「状态机与等待语义」）；回读仍用干净的 `detail` probe，输出不含 `settled`。不使用 `match.excludes` 负向排除（live R1 实证官方未记载中间态会提前误判 settled），也不使用 `failure.states` 把 `ERROR` 判成命令失败。
- `ERROR` 是任务的正常终态而非 CLI 失败：命令以 exit 0 返回资源视图（`status=ERROR`、`progress=0`、`issue` 给出失败原因），由调用方按状态分支；只有云 API 拒绝或等待超时才非零退出。
- `--no-wait`：跳过终态等待与回读，直接返回任务 ID（供外部编排轮询 `get`）；`--timeout` 覆盖等待预算。create 默认等待预算 900s（镜像同步耗时随镜像体积与跨地域链路变化）。
- 无幂等 token：两个 API 均无 `ClientToken`，重复 create 会创建新任务，不做客户端去重。

## `ecctl acr sync-task get`

调用 API：

- [GetRepoSyncTask](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getreposynctask)：查询单个同步任务详情。

定位：位置参数 `<sync-task-id>`（`rst-` 前缀）+ `--instance <cri-id>` 必填。ID 前缀不符报客户端错误（exit 1，零云调用）。

输出归一（snake_case，只读详情不产生 `actions`）：

- 身份与归属：`id`（SyncTaskId）、`sync_rule_id`（SyncRuleId，手动分支为空）、`sync_batch_task_id`（SyncBatchTaskId，同一镜像命中多条规则时共用）。
- 状态：`status`（TaskStatus）、`trigger`（TaskTrigger）、`issue`（TaskIssue）、`progress`（Progress）、`priority`（Priority）、`synced_size`（SyncedSize，Byte）、`cross_user`（CrossUser）、`sync_trans_accelerate`（SyncTransAccelerate）。
- 镜像两端：`image_from` / `image_to`，各含实例、地域、命名空间、仓库名、镜像版本（ImageFrom/ImageTo 的 InstanceId/RegionId/RepoNamespaceName/RepoName/ImageTag）。
- 层任务：`layer_tasks`（LayerTasks，含层任务 ID、镜像 digest、制品 digest、状态、大小、已同步大小）。层任务与主详情同属一次 `GetRepoSyncTask` 调用，不额外发 API，故默认输出，不设 `--with-*`。

枚举原样透传，不做客户端改写：`status ∈ {PENDING, RECORDED, SYNCHRONIZING, SECOND_PHASE, SUCCESS, ERROR, CANCELED}`（`RECORDED`/`SECOND_PHASE` 为 live 实测补充，官方文档与元数据未记载；该枚举是已知集合而非穷尽约束，未知值原样透传）；`trigger ∈ {PASSIVE, INITIATIVE}`；`issue ∈ {OSS_POLICY_UNAUTHORIZED, TAG_CONFLICT, ARTIFACT_DIGEST_CHANGED_ERROR, UNSUPPORTED_FORMAT, INTERNAL_ERROR, NETWORK_ERROR, DATA_LENGTH_EXCEEDED}`（`TAG_CONFLICT` 官方语义为「目的端仓库存在相同 tag 镜像并开启了镜像版本不可变」）。`progress` 官方取值为 `0`（刚开始或失败）/`1`（成功），按整数原样输出，0 值保留。

不存在的任务如何报错见「待核实契约」：官方错误码表未列 Get 的 absence 码，候选不做推测性映射，live 实证后按 per-product 模式落地并同步第 7 节登记。

## `ecctl acr sync-task list`

调用 API：

- [ListRepoSyncTask](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listreposynctask)：按源实例分页查询同步任务列表。

`--instance <cri-id>` 必填（作用域 flag）。所有筛选条件走 `--filter key=value`，不为筛选条件设独立 flag：

| filter key | API 参数 | 说明 |
| --- | --- | --- |
| `namespace` | RepoNamespaceName | 源仓库所在命名空间名称 |
| `repo` | RepoName | 源仓库名称 |
| `tag` | Tag | 源镜像版本 |
| `sync-record` | SyncRecordId | 同步任务记录 ID，即输出中的 `sync_batch_task_id`（SyncBatchTaskId） |

**筛选条件依赖（R5 修订 2026-12-21，live R3 实测）**：官方文档与锁内元数据把四个筛选参数都标为可选，但服务端有条件必填——`repo` 过滤必须同时给 `namespace`（否则 400 `MissingRepoNamespaceName`），`tag` 过滤必须同时给 `namespace` 与 `repo`（缺 namespace → `MissingRepoNamespaceName`，缺 repo → `MissingRepoName`）；`namespace` 单独、`sync-record` 单独均被服务端接受。CLI 在客户端提前拒绝缺依赖的组合，避免必然失败的服务端调用：用 spec 原生 `require_when` 在 list 上声明三条规则（`when_any: [repo]` ⇒ `require_any: [namespace]`；`when_any: [tag]` ⇒ `require_any: [namespace]`；`when_any: [tag]` ⇒ `require_any: [repo]`；`require_any` 是「至少其一」语义，故 tag 的两个依赖拆成两条）。`require_when` 可引用 filter target（loader `operationInputNames` 在存在 `filter` 控件时展开 filters；运行时 `applyFilterInput` 先于 `validateResourceActionInput`），已合入先例 `specs/tag/resource.yaml` list（`require_any: [tag]`）与 `specs/ack/operation-plan.yaml` list（`state` ⇒ `by_region`）。缺依赖 → 客户端 `MissingParameter`（exit 1，零云调用），错误信息按引擎既有显示规则指向 `--filter`（不细化到具体 key，属共享 CLI 行为，本次不改）。不选资源级 before hook（spec 已能表达；Go hook 只用于 schema 无法表达的场景，`acr.rule` 的 `reject_invalid_list_filter` 是按 `rule_type` 取值禁用字段、schema 无法表达）；也不选「仅文档化依赖」（会让文档化的 flag 组合必然 400）。`require_when` 属 spec 原生声明，不登记 cli-design-rules 转译。

分页跟随底层 API：`ListRepoSyncTask` 只有 `PageNo`/`PageSize`，锁内确认无 token 分页，故暴露 `--page`/`--limit`（默认 `page=1`、`limit=100`），输出 `pagination.page/next_page/has_more/returned` 与顶层 `total`，不混用 `next_token`（同 `acr.repository`、`acr.rule`）。`TotalCount` 元数据类型为 string，R3 实测原始响应为 JSON 数值（`3`），解析兼容两种形态后按数值输出；无有效总数时省略顶层 `total`，不用当前页条数代替。

列表项输出：`id`、`sync_batch_task_id`、`sync_rule_id`、`status`、`trigger`、`issue`、`priority`、`cross_user`、`custom_link`（CustomLink）、`link_id`（LinkId）、`sync_trans_accelerate`、`image_from`/`image_to`、`create_time`、`modified_time`。时间字段为 UNIX 毫秒，原样透传整数不改写；API 同时声明 `ModifiedTime` 与拼写变体 `ModifedTime`，读取以 `ModifiedTime` 为主、缺失时回退 `ModifedTime`（R3 实测原始响应只出现 `ModifedTime`，回退映射生效，见「已实证契约」）。

列表不含层任务与进度（API 未返回），需要详情时用 `get`，不为列表伪造字段。只读 list 成功输出不含 `actions`（与 `get` 一致）；PageNo/PageSize 与筛选参数映射用原始 `ecctl call cr ListRepoSyncTask` 核对。

## `ecctl acr sync-task cancel`

调用 API：

- [CancelRepoSyncTask](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-cancelreposynctask)：取消单个同步任务。
- [GetRepoSyncTask](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getreposynctask)：回读确认进入已取消终态。

定位同 `get`：位置参数 `<sync-task-id>` + `--instance <cri-id>` 必填。

- 取消异步且不可恢复，默认等待 `status=CANCELED` 后回读返回；`--no-wait` 只返回请求受理（`actions[]` 保留原始调用），`--timeout` 覆盖等待预算，默认 300s。
- 已进入 `SUCCESS`/`ERROR` 终态的任务能否取消由服务端裁定，CLI 不做客户端拦截、不预检状态（先例 `ack task cancel`）。若取消请求受理后任务仍先到达其它终态，等待以 `WaitFailed` 结束并保留 `current_state`，不静默报成功。R3 实测：对已 `SUCCESS` 的任务，`CancelRepoSyncTask` 被服务端受理（响应无业务错误码，`actions[]` 仅保留 request_id），任务保持 `SUCCESS`，canceled waiter 以 `WaitFailed` 结束（exit 2，`error.kind=service`、`error.code=WaitFailed`、`current_state=SUCCESS`、`expected_states=["CANCELED"]`），事后只读 `get` 复核仍为 `SUCCESS`。
- `CancelRepoSyncTask` 响应只有 `Code`/`IsSuccess`/`RequestId`，无资源视图；`actions[]` 保留原始 code/message/request_id。

## 状态机与等待语义

| 状态 | 含义 | CLI 行为 |
| --- | --- | --- |
| `PENDING` | 同步等待中 | create 默认等待中的过渡态 |
| `RECORDED` | 任务已记录（实测初始/早期态，官方文档与元数据未记载） | create 默认等待中的过渡态 |
| `SYNCHRONIZING` | 同步进行中 | create 默认等待中的过渡态 |
| `SECOND_PHASE` | 第二阶段同步中（实测位于 `SYNCHRONIZING` 之后、`SUCCESS` 之前，官方未记载） | create 默认等待中的过渡态 |
| `SUCCESS` | 同步成功 | 终态；create 返回视图（`progress=1`） |
| `ERROR` | 同步失败 | 终态；create 仍 exit 0 返回视图（`progress=0` + `issue`），不判为命令失败 |
| `CANCELED` | 任务已取消 | 终态；cancel 的等待目标 |

状态比较大小写不敏感（引擎既有语义），输出保留服务端原值。`get`/`list` 为纯读，不内置 watch/follow，也不隐式等待；持续观察由调用方轮询。

**等待机制决策（R3 修订 2026-12-18；R4 修订 2026-12-21）**：live R1 实证 settled waiter 的 `match.excludes` 负向排除在官方未记载中间态 `RECORDED`/`SECOND_PHASE` 处提前停止（约 6s 误判终态，create 返回非终态视图）；D1 实证小镜像约 18s 可达 `SUCCESS`，同步链路本身正常（证据：Harness Memory `72275b60`、执行端本地证据目录 `ecctl-250-live-r1/`）。现有 waiter schema 仅支持单值相等（`fields`）、全包含（`contains`）、排除（`excludes`）与单目标 `state_only`，match 表达式只从执行上下文解析，无法直接表达「status ∈ 终态集合」的正向 any-of。候选机制取舍：① 为共享引擎新增通用 any-of 匹配器——跨资源 schema/引擎变更，扩大审查与覆盖面，超出本次单资源修复边界；③ 扩充 `excludes` 列表——仍为负向匹配，对未记载中间态脆弱，已被 R1 证伪。选定 ②（R4 修订挂载点）：新增 waiter 专用只读 probe `wait_status`（同一 `GetRepoSyncTask`，请求定位参数与 `detail` 一致：`InstanceId`/`SyncTaskId`；`response.fields` 仅 `id`/`status`），在其上注册资源级 after hook `mark_sync_task_settled`，按 `status ∈ {SUCCESS, ERROR, CANCELED}`（大小写不敏感）派生内部指示字段 `settled`（`"true"`/`"false"`）；settled waiter 改为 `probe: wait_status` + 既有 `match.fields: {settled: "true"}` 正向单值匹配，interval/timeout 不变。`detail` probe 不挂 hook，get/list/create/cancel 回读继续走 `detail`。该 hook 属 spec schema 无法表达的规范化（仓库规则允许 Go hook 承担），先例为已合入的 `specs/acr/repository-build-record.yaml`（#289）：waiter 专用 probe `wait_status` + after hook `normalize_build_record_wait_status` 派生指示值、回读用干净 `detail`，同一模式；零引擎/schema 变更，纯派生零额外云调用（waiter 轮询与回读各一次 API，与原设计一致）。未知状态一律视为非终态继续等待：即使服务未来新增终态，最坏结果是等待超时退出（fail-closed），不会误报成功。

**R4 前提修正（2026-12-21）**：R3 设计「派生字段不声明进 probe `response.fields`，CLI 输出按声明字段裁剪，回读视图不变」的前提被 scratch 实证否证——引擎 `mapProbeItem` 先按声明字段构造 item，随后 `applyAfterProbeHooks` 直接改写 items；CLI `resourceActionPayload` 原样输出 `result.Item`，无 schema 裁剪。hook 挂 `detail` 时实测 create 回读视图泄漏未声明字段 `settled`。waiter 专用 probe 的结果不进入命令输出，故 hook 挂 `wait_status` 时回读视图天然不变；同一 scratch 用例实测 create 全程等待 `RECORDED→SYNCHRONIZING→SECOND_PHASE→SUCCESS`（4 轮轮询 + 1 次回读），回读视图仅含声明字段（证据：执行端本地证据目录 `ecctl-250-impl-r4/`、Harness Memory `c57a4263`）。

## 错误归一（cr HTTP200 业务码）

cr/2018-12-01 部分接口以 HTTP 200 + 业务码表达失败，通用 caller 会归一为 `CloudAPIError`（exit 2）。沿用既有 per-product 映射模式（`pkg/aliyun/acr_repository.go`、`acr_chart.go`、`acr_custom_domain.go`、`acr_rule.go`），本资源新增 `pkg/aliyun/acr_sync_task.go`，原始 code/message/request_id 保留在 `actions[]`：

- `cancel`：官方已文档化 `400 SYNC_TASK_NOT_EXIST`（Sync task is not exist.）→ 顶层 `NotFound`（exit 4）。该映射写入 `docs/design/cli-design-rules.md` 第 7 节并经本次设计人工 review。
- `get`：官方未文档化 absence 码，候选先只映射已实证/已文档化的码；live 首轮实测后按 API 族落地，未观察到的业务码不做推测性映射，按 `CloudAPIError` 透传（exit 2）。
- 前置与能力问题不归一 `NotFound`，原样透传（exit 2）：`INSATNCE_UNSUPPORT_CAPABILITY`（源实例规格不支持同步，服务端拼写如此，Enterprise_Basic 实测命中）、`NoPrivilege`、`AUTHENTICATION_FAILED`、`SystemError`。
- 客户端校验错误（分支互斥、手动分支条件必填缺失、list 筛选条件依赖缺失、ID 前缀不符）exit 1，且不产生任何云调用。

## 权限与计费前提

RAM 授权项逐 API 对照官方「授权信息」表核实（**OpenAPI 操作名 ≠ RAM 授权项**）：

| action | API | RAM 授权项 | 访问级别 | 资源类型 |
| --- | --- | --- | --- | --- |
| create（手动） | CreateRepoSyncTask | `cr:CreateRepositorySync` | create | 必选 Repository：`acs:cr:{#regionId}:{#accountId}:repository/{#InstanceId}` |
| create（按规则） | CreateRepoSyncTaskByRule | `cr:CreateRepositorySync` | create | 全部资源 `*` |
| get | GetRepoSyncTask | `cr:GetRepositorySync` | get | 必选 Repository：`acs:cr:{#regionId}:{#accountId}:repository/{#instanceid}` |
| list | ListRepoSyncTask | `cr:GetRepositorySync` | get | 必选 Repository：同上 |
| cancel | CancelRepoSyncTask | `cr:CancelRepoSyncTask` | update | 必选 Repository：同上 |

E2E 前置另需（均已由既有资源覆盖）：`cr:CreateSyncRule`/`cr:ListSyncRule`/`cr:DeleteSyncRule`（手动同步规则）、实例/命名空间/仓库 CRUD、`cr:GetAuthorizationToken`（数据面临时凭证）、`cr:CreateRepoTag`（由既有 tag 派生运行专属 tag）、`cr:ListRepositoryTag`（`ListRepoTag` 回读目标镜像可见）、`bss:CreateInstance`/`bss:RefundBatchRemainRefund`（实例购买与退订）。测试身份已实证持有 AdministratorAccess，覆盖上述权限。

计费与能力前提（官方「同账号同步实例」指南 + 既有实测）：

- 源实例必须是标准版或高级版；Enterprise_Basic 不支持同步（实测 `INSATNCE_UNSUPPORT_CAPABILITY`）。目标实例可为经济版/基础版/标准版/高级版。
- 同步任务记录本身免费；同步后的镜像托管在目标实例的 OSS Bucket，可能产生 OSS 存储费用，实例同步本身不额外收取 OSS 流量费用。
- 仅支持公共云地域之间同步，不支持同步至金融云/政务云等非公共云地域；部分地域因 OSS 限制只支持自定义同步链路（本资源不新增链路命令，`link_id` 仅作列表只读字段）。
- 目标侧要求（官方指南）：按仓库同步时目标实例须已存在同名命名空间与镜像仓库；按命名空间/实例同步时目标命名空间须存在并开启自动创建仓库。E2E 显式预建目标命名空间与仓库，不依赖自动创建；`CreateRepoSyncTask` 是否自动创建目标仓库列入待核实契约。
- 跨账号同步需 `TargetUserId`，本轮验收只做同账号。

## 兼容性

纯新增资源（resource_new），无公开兼容性破坏：

- 新增 `specs/acr/sync-task.yaml` 与 `specs/acr/product.yaml` 一行注册；不改任何既有 spec 的 flag、默认值、分页或输出结构。
- `acr.rule --rule-type sync` 的输入输出逐字节不变，本资源只读用 `SyncRuleId`。
- 新增 `pkg/aliyun/acr_sync_task.go` 的业务码映射只作用于本资源的 5 个 API，不影响其它 cr 资源的归一结果。
- 共享文件（catalog 生成物、drift-baseline、e2e coverage、website 参考页、cli-design-rules 第 7 节）均为追加式增量。
- 等待修复（R3/R4）不改共享引擎与 waiter schema：仅在本资源内新增 waiter 专用只读 probe `wait_status`（同一 `GetRepoSyncTask`，仅 `id`/`status`）及其 after hook，并调整本资源 spec 的 settled waiter（probe 改 `wait_status`、`match.fields` 正向匹配 `settled`）、status 枚举与 create 帮助文案（「等待任务离开 PENDING/SYNCHRONIZING」改为「等待任务到达终态 SUCCESS/ERROR/CANCELED」）；`detail` probe 与 get/list/create/cancel 回读视图不变，`settled` 仅存在于 waiter 轮询结果、不进入任何命令输出；`canceled` waiter（`state_only` + `failure.states`，probe `detail`）不变。
- list 筛选条件依赖（R5）用 spec 原生 `require_when` 声明（`repo`⇒`namespace`；`tag`⇒`namespace`、`tag`⇒`repo`），不新增 Go hook、不改共享引擎与 CLI 校验逻辑；只改变本资源 list 的客户端缺参判定，其它资源的输入输出与 schema 文案不受影响（`require_when` 不进入 `pkg/schema` 的 API 调用/条件文案）。

## 验证与清理（E2E）

授权执行端与身份：本机 ARUN（live_e2e 阶段执行 Agent），使用 `e2e.local.yaml` region profile 中的既有测试身份（可信 STS pin、私有配置中的明确地域，AdministratorAccess）。真实账号、实例 ID、凭证与配置路径只存在于执行端私有配置与本地证据目录，不进入仓库与公开材料。

地域与预算：主地域为 region profile 的主地域（`cn-beijing`），目标地域取 `distinct_from: primary` 的另一公共云地域（跨地域同步）。预算上限＝2 个 run-scoped 企业版实例 × 1 个月订阅（源 `--spec advanced`、目标 `--spec basic`），测完经 `ecctl acr instance delete`（BSS RefundInstance，ImmediatelyRelease=1）退订释放并回读；命名空间、仓库、同步规则、同步任务记录均免费。同步镜像托管在实例的默认 OSS Bucket，可能产生少量存储费用；**实例退订不自动删除该 Bucket**（R3 实测：两个 run-scoped 实例退订后默认桶 `<instance>-registry` 仍保留），桶的存储费用与清理按「清理顺序」的授权与证据要求单独处理，不假定随退订消失。退订仅退还实付金额、不可恢复；下单/自动支付与退订可用性为 live 预检项，不可用时按 RequestId 交维护者，不静默跳过。

最小依赖（全部 run 自建自清，名称带 run 前缀，不复用任何既有实例——维护者 2026-12-15「E2E 的 ACR 实例也须新建」指示）：

1. 源实例（advanced，主地域）与目标实例（basic，目标地域），等待 RUNNING 后使用。
2. 源、目标各 1 个命名空间；源侧 2 个私有仓库（一个承载手动/规则同步的源镜像，一个用于构造冲突的对照），目标侧 1 个私有仓库。目标冲突仓库以 `--tag-immutability=true` 创建，用于确定性构造失败终态。
3. 源仓库需要真实镜像版本（数据面）：经 `GetAuthorizationToken` 取临时凭证，向 `<实例>-registry.<region>.cr.aliyuncs.com` 推送最小 scratch 镜像 `tag-a`、`tag-b`（两者层内容不同、digest 不同）。执行端无 docker 时按 OCI Distribution v2 标准库 HTTP 推送（`repository_image` fixture 同模式）。若新建实例的托管存储不可用（`500 oss NoSuchBucket` 类），以 RequestId 交维护者初始化，不改用共享实例、不伪造断言。`CreateRepoTag` 可由已推送 tag 派生更多运行专属 tag，仅经 `ecctl call` 用于前置，不新增主命令。
4. 1 条手动同步规则：`ecctl acr rule create --rule-type sync --sync-scope REPO --sync-trigger INITIATIVE ...`（复用既有 `acr.rule` 能力），供 `--rule` 分支使用；目标命名空间/仓库与规则目标一致。
5. 运行专属 Tag 以 `{{.run_id}}` 命名，证据与清理只针对本轮资源。

canonical 用例 `e2e/cases/acr/sync-task-lifecycle.yaml`（coverage 资源键 `acr/sync-task`，`execution: dag`，`serial: true`，`timeout: 60m`，`region_requirements.target.distinct_from: primary`），断言逐项对应 Issue 验收：

1. 手动同步成功：`create --instance --repository --tag --target-region --target-instance --target-namespace --target-repo --target-tag` → exit 0，`id` 前缀 `rst-`；回读 `status=SUCCESS`、`progress=1`、`image_from`/`image_to` 与请求一致、`sync_rule_id` 为空；目标仓库经 `ecctl call cr ListRepoTag` 回读目标 tag 可见。
2. 按规则触发：`create ... --rule <crsr-id>` → exit 0，`id` 前缀 `rst-`，回读 `sync_rule_id` 等于该规则 ID、到达终态；`--priority` 显式给定时回读一致。
3. 详情：`get <rst-id>` 回读字段与创建一致（`SUCCESS` 含 `layer_tasks` 形状；`ERROR`/`CANCELED` 实测不返回 `LayerTasks`/`SyncedSize`，输出省略对应键，`progress=0`）；缺 `--instance` 或 ID 前缀不符 → exit 1 且零云调用；不存在 ID 按 live 实测的 absence 行为断言（未实证前不假定 NotFound）。
4. 分页与筛选：`list --limit 1 --page 1` 断言 `pagination` 与 `total`（只读成功输出不含 `actions`）；`--page 2` 取下一页且 ID 与第一页不同；`--filter sync-record=<batch-id>` 命中同批任务。筛选按实测条件依赖传完整组合：`--filter namespace=<ns>`、`--filter namespace=<ns> --filter repo=<repo>`、三参数全给各命中一次，三参数全给 + 不存在 tag 不命中（0 条）一次。客户端负例：只给 `--filter repo`（缺 namespace）、只给 `--filter tag`（缺 namespace 或 repo）→ exit 1 `MissingParameter` 且零云调用。PageNo/PageSize 与筛选参数映射用原始 `ecctl call cr ListRepoSyncTask` 核对。
5. 失败回读：先向开启版本不可变的目标仓库同步 `tag-a` 到目标 tag `<run-tag>-conflict` 成功；再以 `tag-b` 同步到同一目标 tag（内容不同）→ 终态 `status=ERROR`、`progress=0`、`issue` 非空（预期 `TAG_CONFLICT`，以实测为准），`get` 回读同状态；命令对 `ERROR` 仍 exit 0。
6. 可取消状态：用体积/层数更大的运行专属镜像 `create --no-wait` 拉开 `PENDING`/`SYNCHRONIZING` 窗口，随后立即 `cancel <rst-id>` → 等待并回读 `status=CANCELED`。该路径已在 R3 live-pass（更大镜像稳定命中运行态并到达 `CANCELED`）；create 的三个 live 轮次已用尽，本设计不再安排新的 create 复跑。若后续实测出现取消前已到终态的竞态，记录 RequestId 交维护者决定是否授权新轮次，不自行复跑、不弱化断言。
7. 终态任务取消：对已 `SUCCESS` 的任务调用 `cancel` → 服务端受理（`CancelRepoSyncTask` action 仅 request_id，无业务 code/message），任务保持 `SUCCESS`；命令以 exit 2 `WaitFailed` 结束（`error.kind=service`、`current_state=SUCCESS`、`expected_states=["CANCELED"]`），`actions[]` 保留 Cancel 与 Get 的 request_id，事后 `get` 复核仍为 `SUCCESS`。
8. 客户端负例：`--rule` 与 `--target-*` 同传 → exit 1（ConflictingParameters）；手动分支缺 `--target-tag` → exit 1 且零云调用；`cancel` 不存在 ID → exit 4 `NotFound`（`SYNC_TASK_NOT_EXIST` 归一）。

清理顺序（同步任务记录无 delete API，随仓库/实例释放消失）：同步规则 delete → 目标/源仓库 delete（`--force`）→ 目标/源命名空间 delete → 目标实例退订、源实例退订，逐级回读确认无残留。每个 create 步骤注册 teardown，失败路径同样清理；清理 journal 只回放本轮尚未完成且已校验的 `ecctl` delete 命令，exit 4 视为已清理；已清理完成的操作不重放。

默认 OSS Bucket 不随实例退订消失（R3 实测保留两个 `<instance>-registry` 桶）。桶清理只在「本轮明确授权 + 归属证据完整」时执行，并逐项留证：① 归属证据链——桶名＝本轮实例 ID + `-registry`、`GetBucketInfo` 的 Owner.ID 等于本轮可信 STS 身份、CreationDate 落在本轮窗口、且不在 run 前桶清单；② 全量对象与版本枚举（含 delete marker），逐键校验均属本轮 fixture 路径；③ 逐版本删除后做空桶探测；④ `DeleteBucket` 后 `GetBucketInfo` 回读 NotFound。缺授权、归属存疑或键校验不通过 → 停下上报维护者，不删桶、不猜测归属、不以「退订已清理」代替回读。

离线门禁：先 `make -C e2e lint`；离线检查整个匹配能力面并拒绝无效条目；`make generate` 核对 catalog、`make build`、相关单测与 coverage registry 核对。public 用例 runner 参数为 `--ecctl-bin e2e/bin/ecctl-public --surface public`（隐藏面用 `ecctl-full`/`--surface full`）。

### 设计/开发批准与执行授权分离（R6 修订 2026-12-21）

本设计评审只批准**设计与离线开发**（spec、测试、文档、生成物与离线门禁），不授予任何新的 live 执行授权；live 执行授权须由维护者单独确认。

逐操作 live 轮次（上限 3：复现、一次诊断重跑、最终公开验证）：

- `create`（手动/规则/冲突/`--no-wait`）：R1 复现、D1 诊断、R3 最终公开验证，**三轮已用尽**，R3 全部 live-pass。原用例会重新下单并实际触发多次 create，把 create/get 步骤改称「数据来源/必要依赖」或「不新增断言」都不能豁免轮次上限，因此不再安排复跑同一公开用例来间接执行 create。
- `get`：R3 live-pass。`cancel`（运行态取消）：R3 live-pass。`list`：R3 部分通过——namespace/sync-record 过滤与原始参数映射通过，repo/tag 过滤因服务端条件必填失败，第一页成功但用例断言错误，**第二页当时 skipped，不得记为 live-pass**。`cancel`（终态任务）：R3 实测为受理 + `WaitFailed`，用例断言待修。
- coverage 中 `acr.sync-task` 四条操作在真实 live 通过前保持 `offline`/`not-run`，不提前写回 `live-pass`。

离线修复顺序（本设计批准后可执行，无需 live 授权）：

1. 先基于最新 `origin/main` 核对候选 base/head/tree 与 `testInputs`（含 `designSha256`），必要时 rebase 并重跑生成物核对。
2. 落地 list 的 `require_when` 条件依赖与 list/终态取消用例断言修复（保留 R5 的三处修正：list 条件必填、只读成功列表无 `actions`、终态取消 `WaitFailed`）。
3. 用 R3 脱敏响应作为离线 fixture，配合离线单测覆盖：`namespace`+`tag` 缺 `repo`、`repo` 缺 `namespace`、`tag` 缺 `namespace` 的客户端缺参分支（exit 1、零云调用）；分页（page 1/page 2、`has_more`/`total`、第二页 ID 不同于第一页）；取消分支（运行态 → `CANCELED`；终态受理 → `WaitFailed`、`current_state=SUCCESS`）。
4. 重跑 `make -C e2e lint`、e2e 单测、coverage registry 核对与相关 Go 单测；`skipped` 的第二页在离线只验证断言与 DAG 依赖，不声称 live 通过。

若补齐门禁仍需新增 live 轮次、购买实例或跨候选沿用证据：执行前集中列明**最终候选**（base/head/tree 与 binary sha256）、**逐操作已用轮次**、**最小执行范围**、**成本**（实例订阅/退订与 OSS 存储）与**清理条件**，向维护者单独申请授权；未获授权前不执行任何新的 live 调用或资源购买。

## 已实证契约（live R1/D1/R3 实测记录）

以下为执行端实测事实，官方文档与锁内元数据未记载或口径不同；证据留在执行端本地证据目录，不进入仓库。

- 状态机：`RECORDED`/`SECOND_PHASE` 是真实中间态（官方未记载）；小镜像（144B 层）跨地域同步约 18s 达 `SUCCESS`。settled waiter 必须正向匹配终态，负向排除会在未记载中间态提前误判（R1 缺陷、R4 修复、R3 回归通过）。
- `ListRepoSyncTask` 筛选条件依赖：`repo` 须带 `namespace`，`tag` 须带 `namespace`+`repo`；`namespace` 单独、`sync-record` 单独可用；三参数全给 + 不存在 tag 返回 0 条（详见 `list` 节）。
- `ListRepoSyncTask` 响应形态：原始 `TotalCount` 为 JSON 数值（实测 `3`），列表项时间键只出现拼写变体 `ModifedTime`（无 `ModifiedTime`），CLI `first` 回退映射到 `modified_time` 正常。
- `TaskTrigger`：手动与按规则创建的任务均为 `INITIATIVE`（list 项与原始响应一致）；`get` 详情实测不返回 `trigger`/`cross_user`/`sync_trans_accelerate`，CLI 输出省略对应键。
- `TaskIssue`：目标仓库开启版本不可变且目标 tag 已存在不同内容镜像时为 `TAG_CONFLICT`（`status=ERROR`、`progress=0`，`get` 回读一致）；`CANCELED` 任务实测为 `UNKNOWN_ERROR`（不在已知枚举，按未知值原样透传，不判命令失败）。
- 终态字段形态：`SUCCESS` 详情含 `layer_tasks`（每层 `id`/`digest`/`artifact_digest`/`status`/`size`/`synced_size`）与 `progress=1`；`ERROR`/`CANCELED` 详情 `progress=0` 且不返回 `LayerTasks`/`SyncedSize`，CLI 省略对应键，不伪造空数组或 0 值；任务级 `synced_size` 在实测响应中未出现（层任务内有）。
- `CancelRepoSyncTask` 对已 `SUCCESS` 任务：服务端受理（无业务错误码），任务保持 `SUCCESS`，canceled waiter 以 `WaitFailed`（exit 2，`current_state=SUCCESS`）结束（详见 `cancel` 节）。
- 可取消窗口：更大体积的运行专属镜像 `create --no-wait` 后立即 `cancel` 可稳定命中运行态并到达 `CANCELED`（R3 通过）；小镜像窗口过窄。
- run-scoped 新建实例的 Registry 数据面可用（托管 OSS Bucket 就绪，镜像推送与目标回读成功）。
- 实例退订不删除默认 OSS Bucket：R3 两个 run-scoped 实例退订后默认桶 `<instance>-registry` 仍保留，经归属证据链 + 全量对象版本校验 + 逐版本删除 + 空桶探测 + `DeleteBucket` 后 `GetBucketInfo` 回读 NotFound 才完成清理（详见「清理顺序」）。
- `list` 第二页在 R3 为 `skipped`（被第一页断言失败的 DAG 阻塞），未 live 验证；第一页成功输出不含 `actions`，`pagination`/`total` 正确。

## 待核实契约（live 观察项，不阻塞设计）

1. `GetRepoSyncTask` 对不存在 `SyncTaskId` 的失败形态（HTTP 状态码还是 200 + 业务码）与具体码；候选不做推测性映射，实证后按 per-product 模式登记第 7 节。
2. `CreateRepoSyncTask` 是否要求目标仓库预先存在、是否自动创建目标仓库（官方指南对按仓库同步要求目标同名仓库存在）。用例始终显式预建目标命名空间与仓库，不依赖自动创建。
3. `--override=true` 对已存在目标 tag（含开启版本不可变）的实际行为与相应 `TaskIssue` 取值；本轮验收不覆盖该分支与跨账号同步。

## 暂不进入主命令面的 API

- `CreateRepoSyncRule` / `ListRepoSyncRule` / `DeleteRepoSyncRule`：同步规则由 `acr.rule --rule-type sync` 承载。
- `UpdateRepoSyncTask` / `DeleteRepoSyncTask`：锁内不存在，不提供 update/delete。
- 镜像与版本数据面：`GetAuthorizationToken`、`CreateRepoTag`、`DeleteRepoTag`、`ListRepoTag`（`ListRepoTag` 仅 E2E 回读经 `ecctl call` 使用）。
- `CreateArtifactSubscriptionTask` / `GetArtifactSubscriptionTask*`：制品订阅规则的执行与结果，属 `acr.rule` subscription 域，不在本资源。

## 来源

- [CreateRepoSyncTask - 手动创建同步任务](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createreposynctask)
- [CreateRepoSyncTaskByRule - 创建镜像仓库同步任务（限手动同步规则）](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createreposynctaskbyrule)
- [GetRepoSyncTask - 查询仓库同步任务](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getreposynctask)
- [ListRepoSyncTask - 查询仓库同步任务列表](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listreposynctask)
- [CancelRepoSyncTask - 取消同步任务](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-cancelreposynctask)
- [ACR OpenAPI cr/2018-12-01 概览](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-overview)
- [同账号同步实例（源标准版/高级版、目标经济版起、目标命名空间/仓库要求、OSS 存储计费、公共云地域限制）](https://help.aliyun.com/zh/acr/user-guide/replicate-images-between-instances-in-the-same-account)
- [CreateRepoSyncRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createreposyncrule) / [ListRepoSyncRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listreposyncrule) / [DeleteRepoSyncRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deletereposyncrule)（同步规则前置的 RAM 授权项）
- [GetAuthorizationToken](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getauthorizationtoken) / [CreateRepoTag](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createrepotag) / [ListRepoTag](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listrepotag)（E2E 前置与回读）
- 固定元数据锁 `aliyun/aliyun-openapi-meta@0ad5159c3f0438bd776df27582e6c70335f1cf9c`（`cr/2018-12-01`；2026-12-18 对旧锁 `aeefa2238d97` 逐项离线核对 5 个 API 的参数必填性/类型/响应字段，与上述官方页面一致；2026-12-21 复核新旧锁 canonical JSON 语义逐项一致）
- [Issue #250](https://github.com/aliyun/elastic-compute-control-cli/issues/250)（范围与验收）；承接 [#147](https://github.com/aliyun/elastic-compute-control-cli/issues/147)，关联 [#241](https://github.com/aliyun/elastic-compute-control-cli/issues/241)（已并入 `acr.rule`）
- 既有实测与设计先例：`docs/design/acr/rule.md`（sync 规则、run-scoped 实例与清理）、`docs/design/acr/instance-endpoint.md`（稳态 waiter 的 match 表达先例）、`docs/design/ack/task.md`（任务取消语义）、`docs/design/acr/repository-release.md`（per-product 业务码归一与 E2E 前置写法）、`specs/acr/repository.yaml`（probe after hook 规范化先例 `normalize_repository_tags_page`）、`specs/acr/repository-build-record.yaml`（waiter 专用 probe `wait_status` + after hook 派生指示值、回读用干净 `detail` 的已合入先例，#289）、`specs/tag/resource.yaml` 与 `specs/ack/operation-plan.yaml`（list `require_when` 引用 filter target 的已合入先例）、`pkg/spec/loader.go` `operationInputNames` 与 `pkg/cli/resource.go` `applyFilterInput`/`validateOperationRequireWhen`（filter target 条件必填的声明与运行时校验路径）
- Harness Memory：`eb5258f1`（Enterprise_Basic 不支持 sync，`INSATNCE_UNSUPPORT_CAPABILITY`）、`b732b220`（cr HTTP200 业务码需显式 NotFound 归一）、`80f867aa`（RAM 授权项以官方授权表为准）、`552b0624`（ListRepoTag TotalCount 实测类型、托管 Bucket 重建后镜像推送恢复）、`72275b60`（sync-task 实测状态机 RECORDED/SECOND_PHASE 与正向终态等待，#250 live R1+D1；R3 补充 list 条件依赖、只读 list 无 actions、终态取消受理与 WaitFailed）、`c57a4263`（输出不按声明字段裁剪，waiter 派生指示字段须挂 waiter 专用 probe，#250 implement R4）