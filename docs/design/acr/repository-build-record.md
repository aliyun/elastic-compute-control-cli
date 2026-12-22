# acr repository build-record

资源：ACR 企业版镜像构建记录（镜像构建执行对象）。按企业版实例、镜像仓库与 BuildRecordId 管理一次镜像构建执行：按构建规则触发、按已有记录重跑、详情、状态、列表、取消与构建日志查询。

优先级：P1（ACR 扩展，承接 #147 ACR 产品、关联 #243 `acr.rule` 构建规则；本资源是 #243 设计「暂不进入主命令面的 API」中「构建记录与触发执行」的独立交付）。

canonical ID：`acr.repository.build-record`（父资源 `acr.repository`，嵌套资源，命令路径保留完整 `ecctl acr repository build-record <action>`，schema ID 为 `acr.repository.build-record`，不得压平为 `acr.build-record`）。嵌套先例：`specs/acr/repository-release.yaml`（`acr.repository.release`）。

别名：`br`（build-record 首字母缩写；BuildRecordId 为 UUID 形态、无稳定 ID 前缀，故按资源名缩写设别名）。别名仅作输入捷径，schema、自省与文档索引仍用 canonical 名。

API 产品码：`cr`；API 版本：`2018-12-01`；风格：RPC（query 参数，HTTP|HTTPS，GET|POST）。固定元数据锁 `aliyun/aliyun-openapi-meta@0ad5159c3f0438bd776df27582e6c70335f1cf9c`（`internal/openapimeta/manifest.json`，当前 origin/main）已含 `cr/2018-12-01`，本资源 7 个目标 API 全部在锁内，参数级必填性已逐项与官方帮助文档核对一致（见「来源」）。

kind：`regional`；identity.field：`id`；identity.prefix 不写死（live 实测 BuildRecordId 为调用方 RequestId 字符串形态，如 `01A2892C-B972-5CC9-B172-0D25543A506F`，无稳定前缀；`CreateBuildRecordByRecord` 文档示例 `crbr-…` 与构建规则前缀混淆，按实测口径处理，不做前缀校验）；output_root：one=`build_record`、many=`build_records`。

本文件描述 `ecctl acr repository build-record` 的 interface 级命令设计：每个操作对应哪些 ACR API、参数契约、条件必填、分页与输出归一、等待与错误归一。最终字段名与参数细节在资源 spec（`specs/acr/repository-build-record.yaml`，`parent: repository`、`resource: build-record`）中定义；实现时同步在父资源设计 `docs/design/acr/repository.md` 增补本资源各操作章节（供 spec lint 核对），并生成中文资源参考文档。

## 设计目标与范围

覆盖 Issue #251 验收的 7 个 API，收敛为 5 个 CLI 操作：

| CLI 操作 | 触发 API | 说明 |
| --- | --- | --- |
| `create --rule <crbr-id>` | CreateBuildRecordByRule | 按构建规则触发一次构建 |
| `create --from-record <build-record-id>` | CreateBuildRecordByRecord | 按已有构建记录重跑 |
| `get <build-record-id>` | GetRepoBuildRecord | 详情（默认）；`--with-status` 附加 GetRepoBuildRecordStatus |
| `list` | ListRepoBuildRecord | 仓库内构建记录列表（页码分页） |
| `cancel <build-record-id>` | CancelRepoBuildRecord | 取消运行中的构建 |
| `logs <build-record-id>` | ListRepoBuildRecordLog | 构建日志查询（Offset 行偏移分页） |

- 构建记录是执行对象，无 Update/Delete API：不设 `update`/`delete` 操作；取消用 `cancel`（Action 词表「取消任务/执行对象」），日志用资源专属 `logs`（用户一等查询动作，先例 `sandbox logs`；不泄漏 OpenAPI 名）。
- 状态查询不单独成 `status` action：详情默认走主详情 API GetRepoBuildRecord，权威构建状态经 `get --with-status` 显式开启（GetRepoBuildRecordStatus），并被 create/cancel 的终态 waiter 内部复用。
- 两个 create API 用互斥 flag 选择，不拆 `create-by-rule`/`rerun` 等 API 形态命令。

## 资源身份与定位

| 参数 | 字段 | 必填范围 | 说明 |
| --- | --- | --- | --- |
| `--instance` | InstanceId（`cri-`） | 所有操作 | 企业版实例 ID |
| `--repository` | RepoId（`crr-`） | create/list/cancel 必填；`get --with-status` 必填；logs 可选；纯 get 不需要 | 镜像仓库 ID（只接受 RepoId，不做 namespace+name 隐式解析） |
| 位置参数 `<build-record-id>` | BuildRecordId | get/cancel/logs/create --from-record | RequestId 字符串形态（如 `01A2892C-…`），无前缀校验 |
| `--rule` | BuildRuleId（`crbr-`） | create 二选一 | 构建规则 ID（一等资源引用，用资源名 flag） |
| `--from-record` | BuildRecordId | create 二选一 | 重跑来源记录 ID |

- 定位跟随各 API 实际必填项：GetRepoBuildRecord 仅 InstanceId+BuildRecordId（无 RepoId），故纯 `get` 只必填 `--instance`，不向该 API 发送 RepoId；`--with-status` 调 GetRepoBuildRecordStatus 需 RepoId，故条件必填 `--repository`（`require_when`：`with_status` ⇒ `repository`）。
- ListRepoBuildRecordLog 的 RepoId 官方文档标「否」（元数据 `required=false`、`doc_required=true`，按文档可选处理），CLI 仅在显式提供时发送；实测省略 RepoId 的 logs 查询成功（offset 0/1 均通过）。
- create 的 `--rule` 与 `--from-record` 互斥且必居其一（hook 校验：同传或均缺 → exit 1，无云调用）。

## `ecctl acr repository build-record create`

按互斥 flag 选择 binding，共用必填 `--instance`、`--repository`：

- `--rule <crbr-id>` → [CreateBuildRecordByRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createbuildrecordbyrule)（InstanceId+RepoId+BuildRuleId 全必填）。响应 BuildRecordId 为新记录 ID（实测等于该次调用 RequestId）。
- `--from-record <build-record-id>` → [CreateBuildRecordByRecord](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createbuildrecordbyrecord)（InstanceId+RepoId+BuildRecordId 全必填）。线上响应仅含 Code/IsSuccess/RequestId，不返回 BuildRecordId（锁内元数据与官方文档声明该字段，属线上契约差异）；实测新记录 BuildRecordId 等于该次调用 RequestId，binding 取 `$.RequestId`（ListRepoBuildRecord 回读确认新记录）。

同步默认：创建后等待构建到达终态（waiter `terminal_after_create`，probe `wait_status`=GetRepoBuildRecordStatus，after hook `normalize_build_record_wait_status` 把 BuildStatus 归一为等待器视图 `status`：SUCCESS/FAILED/CANCELED → `terminal`、空值 → 空、其余转小写原值；waiter `target: terminal`、`match.state_only: true`，默认 timeout 10m，支持 `--no-wait`/`--timeout`），再经 `detail` 回读资源视图。实测 BuildStatus 枚举为 PENDING → BUILDING → SUCCESS/FAILED/CANCELED（大写）；FAILED 作为终态回读 `build_status` 且创建命令 exit 0。输出 `build_record`（id、build_status、status、start_time、end_time、image）与 `actions[]`（CreateBuildRecordByRule/ByRecord、GetRepoBuildRecordStatus、GetRepoBuildRecord）。

回读视图区分当前行为与目标契约：

- 当前行为（本轮候选，与主线一致）：等待成功时等待器把用于终态匹配的合成值 `terminal` 写入结果视图，`detail`（GetRepoBuildRecord）merge 仅以非空返回值覆盖。详情正常返回 Status 时 `status` 为实际大写枚举；详情未返回或返回空 Status 时，合成 `terminal` 会残留在最终 `build_record.status`（已知缺陷 R251A-01，本轮未修复，对应回归守卫一并暂缓）。
- 目标契约（待交付，R251A-01 暂缓）：回读视图以 `detail` 为权威，`status` 只取该 API 返回的 Status；详情未返回或返回空 Status 时 `status` 缺省，不得把等待器合成值（`terminal`）带入最终 `build_record`。对应 authoritative merge 实现与缺/空 Status 回归单测保留于提交 `e879a74`（未合入），待维护者另行授权 live 验证后交付；本轮候选不包含该生产行为变更。

手动立即构建仅支持固定 Branch/Tag 规则：构建规则须 PushType=GIT_BRANCH、PushName 为固定分支、ImageTag 为固定版本（正则规则或含时间/CommitID 命名捕获的规则不支持手动立即构建，官方文档明确）。前置构建规则按此形状创建。

## `ecctl acr repository build-record get`

位置参数 `<build-record-id>` + 必填 `--instance`。

- 默认 → [GetRepoBuildRecord](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getrepobuildrecord)（InstanceId+BuildRecordId，无 RepoId）。响应字段：Status（string，已实测与 BuildStatus 一致、取同套大写枚举 `SUCCESS`/`FAILED`/`CANCELED`，证据见「来源」既有实证复核；官方文档示例 `true` 已过时）、StartTime/EndTime（UNIX 毫秒 integer）、BuildRecordId、Image{RepoNamespaceName, ImageTag, RepoName}。归一为 snake_case：`status`、`start_time`、`end_time`、`image{repo_namespace_name,image_tag,repo_name}`。
- `status` 只来自本 API 的 Status：纯 get 不经过等待器，详情缺失或 Status 为空时该字段缺省（当前行为）。create/cancel 的等待回读对齐同一口径（不用等待器合成值 `terminal` 兜底）为待交付目标契约，随 R251A-01 暂缓（见 create 章节的当前行为/目标契约区分）。
- `--with-status`（条件必填 `--repository`）→ 附加 [GetRepoBuildRecordStatus](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getrepobuildrecordstatus)（InstanceId+RepoId+BuildRecordId），响应 BuildStatus（实测大写枚举，如 `SUCCESS`/`BUILDING`/`CANCELED`）归一为 `build_status` 并入视图。
- 不存在记录返回 `BUILD_NOT_EXIST`，归一 NotFound（exit 4），见「错误归一」。输出根 `build_record`，读路径不产生 mutation `actions[]`（沿用 cr 读路径口径）。

## `ecctl acr repository build-record list`

必填 `--instance`、`--repository` → [ListRepoBuildRecord](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listrepobuildrecord)（InstanceId+RepoId 必填，PageNo/PageSize 可选）。

- 分页：仅页码分页（锁内元数据无 token 分页），暴露 `--page`（PageNo，默认 1）与 `--limit`（PageSize，默认 100 或 API 最大值，实际上限待今后另行授权 live 时核验），不暴露 `--next-token`。
- 响应 BuildRecords[]{BuildRecordId, BuildStatus, StartTime/EndTime（string 毫秒）, Image{RepoNamespaceName, ImageTag, RepoId, RepoName}}，TotalCount 为字符串 → 顶层 `total` 转整数；PageNo/PageSize → `pagination.page/page_size`。不存在仓库返回 `REPO_NOT_EXIST`，归一 NotFound（exit 4）。
- 该 API 无服务端筛选参数，不设 `--filter`（不发明客户端筛选冒充服务端能力）。输出根 `build_records`。

## `ecctl acr repository build-record cancel`

位置参数 `<build-record-id>` + 必填 `--instance`、`--repository` → [CancelRepoBuildRecord](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-cancelrepobuildrecord)（InstanceId+RepoId+BuildRecordId 全必填）。响应仅 Code/IsSuccess/RequestId。

- 取消前置：对运行中构建取消 → 终态 CANCELED；对已终态（实测 SUCCESS）记录取消，云侧幂等受理（不返回拒绝业务码），CLI exit 0 并回读保持的原终态 `build_status`（live 实证；不构造客户端拒绝）。不存在仓库返回 `REPO_NOT_EXIST`，归一 NotFound（exit 4）。
- 同步默认：取消后等待终态（waiter `canceled_after_cancel`，probe `wait_status`，与 create 同一 hook 归一，`target: terminal`、`state_only: true`，默认 timeout 5m，支持 `--no-wait`/`--timeout`），再经 `detail` 回读最终状态。若构建在取消生效前已完成，回读如实报告实际终态（live 实证取消与完成竞态的服务端行为）。回读口径与 create 相同：当前行为下等待成功写入合成 `status=terminal`、detail merge 仅非空覆盖，详情缺/空 Status 时 `terminal` 残留（R251A-01 暂缓）；目标契约为以 detail 为权威、缺/空 Status 时 `status` 缺省（见 create 章节，实现保留于 `e879a74` 待另行授权 live）。
- 输出 `build_record`（含最终 build_status）与 `actions[]`（CancelRepoBuildRecord、GetRepoBuildRecordStatus、GetRepoBuildRecord）。

## `ecctl acr repository build-record logs`

位置参数 `<build-record-id>` + 必填 `--instance`、可选 `--repository` → [ListRepoBuildRecordLog](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listrepobuildrecordlog)（InstanceId+BuildRecordId 必填，RepoId 可选，Offset 可选 integer）。

- 分页（明确）：请求侧唯一分页参数为 `--offset`（Offset，日志行偏移量，默认 0）；服务端无 PageSize 请求参数，响应回带 PageNo/PageSize/TotalCount。实测各轮 `PageNo` 均为 1，`PageSize` 等于本批返回行数并随剩余日志长度变化（失败构建 offset 0：60 行、page_size=60、total=60；成功构建 offset 0：63 行、page_size=63、total=63；offset 1：62 行、page_size=62、total=62；Offset 超出末行返回空集、PageSize=0、TotalCount=0），不是固定 60 的页长。CLI 暴露 `--offset` 作为行偏移游标，输出 `pagination{page,page_size,total}` 取自响应 PageNo/PageSize/TotalCount（TotalCount 字符串转整数）。向后翻页：将 `--offset` 设为上一批末行行号+1（或上次 offset+返回 page_size）。不暴露 `--page`/`--limit`/`--next-token`（请求侧无对应参数，不伪造）。
- 响应 BuildRecordLogs[]{LineNumber（integer）, Message（string）, BuildStage（string，如 GIT_CLONE）} → `build_record_logs[]{line_number,message,build_stage}`；实测条目仅含 `{line_number,message}`，`build_stage` 缺省/null。输出根 `build_record_logs`。
- 日志为构建任务的查询能力，独立 `logs` action（与详情 get 分离，先例 `monitor`/`sandbox logs`）；不存在记录返回 `BUILD_NOT_EXIST`、不存在仓库返回 `REPO_NOT_EXIST`，均归一 NotFound（exit 4）。

## 错误归一（cr HTTP200 业务码）

cr/2018-12-01 以 HTTP200+业务码返回错误，通用 caller 会归一为 CloudAPIError（exit 2）。按既有 per-product 模式（`pkg/aliyun/acr_*.go`，先例 acr.rule/custom-domain/repository-release）将本资源族 absence 业务码显式归一为顶层 NotFound（exit 4），原始 code/message/request_id 保留 `actions[]`（2026-12-18 live 实测）：

- `BUILD_NOT_EXIST`（"Build is not exist."，GetRepoBuildRecord / GetRepoBuildRecordStatus / ListRepoBuildRecordLog 对不存在 BuildRecordId）→ NotFound（exit 4）。
- `REPO_NOT_EXIST`（ListRepoBuildRecord / ListRepoBuildRecordLog / CancelRepoBuildRecord 对不存在 RepoId）→ NotFound（exit 4）。
- CancelRepoBuildRecord 对已终态（SUCCESS）记录幂等受理、不返回拒绝业务码 → 不映射，CLI exit 0 回读实际终态。
- 任一查询 `Code != success` 或 `IsSuccess=false`（含 HTTP200 业务码形态）按失败透传，不得因 HTTP200 视为成功。

## 权限与计费前提

RAM 授权项以官方授权表为准（操作名 ≠ RAM 授权项，逐项核对）：

| API | RAM Action | 访问级别 |
| --- | --- | --- |
| CreateBuildRecordByRule | `cr:BuildRepositoryByRule` | create |
| CreateBuildRecordByRecord | `cr:BuildRepositoryByRecord` | create |
| GetRepoBuildRecord | `cr:GetRepositoryBuildRecord` | get |
| GetRepoBuildRecordStatus | `cr:GetBuildRepositoryStatus` | get |
| ListRepoBuildRecord | `cr:ListRepositoryBuild` | get |
| CancelRepoBuildRecord | `cr:CancelBuildRepository` | delete |
| ListRepoBuildRecordLog | `cr:GetRepositoryBuildLog` | get |

计费：构建在企业版实例订阅内执行，官方文档无按次构建计费；原 PR #289 的 E2E 复用受保护绑定实例（lookup，零新购），run-scoped 命名空间/仓库免费，临时源码库免费。实际触发构建会消耗实例构建配额/时长，属原 Issue #251 验收在 PR #289 交付轮已授权并执行完毕的行为；本轮续办不新增构建执行（见「验证与清理」）。源码平台绑定需控制台 OAuth/私人令牌，API 不可自建（#243 实测 SOURCE_ACCOUNT_NOT_AVAILABLE），故源码绑定为 preflight 输入而非 CLI 自建。

## 兼容性

- 纯新增嵌套资源，additive：不改既有资源行为、flag、输出或退出码；不改既有 binding/probe。
- 共享文件改动：`specs/acr/product.yaml` resources 列表追加 `repository-build-record`；`make generate` 重生 `pkg/spec/catalog_generated.go`；`docs/design/acr/repository.md` 增补本资源操作章节；生成中文参考文档 `website/i18n/zh-Hans/docusaurus-plugin-content-docs/current/reference/resources/acr/repository-build-record.md`（及 en 对应页）；e2e 覆盖登记。
- 新增 per-product absence 归一仅作用于本资源族 API，不影响其它 cr 资源（按 API 族映射，先例 custom-domain）。
- 无破坏性变更；无需 update-plan。

## 验证与清理（E2E·历史验收记录，今后 live 须另行授权）

本轮（#251 续办 R5）批准范围：只做设计文字修订（IR251-R5-DOC-STATUS-EVIDENCE-01：补引既有 GetRepoBuildRecord 返回 `Status=CANCELED` 的脱敏证据，或明确区分详情实测值与预期枚举；沿用既有脱敏记录，零新增云调用），不改变生产行为；沿用 R2 轮已交付的离线回归单测与设计修订（R251A-05、R251D-01 及当前行为/目标契约区分），本轮不新增代码或测试改动。状态兜底修复（R251A-01）与缺/空 Status 回归单测**暂缓**：实现保留于提交 `e879a74`（未合入），待维护者另行授权 live 验证后交付；本轮候选相对主线零生产代码/spec/生成物改动。本轮批准**不授权**任何新的 live 调用、云资源创建/变更或构建执行；验证只走离线构建与单测，沿用已有 live 证据。

本节以下内容为原 PR #289 交付轮已执行的历史验收记录（run `251live1-e63685` / `251live2-diag` / `251live3-b0b580`），并作为今后另行获得维护者明确授权时的执行方案保留；未经新的授权不得据此发起 live、创建云资源或触发构建。

历史授权执行端、身份、地域：PR #289 交付轮沿用当时工作项授权（AdministratorAccess 测试身份、可信 STS pin、私有配置明确地域 cn-beijing）。Issue #251 原验收「使用授权的专用源码与构建规则，覆盖终态回读及取消前置」在该轮已获授权并执行完毕，该授权不延续到本轮续办。

前置（历史记录口径；环境标识用占位符，实例为受保护 lookup，其余 run-scoped 自建自清。今后另行授权 live 时须重新预检核实）：

- `acr.instance`（mode=lookup，`<cri-bound-id>`，cn-beijing，Enterprise_Basic，RUNNING）：维护者 2026-12-16 为 #243 build 验收指定的受保护绑定实例（#243 live 实证沿用，2026-12-18 只读复核仍 RUNNING）。禁止退订、删除、改配置或变更既有绑定/既有仓库；零变更。
- `acr.source_code_repo`（Codeup，`<codeup-org>` 可清理组织，run-scoped 临时源码库 `<run-src-repo>`）：测试账号在该组织为 ORG_ADMIN，创建与删除均具备（#243 live 实证 DeleteRepository success+回读 not_found；`test` 组织禁删不可用，不再使用）。临时源码库由执行 Agent 在 live 预检经 devops API 创建（含两分支：master Dockerfile `FROM scratch`+`COPY Dockerfile /Dockerfile` 无外网依赖、实测 13～21s SUCCESS 用于终态成功；slow 分支 `FROM alpine:3.20`+`RUN sleep 240` 用于取消前置，docker.io 不可达时拉取超时本身提供约 30s BUILDING 窗口），最终公开验证轮结束后删除并回读。源码库与实例标识仅经执行端本地私有配置（e2e.local.yaml）注入，不进入仓库与任何公开材料。
- 源码绑定：在 run-scoped 仓库上经 `ecctl call cr CreateRepoSourceCodeRepo`（CodeRepoType=CODEUP、AutoBuild=false）绑定临时源码库；AutoBuild=false 仅关闭推送自动触发，手动 CreateBuildRecordByRule 仍可触发（live 实证）。

canonical 用例 `e2e/cases/acr/repository-build-record-lifecycle.yaml`（一个资源一个 canonical lifecycle case，coverage 资源键 `acr/build-record`，surface public，execution dag，serial，requires_prerequisites: [acr.instance, acr.source_code_repo]）。今后获授权执行 live 前先 `make -C e2e lint`；public runner `--ecctl-bin e2e/bin/ecctl-public --surface public`。本轮不改动该用例。

run-scoped 依赖（执行 Agent 自建自清）：隔离命名空间 `<run-ns>` + 私有镜像仓库 `<run-repo>`（ protected 实例上）；源码绑定（随仓库删除移除）；两条构建规则（rule-master：GIT_BRANCH master ImageTag v1；rule-slow：GIT_BRANCH slow ImageTag slow）。

用例断言（逐项对应原 Issue 验收，已在 PR #289 交付轮执行）：

1. 按规则触发+终态回读：`create --rule <rule-master>` → 等待终态 → `get` 回读 build_status=SUCCESS、image.image_tag=v1；`actions[]` 含 CreateBuildRecordByRule。
2. 详情与状态：`get <id>`（仅 --instance）回读 detail；`get <id> --with-status --repository <crr>` 附加 build_status；缺 --repository 的 --with-status → exit 1 无云调用。
3. 列表分页：`list --limit 1 --page 1` 与 `--page 2` 分页推进、total 整数；原始 call 用正则锚定 PageNo=2（json.Number 与 gval 数值比较不互转）并核对 PageSize/BuildRecords。
4. 按记录重跑：`create --from-record <id>` → 新 BuildRecordId == 该次调用 RequestId 且 ≠ 源 ID → 终态回读；`actions[]` 含 CreateBuildRecordByRecord。
5. 日志分页：`logs <id> --offset 0` 回读 build_record_logs 与 pagination{page,page_size,total}（page_size 随日志长度变化且等于本批返回行数，实测 offset 0/1 为 63/62）；`--offset <next>` 翻页推进；原始 call 核对 Offset 映射。
6. 取消前置+取消：`create --rule <rule-slow> --no-wait` → 轮询 status/logs 至运形态 → `cancel <id>` → 终态回读 build_status=CANCELED；`actions[]` 含 CancelRepoBuildRecord。
7. 负例：`get <不存在-id>` → exit 4 not_found；`cancel <已终态-id>` → exit 0，回读 build_status 保持原终态（SUCCESS），actions 含 CancelRepoBuildRecord；create 同传 --rule+--from-record 或均缺 → exit 1 无云调用。

清理顺序（历史轮已执行并确认；今后获授权轮次沿用同一口径）：构建规则（rule-master/rule-slow）→ run-scoped 仓库（`--force`）→ run-scoped 命名空间（teardown 兜底，cleanup journal 回放校验过的 delete）；临时源码库由执行 Agent 在最终公开验证轮结束后删除并回读 GetRepository not_found。受保护 lookup 实例及其既有绑定/既有 3 仓库零变更、不退订。构建记录无 Delete API，终态记录随仓库删除归属清理（run-scoped 仓库删除后记录不可经本仓库 list 访问）；清理回读确认仓库/命名空间不存在（REPO_NOT_EXIST/NAMESPACE_NOT_EXIST）。本轮不产生新的云资源，故无新增清理义务。

门禁：本轮只做离线检查（整个匹配能力面，拒绝无效条目）与新增单测，不执行 live 门禁。今后另行授权 live 时的历史口径：live 仅跑变更操作（create/get/list/cancel/logs）及必要依赖（instance lookup、namespace create/delete、repository create/delete、rule create/delete、源码绑定 create/get），逐项 live-pass、无新增 offline/invalid、清理已确认；每个变更操作 live 轮次上限 3（复现、一次诊断、最终公开验证）。sweep.yaml 为 `acr/build-record` 登记 non_sweepable（provider-no-delete：构建记录无 Delete/不可 run-tag 选择，run teardown+cleanup journal 为恢复路径；绝不扫描/删除受保护实例）。

## 待核实契约（live 观察项，不阻塞设计；须今后另行授权 live 时观察）

- ListRepoBuildRecord PageSize 实际上限/默认（spec default/max=100，live 仅验证 limit=1）。
- 取消与构建完成竞态的服务端行为（终态取消幂等受理已实测，运行中竞态以回读为准）。

## 暂不进入主命令面的 API

- `StartRepoBuildByRule`：不在当前固定元数据锁（0ad5159c3f04，cr/2018-12-01 共 127 操作），无版本匹配元数据，本期不支持。
- 加速镜像构建任务：`CreateArtifactBuildRule`/`GetArtifactBuildRule`/`GetArtifactBuildTask`/`ListArtifactBuildTaskLog`/`CancelArtifactBuildTask`（#248 不同资源）。
- 源码绑定管理：`CreateRepoSourceCodeRepo`/`UpdateRepoSourceCodeRepo` 仅作 build 前置（`GetRepoSourceCodeRepo` 查询/校验），不暴露主命令。
- 构建规则 CRUD：由已合入的 `acr.rule --rule-type build`（#243，PR #273/#282）承载，本资源不重复。
- 个人版（`cr/2016-06-07` ROA）：不在固定元数据锁，本期不支持。

## 来源

- 官方帮助文档（2026-12-18 经 waza:read 本地抓取核对，参数必填性/授权项/响应字段逐项比对）：
  - [CreateBuildRecordByRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createbuildrecordbyrule)（InstanceId/RepoId/BuildRuleId 全必填；cr:BuildRepositoryByRule）
  - [CreateBuildRecordByRecord](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createbuildrecordbyrecord)（InstanceId/RepoId/BuildRecordId 全必填；cr:BuildRepositoryByRecord）
  - [GetRepoBuildRecord](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getrepobuildrecord)（InstanceId/BuildRecordId 必填、无 RepoId；cr:GetRepositoryBuildRecord）
  - [GetRepoBuildRecordStatus](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getrepobuildrecordstatus)（InstanceId/RepoId/BuildRecordId 全必填；cr:GetBuildRepositoryStatus）
  - [ListRepoBuildRecord](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listrepobuildrecord)（PageNo/PageSize 页码分页、TotalCount 字符串；cr:ListRepositoryBuild）
  - [CancelRepoBuildRecord](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-cancelrepobuildrecord)（三参数全必填；cr:CancelBuildRepository，delete 级）
  - [ListRepoBuildRecordLog](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listrepobuildrecordlog)（RepoId 可选、Offset 行偏移；响应 PageNo/PageSize/TotalCount；cr:GetRepositoryBuildLog）
  - [使用企业版实例构建容器镜像](https://help.aliyun.com/zh/acr/user-guide/build-images-on-container-registry-enterprise-edition-instances)（手动立即构建仅固定 Branch/Tag 规则；取消/日志控制台对应；Codeup 私人令牌绑定、触发构建无限制；镜像加速仅标准/高级版）
- 固定元数据锁 `aliyun/aliyun-openapi-meta@0ad5159c3f0438bd776df27582e6c70335f1cf9c`（cr/2018-12-01，127 操作，与 `internal/openapimeta/manifest.json` 一致；7 个目标 API 参数级必填性与官方文档一致，2026-12-21 以本地 prepared 元数据离线复核：GetRepoBuildRecord 仅 InstanceId/BuildRecordId 必填、Status 示例仍为 `true`；ListRepoBuildRecordLog 的 RepoId `required=false`/`doc_required=true`、Offset 可选 int、响应 PageSize 描述为「一页中日志显示条数」；锁内无 StartRepoBuildByRule）。
- 既有实证与授权：#243 `acr.rule` 设计（`docs/design/acr/rule.md`，维护者批准）与 live 实证——受保护绑定实例 lookup（cn-beijing，零变更）、Codeup 可清理组织临时源码库创建+删除回读、源码绑定需控制台 OAuth（API 不可自建）；Workspace 记忆 `dd242723`（源码绑定业务码）、`b550af3b`（Codeup 组织删除权限前置）、`80f867aa`（RAM 授权项以官方表为准）、`b732b220`（cr HTTP200 业务码归一）。
- 2026-12-18 只读复核：受保护实例 GetInstance RUNNING/Enterprise_Basic、测试身份 RAMUser STS pin 匹配、既有 3 仓库均无 per-repo 源码绑定（SOURCE_REPO_NOT_EXIST，绑定随仓库创建/删除）。
- 2026-12-18 live E2E 实证（run `251live1-e63685` / `251live2-diag` + diag2 定向探针，受保护实例 cn-beijing）：BuildStatus 枚举 PENDING→BUILDING→SUCCESS/FAILED/CANCELED；Get/Status/Logs absence 码 `BUILD_NOT_EXIST`、List/Logs/Cancel 仓库缺失码 `REPO_NOT_EXIST`；`CreateBuildRecordByRecord` 响应不返回 BuildRecordId，新记录 ID 等于该次 RequestId；终态记录取消被云侧幂等受理；失败构建 logs 实测 page_size=60；构建环境不可达 docker.io，master fixture 改用 `FROM scratch`+`COPY`。
- 2026-12-21 既有实证复核（run `251live1-e63685` / `251live3-b0b580`，零新增云调用）：GetRepoBuildRecord 的 `Status` 与 BuildStatus 镜像为大写枚举（失败记录 `status="FAILED"`，Get RequestId `01A2892E-619C-5EF0-8580-5BAC755B6069`；成功记录 `status="SUCCESS"`）；ListRepoBuildRecordLog 的 `PageSize` 等于本批返回行数并随剩余日志长度变化（offset 0 为 63 行/63，offset 1 为 62 行/62，各轮 PageNo 均为 1；Offset 超末行返回空集 PageSize=0/TotalCount=0）。
- 2026-12-22 既有实证复核（涉及 run `251live1-e63685` / `251live2-diag` / `251live3-b0b580` 的 `e2e-report.json`，零新增云调用；候选基线 `0db25122be3217ef779bf7f9fa0739a825ef4efa`）：GetRepoBuildRecord 的 `Status` 实测包含 `CANCELED`。`cancel slow build` 步骤输出 `build_record.status="CANCELED"` 且 `build_record.build_status="CANCELED"`，`actions[]` 含 `GetRepoBuildRecord`（run `251live3-b0b580` RequestId `01A28B12-5957-514C-B1A2-60897742A4C1`；run `251live2-diag` RequestId `01A2893D-1729-583D-AFAB-AF0326E61559`；run `251live1-e63685` RequestId `01A2892C-ECCF-5D96-BF3A-752EC8DB17F5`）。该输出来自 `cancel` 等待后经 `detail`（`GetRepoBuildRecord`）的 `merge: true` 回读：wait hook `normalize_build_record_wait_status` 只把终态 BuildStatus 归一为等待器视图 `status="terminal"`，不会产生 `CANCELED`；能回读到 `CANCELED` 说明 `GetRepoBuildRecord` 返回了非空 `Status="CANCELED"`。e2e 用例 `cancel slow build` 自身仅断言 `build_status`，故以既有运行报告的原始 CLI 输出作为详情 `Status` 证据；本轮不修改用例、不新增 live。
- 先例：`specs/acr/repository-release.yaml` 与 `docs/design/acr/repository-release.md`（嵌套资源建模、absence 归一、force 预检）；`specs/ack/task.yaml`（cancel binding+回读）；`docs/design/cli-design-rules.md`（Action 词表、分页、--with-*、章节顺序）。