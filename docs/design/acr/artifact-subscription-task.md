# acr artifact-subscription-task

资源：ACR 企业版制品订阅任务（按制品订阅规则触发的一次性订阅执行记录，含 per-Tag 订阅结果）

优先级：P2（承接 #147，关联 #246；订阅规则 CRUD 已由 `acr.rule --rule-type subscription` 交付，本资源只覆盖任务触发与追踪）

规范资源 ID：`acr.artifact-subscription-task`（产品级资源，**无父资源**；实例是普通定位参数 `--instance`，沿用维护者 2026-12-14 对 `acr.rule` 的收敛决策，不以 instance 作父资源嵌套）。spec 文件 `specs/acr/artifact-subscription-task.yaml`。

别名：`ast`（资源名首字母缩写；ID 前缀 `crast-` 不适合做命令别名）。别名只作为输入捷径，schema、自省与文档索引仍使用 canonical 资源名。

API 产品码：`cr`；API 版本：`2018-12-01`；风格：RPC（query 参数，HTTP|HTTPS，GET|POST）。固定元数据锁 `aliyun/aliyun-openapi-meta@aeefa2238d97887bc998f6f446633e61ac87eeef`（`internal/openapimeta/manifest.json`）已含 `cr/2018-12-01`（127 操作），本资源 4 个目标 API 全部在锁内，参数必填性、类型与响应字段已逐项与官方帮助文档核对一致（2026-12-18 本地抓取）。

kind：`regional`；identity.field：`id`；identity.prefix：`crast-`；output_root：one=`task`、many=`tasks`。

本文件只描述 `ecctl acr artifact-subscription-task` 的 interface 级命令设计：每个操作对应哪些 ACR API、参数契约与输出归一；不展开完整 flag 与输出结构。最终字段名与参数细节在资源 spec 中定义。

## 设计目标与范围

覆盖按 RuleId 触发单次制品订阅、按 TaskId 追踪任务与结果：

| 操作 | API | 说明 |
| --- | --- | --- |
| `create` | CreateArtifactSubscriptionTask | 按订阅规则触发一次性订阅任务，默认等待终态并回读任务视图 |
| `get` | GetArtifactSubscriptionTask（+ `--with-results` 时 GetArtifactSubscriptionTaskResult） | 任务详情；`--with-results` 附带 per-Tag 订阅结果 |
| `list` | ListArtifactSubscriptionTask | 实例内任务分页列表 |

**无 `update`/`delete`**：固定元数据与官方 API 目录中任务族仅上述 4 个 API，无 Delete/Cancel/Update。任务记录是不可变的执行历史，无删除语义（先例：`acr.instance.endpoint` 无 delete）。任务记录随实例释放消失，无独立清理 API，E2E 清理以实例退订为终点。

**区分任务提交成功与制品实际同步成功**（Issue 验收核心）：

- 提交成功 = CreateArtifactSubscriptionTask 返回 `IsSuccess=true` 且带 TaskId，记录在 `actions[]`。
- 同步成功 = 任务到达成功终态（`task_status` 终态且 `task_result=SUCCESS`），per-Tag 结果经 `get --with-results` 逐项核对。
- `create` 默认等待终态后回读任务视图；同步失败终态以结构化错误 `WaitFailed`（exit 2）退出，TaskId 与提交动作仍保留在输出/actions[]，可继续 `get` 编排。
- `--no-wait` 提交成功即返回（任务可能仍在 RUNNING），供编排方自行轮询。

不在本期范围：

- 订阅规则 CRUD（`acr.rule --rule-type subscription` 已交付，本资源仅作前置引用）。
- AUTO 定时任务的调度配置（属规则侧行为）；订阅加速 Accelerate（公测能力，规则侧默认不启用）。
- `--filter`：ListArtifactSubscriptionTask 无任何服务端筛选参数，v1 不做客户端派生过滤（避免派生转译复杂度）；如后续需要按 task-status/task-type 筛选，以 resource_update 增加并登记。
- 个人版实例（`cr/2016-06-07` ROA，不在固定元数据锁内）。

## 命令形态

```bash
ecctl acr artifact-subscription-task create --instance <cri-id> --rule <crasr-id> [--no-wait] [--timeout 10m]
ecctl acr artifact-subscription-task get <crast-id> --instance <cri-id> [--with-results]
ecctl acr artifact-subscription-task list --instance <cri-id> [--page N --limit N]
```

动作为 `create` 而非 `start`/`invoke`：API `system_operation_type=create`，任务记录是被创建的资源（TaskId 可追踪）；无 stop/cancel 对应面，不构成运行态生命周期对。

## 操作契约

## `ecctl acr artifact-subscription-task create`

- API：CreateArtifactSubscriptionTask（POST，write）。请求参数：`InstanceId`（必填）、`RuleId`（必填），均 query。无 ClientToken 等幂等参数，不做推测性幂等。
- 输入：`--instance`（必填，`cri-` 前缀校验）、`--rule`（必填，映射 RuleId，`crasr-` 前缀校验）。前缀/必填不符 exit 1，不产生云调用。规则须已存在（可先经 `ecctl acr rule get/list --rule-type subscription` 取得）；本资源不做 rule 存在性隐式预检，云侧拒绝原样透传。
- 响应：`Code`、`IsSuccess`、`RequestId`、`TaskId`（`crast-` 前缀）。`IsSuccess=false` 或 `Code!=success` 经通用 caller 归一 CloudAPIError（exit 2）透传。
- 异步等待：默认 waiter 轮询 GetArtifactSubscriptionTask，interval 5s、timeout 600s（订阅需拉取镜像，慢于规则 CRUD；`--timeout` 可覆盖）。目标终态 `COMPLETED`、失败态 `[FAILED]`、pending `task_status=RUNNING`——任务级终态枚举官方未完整文档化（见「待核实契约」），live 首轮实证后按实测落地，不做推测性映射。失败终态 → `WaitFailed`（exit 2）；超时 → 等待超时错误；两种情况 TaskId 均保留。
- `--no-wait`：提交成功即返回最小视图（id、instance、rule）+ `actions[]`。
- 输出（默认等待路径）：`actions[]` + 等待后 GetArtifactSubscriptionTask 回读的任务视图。

## `ecctl acr artifact-subscription-task get`

- API：GetArtifactSubscriptionTask（GET，read）。请求参数：`InstanceId`（必填）、`TaskId`（必填）。位置参数 `<task-id>`（`crast-` 前缀校验）+ `--instance`（必填）。
- 响应为扁平对象（无 data 包装层）：`item: $`、`id: $.TaskId`、`state: $.TaskStatus`。
- `--with-results`：附带调用 GetArtifactSubscriptionTaskResult（`InstanceId`+`TaskId` 必填，`PageNo`/`PageSize` 可选），**跨页聚合**全部 per-Tag 结果后附为任务视图的 `results[]`：自 PageNo=1、PageSize=100 逐页拉取，空页或达到 TotalCount 终止；页数守卫 100 页，守卫用尽报 `IncompletePagination` fail-closed（对齐 acr.chart / acr.repository.release 守卫模式）；每页调用失败、`IsSuccess=false`、items 缺失或不可解析均 fail-closed。跨页循环 spec probe 无法表达，经 Go hook 实现并在 cli-design-rules.md 第 7 节登记（随本设计审批人工 review）。
- per-Tag 结果字段：`tag`、`status`、`result`、`message`、`namespace`、`repo`、`instance`、`task_id`、`start_time`、`end_time`。
- 读路径无 `actions[]`（对齐既有读路径契约）。

## `ecctl acr artifact-subscription-task list`

- API：ListArtifactSubscriptionTask（GET，list）。请求参数：`InstanceId`（必填）、`PageNo`/`PageSize`（可选）。
- 页号分页（无 token）：`--page`（默认 1）、`--limit`（默认 100、max 100，映射 PageSize）；不暴露 `--next-token`。
- 响应：`items: $.Tasks`、`total: $.TotalCount`、`request_id: $.RequestId`。
- 无服务端筛选参数，v1 不提供 `--filter`。
- 归一：列表项 `StartTime`/`EndTime` 元数据为 string（Get 为 integer），经 `int` 提取归一为整数毫秒时间戳，与 get 一致（spec 可表达的归一化，不改变云 API 行为）。

## 输出归一

stdout snake_case，字段命名对齐 `acr.rule` subscription 既有字段：

| API 字段 | 输出字段 |
| --- | --- |
| TaskId | id |
| InstanceId | instance |
| TaskStatus | task_status |
| TaskResult | task_result |
| TaskType | task_type |
| ArtifactType | artifact_type |
| SourceProvider | source_provider |
| SourceRepoType | source_repo_type |
| SourceNamespaceName | source_namespace |
| SourceRepoName | source_repo |
| NamespaceName | namespace |
| RepoName | repo |
| TagSubscriptionCount | tag_subscription_count |
| TagTotalCount | tag_total_count |
| StartTime / EndTime | start_time / end_time（整数毫秒） |
| Message | message |

空白字段按规则省略；有编排语义的 0 值（tag_subscription_count/tag_total_count）保留。mutation 返回 `actions[]` 与可继续编排的任务状态；读路径无 actions。用户可见文案经 spec localized text / pkg/i18n。

## 错误归一

- cr HTTP 200 + 业务码：通用 caller 归一 CloudAPIError（exit 2），原始 code/message/request_id 保留 `actions[]`。
- 不存在 TaskId 的 Get/List/GetResult absence 业务码官方未文档化：**不做推测性映射**（对齐 acr.repository.release 原则）。live 首轮实证后如需 NotFound（exit 4）归一，按 API 族在 pkg/aliyun 显式落地并更新本设计登记。
- 客户端校验（前缀、必填）exit 1，不产生云调用。
- 等待失败终态 `WaitFailed`（exit 2，既有 waiter 语义）；`--with-results` 聚合守卫用尽 `IncompletePagination`。

## 权限与计费前提

RAM 授权（官方授权表已逐项核对）：

| API | 访问级别 | 资源 |
| --- | --- | --- |
| cr:CreateArtifactSubscriptionTask | create | acs:cr:{region}:{account}:instance/{InstanceId} |
| cr:GetArtifactSubscriptionTask | get | 同上 |
| cr:ListArtifactSubscriptionTask | list | 同上 |
| cr:GetArtifactSubscriptionTaskResult | get | 同上 |

任务本身免费。付费前置是企业版实例：经既有 `ecctl acr instance create`（BSS CreateInstance，Subscription 预付费、自动支付）新建 run 专属实例，测完经 `ecctl acr instance delete`（BSS RefundInstance）退订释放（维护者 2026-12-15 指示：E2E 的 ACR 实例须新建、不复用）。订阅按规则拉取镜像产生少量存储，E2E 限定单标签（≤1 个镜像）并随目标仓库删除清理。RefundInstance 仅支持直销客户且产品支持不保证：退订失败保留 RequestId 人工 Gate 交维护者，不静默跳过。

实例版本：官方任务 API 文档未标注版本限制；订阅规则 CRUD 已在 Enterprise_Basic 实测可用（Harness Memory eb5258f1），但任务**执行**的版本支持未实证。E2E 采用 `--spec advanced`（对齐 rule-lifecycle 订阅前置先例），规避能力风险；Basic 支持与否列为待核实项，不作为设计前提。

## 兼容性

纯新增资源，无既有行为变化：

- `specs/acr/product.yaml` resources 列表追加 `artifact-subscription-task`；新增 `specs/acr/artifact-subscription-task.yaml` 与必要的结果聚合 Go hook。
- `make generate` 更新 `pkg/spec/catalog_generated.go` 与参考文档（含 website 中文 reference）。
- e2e 覆盖注册表新增本资源条目；新用例 `e2e/cases/acr/artifact-subscription-task-lifecycle.yaml`。
- cli-design-rules.md 第 7 节登记 `--with-results` 跨页聚合转译（随本设计审批人工 review）。
- 单资源交付，无并行子项；共享文件（product.yaml、catalog、coverage.yaml、cli-design-rules.md）若 main 前移则 rebase 后重新生成，避免重复修改已交付内容。

## 验证与清理

离线：

- `specs/acr/artifact-subscription-task_test.go` fake-caller 单测：create 等待成功/失败终态/no-wait/超时、get 与 --with-results 聚合（多页、守卫用尽、页失败 fail-closed）、list 分页与时间归一、前缀/必填客户端拒绝。
- `make metadata-prepare`、`make generate`、`make test`、`make lint`；`make -C e2e lint`；离线检查整个匹配能力面（public surface）。

live E2E（新用例，public surface，run 专属依赖由执行 Agent 自建自清）：

前置：

1. advanced 实例 ×1（`ecctl acr instance create --spec advanced --period 1`，付费，1 个月订阅）。
2. run 前缀命名空间 + 隔离目标仓库（免费，`ecctl acr namespace/repository create`）。
3. 测试订阅规则（`ecctl acr rule create --rule-type subscription --source-provider DOCKER_HUB --source-repo nginx --tag-list latest --platform linux/amd64 --accelerate=false --override=false`）：授权公共源 DOCKER_HUB library/nginx，单标签最多拉取 1 个镜像。

步骤与断言：

1. `create --instance --rule` → id 前缀 `crast-`；等待终态后 `task_status=COMPLETED`、`task_result=SUCCESS`（提交成功与同步成功分别断言）。
2. `get <task-id>` → id 一致；source_provider/source_repo/namespace/repo 与规则目标一致；task_type 记录实测值（预期 MANUAL，待核实）。
3. `get --with-results` → results 非空，tag=latest 项 `status=COMPLETED`、`result=SUCCESS`。
4. `list` → 包含该 task_id，total≥1，分页字段正确。
5. `list --limit 1` → 页大小行为按实测断言（规则族有服务端忽略 PageSize 先例，见待核实）。
6. 负例：get 不存在 TaskId → absence 码归一前 exit 2 透传 / 归一后 exit 4，按 live 实证落地。
7. 负例：`create --rule` 非法前缀 → exit 1，无云调用。

清理顺序：订阅规则 delete → 目标仓库 delete `--force`（含已订阅镜像）→ 命名空间 delete → 实例 delete（退订释放，等待列表消失并回读不存在）。任务记录无删除 API，随实例释放消失。每个 create 注册 teardown，cleanup journal 回放确认全部清理；退订失败保留 RequestId 人工 Gate。

授权执行端：live_e2e 阶段 Agent，可信 STS 身份 pin（测试账号），私有配置中的明确地域（primary 地域即可，无跨地域要求）；预算上限 = 1 实例 × 1 个月订阅 + ≤1 个镜像存储。每个变更操作 live 轮次上限 3（复现、一次诊断、最终公开验证）。

门禁：先 `make -C e2e lint`；public runner `--ecctl-bin e2e/bin/ecctl-public --surface public`；live 仅跑变更操作（create/get/list）及必要依赖，逐项 live-pass、无新增 offline/invalid、清理已确认。

## 待核实契约（live 首轮实证，不做推测性映射）

1. 任务级 TaskStatus/TaskResult 终态枚举：官方仅示例 RUNNING/SUCCESS，per-Tag Status 示例 COMPLETED；waiter target/failure 按实测落地。
2. CreateArtifactSubscriptionTask 触发任务的 TaskType 取值（预期 MANUAL；文档示例 AUTO 为定时任务）。
3. 不存在 TaskId 的 Get/List/GetResult 业务码与 NotFound 归一。
4. 规则创建是否立即触发 AUTO 任务（rule.md 遗留问题）与并发任务限制：若 AUTO 运行中 MANUAL create 被拒，e2e 先等 AUTO 终态再触发，按实测断言。
5. ListArtifactSubscriptionTask 服务端是否忽略 PageNo/PageSize（规则族先例：ListRepoBuildRule 忽略分页）。
6. 任务执行的实例版本支持（Basic 未实证；E2E 用 advanced）。

## 来源

- [CreateArtifactSubscriptionTask - 创建制品订阅任务](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createartifactsubscriptiontask)（InstanceId/RuleId 必填、TaskId 响应、授权信息，2026-12-18 抓取核实）
- [GetArtifactSubscriptionTask - 获取制品订阅任务](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getartifactsubscriptiontask)（InstanceId/TaskId 必填、扁平响应字段，2026-12-18 抓取核实）
- [ListArtifactSubscriptionTask - 列举制品订阅任务](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listartifactsubscriptiontask)（InstanceId 必填、PageNo/PageSize 可选、Tasks/TotalCount，2026-12-18 抓取核实）
- [GetArtifactSubscriptionTaskResult - 列举订阅任务详情](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getartifactsubscriptiontaskresult)（InstanceId/TaskId 必填、PageNo/PageSize 可选、TaskResults per-Tag 字段，2026-12-18 抓取核实）
- 固定元数据锁 `aliyun/aliyun-openapi-meta@aeefa2238d97887bc998f6f446633e61ac87eeef`（`cr/2018-12-01`，127 操作；4 个任务 API 参数必填性/类型/响应与官方文档一致，2026-12-18 本地逐项核对；任务族无 Delete/Cancel/Update API）
- [Issue #252](https://github.com/aliyun/elastic-compute-control-cli/issues/252)（目标、范围与验收、承接 #147 / 关联 #246）
- [acr.rule 设计](docs/design/acr/rule.md)（订阅规则契约、实例新建指示、DOCKER_HUB 单标签前置先例）
- Harness Memory eb5258f1（#244/#243 live 实测：订阅规则 NOT_EXIST 码族、Basic 能力边界、规则族分页忽略先例）
- 制品订阅用户指南页本轮公开检索未命中（内置搜索不可用、候选 URL 404）；版本前提以 API 文档与实测为准，已列待核实项。

schema_version: 1