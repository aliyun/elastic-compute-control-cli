# acr repository release

资源：Chart 版本（容器镜像服务 ACR 企业版实例内，Chart 类型仓库下的 Helm Chart 版本）

优先级：P2

别名：无（`release` 已足够短；父资源 `repository` 的既有别名 `repo` 自然继承，本资源不另设）

规范资源 ID：`acr.repository.release`（嵌套资源，父资源 `acr.repository`；spec 文件 `specs/acr/repository-release.yaml`，`parent: repository`，命令与文档索引保留完整路径，不压平为 `acr.release`）

修订记录：
- R1（2026-12-14）：维护者打回原 `acr.chart-repository.release` 设计（父资源设为独立的 `acr.chart-repository`），指示「父资源应该是 acr.repository，#234 的设计也需要重新做」。修订为父资源 `acr.repository`，artifact d8b30a78-2779-4982-b05e-6c181e53ac56 于 2026-12-15 获批准；原设计 artifact（55970288-ec79-47d8-88d2-b3bacdb7ec29）作为打回记录保留。
- R2（2026-12-15）：事实性修订，资源建模、父资源、引用 flag、API 契约与验收断言不变。(1) 依赖对齐 main 实际交付：#233 已合入单资源 `acr.chart`（PR #261，提交 41fe119，`--chart-type namespace|repository` 管理 Chart 命名空间与仓库），#234 工作项已取消（并入 #233）；原稿「#234 重做并入 acr.repository 族」「ecctl acr chart-namespace create」等叙述更正为已合入的 `acr.chart` 命令。(2) 记录维护者 live 授权（2026-12-15，工作项 ce4a5594 提问 979dd521 回复 optA）：仅本次运行授权临时开启共享实例 Chart 公网端点并添加运行专属 IP 白名单，运行后恢复基线。(3) 纳入 #233 live 实证的 ListChartRelease absence 行为。
- R3（2026-12-17）：#275 行为修正（resource_update，两条离线 fake-caller 单测验收），资源建模、父资源、引用 flag、预检与删除 API 请求形状均不变。(1) 删除后回读 waiter 的 absent 判定改为按 (chart, release) 二元组精确匹配（参照 acr.rule `find_rule` hook-waiter 模式）：服务端可能忽略 Chart 过滤，回读须客户端复核二元组，另一 Chart 的同版本号不再阻塞 absent 判定；目标 Chart 版本仍在则继续等待或超时。(2) 预检页数守卫上限用尽仍未见目标改报 `IncompletePagination`（对齐 acr.chart `ensureChartCollectionEmpty`），空页穷尽确不存在保留 `NotFound`。(3) 同步更新 cli-design-rules.md 第 7 节登记并重新人工评审（验收第 2 条显式要求）。兼容性结论：属维护者明确要求的语义修正而非不受控破坏——预检/删除请求形状与 flag 不变，空页 NotFound 保留，仅守卫用尽错误码与回读匹配精度变化。#235 的真实 Chart 版本 live 验收不在本轮范围（Chart 数据面 provisioning 阻塞；`acr/release` 已在 e2e/coverage.yaml 维护者批准 exclusions，版本依赖断言由离线单测覆盖）。

API 产品码：`cr`；API 版本：`2018-12-01`；风格：RPC（query 参数，HTTP|HTTPS，GET|POST）。固定元数据锁 `aliyun/aliyun-openapi-meta@674230d8a80b7797a10cf5cebce4a5f529796577` 已含 `cr/2018-12-01`（120 操作），其中 `ListChartRelease`、`DeleteChartRelease` 均在锁内，与官方文档一致（2026-12-14 修订时再次本地核对锁内参数必填性）。

kind：`regional`；identity.field：`release`（版本号，无稳定 ID 前缀；完整自然键为 instance + namespace + repository + chart + release）；output_root：one=`release`、many=`releases`。

本文件只描述 `ecctl acr repository release` 的 interface 级命令设计：每个操作命令对应哪些 ACR API，不展开完整 flag、参数结构和输出结构；最终字段名和参数细节在资源 spec（`specs/acr/repository-release.yaml`）中定义。

## 设计目标与范围

覆盖 Chart 类型仓库内 Helm Chart 版本的分页查询与精确删除：`list / delete`。Chart 版本是实例内的免费对象，查询/删除不产生新计费；付费前置是企业版实例本身（`acr.instance`，只读 list/get，已合入 main，E2E 中为共享 lookup 前置，永不创建或删除）。

命令形态：

```bash
ecctl acr repository release list --instance <cri-id> --namespace <ns> --repository <repo> [--filter chart=<name>] [--page <n>] [--limit <m>]
ecctl acr repository release delete <version> --instance <cri-id> --namespace <ns> --repository <repo> --chart <chart-name>
ecctl acr repository release delete <version> --instance <cri-id> --namespace <ns> --repository <repo> --chart <chart-name> --force
```

父引用 flag 沿用父资源 `acr.repository` 的自然键词汇（instance + namespace + name），一等资源引用用资源名、不以 `-id` 结尾：`--instance`（InstanceId，`cri-` 前缀）、`--namespace`（RepoNamespaceName，Chart 仓库所属 Chart 命名空间的名称）、`--repository`（RepoName，Chart 仓库名称；用资源名命名，与 `--chart` 区分，不用 `--name`）。两个 Chart API 都只接受名称对定位仓库，不接受 `crr-`/`crcr-` 仓库 ID，因此本资源不提供 ID 路径，也不需要 name→ID 解析 hook；`ListChartRelease` 响应项中的 `RepoId`（`crcr-`）仅作只读输出字段。`--chart` 是 Chart 名称（版本所属的 Chart，属于 release 的自然键组成部分，不是独立资源）。三个父引用 flag 在所有操作上必填（两个 API 均标必填）。

本资源只作用于 Chart 类型仓库；镜像仓库的 tag/层版本族不属于 `*ChartRelease` API，不在本资源范围。

不在本期范围：

- `create`：Chart 版本由 Helm 客户端推送产生（helm-acr / cm-push 插件，ChartMuseum 协议），无 CreateChartRelease 类 OpenAPI；Issue #235 明确发布沿用 Helm 推送流程，不做 CLI create。
- `update`：无修改 Chart 版本的 API。
- `get`：无 GetChartRelease 单版本详情 API（元数据锁内确认不存在）；精确单版本视图用 `list --filter chart=<name>` 加客户端按 `release` 匹配得到，不为查询细节伪造主详情 API（参考 `acr.repository` 对 ListRepoTag 的处理）。
- Chart 命名空间与 Chart 仓库 CRUD 由已合入的 `acr.chart`（#233，PR #261，`--chart-type namespace|repository`）交付，不在本资源范围。
- OCI 制品形式的 Chart（Helm 3.7+ 推荐路径）存放在镜像仓库而非 Chart 仓库，不属于 `*ChartRelease` API 族，不在本资源范围。

## 资源建模与依赖

维护者指示（2026-12-14）：本资源父资源为 `acr.repository`，不另立 `acr.chart-repository` 资源。main 实际交付（2026-12-15 核对）：#233 已合入单资源 `acr.chart`（PR #261，提交 41fe119），以 `--chart-type namespace|repository` 在同一命令面管理 Chart 命名空间与 Chart 仓库（`ecctl acr chart <action> [name] --chart-type ... --instance <cri-id> [--namespace <ns>]`）；#234 工作项已取消，其范围并入 #233。据此：

- Chart 仓库的创建/查询/更新/删除由已合入的 `acr.chart`（repository 类型）承载，本资源不重复定义仓库级命令。
- 本资源是 Chart 类型仓库下的版本子资源，父资源按维护者指示为 `acr.repository`；只依赖名称对（InstanceId + RepoNamespaceName + RepoName）定位仓库。`acr.chart` repository 类型的自然键同为 InstanceId + RepoNamespaceName + RepoName，与本资源父引用一致。
- 父引用 flag 与 `acr.repository` 既有自然键一致；实施前若发现与已合入 `acr.chart` 的键或命名存在实质冲突，在本文件同步修订后重新送审。

前置依赖已全部合入 main，无待合并前序。实施 base 为最新 `origin/main`（2caace0，含 #261），避免重复修改已交付的共享文件：

- `specs/acr/product.yaml`：resources 列表追加 `repository-release`（`repository`、`chart` 均已注册，本项只加自己的条目）。
- `pkg/spec/catalog_generated.go`：`make generate` 重新生成，只含本资源增量。
- `e2e/coverage.yaml`、文档索引：只追加本资源条目。
- `drift-baseline.json`：只为新增 binding/probe（ListChartRelease、DeleteChartRelease）增量插入条目，不全量重建。

## 资源身份与键归一

Chart 版本没有稳定 ID：`ListChartRelease` 返回项含 `Chart`（Chart 名称）、`Release`（版本号）、`RepoId`（`crcr-` 仓库 ID）、`InstanceId`、`Status`、`Size`、`ModifiedTime`，不含命名空间/仓库名。完整自然键 = InstanceId + RepoNamespaceName + RepoName + Chart + Release。

- list：三个父引用必填；`--filter chart=<name>` 映射 `Chart` query 参数（见下节语义核实）。
- delete：位置参数 `<version>`（Release）+ `--chart`（Chart）+ 三个父引用，五者齐备才调用 API；`--chart` 缺失报客户端错误（exit 1）。DeleteChartRelease 官方文档与元数据均将 InstanceId / Chart / Release / RepoName / RepoNamespaceName 全部标必填，无替代键，无文档/元数据冲突。

## `ecctl acr repository release delete`

调用 API：

- [ListChartRelease](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listchartrelease)：`--force=false`（默认）时的存在性预检与删除后回读。
- [DeleteChartRelease](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deletechartrelease)：精确删除单个 Chart 版本。

请求参数（DeleteChartRelease，全部必填）：`InstanceId`、`RepoNamespaceName`、`RepoName`、`Chart`、`Release`。响应仅 `Code` / `IsSuccess` / `RequestId`，无资源视图。

流程（同步默认）：

1. 默认 `--force=false`：先经 ListChartRelease（InstanceId + RepoNamespaceName + RepoName + Chart=<chart>，逐页）确认目标 (chart, release) 存在；空页穷尽确不存在则顶层 `error.code=NotFound`、exit 4，页数守卫上限用尽仍未见目标则报 `IncompletePagination`（对齐 acr.chart），两者均不调用 DeleteChartRelease。预检与删除是两次独立调用，存在竞态窗口（与 acr.namespace/repository 预检同性质）。
2. 调用 DeleteChartRelease 删除目标版本；原始 code/message/request_id 进入 `actions[]`。
3. 删除后经 ListChartRelease 回读确认目标 (chart, release) 版本消失（同步默认）。回读按 (chart, release) 二元组做客户端精确匹配（服务端可能忽略 Chart 过滤，另一 Chart 的同版本号不阻塞 absent 判定；参照 acr.rule `find_rule` hook-waiter 模式），输出 `actions[]` 与 deleted 视图（目标二元组回读不到即 deleted:true）。
4. `--force` 跳过第 1 步存在性预检，直接删除；不改变精确删除语义（API 本身只删一个版本，无级联）。

RAM 授权（逐 API 对照官方「授权信息」表核实，本资源操作名与授权项一致）：

- `cr:DeleteChartRelease`，访问级别 delete，必选资源类型 ChartRepository：`acs:cr:{#regionId}:{#accountId}:chart/{#Instanceid}/{#Namespacename}/{#Repositoryname}`。
- `cr:ListChartRelease`（预检/回读），访问级别 get，必选资源类型 ChartRepository：`acs:cr:{#regionId}:{#accountId}:chart/{#instanceid}/{#namespacename}/{#repositoryname}`。

错误与归一：官方错误码表仅 403 NoPrivilege、500 SystemError。cr/2018-12-01 大量错误以 HTTP 200 + 业务码返回（既有 acr.repository 实证）；DeleteChartRelease 对不存在版本的服务端行为未文档化。#233 live 实证（2026-12-14，同共享实例）：ListChartRelease 传不存在的 namespace+repo 返回 success 空列表 TotalCount=0，不报 absence 码；Chart 族 absence 码 CHART_NAMESPACE_NOT_EXIST / CHART_REPO_NOT_EXIST 属 namespace/repository 的 Get/Update/Delete，不适用于 ListChartRelease。因此默认 NotFound 语义由第 1 步预检保证（预检对不存在仓库得到空列表即判 NotFound）；若 live 阶段观察到 DeleteChartRelease 返回 not-found 类业务码（HTTP 200），按既有 per-product 模式（参考 `pkg/aliyun/acr_chart.go` 的 Chart 族码归一与 `pkg/aliyun/acr_repository.go` 的 REPO_NOT_EXIST 归一）在候选内做显式业务码→NotFound 映射，保留原始 code/message/request_id 到 `actions[]`；未观察到的业务码不做推测性映射。该归一属 Exception 转译，实施时在 cli-design-rules.md 第 7 节登记并随本设计人工 review。

## `ecctl acr repository release list`

调用 API：[ListChartRelease](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listchartrelease)。

请求参数：`InstanceId` / `RepoName` / `RepoNamespaceName` 必填；`PageNo` / `PageSize` / `Chart` 可选。

分页：API 仅支持 PageNo/PageSize，无 token 分页 → 暴露 `--page` / `--limit`（映射 PageNo / PageSize），不暴露 `--next-token`；输出 `pagination.page`，有下一页时 `pagination.next_page`。`--limit` 默认 100；官方文档与元数据均未声明 PageSize 上限，live 阶段以 PageSize=100 实测，若服务端有更低上限则按实证最大值在 spec 中收紧并记录观察证据。`TotalCount` 响应为字符串类型，输出顶层 `total` 归一为数值（spec 映射 + 必要的类型归一，实现时以单测覆盖）。

过滤：`--filter chart=<name>` 映射 `Chart` query 参数。语义待核实：参数名为 Chart，但官方文档与元数据描述为「版本前缀」，未说明是 Chart 名称过滤还是版本号前缀过滤。live 阶段先用原始 `ecctl call cr ListChartRelease` 对照（准备 chart-a/chart-b 两个 Chart 的多版本）实证过滤行为：

- 若服务端按 Chart 名称收敛：直接断言服务端过滤结果。
- 若服务端忽略或语义不符（参考 ListNamespace 忽略 NamespaceName 的既有实证）：CLI 仍按文档透传 Chart 参数，E2E 名称收敛断言改用客户端 JSONPath 过滤（`len($.releases[?(@.chart == ...)])`），并把观察记录写入用例注释与覆盖记录；不静默改变云 API 行为。

输出字段（snake_case，映射响应项）：`chart`、`release`、`repo_id`、`instance`、`status`、`size`（Byte，字符串→数值归一）、`modified_time`（UNIX 毫秒）。命名空间/仓库名是输入上下文，不在响应项中，list 输出不伪造。

RAM 授权：`cr:ListChartRelease`，get，ChartRepository（同上）。

## 兼容性

纯新增资源：不改动既有 acr instance/namespace/repository 的命令、spec 与输出；不改动既有 API 转译条目。`acr.repository` 的 Chart 类型仓库支持及其兼容性面由 #234 重做设计单独承载，不在本资源变更内。共享文件按上文合并顺序只做增量。新增 binding/probe 需同步 drift-baseline 增量与 internal/drift 相关测试（同产品 cr，无跨产品 api_product 路由）。用户可见文案全部走 spec localized text / pkg/i18n；断言精确文本的测试显式 `--lang en`。

#275 更新（R3）兼容性：仅改 `acr.repository.release` delete 的回读 absent 匹配精度（版本号→(chart, release) 二元组）与预检守卫用尽错误码（NotFound→IncompletePagination，空页 NotFound 保留）。预检/删除请求形状、flag、list 操作、输出字段均不变；不改动其他资源。回读改 hook-waiter 属 spec 声明 + 资源专属 Go hook（二元组匹配为 spec schema 无法表达的归一，参照 acr.rule `find_rule`），新增 binding/probe 需同步 drift-baseline 增量。cli-design-rules.md 第 7 节登记同步更新并重新人工评审。

## E2E 验证与清理

授权执行端：live_e2e 阶段执行 Agent，使用 e2e.local.yaml cn-beijing region profile 的既有测试身份与共享企业版实例（`acr.instance` lookup 前置，mode=lookup，永不创建/删除）。身份需具备 cr:ListChartRelease / cr:DeleteChartRelease 及 Chart 命名空间/仓库 CRUD（acr.chart）、GetAuthorizationToken、实例端点状态与 ACL 相关权限。地域 cn-beijing；Chart 命名空间/仓库/版本均免费，零新增计费；单个 Chart 包 ≤20 MB（最小测试 Chart 仅数 KB）。

数据面授权（维护者 2026-12-15 决策，工作项 ce4a5594 提问 979dd521 回复 optA「授权本次临时公网端点+白名单（运行后恢复）」）：仅本次运行授权临时开启共享实例 Chart 公网端点并添加运行专属 IP 白名单，即本次运行显式豁免共享 lookup 实例「严禁变配」约束；运行结束后必须恢复端点与 ACL 基线并回读确认。helm 客户端与插件由执行 Agent 自行安装。该授权不扩展到其他运行或其他变配操作；live 预检先只读复核端点现状（ListInstanceEndpoint，ModuleName=Chart），若已具备推送条件则无需变配。

运行专属前置（全部由执行 Agent 创建、回读并清理）：

1. `ecctl acr chart create --chart-type namespace` 创建 run-scoped Chart 命名空间；`ecctl acr chart create --chart-type repository --repo-type PRIVATE` 创建 run-scoped Chart 仓库（均为已合入的 acr.chart 能力）。
2. Chart 公网访问（按上文数据面授权）：`ListInstanceEndpoint`（ModuleName=Chart）只读确认 chart 端点状态与 ACL 基线；未开启时经 `UpdateInstanceEndpointStatus`（ModuleName=Chart, Enable=true）开启并记录基线；经 `CreateInstanceEndpointAclPolicy`（ModuleName=Chart）添加 run-scoped 白名单条目。清理时 `DeleteInstanceEndpointAclPolicy` 移除白名单、`UpdateInstanceEndpointStatus` 恢复端点基线状态，逐项回读确认与基线一致。
3. 推送测试版本（Chart 版本无 Create API，只能推送）：`GetAuthorizationToken` 取临时凭证，按官方文档路径用 Helm 3 + helm-acr 插件 `helm cm-push` 推送到 `https://<实例名称>-chart.<region>.cr.aliyuncs.com/<ns>/<repo>`；执行机当前无 helm，live 阶段先安装 helm 客户端与插件（官方文档路径）。若插件安装受阻，备选为标准库 HTTP 按 ChartMuseum 协议 POST chart tgz（与 repository_image fixture 的无 docker 脚本同模式），两种方式都以 ListChartRelease 回读确认版本可见为准。准备 chart-a 0.1.0 / 0.2.0 与 chart-b 0.1.0 共 3 个版本。

用例：`e2e/cases/acr/repository-release-lifecycle.yaml`（coverage 资源键 `acr/release`，`requires_prerequisites: [acr.instance]`，serial），断言逐项对应验收：

1. 分页与页码参数：`list --limit 2 --page 1` 返回 2 条且 `pagination.next_page=2`、`total=3`；`--page 2` 返回 1 条；原始 call 核对 PageNo/PageSize 映射。
2. Chart 名称过滤：按上文语义实证结果断言（服务端收敛或客户端 JSONPath 收敛）。
3. 精确删除与相邻保留：`delete 0.1.0 --chart chart-a` 后回读 chart-a 0.2.0 与 chart-b 0.1.0 仍在、total=2。
4. 不存在版本删除：exit 4、`error.code=NotFound`（预检路径），原始信息在 actions[]。
5. 清理确认：剩余版本逐个 delete → `ecctl acr chart delete --chart-type repository` → `ecctl acr chart delete --chart-type namespace`，ACL 条目移除、端点状态恢复基线，逐级回读确认；teardown 钩子保证失败路径也清理 run-scoped 资源并恢复端点基线。共享实例与 lookup 前置不清理（端点/ACL 基线恢复属变配还原，必须执行）。

门禁：先 `make -C e2e lint`；public runner `--ecctl-bin e2e/bin/ecctl-public --surface public`；离线检查整个匹配能力面；live 仅跑变更操作（list/delete）及必要依赖（acr chart namespace/repository create/delete、instance lookup、端点状态与 ACL 临时变更及还原），逐项 live-pass、无新增 offline/invalid、清理与基线恢复已确认。每个变更操作 live 轮次上限 3（复现、一次诊断、最终公开验证）。

## 暂不进入主命令面的 API

- `GetChartRelease` 不存在；单版本视图经 list 过滤表达，不伪造 get。
- Chart 发布：Helm 推送（helm-acr / cm-push / OCI），无 OpenAPI，不做 create。
- Chart 命名空间与仓库 CRUD：`*ChartNamespace` / `*ChartRepository` 由已合入的 `acr.chart`（#233，PR #261）交付。
- fixture 准备专用：`GetAuthorizationToken`、`ListInstanceEndpoint`、`UpdateInstanceEndpointStatus`、`CreateInstanceEndpointAclPolicy`、`DeleteInstanceEndpointAclPolicy` 仅用于 E2E 前置（ecctl call 或 spec 既有能力），不新增主命令。

## 来源

- [ListChartRelease - 查询Chart版本列表](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listchartrelease)（请求/响应参数、授权信息、错误码，2026-12-14 抓取核实）
- [DeleteChartRelease - 删除Chart版本](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deletechartrelease)（五参数全必填、授权信息、错误码，2026-12-14 抓取核实）
- [推送和拉取Helm Chart](https://help.aliyun.com/zh/acr/user-guide/push-and-pull-helm-charts)（Chart 仓库 vs OCI 制品、20 MB 限制）
- [使用Helm-push插件推送和拉取Chart](https://help.aliyun.com/zh/acr/user-guide/push-and-pull-chart-using-helm-push-plugin)（chart 端点格式、访问凭证、公网 ACL、helm-acr 插件）
- 固定元数据锁 `aliyun/aliyun-openapi-meta@674230d8a80b7797a10cf5cebce4a5f529796577`（`cr/2018-12-01`，120 操作；ListChartRelease/DeleteChartRelease 参数必填性与官方文档一致，2026-12-14 修订时本地复核）
- 维护者设计评审意见（2026-12-14，工作项 ce4a5594 评论 5228c4ba）：父资源应为 acr.repository，#234 设计重做
- 维护者 live 授权决策（2026-12-15，工作项 ce4a5594 提问 979dd521 回复 optA）：仅本次运行授权临时公网端点+运行专属白名单，运行后恢复基线
- [PR #261 feat(acr): add acr.chart](https://github.com/aliyun/elastic-compute-control-cli/pull/261)（提交 41fe119，已合入 main；docs/design/acr/chart.md 为其获批设计）
- #233 live 实证（2026-12-14，cn-beijing 共享实例 cri-egnl7x14p5vw7qiu，Harness Memory 8f4f09e8）：ListChartRelease 对不存在 namespace+repo 返回 success 空列表 TotalCount=0；Chart 族 absence 码 CHART_NAMESPACE_NOT_EXIST / CHART_REPO_NOT_EXIST；当时 Chart 公网端点 Enable=false（本次运行已获临时变配授权）
- 既有实证：ListNamespace 服务端忽略名称过滤（客户端断言模式）、cr HTTP200 业务码需显式 NotFound 归一、RAM 授权项以官方授权表为准（本资源已逐项核对一致）