# acr artifact-build-task

资源：加速镜像构建任务（容器镜像服务 ACR 企业版实例内的制品构建任务）

优先级：P2

别名：`abt`（`BuildTaskId` 无稳定 ID 前缀，官方示例为 `i2a-1yu****` / `i2ei-12****`，按资源名首字母缩写设产品内别名；schema、自省与文档索引仍用 canonical `artifact-build-task`）

规范资源 ID：`acr.artifact-build-task`（acr 产品下的顶层资源，非嵌套资源；spec 文件 `specs/acr/artifact-build-task.yaml`，无 `parent`，实例以 `--instance` 引用）

修订记录：
- R1（2026-12-18）：首版设计。按 Issue #253 覆盖任务详情查询、日志分页查询与有条件取消；明确 `BuildTaskId` 来源限制、取消适用状态、回读与错误语义、E2E 专用测试任务前置与清理边界。

API 产品码：`cr`；API 版本：`2018-12-01`；风格：RPC（query 参数，HTTP|HTTPS）。固定元数据批次 `aeefa2238d97887bc998f6f446633e61ac87eeef`（Issue #277 / PR #281 已合入 main）已含 `GetArtifactBuildTask`、`CancelArtifactBuildTask`、`ListArtifactBuildTaskLog`，本资源不依赖新元数据批次。实施 base 为最新 `origin/main`（`b4d17f2`）。

kind：`regional`；identity.field：`build_task_id`；output_root：one=`build_task`、many=`build_tasks`。

本文件只描述 `ecctl acr artifact-build-task` 的 interface 级命令设计：每个操作命令对应哪些 ACR API，不展开完整 flag、参数结构和输出结构；最终字段名和参数细节在资源 spec（`specs/acr/artifact-build-task.yaml`）中定义。

## 设计目标与范围

覆盖已有加速镜像构建任务的查询与控制：`get`（任务详情）、`logs`（构建日志分页查询）、`cancel`（有条件取消）。任务是实例内由加速镜像构建链路产生的执行对象，本资源不创建、不删除任务，也不触发构建。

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
- 加速镜像构建规则 CRUD（`CreateArtifactBuildRule` / `GetArtifactBuildRule`）属关联 Issue #248 `acr.repository.artifact-build-rule`，非本资源硬依赖，不在本资源范围。
- 镜像仓库构建记录族（`CreateBuildRecordByRule` / `CancelRepoBuildRecord` / `ListRepoBuildRecordLog` 等）是 Dockerfile 构建记录，与制品（加速镜像）构建任务不同 API 族，不在本资源范围。

## 任务 ID 来源与触发链路

`BuildTaskId` 的来源是本资源的关键契约边界，已逐项核对：

- 官方「按需加载容器镜像」指南：仓库配置加速后，后续推送镜像会自动触发镜像转换任务；存量镜像需手动触发转换（文档描述为控制台操作）。完整模式要求企业版标准版或高级版，仅索引模式支持基础版；金融云/政务云地域不支持按需加载/加速镜像转换。
- 官方「企业版实例构建镜像」指南：镜像加速仅支持标准版和高级版实例；控制台构建页面可对目标构建任务执行「取消」与「日志」。
- 事件通知模板 `cr:Artifact:BuildCompleted` 的字段为 `RegionId`、`InstanceId`、`InstanceName`、`RepoBuildType`、`RepoId`、`RepoName`、`RepoNamespaceName`、`Tag`、`ImageUpdate`，**不含 `BuildTaskId`**（已核对全文）。
- 元数据检索确认 `cr/2018-12-01` 中仅上述三个 API 携带 `BuildTaskId`，无任务列表/创建/触发 API。

结论：`BuildTaskId` 只能来自控制台、授权方提供的专用测试任务或其他外部通知，CLI 不提供枚举或创建路径。因此 `get` / `logs` / `cancel` 均要求调用方显式提供 `InstanceId + BuildTaskId`；E2E 依赖维护者授权的专用测试任务（见「验证与验收」），这是外部测试源依赖，不是 CLI 可自建前置。

## 资源身份与键归一

完整自然键 = `InstanceId + BuildTaskId`。`GetArtifactBuildTask` 响应回显 `BuildTaskId`，不回显 `InstanceId`；`InstanceId` 是查询上下文，输出不伪造。

输出字段（snake_case，映射 `GetArtifactBuildTask` 响应）：`id` 与 `build_task_id`（均取 `BuildTaskId`）、`status`（`TaskStatus`）、`artifact_build_type`、`priority`、`start_time` / `end_time`（UNIX 秒）、`source_artifact`、`target_artifact`、`artifact_compression`、`instructions`（官方保留字段列表，元素应为空，空值按输出规则省略）。嵌套对象保持厂商语义并转 snake_case：`source_artifact` / `target_artifact` 含 `repo_id`、`version`、`artifact_type`、`size`（Byte）、`layer_count`；`artifact_compression` 含 `start_layer_digest`、`squash_keep_layers`、`platform`。

`TaskStatus` 官方枚举：`PENDING`（调度中）、`BUILDING`（制作中）、`SUCCESS`（制作成功）、`FAILED`（制作失败）。`ArtifactBuildType` 官方枚举：`IMAGE_TO_ACCELERATED_IMAGE`、`IMAGE_TO_ECI_ACCELERATED_IMAGE`。`SourceArtifact.ArtifactType` / `TargetArtifact.ArtifactType` 目前仅 `IMAGE`；`TargetArtifact.RepoId` 须与源仓库一致。

## `ecctl acr artifact-build-task get`

调用 API：[GetArtifactBuildTask](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getartifactbuildtask)。

请求参数（全部必填）：`InstanceId`、`BuildTaskId`。响应含 `BuildTaskId`、`TaskStatus`、`ArtifactBuildType`、`Priority`、`StartTime`、`EndTime`、`SourceArtifact`、`TargetArtifact`、`ArtifactCompression`、`Instructions`、`Code`、`IsSuccess`、`RequestId`。

只读查询，单资源视图输出到 `build_task`。不提供 `--with-logs`：日志是独立分页 API（`Page`/`PageSize` 必填），把分页控制混入 `get` 会破坏单资源详情语义，日志用独立 `logs` 动作表达（参照 `sandbox logs` / `sandbox template build-logs` 先例）。`get` 不内置 watch/follow，持续观察由调用方轮询。

## `ecctl acr artifact-build-task logs`

调用 API：[ListArtifactBuildTaskLog](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listartifactbuildtasklog)。

请求参数（官方文档与元数据均标必填）：`InstanceId`、`BuildTaskId`、`Page`、`PageSize`。`PageSize` 官方上限 100，超过 100 时服务端报参数错误或以 100 为实际上限。响应含 `BuildTaskLogs[]`（`LineNumber`、`Message`）、`TotalCount`、`Code`、`IsSuccess`、`RequestId`。

分页：API 仅支持 `Page`/`PageSize`，无 token 分页 → 暴露 `--page` / `--limit`（映射 `Page` / `PageSize`），不暴露 `--next-token`；`--limit` 默认 100、客户端 max 100（超限 exit 1），`--page` 默认 1；两个参数始终下发以满足必填契约。输出 `pagination.page`，有下一页时 `pagination.next_page`；`TotalCount` 为官方定义的日志总条目，输出顶层 `total`。

输出：`logs[]`，每项 `line_number`（`LineNumber`）、`message`（`Message`）；不泄漏 PascalCase 包装层。日志为空时输出空数组，不伪造行号。

## `ecctl acr artifact-build-task cancel`

调用 API：

- [CancelArtifactBuildTask](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-cancelartifactbuildtask)：取消制品构建任务。请求参数（全部必填）`InstanceId`、`BuildTaskId`；响应仅 `Code`、`IsSuccess`、`RequestId`，无资源视图。
- [GetArtifactBuildTask](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getartifactbuildtask)：取消后回读任务状态。

取消适用状态（契约声明 + live 实证边界）：按官方状态枚举，活动态 `PENDING` / `BUILDING` 为预期可取消状态，终态 `SUCCESS` / `FAILED` 预期不可取消。官方文档未列明可取消状态与具体错误码，因此该适用状态是文档化预期而非已证实契约，live 阶段分别用终态任务与可取消任务实证并记录观察结果。

客户端不做状态拦截：与 `ack task cancel` 先例一致，是否允许取消由服务端按任务状态裁定，CLI 不在调用前按 `TaskStatus` 做客户端预检或拒绝，服务端错误原样透传（原始 code/message/request_id 进入 `actions[]`）。理由：状态预检与取消是两次独立调用，存在竞态窗口，且会引入未证实的客户端状态门禁；本资源不新增 `--force`（取消不是删除，无级联依赖）。

回读（同步默认）：`CancelArtifactBuildTask` 成功后经 `GetArtifactBuildTask` 回读，等待任务离开活动态（`PENDING` / `BUILDING`）并输出最新 `build_task` 视图与 `actions[]`。官方枚举未定义 `CANCELED` 状态，取消后的实际终态未文档化，waiter 目标状态按 live 首轮实测落地（例如若实测取消后进入 `FAILED`，则以该实测值为 target 并把 `PENDING`/`BUILDING` 声明为 pending；若实测存在独立取消态则按实测值配置），实证前不硬编码未文档化状态、不臆测状态名。`--no-wait` 跳过等待并回读一次；`--timeout` 覆盖 waiter 超时，等待超时 exit 3。取消成功不代表构建成功，输出如实反映回读到的 `status`，不伪造 `cancelled` 字段。

## 错误与退出码

- 原始 OpenAPI 错误默认透传，`actions[].code` / `message` / `request_id` 保留原始信息；退出码沿用 0/1/2/3/4。
- `cr/2018-12-01` 大量错误以 HTTP 200 + 业务码返回（既有 ACR 实证）。`Code != success` 或 `IsSuccess=false` 视为调用失败；通用 caller 归一为 `CloudAPIError`（exit 2）。
- 不存在 `BuildTaskId` / `InstanceId` 的 absence 业务码官方未文档化（三个 API 的错误码章节均只指向错误中心）。live 首轮实测后，按既有 per-product 模式（参考 `pkg/aliyun/acr_custom_domain.go` / `acr_repository.go`）对明确观察到的 not-found 类业务码做显式 `NotFound` 归一（exit 4），未观察到的业务码不做推测性映射。该归一属 Exception 转译，实施时在 `docs/design/cli-design-rules.md` 第 7 节登记并随候选人工 review。
- 终态任务取消被服务端拒绝时透传服务端错误（exit 2），不臆测状态类错误码；若 live 观察到明确的状态冲突码且需归一，按同上流程登记后再落地。
- `--limit > 100` 由 spec controls 客户端拒绝（exit 1），避免依赖服务端「报错或截断」的不确定行为。

## RAM 授权

逐 API 对照官方「授权信息」表核实：

| API | 权限点 | 访问级别 | 必选资源类型 | 资源 ARN |
| --- | --- | --- | --- | --- |
| GetArtifactBuildTask | `cr:GetArtifactBuildTask` | get | Instance | `acs:cr:{#regionId}:{#accountId}:instance/{#instanceId}` |
| ListArtifactBuildTaskLog | `cr:ListArtifactBuildTaskLog` | get | Instance | `acs:cr:{#regionId}:{#accountId}:instance/{#InstanceId}` |
| CancelArtifactBuildTask | `cr:CancelArtifactBuildTask` | delete | Instance | `acs:cr:{#regionId}:{#accountId}:instance/{#instanceid}` |

三个 API 均无关联操作与条件关键字。Cancel 的官方 ARN 占位符为小写 `instanceid`，按官方原文记录，实施以实例级 ARN 授权。

## 权限与计费前提

任务查询、日志查询与取消本身不产生新计费；付费前置是企业版实例本身。加速镜像制作（完整模式）要求标准版或高级版实例，基础版仅支持仅索引模式；金融云/政务云地域不支持。本资源不创建实例、不创建构建规则、不推送镜像，不引入新的付费资源；专用测试任务及其所属实例的规格、地域与可用性由授权方确认，属 live 预检输入。

## 兼容性

纯新增资源：不改动既有 acr instance/namespace/repository/chart/rule/endpoint 等命令、spec 与输出，不改动既有 API 转译条目。共享文件只做增量：

- `specs/acr/product.yaml`：resources 列表追加 `artifact-build-task`。
- `pkg/spec/catalog_generated.go`：`make generate` 重新生成，只含本资源增量。
- `e2e/coverage.yaml`、文档索引（`website/docs/reference/*`）：只追加本资源条目。
- `drift-baseline.json`：只为新增 binding/probe（GetArtifactBuildTask、ListArtifactBuildTaskLog、CancelArtifactBuildTask）增量插入条目，不全量重建。

用户可见文案全部走 spec localized text / `pkg/i18n`；断言精确文本的测试显式 `--lang en`。

## 验证与验收

离线：spec lint、`make generate` 生成物核对、fake-caller 单测覆盖三个 API 的请求参数映射（`InstanceId`/`BuildTaskId`/`Page`/`PageSize`）、`get` 字段与嵌套对象映射、`logs` 分页与 `total`、cancel 的 `actions[]` 与回读视图、`--limit` 上限客户端拒绝、以及 live 实证后落地的业务码归一。

live 前置（外部授权输入，非 CLI 可自建）：

- 授权执行端与可信 STS 身份 pin、明确地域（私有配置中的 region profile）。
- 维护者授权的专用测试任务：至少一个**终态任务**（`SUCCESS` 或 `FAILED`，用于详情与日志查询、以及终态不可取消验证）与至少一个**可取消任务**（`PENDING`/`BUILDING`，用于取消验证），连同所属 `InstanceId`、地域、任务归属与清理边界。
- 所属实例为只读 lookup，不创建、不删除、不变配；预算为零新增付费资源（查询/取消不计费）。
- 若授权方无法提供两类专用任务或实例授权，live 阶段按人工 Gate 交维护者，不伪造验收、不静默跳过。

用例：`e2e/cases/acr/artifact-build-task.yaml`（coverage 资源键 `acr/artifact-build-task`，operations `get` / `logs` / `cancel`），断言逐项对应验收：

1. 终态任务详情：`get <terminal-task> --instance <cri-id>` 返回 `build_task.id` / `build_task_id` 与请求一致，`status` 为该任务实际终态，`artifact_build_type`、`source_artifact` / `target_artifact` / `artifact_compression` 字段映射正确，无 PascalCase 泄漏。
2. 日志分页：`logs <terminal-task> --page 1 --limit 2` 返回 `logs[].line_number` / `message`、`pagination.page=1`，有下一页时 `pagination.next_page=2`，`total` 与 `TotalCount` 一致；`--page 2` 返回后续行；原始 call 核对 `Page`/`PageSize` 映射；`--limit 101` 客户端拒绝 exit 1。
3. 可取消任务取消：取消前 `get` 确认 `status` 为 `PENDING`/`BUILDING`；`cancel` 返回 `actions[]`（含 CancelArtifactBuildTask 的 request_id）与回读后的 `build_task` 视图，任务离开活动态；再次 `get` 状态一致。取消后的实际终态按观察记录写入用例注释与覆盖记录。
4. 终态任务不可取消：对终态任务 `cancel`，断言服务端拒绝且任务状态不变，原始错误在 `actions[]`（退出码按实测落地）。
5. 不存在任务：`get` 不存在的 `BuildTaskId`，记录实际业务码；若实测为 not-found 类则按设计归一 `NotFound`（exit 4）并断言，否则只断言透传行为。

清理：任务无删除 API，取消后回读确认离开活动态即完成；不创建/删除实例、仓库、规则或镜像，不修改共享资源；运行日志记录本轮使用的任务 ID 与实例 ID 作为审计。无本轮新建云资源需要清理。

门禁：先 `make -C e2e lint`；public runner `--ecctl-bin e2e/bin/ecctl-public --surface public`；离线检查整个匹配能力面并拒绝无效条目；live 只跑变更操作（`get`/`logs`/`cancel`）及必要依赖，逐项 `live-pass`、无新增 `offline`/invalid、清理已确认。每个变更操作 live 轮次上限 3（复现、一次诊断、最终公开验证）。

## 待 live 实证的契约边界

- 取消后的实际 `TaskStatus`（官方枚举无 `CANCELED`）与 waiter target。
- 可取消状态集合与终态取消的服务端错误码。
- 三个 API 的 absence 业务码（不存在任务/实例）与是否归一 `NotFound`。
- `PageSize` 超过 100 时服务端实际行为（CLI 已客户端上限 100，不依赖该行为）。

以上均以官方文档 + 版本匹配元数据为契约依据，live 观察结果单独记为观察证据，未观察到的行为不做推测性映射。

## 暂不进入主命令面的 API

- `CreateArtifactBuildRule` / `GetArtifactBuildRule`：加速镜像构建规则，属 Issue #248 `acr.repository.artifact-build-rule`。
- `CreateBuildRecordByRule` / `CreateBuildRecordByRecord` / `CancelRepoBuildRecord` / `ListRepoBuildRecordLog` / `*RepoBuildRule`：镜像仓库构建记录族，非制品构建任务。
- 控制台触发转换、事件通知：非 OpenAPI 能力，不进入命令面；事件模板不含 `BuildTaskId`，不作为任务 ID 来源。

## 来源

- [GetArtifactBuildTask - 获取制品构建任务](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getartifactbuildtask)（请求/响应参数、状态与类型枚举、授权信息，2026-12-18 抓取核实）
- [CancelArtifactBuildTask - 取消制品构建任务](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-cancelartifactbuildtask)（请求/响应参数、授权信息；未列可取消状态与错误码，2026-12-18 抓取核实）
- [ListArtifactBuildTaskLog - 获取制品构建任务日志](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listartifactbuildtasklog)（Page/PageSize 必填、PageSize 上限 100、BuildTaskLogs/TotalCount、授权信息，2026-12-18 抓取核实）
- [容器镜像服务 API 目录](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-overview)（「制品构建」分类仅 5 个 API，无任务 list/create，2026-12-18 抓取核实）
- [按需加载容器镜像](https://help.aliyun.com/zh/acr/user-guide/load-resources-of-a-container-image-on-demand)（加速触发链路、实例规格与地域限制、存量镜像手动触发，2026-12-18 抓取核实）
- [在企业版实例上构建镜像](https://help.aliyun.com/zh/acr/user-guide/build-images-on-container-registry-enterprise-edition-instances)（镜像加速仅标准版/高级版、控制台取消与日志入口，2026-12-18 抓取核实）
- [事件通知模板](https://help.aliyun.com/zh/acr/user-guide/modify-an-event-notification-template)（`cr:Artifact:BuildCompleted` 字段不含 BuildTaskId，2026-12-18 抓取核实）
- 固定元数据批次 `aeefa2238d97887bc998f6f446633e61ac87eeef`（`cr/2018-12-01`，三个目标 API 参数必填性与官方文档一致，2026-12-18 本地复核）
- 既有先例：`docs/design/ack/task.md`（cancel 由服务端裁定、不做客户端拦截）、`specs/ack/operation-plan.yaml`（cancel binding + 回读）、`docs/design/sandbox/sandbox.md` / `template.md`（日志独立 action）、`docs/design/acr/repository-release.md`（ACR 设计结构与 absence 码 live 实证边界）