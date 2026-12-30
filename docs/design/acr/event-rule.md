# acr event-rule

资源：ACR 企业版事件中心通知规则（事件通知规则）。按企业版实例（InstanceId）与 RuleId 查询及维护 ACR 事件中心的通知规则：规则 ID/名称摘要列表、规则详情（派生）、更新事件类型/范围/渠道与事件配置、删除，以及规则维度的事件历史附加视图。

优先级：P1（ACR 扩展，承接 #147 ACR 产品；本 Issue #249 为维护者 COLLABORATOR 提交的中文新增资源请求）。

canonical ID：`acr.event-rule`（产品级资源，**无父资源**，先例 `specs/acr/rule.yaml` 的 `acr.rule`）。事件通知规则作用于整个企业版实例（事件范围可细化到命名空间/仓库，但规则本身挂在实例下），不嵌套到 `repository`/`instance` 命令路径。命令路径 `ecctl acr event-rule <action>`，schema ID `acr.event-rule`。

别名：`er`（event-rule 首字母缩写；RuleId 前缀 `crecr-` 与资源名无直接缩写对应，按资源名首字母设别名，先例 `acr.repository.build-record` 别名 `br`）。别名仅作输入捷径，schema、自省与文档索引仍用 canonical 名。

API 产品码：`cr`；API 版本：`2018-12-01`；风格：RPC（query 参数，HTTP|HTTPS，GET|POST）。固定元数据锁 `aliyun/aliyun-openapi-meta@0ad5159c3f0438bd776df27582e6c70335f1cf9c`（`internal/openapimeta/manifest.json`；本资源候选基线为 `b1dd30e`，2026-12-21 复核时主干 origin/main 为 `9805d5d9e4a762510a6718665cc3aab7b2024e5f`，两处 manifest revision 逐字一致，主干前移仅为 `pkg/engine` 修复，不含本资源契约变更）已含 `cr/2018-12-01`，本资源 4 个目标 API 全部在锁内，参数级必填性已逐项与官方帮助文档及锁内元数据核对一致（见「来源」）。本批元数据相对前批 `aeefa2238d97` 无 EventCenter API 变更（2026-12-21 本地复核）。

kind：`regional`；identity.field：`id`；identity.prefix：`crecr-`（RuleId 前缀，get/update/delete 位置参数按前缀校验，不符 exit 1）；output_root：one=`event_rule`、many=`event_rules`；事件历史视图 root=`event_records`（RecordId 前缀 `crecrr-`，仅输出，不做输入校验）。

本文件描述 `ecctl acr event-rule` 的 interface 级命令设计：每个操作对应哪些 ACR API、参数契约、条件必填、分页与输出归一、等待与错误归一。最终字段名与参数细节在资源 spec（`specs/acr/event-rule.yaml`，无 parent）中定义；实现时生成中文资源参考文档 `website/i18n/zh-Hans/docusaurus-plugin-content-docs/current/reference/resources/acr/event-rule.md`。

## 本轮续办范围（2026-12-23 · 仅离线 · 续办单 29cf1512）

本资源的设计与验收已在原单 978ca409 获维护者批准（批准稿 sha256 `a15b13c79e20…`，2026-12-21），并已完成实现、离线门禁与实测：run `249live2`（cn-beijing / public，13/13 步通过，ACR 与 EventBridge 双端清理已核实，清理日记 0 项）即为该资源生命周期与配对清理的实测证据。本节把**历史已交付实施**与**该轮待办**分开，下文各操作契约、校验与清理语义均为已批准且已实测的内容，该轮不改契约。

该轮（续办单 29cf1512，维护者 2026-12-23 18:59 回复 `fc1cf67a` 授权）仅承接**一轮离线修复与证据复用**，沿用唯一草稿 PR #318，不新建工单/PR：

- 备份原候选 head `89c4f296`（base `f1824345` / tree `afb0e13`）后同步最新 origin/main `97f1511`，解决冲突并保留主干有效变更，按仓库要求重建生成物（`make generate`）。
- 排查并修复 CodeQL High #6（`go/weak-sensitive-data-hashing`）与 PR #318 未结审查意见，定位 `specs/acr/event-pair.go:166`（配对指纹 `sha256.Sum256(raw)`）。修复须**保持配对指纹协议、双端清理保护与全部行为一致**（规范化 JSON 内容、摘要、校验分支、错误码、调用序列不变），不得以关闭告警/压制扫描/削弱校验代替修复。
- 补充分支与等价性离线回归，合并为一个修复批次，按新候选完成正式离线验证（`make review-final`）。
- 直接复用 `249live2` 的 13 步实测与双端清理证据：核验原始报告（sha256 `495c9e3b…`）、清理记录（sha256 `64366f60…`）与新候选等价性，保留原时间/轮次/清理并明确标注复用。

**该轮准入边界**：该轮设计批准**不授权**任何新增 live 运行、云调用、实测、购买、资源变更、清理重放、额外预算，也不授权推送/合并/发布。下文「验证与清理（E2E）」描述的 live 方案为**历史 249live2 实测**的记录，该轮仅复用其证据、零云调用；配对证据复用仍须在承接 live 节点取得绑定该节点与新候选的 `approve_acr_event_pair` 结构化批准（零云复用绑定卡）。等价性须离线证明：重基与 CodeQL 修复不改变 249live2 所验证的消费面行为（指纹黄金向量、错误分支、调用序列逐一对照）；无法证明时保留阻塞并说明精确缺口，不以复用伪装重跑。

## 本轮续办范围（2026-12-28 · 仅离线 · 续办单 3fe1647d）

上一轮（29cf1512）已随 PR #318 合并 main（merge commit `f2f873f`，即本轮候选基线，与核验时 origin/main 一致）。本轮承接维护者经 Issue #249 验收回填评论 8143870831 派发的三项**客户端校验收紧**（ACR-ER-01/02/03），属 resource_update 的兼容性修复：只拒绝此前被静默忽略的非法/误用输入，合法路径行为不变。本轮**仅离线**：客户端校验、回归测试与必要文档，零云调用、零实测、零新增授权；本设计批准不授权任何 live、云调用、购买、资源变更、清理重放、额外预算，也不授权推送/合并/发布。下文「验证与清理（E2E）」为历史记录，本轮不派发实测。

三项收紧与落点（错误码均为客户端 exit 1、0 云调用）：

- **ACR-ER-01 · update 非对象 event-config**：`--event-config` 顶层须为 JSON 对象，`null`/数组/标量一律客户端拒绝，码 `InvalidEventConfig`（沿用现有 i18n「--event-config 须为合法 JSON 对象」）。根因：`validate_event_rule_update` 用 `json.Unmarshal` 到 `map[string]any`，Go 对 `null` 不报错（得 nil map）而穿透；数组/标量已被 unmarshal 错误拒绝。修复：在该 before hook 解析成功后补 `config == nil` 判定。合法对象与嵌套 `notifyMethod`/`notifyConfig`/`notifyFilter` 校验不变。
- **ACR-ER-02 · list 非 records 模式的 --filter**：`list` 未带 `--records` 时任何 `--filter` 客户端拒绝，新增码 `InvalidEventRecordFilter`。根因：`--filter` 经 `applyFilterInput` 映射为输入字段后，非 records 模式 `rule_names` probe 仅消费 InstanceId，过滤被静默忽略并照常云调用。spec schema 无「模式缺席时禁用参数」的表达力，按 `acr.rule` `reject_invalid_list_filter` 先例新增 `client_reject: true` binding + before hook，作为 list workflow 首步，`when` 门控「非 records 且任一过滤字段存在」。带 `--records` 的 event-type/rule-id/repo-namespace/repo 过滤保持正常。
- **ACR-ER-03 · get 非 with-records 模式的分页**：`get` 未带 `--with-records` 时非默认 `--page`/`--limit`（默认 1/100）客户端拒绝，新增码 `InvalidEventRecordPagination`。根因：`--page`/`--limit` 仅被 `with_records` 门控的 `rule_records` probe 消费，非历史模式静默忽略。同按 `client_reject` binding + before hook 先例作为 get workflow 首步，`when` 门控「非 with_records 且 page≠1 或 limit≠100」。带 `--with-records` 的分页保持正常；显式传默认值（`--page 1` / `--limit 100`）不视为非默认、不拒绝。

新增错误码文案一律落在 `pkg/i18n`（中英双语），调用方只引用消息 ID。必要文档＝更新 `specs/acr/event-rule.yaml` 描述并 `make generate`（中英参考文档）；英文措辞遵守 event-rule help 的 create 子串守卫（用 recreation，不用 recreate）。

**兼容性结论**：三项均为对非法/误用输入的显式拒绝——此前这些输入被静默忽略（01 穿透到云调用、02/03 丢弃参数后照常云调用）；合法对象、records 过滤、with-records 分页等有效路径逐一保持不变。属低风险 bug-fix 收紧，不破坏有效契约。

**离线验证方案**：逐项补回归测试并以计数 caller 断言 0 云调用——01 在现有 `TestValidateEventRuleUpdateEventConfig` 增 null/标量/数组用例（断言 `InvalidEventConfig`、exit 1），并加 engine 级 update 用例证明 null 时 0 调用；02/03 各加 hook 级与 engine 级用例（非法组合断言对应码、exit 1、`len(caller.calls)==0`；合法模式断言正常调用序列），并覆盖「显式默认值不拒绝」「records/with-records 模式不受影响」。拒绝路径不触发任何 probe/binding 云调用。

## 本轮续办范围（2026-12-29 · ACR-ER-04 实测补验 · 续办单 c63c8f9c）

上一轮（3fe1647d）已随 PR #332 合并 main（merge commit `b02b1855`）。本轮承接 ARUN 续办回执（binding `5e4bb5f6…`，pending 仅此一项）的唯一待办验收 **ACR-ER-04 · 补验 event-config 与 EVENT_BRIDGE 的实测更新**。维护者经确认卡 `dc4a668f` / 回复 `6751a06b`（2026-12-29 20:04）确认恢复准备；该确认**仅启动续办，不授权**云变更、实测、更新、删除或清理。验收原文（逐字沿用原始签署登记，不改写）：

> 获得专用一次性规则、隔离通知目标和 update/delete 授权后，提交 EVENT_BRIDGE 与隔离占位 event-config，确认更新成功及 rule_id/rule_name 回读，不主动触发通知；删除后按原 RuleId 用 get/list 确认消失。

**缺口本质**：首轮 `249live2` 的 canonical update（下文第 5 步）仅提交 `--event-type`/`--event-scope`/`--rule-name`，EVENT_BRIDGE 与 event-config 只有离线请求断言、未经实测提交（原始 non-blocking 残余风险）；非法 JSON 负例与 249live2 均不能覆盖 04。本轮**仅补验 04、保留原 CLI 契约**：四操作 spec schema、hook、错误码与调用序列不变；改动为 canonical 用例成功 update 路径扩展、runner 私有 `--event-config` 展示脱敏扩展（见下）与覆盖登记重绑定（用例指纹变化后按新 live 运行重绑）。

**成功用例（渠道+配置，保持原名）**：专用一次性规则以 EVENT_BRIDGE 渠道与隔离占位目标控制台创建；04 update 同时提交 `--event-channel EVENT_BRIDGE` 与合法隔离 `--event-config`（JSON 对象，notifyMethod 属 http/https/dingding，notifyConfig 指向隔离占位目标，不指向真实生产回调），渠道与配置**逐字复现规则既有渠道与隔离目标**（经执行端私有 prerequisites 注入，不写入仓库/设计/公开材料），事件类型/范围保持基线（BuildCompleted/INSTANCE），使 update 对配对目标幂等。04 **保持原名**：显式提交 `--rule-name <原名>`（同名替换），按**原名**回读 `rule_id`/`rule_name`；既有改名覆盖保留为独立场景步（E2E 第 7 步）与既有离线测试，CLI 契约不变。

**离线断言**：
- 实际请求：计数 caller/请求捕获断言 UpdateEventCenterRule 同时携带 `EventChannel=EVENT_BRIDGE` 与 `EventConfig=<提交 JSON 字符串>`（query JSON 字符串，编码与锁内元数据一致），调用序列恰为一次 UpdateEventCenterRule + 回读 ListEventCenterRuleName。
- 脱敏：隔离占位地址/密钥不在步骤命令/`actions[]`/报告/日志回显完整值。既有整参数遮蔽仅覆盖 `--runtime-config`/`--build-config`、**不覆盖 `--event-config`**（维护者 87871833 虚构地址离线复现，本节点同基线 8787183 复核确认），按下节扩展 runner 遮蔽键集；断言输出不含原始敏感值与内部测试标记、真实请求字段不丢失。
- 兼容性：合法渠道+配置路径与既有契约一致（成功 update + 回读）；非法 JSON（InvalidEventConfig）、NAMESPACE 缺 namespaces（MissingParameter）负例与 records/with-records 有效路径不变。
- 判定分离：更新成功以 API 结果（Code 200/RequestId/RuleId）判定；规则存在与名称一致以 rule_id/rule_name 回读判定（ListEventCenterRuleName 仅返回这两字段）。**不声称能回读渠道/配置**——公开读接口不返回 event_config/event_channel。

**私有 event-config 的实际命令/展示分离（runner 脱敏扩展）**：runner 本有双路径——实际执行用 `vars.Render(st.Run)` 的未遮蔽命令（`runStep`），展示/报告经 `renderReportCommand` → `report.RenderCommand` 先在 authored source 遮蔽完整私有参数再插值渲染。本轮把 `--event-config` 纳入同一整参数遮蔽键集（`e2e/internal/report/redact.go` 的 `privateConfigFlag` 正则、`scrubPrivateConfigArguments` 键判断与 `privateConfigInlineKey` 回退同步扩展），复用插值前遮蔽机制，不新增独立脱敏分支；执行路径不经遮蔽，真实请求字段不丢失。非法 JSON 负例同样整参数遮蔽（fail-closed），exit 1/`InvalidEventConfig` 断言不受影响。覆盖矩阵（沿用 `TestNativeDryRunRedactsCompletePrivateArguments` 模式新增 `--event-config` 用例）：空格/等号传参（含 Tab/CR/LF 分隔）、引号包裹 flag 与相邻引号段、含单双引号 JSON、未引号含空格 JSON（json.Decoder 续读边界）、畸形插值/渲染失败（`***` 兜底，不回退私有原文）、dry-run 与依赖失败跳过路径、`Scrub` 诊断日志、`Run.Redact` 的 Command/Stdout/Stderr/Error/Checks.Detail、manifest teardown 与 attempt reason、JSON/HTML 报告产物、重复 Redact 幂等。离线验证：执行 argv 与计数 caller 仍逐字携带完整 `EventConfig` JSON；输出不含隔离占位地址与 `__ECCTL_PRIVATE_BEGIN__`/`__ECCTL_PRIVATE_END__` 等内部标记；runtime/build-config 遮蔽与既有 redactors 行为不变、公开 flag 不误遮蔽、既有测试全过。

**保证更新不改变原配对目标与指纹**：
- 机制：04 仅重提同一渠道与复现既有目标的隔离配置、基线事件类型/范围、**保持原名**，故事件模式/目标/指纹按设计不变。**04 不改名的原因**：`snapshot_event_pair`（`specs/acr/event-pair.go`）按 ACR **当前名**查 GetRule，指纹 ARN 绑定含原名的 `eventbus/default/rule/<name>`；ACR 改名不同步 EventBridge，改名后按新名查原配对必失败（EventPairPending），更新后复核不成立。改名场景的配对核验走 delete 路径（`check_event_pair`/`cleanup_event_pair` 按原 RuleId 取当前名、EventBridge 侧用原名快照+改名前指纹），由第 7 步与既有离线测试覆盖。
- 写前持久化：首次写操作（update）前经 reserve pair cleanup 步把联合清理记录（原名+更新前指纹+固定地域/surface/二进制摘要）持久化到 run-scoped `--cleanup-journal`，快照核验通过才派发写操作。
- 更新后复核：04 保持原名，`get --with-eventbridge` 按**原名**命中同一配对重读，断言指纹与更新前基线逐项一致；不一致（含服务端重建配对致 CreatedTimestamp 变化）→ **停止并保留记录**交维护者，**不自动重绑、不强删**。
- 响应丢失：update/delete 响应丢失只做有限次数只读对账（get/list+配对重读），不重发同一 mutation。
- 中断恢复：journal 回放先对账实际状态，跳过已完成 ACR 删除；按原地域/surface/二进制摘要恢复。
- 单侧消失：单侧 NotFound 不核销；两端分别回读均 absent 才核销同一条记录。
- 归属无法核实：固定身份/单实例/单一事件源类型/目标无法核验时按 EventPairMismatch/EventPairPending 停止并保留记录，不自动重绑或强删。
- 消失确认：删除后按**原 RuleId** get/list 确认消失（get NotFound exit 4、list 按原 RuleId 过滤为 0）；联合清理核对两端（acr_absent 与 eventbridge_absent 同真）。
- teardown/回放不越过原配对核验：teardown 固定形状 `ecctl acr event-rule delete <原RuleId> --instance <cri-id> --cleanup-eventbridge --eventbridge-rule-name <原名> --eventbridge-fingerprint <更新前指纹>`，`journalcmd` 只接受该形状。失败后 runner 自动 teardown 与中断后回放执行的都是同一条登记命令；配对核验在命令自身的 `check_event_pair`/`cleanup_event_pair` hook 内（ACR 删除前按原名重算指纹、EventBridge 删除前再核对），不依赖 runner 调度，任何失败/回放路径都不越过核验。指纹变化/原名被其他 RuleId 占用（同名替换）→ EventPairMismatch 停止保留记录、不发 DeleteRule；读失败/证据不足 → EventPairPending 保留待办。
- 本轮新增离线测试：①同名替换——engine 级 update 显式提交同名 `--rule-name`，断言请求 `RuleName=<原名>`、回读原名（扩展 `TestEventRuleUpdateReadback`）；原名被其他 RuleId 占用 → EventPairMismatch 零 DeleteRule（沿用 `TestEventPairCleanup` replace / `TestEventPairRejectsUnsafeCleanup` new-id）。②指纹变化——更新后复核指纹与基线不一致（CreatedTimestamp/目标/事件模式）→ 停止保留记录、不重绑不强删（扩展 recreated/target/event 模式至更新后复核）。③回读失败——update 回读 ListEventCenterRuleName 失败透传；配对重读 GetRule/ListRules 失败 → EventPairPending、journal 保留（沿用 fail/GetRule/ListRules）。④中断——update 后/双端删除间中断 → 自动 teardown/回放仍经原指纹核验、幂等不重复 mutation、单侧 NotFound 不核销（扩展 timeout/fail 与 runner journal 回放测试）。⑤脱敏——按上节矩阵新增 `--event-config` 用例。

**授权边界（本次仅改设计）**：不授权云操作、实测、更新、删除、清理、推送、合并或发布。实测前须在本单列明确切一次性规则（RuleId）、配对 EventBridge 规则（原名+指纹）、隔离通知目标与操作范围（update/delete/联合清理），另取得维护者绑定当前 live 节点的 `approve_acr_event_pair` 结构化批准（常规新卡路径；当前节点不在 archived-pair 只读策略内）。不主动触发通知，不披露真实地址或密钥；缺专用规则/隔离目标或归属无法核实时建立人工 Gate，不盲目重试、不扫删无关规则。

**离线验证方案**：生产改动预期为 canonical 用例扩展、`e2e/internal/report/redact.go` 的 `--event-config` 遮蔽扩展与覆盖登记（不改 spec/hook/CLI 契约）；离线跑 `make -C e2e lint`、spec lint 与全能力面检查（无新增 offline/invalid），补两字段实际请求/脱敏/兼容性断言与上述①–⑤用例。实测揭示客户端缺陷时按 finding 流程回退实施，不预设。live 按原授权与轮次门禁逐项 live-pass 并确认清理。

**第三稿修订（2026-12-29，回应 `5002774c`）**：①04 保持原名按原名回读（改名后按当前名查不到原配对），改名覆盖保留为第 7 步与既有离线测试、CLI 契约不变；补测同名替换/指纹变化/回读失败/中断，teardown 与回放均经登记命令自身的原配对核验。②`--event-config` 纳入整参数遮蔽键集、插值前遮蔽，覆盖空格/等号、含引号 JSON、失败/跳过路径、日志报告；离线验证请求字段不丢失、无测试标记、兼容现有脱敏。04 成功用例与授权边界沿用第二稿。

## 设计目标与范围

覆盖 Issue #249 验收的 4 个公开 API，收敛为 4 个 CLI 操作（list/get/update/delete），事件历史作为查询的附加视图：

| CLI 操作 | 触发 API | 说明 |
| --- | --- | --- |
| `list` | ListEventCenterRuleName | 实例内规则 ID/名称摘要列表（无分页参数） |
| `list --records` | ListEventCenterRecord | 实例级事件历史列表（页码分页，模式切换，先例 `ecs command list --invocations`） |
| `get <rule-id>` | ListEventCenterRuleName（派生精确匹配）；`--with-eventbridge` 附加 eventbridge:GetRule | 规则详情（默认）；`--with-records` 附加 ListEventCenterRecord 查询该规则事件历史；`--with-eventbridge` 核验原配对并返回指纹（见「显式清理原配对」） |
| `update <rule-id>` | UpdateEventCenterRule | 更新规则名称/事件类型/范围/渠道/事件配置 |
| `delete <rule-id>` | DeleteEventCenterRule；`--cleanup-eventbridge` 附加 eventbridge:ListRules/GetRule/DeleteRule | 删除规则（默认只处理 ACR）；`--cleanup-eventbridge` 按单独授权核验并清理原配对（见「显式清理原配对」） |

- **无 `create`**：事件中心公开接口无 CreateEventCenterRule，规则只能经 ACR 控制台创建（见「生命周期边界」）。CLI 不暴露 create，也不把控制台创建伪装成 API create。
- **无原生 Get**：公开接口无 GetEventCenterRule，`get` 由 ListEventCenterRuleName 派生精确匹配（先例 `acr.rule` build/trigger/sync 的派生 get）。
- 事件历史不单独成资源/顶层 action：按验收「事件历史属于规则查询的附加视图」，规则维度历史经 `get --with-records`，实例级带过滤的历史经 `list --records` 模式切换承载（先例 `ecs command get --with-results` 与 `list --invocations`）。不拆 `record list`/`history` 等 API 形态命令。
- **显式配对清理（opt-in 扩展）**：`get --with-eventbridge` 与 `delete --cleanup-eventbridge` 是按各自授权读取快照或核验并清理原 EventBridge 配对的唯一入口，不提供通用 EventBridge 规则或通知目标管理；普通删除只处理 ACR（见「显式清理原配对」）。该扩展不新增 CLI 操作，也不构成新增云操作授权。

## 生命周期边界（创建来源与 EventBridge 配对）

- 事件通知功能依赖事件总线 EventBridge：须先开通 EventBridge，且仅企业版实例支持。规则**只能在 ACR 控制台「实例管理 > 事件通知」创建**（公开 API 无 Create）；创建成功后 ACR 自动在 EventBridge 的 default 事件总线下创建一个**同名规则**并采用默认通知模板。
- 通知方式支持钉钉（Webhook 地址 + 加签密钥）、HTTP、HTTPS。在 ACR 修改规则会用默认规则覆盖 EventBridge 侧修改（EventBridge 侧改通知模板不同步回 ACR）。
- 配额与地域：每地域 ACR 与 EventBridge 各最多 10 条事件规则；华东金融云2、华南金融云1、华东金融云1、华北政务云1、伦敦地域暂不支持事件通知。EventBridge 按事件 ID 查询仅支持三天内事件。
- ACR 删除回执只覆盖当前实例的 RuleId。实测改名后，ACR 已查无该 ID，EventBridge 原名仍为 ENABLE。该观察不能证明所有删除都不会级联。普通删除保持原有行为，跨产品删除须显式选择。

### 显式清理原配对

仅用于维护者确认归属的专用规则。更新前先核对原始创建记录、地域、实例、事件类型及隔离通知目标。单凭同名无法证明所有权。以下命令使用相同的固定身份和地域。

```bash
ecctl acr event-rule get <crecr-id> --instance <cri-id> --with-eventbridge
ecctl acr event-rule delete <crecr-id> --instance <cri-id> --cleanup-eventbridge --eventbridge-rule-name <original-name> --eventbridge-fingerprint <fingerprint>
```

读取调用 EventBridge 2020-04-01 的 [GetRule](https://help.aliyun.com/zh/eventbridge/developer-reference/api-eventbridge-2020-04-01-getrule)。保存返回的 eventbridge_rule_name 和 eventbridge_fingerprint，改名后仍使用这份快照。指纹绑定实例、RuleId、包含账号地域和原名的 ARN、创建时间、事件模式、状态、描述及唯一目标。只返回非敏感摘要，不输出地址、凭证或目标参数。无法核验固定身份、单实例和单一事件源/类型或目标时停止。

联合删除额外需要 [eventbridge:ListRules](https://help.aliyun.com/zh/eventbridge/developer-reference/api-eventbridge-2020-04-01-listrules)、[eventbridge:GetRule](https://help.aliyun.com/zh/eventbridge/developer-reference/api-eventbridge-2020-04-01-getrule) 和仅限原规则的 [eventbridge:DeleteRule](https://help.aliyun.com/zh/eventbridge/developer-reference/api-eventbridge-2020-04-01-deleterule)。禁止同时使用 --force 和 --no-wait 中任一项（`--no-wait` 先触发 `ConflictingParameters`，`--force` 由 hook 返回 `EventPairFlags`）。先核验原始指纹（ACR 预期改名仍用原快照），再执行 ACR 删除并等待消失。重新读取 default 总线原名。已级联清理则跳过，仍存在则在删除前再次核对指纹。删除返回不明时只做有限次数的只读核验。两端确认后输出 event_rule.acr_absent 和 event_rule.eventbridge_absent。失权、读请求失败或证据不完整导致无法证明状态时按 `EventPairPending` 保留待办，原始指纹/归属不匹配按 `EventPairMismatch` 停止（见「错误归一」配对路径）；两种情况均保留日志，恢复时先对账，跳过已完成的 ACR 删除。

EventBridge 按名称删除，没有按版本条件删除的参数。预检无法完全排除最后一次核验与删除之间的同名替换。仅使用本轮独占的专用规则，禁止并发编辑或复用。
- 对 CLI 作用域的影响：本资源是「既有规则的查询与维护」资源，不是「规则 provisioning」资源。E2E 无法自建规则，须复用维护者授权的专用规则（见「验证与清理」）。

## 资源身份与定位

| 参数 | 字段 | 必填范围 | 说明 |
| --- | --- | --- | --- |
| `--instance` | InstanceId（`cri-`） | 所有操作 | 企业版实例 ID |
| 位置参数 `<rule-id>` | RuleId（`crecr-`） | get/update/delete | 事件规则 ID，前缀校验不符 exit 1 |

- 所有操作必填 `--instance`（4 个 API 的 InstanceId 在锁内元数据均 required=true，除 DeleteEventCenterRule 见下）。
- get/update/delete 以位置参数 `<rule-id>` 定位，前缀须为 `crecr-`。
- **DeleteEventCenterRule 必填性口径**：锁内元数据与官方文档把 InstanceId/RuleId 均标 `required=false`，但语义上二者缺一不可（无实例/规则 ID 无法定位删除目标）。CLI 按语义把 `--instance` 与 `<rule-id>` 都设为必填（客户端缺省 exit 1），实际服务端行为留 live 核实；不向服务端发送空定位参数。

## `ecctl acr event-rule update`

调用 [UpdateEventCenterRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-updateeventcenterrule)（POST，InstanceId+RuleId 必填）。可选参数与校验：

| flag | API 参数 | 校验 |
| --- | --- | --- |
| `--rule-name` | RuleName | 字符串 |
| `--event-channel` | EventChannel | 枚举 `EVENT_BRIDGE`（文档唯一取值） |
| `--event-type` | EventType | 枚举 5 值：`cr:Artifact:DeliveryChainCompleted`/`SynchronizationCompleted`/`BuildCompleted`/`ScanCompleted`/`SigningCompleted` |
| `--event-scope` | EventScope | 枚举 `INSTANCE`/`NAMESPACE`/`REPO`（API 默认 INSTANCE） |
| `--namespaces` | Namespaces | 字符串数组，`param_style=json`（Go hook 折叠点键，先例 `acr.instance.endpoint` Entries） |
| `--repo-names` | RepoNames | 字符串数组，`param_style=json` |
| `--repo-tag-filter-pattern` | RepoTagFilterPattern | 正则字符串 |
| `--event-config` | EventConfig | JSON 字符串，客户端结构校验（见下） |

- **场景触发的条件必填**（按事件范围语义，留 live 核实服务端是否强制）：`--event-scope NAMESPACE` ⇒ `--namespaces` 必填；`--event-scope REPO` ⇒ `--namespaces` 与 `--repo-names` 必填（`require_when`）。`INSTANCE` 范围不需要命名空间/仓库。客户端缺省 exit 1，不产生云调用。
- **事件渠道与配置结构校验**（验收「更新按实际事件渠道和配置结构校验」）：`--event-config` 须为合法 JSON **对象**（顶层须为 object；解析失败或顶层为 `null`/数组/标量均客户端 exit 1、码 `InvalidEventConfig`、0 云调用，其中 null 拒绝为本轮 ACR-ER-01 收紧；官方文档示例含尾随逗号属非法 JSON，CLI 拒绝并不照搬该示例）。解析成功后校验顶层 `notifyMethod`（若提供）属枚举 `http`/`https`/`dingding`；`notifyConfig`/`notifyFilter` 为对象。各通知方式 `notifyConfig` 的必需键（钉钉 Webhook+加签密钥、http/https 的 Url 等）官方仅给示例无完整 schema，**不做推测性强制键校验**，按 JSON 结构 + notifyMethod 枚举校验后透传服务端，实际服务端拒绝码留 live 观察。
- 数组参数 `--namespaces`/`--repo-names` 锁内 `param_style=json`：spec 整体绑定数组，由共享 caller（`pkg/aliyun/caller.go`）按锁内元数据 `param_style=json` 编码为单个 JSON 数组字符串（与 `acr.instance.endpoint` 先例同一线上契约），不下发重复点键。
- update 是同步接口，响应 `Code`（integer，成功值 200）、`RequestId`、`RuleId`。**回读能力边界**：ListEventCenterRuleName 只返回 `RuleId`/`RuleName`，`find_event_rule` 亦只产出 `rule_id`/`rule_name`，故默认回读只确认规则仍存在且名称与提交一致（present_after_update waiter，同步默认）；事件类型/范围/渠道/事件配置不被任何公开读接口返回，**不声称可回读**。这些字段的提交正确性由离线请求断言（参数编码、条件必填、枚举、event-config JSON 校验）与 UpdateEventCenterRule 的 API 结果分别判定。支持 `--no-wait`/`--timeout`。
- 至少提供一个可修改字段（纯定位无变更字段）客户端 exit 1，避免空更新。

## `ecctl acr event-rule delete`

调用 [DeleteEventCenterRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deleteeventcenterrule)（POST，InstanceId+RuleId，CLI 按语义必填，见「资源身份与定位」）。响应 `Code`（string，成功值 `success`）、`RequestId`。

- **`--force=false` 安全默认 + 存在性预检**：默认在 delete binding 的 before hook `ensure_event_rule_present`（ListEventCenterRuleName 精确匹配，与 `find_event_rule` 同一匹配逻辑）预检目标存在；缺失以客户端 NotFound（exit 4）拒绝，不调用 DeleteEventCenterRule。`--force` 跳过预检直接删除。预检与删除是两次独立调用，存在竞态窗口（先例 `acr.chart`/`acr.repository.release`/`acr.instance.privatelink-endpoint-service` 的 force 预检）。
- 普通删除默认检查精确 RuleId。--force 仅跳过普通 ACR 预检，不能代替配对授权。
- **`--cleanup-eventbridge`（显式配对清理，opt-in）**：须同时提供 `--eventbridge-rule-name` 与 `--eventbridge-fingerprint`（取自改名前 `get --with-eventbridge` 快照），与 `--force`/`--no-wait` 互斥。互斥判定分两级（见「错误归一」）：联合清理参数齐全时 `--no-wait` 先由 spec `conflicts`（`cleanup_eventbridge` vs `no_wait`）在参数校验阶段触发 `ConflictingParameters`；`--force` 不在 spec conflicts 内，由 `check_event_pair` hook 返回 `EventPairFlags`（dry-run、原名/指纹缺失或形状非法同码）。两者均为客户端 exit 1，不产生云调用。`check_event_pair` 在 ACR 删除前重新核验**原始指纹**：ACR 侧预期改名仍用原快照（按 RuleId 取当前名，EventBridge 侧始终用原名+原指纹），仅原始指纹/归属不匹配才 `EventPairMismatch`（exit 2，不可重试）；失权、读请求失败或响应不完整导致无法证明状态时按 `EventPairPending`（exit 2）保留待办，不写成指纹变化。ACR 删除并等待消失后，`cleanup_event_pair` 重读 default 总线原名、删除前再次核对指纹，两端回读均 absent 才输出 `event_rule.acr_absent`/`event_rule.eventbridge_absent`，否则 `EventPairPending`（exit 2，保留快照恢复时对账）。不带配对标志的普通删除不调用 EventBridge。详见「显式清理原配对」与「验证与清理」。
- 删除后默认等待 absent：经 `find_event_rule` hook 精确匹配耗尽确认目标消失（absent_after_delete waiter，同步默认）；支持 `--no-wait`/`--timeout`。
- 预检以 `api_calls` 登记 ListEventCenterRuleName preflight 供 drift 覆盖（先例 privatelink-endpoint-service）。

## `ecctl acr event-rule get`

调用 ListEventCenterRuleName，在同一 InstanceId 的 `RuleNames` 中按 RuleId **精确匹配**（公开 API 无 GetEventCenterRule，派生 get，先例 `acr.rule` trigger/sync）。

- 派生语义：命中即返回该规则视图（`rule_id`/`rule_name`）；遍历耗尽仍缺失归一项目通用 NotFound（exit 4）。查询失败（`Code != success` 或 `IsSuccess=false`，含 HTTP200 业务码形态）按失败透传，不得因 HTTP200 视为成功或误判 absent。ListEventCenterRuleName 无分页，单次全量返回后客户端精确匹配。
- **实现落点（复用既有引擎扩展，零引擎改动）**：沿用 `acr.rule`（#243）已交付的 opt-in 声明式 workflow `hook` step——spec 以 `hook: find_event_rule` 声明派生读，配 `api_calls` 透明登记 ListEventCenterRuleName、`not_found: error` 复用 NotFound 语义；派生读由 Go hook `find_event_rule`（`specs/acr/event-rule.go`）承担「全量列表精确匹配 + NotFound」这一 spec 无法表达的派生，经 `CallRaw` 调用并在 `actions[]` 留痕。该 hook step 已存在于引擎，本资源仅新增资源专属 hook，不改动既有 probe/binding/workflow 引擎行为：`find_event_rule`（派生 get、update 回读与 delete 消失断言复用同一 hook）、before hook `validate_event_rule_update`/`ensure_event_rule_present`（update 客户端校验、delete 存在性预检），以及配对专用 `snapshot_event_pair`/`check_event_pair`/`cleanup_event_pair`（`specs/acr/event-pair.go`，仅 `get --with-eventbridge` 与 `delete --cleanup-eventbridge` 触发，见「显式清理原配对」），附边界测试证明零回归。
- `--with-records`（附加事件历史）：显式开启后附加调用 ListEventCenterRecord（InstanceId + RuleId 固定为该规则），把该规则的事件历史合并进 get 视图（`records[]` + 历史分页）。分页参数 `--page`/`--limit`（默认 1/100）仅在 `--with-records` 模式有效：未带 `--with-records` 时非默认 `--page`/`--limit` 由 get workflow 首步的 `client_reject` 校验 binding 客户端拒绝（exit 1、码 `InvalidEventRecordPagination`、0 云调用，本轮 ACR-ER-03）；显式默认值不拒绝。spec schema 无法表达「模式缺席时禁用非默认分页」，故用 Go 校验 hook（先例 `acr.rule` `reject_invalid_list_filter`），不改引擎。历史为空时返回空 `records[]`（规则存在但无事件是合法状态，不判 NotFound）。历史查询失败按失败透传，不影响规则本体已命中的事实由 actions[] 留痕。先例 `ecs command get --with-results`、`acr.repository get --with-tags`（merge:true probe）。
- `--with-eventbridge`（配对快照，opt-in）：改名前经 `snapshot_event_pair` 核验 default 总线原同名规则，返回 `eventbridge_rule_name`/`eventbridge_fingerprint` 及创建时间、事件类型、目标类型的非敏感摘要，不输出目标地址、凭证或目标参数；须固定账号身份。快照在改名后继续使用，指纹绑定与停止条件见「显式清理原配对」。

## `ecctl acr event-rule list`

默认调用 [ListEventCenterRuleName](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listeventcenterrulename)（GET，仅 InstanceId 必填），返回 `RuleNames[].{RuleId,RuleName}`。

- **无分页**：该 API 锁内元数据与文档均无 PageNo/PageSize/NextToken 参数，一次返回全部规则摘要（先例 `acr.rule` trigger list 全量返回、`ack.version` list）。不暴露 `--page`/`--limit`/`--next-token`，输出省略顶层 total/pagination，不用当前数量冒充 total。
- **无服务端筛选**：API 无业务过滤参数，规则摘要模式不提供 `--filter`；未带 `--records` 时任何 `--filter` 由 list workflow 首步的 `client_reject` 校验 binding 客户端拒绝（exit 1、码 `InvalidEventRecordFilter`、0 云调用，本轮 ACR-ER-02），`--filter` 仅在 `--records` 事件历史模式有效。如需按字段过滤规则摘要，由调用方对输出做客户端过滤。
- 输出 `event_rules[]`，每项 `rule_id`/`rule_name`（snake_case，不泄漏 PascalCase 包装层）。响应 `Code`（string，成功值 `success`）、`IsSuccess`（bool）按成功判定处理（见「错误归一」）。

### `list --records`（事件历史模式切换）

指定 `--records` 时改调 [ListEventCenterRecord](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listeventcenterrecord)（GET，InstanceId 必填），查询实例级事件历史（先例 `ecs command list --invocations` 模式切换）。

- 页码分页：暴露 `--page`（PageNo，默认 1）与 `--limit`（PageSize，默认 100 或 API 最大值；文档示例 PageSize=30，实际上限留 live 核验），不暴露 `--next-token`（锁内无 token 分页）。输出顶层 `total`（TotalCount）与 `pagination.limit/returned/has_more`。
- 筛选全部走 `--filter key=value`（不设独立筛选 flag）：`event-type=`（EventType）、`rule-id=`（RuleId）、`repo-namespace=`（RepoNamespaceName）、`repo=`（RepoName）。
- 输出 root 切换为 `event_records[]`，字段 snake_case 归一：`record_id`/`rule_id`/`instance_id`/`rule_name`/`namespace`/`repo_name`/`tag`/`event_type`/`event_channel`/`event_notify_id`/`event_notify_method`/`create_time`/`update_time`。`CreateTime`/`UpdateTime` 为毫秒时间戳整数，按整数原样输出（不做时区/格式转换，避免臆测语义），文档注明单位毫秒。
- `--records` 与默认规则摘要列表互斥（同一 list 的两种模式），输出 root 随模式切换。

## 错误归一（普通路径 cr HTTP200 业务码 / 配对路径专用码）

### 普通路径（不带 `--with-eventbridge`/`--cleanup-eventbridge`）

cr/2018-12-01 大量错误以 HTTP200 + 响应体业务码返回，绕过 SDK 传输错误路径的 NotFound 归一（先例 `pkg/aliyun/acr_repository.go` per-product 业务码映射，经 `resourceResponseError` 分派）。本资源沿用该模式，在候选内新增 `pkg/aliyun/acr_event_rule.go` 对业务码做显式归一，保留原始 code/message/request_id 到 `actions[]`（`ecerrors.WithRawCause` + `WithRequestID`）：

- get（派生）：列表精确匹配耗尽缺失 → 客户端直接归一 NotFound（exit 4）；查询业务码失败按失败透传，不误判 absent。
- update/delete：服务端返回「规则不存在」业务码 → 归一 NotFound（exit 4），**按 live 实证码映射，不得凭操作名臆测**（未观察到的业务码不做推测性映射）。
- 成功判定：ListEventCenterRuleName/ListEventCenterRecord/DeleteEventCenterRule 的 `Code` 为 string（成功 `success`）、UpdateEventCenterRule 的 `Code` 为 integer（成功 200），`openAPIBusinessFields` 已把 {"","0","200","ok","success","successful"} 视为成功；各操作 `Code`/`IsSuccess` 实际类型与成功值原样保留，实际值记 live 观察。
- 前置/能力问题（实例未开通 EventBridge、地域不支持、配额超限）不归一 NotFound，按服务错误透传（exit 2）保留原始信息。
- 客户端校验错误（前缀不符、条件必填缺失、枚举非法、event-config JSON 非法、空更新）exit 1 且不产生云调用；云侧拒绝 exit 2 原样透传。

### 配对路径（`get --with-eventbridge`、`delete --cleanup-eventbridge` 及其 journal 回放）

配对路径由 `specs/acr/event-pair.go` 的 `snapshot_event_pair`/`check_event_pair`/`cleanup_event_pair` 承担，错误码按「能否证明两端状态」而非「指纹是否变化」划分，不走 cr 业务码 NotFound 映射（配对清理不把查不到判成可安全销账）：

| 码 | 类别/exit | 触发条件（对照实现） |
| --- | --- | --- |
| `ConflictingParameters` | 客户端 exit 1 | `--cleanup-eventbridge` 与 `--no-wait` 同用：spec `conflicts`（`cleanup_eventbridge` vs `no_wait`）在 `validateResourceActionInput` 中最先判定（先于 `require_when` 与 workflow hook，`pkg/cli/resource.go` `validateOperationConflicts`），不进入 hook、不产生云调用 |
| `MissingParameter` | 客户端 exit 1 | 配对参数组合不完整：`--cleanup-eventbridge` 缺原名或指纹，或给原名/指纹但缺 `--cleanup-eventbridge`；由 spec 通用 `require_when` 在参数校验阶段判定（与其他操作条件必填同机制，先于 workflow hook），不产生云调用 |
| `EventPairFlags` | 客户端 exit 1 | hook 判定标志非法：`--cleanup-eventbridge` 同时带 `--force`（不在 spec conflicts 内）或 dry-run，或原名/64 位十六进制指纹形状非法（`check_event_pair`/`cleanup_event_pair`）；不产生云调用 |
| `EventPairPending` | 服务端 exit 2（不可重试标记 false） | **无法证明状态**：失权/读请求失败、ACR ListEventCenterRuleName 失败或响应缺 RequestId/IsSuccess、EventBridge GetRule/ListRules/DeleteRule 非 Success、列表分页或 Total 与行数不一致、行缺名/总线不符、ACR 删除后仍可见目标、有限次回读仍未同时确认两端 absent、等待被中断。保留联合清理 journal 待办，按原绑定对账恢复，不销账 |
| `EventPairMismatch` | 服务端 exit 2（不可重试标记 false） | **原始指纹或归属不匹配**：固定账号/地域/实例/RuleId 缺失或不符、原名被其他 RuleId 占用（同名替换）、同 ID 重复命中、ARN/创建时间/事件模式/状态/描述/唯一目标与快照不符、重算摘要与提供指纹不一致、ACR 删除前原配对已消失而 ACR 规则仍在。停止并交维护者，不自动改写目标 |

- **ACR 预期改名不是不匹配**：`check_event_pair`/`cleanup_event_pair` 按原 RuleId 取 ACR 当前名（改名后为新名），EventBridge 侧一律用 `--eventbridge-rule-name` 原名 + 改名前指纹核验；改名本身不触发 `EventPairMismatch`，只有原名归属被他人占用或原始指纹不匹配才停止。
- **失权 ≠ 指纹变化**：权限错误、超时或读失败一律 `EventPairPending`（待办保留），不得记为 `EventPairMismatch`；仅当能读到完整响应且证明与原始快照不一致时才 `EventPairMismatch`。
- **单侧 absent 不销账**：`acr_absent`/`eventbridge_absent` 须同时为真；`DeleteRule` 回执丢失按有限次只读核验对账（`absence_reconciled`），仍不确定则 `EventPairPending`，不重发第二次 DeleteRule。
- 配对错误消息经 `pkg/i18n`（`EventPairFlags`/`EventPairMismatch`/`EventPairPending`），不回显目标地址、凭证或 Webhook 校验细节。

## 敏感值处理（event_config 通知凭据）

`--event-config` 的 `notifyConfig` 可能携带钉钉 Webhook 地址、加签密钥或 http/https 回调 URL（含 token），属敏感值。沿用项目现有脱敏机制（`pkg/aliyun/caller.go` 的 URL/赋值脱敏与 `e2e/internal/report/redact.go` 报告脱敏），不新增脱敏分支；`actions[]`/报告中不回显完整敏感地址/密钥。E2E 用隔离、占位的通知目标（不指向真实生产回调）。**配置内容不可回读**：公开读接口不返回 `event_config`，验收不以「配置回读一致」为断言，改以离线请求断言校验结构校验与脱敏行为、以 UpdateEventCenterRule 的 API 结果判定提交成功，且不实际触发回调。测试环境标识一律用占位符。

## 权限与计费前提

RAM 授权项（均为实例级资源 `acs:cr:{#regionId}:{#accountId}:instance/{#InstanceId}`，以官方授权表为准）：

| API | RAM action | 访问级别 |
| --- | --- | --- |
| ListEventCenterRuleName | cr:ListEventCenterRuleName | get |
| ListEventCenterRecord | cr:ListEventCenterRecord | get |
| UpdateEventCenterRule | cr:UpdateEventCenterRule | update |
| DeleteEventCenterRule | cr:DeleteEventCenterRule | delete |

EventBridge 配对清理（仅 `get --with-eventbridge` 与 `delete --cleanup-eventbridge` 触发；授权项按 EventBridge 2020-04-01 官方授权表核对，规则级资源授权）：

| API | RAM action | 访问级别 | 资源类型 |
| --- | --- | --- | --- |
| ListRules | eventbridge:ListRules | get | `acs:eventbridge:{#regionId}:{#accountId}:eventbus/default/rule/*` |
| GetRule | eventbridge:GetRule | get | `acs:eventbridge:{#regionId}:{#accountId}:eventbus/default/rule/{#RuleName}` |
| DeleteRule | eventbridge:DeleteRule | delete | `acs:eventbridge:{#regionId}:{#accountId}:eventbus/default/rule/{#RuleName}` |

- 命令调用链：`get --with-eventbridge` = cr:ListEventCenterRuleName + eventbridge:GetRule；`delete --cleanup-eventbridge` = cr:ListEventCenterRuleName（预检/对账）+ cr:DeleteEventCenterRule + eventbridge:ListRules + eventbridge:GetRule + eventbridge:DeleteRule。普通 `delete`（不带 `--cleanup-eventbridge`）只需上表 ACR 权限，不调用 EventBridge。
- 配对清理只读核验限定 default 总线；最小权限下 eventbridge:DeleteRule 仅授予原规则名对应的规则资源，不授予其他总线或其他规则。

- 流控：update/delete 5 次/秒，list 类 10 次/秒。
- 功能前提：企业版实例 + 已开通 EventBridge；地域须支持事件通知（见「生命周期边界」 unsupported 列表）；每地域 ACR/EventBridge 各 10 条规则配额。
- 计费：ACR 事件通知本身不额外收取 ACR 费用；事件经 EventBridge default 总线路由，可能产生 EventBridge 侧事件路由费用（按 EventBridge 计费规则）。本资源 E2E 复用既有授权实例与专用规则，不新建付费实例，增量计算成本为零；事件历史查询为只读。

## 兼容性

- 纯新增产品级资源：`specs/acr/product.yaml` 的 resources 列表**仅追加 `event-rule`**，不重写已交付的 instance/namespace/repository/chart/instance-custom-domain/instance-endpoint/instance-privatelink-endpoint-service/repository-release/repository-artifact-build-rule/rule/repository-build-record 等共享条目。
- 新增 `specs/acr/event-rule.yaml`、`specs/acr/event-rule.go`（`find_event_rule` hook + `validate_event_rule_update`/`ensure_event_rule_present` before hook + event-config 校验）、`specs/acr/event-pair.go`（`snapshot_event_pair`/`check_event_pair`/`cleanup_event_pair` 三个资源专属 workflow hook，仅 `get --with-eventbridge` 与 `delete --cleanup-eventbridge` 触发）、`pkg/aliyun/acr_event_rule.go`（业务码归一）；`resourceResponseError` 分派表追加本资源入口，不改既有资源分支。
- **既有行为零回归**：派生 get/回读/消失断言复用 `acr.rule`（#243）已交付的 opt-in workflow `hook` step，仅新增资源专属 hook 函数；不改 `pkg/engine` 行为。`pkg/aliyun/caller.go` 仅对 `acr.event-rule` 的 EventBridge 配对 DeleteRule 禁用自动重试（按名称删除无版本条件，重试须先经工作流重新核验原指纹）。普通 delete 路径不带配对标志时不调用 EventBridge。附 hook、journal、runner、sweeper 边界测试。
- E2E 支撑：`e2e/internal/runner` 在 `acr/event-rule` 非 dry-run 时要求 serial、显式 `--surface`、run ID、独占 `--cleanup-journal` 且禁止 `--keep`；首次写操作前登记联合删除 teardown，`journalcmd` 只接受固定形状的 `ecctl acr event-rule delete ... --cleanup-eventbridge ...`，并要求 `event_rule.acr_absent` 与 `event_rule.eventbridge_absent` 同时为真才核销。
- 改 specs 后运行 `make generate` 并提交生成物 `pkg/spec/catalog_generated.go`；离线阶段跑 spec lint 与全能力面检查，确认既有 binding/probe 不受影响。
- 分支覆盖键 `acr/event-rule`；live delta 仅本资源 4 个操作（list/get/update/delete，list 含 --records 模式，get 含 --with-records 与 --with-eventbridge 视图，delete 含 --cleanup-eventbridge 双端清理断言）。`e2e/coverage.yaml`/`e2e/sweep.yaml` 只追加不重写已交付内容。
- 交付物：资源规格 `specs/acr/event-rule.yaml`、本设计、中文资源参考文档、生命周期 E2E 用例 `e2e/cases/acr/event-rule-lifecycle.yaml`；合并评审通知附中文资源文档链接。

## 验证与清理（E2E）

授权执行端、身份、地域：沿用本工作项既有授权的 E2E 测试身份（AccountId `<account-id>`、RAMUser `<ram-user-id>`、可信 STS pin、私有配置 `ECCTL_CONFIG_PATH=<private-config-path>` profile `<e2e-profile>`）。真实账号/用户标识、配置路径与 profile 名仅存执行端私有配置与 run-local 私有记录，不写入仓库、设计文档或操作日志。地域 cn-beijing（共享保护实例所在地域，支持事件通知）。run-scoped 资源用 run-id 前缀命名，public 面。

**关键前置（服务专属测试源，须维护者提供）**：事件中心无公开 Create API，规则只能控制台创建，执行 Agent 无法自建。按验收「验收复用授权的专用规则和通知目标」，E2E 复用维护者授权的**专用一次性事件规则**与隔离通知目标：

- 受保护 lookup 实例 `<cri-id>`（cn-beijing 企业版，零变更：禁止退订/删除/改配置；可复用维护者授权的既有共享保护实例，真实实例 ID 经私有配置注入，须 live 预检确认其已开通 EventBridge 且支持事件通知）。
- 维护者授权的专用规则 `<crecr-rule-id>`（控制台创建，通知目标为隔离占位 http/https/钉钉 Webhook，不指向真实生产回调）：该规则授权本轮**可删除**（delete 验收即清理），删除后不恢复；或维护者按轮提供新的专用规则。环境标识（实例/规则/通知目标/凭证）仅经执行端本地私有配置注入，不进入仓库与任何公开材料。
- 缺少可用专用规则/通知目标或实例未开通 EventBridge 时，按 RequestId 在 Harness 反馈维护者建立人工 Gate，不盲目重试、不扫描/删除无关规则。

canonical 用例 `e2e/cases/acr/event-rule-lifecycle.yaml`（一个资源一个 canonical lifecycle case），surface public。live 前先 `make -C e2e lint`；public 用例 runner 参数 `--ecctl-bin e2e/bin/ecctl-public --surface public`。顺序断言：

1. `list --instance <cri-id>`：断言专用规则 `<crecr-rule-id>` 在 `event_rules[]` 中（rule_id/rule_name 匹配）。
2. `get <crecr-rule-id> --instance <cri-id> --with-eventbridge` 核对专用规则、原名、事件和授权指纹。不存在 ID 的普通查询返回 NotFound。
3. `get <crecr-rule-id> --instance <cri-id> --with-records`：附加事件历史视图（可为空 `records[]`），分页字段存在。
4. `list --records --instance <cri-id> [--filter rule-id=<crecr-rule-id>] --limit 1`：实例级历史页码分页、total/pagination 断言。
5. `update <crecr-rule-id> --instance <cri-id> --event-type cr:Artifact:BuildCompleted --event-scope INSTANCE --rule-name <original-name> --event-channel EVENT_BRIDGE --event-config <isolated-placeholder-config>`（ACR-ER-04：成功 update 同时提交渠道与合法隔离配置，复现专用规则既有渠道与隔离目标，取值经私有 prerequisites 注入；**保持原名**——`--rule-name` 显式提交原名做同名替换）：回读只断言规则仍存在且 `rule_id`/`rule_name` 与提交一致（按**原名**回读；ListEventCenterRuleName 仅返回这两个字段）；事件类型/范围/渠道/配置不做回读断言，其提交正确性由离线请求断言（两字段实际请求、脱敏、兼容性）与 UpdateEventCenterRule 的 API 结果判定。
6. `get <crecr-rule-id> --instance <cri-id> --with-eventbridge` 更新后复核：04 保持原名，按原名命中同一配对，断言 `eventbridge_rule_name`/`eventbridge_fingerprint` 与更新前基线逐项一致（不一致 → 停止并保留记录，不自动重绑、不强删）。
7. `update <crecr-rule-id> --instance <cri-id> --rule-name <run-id-name>`（既有改名场景保留为独立步：仅改名，回读断言新名；改名后不做 `get --with-eventbridge` 配对重读——其按 ACR 当前名查 GetRule，改名后查不到原配对）。后续联合删除仍用改名前原名快照：`check_event_pair`/`cleanup_event_pair` 按原 RuleId 取当前名、EventBridge 侧用原名 + 原指纹核验，改名本身不触发 EventPairMismatch。
8. 条件必填负例（`--event-scope NAMESPACE` 缺 `--namespaces`）exit 1；非法 `--event-config` JSON exit 1（客户端拒绝，0 云调用）。
9. 以上述联合删除命令清理（原名 + 更新前指纹）。确认两个 absent 字段及 ACR get/list 回读。普通删除已不存在的规则返回 NotFound。

本轮在私有 prerequisites.acr.event_rule 中提供 rule_id、eventbridge_rule_name、eventbridge_fingerprint，明确获得两端授权后才设置 allow_pair_delete=true。绑定同一运行的 --cleanup-journal，禁止 --keep。先验证快照，再在首次写操作前持久化联合删除命令。按原始地域、surface 和二进制摘要恢复。哪个服务已清理以查询结果为准。两端分别回读并核销同一条记录，单侧 NotFound 不得核销。不得用原始 API 替代登记命令，不扫删其他规则，不直接操作通知目标或受保护实例。

**live 授权前置（29cf1512 轮历史记录）**：维护者已确认执行端签发服务与 STS 身份核验恢复，凭证不再构成阻塞。29cf1512 轮为仅离线修复 + 证据复用轮：`249live2` 已使用维护者授权的专用一次性规则完成实测与双端清理（规则已删除、清理日记 0 项），该轮**不执行新增 live 运行、零云调用**，直接复用该实测与清理证据。设计批准与凭证可用均**不授权**更新/删除规则、发送通知或新增 live；配对证据复用须在承接 live 节点取得绑定该节点与新候选的 `approve_acr_event_pair` 结构化批准（零云复用绑定卡），并离线证明新候选与 249live2 候选的消费面等价。证据不足或等价性无法证明时，保留阻塞并说明精确缺口，不以复用伪装重跑，不请求新的写入或删除权限。

**live 授权前置（c63c8f9c 轮 · ACR-ER-04 · 当前状态）**：本轮为实测补验轮，区别于 29cf1512/3fe1647d 离线轮。维护者 2026-12-29 20:04 回复 `6751a06b` 仅确认恢复准备，**不授权**云变更/实测/更新/删除/清理。实测前须在本单列明确切的一次性规则（RuleId）、配对 EventBridge 规则（原名 + 指纹）、隔离通知目标与操作范围，另行取得维护者绑定当前 live 节点的 `approve_acr_event_pair` 结构化批准（常规新卡路径）。首轮 249live2 规则已删除，本轮须由维护者提供新的专用一次性规则（控制台创建，EVENT_BRIDGE 渠道 + 隔离占位目标）及与之匹配的隔离配置；执行 Agent 无法自建（无公开 Create API）。不得主动触发通知，不披露真实地址或密钥。设计批准**不授权**实测；缺少专用规则/隔离目标或归属无法核实时建立人工 Gate。

## 待核实契约（live 观察项，不阻塞设计）

- DeleteEventCenterRule 服务端对 InstanceId/RuleId 缺失的实际拒绝码（元数据/文档标 required=false，CLI 按语义必填）。另在有独立授权的专用样本上对照未改名删除的服务端行为。
- update/delete 的「规则不存在」业务码（用于 NotFound 归一，须实证后映射，不臆测）。
- `--event-scope NAMESPACE/REPO` 时服务端是否强制 namespaces/repo_names（条件必填的服务端口径）。
- `--event-config` 各 notifyMethod 的 notifyConfig 必需键与服务端拒绝码（官方仅示例无完整 schema）。
- ListEventCenterRecord PageSize 实际上限/默认（文档示例 30）；CreateTime/UpdateTime 毫秒时间戳语义。
- 各操作 Code/IsSuccess 实际类型与成功值（List/Delete string success、Update integer 200）的 live 一致性。
- 受保护实例是否已开通 EventBridge、是否存在可用专用规则（live 预检）。
- 同名 update 同时提交 `--event-channel EVENT_BRIDGE` 与合法隔离 `--event-config` 的服务端实际接受性，及配对 EventBridge 目标/指纹是否保持不变（含服务端是否重建配对规则致 CreatedTimestamp 变化）；指纹变化时按协议停止并保留记录，不自动重绑、不强删（ACR-ER-04 live 观察项）。

## 暂不进入主命令面的 API

- 规则创建：无公开 CreateEventCenterRule API，控制台专属，本期不支持 CLI create。
- 独立 Get 详情：无公开 GetEventCenterRule API，get 由 ListEventCenterRuleName 派生。
- 通用 EventBridge 规则/通知目标管理：属 EventBridge 产品（eventbridge），不在本资源（cr）范围；本资源不提供通用 EventBridge 规则或通知目标管理，普通删除只处理 ACR。仅 `get --with-eventbridge` 与 `delete --cleanup-eventbridge` 按各自授权读取快照或核验并清理原配对（见「显式清理原配对」与「权限与计费前提」），不操作其他规则、其他总线或通知目标。
- 个人版（`cr/2016-06-07` ROA）：不在固定元数据锁，本期不支持。
- 已交付 `acr.rule` 的七类规则（build/trigger/scan/chain/subscription/lifecycle/sync）：与本资源不重叠，不重复。

## 来源

- 官方帮助文档（2026-12-21 本地抓取核对，参数必填性/授权项/响应字段逐项比对；抓取副本存执行端 run-local 私有目录，不入仓库）：
  - [ListEventCenterRuleName](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listeventcenterrulename)（InstanceId 必填；RuleNames[].RuleId/RuleName；无分页；Code string success/IsSuccess bool；cr:ListEventCenterRuleName get）
  - [UpdateEventCenterRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-updateeventcenterrule)（InstanceId/RuleId 必填；RuleName/EventChannel(EVENT_BRIDGE)/EventType(5 枚举)/EventScope(INSTANCE/NAMESPACE/REPO 默认 INSTANCE)/Namespaces(json array)/RepoNames(json array)/RepoTagFilterPattern/EventConfig(JSON string) 可选；Code integer 200/RequestId/RuleId；cr:UpdateEventCenterRule update）
  - [DeleteEventCenterRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deleteeventcenterrule)（InstanceId/RuleId 元数据+文档标 required=false，语义必填；Code string success/RequestId；cr:DeleteEventCenterRule delete）
  - [ListEventCenterRecord](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listeventcenterrecord)（InstanceId 必填；EventType/RuleId/RepoNamespaceName/RepoName/PageNo/PageSize 可选；Code/IsSuccess/PageNo/PageSize/TotalCount/Records[].{RecordId(crecrr-)/RuleId/InstanceId/RuleName/Namespace/RepoName/Tag/EventType/EventChannel/EventNotifyId/EventNotifyMethod(http/https/dingding)/CreateTime/UpdateTime(ms int)}；cr:ListEventCenterRecord get）
  - [使用EB创建事件通知](https://help.aliyun.com/zh/acr/user-guide/create-an-event-notification)（控制台创建、EventBridge 同名规则自动创建、钉钉/HTTP/HTTPS 通知、10 条/地域配额、unsupported 地域、ACR 修改覆盖 EventBridge、事件历史三天查询）
  - [GetRule](https://help.aliyun.com/zh/eventbridge/developer-reference/api-eventbridge-2020-04-01-getrule)（EventBusName/RuleName 必填；Data.{Status,EventBusName,RuleARN,Description,Targets[].{Id,Type,Endpoint},FilterPattern,CreatedTimestamp,RuleName}；Code/Success/RequestId；eventbridge:GetRule get，资源 `eventbus/{#EventBusName}/rule/{#RuleName}`）
  - [ListRules](https://help.aliyun.com/zh/eventbridge/developer-reference/api-eventbridge-2020-04-01-listrules)（EventBusName 必填；RuleNamePrefix/Limit(≤100)/NextToken 可选；Total/Rules/NextToken；eventbridge:ListRules get，资源 `eventbus/{#EventBusName}/rule/*`）
  - [DeleteRule](https://help.aliyun.com/zh/eventbridge/developer-reference/api-eventbridge-2020-04-01-deleterule)（EventBusName/RuleName 必填；Code string 成功 `Success`/Success bool/RequestId；eventbridge:DeleteRule delete，资源 `eventbus/{#EventBusName}/rule/{#RuleName}`；无版本或条件删除参数）
- 固定元数据锁 `aliyun/aliyun-openapi-meta@0ad5159c3f0438bd776df27582e6c70335f1cf9c`（cr/2018-12-01；4 个目标 API 参数级必填性/param_style 与官方文档一致，2026-12-21 本地复核：ListEventCenterRuleName InstanceId required=true 无分页；UpdateEventCenterRule InstanceId/RuleId required=true、Namespaces/RepoNames param_style=json；DeleteEventCenterRule InstanceId/RuleId required=false；ListEventCenterRecord InstanceId required=true、PageNo/PageSize int。eventbridge/2020-04-01：GetRule/ListRules/DeleteRule 的 EventBusName required=true，GetRule/DeleteRule RuleName required=true，与官方授权表一致）。
- 先例：`specs/acr/rule.yaml` 与 `docs/design/acr/rule.md`（产品级规则资源、派生 get、opt-in workflow hook step、无分页 list、cr HTTP200 业务码归一、force 预检）；`specs/acr/repository-build-record.yaml`/`docs/design/acr/repository-build-record.md`（--with-* 附加视图、require_when 条件必填、页码分页、live 观察项不阻塞设计）；`specs/ecs/command.yaml`/`docs/design/ecs/command.md`（get --with-results 与 list --invocations 模式切换）；`specs/acr/instance_endpoint.go`（param_style=json 数组 Go hook 折叠点键）；`docs/design/cli-design-rules.md`（Action 词表、分页、--with-*、--filter、delete --force=false、章节顺序）。
- 既有授权与实证：本工作项 clarify 分类（taskType=resource_new、cr/2018-12-01、4 接口无 Create/Get）；E2E 测试身份 pin 与共享保护实例标识（cn-beijing Enterprise_Basic RUNNING，lookup-only）仅存执行端私有配置与 run-local 私有记录。Workspace 记忆 `b732b220`（cr HTTP200 业务码归一）、`584bc5d5`（instance endpoint param_style=json 折叠点键）、`b5832e8a`（离线 Go 探针方法）。
- 2026-12-21 只读复核（R3 配对清理补丁接入后）：**候选基线** `b1dd30e65964fddb01289c015efdf6b743a5f7e3`（#298），当时 origin/main 与之一致；**送审前复核时主干**已前移至 `9805d5d9e4a762510a6718665cc3aab7b2024e5f`（#294 `pkg/engine` 拒绝路径修复），`b1dd30e..9805d5d` 仅含 `pkg/engine/engine.go`、`pkg/engine/operation.go`、`pkg/engine/binding_boundary_test.go`，不触及本资源 spec、hook、元数据锁与覆盖登记。两处 `internal/openapimeta/manifest.json` 的 revision 均为 `0ad5159c3f0438bd776df27582e6c70335f1cf9c`（364 产品/28078 操作，候选侧 `make metadata-check` 通过），锁内 4 个 EventCenter API 与 EventBridge GetRule/ListRules/DeleteRule 的必填性、授权项与官方文档逐项一致。以上为带版本号的核验记录，不把候选基线表述为当前主干；重基到复核时主干由 implement_candidate 执行。契约核准以官方文档+锁内元数据为准；live 观察项留 live_e2e（须先取得专用规则、隔离通知目标与双端清理的一次性明确授权）。
- 2026-12-23 只读复核（续办 29cf1512 离线修复轮）：原候选 head `89c4f296dfe67a527eaf6d2885050780150bda7d`（base `f1824345f2ecc2f5c2d2913f8d5b0a5a4c4d8743` / tree `afb0e1319185ee334b16f8be0e7a977d94795917`）已过期；本轮重基目标为核验时 origin/main `97f1511abe2dfa40908b333fac1c74d0e449d10b`。`f1824345..97f1511` 含 5 提交（#322/#316 storage-domain-routing、#314 parse5 安全升级、#317 custom-domain、#319 sync-task），不触及本资源消费面（`specs/acr/event-rule.{yaml,go}`、`event-pair.go`、`pkg/aliyun/acr_event_rule.go`、配对 DeleteRule 重试抑制、e2e runner/journalcmd）的契约；冲突仅落在共享追加型文件（`e2e/coverage.yaml`、`e2e/sweep.yaml`、`specs/acr/product.yaml`、`pkg/i18n/i18n.go`、`pkg/spec/catalog_generated.go`、`drift-baseline.json`、`pkg/aliyun/fcsandbox_{team,template}.go`、中英文参考/示例索引），按保留主干有效变更 + 重建生成物处理。两处 `internal/openapimeta/manifest.json` revision 均为 `0ad5159c3f0438bd776df27582e6c70335f1cf9c`，cr/2018-12-01 四个 EventCenter API 与 EventBridge GetRule/ListRules/DeleteRule 契约不变。以上为带版本号与日期的核验记录，不把固定基线表述为始终有效的当前主干；重基与冲突解决由 implement_candidate 执行，主干再前移按常设规则自动同步。