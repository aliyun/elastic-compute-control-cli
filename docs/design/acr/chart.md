# acr chart

资源：ACR Helm Chart（容器镜像服务企业版实例内的 Chart 命名空间与 Chart 仓库）

优先级：P1

canonical ID：`acr.chart`；`kind=regional`；API 产品 `cr`，版本 `2018-12-01`，RPC 风格（query 参数，HTTP|HTTPS，GET|POST）。依据固定元数据锁 aliyun-openapi-meta@674230d8a80b7797a10cf5cebce4a5f529796577（`internal/openapimeta/manifest.json`，cr 默认版本 2018-12-01，共 119 操作）与官方文档逐项核对。实施 base：origin/main `ea4b6b4052f2aae8a5de9d0b49156f9e3b46c143`。

本文件描述 `ecctl acr chart` 的 interface 级命令设计：单资源以 `--chart-type namespace|repository` 在同一命令面管理两类 Chart 对象，每个操作命令对应哪些 ACR API，不展开完整 flag、参数结构和输出结构；多 API 命令写明触发 flag。最终字段名和参数细节在资源 spec（`specs/acr/chart.yaml`）中定义。

## 资源身份与 CLI 作用域

- 单资源双 API 族：`ecctl acr chart <action> [name] --chart-type namespace|repository --instance <cri-id> [--namespace <ns>]`。`--chart-type` 在所有操作中必填，枚举 `namespace`/`repository`，决定分派到哪一族 API。参考 `ecs sg --direction ingress|egress`、`ecs eni --qos` 的 when/unless 条件分派先例，不拆成 `acr.chart-namespace` / `acr.chart-repository` 两个资源。
- `--instance` 在所有操作中必填，映射 API 的 `InstanceId`。`--namespace` 仅 `repository` 类型必填（映射 `RepoNamespaceName`）；`namespace` 类型不接受该 flag。
- 身份以实例内自然键定位（`identity.field=name`）：`namespace` 类型为 `NamespaceName`；`repository` 类型为 `RepoNamespaceName` + `RepoName`。get/update/delete 用位置参数 `[name]`，create 用 `--name`（目标尚不存在）。`NamespaceId`（`crcn-` 前缀）与 `RepoId`（`crcr-` 前缀）仅作输出字段，不暴露输入。Chart 命名空间/仓库与镜像命名空间/仓库（`acr.namespace`/`acr.repository`）是同一实例内相互独立的资源族，名称互不影响。
- `output_root`：one=`chart`，many=`charts`。输出恒带 `chart_type` 判别字段，其余字段按类型填充。
- 条件分派：workflow 步骤用 `when: input.chart_type == namespace` / `when: input.chart_type == repository`（条件引擎支持 `==` 裸字符串比较，大小写不敏感）。每族各设 attribute/list probe 与 create/update/delete binding，按类型择一执行。
- 生命周期：create 同步创建 → `NORMAL` → update 同步修改 → delete 进入 `DELETING` → 消失。无异步任务 ID，mutation 默认回读资源视图；delete 默认等待 absent，支持 `--no-wait`/`--timeout`。
- 共享文件纪律：从最新 `origin/main` 实施；`specs/acr/product.yaml` resources 列表、`pkg/spec/catalog_generated.go`、`e2e/coverage.yaml`、`docs/design/cli-design-rules.md` 转译登记只追加不重写已交付内容。`drift-baseline.json` 只增量插入本资源新 binding 条目（勿全量重建）。本资源全部 binding/probe 走资源级 `api_product=cr`，无跨产品路由。改 specs 后必须 `make generate` 并提交生成物；参考文档经 `make build` + `npm --prefix website run gen:reference` 生成并提交（含 zh-Hans）。本设计取代已作废的 `docs/design/acr/chart-namespace.md`（提交 8ba2939），develop 阶段移除旧文件并同步 product/catalog/coverage 登记。

## 类型参数校验

`--chart-type` 决定必填项与可用字段，须在发出任何 API 调用前完成客户端校验。按 spec 优先原则，spec schema 能表达的校验全部声明在 `specs/acr/chart.yaml`，资源专属 Go 校验只覆盖 spec 无法表达的跨类型字段校验：

- `chart_type` 缺失或非法枚举：schema `required: true` + `enum: [namespace, repository]` 原生校验 → 客户端错误（exit 1），不调用 API。
- `repository` 类型必填 `--namespace`：spec `require_when` 已支持 `field=value` 按值条件（`pkg/cli/resource.go` 的 `anyOperationConditionMatched`，值比较大小写不敏感；先例 `specs/acr/instance.yaml` 的 `when_any: [renewal_status=auto]`）。在 create/get/update/delete 各操作声明 `require_when: [{when_any: [chart_type=repository], require_any: [namespace]}]`；缺失 → exit 1，不调用 API。
- 类型专属字段互斥（spec 无法表达）：`namespace` 类型接受 `--auto-create-repo`/`--default-repo-type`，拒绝 `--repo-type`/`--summary`/`--namespace`；`repository` 类型接受 `--repo-type`/`--summary`/`--namespace`，拒绝 `--auto-create-repo`/`--default-repo-type`。spec `conflicts` 只按字段存在性触发，不能按 `chart_type` 取值禁用字段，故该值条件互斥由资源专属 Go 校验实现，逻辑单点落在 `specs/acr/chart.go`（`validate_chart_type_params`），分两层执行，传入不兼容字段 → `ChartTypeIncompatibleField` exit 1，避免静默误用：
  - CLI 层前置校验（覆盖全部 action，含 probe-only 的 get/list）：沿用 `pkg/cli/sandbox_template.go` `sandboxTemplateTransport` 在 `runResourceAction` 入口对全 action 做模式互斥前置校验的先例，在 `pkg/cli/resource.go` `runResourceAction` 中地域解析、输入解析与凭证准备之前对 `acr.chart` 执行同一校验。CLI 侧按显式传入 flag（`cmd.Flags().Changed`，映射为 API 字段名）加 `ChartType` 构造仅用于校验的请求 map，经 `spechooks.BeforeOperationHook("acr", "chart", "validate_chart_type_params")` 注册表取同一逻辑 dry-run（纯客户端校验，不传 OperationCaller，不发出任何 API 调用）。前置校验仅在 `--chart-type` 显式传入且为合法枚举时执行互斥检查；缺失/非法仍由 spec 原生 required/enum 校验拒绝（同样先于 API 调用），错误语义不变。
  - binding before hook（create/update/delete）：保留 workflow binding 步骤执行同一 hook，剥离请求中的 `ChartType` 判别字段并复核互斥，确保发往云端的请求不含判别字段与不兼容字段。
  - 机制依据：框架 before hook 只在 binding 步骤执行（`pkg/engine/operation.go` `applyBeforeBindingHooks`）；get/list 为 probe-only workflow，无 binding，hook 不会执行，且 probe 请求只映射各自用字段，不含未用的 `--namespace`。只读诊断实证：无 CLI 前置时 `get/list --chart-type namespace --namespace x` 未拒绝、直发 GetChartNamespace/ListChartNamespace。不为框架新增 operation 级 hook 扩展（框架变更超出本单资源批准范围）。
- 资源专属 Go 校验仅保留值条件互斥（CLI 前置 + binding hook）与删除空检查两类 spec 无法表达的校验；登记到 cli-design-rules.md 转译登记节，本设计审批即其人工 review。required/enum/require_when 属 spec 原生声明，不登记转译。

## `ecctl acr chart create`

调用 API（按类型择一）：

- namespace：[CreateChartNamespace](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createchartnamespace) 创建 + [GetChartNamespace](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getchartnamespace) 回读（Create 响应仅 Code/IsSuccess/RequestId，无资源对象）。
- repository：[CreateChartRepository](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createchartrepository) 创建（响应含 `RepoId`）+ [GetChartRepository](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getchartrepository) 回读资源视图。

参数契约（官方文档 + 固定元数据一致）：

- namespace 必填 `InstanceId`（`--instance`）、`NamespaceName`（`--name`）；可选 `AutoCreateRepo`（`--auto-create-repo`，boolean，推送 Chart 时自动建仓）、`DefaultRepoType`（`--default-repo-type`，string，`PUBLIC`/`PRIVATE`，自动建仓默认类型）。两参数均为普通可选，无 deprecated、无条件必填依赖，按 Chart 接口定义直接映射一等 flag。Chart 接口没有镜像命名空间的 `DefaultRepoConfiguration` 对象参数，不引入 `--default-repo-configuration`。
- repository 必填 `InstanceId`、`RepoName`（`--name`）、`RepoNamespaceName`（`--namespace`）；可选 `RepoType`（`--repo-type`，`PUBLIC`/`PRIVATE`）、`Summary`（`--summary`，string）。官方文档对 RepoType 标注「RepoType 与 Summary 参数二选一，该参数非必选」，元数据 required=false；CLI 不强制二选一，按可选透传，只发送显式传入字段。
- 只发送显式传入字段，不做隐式 read-modify-write。同步接口，成功后默认回读对应 Get 输出资源视图。
- 权限：namespace `cr:CreateNamespace`（资源类型 ChartRepository，ARN `acs:cr:{region}:{account}:chart/{InstanceId}`）；repository `cr:CreateRepository`（资源类型 Namespace，ARN `acs:cr:{region}:{account}:chart/{InstanceId}/{NamespaceName}`）。

## `ecctl acr chart update`

调用 API（按类型择一）+ 对应 Get 回读：

- namespace：[UpdateChartNamespace](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-updatechartnamespace)。必填 `InstanceId` + `NamespaceName`（位置 name）；可选 `--auto-create-repo`、`--default-repo-type`。至少传一个变更字段（`require_any`）。
- repository：[UpdateChartRepository](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-updatechartrepository)。必填 `InstanceId` + `RepoNamespaceName`（`--namespace`）+ `RepoName`（位置 name）；可选 `--repo-type`、`--summary`。至少传一个变更字段（`require_any`）。
- 只发送显式传入字段，不做隐式 read-modify-write；未传字段是否被云端重置属云 API 行为，E2E 回读记录观察。
- 权限：namespace `cr:UpdateNamespace`（ChartRepository）；repository `cr:UpdateRepository`（ChartRepository，ARN `…chart/{instanceid}/{namespacename}/{repositoryname}`）。

## `ecctl acr chart delete`

调用 API（按类型择一）：namespace [DeleteChartNamespace](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deletechartnamespace)；repository [DeleteChartRepository](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deletechartrepository)。均必填 `InstanceId` + 自然键（namespace 为 `NamespaceName`；repository 为 `RepoNamespaceName`+`RepoName`）。

两级删除保护（`--force=false` 安全默认，delete binding 的 before hook 逐页预检，fail-closed）：

- namespace 删除前逐页调 [ListChartRepository](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listchartrepository)（`InstanceId` + `RepoNamespaceName`）确认无子仓库。
- repository 删除前逐页调 [ListChartRelease](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listchartrelease)（`InstanceId` + `RepoNamespaceName` + `RepoName`）确认无 Chart 版本。
- 预检判定（两族一致，逐页确认集合为空，Issue #233 验收语义）：
  - 自 `PageNo=1` 起、固定 `PageSize=100` 递增页码调用对应 List API（文档与元数据未标 PageSize 上限，live 首调观察服务端实际接受值，若被截断按返回 PageSize 继续逐页）；不传状态筛选，任何状态（NORMAL/DELETING）的子对象都计入。
  - 每页结果 fail-closed：调用失败、`IsSuccess=false`、items 数组（`Repositories`/`ChartReleases`）缺失或不可解析 → 拒绝删除，原始错误/RequestId 保留 `actions[]`。
  - 对返回 items 做客户端作用域复核（namespace 族匹配 `RepoNamespaceName`；repository 族匹配 `RepoNamespaceName`+`RepoName`），防服务端忽略过滤参数（镜像族 ListNamespace 已 live 实证忽略名称过滤）。任一页存在作用域内子对象 → 以客户端 `DependencyViolation` 拒绝（exit 2），不调用 Delete API，不隐式删除依赖资源；仅含作用域外 items 的页继续翻页。
  - 空页即集合穷尽：仅当逐页遍历到达空页且全程未发现作用域内子对象时确认空，才调用对应 Delete API。`TotalCount`（字符串数字）仅作辅助观察记录 `actions[]`，不作为放行依据——服务端忽略过滤时计数与作用域可能不一致。
  - 页数上限保护：超过 `TotalCount`（可解析时）推导的期望页数加裕量，或绝对上限 100 页，仍未到达空页 → 无法确认为空，拒绝删除。
- `--force`：跳过 CLI 空检查，最终结果由对应删除 API 决定。namespace 删除语义（官方文档原文）：「删除 Chart 命名空间会将存在于该命名空间下的所有仓库以及所有仓库下的内容一并删除」，属破坏性级联且云 API 无关闭级联参数。repository 删除是否级联删除其下 Chart 版本，官方文档未明示，live 首调实证；`--force` 不隐式删除依赖，仅放行 Delete 调用。
- 预检是跨 API 派生，spec 无法表达，用 Go before hook（`specs/acr/chart.go` 注册 `ensure_chart_namespace_empty`/`ensure_chart_repository_empty`）；错误归类沿用 `ecerrors.Service("DependencyViolation", …)` 先例。登记到 cli-design-rules.md 转译登记节，本设计审批即其人工 review。
- 默认等待 absent（对应 Get 归一 NotFound / List 中消失），`--no-wait`/`--timeout` 可控。
- 残余风险：预检（可能多次 List 调用）与删除是相互独立的 API 调用，存在竞态窗口——即使不加 `--force`，检查与删除之间其他客户端新建的子对象仍可能被服务端级联删除；delete 命令描述如实说明，删除前暂停面向该对象的写入者。
- 权限：namespace `cr:DeleteNamespace`（ChartNamespace，ARN `…chart/{InstanceId}`）；repository `cr:DeleteRepository`（Repository，ARN `…chart/{InstanceId}/{NamespaceName}/{RepositoryName}`）。预检 ListChartRepository `cr:ListRepository`（全部资源）、ListChartRelease `cr:ListChartRelease`（ChartRepository）。

## `ecctl acr chart get`

调用 API（按类型择一）：

- namespace：[GetChartNamespace](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getchartnamespace)。必填 `InstanceId` + `NamespaceName`（Chart Get 无 `NamespaceId` 输入，不同于镜像 GetNamespace 二选一）。输出 `name`、`namespace_id`、`status`（NORMAL/DELETING）、`auto_create_repo`、`default_repo_type`、`resource_group`、`instance`、`chart_type`。
- repository：[GetChartRepository](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getchartrepository)。必填 `InstanceId` + `RepoNamespaceName` + `RepoName`。输出 `name`、`repo_id`、`namespace`、`status`（NORMAL/DELETING）、`repo_type`、`summary`、`resource_group`、`instance`、`chart_type`、`create_time`、`modified_time`。
- 不存在归一 `NotFound`（exit 4）：cr/2018-12-01 不存在错误以 HTTP 200 + 业务码返回，通用 caller 归一为 CloudAPIError（exit 2），需按既有 per-product 模式新增 `pkg/aliyun/acr_chart.go` 业务码归一（参照 `acr_namespace.go`/`acr_repository.go`），原始 code/message/request_id 保留 `actions[]`。Chart 族具体 absence 业务码官方文档未列出（镜像命名空间实测 `NAMESPACE_NOT_EXIST`），live 首调实证后写入归一与 probe absent 规则；离线 fake-caller 单测按实证码参数化。
- 权限：namespace `cr:GetNamespace`（ChartNamespace）；repository `cr:GetRepository`（ChartRepository，ARN `…chart/{InstanceId}/{NamespaceName}/{RepositoryName}`）。

## `ecctl acr chart list`

调用 API（按类型择一）：

- namespace：[ListChartNamespace](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listchartnamespace)。必填 `InstanceId`；筛选 `status=NORMAL|DELETING`（→`NamespaceStatus`）、`name=<ns>`（→`NamespaceName`）。
- repository：[ListChartRepository](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listchartrepository)。必填 `InstanceId`；筛选 `status=NORMAL|DELETING`（→`RepoStatus`）、`name=<repo>`（→`RepoName`）、`namespace=<ns>`（→`RepoNamespaceName`）。
- 仅 page 分页（`PageNo`/`PageSize`，无 `NextToken`）→ 暴露 `--page/--limit`，不暴露 `--next-token`。`--limit` 默认 100（文档与元数据未给 PageSize 上限，live 观察实际接受值）。筛选全部走 `--filter`。`TotalCount` 为字符串数字，probe 转 int 输出 `total`；分页输出 `pagination.page`/`next_page`。
- 服务端过滤实证待办：镜像族 ListNamespace 已被 live 实证忽略名称过滤。Chart 族是否服务端收敛尚未实证；spec 仍按契约传名称参数，E2E 名称收敛断言一律用客户端 JSONPath 过滤（`len($.charts[?(@.name == …)]) == 1`），不假设服务端过滤生效。空结果断言 `total=0`、`charts=[]`。
- 权限：namespace `cr:ListNamespace`（ChartRepository，ARN `…chart/{Instanceid}/*`）；repository `cr:ListRepository`（全部资源 `*`）。

## 权限与计费前提

RAM 授权项逐 API 对照官方帮助文档「授权信息」表核实（操作名 ≠ 授权项）：

| OpenAPI 操作 | RAM Action | 访问级别 | 资源类型 | 资源 ARN |
| --- | --- | --- | --- | --- |
| CreateChartNamespace | `cr:CreateNamespace` | create | ChartRepository | `acs:cr:{region}:{account}:chart/{InstanceId}` |
| GetChartNamespace | `cr:GetNamespace` | get | ChartNamespace | `acs:cr:{region}:{account}:chart/{NamespaceName}` |
| ListChartNamespace | `cr:ListNamespace` | get | ChartRepository | `acs:cr:{region}:{account}:chart/{Instanceid}/*` |
| UpdateChartNamespace | `cr:UpdateNamespace` | update | ChartRepository | `acs:cr:{region}:{account}:chart/{instanceid}/{namespacename}` |
| DeleteChartNamespace | `cr:DeleteNamespace` | delete | ChartNamespace | `acs:cr:{region}:{account}:chart/{InstanceId}` |
| CreateChartRepository | `cr:CreateRepository` | create | Namespace | `acs:cr:{region}:{account}:chart/{InstanceId}/{NamespaceName}` |
| GetChartRepository | `cr:GetRepository` | get | ChartRepository | `acs:cr:{region}:{account}:chart/{InstanceId}/{NamespaceName}/{RepositoryName}` |
| ListChartRepository | `cr:ListRepository` | get | 全部资源 | `*` |
| UpdateChartRepository | `cr:UpdateRepository` | update | ChartRepository | `acs:cr:{region}:{account}:chart/{instanceid}/{namespacename}/{repositoryname}` |
| DeleteChartRepository | `cr:DeleteRepository` | delete | Repository | `acs:cr:{region}:{account}:chart/{InstanceId}/{NamespaceName}/{RepositoryName}` |
| ListChartRelease（delete 预检） | `cr:ListChartRelease` | get | ChartRepository | `acs:cr:{region}:{account}:chart/{instanceid}/{namespacename}/{repositoryname}` |

- 执行端 RAM 用户需具备上述 Chart 读写权限；live 首调实证（NoPrivilege 时交维护者，不视为设计阻塞）。
- 实例前置：ACR 企业版实例地域绑定、BSS 预付费售卖，cr/2018-12-01 无 CreateInstance/DeleteInstance。测试账号 `<region>` 需持有 RUNNING 的 Enterprise_Basic 实例 `<cri-instance-id>`（占位符；真实实例 ID 保留在私有执行配置与 Harness 任务上下文）。共享 lookup 前置（`e2e.local.yaml` 的 `acr.instance` bundle，mode=lookup），不 teardown，严禁删除/变配。
- Chart 命名空间/仓库为实例内免费资源，零预算。配额经 [GetInstanceUsage](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getinstanceusage) 只读预检（`ChartNamespaceUsage`/`ChartNamespaceQuota`、`ChartRepoUsage`/`ChartRepoQuota`，字符串数字），确认余量后再创建。

## 验证与清理

授权执行端：本 Harness live_e2e 阶段，可信 STS 身份 pin、私有配置明确地域 `<region>`。先 `make -C e2e lint`；public 用例 `--ecctl-bin e2e/bin/ecctl-public --surface public`。离线校验整个匹配能力面；live delta 要求 chart CRUD 各操作 `live-pass`、无新增 `offline`/invalid，基线例外不变。

离线覆盖（fake-caller 单测）：
- 两个删除守卫 hook（逐页语义）：首页含作用域内子对象拒绝；前页均作用域外、后页出现作用域内子对象拒绝（服务端忽略过滤场景）；全作用域外且空页穷尽放行（`TotalCount>0` 仅记录观察）；首页即空放行；中途页调用失败/`IsSuccess=false`/items 缺失或不可解析拒绝；页数上限用尽未见空页拒绝；`--force` 跳过预检。
- 类型参数校验：chart_type 缺失/非法拒绝、repository 缺 `--namespace` 拒绝按 spec 原生校验（required/enum/require_when `chart_type=repository`）断言；类型不兼容字段拒绝对全部 action（含 probe-only get/list）按 CLI 前置校验断言 exit 1 且零 API 调用（fake-caller 无请求记录），create/update/delete 另按 binding hook 断言剥离 `ChartType` 后请求不含判别字段与不兼容字段。
- `pkg/aliyun/acr_chart.go`：Get/Update/Delete absence 码归一 NotFound、Create/List 业务码透传（按 live 实证码参数化）。

live 用例（run-scoped 名称，run-id 前缀，小写字母/数字/`-`）。守卫的多页遍历与服务端忽略过滤分支由离线 fake-caller 覆盖；live 记录 ListChartRepository/ListChartRelease 的服务端过滤与分页实际行为（作用域参数是否收敛、PageSize 实际接受值），作为守卫客户端复核假设的实证：
1. namespace 生命周期：`create --chart-type namespace --instance … --name … --auto-create-repo=false --default-repo-type=PRIVATE` → 断言 `actions[].action_name=CreateChartNamespace`、回读 `status=NORMAL`、字段一致；`get` → `namespace_id` 前缀 `crcn-`；`list --filter name=…` 客户端 JSONPath 唯一命中、`list --limit 1` 分页断言、空结果断言；`update --auto-create-repo=true --default-repo-type=PUBLIC` → get 回读两字段生效；互斥前置负例 `get --chart-type namespace --instance … --name … --namespace x` 与 `list --chart-type namespace --instance … --namespace x` → exit 1（ChartTypeIncompatibleField）且 `actions[]` 无任何 API 调用；空删除 `delete`（不带 --force）→ deleted、get NotFound exit 4。
2. repository 生命周期：`create --chart-type repository --instance … --namespace … --name … --repo-type PRIVATE --summary …` → 断言 CreateChartRepository、`repo_id` 前缀 `crcr-`；`get`/`list`（分页/空结果）；`update --repo-type PUBLIC --summary …` → get 回读；空删除 → deleted、get NotFound。
3. namespace 非空删除保护：另建 run-scoped namespace → 用本资源 `create --chart-type repository` 建子仓库 fixture → namespace `delete`（不带 --force）→ 断言 DependencyViolation exit 2 且 namespace 仍 NORMAL → `delete --force` → deleted，raw `ecctl call cr GetChartRepository` 确认子仓库级联消失。
4. repository 非空删除保护：需要 Chart 版本 fixture。Chart 版本仅能经数据面 helm push 创建（管理面无 CreateChartRelease），见下方专项说明。

清理顺序：先删 Chart 版本（若有）→ 删 Chart 仓库 → 删 Chart 命名空间；teardown 用 `--force` 仍限 run-scoped；不触碰共享实例；零预算。

### repository 非空 fixture 的数据面前提（需 live 阶段核验 / 维护者决策）

repository 删除守卫查 ListChartRelease，非空场景需要一个 Chart 版本。管理面没有创建 Chart 版本的 API，唯一途径是数据面 helm push（[官方文档](https://help.aliyun.com/zh/acr/user-guide/push-and-pull-chart-using-helm-push-plugin)），前提：
- helm 3.7+ 客户端与 cm-push 插件（或 OCI push）；当前执行环境未安装 helm。
- 访问凭证：可经 [GetAuthorizationToken](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getauthorizationtoken) 取临时凭证（TempUsername/AuthorizationToken）。
- 实例公网访问入口开启 + 执行端 IP 白名单（Chart 仓库格式 `<实例名称>-chart.<Region ID>.cr.aliyuncs.com/<命名空间>/<仓库名>`）。共享 lookup 实例「严禁变配」，不能由本任务开启公网入口或加白。

处置：live 阶段先只读核验共享实例是否已具备公网 Chart 推送条件（GetInstanceEndpoint/ListInstanceEndpoint，ModuleName=Chart）。若具备，在已有授权内用临时凭证 push 一个 run-scoped 最小 Chart 作为 fixture，验证 repository 非空拒绝与 `--force` 行为，随后清理。若不具备（公网入口未开、白名单缺失或 helm 不可得），该 fixture 超出本任务自行取得能力：repository 非空守卫仍以离线 fake-caller 单测覆盖判定逻辑，live 仅覆盖空删除，并把该数据面前提缺口显式交维护者决定（提供具备数据面条件的专属实例，或接受该项离线覆盖）。不在设计阶段预先阻塞，也不以弱 raw 调用凑覆盖。

## 兼容性

- 纯新增资源 `acr.chart`，不改动 `acr.instance`/`acr.namespace`/`acr.repository` 既有命令、字段与行为；无破坏性变更。
- 共享 product.yaml/catalog/coverage/cli-design-rules 仅追加；drift-baseline 增量插入。
- 删除守卫、跨类型字段互斥校验（CLI 前置 + binding hook）、absence 归一为本资源新增转译，均登记并经本设计人工 review；chart_type 必填/枚举与 repository 条件必填为 spec 原生声明，不属转译。

## 暂不进入主命令面的 API

- Chart 版本管理（[DeleteChartRelease](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deletechartrelease) 等）与制品上传/推送（helm push/pull、OCI 分发）：属数据面或后续范围，本资源仅将 ListChartRelease 用作 delete 内部预检，不暴露独立主命令。
- [GetInstanceUsage](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getinstanceusage)、[GetAuthorizationToken](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getauthorizationtoken)、GetInstanceEndpoint/ListInstanceEndpoint：仅作只读预检/数据面 fixture 前提核验，不新增命令。

## 修订记录

- R2（2026-12-14）：设计评审打回。对照 Issue #233 当前正文「常规删除需要逐页确认集合为空，查询失败或存在子对象时停止」，原稿删除预检沿用镜像命名空间的单次 `TotalCount==0` 判定，未实现逐页确认语义；修订为逐页遍历 + 客户端作用域复核 + fail-closed（`TotalCount` 降为辅助观察），同步更新离线覆盖与 live 观察项。其余章节未变。
- R3（2026-12-14）：评审打回仅针对参数校验设计。核实 `pkg/cli/resource.go` 的 `anyOperationConditionMatched` 已支持 `field=value` 按值条件（先例 `specs/acr/instance.yaml` `when_any: [renewal_status=auto]`），移除原稿「require_when 无法按值判断」的错误说法；repository 所需 `--namespace` 改由 spec `require_when`（`when_any: [chart_type=repository]`）声明，chart_type 必填/枚举走 schema 原生校验，Go hook 收窄为 spec 无法表达的跨类型字段互斥校验与删除空检查。R2 的逐页删除预检保持不变。
- R4（2026-12-14）：纯排版修订，设计语义不变。按 `docs/design/cli-design-rules.md` 与 `specs/lint_test.go` `TestSpecLintDesignDocOperationsOrder` 的固定章节顺序 create/update/delete/get/list，将 delete 章节移至 get/list 之前；各章节内容逐字保留，无其他改动。
- R5（2026-12-14）：implement_candidate 只读诊断发现原稿互斥机制对 get/list 不可行：框架 before hook 只在 binding 步骤执行，get/list 为 probe-only workflow 无 binding，`get/list --chart-type namespace --namespace x` 未拒绝、直发 API，违反「各操作在发出 API 调用前按类型校验参数」验收。修订为双层机制：沿用 `sandboxTemplateTransport` 先例在 `runResourceAction` 入口（凭证/API 解析前）对全部 action 做 CLI 前置互斥校验，逻辑经 `spechooks.BeforeOperationHook` 注册表单点复用 `specs/acr/chart.go`；binding hook 保留（剥离 ChartType + 复核）。拒绝为框架新增 operation 级 hook 的备选（框架变更超出单资源批准范围）。同步更新离线覆盖（全 action 零 API 调用断言）与 live 用例 1（get/list 互斥负例）。其余章节未变。

## 来源

- Issue [#233](https://github.com/aliyun/elastic-compute-control-cli/issues/233) 正文（2026-12-14 经 github.com HTML embeddedData 直读核验，OPEN、enhancement，bodyUpdatedAt 2026-12-14T03:28:39Z）：统一 Chart 资源、`--chart-type` 双类型、两级删除保护、空/非空与分页边界验收。[#234](https://github.com/aliyun/elastic-compute-control-cli/issues/234) 已按 duplicate 关闭并入。
- 官方文档（已逐项核对请求参数、必填、可选、响应与授权信息表）：
  - <https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createchartnamespace>
  - <https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getchartnamespace>
  - <https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listchartnamespace>
  - <https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-updatechartnamespace>
  - <https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deletechartnamespace>
  - <https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createchartrepository>
  - <https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getchartrepository>
  - <https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listchartrepository>
  - <https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-updatechartrepository>
  - <https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deletechartrepository>
  - <https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listchartrelease>
  - <https://help.aliyun.com/zh/acr/user-guide/push-and-pull-chart-using-helm-push-plugin>（数据面 fixture 前提）
- 固定元数据：aliyun/aliyun-openapi-meta@674230d8a80b7797a10cf5cebce4a5f529796577，cr/2018-12-01（119 操作），`internal/openapimeta/manifest.json` 已核验；`make metadata-prepare` 后逐操作核对 canonical JSON（10 个 Chart API + ListChartRelease 均存在，参数必填/类型/响应字段与官方文档一致，TotalCount 为字符串数字）。
- 既有实现先例：`docs/design/acr/namespace.md`、`docs/design/acr/repository.md`、`specs/acr/namespace.yaml`/`namespace.go`、`specs/acr/repository.yaml`、`pkg/aliyun/acr_namespace.go`/`acr_repository.go`、`specs/ecs/sg.yaml`/`eni.yaml`（when/unless == 分派）、`pkg/engine/operation.go`（条件引擎与 `applyBeforeBindingHooks` 仅 binding 步骤执行）、`specs/acr/instance.yaml` + `pkg/cli/resource.go`（`require_when` `when_any` `field=value` 按值条件必填）、`pkg/cli/sandbox_template.go`（`sandboxTemplateTransport` 在 `runResourceAction` 入口对全 action 做模式互斥前置校验）。