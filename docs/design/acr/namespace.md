# acr namespace

资源：ACR 镜像仓库命名空间（容器镜像服务企业版实例内）

优先级：P1

别名：`ns`

canonical ID：`acr.namespace`；`kind=regional`；API 产品 `cr`，版本 `2018-12-01`，RPC 风格。依据固定元数据锁 aliyun-openapi-meta@0ad5159c3f0438bd776df27582e6c70335f1cf9c（`internal/openapimeta/manifest.json`，cr/2018-12-01 共 127 操作）与官方文档逐项核对。

本文件描述 `ecctl acr namespace` 的 interface 级命令设计：每个操作命令对应哪些 ACR API，不展开完整 flag、参数结构和输出结构；多 API 命令写明触发 flag。

## 资源身份与 CLI 作用域

- 顶层资源 + 父引用 flag：`ecctl acr namespace <action> [name] --instance <cri-id>`，参考 `ack nodepool --cluster` 模式，不压平为 `acr.instance.namespace`。`--instance` 在所有操作中必填，映射 API 的 `InstanceId`。
- 身份以实例内 `NamespaceName` 为自然键（`identity.field=name`）；`NamespaceId`（`crn-` 前缀）仅作为输出字段。get/update/delete 用位置参数 `[name]`，create 用 `--name`（目标尚不存在，参考 `rg group create --name`）。
- `output_root`：one=`namespace`，many=`namespaces`。
- 生命周期：create 同步创建 → `NORMAL` → update 同步修改 → delete 进入 `DELETING` → 消失。无异步任务 ID，mutation 默认回读资源视图；delete 默认等待 absent，支持 `--no-wait`/`--timeout`。
- 合并顺序 instance→namespace→repository：本子项依赖 acr.instance 子项先合入（`specs/acr/product.yaml` 与实例前置模式），从最新 `origin/main` 实施；共享面（product.yaml resources 列表、`pkg/spec/catalog_generated.go`、`e2e/coverage.yaml`）只追加不重写已交付内容。改 specs 后必须 `make generate` 并提交生成物。

## `ecctl acr namespace create`

调用 API：

- [CreateNamespace](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createnamespace)：创建命名空间。
- [GetNamespace](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getnamespace)：创建后回读命名空间视图。

参数契约（官方文档 + 固定元数据一致）：

- 必填：`InstanceId`（`--instance`）、`NamespaceName`（`--name`，2-120 位小写字母/数字，分隔符 `_` `-` `.` 不能在首尾）。
- 可选：`AutoCreateRepo`（`--auto-create-repo`，boolean，推送时自动创建仓库）、`DefaultRepoConfiguration`（`--default-repo-configuration`，JSON 字符串或 `@file.json`，元数据 `param_style=json`）。对象内 `repo_type`（PUBLIC/PRIVATE）与 `tag_immutability`（boolean）为条件必填（传入该对象时必需）；`artifact_build_rule_parameters` 可选，其内 `image_index_only` 必填。对象含嵌套对象，超出 inline 浅层边界，按设计规则只接受 JSON/`@file`，字段用 snake_case。
- `DefaultRepoType` 请求参数已被官方文档标记 deprecated（元数据响应字段亦 `deprecated:true`），不暴露输入 flag，见「暂不进入主命令面的 API」。

注意事项：同步接口，成功后默认回读 GetNamespace 输出资源视图。权限 `cr:CreateNamespace`，资源 ARN `acs:cr:{region}:{account}:repository/{InstanceId}`。

## `ecctl acr namespace update`

调用 API：

- [UpdateNamespace](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-updatenamespace)：修改命名空间属性。
- [GetNamespace](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getnamespace)：更新后回读。

参数契约：必填 `InstanceId` + `NamespaceName`（位置参数 name，两来源均标必填）；可选 `--auto-create-repo`、`--default-repo-configuration`（结构同 create）。至少传一个变更字段（`require_any`）。只发送显式传入的字段，不做隐式 read-modify-write，不隐式改变云 API 行为；未传字段是否被云端重置属云 API 行为，E2E 回读时记录观察。`DefaultRepoType` deprecated 不暴露。权限 `cr:UpdateNamespace`，ARN `repository/{InstanceId}/{NamespaceName}`。

## `ecctl acr namespace delete`

调用 API：

- [ListRepository](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listrepository)：`--force=false`（默认）时的空命名空间预检。
- [DeleteNamespace](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deletenamespace)：删除命名空间。

删除语义（官方文档原文警告）：删除命名空间会将该命名空间下所有仓库及所有仓库下的镜像一并删除，属破坏性级联，且云 API 无关闭级联的参数。

- `--force=false` 安全默认：delete binding 的 before hook `ensure_namespace_empty` 调 ListRepository（`InstanceId` + `RepoNamespaceName`，`PageSize=1`）预检。响应必须**明确证明命名空间为空**才放行删除：`TotalCount` 解析为有效非负整数 `0`（int/int64/整值 float64/`json.Number`/十进制字符串）、`Repositories` 缺失或为空数组（`[]any`/`[]map[string]any` 且 len=0）、`NextToken` 缺失或为空串，三者同时满足；其余响应一律 **fail-closed**，以客户端 `DependencyViolation` 拒绝（exit 2，保留 `ListRepository` action 与 `RequestId`），不调用 DeleteNamespace，不隐式删除依赖资源（#295 R295-02，与 #295 PrivateLink 预检同一判空口径）。拒绝分支包括：`TotalCount` 缺失/无效（nil、bool、无法解析的字符串、map/array 等）/负数/非整数（如 `0.5`、`"1.5"`、`json.Number("1.5")`）；`TotalCount=0` 但 `Repositories` 非空（计数 0 但有条目）；`Repositories` 类型不可解析（字符串、`nil` 等）；`NextToken` 非空或类型不符。正常空响应（`TotalCount` 有效 0 + `Repositories` 缺失或空数组 + `NextToken` 缺失或空串）继续放行。预检 API 调用错误原样传递（保留 `ListRepository` action 与 `RequestId`）。
- 拒绝文案统一沿用 `DependencyViolation`（en `resource has dependencies`、zh-CN `资源存在依赖`），不新增 i18n 文案；#295 R295-01 引入的 `ACRPrivateLinkEndpointEmptyUnverified` 仅适用于 PrivateLink 终端节点服务删除预检，本资源本轮验收未要求文案分流，不扩大范围。
- `--force`：跳过预检，显式允许级联删除仓库与镜像（行为不变）。
- 预检是跨 API 派生，spec 无法表达，用 Go before hook（`specs/hooks.go` 注册机制）；错误归类沿用 `ecerrors.Service("DependencyViolation", …)` 先例。该客户端转译登记于 [cli-design-rules.md](../cli-design-rules.md) 第 7 节 API 转译，本设计审批即其人工 review；#295 续办轮 R295-02 同步后的 §7 `acr namespace delete --force=false` 条目全文如下，实施时整条替换既有条目：

> acr namespace delete --force=false: DeleteNamespace 会级联删除命名空间下所有仓库及镜像，且云 API 无关闭级联的参数。CLI 默认 `--force=false` 时在 delete binding 的 before hook 调 ListRepository（InstanceId + RepoNamespaceName，PageSize=1）预检，仅当响应明确证明为空（TotalCount 为有效非负整数 0、Repositories 缺失或空数组、NextToken 缺失或空串）才放行；其余响应以客户端 `DependencyViolation`（exit 2，保留 ListRepository action 与 RequestId）拒绝，不调用 DeleteNamespace、不隐式删除依赖资源。计数缺失/无效/负数/非整数、`TotalCount=0` 但 `Repositories` 非空、`Repositories` 类型不可解析、`NextToken` 非空或类型不符等一律 fail-closed；预检 API 调用错误原样传递。拒绝文案统一沿用 `DependencyViolation`，不新增 i18n 文案；`--force` 跳过预检，显式允许级联。预检只覆盖镜像仓库，Chart 命名空间/仓库属另一 API 族不在范围内；预检与删除之间存在竞态窗口。该转译经 acr.namespace 设计审批（docs/design/acr/namespace.md）人工 review；#295 续办轮 R295-02 收紧为 fail-closed 判空后重新人工评审。

- spec `delete_namespace` binding 的 `api_calls[].purpose` 同步为「未加 --force 删除前确认命名空间为空；确有仓库或无法证空时拒绝删除」（en：Confirm the namespace is empty before deleting it without --force; reject responses that prove repositories exist or do not prove it empty）；改 YAML 后须 `make generate` 提交 `pkg/spec/catalog_generated.go`，并重生成 en/zh-Hans 参考页（`website/docs/reference/resources/acr/namespace.md`、`website/i18n/zh-Hans/docusaurus-plugin-content-docs/current/reference/resources/acr/namespace.md`）。
- 默认等待 absent（GetNamespace 返回不存在 / ListNamespace 中消失），`--no-wait`/`--timeout` 可控。

残余风险：预检只覆盖镜像仓库（ListRepository）；Chart 命名空间/仓库是另一 API 族，不在 #147 范围；预检与删除之间存在竞态窗口，`--force` 语义文档如实说明。权限 `cr:DeleteNamespace`，ARN `repository/{InstanceId}/{NamespaceName}`。

## `ecctl acr namespace get`

调用 API：

- [GetNamespace](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getnamespace)：查询命名空间详情。

参数契约归一：官方文档标 `NamespaceName` 必填、`NamespaceId` 可选；固定元数据将两者均标 optional（二选一）。CLI 恒发位置参数 name → `NamespaceName`，同时满足两种口径，无需条件必填 flag。`NamespaceId` 不暴露输入：Update/Delete 只接受 name，保持单一自然键；持有 `crn-` ID 的用户经 list 解析 name。

输出字段：`name`、`namespace_id`、`status`（NORMAL/DELETING）、`auto_create_repo`、`default_repo_configuration`、`default_repo_type`（deprecated，仅输出透传）、`resource_group_id`、`instance`。不存在时归一 `NotFound`（exit 4），具体云错误码以 live 观察为准并写入 probe absent 规则。权限 `cr:GetNamespace`。

## `ecctl acr namespace list`

调用 API：

- [ListNamespace](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listnamespace)：查询实例内命名空间列表。

参数契约：必填 `InstanceId`；仅 page 分页（`PageNo`/`PageSize`，无 `NextToken`）→ 暴露 `--page/--limit`，不暴露 `--next-token`。`--limit` 默认 100（文档与元数据未给 PageSize 上限，live 观察实际接受值）。筛选全部走 `--filter`：`status=NORMAL|DELETING`（→`NamespaceStatus`）、`name=<ns>`（→`NamespaceName`）。`TotalCount` 为字符串数字，probe 转 int 输出 `total`；分页输出 `pagination.page`/`next_page`。权限 `cr:ListNamespace`（全部资源）。

## 权限与计费前提

- RAM 权限点：`cr:CreateNamespace`/`GetNamespace`/`UpdateNamespace`/`DeleteNamespace`/`ListNamespace`；执行端 RAM 用户需具备命名空间写权限，live 首调实证（NoPrivilege 时交维护者，不视为设计阻塞）。
- 实例前置：ACR 企业版实例地域绑定、BSS 预付费售卖，cr/2018-12-01 无 CreateInstance/DeleteInstance。测试账号 cn-beijing 需持有 RUNNING 的 Enterprise_Basic 实例 `<cri-instance-id>`（占位符；父项只读 ListInstance 实证，真实实例 ID 保留在私有执行配置与 Harness 任务上下文）。共享 lookup 前置，不 teardown，严禁删除/变配。
- 命名空间/仓库为实例内免费资源，零预算。配额经 [GetInstanceUsage](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getinstanceusage) 只读预检（`NamespaceUsage`/`NamespaceQuota`，字符串数字），确认余量后再创建。

## 兼容性

- 纯新增：acr 产品新资源，不改任何既有资源行为；公开面，无隐藏资源。
- `DefaultRepoType` 弃用处理：不暴露输入，输出保留原字段；验收中原 `default-repo-type` 更新断言改由 `--default-repo-configuration` 承载（依赖参数与预期结果见 E2E）。
- #295 R295-02 预检收紧（非破坏既有 CLI 契约，属缺陷修复意图）：命令面、flags、请求形状（ListRepository `InstanceId`/`RepoNamespaceName`/`PageSize=1`）、`error.code`/exit/actions、`--force` 语义、预检调用错误传递与正常空响应路径均不变；仅把原先会被放行的不可证空/畸形响应由放行改为 `DependencyViolation` exit 2 拒绝（原行为会级联删除命名空间下仓库与镜像）。拒绝文案沿用 `DependencyViolation`，不新增 i18n 文案；cli-design-rules 第 7 节条目同步随本设计审批人工 review。
- 共享文件纪律见「资源身份与 CLI 作用域」；specs 操作与本文档章节顺序固定 create、update、delete、get、list（`go test ./specs` lint）。

## 验证与清理（E2E）

- 执行端：获准执行端 profile `<executor-profile>`（External credential_process，`ECCTL_ALIYUN_CONFIG_PATH=<private-aliyun-config-path>`，pin AccountId `<account-id>` / RAMUser `<ram-user-id>`）。以上均为占位符；真实取值仅保留在私有执行配置（`e2e.local.yaml`）与 Harness 任务上下文，公开文档不出现真实账号、RAM 身份、实例/资源组 ID、profile 名或私有路径。
- 地域固定 cn-beijing；`e2e.local.yaml` 与用例 `requires_prerequisites` 声明实例 `<cri-instance-id>`（mode=lookup，不 teardown）。
- 预检：GetInstanceUsage 只读确认命名空间配额余量；身份 pin 校验通过后才执行写操作。
- 用例（run-scoped 命名空间名，run-id 前缀，满足 2-120 位小写字母/数字/分隔符约束）：
  1. `create --instance … --name … --auto-create-repo=false` → 断言 `actions[].action_name=CreateNamespace`，回读 `name` 一致、`status=NORMAL`。
  2. `get` / `list --filter name=…` → 断言字段一致、分页输出正确。
  3. `update --auto-create-repo=true --default-repo-configuration '{"repo_type":"PRIVATE","tag_immutability":true}'` → get 断言两字段生效（验收可选行为：依赖参数 `--auto-create-repo`、`--default-repo-configuration`，预期回读值与传入一致）。
  4. `delete`（空命名空间，不带 `--force`）→ 断言 deleted；`get` → `NotFound` exit 4。
- 非空拒绝与 `--force` 级联路径：离线 hook 单测覆盖（fake caller）；live 验证交 repository 子项用例——其 CLI fixtures（namespace+repository）就绪后断言非空 `namespace delete` 拒绝 `DependencyViolation`、再 `--force` 级联清理。该交接写入 repository 子项 scope。
- #295 R295-02（本轮）仅离线：改动为 `specs/acr/namespace.go` 预检判空收紧 + spec `api_calls.purpose` + 两级测试 + 设计/§7 文档同步；不新增云操作、实测、资源变更或购买，本设计批准不授权新 live、额外预算或资源操作。离线验证以 `make metadata-prepare`、`go test ./specs/acr/ ./pkg/cli/spec_resource/ -run Namespace -count=1`、`make generate` 后 catalog 增量核对、en/zh-Hans 参考页重生成核对及 `make review-final` 为准；拒绝分支矩阵覆盖缺失/无效/负/非整数计数与 `TotalCount=0` 但有条目、非空 `Repositories`/`NextToken`、类型不可解析等（断言零 DeleteNamespace 调用、`DependencyViolation` exit 2、actions 仅 `ListRepository` 与 RequestId），正常空响应与 `--force` 行为不变。既有 `e2e/cases/acr/namespace-lifecycle.yaml` 不改（仍删除空命名空间，正常路径不变），registry `acr.namespace delete` 的 `live-pass` 指纹沿用；live_e2e 按 delta 门槛评估是否重跑 live 或记离线证据。
- 清理：只删除本 run 创建的命名空间（失败残留非空时用 `--force`，仍限 run-scoped）；不触碰共享实例；零预算。
- 门禁：先 `make -C e2e lint`；public 用例 `--ecctl-bin e2e/bin/ecctl-public --surface public`；离线校验整个匹配能力面；live delta 要求 namespace CRUD 各操作 `live-pass`、无新增 `offline`/invalid 条目。

## 暂不进入主命令面的 API

- `DefaultRepoType`（CreateNamespace/UpdateNamespace 请求参数，官方 deprecated）：由 `--default-repo-configuration` 替代。
- [GetInstanceUsage](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getinstanceusage)：实例配额属 acr.instance 资源范畴，本子项仅用作只读预检，不新增命令。
- Chart 命名空间/仓库 API 族（CreateChartNamespace 等）：独立资源族，不在 #147 范围。
- `GetNamespace` 的 `NamespaceId` 输入：仅输出，理由见 get 节。

## 来源

- 官方文档（已逐项核对请求参数、必填与条件必填）：
  - <https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createnamespace>
  - <https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getnamespace>
  - <https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listnamespace>
  - <https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-updatenamespace>
  - <https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deletenamespace>
  - <https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listrepository>
  - <https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getinstanceusage>
- 固定元数据：aliyun/aliyun-openapi-meta@0ad5159c3f0438bd776df27582e6c70335f1cf9c，cr/2018-12-01（127 操作），`internal/openapimeta/manifest.json` 已核验；`make metadata-prepare` 后逐操作核对。
- #295 R295-02 续办修订：本轮按 cr/2018-12-01 官方文档与上述固定元数据复核 ListRepository（请求必填 InstanceId；响应 TotalCount string、Repositories array、NextToken string、RequestId string）与 DeleteNamespace（官方错误码仅 NoPrivilege/SystemError，未列依赖冲突码；无关闭级联参数），确认预检判空字段与 fail-closed 依据。
- 父工作项 issue_plan 只读 ListInstance 实证（实例前置、地域与身份）。