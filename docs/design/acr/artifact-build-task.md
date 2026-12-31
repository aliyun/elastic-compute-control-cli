# acr artifact-build-task

资源：加速镜像构建任务（容器镜像服务 ACR 企业版实例内的加速制品构建任务 ArtifactBuildTask；区别于加速镜像构建规则 ArtifactBuildRule 与镜像仓库源码构建记录 RepoBuildRecord）

优先级：P2

别名：`abt`（`BuildTaskId` 无稳定 ID 前缀，官方示例为 `i2a-1yu****` / `i2ei-12****`，按资源名首字母缩写设产品内别名；schema、自省与文档索引仍用 canonical `artifact-build-task`）

规范资源 ID：`acr.artifact-build-task`（acr 产品下的顶层资源，非嵌套资源；spec 文件 `specs/acr/artifact-build-task.yaml`，无 `parent`，实例以 `--instance` 引用）

修订记录：
- R1（2026-12-18）：首版设计。按 Issue #253 覆盖任务详情查询、日志分页查询与有条件取消；明确 `BuildTaskId` 来源限制、取消适用状态、回读与错误语义、E2E 前置与清理边界。
- R2（2026-12-22）：续办修订，命令契约、spec 字段与实现语义不变；按评审修正元数据计数（127 操作/3 个含 `BuildTaskId`）、waiter `target: terminal`、日志两页 `--limit 2`、cancel 写操作授权、自建前置与预算/清理边界。
- R3（2026-12-28）：按评审打回修订：区分加速制品构建任务/加速镜像构建规则/源码构建记录与 `BuildTaskId` 来源；等待归一收紧（仅契约终态结束等待、`observed:` 诊断令牌、先补真实 waiter 反例）；补充购买前检查；保留五项原验收。
- R4（2026-12-31）：按 R6 单轮实测与同日恢复决定修订：`CANCELED` 纳入等待终态、毫秒时间戳、`logs` 实际分页行为、终态 cancel no-op 观察、`InternalError` 不作 `NotFound`、ACL 窗口/轮次更新（详见各节与「兼容性」）。
- R5（2026-12-31）：按第四稿 `1069df438742` 评审打回修订，仅修订设计后重新送审，未授权开发/实测/付费/开网/变更验收：① 分页语义按操作显式声明（`logs` 声明 `remaining`，缺省 `global`），撤销 R4 全局 `returned < total` 收紧，修复漏行反例（5 行/`page=2`/`limit=2`/`TotalCount=3` 截断返回 2 行 → `next_page=3`）；② 原验收与拟议新断言分列（原第 2、4 项 R6 未通过，第 4 项「真实观察已取得，原拒绝断言未通过」；新断言把「受理但状态未变」与「真实拒绝」分别验证，待维护者审定）；③ 区分已证实撤销结果与待验证自动触发（R6 暂停到人工发信约 20 秒；自动触发改离线验证暂停/成功/失败/中断 + 守护兜底 + 回读）。
- R6（第六稿，2026-12-31）：统一最终输出逐字保留原值（四变体同夹具），删冲突旧预期。未授权开发/实测/付费/开网/变更验收。

API 产品码：`cr`；API 版本：`2018-12-01`；风格：RPC（query 参数，HTTP|HTTPS）。R1 设计基于固定元数据批次 `aeefa2238d97887bc998f6f446633e61ac87eeef`；R2 复核时（2026-12-22）主干提交为 `91f307b6e1cd5cb62dd65807cfa4189ac1935ec8`，元数据批次为 `0ad5159c3f0438bd776df27582e6c70335f1cf9c`（364 产品 / 28078 操作；`cr/2018-12-01` 下 128 个文件含 `version.json.gz`，实际 127 个操作，仅 3 个携带 `BuildTaskId`），其中三个目标 API 的定义与 R1 批次逐字节一致，本资源不依赖新元数据批次。R3 复核（2026-12-28）：核验时主干由 `7038b7fe` 前移至 `3fab5fe524fba4819868667f7e6c8b2733fdb148`（仅 `version.txt` 发版 v0.5.0，零业务影响），候选已按常设规则重基到 `3fab5fe`（设计修订提交位于其上，不构成本设计的人工卡点）；元数据批次仍为 `0ad5159c3f0438bd776df27582e6c70335f1cf9c`，127 个操作全量复查与 `aliyun cr --help-all`（CLI 3.5.4）一致，三个目标 API 定义不变。R4 复核（2026-12-31）：核验时主干为 `b55545ce0c4a09e94827c3caab76ff35e61fa520`，固定元数据 pin `411170813a1165211199a35ae72fde998bc4e335`（366 产品 / 28312 操作）；`cr/2018-12-01` 仍为 128 个文件（含 `version.json`）、127 个操作，三个目标 API 定义相对 `0ad5159c` 逐字节一致（离线逐文件 sha256 比对相同），本资源不依赖新元数据批次的行为变化。

kind：`regional`；identity.field：`build_task_id`；output_root：one=`build_task`、many=`build_tasks`。

本文件只描述 `ecctl acr artifact-build-task` 的 interface 级命令设计：每个操作命令对应哪些 ACR API，不展开完整 flag、参数结构和输出结构；最终字段名和参数细节在资源 spec（`specs/acr/artifact-build-task.yaml`）中定义。

## 设计目标与范围

覆盖已有加速镜像构建任务的查询与控制：`get`（任务详情）、`logs`（构建日志分页查询）、`cancel`（有条件取消）。任务是实例内由加速镜像构建链路产生的执行对象，本资源不创建、不删除任务，也不触发构建。

本资源只覆盖**加速制品构建任务**（ArtifactBuildTask）。`cr/2018-12-01` 中三类「构建」对象必须区分，ID 不可互换（R3 按 127 个公开接口与 `aliyun cr --help-all` 逐项复查）：

| 对象 | API 族 | ID | 归属 |
| --- | --- | --- | --- |
| 加速制品构建任务 | `GetArtifactBuildTask` / `CancelArtifactBuildTask` / `ListArtifactBuildTaskLog` | `BuildTaskId`（无稳定前缀，官方示例 `i2a-1yu****` / `i2ei-12****`） | 本资源 `acr.artifact-build-task` |
| 加速镜像构建规则 | `CreateArtifactBuildRule` / `GetArtifactBuildRule` | `BuildRuleId`（`crabr-` 前缀，官方示例 `crabr-7dfa5qye5****`） | Issue #248 `acr.repository.artifact-build-rule` |
| 源码构建记录 | `CreateBuildRecordByRule` / `CreateBuildRecordByRecord` / `CancelRepoBuildRecord` / `GetRepoBuildRecord` / `GetRepoBuildRecordStatus` / `ListRepoBuildRecord` / `ListRepoBuildRecordLog` 及 `*RepoBuildRule` | `BuildRecordId` | 镜像仓库 Dockerfile 源码构建，非本资源 |

`CreateArtifactBuildRule` 必填 `InstanceId`/`ScopeType`/`ScopeId`/`ArtifactType`，响应仅 `BuildRuleId`/`Code`/`IsSuccess`/`RequestId`，**不返回 `BuildTaskId`**；`GetArtifactBuildRule` 响应为规则对象（`BuildRuleId`/`ScopeType`/`ScopeId`/`ArtifactType`/`Parameters` 等），同样不含任务 ID。创建规则只是配置加速链路，任务在推送镜像（或控制台手动触发存量镜像转换）后才产生；规则 ID 与源码构建记录 ID 均不可替代任务 ID。资源说明、帮助与示例必须写明该边界（见「兼容性」）。

命令形态：

```bash
ecctl acr artifact-build-task get <build-task-id> --instance <cri-id>
ecctl acr artifact-build-task logs <build-task-id> --instance <cri-id> [--page <n>] [--limit <m>]
ecctl acr artifact-build-task cancel <build-task-id> --instance <cri-id> [--no-wait] [--timeout <duration>]
```

`--instance` 为必填一等资源引用（`InstanceId`，`cri-` 前缀），沿用 `acr.repository` / `acr.rule` 既有词汇，不以 `-id` 结尾。`<build-task-id>` 为位置参数（`BuildTaskId`）。

不在本期范围：

- `create` / `delete`：`cr/2018-12-01` 无创建或删除制品构建任务的 API（元数据与官方 API 目录均确认「制品构建」分类只有 `CancelArtifactBuildTask`、`GetArtifactBuildRule`、`GetArtifactBuildTask`、`CreateArtifactBuildRule`、`ListArtifactBuildTaskLog`）。任务由已开通的加速镜像构建链路产生，触发沿用既有链路，不在本资源实现。
- `list`：无 `ListArtifactBuildTasks` 类 API，`BuildTaskId` 无法经公开 OpenAPI 枚举，不伪造 list。
- `update`：无修改任务的 API；`Priority` 等字段只读。
- 加速镜像构建规则 CRUD（`CreateArtifactBuildRule` / `GetArtifactBuildRule`）属关联 Issue #248 `acr.repository.artifact-build-rule`，非本资源硬依赖，不在本资源范围；其 `BuildRuleId` 不是 `BuildTaskId`。
- 镜像仓库构建记录族（`CreateBuildRecordByRule` / `CreateBuildRecordByRecord` / `CancelRepoBuildRecord` / `GetRepoBuildRecord` / `GetRepoBuildRecordStatus` / `ListRepoBuildRecord` / `ListRepoBuildRecordLog` 及 `*RepoBuildRule`）是 Dockerfile 源码构建记录，与制品（加速镜像）构建任务不同 API 族，不在本资源范围；其 `BuildRecordId` 不是 `BuildTaskId`。

## 任务 ID 来源与触发链路

`BuildTaskId` 的来源是本资源的关键契约边界，已逐项核对：

- 官方「按需加载容器镜像」指南：仓库配置加速后，后续推送镜像会自动触发镜像转换任务；存量镜像需手动触发转换（文档描述为控制台操作）。完整模式要求企业版标准版或高级版，仅索引模式支持基础版；金融云/政务云地域不支持按需加载/加速镜像转换。
- 官方「企业版实例构建镜像」指南：镜像加速仅支持标准版和高级版实例；控制台构建页面可对目标构建任务执行「取消」与「日志」。
- 事件通知模板 `cr:Artifact:BuildCompleted` 的字段为 `RegionId`、`InstanceId`、`InstanceName`、`RepoBuildType`、`RepoId`、`RepoName`、`RepoNamespaceName`、`Tag`、`ImageUpdate`，**不含 `BuildTaskId`**（已核对全文）。
- 元数据检索确认 `cr/2018-12-01` 中仅上述三个 API 携带 `BuildTaskId`，无任务列表/创建/触发 API。
- 2026-12-22 复核：固定元数据 `cr/2018-12-01` 下共 128 个文件（含 `version.json.gz`），实际 127 个操作，其中仅 `GetArtifactBuildTask`、`CancelArtifactBuildTask`、`ListArtifactBuildTaskLog` 3 个操作携带 `BuildTaskId`；全量 28078 个操作中其余仅安全中心（sas）镜像修复任务接口出现同名字段（`ivf-` 前缀，与 ACR 无关），无任何接口可创建、枚举或触发 ACR 制品构建任务；官方 CLI 参考「制品构建」分类同样只有 5 个 API（含 `CreateArtifactBuildRule` / `GetArtifactBuildRule`），无 list/create/trigger。
- 2026-12-28 复核（R3）：固定元数据 pin `0ad5159c…` 下 `cr/2018-12-01` 127 个操作全量复查，`BuildTaskId` 仍仅出现于上述 3 个操作的必填请求参数；`CreateArtifactBuildRule` 响应仅 `BuildRuleId`/`Code`/`IsSuccess`/`RequestId`，`GetArtifactBuildRule` 响应字段为 `ArtifactType`/`BuildRuleId`/`Code`/`IsSuccess`/`Parameters`/`RequestId`/`ScopeId`/`ScopeType`，均不含任务 ID；`BuildRecordId` 属独立的 `*RepoBuildRecord*` / `CreateBuildRecordBy*` 操作族。`aliyun cr --help-all`（CLI 3.5.4，版本 2018-12-01）逐项核对一致：无 `ListArtifactBuildTasks`，制品构建分类仅 5 个 API，源码构建记录族独立存在。事件通知模板 `cr:Artifact:BuildCompleted` 字段全文复核仍不含 `BuildTaskId`。官方「按需加载容器镜像」指南复核：完整模式仅标准版/高级版，存量镜像手动触发，金融云/政务云不支持。
- 即使自建标准版或高级版实例、仓库、测试镜像并配置加速规则后推送镜像（或由控制台手动触发存量镜像转换），公开 OpenAPI/CLI 仍无法取得 `BuildTaskId`；推送触发与任务列表均不是 OpenAPI 能力，事件通知模板也不含该字段。官方文档描述控制台构建/加速任务页可查看任务并执行取消与日志；R4 轮（2026-12-25）控制台交付未完成，当时可读性仅为文档描述。**R6 轮（2026-12-31）已证实该路径可行**：维护者 2026-12-31 决定允许授权操作员（维护者主会话）经专用内置控制台读取本轮真实 `BuildTaskId`，经私有渠道交接给唯一云端执行者，终态与活动态两个 ID 均在窗口内交付并通过只读 `get` 核验（实例/仓库/源与目标标签/时间窗/状态）。镜像仓库构建记录（`BuildRecordId`）属不同 API 族，不能当作 `BuildTaskId`。

结论：CLI 不提供枚举或创建路径，也不依赖浏览器自动化作为命令能力；`get` / `logs` / `cancel` 均要求调用方显式提供 `InstanceId + BuildTaskId`；不虚构 list、不猜测 ID、不以 `BuildRuleId` 或 `BuildRecordId` 替代。**任务 ID 来源现状（R4，2026-12-31）**：公开 OpenAPI/CLI/事件模板仍无任务 list/create/trigger 能力（已双侧复核）；控制台读取 + 授权操作员私有交接已由 R6 实测证实可行（维护者 2026-12-31 决定允许，不再要求仅 CLI 取号）。该来源仍是外部输入依赖，不是 CLI 可自建前置：每轮 live 须由维护者授权并安排操作员在窗口内取号交接，执行端先只读 `get` 核验归属与状态再使用；不公开账号、凭据、链接或真实任务 ID。新一轮实测另须满足轮次与预算授权（见「验证与验收」）。

## 资源身份与键归一

完整自然键 = `InstanceId + BuildTaskId`。`GetArtifactBuildTask` 响应回显 `BuildTaskId`，不回显 `InstanceId`；`InstanceId` 是查询上下文，输出不伪造。

输出字段（snake_case，映射 `GetArtifactBuildTask` 响应）：`id` 与 `build_task_id`（均取 `BuildTaskId`）、`status`（`TaskStatus`）、`artifact_build_type`、`priority`、`start_time` / `end_time`、`source_artifact`、`target_artifact`、`artifact_compression`、`instructions`（官方保留字段列表，元素应为空，空值按输出规则省略）。嵌套对象保持厂商语义并转 snake_case：`source_artifact` / `target_artifact` 含 `repo_id`、`version`、`artifact_type`、`size`（Byte）、`layer_count`；`artifact_compression` 含 `start_layer_digest`、`squash_keep_layers`、`platform`。

`start_time` / `end_time` 时间单位（R4 据实修正）：官方文档与元数据声明「UNIX 秒时间戳」（示例 `1685415871`、`format=int32`），但 R6 实测（2026-12-31，高级版实例）回读为 13 位**毫秒**整数（超出 int32 范围，按 int64 承载）。CLI 原样透传服务端整数值、不做单位换算；schema 描述与 help 据实写「UNIX 毫秒时间戳（服务端实际返回毫秒，官方文档声明秒）」，调用方按毫秒解释（与 `acr.artifact-subscription-task` 的毫秒口径一致）。

`TaskStatus` 官方枚举：`PENDING`（调度中）、`BUILDING`（制作中）、`SUCCESS`（制作成功）、`FAILED`（制作失败）。**R6 实测补充（R4）**：对活动态任务执行 `CancelArtifactBuildTask` 受理后，服务端返回官方枚举未列的 `CANCELED` 且 `EndTime` 落定——`CANCELED` 是实测的取消后终态，纳入取消等待的终态集合（见 `cancel`）；`get` 输出仍原样保留服务端 `TaskStatus`，不做改写。`ArtifactBuildType` 官方枚举：`IMAGE_TO_ACCELERATED_IMAGE`、`IMAGE_TO_ECI_ACCELERATED_IMAGE`。`SourceArtifact.ArtifactType` 官方仅 `IMAGE`；`TargetArtifact.ArtifactType` 官方文档写仅 `IMAGE`，R6 实测加速制品回读为 `ACCELERATED_IMAGE`（CLI 原样透传、不做枚举裁剪，文案据实说明）；`TargetArtifact.RepoId` 须与源仓库一致（R6 实测一致）。

## `ecctl acr artifact-build-task get`

调用 API：[GetArtifactBuildTask](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getartifactbuildtask)。

请求参数（全部必填）：`InstanceId`、`BuildTaskId`。响应含 `BuildTaskId`、`TaskStatus`、`ArtifactBuildType`、`Priority`、`StartTime`、`EndTime`、`SourceArtifact`、`TargetArtifact`、`ArtifactCompression`、`Instructions`、`Code`、`IsSuccess`、`RequestId`。

只读查询，单资源视图输出到 `build_task`。不提供 `--with-logs`：日志是独立分页 API（`Page`/`PageSize` 必填），把分页控制混入 `get` 会破坏单资源详情语义，日志用独立 `logs` 动作表达（参照 `sandbox logs` / `sandbox template build-logs` 先例）。`get` 不内置 watch/follow，持续观察由调用方轮询。

## `ecctl acr artifact-build-task logs`

调用 API：[ListArtifactBuildTaskLog](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listartifactbuildtasklog)。

请求参数（官方文档与元数据均标必填）：`InstanceId`、`BuildTaskId`、`Page`、`PageSize`。`PageSize` 官方上限 100，超过 100 时服务端报参数错误或以 100 为实际上限。响应含 `BuildTaskLogs[]`（`LineNumber`、`Message`）、`TotalCount`、`Code`、`IsSuccess`、`RequestId`。

**服务端实际分页行为（R6 实测，2026-12-31，高级版实例，39 行日志任务）**：

- 服务端**忽略 `PageSize` 的每页行数语义**：`Page=1` 时 `PageSize=1/5/10/100` 均返回全部 39 行。
- `Page` 实际按 `(Page-1)*PageSize` 作**行偏移**：`Page=2`、`PageSize=2` 返回第 3 行起的 37 行。
- `TotalCount` 为**自当前偏移起的剩余行数**（`Page=1` 时等于全部行数 39，`Page=2`、`PageSize=2` 时为 37），不是官方文档所称的日志总条目。
- 更大日志量下服务端是否仍忽略 `PageSize`、`TotalCount` 是否仍为剩余行数**未观察**；本设计以 R6 观察到的「剩余数 + 行偏移」语义为**假设**做推导（见下），不凭推测混用其他口径。

分页（R5 按操作显式声明）：API 仅支持 `Page`/`PageSize`，无 token 分页 → 暴露 `--page` / `--limit`（映射 `Page` / `PageSize`），不暴露 `--next-token`；`--limit` 默认 100、客户端 max 100（超限 exit 1，零云调用），`--page` 默认 1；两个参数始终下发以满足必填契约，**原样转发、不做客户端模拟分页**（先例 `acr rule` build：服务端忽略分页参数时 CLI 仍按原样暴露并转发）。

**分页语义按操作显式声明**：spec 在操作上新增 `pagination.total_semantics` 声明（枚举 `global`（缺省）/ `remaining`），本资源 `logs` 显式声明 `remaining`；共享分页推导按该声明分流，未声明的操作（`global`）保持既有行为逐字不变。R4 对共享推导的全局 `returned < total` 合取收紧**撤销**——该收紧在「剩余数口径 + 按 `PageSize` 截断」时会漏行（见下反例），且会改动其他资源的分页行为。

- `global`（缺省，其他资源不变）：`total` 为全局总条目数，`has_more = page*limit < total`，`next_page = page+1` 仅当 `has_more`；token 分页仍由 `next_token != ""` 决定，不受影响。
- `remaining`（本操作显式声明）：`total` 为服务端 `TotalCount` 原值（自请求偏移 `(page-1)*limit` 起的剩余行数），`has_more = returned < total`（本次返回行数小于剩余行数），`next_page = page+1` 仅当 `has_more`；`total` 为 0 或 `returned >= total` 时为 false。
  - **漏行反例（R5 修复）**：共 5 行、`page=2` `limit=2` → 偏移 2、剩余 3（`TotalCount=3`）；若服务端按 `PageSize` 截断返回 2 行，R4 公式 `page*limit < total` 即 `4 < 3` 为假，会漏第 5 行；`remaining` 口径 `returned < total` 即 `2 < 3` 为真 → `next_page=3`（偏移 4，返回第 5 行），不漏行。
  - R6 实测形态（忽略 `PageSize`、一次返回全部剩余行）：`page=1 limit=2` returned 39 / total 39 → false；`page=2 limit=2` returned 37 / total 37 → false，不再出现「已返回全部剩余行仍提示下一页」。
  - 末页 / 空页：`returned == total`（含均为 0）→ false、无 `next_page`。
- 顶层 `total` 保留 `TotalCount` 原值，`pagination.page/limit` 回显请求参数、`returned` 为实际返回行数；help/文档据实说明 `total` 为自请求偏移起的剩余行数（`--page 1` 时等于全部日志行数），不做客户端推算或伪造。
- **假设（未实测）**：更大日志量下的服务端行为未观察，本设计以 R6 的「剩余数 + 行偏移」语义为假设；若观察到其他口径，须修订声明并重新送审（见「待 live 实证的契约边界」）。
- 实施位置：`pkg/spec/loader.go`（新增声明与枚举校验）、`cmd/specgen` 生成、`pkg/cli/resource.go` 的 `operationPaginationPayload` 按声明分流；`paginationPayload` 的 `global` 路径与 token 路径不变，其他资源回归断言证明逐字不变。

输出：`logs[]`，每项 `line_number`（`LineNumber`）、`message`（`Message`）；不泄漏 PascalCase 包装层。日志为空时输出空数组，不伪造行号。

## `ecctl acr artifact-build-task cancel`

调用 API：

- [CancelArtifactBuildTask](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-cancelartifactbuildtask)：取消制品构建任务。请求参数（全部必填）`InstanceId`、`BuildTaskId`；响应仅 `Code`、`IsSuccess`、`RequestId`，无资源视图。
- [GetArtifactBuildTask](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getartifactbuildtask)：取消后回读任务状态。

取消适用状态（契约声明 + live 实证）：按官方状态枚举，活动态 `PENDING` / `BUILDING` 为预期可取消状态。官方文档未列明可取消状态与具体错误码。**R6 实测（2026-12-31）**：① 活动态（`BUILDING`）任务 `CancelArtifactBuildTask` 被受理，回读 `TaskStatus=CANCELED` 且 `EndTime` 落定（取消实际成功）；② 终态（`SUCCESS`）任务 `cancel` 被服务端**受理为 no-op**——exit 0、无拒绝码、状态保持 `SUCCESS`、加速制品完好，不存在「终态取消必拒绝 exit 2」的服务端裁定。是否允许取消仍由服务端裁定，CLI 不做客户端状态预检；若服务端拒绝则原样透传（exit 2）。

客户端不做状态拦截：与 `ack task cancel` 先例一致，是否允许取消由服务端按任务状态裁定，CLI 不在调用前按 `TaskStatus` 做客户端预检或拒绝，服务端错误原样透传（原始 code/message/request_id 进入 `actions[]`）。理由：状态预检与取消是两次独立调用，存在竞态窗口，且会引入未证实的客户端状态门禁；本资源不新增 `--force`（取消不是删除，无级联依赖）。

回读（同步默认）：`CancelArtifactBuildTask` 成功后经 `GetArtifactBuildTask` 回读，等待任务到达契约终态并输出最新 `build_task` 视图与 `actions[]`。spec waiter `terminal_after_cancel`（`probe: wait_status`、`target: terminal`、`match.state_only`）不变；after-probe hook `normalize_artifact_build_task_wait_status` 的等待视图归一按 R4 修订（R3 收紧规则保留，仅把实测终态 `CANCELED` 纳入终态集合）：

- 契约终态 `SUCCESS` / `FAILED` / `CANCELED`（忽略大小写与首尾空白）映射为 `terminal`，结束等待。`CANCELED` 为 R6 实测的取消后终态（官方枚举未列，以实测为依据纳入，见修订记录 R4）；是否匹配终态仅由该集合成员判定，与原始观测值分离。
- `PENDING` / `BUILDING`（忽略大小写与首尾空白）归一为小写活动态，继续等待。
- 空值/缺失归一为空串，继续等待。
- 其余未知非空状态（如 `TERMINAL`、`terminal`、带空白变体、`CANCELLED` 等其他拼写）**一律不映射为 `terminal`**，也**不得把原始值直接放入等待视图**：等待引擎与等待器均以 `strings.EqualFold` 比较视图 `status` 与目标（`pkg/engine/engine.go:708`、`pkg/waiter/waiter.go:55`），未知原值直接入视图时，服务端返回 `terminal`、`TERMINAL` 或带首尾空白的大小写变体会被误判为成功。未知非空状态一律映射为诊断令牌 `observed:<去除首尾空白后的原值>`（固定前缀、不做大小写折叠、不替换内容）：目标 `terminal` 不含该前缀，`EqualFold` 要求等长且逐字符案例折叠相等，诊断令牌与目标恒不相等，结构性消除冲突；原值保留在令牌中用于超时诊断，未经修剪的原始值始终保留在最终回读。
- 等待超时 exit 3（`WaitTimeout`），错误的 `current_state` 保留最后观察到的状态（未知状态为含原值的 `observed:` 诊断令牌），`actions[]` 保留每次 `GetArtifactBuildTask` 回读的原始 code/message/request_id；不伪造终态、成功视图或 `cancelled` 字段。

最终回读与 `get` 输出始终保留服务端原始 `TaskStatus`，归一仅作用于等待器视图。取消成功后回读 `CANCELED` 时命令 exit 0（等待到达契约终态），输出 `build_task.status` 如实为 `CANCELED`、`end_time` 如实保留（毫秒原值）；取消成功不代表构建成功。后续如需把其他新终态纳入等待目标，仍须先有契约或实测依据并修订设计重新送审，不得凭推测放宽。`--no-wait` 跳过等待并回读一次；`--timeout` 覆盖 waiter 超时。

实施顺序（R4）：先补失败测试再改实现，且反例必须覆盖真实 waiter 路径（spec executor → `engine.wait` → `pkg/waiter.Wait`），不能只测 hook。用既有 fake-caller executor 测试基建（`engine.NewExecutor` + `SetTimeScaleForTest`）与 CLI 级 fake-caller 测试：① 同一探测与最终回读夹具逐一核对 `CANCELED`/`canceled`/`" CANCELED "`/`" Canceled "`：现状归 `observed:` 令牌（修剪空白、保留大小写）超时 exit 3——先复现失败（应 exit 0、等待视图归一 `terminal`、最终回读 `status` 逐字保留原值、含 `end_time`），再改 hook 映射 `terminal`；② `TERMINAL`/`terminal`/`" terminal "` 目标冲突变体、其他未知状态、空串、缺失字段仍断言等待不得成功（超时 exit 3、`current_state` 保留原值/`observed:` 令牌、最终回读保留原始 `TaskStatus`）；③ `SUCCESS`/`FAILED`（含大小写/空白变体）结束等待、`PENDING`/`BUILDING` 继续轮询的正例保持通过。hook 单测同步更新（`CANCELED` → `terminal`，既有期望 `observed:CANCELED` 的断言随契约更新）。该修订只改变本资源等待视图归一，不修改 `pkg/engine`、`pkg/waiter`、spec waiter 定义与其他资源的等待语义，不改变请求参数映射、输出字段与错误透传。

## 错误与退出码

- 原始 OpenAPI 错误默认透传，`actions[].code` / `message` / `request_id` 保留原始信息；退出码沿用 0/1/2/3/4。
- `cr/2018-12-01` 大量错误以 HTTP 200 + 业务码返回（既有 ACR 实证）。`Code != success` 或 `IsSuccess=false` 视为调用失败；通用 caller 归一为 `CloudAPIError`（exit 2）。
- 不存在 `BuildTaskId` / `InstanceId` 的 absence 业务码官方未文档化（三个 API 的错误码章节均只指向错误中心）。live 首轮实测后，按既有 per-product 模式（参考 `pkg/aliyun/acr_custom_domain.go` / `acr_repository.go`）对明确观察到的 not-found 类业务码做显式 `NotFound` 归一（exit 4），未观察到的业务码不做推测性映射。该归一属 Exception 转译，实施时在 `docs/design/cli-design-rules.md` 第 7 节登记并随候选人工 review。
- **`InternalError` 不是 absence 码（R3 明确，R6 复验）**：基础版/经济版（原单 R1）、高级版（R4 live）与 R6 live（2026-12-31）上，不存在 `BuildTaskId` 的 `get`/`logs` 均观察为 HTTP 200 + `Code=InternalError`，CLI 透传 `CloudAPIError`（exit 2），原始 code/message/request_id 保留。该码不得归一为 `NotFound`，也不得作为哨兵缺失 ID `cancel` 的放行依据；哨兵 `cancel` 仅在观察到经证实的任务级明确缺失码（附 request_id 证据登记）后才可下发，否则保持未实证、零写入（R6 哨兵 cancel 零写入）。离线回归须断言：哨兵 get/logs 返回 HTTP 200 + `InternalError` 时不透传为 `NotFound`、不触发任何 cancel 写入。
- 终态任务取消的服务端裁定（R6 实测；R5 分列原断言与拟议新断言）：对 `SUCCESS` 终态任务执行 `cancel` 被受理为 no-op（exit 0、无拒绝码、状态保持 `SUCCESS`、加速制品完好）——**真实观察已取得，原「拒绝 exit 2」断言未通过**，不得按旧标准复用为通过。拟议新断言把「服务端受理但状态未变」（exit 0、状态与制品不变）与「真实拒绝」（仅当服务端实际返回非成功业务码时透传 exit 2、状态不变）**分别验证**，待维护者审定；不臆测状态类错误码，如观察到明确的状态冲突码且需归一，按同上流程登记后再落地。
- `--limit > 100` 由 spec controls 客户端拒绝（exit 1），避免依赖服务端「报错或截断」的不确定行为。
- 退出码分流（R4 逐项核对，条件不重叠）：客户端输入错误（如 `--limit > 100`）exit 1，零云调用；HTTP 200 业务失败 / 服务端拒绝（含 `InternalError`、服务端拒绝取消）exit 2，透传原始 code/message/request_id；取消受理且回读到契约终态（`SUCCESS`/`FAILED`/`CANCELED`）exit 0（终态取消 no-op 受理亦 exit 0、状态不变）；取消后等待超时（未知/空/缺失状态未达终态）exit 3（`WaitTimeout`，保留实际回读状态与回读 actions）；仅经证实并登记的 not-found 类业务码才归一 `NotFound` exit 4。等待超时与调用失败相互独立：回读探针本身报错按 exit 2 透传，不吞错、不伪造终态。

## RAM 授权

逐 API 对照官方「授权信息」表核实：

| API | 权限点 | 访问级别 | 必选资源类型 | 资源 ARN |
| --- | --- | --- | --- | --- |
| GetArtifactBuildTask | `cr:GetArtifactBuildTask` | get | Instance | `acs:cr:{#regionId}:{#accountId}:instance/{#instanceId}` |
| ListArtifactBuildTaskLog | `cr:ListArtifactBuildTaskLog` | get | Instance | `acs:cr:{#regionId}:{#accountId}:instance/{#InstanceId}` |
| CancelArtifactBuildTask | `cr:CancelArtifactBuildTask` | delete | Instance | `acs:cr:{#regionId}:{#accountId}:instance/{#instanceid}` |

三个 API 均无关联操作与条件关键字。Cancel 的官方 ARN 占位符为小写 `instanceid`，按官方原文记录，实施以实例级 ARN 授权。

## 权限与计费前提

任务查询、日志查询与取消本身不产生新计费；付费前置是企业版实例本身。加速镜像制作（完整模式）要求标准版或高级版实例；基础版按文档仅支持仅索引模式，但 `CreateArtifactBuildRule` 在基础版上已实证返回 `INSTANCE_SPECIFICATION_NOT_SUPPORT`（与参数无关），因此 live 验证需要标准版或高级版实例；金融云/政务云地域不支持。

本资源命令本身不创建实例、不创建构建规则、不推送镜像，不引入新的付费资源。live 验证的实例与任务前置有两种来源：（A）维护者提供的标准版/高级版实例与专用任务，零新增付费资源；（B）经维护者另行授权预算后，本轮自建运行专属标准版/高级版实例、仓库、测试镜像与加速规则（预付费，按实例退订契约同轮退订，默认 OSS 桶按归属证据链核验与残留处置）。方案 B 须先通过「验证与验收」的购买前检查（R4 按 2026-12-31 维护者决定更新）：任务 ID 由授权操作员经专用控制台读取并私有交接（R6 已证实可行，不再要求仅 CLI 取号）；推送窗口可临时允许 执行端实际出口所属最小可用 CIDR（授权上限 `/8`，优先出口所属 `/24` 或更窄；不再要求单一稳定 `/32`），单窗口 ≤5 分钟、独立超时撤销并回读、结束/失败/中断立即撤销；清理退订与退款对账可行（缺归属证明不删桶）。维护者 2026-12-31 决定同意沿用测试账号、北京高级版专属实例 1 个 1 个月不续费、按原预算核价/去重/余额核验，**仅限原五项验收的一轮实测**；R6 已消耗该轮授权，再购或再实测须维护者另行授权。

## 兼容性

纯新增资源：不改动既有 acr instance/namespace/repository/chart/rule/endpoint 等命令、spec 与输出，不改动既有 API 转译条目。共享文件只做增量：

- `specs/acr/product.yaml`：resources 列表追加 `artifact-build-task`。
- `pkg/spec/catalog_generated.go`：`make generate` 重新生成，只含本资源增量。
- `e2e/coverage.yaml`、文档索引（`website/docs/reference/*`）：只追加本资源条目。
- `drift-baseline.json`：只为新增 binding/probe（GetArtifactBuildTask、ListArtifactBuildTaskLog、CancelArtifactBuildTask）增量插入条目，不全量重建。

用户可见文案全部走 spec localized text / `pkg/i18n`；断言精确文本的测试显式 `--lang en`。

R2（2026-12-22）仅修订设计文档的验证方案与记录，不改 spec、实现、生成物或既有命令输出；如后续 live 观察到需新增 absence 或状态冲突归一，按 `docs/design/cli-design-rules.md` 第 7 节登记后随候选落地。

R3（2026-12-28）修订设计契约与文案，命令面（`get`/`logs`/`cancel`）、请求参数映射、输出字段与 HTTP 200 业务失败透传（`CloudAPIError` exit 2）不变，不新增 `NotFound` 映射：

- **等待归一收紧（行为修正）**：R3 只认契约终态 `SUCCESS`/`FAILED`（忽略大小写与首尾空白）结束等待；`PENDING`/`BUILDING` 继续等待；空/缺失归一为空串；未知非空状态映射为 `observed:<去除首尾空白后的原值>`（与目标 `terminal` 恒不 `EqualFold`，避免未知原值被误判成功），继续等待至超时（exit 3）；实施于 `specs/acr/artifact_build_task.go`（hook）与测试（先补覆盖真实 waiter 的反例，不能只测 hook），不改其他资源等待语义。
- **文案与转译登记**：spec 的 resource/get/logs/cancel description/help/examples 区分三类构建对象与 `BuildTaskId` 来源；`website` 中英参考页与 `pkg/spec/catalog_generated.go` 重生成；`docs/design/cli-design-rules.md` 第 7 节登记（`InternalError` 不作 `NotFound`、不放行哨兵 cancel），随本设计审批人工 review。

R4（2026-12-31）按 R6 单轮 live 实测修订设计契约与实现，命令面、请求参数映射与输出字段集合不变，不新增 `NotFound` 映射：

- **等待终态纳入 `CANCELED`（行为修正，R253-R6-F1）**：`specs/acr/artifact_build_task.go` 把 `CANCELED`（忽略大小写与首尾空白）纳入 `terminal` 映射，修复「取消实际成功（回读 `CANCELED` 且 `EndTime` 落定）却等待满 300s 报 exit 3」；R3 未知/空/缺失规则不变，仅改本资源等待视图归一，最终回读保留原始 `TaskStatus`；`specs/acr/artifact_build_task_test.go` 与 `pkg/cli/spec_resource/acr_artifact_build_task_test.go` 先复现失败再翻转断言。
- **文档性修正**：`start_time`/`end_time` 为 13 位毫秒整数（原样透传，仅改 schema 描述与 help）；终态 cancel no-op 受理与 `CANCELED` 等待语义写入 description/help/examples 与 `no_wait`/`timeout` 描述。
- **生成物与不改范围**：`make generate`、`make gen:reference`、`make gen:examples` 重生成并核对一致；`drift-baseline.json` 不新增 binding/probe；不改动其他资源 spec/hook/输出；`e2e/coverage.yaml` 资源级排除保留。

R5（2026-12-31）按第四稿设计评审打回修订，仅修订设计后重新送审，未授权开发、实测、付费、开网或变更验收：

- **`logs` 分页语义按操作显式声明（行为修正，R253-R6-F2；取代 R4 全局收紧）**：spec 新增操作级 `pagination.total_semantics`（`global` 缺省 / `remaining`），仅本资源 `logs` 声明 `remaining`；`pkg/cli/resource.go` 的 `operationPaginationPayload` 按声明分流——`remaining` 用 `has_more = returned < total`（`next_page = page+1` 仅当 `has_more`），`global` 保持 `has_more = page*limit < total` 与 token 分页 `next_token != ""` 逐字不变；撤销 R4 对共享推导的全局 `returned < total` 合取（其在「剩余数 + 截断」时漏行且改动其他资源）。`Page`/`PageSize` 原样转发、顶层 `total` 保留 `TotalCount` 原值、`pagination.page/limit` 回显请求参数；须有回归断言证明其他资源页码/token 分页逐字不变。
- **原验收与拟议新断言分列**：原第 2、4 项标准保留且 R6 未通过（第 4 项「真实观察已取得，原拒绝断言未通过」）；拟议新断言把终态取消「服务端受理但状态未变」与「真实拒绝」分别验证并列明兼容性，待维护者审定，未获批前不改变原通过标准。
- **`CANCELED` 归一仅作用于等待视图**：等待视图归一与最终输出原样保留（含大小写与首尾空白）分别验证。
- **撤销自动触发与已证实撤销结果分列**：R6 已证实三个 ACL 窗口撤销并回读确认；「暂停到发信号约 20 秒」表明程序自动触发未被 R6 证实，改列离线验证（推送程序在暂停、上传完成、成功、失败、中断时直接发出当窗撤销信号，守护独立超时保护与两次间隔回读保留），离线通过不等于 live 已证实。

## 验证与验收

离线：spec lint、`make generate` 生成物核对、fake-caller 单测覆盖三个 API 的请求参数映射（`InstanceId`/`BuildTaskId`/`Page`/`PageSize`）、`get` 字段与嵌套对象映射、`logs` 分页与 `total`、cancel 的 `actions[]` 与回读视图、`--limit` 上限客户端拒绝（零云调用）、等待状态归一仅作用于等待器视图，以及 HTTP 200 业务失败归一。R3/R4/R5 离线断言（先补失败测试再修正实现）：

- 等待归一（必须覆盖真实 waiter 路径，不能只测 hook；R4 更新终态集合）：`SUCCESS`/`FAILED`/`CANCELED`（含大小写/首尾空白变体）→ `terminal` 结束等待；`PENDING`/`BUILDING` → 活动态继续等待；其余未知状态 → `observed:` 诊断令牌，空串/缺失字段 → 空串，均不得判 `terminal`。executor 级与 CLI 级 cancel 等待正例：同一探测与最终回读夹具逐一核对 `CANCELED`/`canceled`/`" CANCELED "`/`" Canceled "`——exit 0、等待视图归一 `terminal`、最终回读 `status` 逐字保留原值、含 `end_time` 毫秒原值；须先在 R3 现状下失败（现状归 `observed:` 令牌超时 exit 3），再修正 hook；`TERMINAL`/`terminal`/`" terminal "` 目标冲突变体、其他未知状态、空串、缺失字段仍断言等待不得成功（超时 exit 3、`current_state` 保留原值/`observed:` 令牌、最终回读保留原始 `TaskStatus`）；等待超时保留实际状态（exit 3），不伪造终态。
- logs 分页夹具（R5，按操作显式声明）：
  - `remaining`（本操作）漏行反例：共 5 行、`page=2 limit=2`、`TotalCount=3`（剩余）、按 `PageSize` 截断返回 2 行 → `returned=2 < total=3` → `has_more=true`、`next_page=3`；`page=3 limit=2`（偏移 4）返回第 5 行、`TotalCount=1` → `returned=1 == total` → `has_more=false`、无 `next_page`（不漏行）。
  - `remaining` R6 实测形态：`page=1 limit=2` 返回全部 39 行、`TotalCount=39` → `has_more=false`、无 `next_page`；`page=2 limit=2` 返回自第 3 行起 37 行、`TotalCount=37` → `has_more=false`、无 `next_page`；`total` 保留 `TotalCount` 原值、`pagination.page/limit` 回显请求参数。
  - `remaining` 末页 / 空页：`returned == total`（含均为 0）→ `has_more=false`、无 `next_page`。
  - `global`（缺省，其他资源）常规总数分页回归：`page=1 limit=2 returned=2 total=5` → `has_more=true`、`next_page=2`；末页 `page=3 limit=2 returned=1 total=5` → `has_more=false`；空页 `total=0` → false；token 分页 `next_token != ""` → `has_more=true`/`next_token`。断言这些路径逐字不变（R4 全局收紧已撤销）。
  - `Page`/`PageSize` 仍原样下发；未实测的大日志行为以 R6 语义为假设（见 `logs` 节）。
- `CANCELED` 等待视图归一与最终输出原样保留**分别验证**（R5）：等待视图（hook + 真实 waiter 路径）把 `CANCELED`/`canceled`/`" CANCELED "`/`" Canceled "` 归一为 `terminal` 结束等待；最终输出（`get` 与 cancel 回读）保留服务端原始 `TaskStatus` 逐字不变——如服务端返回 `" Canceled "`（混合大小写 + 首尾空白），等待视图判终态、最终 `build_task.status` 仍为 `" Canceled "`（不修剪、不改大小写）。两组断言分开，不以等待视图归一替代最终输出校验。
- 撤销自动触发（R5，离线）：推送程序在**暂停（before-upload / before-manifest）、上传完成、成功、失败、中断（SIGTERM/SIGINT）**时直接写出当窗撤销信号，不依赖人工轮询；守护独立超时保护（父进程被 SIGKILL 后仍按持久化 deadline 撤销）与两次间隔回读保留。离线以回环假 Registry + 假 cr 调用验证；**离线通过不等于 live 已证实**。R6 已证实的是撤销与回读结果，自动触发未被 R6 证实（暂停到人工发信约 20 秒）。
- 时间戳透传（R4）：`start_time`/`end_time` 13 位毫秒整数原样透传（不换算、不截断、不改类型），schema 描述与 help 与实测一致。
- 终态取消 no-op（R4）：服务端受理终态任务 `cancel`（`IsSuccess=true`）且回读状态保持 `SUCCESS` → exit 0、状态不变、输出如实回读；服务端拒绝时透传 `CloudAPIError`（exit 2），不臆测状态冲突码。
- 哨兵 absence：`get`/`logs` 返回 HTTP 200 + `InternalError` 时透传 `CloudAPIError`（exit 2），不得归一 `NotFound`、不得触发任何 cancel 写入（零写入断言）；仅经证实并登记的任务级缺失码才放行哨兵 cancel。
- 文案与生成物：spec description/help/examples 修订后，`make generate` 与 `make gen:reference` 生成物核对一致；断言精确文本的测试显式 `--lang en`。

如 live 观察到需归一的业务码，再按 `docs/design/cli-design-rules.md` 第 7 节登记并补单测。

自动化 E2E 与资源级排除：资源级 E2E 排除已获维护者批准并记录在 `e2e/coverage.yaml` 的 `exclusions`（`acr/artifact-build-task`，含理由与批准来源），本轮保留该排除；本资源不设自动化用例、registry 操作条目或 sweep 接线。下列 live 项按各自获准范围分别取证、分别留存证据，不将 skipped/offline 记为 live-pass；单项受阻或未获授权不停止其他可独立验证项。

live 验证项（**原标准**，R6 实测结果据实保留；均在标准版或高级版实例上执行）：

1. 终态任务详情：`get <terminal-task> --instance <cri-id>` 返回 `build_task.id` / `build_task_id` 与请求一致，`status` 为该任务实际终态（`SUCCESS` 或 `FAILED`），`artifact_build_type`、`source_artifact` / `target_artifact` / `artifact_compression` 字段与嵌套映射正确，无 PascalCase 泄漏，输出不含 `actions`。**R6：通过（live-pass）**。
2. 日志分页（原标准）：在两页均显式 `--limit 2` 且任务含至少 3 行日志（以构成下一页）时，执行 `logs <terminal-task> --page 1 --limit 2` 与 `logs <terminal-task> --page 2 --limit 2`；返回 `logs[].line_number` / `message`、`pagination.page` / `next_page` 与后续页行内容正确，`total` 与 `TotalCount` 一致；原始 call 核对 `Page`/`PageSize` 映射；`--limit 101` 客户端拒绝已实证（`InvalidLimit`，exit 1，零云调用），不重复执行。**R6：未通过**——服务端忽略 `PageSize`（page1 limit2 返回全部 39 行）、`Page` 为行偏移（page2 limit2 返回 37 行）、`TotalCount` 为剩余行数（39/37），CLI 在已返回全部剩余行时仍输出 `has_more=true`/`next_page=2`（假阳性），原断言不成立（R253-R6-F2）。
3. 可取消任务取消与回读（原标准；写操作，仅对本轮明确获准的专用任务执行）：取消前 `get` 确认 `status` 为 `PENDING`/`BUILDING`；`cancel` 返回 `actions[]`（含 `CancelArtifactBuildTask` 的 request_id），等待器仅在回读到契约终态 `SUCCESS`/`FAILED` 时结束并输出 `build_task` 视图；再次 `get` 状态一致。若服务端取消后返回未文档化状态，等待器不提前结束，超时 exit 3 并保留实际 `TaskStatus` 与回读 actions，据实记录为观察证据（不声称 live-pass，也不误判终态）。记录实际取消后的 `TaskStatus` 与可取消状态集合；任务无删除 API，回读确认任务已离开活动态即清理完成。**R6：未通过**——服务端受理、回读 `CANCELED` 且 `EndTime` 落定（取消实际成功），但 R3 等待归一把 `CANCELED` 归 `observed:` 令牌，等待满 300s 后 exit 3（R253-R6-F1，取消成功却报失败）。
4. 终态任务取消（原标准；写操作，须在对应范围明确授权后执行）：仅对本轮获准的终态专用任务调用 `cancel`，调用前以只读 `get` 确认目标 `status` 为 `SUCCESS`/`FAILED` 且实例归属与授权一致；**服务端拒绝并由 CLI 透传 `CloudAPIError`（exit 2）**，原始 code/message/request_id 保留在 `actions[]`，任务状态不变；记录实际状态冲突错误码，如需归一先按 `cli-design-rules.md` 第 7 节登记。**R6：未通过——真实观察已取得，原拒绝断言未通过**：实际为 review、exit 0、`state_conflict_confirmed=false`、回读仍 `SUCCESS`（服务端受理为 no-op、加速制品完好），未观察到拒绝码；不得按旧标准把该观察复用为通过，也不得把「受理且状态不变」当作「拒绝」通过。
5. 受支持规格 absence 业务码（原标准）：在标准版/高级版实例上以不存在的 `BuildTaskId` 调用 `get` / `logs`（只读）记录业务码；仅当观察到明确 not-found 类码时按既有 per-product 模式归一 `NotFound`（exit 4）并补单测，未观察到的码不做推测性映射。**HTTP 200 + `InternalError` 不是 not-found 码**（R1 基础版/经济版与 R4 高级版均已观察），不得归一 `NotFound`、不得作为哨兵 cancel 放行依据。不存在 ID 的 `cancel` 属写操作，仅在对应范围明确授权后执行：先核对本轮获准实例的归属与隔离（本轮专用、非受保护共享实例），并使用带本轮唯一标识（运行标签+随机后缀）的哨兵任务 ID（从未由控制台发放，无公开 create/trigger API，正常不存在真实任务）；下发前先以只读 `get <sentinel>` 确认返回**经证实的任务级明确缺失码**（附 request_id 证据登记），若返回 `InternalError`、真实任务数据、响应歧义或无法确认实例归属/隔离，则不下发 `cancel` 并记录原因（保持未实证、零写入），其他项照常推进。**R6：已观察、未获可归一缺失码**——哨兵 get/logs 均 HTTP 200 `InternalError` 透传 exit 2，无可证实任务级缺失码，哨兵 cancel 零写入；缺失码归一仍无依据（不判定为通过）。

`abt-live-pagesize-over-max`（`PageSize>100` 服务端行为观察）按 2026-12-23 历史范围调整放弃，不再追加、修复或续派；CLI 客户端上限 100 的拒绝保持现状（已 live 实证，零云调用）。

拟议验收变更（R5 提议，**待维护者审定**；未获批准前原五项标准保持原样、R6 未通过项据实保留，不以新断言冒充旧标准通过）：

- 拟议 2'（logs 分页，按 `remaining` 显式语义）：两页均 `--limit 2`、任务 ≥3 行；断言 `logs[].line_number`/`message`、`pagination.page`/`limit`/`returned` 与请求及实际返回一致、`total` 与 `TotalCount` 原值一致（自偏移起剩余行数）；`has_more`/`next_page` 按 `remaining` 口径（已返回全部剩余行时 false/无 `next_page`；若按 `PageSize` 截断则 `returned < total` 为真、`next_page=page+1`，并用下一页验证不漏行）；原始 call 核对 `Page`/`PageSize` 原样映射。兼容性：仅本操作显式声明 `remaining`，其他资源页码/token 分页逐字不变；属验收标准变更。
- 拟议 3'（活动态取消）：等待契约终态集合含 `CANCELED`（R4 已纳入）；取消后 exit 0、回读 `CANCELED` 且 `end_time` 落定（毫秒原值），再次 `get` 一致；契约外未知状态仍超时 exit 3 并保留实际回读。
- 拟议 4'（终态取消，**分别验证**）：(a) **服务端受理但状态未变**——断言 exit 0、无拒绝码、回读状态保持 `SUCCESS`、加速制品完好；(b) **真实拒绝**——仅当服务端实际返回非成功业务码时断言 exit 2、透传原始 code/message/request_id 且状态不变；不臆造状态冲突码，也不把 (a) 当作 (b) 通过。兼容性：CLI 不做客户端状态预检、服务端裁定原样透传；验收标准变更需维护者审定。
- 拟议 5'（absence）：维持 `InternalError` 不归一 `NotFound`、哨兵 cancel 零写入；仅经证实的任务级缺失码才可继续。
- 拟议变更的兼容性与验收影响随本设计送审；**本设计获批即视为维护者对上述验收变更的审定**，未获批前不改变原通过标准。

live 前置与预算边界：

- 授权执行端、可信 STS 身份 pin、明确地域（私有配置中的 region profile）。
- 前置来源二选一：
  - 方案 A（零新增付费资源）：维护者提供的企业版标准版或高级版实例与专用测试任务——至少一个**终态任务**（`SUCCESS` 或 `FAILED`，含至少 3 行日志，用于详情、日志与终态不可取消验证）与至少一个**取消时仍处活动态的专用任务**（`PENDING`/`BUILDING`，用于取消与回读验证）——连同 `InstanceId`、地域、任务归属与清理边界；所属实例只读 lookup，不创建、不删除、不变配。
  - 方案 B（须维护者另行授权预算）：本轮自建运行专属标准版或高级版实例、运行专属仓库、测试镜像与加速规则并经推送触发转换；`BuildTaskId` 由授权操作员经专用控制台读取并私有交接（R6 已证实可行，公开 API 仍无法枚举），每轮须由维护者安排取号交接与窗口协调。先核实交付路径与清理能力（实例退订回读、默认 OSS 桶归属核验与残留处置），付费前核实最新报价与授权额度；未获预算授权不购买。2026-12-31 的一轮自建授权（北京高级版）已由 R6 消耗，再购须另行授权。
- cancel 类探针（第 3、4 项及第 5 项的 `cancel`）均为写操作，只能在对应范围的明确授权下执行；未获授权时保持未结并继续其他只读项。
- 轮次与分类（截至 2026-12-31，按原实际尝试 ID 去重，不因续办/重基/转阶段重置）：`get` 已用 3/3、`logs` 已用 3/3、`cancel` 已用 2/3（原单 R1 基础版/经济版 absence 探针各 1 轮；R4 live 高级版哨兵 get/logs 各 1 轮，cancel 零写入未消耗；R6 live 单轮 get/logs/cancel 各 1 轮，活动态与终态取消同轮计 1）。每操作上限 3 轮：**get/logs 轮次已耗尽**，cancel 余 1；任何新增 live 派发须按维护者最新决定另行确认（2026-12-31 决定：本轮仅离线修复与回归，不重跑实测）。仅身份、前置可用性、归属与基线的纯只读核查记 preflight；仅确认清理结果的纯只读回读记 cleanupReadback；实际派发并用于验证功能的调用（含必要依赖与失败尝试）记 live；写入、付费与有副作用调用不得归入只读。
- 设计批准不增加 live、预算、权限或清理授权；需要额外授权时按最终候选汇总已用轮次、证据缺口、最小操作、费用与清理范围，一次性提请维护者决定。
- 验证过程不配置或修改 ACR 事件通知规则及配对的 EventBridge 规则（事件模板仅用于核对 `BuildTaskId` 不可得）。

购买前检查（R4 按 2026-12-31 维护者决定更新，方案 B 下单前逐项核实，任一未证实即停止相关付费动作，禁止重购）：

1. **身份/地域/预算**：授权执行端、可信 STS 身份 pin、私有配置明确地域；核对本次或可适用的常设付费授权、最新报价、单次与累计授权余额、并发占用与期限。2026-12-31 决定的一轮自建授权（北京高级版 1 个 1 个月不续费，实例 ≤957.35 CNY + OSS/流量 ≤50 CNY）**已由 R6 消耗**；再购或再实测须维护者另行授权，下单前在私有运行记录脱敏留存授权来源、范围、上限与余量。
2. **真实 `BuildTaskId` 来源与交接**：公开 API/CLI/事件模板仍无 create/list/trigger（固定元数据 127 操作 + `aliyun cr --help-all` 双侧复核）；**R6 已证实控制台读取 + 授权操作员私有交接可行**（维护者 2026-12-31 决定允许，不再要求仅 CLI 取号或单一稳定 `/32`）。每轮 live 须由维护者安排操作员在窗口内取号，经私有渠道交接终态与活动态两个任务 ID；交接载体为私有文件（0700 目录），执行端先只读 `get` 核验后再使用；不公开账号、凭据、链接或真实任务 ID。控制台与唯一执行者未就绪前不下单、不开网。
3. **获取后先 `get` 核验**：拿到任务 ID 后先只读 `get` 核验本轮专属实例、仓库、标签、时间窗与状态（终态 `SUCCESS`/`FAILED` 或活动态 `PENDING`/`BUILDING`）与本轮运行标签及归属声明一致，再进入对应验收；不符即停止该项并记录。
4. **网络出口与 ACL 窗口**：按 2026-12-31 决定，推送窗口可临时允许执行端实际出口所属最小可用 CIDR（授权上限 `/8`，优先出口所属 `/24` 或更窄）；单窗口 ≤5 分钟，预先验证独立超时撤销（守护进程在父进程中断后仍按持久化 deadline 撤销），推送结束/失败/中断/超时立即撤销本轮新增项并回读确认消失（保留基线与平台注入条目，只撤本轮精确 CIDR，不因一次过早空回读误判）；等待取号交接期间不占 ACL 窗口；不关闭 ACL、不动共享实例/Chart/无关规则。**区分已证实的撤销结果与待验证的自动触发**：R6 已证实三个窗口的撤销与回读结果，但暂停到人工发信号约 20 秒，自动触发未被 R6 证实；离线验证暂停/上传完成/成功/失败/中断时的直接信号（守护兜底与回读保留），离线通过不等于 live 已证实。
5. **清理与退款可行性**：实例退订回读（`INSTANCE_NOT_EXIST` + `QueryAvailableInstances` 空）、默认 OSS 桶归属证据链核验与残留处置、退款逐笔对账（Refund/Paid/InstanceIDs）；清理 journal 本轮专属，中断后只对账不重放。
6. **新 live 轮次独立授权**：按原流程核实身份、地域、预算、授权与清理方案；不沿用旧轮次（原单 R1 探针轮、R4 自建 live 轮与 R6 单轮已消耗，运行标识与原始证据留在私有记录）、不重放清理、不操作其他资源。本阶段（issue_plan）仅离线修正与回归，不派发任何云调用；后续 implement/offline 阶段同样仅离线（2026-12-31 决定：不重跑实测）。

R1 live 观察（2026-12-21，仅 `Enterprise_Basic` / `Enterprise_Economy` 规格，不作为受支持规格契约）：

- 不存在 `BuildTaskId` 时 `get` / `logs` / `cancel` 均返回 HTTP 200 `Code=InternalError`，CLI 透传 `CloudAPIError`（exit 2）；同实例 `GetArtifactBuildRule` 返回 `BUILD_RULE_NOT_EXIST`，不存在的 `InstanceId` 返回 `AUTHENTICATION_FAILED`。该观察不能外推到标准版/高级版，absence 码仍以受支持规格实测为准。
- `logs --limit 101` 客户端拒绝 `InvalidLimit`（exit 1），无云调用。
- 受保护实例清单前后一致（零变更），未创建任何云资源。

R4 live 观察（2026-12-25，自建 `Enterprise_Advanced` 实例，运行标识与原始证据留存执行端私有记录）：

- 高级版实例上哨兵 `BuildTaskId` 的 `get`/`logs` 均返回 HTTP 200 `Code=InternalError`，CLI 透传 `CloudAPIError`（exit 2），与基础版/经济版一致——受支持规格上仍无可证实的任务级缺失码，哨兵 cancel 按门禁跳过（零写入）。
- 终态/活动态真实 `BuildTaskId` 仅控制台可读且未交付，terminal-get / logs-pagination / cancel-active / cancel-terminal 据实记 `not_exercised`；大层推送（活动态窗口）因旋转 NAT 单 `/32` 不可承载多连接推送，按维护者网络边界意见停止，未放宽 ACL。
- 本轮零 cancel 写入；自建资源逆序清理完成（实例退订回读 `INSTANCE_NOT_EXIST`、默认桶归属链核验后逐版本清理并删除回读 `NoSuchBucket`），退款逐笔对账（净实例敞口约 1.29 CNY，OSS 按量另计）；无关资源未触碰。
- 该轮已消耗 get/logs 各 1 轮（见轮次台账）；历史证据不代替本轮门禁，五项原验收继续保留。

R6 live 观察（2026-12-31，自建北京高级版实例，单轮授权实测；运行标识与原始证据留存执行端私有记录）：

- 五项原验收的逐项 R6 结果见「live 验证项（原标准）」：terminal-get 通过；logs-pagination（R253-R6-F2）、cancel-active（R253-R6-F1）、cancel-terminal 未通过（cancel-terminal 为「真实观察已取得，原拒绝断言未通过」）；absence 已观察、未获可归一缺失码（哨兵 cancel 零写入）。
- 时间戳与类型：`start_time`/`end_time` 回读为 13 位毫秒整数（官方声明 UNIX 秒，以实测为准）；目标制品 `ArtifactType` 观察为 `ACCELERATED_IMAGE`（官方枚举仅列 `IMAGE`），CLI 原样透传。
- 预算与清理：购 957.35 CNY、退 -956.06 CNY、净实例敞口 1.29 CNY（OSS 按量另计）；自建资源逆序清理闭环（实例退订回读 `INSTANCE_NOT_EXIST`、默认桶归属链核验后清理并删除回读，本轮残留分片上传已中止并回读），journal 全配对、无在途副作用；3 个 ACL 窗口均为出口所属 `/24`、≤5 分钟，全部撤销并经重复回读确认，基线与平台注入条目零变更（**撤销结果已证实**；暂停到人工发信约 20 秒，**自动触发未由 R6 证实**，改列离线验证项）。
- 轮次：本轮 get/logs/cancel 各消耗 1 轮（台账见「轮次与分类」）；原验收未通过项据实保留，不以离线断言冒充 live-pass。

清理：任务无删除 API，取消后回读离开活动态即完成，其余任务按自然终态；方案 A 不创建/删除实例、仓库、规则或镜像，不修改共享资源；方案 B 的运行专属实例按退订契约同轮退订并回读确认（加速规则无删除 API，随实例退订一并不可达），默认 OSS 桶按归属证据链核验、清理或保留上报；未授权删除的共享资产保留并报告；运行日志记录本轮使用的任务 ID 与实例 ID 作为审计。本轮设计批准不新增清理授权，任何清理须以明确授权范围与归属证据为准。

门禁：先 `make -C e2e lint`；public runner `--ecctl-bin e2e/bin/ecctl-public --surface public`；离线检查整个匹配能力面并拒绝无效条目；live 只跑变更操作（`get`/`logs`/`cancel`）及必要依赖，逐项 `live-pass`、无新增 `offline`/invalid、清理已确认。每个变更操作 live 轮次上限 3（复现、一次诊断、最终公开验证）。

## 待 live 实证的契约边界

- 取消后服务端实际返回的 `TaskStatus`：**R6 已实证为 `CANCELED`**（活动态受理、`EndTime` 落定），R4 已纳入契约终态（见修订记录 R4）；未知/空/缺失的归一规则不变（`observed:` 令牌、超时 exit 3、原值保留）。后续如需把其他新终态纳入等待目标，仍须先有契约或实测依据并修订设计重新送审，不得凭推测放宽。
- 真实 `BuildTaskId` 的取得来源：**R6 已证实授权操作员经专用控制台读取 + 私有交接可行**（维护者 2026-12-31 决定允许）；公开 OpenAPI/CLI/事件模板仍无 list/create/trigger。该来源属外部输入依赖，每轮 live 须由维护者安排操作员与窗口协调（见购买前检查第 2 项），不是 CLI 可自建前置。
- 终态取消的服务端裁定：**R6 实测受理为 no-op**（exit 0、状态不变），未观察到拒绝码；如后续遇到服务端拒绝则透传 exit 2，观察到明确状态冲突码且需归一时先登记再落地（cancel 属写操作，须先获对应范围授权）。
- `logs` 分页在更大日志量任务上的行为是否一致：R6 仅观察 39 行任务（忽略 `PageSize`、`Page` 行偏移、`TotalCount` 剩余行数）；本设计以该「剩余数 + 行偏移」语义为**假设**，按操作显式声明 `remaining`（`has_more = returned < total`），对「忽略 PageSize」与「按 PageSize 截断」两种形态均正确（后者不漏行，见 `logs` 节反例）；若观察到全局总数或其他口径，须修订声明并重新送审，不凭推测混用。
- 标准版/高级版实例上三个 API 的 absence 业务码与是否归一 `NotFound`：基础版/经济版（R1）与高级版（R4）的 get/logs 均已观察为 HTTP 200 `InternalError`，**该码不作 `NotFound`、不放行哨兵 cancel**；仍待实证的是是否存在经证实的任务级明确缺失码（cancel 探针放行前提）。
- `PageSize` 超过 100 时服务端实际行为：按 2026-12-23 历史范围调整放弃，不再列入待实证项（CLI 客户端上限 100 不依赖该行为）。

以上均以官方文档 + 版本匹配元数据为契约依据，live 观察结果单独记为观察证据，未观察到的行为不做推测性映射。

## 暂不进入主命令面的 API

- `CreateArtifactBuildRule` / `GetArtifactBuildRule`：加速镜像构建规则，属 Issue #248 `acr.repository.artifact-build-rule`。
- `CreateBuildRecordByRule` / `CreateBuildRecordByRecord` / `CancelRepoBuildRecord` / `GetRepoBuildRecord` / `GetRepoBuildRecordStatus` / `ListRepoBuildRecord` / `ListRepoBuildRecordLog` 及 `*RepoBuildRule`：镜像仓库源码构建记录族，非制品构建任务。
- 控制台触发转换、事件通知：非 OpenAPI 能力，不进入命令面；事件模板不含 `BuildTaskId`，不作为任务 ID 来源。

## 来源

- [GetArtifactBuildTask - 获取制品构建任务](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getartifactbuildtask)（请求/响应参数、状态与类型枚举、授权信息，2026-12-18 抓取核实，2026-12-22、2026-12-28 复核）
- [CancelArtifactBuildTask - 取消制品构建任务](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-cancelartifactbuildtask)（请求/响应参数、授权信息；未列可取消状态与错误码，2026-12-18 抓取核实，2026-12-22、2026-12-28 复核）
- [ListArtifactBuildTaskLog - 获取制品构建任务日志](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listartifactbuildtasklog)（Page/PageSize 必填、PageSize 上限 100、BuildTaskLogs/TotalCount、授权信息，2026-12-18 抓取核实，2026-12-22、2026-12-28 复核）
- [CreateArtifactBuildRule - 创建加速镜像构建规则](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createartifactbuildrule)（必填 `InstanceId`/`ScopeType`/`ScopeId`/`ArtifactType`，响应仅 `BuildRuleId`/`Code`/`IsSuccess`/`RequestId`；仅标准版/高级版可创建，金融云/政务云不支持；2026-12-28 抓取核实）
- [GetArtifactBuildRule - 获取制品构建规则](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getartifactbuildrule)（响应为规则对象，含 `BuildRuleId`，不含任务 ID；2026-12-28 抓取核实）
- [容器镜像服务 API 目录](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-overview)（「制品构建」分类仅 5 个 API，无任务 list/create，2026-12-18 抓取核实，2026-12-22、2026-12-28 复核）
- [容器镜像服务 cr CLI 命令参考](https://help.aliyun.com/zh/cli/cr-cli-reference)（「制品构建」分类仅 5 个 API；访问凭证管理含 `GetAuthorizationToken` / `ResetLoginPassword`，2026-12-22 抓取核实，2026-12-28 复核）
- [按需加载容器镜像](https://help.aliyun.com/zh/acr/user-guide/load-resources-of-a-container-image-on-demand)（加速触发链路、实例规格与地域限制、存量镜像手动触发，2026-12-18 抓取核实，2026-12-22、2026-12-28 复核）
- [在企业版实例上构建镜像](https://help.aliyun.com/zh/acr/user-guide/build-images-on-container-registry-enterprise-edition-instances)（镜像加速仅标准版/高级版、控制台取消与日志入口，2026-12-18 抓取核实，2026-12-22 复核）
- [事件通知模板](https://help.aliyun.com/zh/acr/user-guide/modify-an-event-notification-template)（`cr:Artifact:BuildCompleted` 字段全文不含 `BuildTaskId`，2026-12-18 抓取核实，2026-12-22、2026-12-28 复核）
- 固定元数据批次 `aeefa2238d97887bc998f6f446633e61ac87eeef`（R1，2026-12-18）、`0ad5159c3f0438bd776df27582e6c70335f1cf9c`（R2/R3，2026-12-22 / 2026-12-28）与 `411170813a1165211199a35ae72fde998bc4e335`（R4，2026-12-31，main `b55545ce` 锁定）：`cr/2018-12-01` 全部 127 个操作、三个目标 API 参数必填性与官方文档一致，三个目标 API 定义跨批次逐字节一致（离线逐文件 sha256 比对）；`aliyun cr --help-all`（CLI 3.5.4，API 版本 2018-12-01）逐项核对一致
- 既有先例：`docs/design/ack/task.md`（cancel 由服务端裁定、不做客户端拦截）、`specs/ack/operation-plan.yaml`（cancel binding + 回读）、`docs/design/sandbox/sandbox.md` / `template.md`（日志独立 action）、`docs/design/acr/repository-release.md`（ACR 设计结构与 absence 码 live 实证边界）