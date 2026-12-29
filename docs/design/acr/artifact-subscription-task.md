# acr artifact-subscription-task

资源：ACR 企业版制品订阅任务（按制品订阅规则触发的一次性订阅执行记录，含 per-Tag 订阅结果）

优先级：P2（承接 #147，关联 #246；订阅规则 CRUD 已由 `acr.rule --rule-type subscription` 交付，本资源只覆盖任务触发与追踪）

规范资源 ID：`acr.artifact-subscription-task`（产品级资源，**无父资源**；实例是普通定位参数 `--instance`，沿用维护者 2026-12-14 对 `acr.rule` 的收敛决策，不以 instance 作父资源嵌套）。spec 文件 `specs/acr/artifact-subscription-task.yaml`。

别名：`ast`（资源名首字母缩写；ID 前缀 `crast-` 不适合做命令别名）。别名只作为输入捷径，schema、自省与文档索引仍使用 canonical 资源名。

API 产品码：`cr`；API 版本：`2018-12-01`；风格：RPC（query 参数，HTTP|HTTPS，GET|POST）。固定元数据锁 `aliyun/aliyun-openapi-meta@aeefa223`（`internal/openapimeta/manifest.json`）已含 `cr/2018-12-01`（127 操作），本资源 4 个目标 API 全部在锁内，参数必填性、类型与响应字段已逐项与官方帮助文档核对一致（2026-12-18 本地抓取）。

kind：`regional`；identity.field：`id`；identity.prefix：`crast-`；output_root：one=`task`、many=`tasks`。

本文件只描述 `ecctl acr artifact-subscription-task` 的 interface 级命令设计：每个操作对应哪些 ACR API、参数契约与输出归一；不展开完整 flag 与输出结构。最终字段名与参数细节在资源 spec 中定义。

## 设计目标与范围

覆盖按 RuleId 触发单次制品订阅、按 TaskId 追踪任务与结果：

| 操作 | API | 说明 |
| --- | --- | --- |
| `create` | CreateArtifactSubscriptionTask | 按订阅规则触发一次性订阅任务，默认等待终态并回读任务视图 |
| `get` | GetArtifactSubscriptionTask（+ `--with-results` 时 GetArtifactSubscriptionTaskResult） | 任务详情；`--with-results` 附带 per-Tag 订阅结果 |
| `list` | ListArtifactSubscriptionTask | 实例内任务分页列表 |

**无 `update`/`delete`**：固定元数据与官方 API 目录中任务族仅上述 4 个 API，无 Delete/Cancel/Update。任务记录是不可变的执行历史，无删除语义（先例：`acr.instance.endpoint` 无 delete）。任务记录随实例释放消失，无独立清理 API；E2E 的 ACR 侧清理以实例退订为终点，但**实例退订不删除默认 OSS Bucket**，桶级残留须按「验证与清理」的默认桶处置单独核验与清理（IR252-04）。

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

任务本身免费。付费前置是企业版实例：经既有 ecctl acr instance create（BSS CreateInstance，Subscription 预付费、自动支付）新建 run 专属实例，测完经 ecctl acr instance delete（BSS RefundInstance）退订释放（维护者 2026-12-15 指示：E2E 的 ACR 实例须新建、不复用）。订阅按规则拉取镜像产生少量存储，E2E 限定单标签（≤1 镜像）；目标仓库 delete --force 只把仓库元数据移入默认桶 recyclebin/ 前缀，blob 仍残留，实例退订后 ACR 不再 GC，**存储残留不随退订消失**（#250/#252 live 实证），须按「验证与清理」默认桶处置清理。RefundInstance 仅支持直销客户且产品支持不保证：退订失败保留 RequestId 人工 Gate 交维护者，不静默跳过。退订与桶清理完整 RAM 授权链见「清理凭据与权限」。

实例版本：官方任务 API 文档未标注版本限制；订阅规则 CRUD 已在 Enterprise_Basic 实测可用（Harness Memory eb5258f1），但任务**执行**的版本支持未实证。E2E 采用 `--spec advanced`（对齐 rule-lifecycle 订阅前置先例），规避能力风险；Basic 支持与否列为待核实项，不作为设计前提。

## 兼容性

纯新增资源，无既有行为变化：

- `specs/acr/product.yaml` resources 列表追加 `artifact-subscription-task`；新增 `specs/acr/artifact-subscription-task.yaml` 与必要的结果聚合 Go hook。
- `make generate` 更新 `pkg/spec/catalog_generated.go` 与参考文档（含 website 中文 reference）。
- e2e 覆盖注册表新增本资源条目；新用例 `e2e/cases/acr/artifact-subscription-task-lifecycle.yaml`。
- cli-design-rules.md 第 7 节登记 `--with-results` 跨页聚合转译（随本设计审批人工 review）。
- 单资源交付，无并行子项；共享文件（product.yaml、catalog、coverage.yaml、cli-design-rules.md）若 main 前移则 rebase 后重新生成，避免重复修改已交付内容。

本轮续办（IR252-04，2026-12-28，非破坏，仅 E2E 清理契约与设计记录；第二至七轮按打回意见逐轮收紧，详见清理章节与来源）：不改 `specs/acr/artifact-subscription-task.yaml`/`instance.yaml`/`instance.go`、CLI 命令/flag/请求参数/binding/probe/输出结构/退出码/i18n 文案、`acr.instance delete` 300s 公共默认 waiter、其它 fixture 节点与既有用例步骤（instance-lifecycle、artifact-build-rule-lifecycle 的 `--delete-option` 用法保持原样）。改动限定四处（细节见清理章节第 1–6 项）：(1) `e2e/fixtures/stack.yaml` 本资源 fixture `acr_instance_subscription_task` teardown 追加 `--delete-option default-oss-bucket`（伴随 `--timeout 30m`），注册时（journal 首次落盘前）无条件剥离；(2) `e2e/internal/runner` 仅作用于该 fixture 节点的删桶证据门禁与注册剥离（基线/绑定/证据回读；剥离覆盖注册/持久化/恢复/执行，原意与 retained 原因只进不可执行审计字段，见第 1/2/4 项）；(3) `e2e/internal/report`/`journalfile` additive 可选字段（基线/绑定/证据回执、stack 节点映射 {node_id→instance_id} 与锚点同一持久化写入、不可执行审计字段，绝不据此重建命令）＋`e2e/internal/journalcmd` 选项/目标解析助手＋`e2e/internal/scenario` 导出 `CaseSlug`（runner/util.go caseSlug 委托同一函数，注册/门禁/离线模拟共享单一生产实现）＋`e2e/internal/sweeper/sweeper.go` `replayJournalEntries` 派发前逐条归属门禁（导入 scenario 无环；按真实运行/实例目标/同 run 持久绑定判定、冲突优先，本用例拒绝/归属不明隔离/已证明独立保持原行为，零写入仅跳过该条目，不按参数全局拒绝，见第 5 项）；(4) 本文件清理章节修订。**撤回第三轮 `specs/acr/instance.go` hook opt-in 围栏（`ECCTL_OSS_DELETE_OPTION_FENCE`）**：自动删桶禁用后无删除时 hook 执行，围栏成不可达死代码，改动由五处减为四处，CLI/hook/spec/i18n 零改动。**仅改 fixture 无法保证前置条件**：teardown 须为单条 ecctl 命令（`journalcmd.ValidateDelete`），模板无法表达基线比对/时间窗/归属逻辑，基线/绑定/降级由 runner/journal 承担、回放拦截由 sweeper 逐条门禁承担；注册剥离门禁只匹配该 stack teardown 节点（不按命令形状），回放归属门禁只作用于携带该选项的 `acr instance delete` 条目。用例 YAML 不改、case fingerprint 仅算用例 YAML 字节，故 `e2e/coverage.yaml` create/get/list 三条 live-pass 与指纹 `sha256:13468ac1dc3908bf59876085b78c750b179f8b84ef610bea77fd9b6db71fa86c` 不变；spec/catalog 未变，`make generate` 不需要。journal 新字段 additive 可选；无选项条目回放不受影响。

## 验证与清理

离线：

- `specs/acr/artifact-subscription-task_test.go` fake-caller 单测：create 等待成功/失败终态/no-wait/超时、get 与 --with-results 聚合（多页、守卫用尽、页失败 fail-closed）、list 分页与时间归一、前缀/必填客户端拒绝。
- `make metadata-prepare`、`make generate`、`make test`、`make lint`；`make -C e2e lint`；离线检查整个匹配能力面（public surface）。
- 本轮续办（IR252-04）离线回归（隔离模拟，fake ecctl/runner/journal，零云调用）：
  - 证据正例：基线完整＋目标桶不在基线＋CreationDate 在本轮窗口且等于钉住值＋Owner/地域一致＋桶为空或逐对象归属证明通过 → journal 完整记录基线/绑定/证据回执；**teardown 的 --delete-option default-oss-bucket 注册时（journal 首次落盘前）被剥离**（自动删桶禁用），journal 记 retained 原因 exclusivity-unprovable，--timeout 30m 保留；ValidateDelete 通过、LIFO 正确，零删除。
  - 反例矩阵（每项均断言零 DeleteObject/DeleteBucket 调用、选项被降级或清理不触发、桶 retained 并报告，且 retained 不计 OSS 清理成功）：
    1. 存量空桶：目标桶名出现在建实例前基线（即使同账号、同地域、空桶）→ 降级。
    2. 共享桶：绑定冲突，或桶内对象无法逐项通过归属与独占证明（`docker/registry/v2/` 为共享前缀，前缀命中本身不构成归属证据）→ 降级/retained。
    3. 时间不符：CreationDate 早于基线采集/run 窗口起点，或晚于校验回读时刻（不在本轮窗口）→ 降级。
    4. 归属不符：Owner.ID ≠ 可信 pin 账号，或 Location ≠ oss-<配置地域> → 降级。
    5. 缺证：基线缺失/分页不完整（IsTruncated=true 或页失败）、绑定缺失、GetBucketInfo 读取失败、pin 不可得 → 降级。
    6. 非空桶：证据通过但存在对象/历史版本/删除标记/未完成分片 → 残留处置逐对象证明失败或判空失败，retained，runner 不得记 OSS 清理完成。
    7. 回放（按真实运行/实例目标/持久绑定判定归属）：目标==本轮订阅锚点实例的旧选项条目，无论 Scope 标签（stack、其他用例 run_name、case、空）一律拒绝回放，标签/目标冲突优先报告；归属不明或冲突的选项条目（隔离条件见第 5 项）隔离并报告；已证明独立的其他用例选项条目（满足第 5 项独立条件）保持原有行为；已退订实例回放 → exit 4 收敛、清理 hook 不执行、无桶操作、无重复退款；退订已受理或结果不明 → 禁止盲目重放，先只读对账。
    8. 已清理：桶 NoSuchBucket → 残留处置回读收敛 cleaned，无重复删除；回放收敛。
    9. 回放前同名替换：journal 记录后桶被删除并同名重建（CreationDate 晚于绑定钉住值）→ 本用例选项条目拒绝回放（归属不明则隔离）；残留处置现场回读 CreationDate ≠ 钉住值 → 停止，保留并报告。
    10. 独占性变化：门禁通过后、退订等待期间桶转为共享或出现非本轮对象/版本 → 自动删桶已禁用；残留处置逐对象证明失败 → 整桶停止。
    11. 同前缀混入：`docker/registry/v2/blobs/` 混入非本轮产物 digest，或对象版本 LastModified 超出本轮窗口 → 逐对象归属证明失败 → 整桶停止删除（非仅跳过该键）。
    12. 回读缺证：残留处置或回放前的 GetBucketInfo/清单/可信 STS pin 回读失败 → 停止/拒绝。
    13. **等待期间被接用但仍为空（第四轮核心）**：门禁证据完整，退订等待期间其它任务接用该桶，删除时桶名/账号/地域/CreationDate/三项判空**全部不变** → 无可靠当次独占证据 → 自动删桶禁用、选项被剥离，retained（原因 exclusivity-unprovable）；断言即使身份字段全部一致也不发生任何删除。
    14. **删除前缺证**：残留处置缺少当次逐桶维护者确认，或确认过期/非本次 dispatch，或回读失败 → 整桶 retained，报告原因。
    15. **接用痕迹出现**：等待期间出现新对象/版本/删除标记/分片或桶配置变化 → 残留处置现场回读与绑定快照不符 → 立即中止，保留并报告。
    16. **确认与回读冲突**：有逐桶确认但现场回读发现 CreationDate ≠ 钉住值、桶在基线或含非本轮对象 → 确认失效，整桶 retained。
    17. **首次落盘后中断（第五轮核心）**：模拟 journal 首次持久化后立即崩溃——(a) 新版：落盘条目已剥离（无选项），恢复/回放读取已剥离命令，不从审计字段重建选项；(b) 旧版：落盘条目仍带选项（剥离前移之前写入），经 sweeper 逐条归属门禁拦截（本用例拒绝/归属不明隔离，独立条目不受影响）。
    18. **旧版与混合 journal**：同一 journal 混合新条目（已剥离、无选项）与旧条目（带选项）→ 新条目正常回放；本用例旧选项条目拒绝回放、归属不明选项条目隔离；不按参数全局拒绝（已证明独立的其他用例旧选项条目保持原有行为，见下方兼容回归）。
    19. **归属不明（真实 Scope 格式）**：选项条目 Scope 为空、回退字面量 `case`、或不能由真实注册资源经生产路径推导的 run_name（含伪造标签）；或订阅在场但锚点缺失/不完整/与持久绑定（订阅链兄弟、stack 目标）冲突；或目标与其它 fixture 绑定冲突 → 隔离可疑条目，零写入并报告，不回放也不全局拒绝。
    20. **标签/目标冲突（第六轮核心）**：混合 journal 一条带删桶参数旧命令 Scope 标为其他用例真实 run_name（如 `ecctl-e2e-<run>-acr-instance`）、目标 ID 却等于本轮订阅锚点实例 → 冲突优先拦截、拒绝回放，零 DeleteObject/DeleteBucket 并报告冲突；同 journal 其余独立条目仍正常派发（断言未误伤）。
    21. **正常其他用例（真实资源生产路径生成）**：测试条目由真实用例 YAML 经生产路径生成——`scenario.LoadDir` 读取 instance-lifecycle.yaml 与 artifact-build-rule-lifecycle.yaml（资源名/行号见第 5 项），Scope 经共享 `CaseSlug`/RunName 生产函数构造，teardown 由真实 YAML 渲染，**门禁与测试不共用手写 Scope/resource 常量**；目标为自身用例实例（≠锚点、与全部 fixture 实例集合不相交）、锚点完整 → 已证明独立，保持原行为经 fake exec 正常派发；覆盖无订阅与混合 journal，断言门禁零影响（兼容性断言，不适用本用例零删除约束）。
    22. **锚点缺失/不完整与无订阅在场兼容**：按第 5 项规则——订阅在场但锚点缺失/不完整/不可解析 → 无法证明不相交的选项条目全部隔离（fail-closed）零写入；积极证明无订阅在场（仅 instance-lifecycle 旧 journal 或仅 custom-domain/privatelink stack 节点）→ 满足独立条件的选项条目保持原行为，Scope stack/空/case 仍隔离；断言不凭 delete 命令形状推定订阅有无。
    23. **逐条跳过而非整份失败**：可疑选项条目本身通过 `journalcmd.ValidateDelete`（证明门禁非 ValidateDelete 拒绝）；门禁以 `continue` 跳过并记 Errors/Details、解码成功，同 journal 其后独立条目仍正常读取派发；断言不因 `break` 或解码错误致整份日志无法回放。
    24. **stack 归属（第七轮核心）**：混合 journal 含三 stack 节点（custom-domain/privatelink/订阅）Scope=stack 无选项 acr instance delete＋订阅锚点 → 无选项条目正常回放（门禁零影响）；Scope=stack 选项条目目标==锚点→拒绝；目标==privatelink 节点绑定实例→选项注册来源不可信，隔离零写入并报告；同 journal 独立真实用例选项条目仍正常派发（未误伤）。
    25. **旧 journal 无 additive 绑定（持久兄弟推导）**：无锚点/节点映射，订阅链兄弟 teardown（--instance <cri-id>＋run 唯一 <prefix>-ast-ns/-ast-tgt 名）证明订阅在场与锚点 → 选项条目目标==推导锚点拒绝零写入；兄弟与锚点/stack 目标冲突→可疑隔离；仅 custom-domain/privatelink stack 条目无订阅链→积极证明缺失，真实用例选项条目保持原行为。
    26. **伪造不可推导标签**：选项条目 Scope=ecctl-e2e-<run>-acr-repository-artifact-build-rule（无注册资源可推导）→ 目标≠锚点隔离、目标==锚点冲突优先拒绝，均零写入并报告；同 journal 真实 ecctl-e2e-<run>-acr-artifact-build-rule 独立条目正常派发（未误伤，防第六稿错值放过伪造标签）。
    27. **注册表加载失败**：scenario.LoadDir 失败（缺失/不可读）→ 无可推导 run_name，全部选项条目 fail-closed 隔离并报告，无选项不受影响；断言不以任何手写常量兜底。
  - 其他用例兼容回归（同第 21 项）：instance-lifecycle、artifact-build-rule-lifecycle 条目经生产路径生成、携带选项且已证明独立 → 本门禁不拦截，保持既有回放/执行行为；无订阅与混合 journal 均断言两真实用例经 fake exec 正常派发（兼容性断言，不适用本用例零删除约束）。
  - 既有 CLI 反例保留：retained exit 0 不计清理完成、failed exit 2 保留 order_id、--delete-option×--no-wait exit 1 零云调用、未知选项值 exit 1 零云调用；既有 instance_test.go 清理 hook 分支单测与 runner cleanup 超时/重试单测保持通过。纯输入错误断言零云调用；依赖当前状态的错误只允许必要只读查询并断言零写入。
  - runner 降级与回放拦截单测（fake ecctl/journal）：证据完整/不完整均降级并记原因；剥离在注册时（首次落盘前），降级后命令仍经 ValidateDelete、--timeout 30m 保留；审计字段为不可执行元数据，回放不据此重建命令；旧选项条目在 sweeper replayJournalEntries 派发前按真实运行/实例目标/持久绑定逐条拦截（按第 5 项判定）零写入，仅跳过该条目不中断整份日志；无选项条目回放不受影响；残留处置模拟（fake OSS 回读）覆盖确认缺失/过期/冲突与回读失败→零删除。instance_test.go 本轮不新增分支（hook 未改），既有测试保持通过。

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

### 清理顺序与默认 OSS 桶处置（IR252-04 续办修订，2026-12-28；第二至七轮按打回意见逐轮收紧，历轮要点见变更范围段与来源）

清理顺序（依赖逆序，全部由本轮 run 专属 fixture 承担；每个 create 注册 teardown，cleanup journal 记录并在回放时确认）：

1. 订阅规则 delete：`ecctl acr rule delete <crasr-id> --instance <cri-id> --rule-type subscription`。
2. 目标仓库 delete `--force`（含已订阅镜像）：`ecctl acr repository delete <crr-id> --instance <cri-id> --force`，轮询至 NotFound；仓库异步 DELETING 期间命名空间删除的 `DependencyViolation` 属预期，待仓库消失后重试。**删仓不等于存储已清理**：元数据移入默认桶 `recyclebin/docker/registry/v2/repositories/<本轮 ns>/<本轮 repo>/` 前缀，`docker/registry/v2/blobs/…` 残留。
3. 命名空间 delete：`ecctl acr namespace delete <本轮 ns> --instance <cri-id>`，轮询至 NotFound。
4. 实例退订 + 默认桶清理选项（本轮唯一 teardown 变更）：`e2e/fixtures/stack.yaml` 的 `acr_instance_subscription_task` teardown 由 `ecctl acr instance delete {{.acr_instance_subscription_task}} --site cn` 改为 `ecctl acr instance delete {{.acr_instance_subscription_task}} --site cn --delete-option default-oss-bucket --timeout 30m`。该选项在模板层声明清理原意；**渲染后、注册（journal 首次落盘）前即被门禁无条件剥离**，实际执行/回放的命令不含删桶选项（见证据链第 4 项）。任务记录无删除 API，随实例释放消失。
5. 桶级回读与残留处置（见下）：实例 absent 与退订回执只证明 ACR 侧清理，**不能推出 OSS 默认桶零残留**；必须逐桶回读。

**删桶前置证据链与强制校验（历轮修订见变更范围段；回放归属按真实运行/实例目标/同 run 持久绑定判定，冲突优先拦截；第六/七轮）**：

自动删桶（`--delete-option`）与残留处置（cleanup-plan）都须先证明目标是本轮新建、独占的默认桶。**桶名/账号/地域/CreationDate/三项判空只证明「是哪个桶」，不证明「本轮仍独占」**：退订等待（≤30 分钟）期间同账号其它任务可能接用同一空桶，上述字段可能全不变。证据采集前移到实例创建前；本用例自动删桶已禁用，旧选项条目在 sweeper 回放派发前逐条拦截（第 5 项），无回放路径到达删桶；唯一可能实际删除的残留处置须在执行前与每个删除阶段前**重新只读核验当前云端目标**（身份/地域/创建时间/绑定与独占性/判空），不得只比对 journal 旧记录或沿用等待前结论，并逐对象证明归属。禁用决定见第 3 项。

1. **建实例前基线（create dispatch 之前）**：acr_instance_subscription_task 的 create 执行前，runner 经 ecctl call oss ListBuckets 采集执行账号完整桶清单（MaxKeys=1000，按 continuation marker 分页到底，每页须成功且末页无 marker），将完整桶名集合、清单 SHA256、采集时间与可信 STS pin 账号记入本 run cleanup journal。基线采集失败或分页不完整 → 记基线不完整，本轮门禁永久 fail-closed（不阻塞实例创建，但删桶选项不得触发）。基线为只读 preflight，不占 live 轮次额度。
2. **创建后绑定（create 回执之后）**：实例创建成功并捕获 ID 后，绑定本轮实例与默认桶 <instance-id>-registry，将 {run_id, execution_id, instance_id, bucket, region, pin 账号, 基线摘要, run 窗口起点（create dispatch 前）, 绑定时间, **钉住 CreationDate**} 记入 journal。钉住 CreationDate 取绑定阶段首次成功 GetBucketInfo 回读值，且该次回读时刻的秒须晚于 CreationDate 的秒（同秒重读一次）；此后任何同名删除重建的 CreationDate 必然晚于钉住值，可被精确比对识别。桶名由本轮实例 ID 唯一派生；实例不可 tag，**创建归属**以 run 唯一名称＋实例 ID＋journal 绑定证明；**绑定不证明当次独占**（第 3 项）；绑定与其它 fixture/用例引用冲突或桶名出现在基线 → 记归属冲突。同时以 additive 节点映射 {node_id→instance_id} 在同一 journal 持久化写入记录 stack 其它 ACR 实例节点（acr_custom_domain_instance、acr_instance_privatelink）的实例绑定，供回放归属与不相交判定（部分回放后仍有效；旧 journal 无此映射时回退持久条目，第 5 项）。
3. **当次独占证据分析（第四轮核心）**：等待结束后、实际删除前，候选证据来源与结论——
   - `GetBucketInfo`/`GetBucketAcl`/`ListBuckets`：仅身份与配置（Owner/CreationDate/Location/ACL），无「使用中/占用任务」字段，接用不改变。
   - `ListObjects`/`ListObjectVersions`/`ListMultipartUploads` 完整分页：能发现已发生写入，但**静默接用（已绑定未写入）不留痕迹**；非版本化桶先写后删可净零变化。
   - tagging/policy/ACL/versioning 配置比对：接用者无需改动、同账号任务亦可改动；配置未变≠独占。
   - ActionTrail/OSS 访问日志：默认未开启、分钟级投递延迟，「查无事件」≠「无访问」，无法覆盖删除前瞬间且需额外授权。
   - ACR API：默认桶绑定仅 instance→bucket 方向，无法枚举其它任务/实例使用意图；非 ACR 使用不可见。
   - OSS 无租约/锁/归属原语（经 `pkg/aliyun/ossutil_metadata.go` 允许表与 OSS 2019-05-17 API 面核实）；写入式排他（如绑定时 deny-all bucket policy）无法区分共用同一执行端 RAM 身份的其它 run，且实例存活期间破坏 ACR 服务角色访问，不构成可靠证明。
   **结论：现有接口无法在删除时刻可靠证明「本轮仍独占」。** 按维护者打回意见**本测试直接禁用自动删桶**：任何自动路径不得基于身份字段与判空删除对象/版本/桶，不得回退旧删除路径。当次独占唯一可靠来源是账号所有者的**当次逐桶显式确认**（第 6 项），仅用于获授权 cleanup-plan 残留处置，自动路径不可得。
4. **自动清理触发门禁（注册时剥离，无条件降级）**：runner 在本 fixture teardown 渲染/注册阶段——`vars.Render` 渲染后、渲染命令首次写入任何可执行/可回放形态（`cl.push` 注册→`appendJournalItemLocked` 持久化）之前——**无条件剥离 `--delete-option default-oss-bucket`**，仅作用于 `acr_instance_subscription_task` 节点。覆盖注册/持久化/恢复/执行：cleanupItem 与 manifest 的 Teardown 自始即剥离后命令，journal 自始不含删桶选项，无「先带选项落盘、dispatch 前再剥离」中间态；崩溃恢复与回放只读已剥离条目，绝不从审计字段重建选项。剥离后命令仍经 `journalcmd.ValidateDelete`，`--timeout 30m` 保留。**原意与 retained 原因只进不可执行审计字段**：结构化元数据（该节点声明 default-oss-bucket、已落盘前剥离、retained 原因 exclusivity-unprovable＝自动删桶禁用：删除时刻无可靠当次独占证据），非命令字符串。实例照常退订，**零对象/桶删除**，桶保留并报告至 run 报告与 journal。基线/绑定证据回读（第 1/2 项）仍记录；回读失败或归属冲突记附加 retained 原因并阻断残留处置（第 6 项）。降级无条件：不依赖身份校验/pin 是否可得，即使配 pin 也不启用自动删桶。门禁校验读取记 preflight，清理后回读记 cleanupReadback。**无回退**：剥离后命令不含选项，hook 不触发；旧选项条目在 sweeper 回放派发前逐条拦截（第 5 项）；本测试无任何路径到达旧删除逻辑。
5. **journal 回放（第七轮：真实资源名＋生产路径单一推导＋同 run 持久绑定 stack 归属，冲突优先拦截，不按参数全局拒绝）**：新条目注册时已剥离（第 4 项），journal 自始不含可执行删桶选项。对旧版本/混合 journal 遗留的**旧条目**（剥离前移之前写入、命令仍带 --delete-option default-oss-bucket），在 e2e/internal/sweeper/sweeper.go replayJournalEntries **实际派发路径逐条**判定归属并拦截；不得仅靠 journalcmd.ValidateDelete，不得解码时报错使整份日志无法回放。
   - **真实 Scope 与资源名（主干 5ae86f96 代码事实，非 report/model.go:242 旧注释）**：用例条目 Scope=run_name——runner/runner.go:1571 run_name=opt.RunName+"-"+caseSlug(s.Resource)，RunName="ecctl-e2e-"+RunID（e2e/cmd/ecctl-e2e/main.go:138,313），caseSlug /→-（runner/util.go:162–164）；run_name 缺失时 caseScope 回退 case（runner/util.go:166–170）。仅 stack fixture teardown Scope="stack"（runner/runner.go:1351）。**真实资源名（YAML 核实）**：instance-lifecycle.yaml:9 acr/instance→ecctl-e2e-<run>-acr-instance；artifact-build-rule-lifecycle.yaml:15 acr/artifact-build-rule（teardown :38–40 带选项）→ecctl-e2e-<run>-acr-artifact-build-rule（**无 repository 段**，第六稿误加已统一修正）。**单一生产推导**：e2e/internal/scenario 导出 CaseSlug（叶子包，sweeper 新增导入无环），runner/util.go caseSlug 委托同一函数；门禁可推导 run_name 集合＝scenario.LoadDir 遍历真实用例 YAML 取 resource＋同一函数与本 journal RunID 构造，**门禁与离线模拟均禁止手写 Scope/resource 常量**；ecctl-e2e-<run>-acr-repository-artifact-build-rule 无任何注册资源可推导，属伪造标签。**Scope 非唯一用例名，非 stack≠其他用例**：带删桶参数旧命令可标其他用例 run_name 而目标==本轮订阅实例（标签/目标冲突），须冲突优先拦截。
   - **同 run 持久绑定来源（stack 归属依据，禁命令形状推定）**：stack.yaml acr_custom_domain_instance（:450）、acr_instance_privatelink（:473）、acr_instance_subscription_task（:493）同为 Scope=stack acr instance delete（flag 差异见来源），旧条目无节点 ID，**命令形状不能推定订阅有无**。绑定按优先级：(a) 新 journal additive——订阅锚点（第 2 项）＋stack 实例节点映射 {node_id→instance_id}（与锚点同一持久化写入，部分回放后仍有效）；(b) 持久条目（新旧通用）——订阅链兄弟 teardown（namespace <prefix>-ast-ns/repository/rule，stack.yaml:506–556，持久带 --instance <cri-id>，<prefix>=resourcePrefix(RunName) run 唯一）证明旧 journal 订阅在场与锚点；全部 Scope=stack acr instance delete 目标构成剩余 stack 实例集合（仅用于不相交，不用于有无）。来源冲突（锚点 vs 兄弟 vs stack 目标）→可疑。**订阅在场＝锚点或订阅链兄弟存在**；「无订阅在场」须积极证明缺失（无锚点且无兄弟），不得凭 delete 形状或其缺失推定。
   - **落点与跳过语义（最小改动）**：门禁在 replayJournalEntries 循环内——条目读取、Scope/Teardown 同一性比对与 validateTeardown（journalcmd.ValidateDelete）之后、任何副作用或派发（deleteCommand:=entry.Teardown、execpkg.Run，sweeper.go:613/791）之前——调 journalcmd 新增选项/目标解析助手与归属判定。命中本用例/可疑 → result.Errors++、result.Details 记原因、continue **仅跳过该条目**（沿 retainHistoricalVolume/volumeBlocked 先例）；**不 break 整份、不解码失败、不把选项变 ValidateDelete 拒绝**（ValidateDelete 失败会 break 使其后条目无法回放，门禁不能寄生其上）。无选项与已证明独立条目走原检查派发，行为零变化。runner 进程内清理只执行本次注册（已剥离）条目；持久旧条目唯一再执行路径 ecctl-e2e sweep replay→ReplayJournalWithOptions→replayJournalEntries，门禁逐条生效。
   - **判定顺序（真实运行→实例目标→同 run 持久绑定，冲突优先）**：
     1. 真实运行：journal 身份元数据（RunID/ExecutionID/RegionRole/Region/Surface/EcctlBin+SHA256）经 validateJournalIdentity 与回放参数核对；条目 ExecutionID/Region/RegionRole 与 journal 一致。不符→可疑。
     2. 实例目标：shlex 解析 acr instance delete 唯一位置实例 ID（canonical 形态、cri- 前缀）；选项兼容 --delete-option default-oss-bucket 与 --delete-option=default-oss-bucket。无法解析/目标缺失/非 canonical/别名/未知选项值→可疑（fail-closed）。
     3. 持久绑定解析：按上述来源解析锚点、节点映射、剩余 stack 实例集合、订阅在场；scenario.LoadDir 加载失败→无可推导 run_name，全部选项条目 fail-closed 隔离并报告（无选项不受影响）。绑定冲突→可疑。
   - **属于本用例→拒绝回放（目标优先，与 Scope 无关）**：目标==订阅锚点实例 → 拒绝该选项条目（零写入）记 retained 原因；即使 Scope 标其他用例 run_name/case/空也成立，标签/目标冲突优先报告。含门禁前崩溃留下的选项条目。
   - **Scope=stack 选项条目→拒绝或隔离，绝不派发**：无 stack 节点合法持久化删桶选项（订阅节点首次落盘前剥离，custom-domain/privatelink 任何版本未声明）。目标==锚点→拒绝；其余（含映射证明属其它 stack 节点）→选项注册来源不可信，隔离零写入并报告。兼容约束：将来其它 stack 节点合法引入选项须同步更新门禁与模拟。
   - **归属不明/冲突→隔离**：携带选项且任一成立→隔离零写入并报告，不回放不全局拒绝：订阅在场但锚点缺失/不完整/与兄弟或 stack 目标冲突、目标无法证明与锚点不相交；目标与其它 fixture 绑定冲突；Scope 空/case/不等于真实资源生产推导 run_name（含伪造 repository 标签）；run 元数据或目标解析失败；注册表加载失败。
   - **已证明独立→保持原行为**：同时成立→其他用例合法条目，保持既有回放/执行：锚点存在且完整（或积极证明无订阅在场）；目标≠锚点且与全部 fixture 实例集合（节点映射 ∪ 全部 Scope=stack delete 目标 ∪ 订阅链 --instance 目标）不相交；Scope 恰等于真实用例 YAML resource（acr/instance、acr/artifact-build-rule 等合法用选项用例）经共享生产推导与本 journal RunID 构造的 run_name；run 元数据一致。桶名由实例 ID 唯一派生，目标不相交即不可能删本轮订阅默认桶。**积极证明无订阅在场**（无锚点且无兄弟，如仅 instance-lifecycle 旧 journal 或仅 custom-domain/privatelink stack 节点）：满足 run 元数据一致、目标可解析、Scope 真实推导、与剩余 stack 实例集合不相交的条目保持原行为；Scope stack/空/case/不可推导仍隔离。订阅在场但锚点不可解析→无法证明不相交的选项条目全部隔离（fail-closed）。RunName/Scope 推导或真实资源集合将来变化须同步更新门禁与模拟（兼容约束）。
   journal 旧回执只作绑定锚点与审计证据，不作当前状态依据；审计字段绝不重建可执行命令。退订回放另受 R239-05 约束（见幂等/失败处理）：受理或结果不明禁止盲目重放、先只读对账；已释放实例回放 exit 4、清理 hook 不执行，不会经回放清桶或重复退款。
6. **残留处置共用同一证据链＋当次逐桶确认**：执行 Agent 的 cleanup-plan 复用 journal 基线与绑定锚点，执行前与每个删除阶段前重新只读回读当前目标并逐项复核（身份/地域/CreationDate==钉住值/不在基线/逐对象归属证明/三项判空）。**当次独占证据**：每次删除 dispatch 前须取得维护者针对本次删除的逐桶显式确认（绑定 {run_id, instance_id, bucket, region, CreationDate 钉住值, 本次 dispatch}，等待结束后发出、仅对当次 dispatch 有效），确认后再次现场回读确认目标未变化；缺失/过期（非本次 dispatch）/与回读冲突/无法回读 → 整桶保留并报告原因，零删除，不计清理成功，不得沿用等待前结论或 journal 旧回执。接用检测尽力而为（新对象/版本/删除标记/分片或配置变化→立即中止）；静默接用无法经 API 发现，故自动路径禁用、残留路径依赖当次逐桶确认。退订与退款单独对账（见下），不得盲目重放。

**`--delete-option default-oss-bucket` 的使用条件**（契约见 `docs/design/acr/instance.md` 第 6 版，主干已实现；本轮不改 CLI 命令面、spec schema 与 hook）：

- 作用域：仅本轮 run 专属订阅任务实例（`{{.resource_prefix}}-ast`，`--spec advanced --period 1 --site cn`，默认 `--default-oss-bucket=true`）及其自建默认桶 `<instance-id>-registry`（归属证明见证据链第 2 项）。**不得**把选项加到其它 fixture 节点（privatelink、custom-domain 等）或共享实例，不扩大共享 fixture 默认删除范围；存量/共享/归属不明/含非本轮对象的桶一律保留并报告。
- 时序（主干契约）：`delete_to_absent`（BSS RefundInstance，`ImmediatelyRelease=1`）→ `deleted_after_delete` list 探针等待实例从 ListInstance 消失 → `delete_option_cleanup` hook → `delete_option_results` 分开报告；清理严格后置于实例释放，`--delete-option`×`--no-wait` 互斥（exit 1 零云调用）。已退订实例**不能**再单独调 `instance delete --delete-option default-oss-bucket` 清桶（会先再次 RefundInstance）。**本 fixture 选项注册时已剥离，hook 不触发、无 `delete_option_results`**；退订与释放回读照常。
- 删除条件：**自动路径已禁用**（第 3/4 项），无论身份/判空是否通过本测试不自动删除对象/版本/桶。残留处置删除条件见第 6 项与「残留处置」节（身份证据链＋逐对象归属证明＋三项判空＋**当次逐桶维护者确认**，每删除阶段前现场回读一致）；任一缺失/失效/冲突/无法回读 → 整桶保留并报告，不计清理成功。
- 执行端身份前提（当前事实，非缺陷）：获准执行端为 External credential_process profile 且未配 `expected_account_id`，runner 仅对 Volume/Template/Quota/Team 绑定路径注入 `ECCTL_EXPECTED_CREDENTIAL_IDENTITY`，普通 ACR stack teardown 不注入 → `PinnedAccountID()==""`；主干 hook pin 不可得时对桶保守 retained（其它 fixture/手工命令既有行为，本轮不改）。**本测试自动删桶禁用不依赖该保守行为**：即使配 pin、身份可核验，自动路径仍因无可靠当次独占证据禁用（第 3 项）；桶级零残留由执行 Agent 按 cleanup-plan 获授权并取得当次逐桶确认后完成。
- `--timeout 30m` 伴随修改（显式披露，沿 R239-05）：退订受理到释放异步且耗时不稳定（历史约 58 秒～15.5 分钟），超 deleted_after_delete 默认 300s waiter 时命令以 WaitTimeout 结束、清理 hook 不执行。仅本 fixture teardown 设 --timeout 30m（runner cleanupCommandTimeout 对 --timeout>=10m 取 waiter+1 分钟=31 分钟外层预算），不改 instance.yaml 300s 公共默认/CLI 默认值/其它 fixture。若维护者只批准追加选项不批准 --timeout，退订等待超时的桶残留仍由 cleanup-plan 兜底，验收不变。

**幂等**：

- 桶已不存在：GetBucketInfo、任一项判空探测或 DeleteBucket 返回 NoSuchBucket → status=cleaned（exit 0），重复执行安全。
- 实例已释放后重放 teardown：RefundInstance 返回 HTTP 400 ResourceNotExists → 引擎通用 NotFound（exit 4），runner/journal 视为「已不存在」收敛；delete 工作流在 binding 处终止，**清理 hook 不再执行**，故 journal 回放不会清桶也不会重复退款。
- ClientToken 由引擎每次调用随机生成（非跨调用确定值），不承诺服务端跨调用幂等；退订已受理或结果不明时禁止盲目重放（见 journal 规则）。

**失败处理**：

- retained（runner 门禁降级 exclusivity-unprovable；残留处置当次确认缺失/过期/冲突、归属无法核验/不符、桶非空、回读失败；主干 hook 既有原因归属无法核验、服务端 BucketNotEmpty 等）→ 保留桶并报告 bucket 与 reason；runner 记 cleanup ok 但**不得据此宣告 OSS 清理完成**，须按 cleanup-plan 逐桶回读处置。retained 一律不计清理成功。
- `failed`（OSS/客户端错误，如 `AccessDenied`、ossutil 运行时缺失、凭证解析失败）→ `DeleteOptionCleanupFailed`，exit 2，detail 保留 `id`/`order_id`/`bucket`/`reason`，`actions[]` 保留原始 code/message/request_id；runner 记 cleanup failure 并保留 journal 条目，人工诊断后补清理，不静默跳过。
- 退订本身失败（直销/产品支持限制、配额、`ExistRefundingOrderError` 等）→ 保留 RequestId 与原始错误，人工 Gate 交维护者；实例未确认释放前不得清桶。
- runner 重试边界：仅命中瞬态标记（如 `DependencyViolation`、`IncorrectInstanceStatus`）按 5/10/15/30/30s 最多 5 次退避重试；`failed`/`WaitTimeout` 不在重试词表，按失败记录。
- journal 规则（沿 R239-05）：退订一经受理或结果不明，该实例条目禁止 sweep replay 盲目重放；先只读对账（acr instance get/list＋BSS QueryOrders/GetOrderDetail），确认实例 INSTANCE_NOT_EXIST 且退款订单归属本轮后标注已对账收敛（保留证据，不重放退订）。桶清理不得通过对已退订实例再调 instance delete --delete-option 完成。

**清理凭据与权限**（真实账号、RAM 身份、profile 与私有配置路径仅存私有执行配置与证据，本文一律占位符）：

- 身份：与退订/用例同一获准执行端 profile `<executor-profile>`（External credential_process，ECCTL_ALIYUN_CONFIG_PATH=<private-aliyun-config-path>），可信 STS pin <account-id>/RAMUser <ram-user-id>；执行前重新回读可信 STS 并与原 pin 逐项比对，不一致即停止交维护者。OSS 数据面经同一 profile 的 ossutil 运行时承载，地域取桶所在地域 endpoint。
- 退订与等待：`bss:RefundBatchRemainRefund`、`cr:ListInstance`（实例释放回读另需 `cr:GetInstance`）。
- 桶清理（残留处置，获授权后）：`oss:GetBucketInfo`、`oss:ListObjects`、`oss:ListObjectVersions`、`oss:ListMultipartUploads`、`oss:DeleteBucket`、`oss:DeleteObject`（逐版本）、`oss:ListBuckets`（run 前基线与清理后复核）。本轮自动删桶禁用，这些权限仅用于获授权 cleanup-plan。
- 退款对账（只读）：`bss:DescribeOrderList`（QueryOrders）、`bss:DescribeOrderDetail`（GetOrderDetail）。

**删除后实例及桶回读与退款核验**（cleanup-plan 验收，逐项留证）：

1. 实例：`ecctl acr instance get <cri-id>`（必要时 `list`）只读轮询至业务码 `INSTANCE_NOT_EXIST` 确认释放（按响应业务码判定，不假定 exit 4）；未确认释放前继续等待/复查，不重复退订。
2. 退款：取退订输出 order_id（RefundInstance Data.OrderId），只读 GetOrderDetail（OrderId）核对 InstanceIDs 含本轮实例；order_id 未取到时按 OrderType=Refund、ProductCode=acr、ProductType=acr_ee_public_cn（--site cn）与覆盖 teardown 受理时间（留缓冲）的时间窗分页 QueryOrders（默认仅查最近 1 小时）定位候选订单再逐一 GetOrderDetail。PaymentStatus 官方可为 NULL（历史观测 Paid），不把 Paid 作唯一判据；**不得为核对而调用 RefundInstance**。
3. 桶：`ecctl call oss GetBucketInfo --request '{"Bucket":"<instance-id>-registry"}' --region <region> --output=json` 回读 NotFound（NoSuchBucket，kind=not_found，exit 4）为桶级清理完成判据；再以 ListBuckets 全量（MaxKeys=1000 分页到底）复核目标桶消失。本轮选项已剥离无 delete_option_results，NotFound 须经获授权 cleanup-plan（含当次逐桶确认）达成。主干其它路径 delete_option_results[0].status=cleaned 只是命令侧结论，仍须独立回读。
4. 结论表述：逐桶回读后才可记「OSS 默认桶零残留」；实例 absent + 退款已核验 + journal errors=0 只证明 ACR 侧清理。
5. 只读检查分类：身份/归属/基线核对记 `preflight`，清理结果回读记 `cleanupReadback`，单列审计，不占每操作三轮实测额度、不授予 live-pass；兼做功能验证的读取计 live。
6. 验收处理与原验收缺口（如实列出）：原验收为「teardown 追加 --delete-option default-oss-bucket＋一次获授权 live 按 cleanup-plan 清理并回读桶 NotFound」。本设计下：
   - fixture teardown 模板追加 --delete-option default-oss-bucket 与 --timeout 30m（模板层满足「追加选项」字面、保留清理原意）；但选项注册时（首次落盘前）无条件剥离，**实际执行/回放的 teardown 永不携带删桶选项**，hook 不触发、无 delete_option_results。若把原验收理解为「执行态 teardown 实际携带选项并自动删桶」，本设计不满足——此为如实缺口。
   - 桶 NotFound 回读不靠自动选项，而靠获授权 cleanup-plan（含当次逐桶维护者确认）；须单独 live 授权与逐次 dispatch 逐桶确认。无法取得确认或证据不足 → 桶保留并报告，验收记未完成交维护者，不计成功、不伪造回读。
   - 本轮 live 未授权；原验收「一次获授权 live 运行」仍待单独授权（见授权边界）。
   上述缺口如实记录，不伪造自动删桶成功，retained 不计清理成功。

**残留处置（获授权后的 cleanup-plan，执行 Agent）**：

- 触发：门禁降级（选项被剥离，本轮常态）、retained，或退订等待超时，且桶仍存在。
- **当次逐桶独占确认（每次删除 dispatch 前必需）**：沿用第 6 项契约——维护者针对本次删除的逐桶显式确认（绑定 {run_id, instance_id, bucket, region, CreationDate 钉住值, 本次 dispatch}，等待结束后发出、仅对当次 dispatch 有效），确认后再次现场只读回读确认目标未变化；缺失/过期/冲突/无法回读 → 整桶保留并报告，零删除，不计清理成功，不得沿用等待前结论或 journal 旧回执。接用检测尽力而为（新对象/版本/删除标记/分片或配置变化→立即中止）；静默接用无法经 API 发现，故自动路径禁用、残留路径依赖本确认（第 3 项）。
- 归属证据链（与第 2 项绑定同源，执行前现场重新只读回读，不得只比对 journal 旧记录）：桶名=本轮实例 ID+`-registry`；新鲜 GetBucketInfo Owner.ID=可信 STS pin 账号（执行前重读比对）、Location=oss-<配置地域>、CreationDate 在本轮窗口**且精确等于钉住值**（不等即同名重建，停止）、不在建实例前 ListBuckets 基线（复用 runner 基线，不另设手工清单）。无法核实/基线不完整/同名替换/归属冲突 → 不得删除对象或桶，保留并报告。
- 逐对象归属与独占性证明（第三轮核心；docker/registry/v2/ 为共享前缀，前缀命中不构成归属证据）：先 ListObjects/ListObjectVersions/ListMultipartUploads 分页到底并断言 IsTruncated=false（任一页失败即缺证），建立全部键/版本/删除标记/未完成分片完整清单，再逐项证明——
  1. 仓库级键：docker/registry/v2/repositories/ 与 recyclebin/docker/registry/v2/repositories/ 下全部键须位于本轮 ns/repo 路径；出现其它 ns/repo 路径即混用。
  2. blob 级键：docker/registry/v2/blobs/sha256/<xx>/<digest>/… 的 digest 须属本轮产物 digest 集合；集合由本轮 ns/repo（含 recyclebin）_manifests/_layers/ 链接文件引用的 digest 与本轮 run journal 登记的产物 digest（订阅 per-Tag 结果、构建记录）构成。链接元数据缺失且 journal 无记录的 digest 视为无法归属。
  3. 版本与时间：每个对象版本（含删除标记）LastModified 须落在本轮窗口（不早于 run 窗口起点、不晚于本次清单回读时刻）；超窗版本视为其它轮次混入。
  4. 分片：每个未完成分片上传的键须位于本轮 ns/repo 的 _uploads/ 范围且可归属本轮写入；否则无法证明。
  任一项无法证明或混用 → **整桶停止删除**（非仅跳过该键）：零删除，保留并报告，不计清理成功。证明回执（清单摘要、digest 集合、逐项结论）记入 run 记录；全部通过后才允许执行。
- 执行：当次逐桶确认有效 → 逐版本 DeleteObject（非版本化桶 VersionId=null）→ 三重空桶探测（ListObjects KeyCount=0 且 Contents 空、ListObjectVersions 无 Version/DeleteMarker、ListMultipartUploads 无 Upload，三者 IsTruncated=false）→ DeleteBucket 前再次现场回读 GetBucketInfo 复核 Owner/地域/CreationDate==钉住值、清单无新增越界键/版本/分片、当次确认仍对应该 dispatch → DeleteBucket → GetBucketInfo 回读 NotFound → ListBuckets 复核。任一阶段回读失败/目标变化/确认失效/出现无法归属项 → 立即中止后续删除，保留并报告。
- 边界与授权门控：仅限本轮专属实例的本轮自建默认桶；共享/既有/归属不明/含非本轮对象的桶一律保留并报告，不猜测归属、不触碰其它账号/其它工作项资源。任一步失败保留 RequestId 与已完成步骤，状态维持未完成交维护者。
- **本轮授权边界（2026-12-28 回执及第二至七轮打回意见）**：仅离线设计与实施——更新本清理章节、按原卡重新送审、设计批准后修改该 fixture teardown 与最小 runner 注册剥离/journal additive 字段/sweeper 回放归属门禁并完成离线回归。**不授权**云调用/付费/实测/退订/删桶/清理重放/合并/发版；设计批准≠执行授权。live 验收（一次获授权 live 按 cleanup-plan 清理并回读桶 NotFound）须执行前列明执行身份/地域/预算/本轮资源归属，单独申请实测及退订与默认桶清理授权，删除前取得当次逐桶独占确认。30 分钟等待（--timeout 30m）仅限本 fixture，不改公共默认。

授权执行端：live_e2e 阶段 Agent，可信 STS 身份 pin（测试账号），私有配置中的明确地域（primary 地域即可；桶级操作须用桶所在地域 endpoint）；预算上限 = 1 实例 × 1 个月订阅 + ≤1 个镜像存储，**默认桶在删除前持续产生存储费用**，残留处置须计入预算与清理范围。每个变更操作 live 轮次上限 3（复现、一次诊断、最终公开验证）；只读 preflight/cleanupReadback 单列审计，不占该额度。本轮（IR252-04）live 未授权，须按上方授权门控单独申请。

门禁：先 `make -C e2e lint`；public runner `--ecctl-bin e2e/bin/ecctl-public --surface public`；live 仅跑变更操作（create/get/list）及必要依赖，逐项 live-pass、无新增 offline/invalid、清理已确认。本轮 live delta = 订阅任务 fixture 的退订清理路径（实例 absent + 退款对账 + 默认桶 NotFound 回读）；用例 YAML 未改，本资源 create/get/list 的既有 live-pass 与指纹不变。

## 待核实契约（live 首轮实证，不做推测性映射）

1. 任务级 TaskStatus/TaskResult 终态枚举：官方仅示例 RUNNING/SUCCESS，per-Tag Status 示例 COMPLETED；waiter target/failure 按实测落地。
2. CreateArtifactSubscriptionTask 触发任务的 TaskType 取值（预期 MANUAL；文档示例 AUTO 为定时任务）。
3. 不存在 TaskId 的 Get/List/GetResult 业务码与 NotFound 归一。
4. 规则创建是否立即触发 AUTO 任务（rule.md 遗留问题）与并发任务限制：若 AUTO 运行中 MANUAL create 被拒，e2e 先等 AUTO 终态再触发，按实测断言。
5. ListArtifactSubscriptionTask 服务端是否忽略 PageNo/PageSize（规则族先例：ListRepoBuildRule 忽略分页）。
6. 任务执行的实例版本支持（Basic 未实证；E2E 用 advanced）。

## 来源

- [CreateArtifactSubscriptionTask](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createartifactsubscriptiontask)（InstanceId/RuleId 必填、TaskId 响应、授权信息）
- [GetArtifactSubscriptionTask](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getartifactsubscriptiontask)（InstanceId/TaskId 必填、扁平响应字段）
- [ListArtifactSubscriptionTask](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listartifactsubscriptiontask)（InstanceId 必填、PageNo/PageSize 可选、Tasks/TotalCount）
- [GetArtifactSubscriptionTaskResult](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getartifactsubscriptiontaskresult)（InstanceId/TaskId 必填、PageNo/PageSize 可选、TaskResults per-Tag 字段）
- 固定元数据锁 aliyun/aliyun-openapi-meta@aeefa223（cr/2018-12-01 127 操作；上述 4 任务 API 参数必填性/类型/响应 2026-12-18 本地逐项与官方文档核对一致；任务族无 Delete/Cancel/Update API）
- 元数据锁前移复核（2026-12-28，基线 7038b7fe）：锁前移至 aliyun/aliyun-openapi-meta@0ad5159c（PR #288），make metadata-prepare 离线核对 cr/2018-12-01 仍 127、bssopenapi/2017-12-14 94；4 任务 API 契约未变、任务族仍无 Delete/Cancel/Update；RefundInstance/QueryOrders/GetOrderDetail 在锁内。aeefa223 为历史核验，非当前主干。
- 主干前移复核（第二/四/五轮，origin/main f2f873f8→6e6075f3→5ae86f96）：第二/四轮 manifest/stack.yaml/instance.go/instance.yaml 与本文件未变；第五轮增量仅 acr.event-rule 与元数据批次（锁 0ad5159c→ce2b8b2f，cr/2018-12-01 仍 127、不涉 cr），API 契约结论续成立。各轮仅 E2E 清理契约修订。
- 主干复核（第六/七轮，origin/main 5ae86f96，第七轮未变）：钉住 Scope/回放/stack 归属代码事实（runner.go:1571/1351/1036、util.go:162–170、main.go:138,313、sweeper.go:316/613/791、journalcmd/delete.go:17、report/model.go:242 旧注释不符，详见清理章节第 5 项）。第七轮核实并修正误加 repository 段（真实资源名/YAML 行号/run_name 见第 5 项）；stack 归属 stack.yaml:450/473/493 三节点同形（custom-domain --region ap-southeast-1/privatelink --timeout 30m/订阅裸 --site cn）、旧条目无节点 ID、订阅链兄弟 :506–556 持久 --instance、scenario 叶子包 sweeper 可导入 LoadDir+CaseSlug 无环、ReplayOptions.RunID 可用。仅设计修订，无 API 契约变化。
- [Issue #252](https://github.com/aliyun/elastic-compute-control-cli/issues/252)（目标、范围与验收、承接 #147 / 关联 #246）
- [acr.rule 设计](docs/design/acr/rule.md)（订阅规则契约、实例新建指示、DOCKER_HUB 单标签前置先例）
- Harness Memory eb5258f1（#244/#243 live 实测：订阅规则 NOT_EXIST 码族、Basic 能力边界、规则族分页忽略先例）
- 制品订阅用户指南页本轮公开检索未命中（内置搜索不可用、候选 URL 404）；版本前提以 API 文档与实测为准，已列待核实项。
- 默认桶处置契约与先例（本轮清理章节依据）：
  - [acr.instance 设计](docs/design/acr/instance.md)（第 6 版 --delete-option default-oss-bucket 归属证据链/三项判空/cleaned/retained/failed 与退出码/RAM 授权/--no-wait 互斥）
  - [acr.instance.privatelink-endpoint-service 设计](docs/design/acr/instance-privatelink-endpoint-service.md)（R239-05：退订受理与释放异步、历史 58 秒～15.5 分钟、--timeout 30m 先例、QueryOrders/GetOrderDetail 退款对账与 PaymentStatus 可 NULL、退订条目禁盲目重放）
  - [acr.repository.artifact-build-rule 设计](docs/design/acr/repository-artifact-build-rule.md)（删仓后 recyclebin/ 元数据与 blob 残留、External profile 选项保守 retained、执行 Agent 归属证据链清理先例）
  - [ACR 包年包月退款说明](https://help.aliyun.com/zh/acr/product-overview/refund-policy)（退订后对应 OSS 存储不默认删除）
  - [ACR 自定义 OSS Bucket 存储说明](https://help.aliyun.com/zh/acr/user-guide/configure-ram-access-control-when-using-a-custom-oss-bucket)（默认桶由 ACR 经服务关联角色创建、命名 <ACR实例ID>-registry、位于用户账号下）
  - OSS 数据面 API（官方版本 `2019-05-17`，经 ossutil 运行时承载）：[GetBucketInfo](https://help.aliyun.com/zh/oss/developer-reference/getbucketinfo)、[ListObjectsV2](https://help.aliyun.com/zh/oss/developer-reference/listobjectsv2)、[ListObjectVersions](https://help.aliyun.com/zh/oss/developer-reference/listobjectversions)、[ListMultipartUploads](https://help.aliyun.com/zh/oss/developer-reference/listmultipartuploads)、[DeleteBucket](https://help.aliyun.com/zh/oss/developer-reference/deletebucket)（服务端再次校验空桶）、[DeleteObject](https://help.aliyun.com/zh/oss/developer-reference/deleteobject)、[ListBuckets](https://help.aliyun.com/zh/oss/developer-reference/listbuckets)
  - OSS 接口面核实（第四轮）：ossutil_metadata.go 允许表与 OSS 2019-05-17 API 面均无租约/锁/归属/「使用中」原语，GetBucketInfo 仅身份与配置；身份字段与判空不证当次独占（第 3 项）。
  - BSS 退订与订单对账（`bssopenapi/2017-12-14`）：[RefundInstance](https://help.aliyun.com/zh/user-center/developer-reference/api-bssopenapi-2017-12-14-refundinstance)、[QueryOrders](https://help.aliyun.com/zh/user-center/developer-reference/api-bssopenapi-2017-12-14-queryorders)、[GetOrderDetail](https://help.aliyun.com/zh/user-center/developer-reference/api-bssopenapi-2017-12-14-getorderdetail)
  - #252 历史 live 与 followup 私有执行记录（脱敏，不含真实标识）：R1/R4 实例与 ACR 侧清理回执、followup OSS 只读核实（三个 run 专属默认桶各 23 个对象版本残留，键仅限 docker/registry/v2/blobs/ 与该轮 ns/repo 的 recyclebin/）、R7 B1 维护者授权后逐桶清理并回读 NotFound。原始证据存执行端私有任务目录，不入仓库。

schema_version: 1