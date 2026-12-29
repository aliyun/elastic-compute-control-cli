# acr artifact-subscription-task

资源：ACR 企业版制品订阅任务（按制品订阅规则触发的一次性订阅执行记录，含 per-Tag 订阅结果）

优先级：P2（承接 #147，关联 #246）

规范资源 ID：`acr.artifact-subscription-task`（产品级资源，**无父资源**；实例是普通定位参数 `--instance`，沿用维护者 2026-12-14 对 `acr.rule` 的收敛决策，不以 instance 作父资源嵌套）。spec 文件 `specs/acr/artifact-subscription-task.yaml`。

别名：`ast`（资源名首字母缩写；ID 前缀 `crast-` 不适合做命令别名）。别名只作为输入捷径，schema、自省与文档索引仍使用 canonical 资源名。

API 产品码：`cr`；API 版本：`2018-12-01`；风格：RPC（query 参数，HTTP|HTTPS，GET|POST）。固定元数据锁 `aliyun/aliyun-openapi-meta@aeefa223`（`internal/openapimeta/manifest.json`）已含 `cr/2018-12-01`（127 操作），本资源 4 个目标 API 全部在锁内，参数必填性、类型与响应字段已逐项与官方帮助文档核对一致（2026-12-18 本地抓取）。

kind：`regional`；identity.field：`id`；identity.prefix：`crast-`；output_root：one=`task`、many=`tasks`。

本文件只描述 interface 级命令设计：每个操作对应哪些 ACR API、参数契约与输出归一；不展开完整 flag 与输出结构，最终字段名与参数细节在资源 spec 中定义。

## 设计目标与范围

覆盖按 RuleId 触发单次制品订阅、按 TaskId 追踪任务与结果：

| 操作 | API | 说明 |
| --- | --- | --- |
| `create` | CreateArtifactSubscriptionTask | 按订阅规则触发一次性订阅任务，默认等待终态并回读任务视图 |
| `get` | GetArtifactSubscriptionTask（+ `--with-results` 时 GetArtifactSubscriptionTaskResult） | 任务详情；`--with-results` 附带 per-Tag 订阅结果 |
| `list` | ListArtifactSubscriptionTask | 实例内任务分页列表 |

**无 `update`/`delete`**：固定元数据与官方 API 目录中任务族仅上述 4 个 API，无 Delete/Cancel/Update。任务记录是不可变的执行历史，无删除语义（先例：acr.instance.endpoint 无 delete），随实例释放消失，无独立清理 API；E2E 的 ACR 侧清理以实例退订为终点，但**实例退订不删除默认 OSS Bucket**，桶级残留须按「验证与清理」默认桶处置单独核验与清理（IR252-04）。

**区分任务提交成功与制品实际同步成功**（Issue 验收核心）：

- 提交成功 = CreateArtifactSubscriptionTask 返回 `IsSuccess=true` 且带 TaskId，记录在 `actions[]`。
- 同步成功 = 任务到达成功终态（`task_status` 终态且 `task_result=SUCCESS`），per-Tag 结果经 `get --with-results` 逐项核对。
- `create` 默认等待终态后回读任务视图；同步失败终态以结构化错误 `WaitFailed`（exit 2）退出，TaskId 与提交动作仍保留在输出/actions[]，可继续 `get` 编排。
- `--no-wait` 提交成功即返回（任务可能仍在 RUNNING），供编排方自行轮询。

不在本期范围：

- 订阅规则 CRUD（`acr.rule --rule-type subscription` 已交付，本资源仅作前置引用）。
- AUTO 定时任务的调度配置（属规则侧行为）；订阅加速 Accelerate（公测能力，规则侧默认不启用）。
- `--filter`：ListArtifactSubscriptionTask 无任何服务端筛选参数，v1 不做客户端派生过滤；如后续需按 task-status/task-type 筛选，以 resource_update 增加并登记。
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
- 输入：--instance（必填，cri- 前缀校验）、--rule（必填，映射 RuleId，crasr- 前缀校验）。前缀/必填不符 exit 1，不产生云调用。规则须已存在（可先经 ecctl acr rule get/list --rule-type subscription 取得）；本资源不做 rule 存在性隐式预检，云侧拒绝原样透传。
- 响应：`Code`、`IsSuccess`、`RequestId`、`TaskId`（`crast-` 前缀）。`IsSuccess=false` 或 `Code!=success` 经通用 caller 归一 CloudAPIError（exit 2）透传。
- 异步等待：默认 waiter 轮询 GetArtifactSubscriptionTask，interval 5s、timeout 600s（订阅需拉取镜像，慢于规则 CRUD；`--timeout` 可覆盖）。目标终态 `COMPLETED`、失败态 `[FAILED]`、pending `task_status=RUNNING`——任务级终态枚举官方未完整文档化（见待核实契约），live 首轮实证后按实测落地，不做推测性映射。失败终态→`WaitFailed`（exit 2）；超时→等待超时错误；两种情况 TaskId 均保留。
- `--no-wait`：提交成功即返回最小视图（id、instance、rule）+ `actions[]`。
- 输出（默认等待路径）：`actions[]` + 等待后 GetArtifactSubscriptionTask 回读的任务视图。

## `ecctl acr artifact-subscription-task get`

- API：GetArtifactSubscriptionTask（GET，read）。请求参数 InstanceId（必填）、TaskId（必填）。位置参数 <task-id>（crast- 前缀校验）+ --instance（必填）。
- 响应为扁平对象（无 data 包装层）：`item: $`、`id: $.TaskId`、`state: $.TaskStatus`。
- `--with-results`：附带调用 GetArtifactSubscriptionTaskResult（InstanceId+TaskId 必填，PageNo/PageSize 可选），**跨页聚合**全部 per-Tag 结果附为任务视图 `results[]`：自 PageNo=1、PageSize=100 逐页拉取，空页或达 TotalCount 终止；页数守卫 100 页，守卫用尽报 `IncompletePagination` fail-closed（对齐 acr.chart/acr.repository.release 守卫）；每页失败、IsSuccess=false、items 缺失/不可解析均 fail-closed。跨页循环 spec probe 无法表达，经 Go hook 实现并在 cli-design-rules.md 第 7 节登记（随本设计审批人工 review）。
- per-Tag 结果字段：tag、status、result、message、namespace、repo、instance、task_id、start_time、end_time。读路径无 actions[]（对齐既有读路径契约）。

## `ecctl acr artifact-subscription-task list`

- API：ListArtifactSubscriptionTask（GET，list）。请求参数：`InstanceId`（必填）、`PageNo`/`PageSize`（可选）。
- 页号分页（无 token）：--page（默认 1）、--limit（默认 100、max 100，映射 PageSize）；不暴露 --next-token。无服务端筛选参数，v1 不提供 --filter。
- 响应：`items: $.Tasks`、`total: $.TotalCount`、`request_id: $.RequestId`。

- 归一：列表项 StartTime/EndTime 元数据为 string（Get 为 integer），经 int 提取归一为整数毫秒时间戳，与 get 一致（spec 可表达的归一化，不改变云 API 行为）。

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

任务本身免费。付费前置是企业版实例：经既有 ecctl acr instance create（BSS CreateInstance，Subscription 预付费、自动支付）新建 run 专属实例，测完经 ecctl acr instance delete（BSS RefundInstance）退订释放（维护者 2026-12-15：E2E ACR 实例须新建、不复用）。订阅产生少量存储（E2E 单标签≤1 镜像）；delete --force 只把元数据移入默认桶 recyclebin/，blob 残留且退订后 ACR 不再 GC，**存储残留不随退订消失**（#250/#252 live 实证），须按默认桶处置清理。RefundInstance 仅支持直销客户且产品支持不保证（退订失败处理见失败处理）。完整 RAM 授权链见「清理凭据与权限」。

实例版本：官方任务 API 文档未标注版本限制；订阅规则 CRUD 已在 Enterprise_Basic 实测可用（记忆 eb5258f1），但任务**执行**的版本支持未实证。E2E 采用 --spec advanced（对齐 rule-lifecycle 订阅前置先例）规避能力风险；Basic 支持与否列为待核实项，不作为设计前提。

## 兼容性

纯新增资源，无既有行为变化：

- `specs/acr/product.yaml` resources 列表追加 `artifact-subscription-task`；新增 `specs/acr/artifact-subscription-task.yaml` 与必要的结果聚合 Go hook。
- `make generate` 更新 `pkg/spec/catalog_generated.go` 与参考文档（含 website 中文 reference）。
- e2e 覆盖注册表新增本资源条目；新用例 `e2e/cases/acr/artifact-subscription-task-lifecycle.yaml`。
- cli-design-rules.md 第 7 节登记 `--with-results` 跨页聚合转译（随本设计审批人工 review）。
- 单资源交付，无并行子项；共享文件（product.yaml、catalog、coverage.yaml、cli-design-rules.md）若 main 前移则 rebase 后重新生成。

续办（IR252-04，2026-12-28 起，非破坏，仅 E2E 清理契约与设计记录；第一/二轮已实施于 f9d6ca78）：不改 specs/acr/artifact-subscription-task.yaml/instance.yaml/instance.go、CLI 命令/flag/请求参数/binding/probe/输出结构/退出码/i18n、acr.instance delete 300s 公共默认 waiter、其它 fixture 节点与既有用例步骤（instance-lifecycle、artifact-build-rule-lifecycle 的 --delete-option 用法原样）。第一/二轮改动四处（细节见清理章节第 1–6 项）：stack.yaml 本 fixture teardown 追加选项＋--timeout 30m 且注册时剥离；runner 该节点证据门禁与注册剥离；journal/report additive 字段＋journalcmd 助手＋scenario.CaseSlug（util.go 委托）＋sweeper 派发前逐条归属门禁；本文件清理章节修订。撤回第三轮 instance.go hook opt-in 围栏（ECCTL_OSS_DELETE_OPTION_FENCE，自动删桶禁用后为不可达死代码），CLI/hook/spec/i18n 零改动。teardown 须为单条 ecctl 命令（ValidateDelete），模板无法表达基线/时间窗/归属逻辑，故 runner/journal 承担基线/绑定/降级、sweeper 承担回放拦截；注册剥离只匹配该 stack 节点（不按命令形状），回放门禁只作用于携带该选项的 acr instance delete 条目。用例 YAML 不改（fingerprint 仅算用例 YAML 字节），coverage.yaml create/get/list 三条 live-pass 与指纹 sha256:13468ac1dc3908bf59876085b78c750b179f8b84ef610bea77fd9b6db71fa86c 不变；spec/catalog 未变，make generate 不需要。journal 新字段 additive 可选；无选项条目回放不受影响。

第九轮修订（2026-12-29，本轮待实施；来源 252live4 实测＋维护者 16:48 裁决 A）：真实 ListBuckets 经 ossutil 归一化丢零值字段（完整单页仅 Buckets/Owner），第八稿「仅显式 false 才算末页」真实形态下永远 fail-closed。本轮仅修订末页证据契约与派生文案、同步主干 3d7b5edf 第四 stack 节点，不改 CLI/输出/spec/i18n。待实施（e2e-only，2 源文件＋测试）：(a) runner/acr_subscription_bucket.go listSubscriptionBaselineBuckets 末页判定按第 1 项新定义；(b) 同文件 bindSubscriptionBucket 文案（基线不完整携带 FailureReason，仅 pin 确实不可得才报 trusted STS pin unavailable）；(c) 同文件节点映射追加 acr_privatelink_instance；(d) sweeper/subscription_replay_gate.go stack 拒绝措辞收窄（逻辑不变）；(e) 测试 fake 真实形态＋反例 28–30。授权边界见清理章节（设计批准≠执行授权）。

## 验证与清理

离线：

- `specs/acr/artifact-subscription-task_test.go` fake-caller 单测：create 等待成功/失败终态/no-wait/超时、get 与 --with-results 聚合（多页、守卫用尽、页失败 fail-closed）、list 分页与时间归一、前缀/必填客户端拒绝。
- `make metadata-prepare`、`make generate`、`make test`、`make lint`；`make -C e2e lint`；离线检查整个匹配能力面（public surface）。
- 本轮续办（IR252-04）离线回归（隔离模拟，fake ecctl/runner/journal，零云调用）：
  - 证据正例：基线完整（含真实形态，见反例 28）＋目标桶不在基线＋CreationDate 在本轮窗口且等于钉住值＋Owner/地域一致＋桶为空或逐对象归属证明通过→journal 完整记录基线/绑定/证据回执；**teardown 删桶选项首次落盘前被剥离**（自动删桶禁用），journal 记 retained=exclusivity-unprovable，--timeout 30m 保留；ValidateDelete 通过、LIFO 正确，零删除。
  - 反例矩阵（每项均断言零 DeleteObject/DeleteBucket 调用、选项被降级或清理不触发、桶 retained 并报告，且 retained 不计 OSS 清理成功）：
    1. 存量空桶：目标桶名出现在建实例前基线（即使同账号、同地域、空桶）→ 降级。
    2. 共享桶：绑定冲突，或桶内对象无法逐项通过归属与独占证明（`docker/registry/v2/` 为共享前缀，前缀命中本身不构成归属证据）→ 降级/retained。
    3. 时间不符：CreationDate 早于基线采集/run 窗口起点，或晚于校验回读时刻（不在本轮窗口）→ 降级。
    4. 归属不符：Owner.ID ≠ 可信 pin 账号，或 Location ≠ oss-<配置地域> → 降级。
    5. 缺证：基线缺失/分页不完整（各不完整形态见第 1 项，含**缺失+无标记+条目数==上限** fail-closed）、绑定缺失、GetBucketInfo 失败、pin 不可得 → 降级。合法末页见第 1 项/反例 28。
    6. 非空桶：证据通过但存在对象/历史版本/删除标记/未完成分片 → 残留处置逐对象证明失败或判空失败，retained，runner 不得记 OSS 清理完成。
    7. 回放（按真实运行/实例目标/持久绑定判定归属）：目标==本轮订阅锚点实例的旧选项条目，无论 Scope 标签（stack、其他用例 run_name、case、空）一律拒绝回放，标签/目标冲突优先报告；归属不明或冲突的选项条目（隔离条件见第 5 项）隔离并报告；已证明独立的其他用例选项条目保持原有行为；已退订实例回放 → exit 4 收敛、清理 hook 不执行、无桶操作、无重复退款；退订已受理或结果不明 → 禁止盲目重放，先只读对账。
    8. 已清理：桶 NoSuchBucket → 残留处置回读收敛 cleaned，无重复删除；回放收敛。
    9. 回放前同名替换：journal 记录后桶被删除并同名重建（CreationDate 晚于绑定钉住值）→ 本用例选项条目拒绝回放（归属不明则隔离）；残留处置现场回读 CreationDate ≠ 钉住值 → 停止，保留并报告。
    10. 独占性变化：门禁通过后、退订等待期间桶转为共享或出现非本轮对象/版本 → 自动删桶已禁用；残留处置逐对象证明失败 → 整桶停止。
    11. 同前缀混入：`docker/registry/v2/blobs/` 混入非本轮产物 digest，或对象版本 LastModified 超出本轮窗口 → 逐对象归属证明失败 → 整桶停止删除（非仅跳过该键）。
    12. 回读缺证：残留处置或回放前的 GetBucketInfo/清单/可信 STS pin 回读失败 → 停止/拒绝。
    13. **等待期间被接用但仍为空**：证据完整，等待期间其它任务接用，删除时桶名/账号/地域/CreationDate/三项判空全部不变 → 无当次独占证据 → 选项剥离 retained=exclusivity-unprovable；断言身份字段全一致仍零删除。
    14. **删除前缺证**：残留处置缺少当次逐桶维护者确认，或确认过期/非本次 dispatch，或回读失败 → 整桶 retained，报告原因。
    15. **接用痕迹出现**：等待期间出现新对象/版本/删除标记/分片或桶配置变化 → 残留处置现场回读与绑定快照不符 → 立即中止，保留并报告。
    16. **确认与回读冲突**：有逐桶确认但现场回读发现 CreationDate ≠ 钉住值、桶在基线或含非本轮对象 → 确认失效，整桶 retained。
    17. **首次落盘后中断**：首次持久化后立即崩溃——(a) 新版已剥离，恢复/回放读已剥离命令，不从审计字段重建选项；(b) 旧版仍带选项，经 sweeper 逐条门禁拦截（本用例拒绝/归属不明隔离，独立条目不受影响）。
    18. **旧版与混合 journal**：新条目（已剥离）正常回放；本用例旧选项条目拒绝、归属不明隔离；不按参数全局拒绝（已证明独立的旧选项条目保持原行为，见兼容回归）。
    19. **归属不明（真实 Scope）**：Scope 空/回退 case/不可由真实注册资源推导的 run_name（含伪造标签）；或订阅在场但锚点缺失/不完整/与持久绑定冲突；或目标与其它 fixture 绑定冲突→隔离零写入并报告，不回放不全局拒绝。
    20. **标签/目标冲突**：带删桶旧命令 Scope 标其他用例真实 run_name（如 ecctl-e2e-<run>-acr-instance）、目标==订阅锚点→冲突优先拒绝回放，零 DeleteObject/DeleteBucket 并报告；其余独立条目正常派发（未误伤）。
    21. **正常其他用例（真实生产路径）**：条目由真实用例 YAML 经生产路径生成（scenario.LoadDir 读 instance-lifecycle/artifact-build-rule-lifecycle，Scope 经共享 CaseSlug/RunName 构造，teardown 由真实 YAML 渲染，**禁手写 Scope/resource 常量**）；目标≠锚点且与全部 fixture 集合不相交、锚点完整→已证明独立，经 fake exec 正常派发；覆盖无订阅与混合 journal（兼容性断言，不适用零删除约束）。
    22. **锚点缺失/不完整与无订阅在场兼容**：订阅在场但锚点缺失/不完整/不可解析→无法证明不相交的选项条目全部隔离（fail-closed）；积极证明无订阅在场（仅 instance-lifecycle 旧 journal 或仅 custom-domain/privatelink stack）→满足独立条件的条目保持原行为，Scope stack/空/case 仍隔离；不凭 delete 形状推定订阅有无。
    23. **逐条跳过而非整份失败**：可疑选项条目本身通过 ValidateDelete（证明门禁非 ValidateDelete 拒绝）；门禁 continue 跳过并记 Errors/Details、解码成功，其后独立条目正常派发；不因 break 或解码错误致整份日志无法回放。
    24. **stack 归属（第九轮扩至四节点）**：混合 journal 含四 stack 节点（custom-domain/旧 privatelink/订阅/acr_privatelink_instance）Scope=stack 无选项 delete＋订阅锚点→无选项条目正常回放；Scope=stack 选项条目目标==锚点→拒绝；目标==旧 privatelink 绑定实例（无 --region 非规范）→注册来源不可信，隔离零写入并报告；第四节点规范带 --region refund 条目由主干对账门禁先行 break（反例 30）；同 journal 独立真实用例选项条目正常派发（未误伤）。
    25. **旧 journal 无 additive 绑定（兄弟推导）**：无锚点/映射，订阅链兄弟 teardown（--instance <cri-id>＋run 唯一 <prefix>-ast-ns/-ast-tgt）证明订阅在场与锚点→选项条目目标==推导锚点拒绝零写入；兄弟与锚点/stack 目标冲突→隔离；仅 custom-domain/privatelink stack 无订阅链→积极证明缺失，真实用例选项条目保持原行为。
    26. **伪造不可推导标签**：选项条目 Scope=ecctl-e2e-<run>-acr-repository-artifact-build-rule（无注册资源可推导）→目标≠锚点隔离、目标==锚点冲突优先拒绝，零写入并报告；同 journal 真实 ecctl-e2e-<run>-acr-artifact-build-rule 独立条目正常派发（未误伤）。
    27. **注册表加载失败**：scenario.LoadDir 失败→无可推导 run_name，全部选项条目 fail-closed 隔离并报告，无选项不受影响；不以手写常量兜底。
    28. **真实输出形态（第九轮核心）**：fake 按真实 ossutil 形态：完整单页仅 Buckets/Owner→基线完整（正例）；真实空清单（无 Buckets 容器，count=0）→完整空基线（正例）；截断页 IsTruncated=true＋NextMarker→正常翻页、末页真实形态完整（正例）；缺失＋无标记＋count==MaxKeys→不完整（新反例）；既有 7 拒绝反例（缺失/false+NextMarker、不可识别、数值、true 无 marker、畸形/矛盾 marker）＋页失败全保留拒绝。
    29. **派生文案（第九轮）**：基线不完整但 pin 成功（journal pinned_account_id 在案）→ BindingFailureReason 如实携带基线 FailureReason，不含 trusted STS pin unavailable；基线 pin 确实不可得 → 如实报 trusted STS pin unavailable；断言不虚构独立 STS 故障。
    30. **第四 stack 节点兼容（第九轮，3d7b5edf）**：规范 acr_privatelink_instance refund 条目（带 --region cn-beijing --delete-option）→主干 IsACRRefund 门禁先行 Errors+break（本门禁不改变，零派发）；非规范选项条目（无 --region）目标==第四节点实例→经映射/stack 目标集合判属 fixture，隔离零写入；既有 instance-lifecycle/artifact-build-rule teardown 无 --region→主干分类器不命中，按独立条件保持原行为（同第 21 项）。
  - 其他用例兼容回归：同反例 21——instance-lifecycle、artifact-build-rule-lifecycle 携带选项且已证明独立的条目经生产路径生成，本门禁不拦截，无订阅与混合 journal 均断言两真实用例经 fake exec 正常派发。
  - 既有 CLI 反例保留：retained exit 0 不计清理完成、failed exit 2 保留 order_id、--delete-option×--no-wait exit 1 零云调用、未知选项值 exit 1 零云调用；既有 instance_test.go 清理 hook 分支单测与 runner cleanup 超时/重试单测保持通过。纯输入错误断言零云调用；依赖当前状态的错误只允许必要只读查询并断言零写入。
  - runner 降级与回放拦截单测（fake ecctl/journal）：证据完整/不完整均降级记原因；剥离在首次落盘前，降级后命令仍经 ValidateDelete、--timeout 30m 保留；审计字段不可执行、回放不据此重建命令；旧选项条目派发前按第 5 项逐条拦截零写入、仅跳过该条目不中断整份日志；无选项条目不受影响；残留处置模拟（fake OSS 回读）覆盖确认缺失/过期/冲突与回读失败→零删除。instance_test.go 不新增分支（hook 未改），既有测试保持通过。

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

### 清理顺序与默认 OSS 桶处置（IR252-04，2026-12-28 起；第九轮 2026-12-29 修订，历轮要点见兼容性与来源）

清理顺序（依赖逆序，全部由本轮 run 专属 fixture 承担；每个 create 注册 teardown，cleanup journal 记录并在回放时确认）：

1. 订阅规则 delete：`ecctl acr rule delete <crasr-id> --instance <cri-id> --rule-type subscription`。
2. 目标仓库 delete `--force`（含已订阅镜像）：`ecctl acr repository delete <crr-id> --instance <cri-id> --force`，轮询至 NotFound；仓库异步 DELETING 期间命名空间删除的 DependencyViolation 属预期，待仓库消失后重试。**删仓不等于存储已清理**：元数据移入默认桶 recyclebin/docker/registry/v2/repositories/<本轮 ns>/<本轮 repo>/ 前缀，docker/registry/v2/blobs/… 残留。
3. 命名空间 delete：`ecctl acr namespace delete <本轮 ns> --instance <cri-id>`，轮询至 NotFound。
4. 实例退订 + 默认桶清理选项（本轮唯一 teardown 变更）：stack.yaml 的 acr_instance_subscription_task teardown 由 `ecctl acr instance delete {{.acr_instance_subscription_task}} --site cn` 改为追加 `--delete-option default-oss-bucket --timeout 30m`。该选项在模板层声明清理原意；**渲染后、注册（journal 首次落盘）前即被门禁无条件剥离**，实际执行/回放命令不含删桶选项（见第 4 项）。
5. 桶级回读与残留处置（见下）：实例 absent 与退订回执只证明 ACR 侧清理，**不能推出 OSS 默认桶零残留**；必须逐桶回读。

**删桶前置证据链与强制校验（回放归属按真实运行/实例目标/同 run 持久绑定判定，冲突优先拦截）**：

自动删桶（`--delete-option`）与残留处置（cleanup-plan）都须先证明目标是本轮新建、独占的默认桶。**桶名/账号/地域/CreationDate/三项判空只证明「是哪个桶」，不证明「本轮仍独占」**：退订等待（≤30 分钟）期间同账号其它任务可能接用同一空桶，上述字段可能全不变。证据采集前移到实例创建前；自动删桶已禁用（第 3 项），旧选项条目在 sweeper 回放派发前逐条拦截（第 5 项），无回放路径到达删桶；唯一可能实际删除的残留处置须在执行前与每个删除阶段前**重新只读核验当前云端目标**（身份/地域/创建时间/绑定与独占性/判空），不得只比对 journal 旧记录或沿用等待前结论，并逐对象证明归属。

1. **建实例前基线（create dispatch 之前）**：acr_instance_subscription_task 的 create 执行前，runner 经 ecctl call oss ListBuckets 采集执行账号完整桶清单（MaxKeys=1000，按 Marker 分页到底，末页证据见下），将完整桶名集合、清单 SHA256、采集时间与可信 STS pin 账号记入本 run cleanup journal。基线采集失败或分页不完整 → 记基线不完整，本轮门禁永久 fail-closed（不阻塞实例创建，但删桶选项不得触发）。基线为只读 preflight，不占 live 轮次额度。
   **末页证据（第九轮，统一适用 ListBuckets 与残留处置 ListObjects/ListObjectVersions/ListMultipartUploads）**：真实输出经外部 ossutil 归一化**丢零值字段**（252live4：177 桶完整单页仅 Buckets/Owner，IsTruncated/Marker/NextMarker/MaxKeys 全缺；原始 XML 含 IsTruncated=false；记忆 a496e935），故仅凭显式 false 真实形态永远 fail-closed。末页须页成功＋response 存在＋续页标记良构且无非空标记，并满足其一：(a) IsTruncated 显式 false（bool 或 "false"）；(b) IsTruncated 缺失＋本页条目数<请求上限（ListBuckets/ListObjects/ListObjectVersions=MaxKeys，ListMultipartUploads=MaxUploads；条目数=Buckets.Bucket/Contents/Version+DeleteMarker/Upload 个数）。其余不完整：页失败/无 response、IsTruncated 不可识别（非 bool/非 true/false）、true 无标记、缺失但有标记、标记畸形/矛盾（成对标记缺一）、**缺失＋无标记＋条目数==上限**（无法与「截断但字段被丢」区分，fail-closed）。true＋非空标记→续页。空清单（无容器，count=0<上限，无标记）为合法空基线。**依据/脆弱前提**：官方 MaxKeys/MaxUploads 限单页条目、IsTruncated 指明截断（2026-12-29 复核）；截断时 true 与标记非零，按 ossutil 仅丢零值必保留，故缺失分支只来自真实末页；即使输出层假设失效，截断页填满上限，==上限仍 fail-closed。误判须「截断页<上限」与「非零字段被丢」同时成立（输出损坏，官方与实测均无此形态）。**保守边界**：总数恰为上限整数倍时末页满页且零值被丢→记不完整（不删除），不另发探测页（残留清理本须当次逐桶确认）。续页字段：ListBuckets=NextMarker；ListObjects(list-objects-v2)=NextContinuationToken；ListObjectVersions=NextKeyMarker+NextVersionIdMarker；ListMultipartUploads=NextKeyMarker+NextUploadIdMarker（后两者成对）。
2. **创建后绑定（create 回执之后）**：实例创建成功并捕获 ID 后，绑定本轮实例与默认桶 <instance-id>-registry，将 {run_id, execution_id, instance_id, bucket, region, pin 账号, 基线摘要, run 窗口起点（create dispatch 前）, 绑定时间, **钉住 CreationDate**} 记入 journal。钉住 CreationDate 取绑定阶段首次成功 GetBucketInfo 回读值，且该次回读时刻的秒须晚于 CreationDate 的秒（同秒重读一次）；此后同名删除重建的 CreationDate 必然晚于钉住值，可被精确比对识别。桶名由本轮实例 ID 唯一派生；实例不可 tag，**创建归属**以 run 唯一名称＋实例 ID＋journal 绑定证明；**绑定不证明当次独占**（第 3 项）；绑定与其它 fixture/用例引用冲突或桶名出现在基线→记归属冲突。同时以 additive 节点映射 {node_id→instance_id} 与锚点同一 journal 持久化写入，记录 stack 其它三个 ACR 实例节点（含 3d7b5edf 新增 acr_privatelink_instance，节点清单见第 5 项）的实例绑定，供回放归属与不相交判定（部分回放后仍有效；旧 journal 无映射时回退持久条目，第 5 项）。
3. **当次独占证据分析（第四轮核心）**：等待结束后、实际删除前，候选证据均不可靠——GetBucketInfo/ACL/ListBuckets 仅身份配置，接用不改变；ListObjects/Versions/MultipartUploads 能发现已发生写入，但**静默接用不留痕迹**、非版本化桶先写后删可净零变化；tagging/policy/versioning 未变≠独占；ActionTrail/OSS 日志默认未开、分钟级延迟、查无事件≠无访问且需额外授权；ACR API 仅 instance→bucket 方向；OSS 无租约/锁/归属原语（经 `pkg/aliyun/ossutil_metadata.go` 允许表与 OSS 2019-05-17 API 面核实），写入式排他无法区分同一 RAM 身份的其它 run 且破坏服务角色访问。**结论：现有接口无法在删除时刻可靠证明「本轮仍独占」。** 按打回意见**本测试直接禁用自动删桶**：任何自动路径不得基于身份字段与判空删除对象/版本/桶，不得回退旧删除路径。当次独占唯一可靠来源是账号所有者的**当次逐桶显式确认**（第 6 项），仅用于获授权 cleanup-plan 残留处置，自动路径不可得。
4. **自动清理触发门禁（注册时剥离，无条件降级）**：runner 在本 fixture teardown `vars.Render` 渲染后、首次写入任何可执行/可回放形态（`cl.push`→`appendJournalItemLocked` 持久化）之前，**无条件剥离 `--delete-option default-oss-bucket`**，仅作用于 `acr_instance_subscription_task` 节点。覆盖注册/持久化/恢复/执行：cleanupItem 与 manifest Teardown 自始即剥离后命令，journal 自始不含删桶选项，无「先带选项落盘再剥离」中间态；崩溃恢复与回放只读已剥离条目，绝不从审计字段重建选项。剥离后命令仍经 `ValidateDelete`，`--timeout 30m` 保留。**原意与 retained 原因只进不可执行审计字段**（结构化元数据：声明 default-oss-bucket、落盘前剥离、retained=exclusivity-unprovable），非命令字符串。实例照常退订，**零对象/桶删除**，桶保留并报告至 run 报告与 journal。基线/绑定证据回读（第 1/2 项）仍记录；回读失败或归属冲突记附加 retained 原因并阻断残留处置（第 6 项）。降级无条件：不依赖身份校验/pin，即使配 pin 也不启用自动删桶。**无回退**：剥离后命令不含选项，hook 不触发；旧选项条目在 sweeper 回放派发前逐条拦截（第 5 项）；无任何路径到达旧删除逻辑。
5. **journal 回放（真实资源名＋生产路径单一推导＋同 run 持久绑定 stack 归属，冲突优先拦截，不按参数全局拒绝）**：新条目注册时已剥离（第 4 项），journal 自始不含可执行删桶选项。对旧版本/混合 journal 遗留的**旧条目**（剥离前移之前写入、命令仍带 --delete-option default-oss-bucket），在 sweeper/sweeper.go replayJournalEntries **实际派发路径逐条**判定归属并拦截；不得仅靠 ValidateDelete，不得解码时报错使整份日志无法回放。
    - **真实 Scope 与资源名（主干 3d7b5edf 代码事实，第九轮重钉；非 report/model.go:242 旧注释；行号见来源）**：用例条目 Scope=run_name=opt.RunName+"-"+caseSlug(s.Resource)，RunName="ecctl-e2e-"+RunID，caseSlug /→-，run_name 缺失回退 case；仅 stack fixture teardown Scope="stack"。真实资源名：instance-lifecycle.yaml acr/instance→ecctl-e2e-<run>-acr-instance；artifact-build-rule-lifecycle.yaml acr/artifact-build-rule（teardown 带选项）→ecctl-e2e-<run>-acr-artifact-build-rule（**无 repository 段**）。**单一生产推导**：scenario 导出 CaseSlug（叶子包，sweeper 导入无环），util.go caseSlug 委托同一函数；门禁可推导 run_name 集合＝scenario.LoadDir 遍历真实用例 YAML resource＋同一函数＋本 journal RunID 构造，**门禁与模拟禁手写 Scope/resource 常量**；ecctl-e2e-<run>-acr-repository-artifact-build-rule 无注册资源可推导，属伪造标签。**Scope 非唯一用例名，非 stack≠其他用例**：旧命令可标其他用例 run_name 而目标==订阅实例（标签/目标冲突），冲突优先拦截。
    - **同 run 持久绑定来源（stack 归属，禁命令形状推定；行号见来源）**：stack.yaml 四实例节点 acr_custom_domain_instance/acr_instance_privatelink/acr_instance_subscription_task/acr_privatelink_instance（3d7b5edf 新增，规范 teardown 带 --region cn-beijing --delete-option，由主干对账门禁处理）同为 Scope=stack acr instance delete，旧条目无节点 ID，**命令形状不能推定订阅有无**。绑定优先级：(a) 新 journal additive 订阅锚点（第 2 项）＋stack 节点映射 {node_id→instance_id}（与锚点同一持久化写入，部分回放后仍有效）；(b) 持久条目订阅链兄弟 teardown（namespace <prefix>-ast-ns/repository/rule，持久 --instance <cri-id>，<prefix>=resourcePrefix(RunName) run 唯一）证明旧 journal 订阅在场与锚点；全部 Scope=stack delete 目标构成剩余 stack 实例集合（仅用于不相交）。来源冲突→可疑。**订阅在场＝锚点或兄弟存在**；「无订阅在场」须积极证明缺失（无锚点且无兄弟）。
    - **落点与跳过语义**：门禁在 replayJournalEntries 循环内——条目读取、Scope/Teardown 同一性比对与 validateTeardown（ValidateDelete）之后、派发（deleteCommand:=entry.Teardown、execpkg.Run）之前——调 journalcmd 选项/目标解析助手与归属判定。**主干门禁优先（3d7b5edf）**：主干在 validateTeardown 前新增 ACR 对账门禁（IsACRRefund、ValidateACRCleanup→Errors+break），仅命中带 --region 规范/畸形 ACR cleanup（第四节点 refund 属之）；本门禁在其后逐条 continue，不改变主干 break，仅处理主干分类器不命中的条目（无 --region 旧/伪造选项条目）。命中本用例/可疑→Errors++、Details 记原因、continue **仅跳过该条目**（沿 retainHistoricalVolume/volumeBlocked 先例）；**不 break 整份、不解码失败、不把选项变 ValidateDelete 拒绝**。无选项与已证明独立条目走原检查派发，行为零变化。runner 进程内清理只执行本次注册（已剥离）条目；持久旧条目唯一再执行路径 sweep replay→ReplayJournalWithOptions→replayJournalEntries。
   - **判定顺序（真实运行→实例目标→同 run 持久绑定，冲突优先）**：
      1. 真实运行：journal 身份元数据（RunID/ExecutionID/RegionRole/Region/Surface/EcctlBin+SHA256）经 validateJournalIdentity 与回放参数核对；条目 ExecutionID/Region/RegionRole 与 journal 一致。不符→可疑。
      2. 实例目标：shlex 解析 acr instance delete 唯一位置实例 ID（canonical、cri- 前缀）；选项兼容 --delete-option default-oss-bucket 与 =default-oss-bucket。无法解析/目标缺失/非 canonical/别名/未知选项值→可疑（fail-closed）。
      3. 持久绑定解析：按上述来源解析锚点、节点映射、剩余 stack 实例集合、订阅在场；scenario.LoadDir 失败→无可推导 run_name，全部选项条目 fail-closed 隔离并报告（无选项不受影响）。绑定冲突→可疑。
   - **属于本用例→拒绝回放（目标优先，与 Scope 无关）**：目标==订阅锚点实例 → 拒绝该选项条目（零写入）记 retained 原因；即使 Scope 标其他用例 run_name/case/空也成立，标签/目标冲突优先报告。含门禁前崩溃留下的选项条目。
   - **Scope=stack 选项条目→拒绝或隔离，绝不派发**：到达本门禁的 stack 选项条目均非规范形态（规范带 --region 的第四节点 refund 条目已由主干对账门禁先行 break；订阅节点首次落盘前剥离，custom-domain/旧 privatelink 任何版本未声明选项）。目标==锚点→拒绝；其余（含映射证明属其它 stack 节点的非规范条目）→选项注册来源不可信，隔离零写入并报告。第四节点合法选项已同步门禁措辞与模拟（反例 30）；将来其它 stack 节点合法引入选项须同步更新。
   - **归属不明/冲突→隔离**：携带选项且任一成立→隔离零写入并报告，不回放不全局拒绝：订阅在场但锚点缺失/不完整/与兄弟或 stack 目标冲突、目标无法证明与锚点不相交；目标与其它 fixture 绑定冲突；Scope 空/case/不等于真实资源生产推导 run_name（含伪造 repository 标签）；run 元数据或目标解析失败；注册表加载失败。
    - **已证明独立→保持原行为**：同时成立→其他用例合法条目保持既有回放/执行：锚点存在且完整（或积极证明无订阅在场）；目标≠锚点且与全部 fixture 实例集合（节点映射 ∪ 全部 Scope=stack delete 目标 ∪ 订阅链 --instance 目标）不相交；Scope 恰等于真实用例 YAML resource（acr/instance、acr/artifact-build-rule 等合法用选项用例）经共享生产推导＋本 journal RunID 构造的 run_name；run 元数据一致。桶名由实例 ID 唯一派生，目标不相交即不可能删本轮订阅默认桶。积极证明无订阅在场（无锚点且无兄弟）时按同一条件判定；Scope stack/空/case/不可推导仍隔离。订阅在场但锚点不可解析→无法证明不相交的选项条目全部隔离（fail-closed）。RunName/Scope 推导或真实资源集合变化须同步更新门禁与模拟。
   journal 旧回执只作绑定锚点与审计证据，不作当前状态依据；审计字段绝不重建可执行命令。退订回放另受 R239-05 约束（见幂等/失败处理）。
6. **残留处置共用同一证据链＋当次逐桶确认**：执行 Agent 的 cleanup-plan 复用 journal 基线与绑定锚点，执行前与每个删除阶段前重新只读回读当前目标并逐项复核（身份/地域/CreationDate==钉住值/不在基线/逐对象归属证明/三项判空）。**当次独占证据**：每次删除 dispatch 前须取得维护者针对本次删除的逐桶显式确认（绑定 {run_id, instance_id, bucket, region, CreationDate 钉住值, 本次 dispatch}，等待结束后发出、仅对当次 dispatch 有效），确认后再次现场回读确认目标未变；缺失/过期/与回读冲突/无法回读→整桶保留并报告，零删除，不计清理成功，不得沿用等待前结论或 journal 旧回执。接用检测尽力而为（新对象/版本/删除标记/分片或配置变化→立即中止）；静默接用无法经 API 发现（第 3 项）。退订与退款单独对账，不得盲目重放。

**`--delete-option default-oss-bucket` 的使用条件**（契约见 `docs/design/acr/instance.md` 第 6 版，主干已实现；本轮不改 CLI 命令面、spec schema 与 hook）：

- 作用域：仅本轮 run 专属订阅任务实例（{{.resource_prefix}}-ast，--spec advanced --period 1 --site cn，默认 --default-oss-bucket=true）及其自建默认桶 <instance-id>-registry（归属证明见第 2 项）。**不得**由本变更加选项到其它 fixture 节点（custom-domain、旧 privatelink 等；第四节点 acr_privatelink_instance 的规范删桶选项为主干 3d7b5edf 自有，非本变更引入）或共享实例，不扩大共享 fixture 默认删除范围；存量/共享/归属不明/含非本轮对象的桶一律保留并报告。
- 时序（主干契约，详见 instance.md）：delete_to_absent（RefundInstance，ImmediatelyRelease=1）→deleted_after_delete list 探针等待实例消失→delete_option_cleanup hook→delete_option_results 分报；清理后置于释放，--delete-option×--no-wait 互斥（exit 1 零云调用）。已退订实例**不能**再单独调 instance delete --delete-option 清桶（会再次 RefundInstance）。**本 fixture 选项注册时已剥离，hook 不触发、无 delete_option_results**；退订与释放回读照常。
- 删除条件：**自动路径已禁用**（第 3/4 项），无论身份/判空是否通过本测试不自动删除对象/版本/桶。残留处置删除条件见第 6 项与「残留处置」节（身份证据链＋逐对象归属证明＋三项判空＋**当次逐桶维护者确认**，每删除阶段前现场回读一致）；任一缺失/失效/冲突/无法回读→整桶保留并报告，不计清理成功。
- 执行端身份前提（当前事实，非缺陷）：获准执行端 External credential_process profile 未配 expected_account_id，runner 仅对 Volume/Template/Quota/Team 绑定注入 ECCTL_EXPECTED_CREDENTIAL_IDENTITY，普通 ACR stack teardown 不注入→PinnedAccountID()==""；主干 hook pin 不可得时桶保守 retained（既有行为，本轮不改）。**自动删桶禁用不依赖该保守行为**（第 3/4 项，配 pin 亦禁用）；桶级零残留由执行 Agent 按 cleanup-plan 获授权＋当次逐桶确认完成。
- --timeout 30m 伴随修改（沿 R239-05）：退订受理到释放异步、耗时不稳定（历史约 58 秒～15.5 分钟），超默认 300s waiter 时命令 WaitTimeout、清理 hook 不执行。仅本 fixture teardown 设 --timeout 30m（runner cleanupCommandTimeout 对 --timeout>=10m 取 waiter+1 分钟=31 分钟外层预算），不改 instance.yaml 300s 公共默认/CLI 默认/其它 fixture。

**幂等**：

- 桶已不存在：GetBucketInfo/判空探测/DeleteBucket 返回 NoSuchBucket→status=cleaned（exit 0），重复执行安全。
- 实例已释放后重放 teardown：RefundInstance 返回 HTTP 400 ResourceNotExists→引擎通用 NotFound（exit 4），runner/journal 视为「已不存在」收敛；delete 工作流在 binding 处终止，**清理 hook 不再执行**，故回放不清桶也不重复退款。
- ClientToken 由引擎每次随机生成（非跨调用确定值），不承诺服务端跨调用幂等；退订已受理或结果不明禁止盲目重放（见 journal 规则）。

**失败处理**：

- retained（runner 门禁降级 exclusivity-unprovable；残留处置当次确认缺失/过期/冲突、归属无法核验/不符、桶非空、回读失败；主干 hook 既有原因归属无法核验、服务端 BucketNotEmpty 等）→保留桶并报告 bucket 与 reason；runner 记 cleanup ok 但**不得据此宣告 OSS 清理完成**，须按 cleanup-plan 逐桶回读处置。retained 一律不计清理成功。
- `failed`（OSS/客户端错误，如 AccessDenied、ossutil 运行时缺失、凭证解析失败）→`DeleteOptionCleanupFailed`，exit 2，detail 保留 id/order_id/bucket/reason，actions[] 保留原始 code/message/request_id；runner 记 cleanup failure 并保留 journal 条目，人工诊断后补清理，不静默跳过。
- 退订本身失败（直销/产品支持限制、配额、ExistRefundingOrderError 等）→保留 RequestId 与原始错误，人工 Gate 交维护者；实例未确认释放前不得清桶。
- runner 重试边界：仅命中瞬态标记（如 DependencyViolation、IncorrectInstanceStatus）按 5/10/15/30/30s 最多 5 次退避重试；failed/WaitTimeout 不在重试词表，按失败记录。
- journal 规则（沿 R239-05）：退订一经受理或结果不明，该实例条目禁止 sweep replay 盲目重放；先只读对账（acr instance get/list＋BSS QueryOrders/GetOrderDetail），确认实例 INSTANCE_NOT_EXIST 且退款订单归属本轮后标注已对账收敛（保留证据，不重放退订）。桶清理不得通过对已退订实例再调 instance delete --delete-option 完成。

**清理凭据与权限**（真实账号、RAM 身份、profile 与私有配置路径仅存私有执行配置与证据，本文一律占位符）：

- 身份：与退订/用例同一获准执行端 profile `<executor-profile>`（External credential_process，ECCTL_ALIYUN_CONFIG_PATH=<private-aliyun-config-path>），可信 STS pin <account-id>/RAMUser <ram-user-id>；执行前重新回读可信 STS 并与原 pin 逐项比对，不一致即停止交维护者。OSS 数据面经同一 profile 的 ossutil 运行时承载，地域取桶所在地域 endpoint。
- 退订与等待：`bss:RefundBatchRemainRefund`、`cr:ListInstance`（实例释放回读另需 `cr:GetInstance`）。
- 桶清理（残留处置，获授权后）：`oss:GetBucketInfo`、`oss:ListObjects`、`oss:ListObjectVersions`、`oss:ListMultipartUploads`、`oss:DeleteBucket`、`oss:DeleteObject`（逐版本）、`oss:ListBuckets`（run 前基线与清理后复核）。本轮自动删桶禁用，这些权限仅用于获授权 cleanup-plan。
- 退款对账（只读）：`bss:DescribeOrderList`（QueryOrders）、`bss:DescribeOrderDetail`（GetOrderDetail）。

**删除后实例及桶回读与退款核验**（cleanup-plan 验收，逐项留证）：

1. 实例：`ecctl acr instance get <cri-id>`（必要时 list）只读轮询至业务码 INSTANCE_NOT_EXIST 确认释放（按响应业务码判定，不假定 exit 4）；未确认释放前继续等待/复查，不重复退订。
2. 退款：取退订输出 order_id（RefundInstance Data.OrderId），只读 GetOrderDetail（OrderId）核对 InstanceIDs 含本轮实例；order_id 未取到时按 OrderType=Refund、ProductCode=acr、ProductType=acr_ee_public_cn（--site cn）与覆盖 teardown 受理时间（留缓冲）的时间窗分页 QueryOrders（默认仅查最近 1 小时）定位候选再逐一 GetOrderDetail。PaymentStatus 官方可 NULL（历史观测 Paid），不把 Paid 作唯一判据；**不得为核对而调用 RefundInstance**。
3. 桶：`ecctl call oss GetBucketInfo --request '{"Bucket":"<instance-id>-registry"}' --region <region> --output=json` 回读 NotFound（NoSuchBucket，kind=not_found，exit 4）为桶级清理完成判据；再以 ListBuckets 全量（MaxKeys=1000 分页到底，末页证据见第 1 项）复核目标桶消失。本轮选项已剥离无 delete_option_results，NotFound 须经获授权 cleanup-plan（含当次逐桶确认）达成。主干其它路径 delete_option_results[0].status=cleaned 只是命令侧结论，仍须独立回读。
4. 结论表述：逐桶回读后才可记「OSS 默认桶零残留」；实例 absent＋退款已核验＋journal errors=0 只证明 ACR 侧清理。
5. 只读检查分类：身份/归属/基线核对记 preflight，清理结果回读记 cleanupReadback，单列审计，不占每操作三轮实测额度、不授予 live-pass；兼做功能验证的读取计 live。
6. 验收处理与原验收缺口（如实列出）：原验收为「teardown 追加 --delete-option default-oss-bucket＋一次获授权 live 按 cleanup-plan 清理并回读桶 NotFound」。本设计下：
   - fixture teardown 模板追加 --delete-option default-oss-bucket 与 --timeout 30m（满足「追加选项」字面）；但选项注册时（首次落盘前）无条件剥离，**实际执行/回放的 teardown 永不携带删桶选项**，hook 不触发、无 delete_option_results。若把原验收理解为「执行态 teardown 实际携带选项并自动删桶」，本设计不满足——此为如实缺口。
   - 桶 NotFound 回读不靠自动选项，而靠获授权 cleanup-plan（含当次逐桶维护者确认）；须单独 live 授权与逐次 dispatch 逐桶确认。无法取得确认或证据不足→桶保留并报告，验收记未完成交维护者，不计成功、不伪造回读。
   - 本轮 live 未授权；原验收「一次获授权 live 运行」仍待单独授权（见授权边界）。
   上述缺口如实记录，不伪造自动删桶成功，retained 不计清理成功。

**残留处置（获授权后的 cleanup-plan，执行 Agent）**：

- 触发：门禁降级（选项被剥离，本轮常态）、retained，或退订等待超时，且桶仍存在。
- **当次逐桶独占确认（每次删除 dispatch 前必需）**：完全沿用第 6 项（绑定 run/instance/bucket/region/CreationDate 钉住值/本次 dispatch，仅当次有效，确认后再次现场只读回读；缺失/过期/冲突/无法回读→整桶保留报告零删除，不得沿用旧结论；接用检测尽力而为，静默接用无法经 API 发现，第 3 项）。
- 归属证据链（与第 2 项绑定同源，执行前现场重新只读回读，不得只比对 journal 旧记录）：桶名=本轮实例 ID+`-registry`；新鲜 GetBucketInfo Owner.ID=可信 STS pin 账号（执行前重读比对）、Location=oss-<配置地域>、CreationDate 在本轮窗口**且精确等于钉住值**（不等即同名重建，停止）、不在建实例前 ListBuckets 基线（复用 runner 基线）。无法核实/基线不完整/同名替换/归属冲突→不得删除对象或桶，保留并报告。
- 逐对象归属与独占性证明（docker/registry/v2/ 为共享前缀，前缀命中不构成归属证据）：先 ListObjects/ListObjectVersions/ListMultipartUploads 分页到底，按第 1 项统一末页证据确认完整末页（任一页失败/缺证即缺证；真实形态 IsTruncated 被丢），建立全部键/版本/删除标记/未完成分片完整清单，再逐项证明——
  1. 仓库级键：docker/registry/v2/repositories/ 与 recyclebin/docker/registry/v2/repositories/ 下全部键须位于本轮 ns/repo 路径；出现其它 ns/repo 即混用。
  2. blob 级键：docker/registry/v2/blobs/sha256/<xx>/<digest>/… 的 digest 须属本轮产物 digest 集合（由本轮 ns/repo 含 recyclebin 的 _manifests/_layers/ 链接文件引用 digest＋本轮 run journal 登记产物 digest 构成）；链接元数据缺失且 journal 无记录的 digest 视为无法归属。
  3. 版本与时间：每个对象版本（含删除标记）LastModified 须落在本轮窗口（不早于 run 窗口起点、不晚于本次清单回读时刻）；超窗视为其它轮次混入。
  4. 分片：每个未完成分片上传的键须位于本轮 ns/repo 的 _uploads/ 范围且可归属本轮写入；否则无法证明。
  任一项无法证明或混用 → **整桶停止删除**（非仅跳过该键）：零删除，保留并报告，不计清理成功。证明回执（清单摘要、digest 集合、逐项结论）记入 run 记录；全部通过后才允许执行。
- 执行：当次逐桶确认有效→逐版本 DeleteObject（非版本化桶 VersionId=null）→三重空桶探测（ListObjects Contents 空且 KeyCount 缺失或 0、ListObjectVersions 无 Version/DeleteMarker、ListMultipartUploads 无 Upload，三者按第 1 项统一末页证据确认完整末页；零值 KeyCount/IsTruncated 被丢，KeyCount 缺失须与 Contents 空一致，矛盾即缺证）→DeleteBucket 前再次现场回读 GetBucketInfo 复核 Owner/地域/CreationDate==钉住值、清单无新增越界键/版本/分片、当次确认仍对应该 dispatch→DeleteBucket→GetBucketInfo 回读 NotFound→ListBuckets 复核。任一阶段回读失败/目标变化/确认失效/出现无法归属项→立即中止后续删除，保留并报告。
- 边界与授权门控：仅限本轮专属实例的本轮自建默认桶；共享/既有/归属不明/含非本轮对象的桶一律保留并报告，不猜测归属、不触碰其它账号/其它工作项资源。任一步失败保留 RequestId 与已完成步骤，状态维持未完成交维护者。
- **本轮授权边界（第九轮，2026-12-29 裁决 A 及 13:42 裁决）**：仅离线设计与实施——修订末页证据契约/派生文案/第四节点同步（实施面见兼容性第九轮），按原卡重新送审，批准后实施并完成离线模拟回归；第一/二轮已实施改动保持不变。**不授权**云调用/付费/实测/退订/删桶/清理重放/合并/发版；设计批准≠执行授权。live 验收（一次获授权 live 按 cleanup-plan 清理并回读桶 NotFound）须执行前列明执行身份/地域/预算/本轮资源归属，单独申请实测及退订与默认桶清理授权，删除前取得当次逐桶独占确认。

授权执行端：live_e2e 阶段 Agent，可信 STS 身份 pin（测试账号），私有配置中的明确地域（primary 地域即可）；预算上限 = 1 实例 × 1 个月订阅 + ≤1 个镜像存储，**默认桶在删除前持续产生存储费用**，残留处置须计入预算与清理范围。每个变更操作 live 轮次上限 3（复现、一次诊断、最终公开验证）；只读 preflight/cleanupReadback 单列审计，不占该额度。**已消耗轮次台账（252live1–4）**：create 4/3（第 4 轮=252live4，维护者 13:56 专项批准 139990ab，上限 957.35 CNY，已消耗）、get 3/3、list 3/3、acr/instance/delete 1（252live4 teardown）；无 oss/bucket/delete。修复后新一轮 live 须重新专项申请（遵 13:42 裁决，不得以常设「修复追加一轮」代替本项专项授权）；本轮 live 未授权。

门禁：先 `make -C e2e lint`；public runner `--ecctl-bin e2e/bin/ecctl-public --surface public`；live 仅跑变更操作（create/get/list）及必要依赖，逐项 live-pass、无新增 offline/invalid、清理已确认。本轮 live delta = 订阅任务 fixture 的退订清理路径（实例 absent + 退款对账 + 默认桶 NotFound 回读）；用例 YAML 未改，本资源 create/get/list 的既有 live-pass 与指纹不变。**历史实测（252live4，候选 f9d6ca78）**：B 项功能 create/get/list 7 步＋stack 全过、退订退款逐笔对账（净支出 1.29 CNY）、实例 INSTANCE_NOT_EXIST 已达成，不依赖分页判定、语义不变可复用；默认桶按禁自动清桶授权保留未删，C 项（桶 NotFound 回读）为本次修复目标，历史不可覆盖，须新一轮专项授权＋当次逐桶确认。

## 待核实契约（live 首轮实证，不做推测性映射）

1. 任务级 TaskStatus/TaskResult 终态枚举：官方仅示例 RUNNING/SUCCESS，per-Tag Status 示例 COMPLETED；waiter target/failure 按实测落地。
2. CreateArtifactSubscriptionTask 触发任务的 TaskType 取值（预期 MANUAL；文档示例 AUTO 为定时任务）。
3. 不存在 TaskId 的 Get/List/GetResult 业务码与 NotFound 归一。
4. 规则创建是否立即触发 AUTO 任务（rule.md 遗留问题）与并发任务限制：若 AUTO 运行中 MANUAL create 被拒，e2e 先等 AUTO 终态再触发，按实测断言。
5. ListArtifactSubscriptionTask 服务端是否忽略 PageNo/PageSize（规则族先例：ListRepoBuildRule 忽略分页）。
6. 任务执行的实例版本支持（Basic 未实证；E2E 用 advanced）。

## 来源

- [CreateArtifactSubscriptionTask](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createartifactsubscriptiontask)（InstanceId/RuleId 必填、TaskId 响应）
- [GetArtifactSubscriptionTask](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getartifactsubscriptiontask)（InstanceId/TaskId 必填、扁平响应）
- [ListArtifactSubscriptionTask](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listartifactsubscriptiontask)（InstanceId 必填、PageNo/PageSize 可选、Tasks/TotalCount）
- [GetArtifactSubscriptionTaskResult](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getartifactsubscriptiontaskresult)（InstanceId/TaskId 必填、TaskResults per-Tag）
- 固定元数据锁 aliyun/aliyun-openapi-meta@aeefa223（cr/2018-12-01 127 操作；4 任务 API 参数必填性/类型/响应 2026-12-18 逐项与官方文档核对一致；任务族无 Delete/Cancel/Update API）
- 历轮主干/元数据复核（第二至七轮，f2f873f8→6e6075f3→5ae86f96）：锁 aeefa223→0ad5159c（#288）→ce2b8b2f，cr/2018-12-01 恒 127、bssopenapi/2017-12-14 94，4 任务 API 契约与无 Delete/Cancel/Update 续成立，RefundInstance/QueryOrders/GetOrderDetail 在锁内；第五轮增量仅 acr.event-rule 与元数据批次；第六/七轮钉住 Scope/回放/stack 归属事实并修正误加 repository 段（第九轮重钉见下）。各轮仅 E2E 清理契约修订，无 API 契约变化。
- 主干复核（第九轮，origin/main 3d7b5edf，2026-12-29）：#240/#286 privatelink-endpoint 合入。重钉 runner.go:1662/1371/1046、sweeper.go:316/398/403/625/803、main.go:138,313/1046,1052、util.go:162–170、journalcmd/delete.go:17、report/model.go:242；stack.yaml:450/473/493/506–556 不变，新增 acr_privatelink_instance:568（规范 refund 带 --region cn-beijing --timeout 10m --delete-option）与 acr_privatelink_service:593。新增 journalfile/acr_privatelink.go：带 --region 规范/畸形 ACR cleanup 先行 Errors+break 对账、cleanup 禁重试＋确认；既有用例与本订阅 stripped teardown 均无 --region 不命中。锁 ce2b8b2f 未变、cr/2018-12-01 仍 127、4 任务 API 契约未变；waitFixtureReady/ValidateFixtureProbe 对本 fixture wait 放行；据此同步第四节点映射与门禁措辞（反例 30）。
- 分页证据链（第九轮）：252live4 真实 ListBuckets 完整单页丢零值（私有证据 <private-live-evidence>/logs/diag-listbuckets.log，脱敏）；记忆 a496e935（ossutil 丢零值，失效条件：输出层保留零值）；OSS 分页契约 2026-12-29 复核（四 List API 链接见下；MaxKeys/MaxUploads 限单页、IsTruncated 指明截断；官方未明文截断页必填满上限，本设计以零值丢弃实测＋==上限 fail-closed 双重保守，脆弱前提见第 1 项）。修订建议私有交接 <private-impl-handoff>/design-revision-proposal.md。
- [Issue #252](https://github.com/aliyun/elastic-compute-control-cli/issues/252)（目标、范围与验收、承接 #147 / 关联 #246）
- [acr.rule 设计](docs/design/acr/rule.md)（订阅规则契约、实例新建指示、DOCKER_HUB 单标签前置先例）
- Harness Memory eb5258f1（#244/#243 live 实测：订阅规则 NOT_EXIST 码族、Basic 能力边界、规则族分页忽略先例）
- 制品订阅用户指南页公开检索未命中（内置搜索不可用、候选 URL 404）；版本前提以 API 文档与实测为准。
- 默认桶处置契约与先例（本轮清理章节依据）：
  - [acr.instance 设计](docs/design/acr/instance.md)（第 6 版 --delete-option 归属证据链/三项判空/cleaned/retained/failed/退出码/RAM/--no-wait 互斥）
  - [acr.instance.privatelink-endpoint-service 设计](docs/design/acr/instance-privatelink-endpoint-service.md)（R239-05：退订受理与释放异步、--timeout 30m 先例、QueryOrders/GetOrderDetail 退款对账与 PaymentStatus 可 NULL、退订条目禁盲目重放）
  - [acr.repository.artifact-build-rule 设计](docs/design/acr/repository-artifact-build-rule.md)（删仓后 recyclebin/ 与 blob 残留、External profile 保守 retained、归属证据链清理先例）
  - [ACR 包年包月退款说明](https://help.aliyun.com/zh/acr/product-overview/refund-policy)（退订后对应 OSS 存储不默认删除）
  - [ACR 自定义 OSS Bucket 存储说明](https://help.aliyun.com/zh/acr/user-guide/configure-ram-access-control-when-using-a-custom-oss-bucket)（默认桶由 ACR 经服务关联角色创建、命名 <ACR实例ID>-registry、位于用户账号下）
  - OSS 数据面 API（官方版本 `2019-05-17`，经 ossutil 运行时承载）：[GetBucketInfo](https://help.aliyun.com/zh/oss/developer-reference/getbucketinfo)、[ListObjectsV2](https://help.aliyun.com/zh/oss/developer-reference/listobjectsv2)、[ListObjectVersions](https://help.aliyun.com/zh/oss/developer-reference/listobjectversions)、[ListMultipartUploads](https://help.aliyun.com/zh/oss/developer-reference/listmultipartuploads)、[DeleteBucket](https://help.aliyun.com/zh/oss/developer-reference/deletebucket)（服务端再次校验空桶）、[DeleteObject](https://help.aliyun.com/zh/oss/developer-reference/deleteobject)、[ListBuckets](https://help.aliyun.com/zh/oss/developer-reference/listbuckets)
  - OSS 接口面核实（第四轮）：ossutil_metadata.go 允许表与 OSS 2019-05-17 API 面均无租约/锁/归属/「使用中」原语（结论见第 3 项）。
  - BSS 退订与订单对账（`bssopenapi/2017-12-14`）：[RefundInstance](https://help.aliyun.com/zh/user-center/developer-reference/api-bssopenapi-2017-12-14-refundinstance)、[QueryOrders](https://help.aliyun.com/zh/user-center/developer-reference/api-bssopenapi-2017-12-14-queryorders)、[GetOrderDetail](https://help.aliyun.com/zh/user-center/developer-reference/api-bssopenapi-2017-12-14-getorderdetail)
  - #252 历史 live/followup 私有执行记录（脱敏，存执行端私有目录不入仓库）：R1/R4 ACR 侧清理回执、followup 只读核实（三个 run 专属桶各 23 对象版本残留，键仅限 blobs/ 与该轮 ns/repo recyclebin/）、R7 B1 授权后逐桶清理并回读 NotFound。

schema_version: 1