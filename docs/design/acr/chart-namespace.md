# acr chart-namespace

资源：ACR Helm Chart 命名空间（容器镜像服务企业版实例内）

优先级：P1

别名：`cns`

canonical ID：`acr.chart-namespace`；`kind=regional`；API 产品 `cr`，版本 `2018-12-01`，RPC 风格（query 参数，HTTP|HTTPS，GET|POST）。依据固定元数据锁 aliyun-openapi-meta@674230d8a80b7797a10cf5cebce4a5f529796577（`internal/openapimeta/manifest.json`，cr 默认版本 2018-12-01，共 119 操作）与官方文档逐项核对。实施 base：origin/main `ea4b6b4052f2aae8a5de9d0b49156f9e3b46c143`。

本文件描述 `ecctl acr chart-namespace` 的 interface 级命令设计：每个操作命令对应哪些 ACR API，不展开完整 flag、参数结构和输出结构；多 API 命令写明触发 flag。最终字段名和参数细节在资源 spec（`specs/acr/chart-namespace.yaml`）中定义。

## 资源身份与 CLI 作用域

- 顶层资源 + 父引用 flag：`ecctl acr chart-namespace <action> [name] --instance <cri-id>`，参考 `ack nodepool --cluster` 与 `acr namespace --instance` 模式，不压平为 `acr.instance.chart-namespace`。`--instance` 在所有操作中必填，映射 API 的 `InstanceId`。
- 身份以实例内 `NamespaceName` 为自然键（`identity.field=name`）；`NamespaceId`（`crcn-` 前缀）仅作为输出字段。get/update/delete 用位置参数 `[name]`，create 用 `--name`（目标尚不存在）。Chart 命名空间与镜像命名空间（`acr.namespace`）是同一实例内相互独立的两个资源族，名称互不影响。
- `output_root`：one=`chart_namespace`，many=`chart_namespaces`。
- 生命周期：create 同步创建 → `NORMAL` → update 同步修改 → delete 进入 `DELETING` → 消失。无异步任务 ID，mutation 默认回读资源视图；delete 默认等待 absent，支持 `--no-wait`/`--timeout`。
- 共享文件纪律：从最新 `origin/main` 实施；`specs/acr/product.yaml` resources 列表、`pkg/spec/catalog_generated.go`、`e2e/coverage.yaml`、`docs/design/cli-design-rules.md` 转译登记只追加不重写已交付内容。`drift-baseline.json` 只增量插入本资源新 binding 条目（勿全量重建，避免混入 covered 子树既有叶子）；本资源全部 binding/probe 走资源级 `api_product=cr`，无跨产品路由。改 specs 后必须 `make generate` 并提交生成物；参考文档经 `make build` + `npm --prefix website run gen:reference` 生成并提交（含 zh-Hans）。

## `ecctl acr chart-namespace create`

调用 API：

- [CreateChartNamespace](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createchartnamespace)：创建 Chart 命名空间。
- [GetChartNamespace](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getchartnamespace)：创建后回读命名空间视图（Create 响应仅 Code/IsSuccess/RequestId，无资源对象）。

参数契约（官方文档 + 固定元数据一致）：

- 必填：`InstanceId`（`--instance`）、`NamespaceName`（`--name`）。官方文档未给出 Chart 命名空间名称的长度/字符约束（镜像命名空间为 2-120 位小写字母/数字/分隔符）；E2E 采用保守的 run-scoped 小写名称，实际约束 live 首调实证。
- 可选：`AutoCreateRepo`（`--auto-create-repo`，boolean，推送 Chart 时自动创建仓库）、`DefaultRepoType`（`--default-repo-type`，string，`PUBLIC`/`PRIVATE`，自动创建仓库的默认类型）。两参数在 Chart 接口中均为普通可选参数，元数据与官方文档均未标记 deprecated，也不存在条件必填依赖；按 Chart 接口定义直接映射为一等 flag。
- Chart 接口没有镜像命名空间的 `DefaultRepoConfiguration` 对象参数，不引入 `--default-repo-configuration`，也不需要对应的 normalize hook。只发送显式传入的字段，不做隐式 read-modify-write。

注意事项：同步接口，成功后默认回读 GetChartNamespace 输出资源视图。权限 `cr:CreateNamespace`（RAM 授权项与操作名不同，见「权限与计费前提」），资源类型 ChartRepository，ARN `acs:cr:{region}:{account}:chart/{InstanceId}`。

## `ecctl acr chart-namespace update`

调用 API：

- [UpdateChartNamespace](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-updatechartnamespace)：修改命名空间的自动建仓开关与默认仓库类型。
- [GetChartNamespace](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getchartnamespace)：更新后回读。

参数契约：必填 `InstanceId` + `NamespaceName`（位置参数 name，文档与元数据均标必填）；可选 `--auto-create-repo`、`--default-repo-type`（PUBLIC/PRIVATE）。至少传一个变更字段（`require_any`）。只发送显式传入的字段，不做隐式 read-modify-write，不隐式改变云 API 行为；未传字段是否被云端重置属云 API 行为，E2E 回读时记录观察。权限 `cr:UpdateNamespace`，资源类型 ChartRepository，ARN `acs:cr:{region}:{account}:chart/{instanceid}/{namespacename}`。

## `ecctl acr chart-namespace delete`

调用 API：

- [ListChartRepository](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listchartrepository)：`--force=false`（默认）时的空命名空间预检。
- [DeleteChartNamespace](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deletechartnamespace)：删除 Chart 命名空间。

删除语义（官方文档原文）：「删除 Chart 命名空间会将存在于该命名空间下的所有仓库以及所有仓库下的内容一并删除。」属破坏性级联，且云 API 无关闭级联的参数。`--force` 按此真实级联能力定义。

- `--force=false` 安全默认：delete binding 的 before hook 调 ListChartRepository（`InstanceId` + `RepoNamespaceName`，`PageSize=1`）预检，按 Issue #233 验收 fail-closed：
  - `TotalCount>0`：以客户端 `DependencyViolation` 拒绝（exit 2），不调用 DeleteChartNamespace，不隐式删除依赖资源。
  - 预检调用失败、`TotalCount` 缺失或不可解析（该字段为字符串数字）：无法确认为空，同样拒绝删除，原始错误/RequestId 保留到 `actions[]`。此处比镜像命名空间 hook 更严格：未知计数不得按 0 放行。
  - 仅 `TotalCount==0`（含字符串 `"0"`）确认空时才调用 DeleteChartNamespace。
- `--force`：跳过预检，显式允许级联删除命名空间下全部 Chart 仓库及其内容。
- 预检是跨 API 派生，spec 无法表达，用 Go before hook（`specs/hooks.go` 注册机制，`specs/acr/chart_namespace.go`）；错误归类沿用 `ecerrors.Service("DependencyViolation", …)` 先例。该客户端转译在实施时登记到 [cli-design-rules.md](../cli-design-rules.md) 转译登记节，本设计审批即其人工 review。
- 默认等待 absent（GetChartNamespace 归一 NotFound / ListChartNamespace 中消失），`--no-wait`/`--timeout` 可控。

残余风险：预检与删除是两次独立 API 调用，存在竞态窗口——即使不加 `--force`，检查与删除之间其他客户端新建的 Chart 仓库仍可能被服务端级联删除；delete 命令描述如实说明，删除前暂停面向该命名空间的写入者。预检只覆盖 Chart 仓库（ListChartRepository），不检查仓库内 Chart 版本以外的关联对象。权限 `cr:DeleteNamespace`，资源类型 ChartNamespace，ARN `acs:cr:{region}:{account}:chart/{InstanceId}`。

## `ecctl acr chart-namespace get`

调用 API：

- [GetChartNamespace](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getchartnamespace)：查询 Chart 命名空间详情。

参数契约：`InstanceId` + `NamespaceName` 均必填（官方文档与固定元数据一致；不同于镜像 GetNamespace 的二选一，Chart Get 没有 `NamespaceId` 输入参数）。CLI 恒发位置参数 name → `NamespaceName`。`NamespaceId` 不暴露输入：保持单一自然键，持有 `crcn-` ID 的用户经 list 解析 name。

输出字段：`name`、`namespace_id`、`status`（NORMAL/DELETING）、`auto_create_repo`、`default_repo_type`、`resource_group_id`、`instance`。不存在时归一 `NotFound`（exit 4）：cr/2018-12-01 的不存在错误以 HTTP 200 + 业务码返回，通用 caller 会归一为 CloudAPIError（exit 2），因此需按既有 per-product 模式新增 `pkg/aliyun/acr_chart_namespace.go` 业务码归一（参照 `acr_namespace.go`/`acr_repository.go`），原始 code/message/request_id 保留到 `actions[]`。Chart 命名空间的具体 absence 业务码官方文档未列出（镜像族实测为 `NAMESPACE_NOT_EXIST`），live 首调实证后写入归一与 probe absent 规则；离线 fake-caller 单测按实证码参数化。权限 `cr:GetNamespace`，资源类型 ChartNamespace，ARN `acs:cr:{region}:{account}:chart/{NamespaceName}`（官方授权表原文）。

## `ecctl acr chart-namespace list`

调用 API：

- [ListChartNamespace](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listchartnamespace)：查询实例内 Chart 命名空间列表。

参数契约：必填 `InstanceId`；仅 page 分页（`PageNo`/`PageSize`，无 `NextToken`）→ 暴露 `--page/--limit`，不暴露 `--next-token`。`--limit` 默认 100（文档与元数据未给 PageSize 上限，live 观察实际接受值）。筛选全部走 `--filter`：`status=NORMAL|DELETING`（→`NamespaceStatus`）、`name=<ns>`（→`NamespaceName`）。`TotalCount` 为字符串数字，probe 转 int 输出 `total`；分页输出 `pagination.page`/`next_page`。

服务端过滤实证待办：镜像族 ListNamespace 已被 live 实证忽略 `NamespaceName` 过滤（原始 call 与不带过滤返回相同）。Chart 族是否服务端收敛尚未实证；spec 仍按契约传 `NamespaceName`，E2E 的名称收敛断言一律用客户端 JSONPath 过滤（`len($.chart_namespaces[?(@.name == …)]) == 1`），不假设服务端过滤生效。权限 `cr:ListNamespace`，资源类型 ChartRepository，ARN `acs:cr:{region}:{account}:chart/{Instanceid}/*`。

## 权限与计费前提

- RAM 授权项逐 API 对照官方帮助文档「授权信息」表核实（操作名 ≠ 授权项，本族六个 API 全部不同）：

| OpenAPI 操作 | RAM Action | 访问级别 | 资源类型 | 资源 ARN |
| --- | --- | --- | --- | --- |
| CreateChartNamespace | `cr:CreateNamespace` | create | ChartRepository（必选） | `acs:cr:{region}:{account}:chart/{InstanceId}` |
| GetChartNamespace | `cr:GetNamespace` | get | ChartNamespace（必选） | `acs:cr:{region}:{account}:chart/{NamespaceName}` |
| ListChartNamespace | `cr:ListNamespace` | get | ChartRepository（必选） | `acs:cr:{region}:{account}:chart/{Instanceid}/*` |
| UpdateChartNamespace | `cr:UpdateNamespace` | update | ChartRepository（必选） | `acs:cr:{region}:{account}:chart/{instanceid}/{namespacename}` |
| DeleteChartNamespace | `cr:DeleteNamespace` | delete | ChartNamespace（必选） | `acs:cr:{region}:{account}:chart/{InstanceId}` |
| ListChartRepository（delete 预检） | `cr:ListRepository` | get | 全部资源 | `*` |

- 执行端 RAM 用户需具备上述 Chart 命名空间读写权限；live 首调实证（NoPrivilege 时交维护者，不视为设计阻塞）。
- 实例前置：ACR 企业版实例地域绑定、BSS 预付费售卖，cr/2018-12-01 无 CreateInstance/DeleteInstance。测试账号 cn-beijing 需持有 RUNNING 的 Enterprise_Basic 实例 `<cri-instance-id>`（占位符；真实实例 ID 保留在私有执行配置与 Harness 任务上下文）。共享 lookup 前置，不 teardown，严禁删除/变配。
- Chart 命名空间/仓库为实例内免费资源，零预算。配额经 [GetInstanceUsage](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getinstanceusage) 只读预检（`ChartNamespaceUsage`/`ChartNamespaceQuota`、`ChartRepoUsage`/`ChartRepoQuota`，字符串数字），确认余量后再创建。

## 兼容性

- 纯新增：acr 产品新资源，不改任何既有资源行为；公开面，无隐藏资源。镜像命名空间 delete 预检仍只覆盖 ListRepository，不扩展到 Chart 族；两个资源族互不影响。
- `DefaultRepoType` 在 Chart 接口非 deprecated，作为一等输入 flag 暴露（与镜像命名空间的弃用处理不同）；输出同时保留 `default_repo_type`。
- 共享文件纪律见「资源身份与 CLI 作用域」；specs 操作与本文档章节顺序固定 create、update、delete、get、list（`go test ./specs` lint）。

## 验证与清理（E2E）

- 执行端：获准执行端 profile `<executor-profile>`（External credential_process，`ECCTL_ALIYUN_CONFIG_PATH=<private-aliyun-config-path>`，pin AccountId `<account-id>` / RAMUser `<ram-user-id>`）。以上均为占位符；真实取值仅保留在私有执行配置（`e2e.local.yaml`）与 Harness 任务上下文，公开文档不出现真实账号、RAM 身份、实例/资源组 ID、profile 名或私有路径。
- 地域固定 cn-beijing；`e2e.local.yaml` 与用例 `requires_prerequisites` 声明实例 `<cri-instance-id>`（mode=lookup，不 teardown）。
- 预检：GetInstanceUsage 只读确认 Chart 命名空间与 Chart 仓库配额余量；身份 pin 校验通过后才执行写操作。
- 用例（run-scoped 命名空间名，run-id 前缀，小写字母/数字/`-`，保守满足镜像族 2-120 位约束；Chart 实际约束 live 首调实证）：
  1. `create --instance … --name … --auto-create-repo=false --default-repo-type=PRIVATE` → 断言 `actions[].action_name=CreateChartNamespace`，回读 `name` 一致、`status=NORMAL`、`auto_create_repo=false`、`default_repo_type=PRIVATE`。
  2. `get` → 字段一致、`namespace_id` 前缀 `crcn-`；`list --filter name=…` → 客户端 JSONPath 断言唯一命中；`list --limit 1` → 断言 `pagination.limit/returned`、`has_more` 与 `next_page` 一致。
  3. `update --auto-create-repo=true --default-repo-type=PUBLIC` → get 断言两字段生效（验收可选行为：依赖参数 `--auto-create-repo`、`--default-repo-type`，预期回读值与传入一致）。
  4. 空删除：`delete`（不带 `--force`）→ 断言 deleted、`actions[].action_name=DeleteChartNamespace`；`get` → `NotFound` exit 4，`actions[0].code` 为 live 实证的 absence 业务码。
  5. 非空拒绝与 `--force` 级联：另建 run-scoped 命名空间 → 原始 `ecctl call cr CreateChartRepository`（InstanceId/RepoNamespaceName/RepoName/RepoType=PRIVATE）创建子仓库 fixture（不依赖兄弟资源单交付）→ `delete`（不带 `--force`）→ 断言 `DependencyViolation` exit 2 且命名空间仍 NORMAL → `delete --force` → 断言 deleted；原始 `ecctl call cr GetChartRepository` 确认子仓库已级联消失；`get` 命名空间 → `NotFound` exit 4。
- 离线覆盖：预检 hook 单测（fake caller）覆盖 TotalCount>0 拒绝、调用失败拒绝、TotalCount 缺失/不可解析拒绝、字符串 `"0"` 放行、`--force` 跳过预检；`pkg/aliyun/acr_chart_namespace_test.go` 覆盖 Get/Update/Delete absence 码归一 NotFound、Create/List 业务码透传。
- 清理：只删除本 run 创建的 Chart 命名空间（teardown 用 `--force`，仍限 run-scoped）；非空用例的子仓库 fixture 由级联删除覆盖，级联路径失败时先原始 `ecctl call cr DeleteChartRepository` 再删命名空间；不触碰共享实例；零预算。
- 门禁：先 `make -C e2e lint`；public 用例 `--ecctl-bin e2e/bin/ecctl-public --surface public`；离线校验整个匹配能力面；live delta 要求 chart-namespace CRUD 各操作 `live-pass`、无新增 `offline`/invalid 条目，基线例外保持不变。

## 暂不进入主命令面的 API

- Chart 仓库 API 族（CreateChartRepository/GetChartRepository/ListChartRepository/UpdateChartRepository/DeleteChartRepository）与 Chart 版本 API 族（ListChartRelease/DeleteChartRelease）：独立资源类别，属兄弟资源单范围；本资源仅将 ListChartRepository 用作 delete 内部预检，不暴露独立主命令。
- [GetInstanceUsage](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getinstanceusage)：实例配额属 acr.instance 资源范畴，本子项仅用作只读预检，不新增命令。
- Chart 数据面推送/拉取（helm push/pull、OCI 分发）：不在 OpenAPI 管理面范围。

## 来源

- Issue [#233](https://github.com/aliyun/elastic-compute-control-cli/issues/233) 正文（2026-12-14 经 github.com HTML embeddedData 直读核验，OPEN、enhancement）：目标、范围与验收、delete fail-closed 要求。
- 官方文档（已逐项核对请求参数、必填、可选与授权信息表）：
  - <https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createchartnamespace>
  - <https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getchartnamespace>
  - <https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listchartnamespace>
  - <https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-updatechartnamespace>
  - <https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deletechartnamespace>
  - <https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listchartrepository>
- 固定元数据：aliyun/aliyun-openapi-meta@674230d8a80b7797a10cf5cebce4a5f529796577，cr/2018-12-01（119 操作），`internal/openapimeta/manifest.json` 已核验；`make metadata-prepare` 后逐操作核对 canonical JSON（五个 Chart 命名空间 API 与 ListChartRepository/CreateChartRepository/GetChartRepository/DeleteChartRepository 均存在，参数必填/类型与官方文档一致）。
- OpenAPI Explorer 参考：<https://api.aliyun.com/document/cr/2018-12-01/DeleteChartNamespace>（JS 渲染页，本地提取失败；契约证据以上述官方帮助文档与版本匹配固定元数据为准）。
- 既有实现先例：`docs/design/acr/namespace.md`、`docs/design/acr/repository.md`、`specs/acr/namespace.yaml`、`specs/acr/namespace.go`、`pkg/aliyun/acr_namespace.go`、`pkg/aliyun/acr_repository.go`。