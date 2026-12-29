# acr instance privatelink-endpoint

资源：ACR 企业版实例的 PrivateLink 终端节点连接（在客户端 VPC 中创建接口终端节点，经 PrivateLink 私网通道访问 ACR 企业版实例）

优先级：P2

别名：`ple`（资源名首字母缩写；ID 前缀 `crep-` 不作命令别名）

canonical ID：`acr.instance.privatelink-endpoint`；`kind=regional`；父资源 `instance`；API 产品 `cr`，版本 `2018-12-01`，RPC 风格。

**元数据前置（硬依赖）**：设计时固定元数据锁 aliyun-openapi-meta@`674230d8a80b7797a10cf5cebce4a5f529796577`（`internal/openapimeta/manifest.json`，cr/2018-12-01 共 119 操作）**尚未收录** ACR PrivateLink 接口；后续隔离元数据批次已合入，当前实现基线锁（核验日期 2026-12-22，基线 `64f740defbf365c78fd026fcefdca0ef5a64a867`）为 `0ad5159c3f0438bd776df27582e6c70335f1cf9c`（cr/2018-12-01 共 127 操作），已收录全部 8 个 PrivateLink 接口。分析时上游 HEAD `ac4af8ef6f91fa5171a958d8ed5a9cee5c91644c` 已含全部 8 个 PrivateLink 接口（cr/2018-12-01 增至 127 操作），本地逐项比对确认 cr 差异**恰为这 8 个接口**（4 个终端节点 + 4 个终端节点服务），无其他 cr 变化。本资源绑定其中 4 个终端节点接口；实现必须基于包含这些接口的版本匹配快照，见「兼容性・元数据依赖与合并顺序」。

本文件描述 `ecctl acr instance privatelink-endpoint` 的 interface 级命令设计：每个操作命令对应哪些 ACR API，不展开完整 flag、参数结构和输出结构；多 API 命令写明触发 flag。

## 资源身份与 CLI 作用域

- 嵌套资源，保留完整 canonical 路径：`ecctl acr instance privatelink-endpoint <action> [crep-id] --instance <cri-id> …`（参考 `rg policy version` 先例，父资源 `instance` 是规范路径一部分，不压平为 `acr.privatelink-endpoint`）。与 namespace/repository 的「顶层资源 + 父引用 flag」形态不同：本资源 canonical ID 由 Issue #240 明确为嵌套 `acr.instance.privatelink-endpoint`，命令、schema ID、文档索引均保留完整路径。
- 父引用 `--instance` 在所有操作中必填，映射 API `InstanceId`（`cri-` 前缀）。
- 身份 `identity.field=id`（← `EndpointId`，`crep-` 前缀）；`output_root` one=`privatelink_endpoint`、many=`privatelink_endpoints`。get/delete 用位置参数 `[crep-id]`，create 无位置参数（目标尚不存在）。
- 终端节点连接由 (`InstanceId`, `ServiceId`, `EndpointId`) 三元组定位：get/delete/create 另需 `--service`（← `ServiceId`，`creps-` 前缀，引用兄弟资源 `acr.instance.privatelink-endpoint-service`，见 #239）；list 中 `ServiceId` 为可选过滤（`--filter service=<creps-id>`）。
- 生命周期：create 异步（`PENDING`/`CREATING`→`RUNNING`，`FAILED` 为失败终态）→ 无 update API → delete 异步（进入 `DELETING`→消失）。mutation 默认等待目标状态并回读；delete 默认等待 absent；均支持 `--no-wait`/`--timeout`。状态枚举 `PENDING/CREATING/RUNNING/DELETING/FAILED`（create/get/list 一致）。
- 合并顺序与共享面纪律见「兼容性」。改 specs 后必须 `make generate` 并提交 `pkg/spec/catalog_generated.go`。

## `ecctl acr instance privatelink-endpoint create`

调用 API：

- [CreatePrivateLinkEndpoint](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createprivatelinkendpoint)：在客户端 VPC 创建接口终端节点。
- [GetPrivateLinkEndpoint](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getprivatelinkendpoint)：创建后轮询回读至 `RUNNING`。

参数契约（官方文档 + 版本匹配元数据逐项一致，全部 query、全部必填）：

- `InstanceId`（`--instance`）、`ServiceId`（`--service`）、`SecurityGroupId`（`--sg`）、`VpcId`（`--vpc`）。
- `Zones`（`--zone`，必填对象数组，`param_style=json`）：每项 `ZoneId`、`VswitchId` 均必填。按设计规则对象数组用自然单数 flag 内联：`--zone zone-id=<zone>,vswitch=<vsw-id>`，可重复传多可用区。控制台建议 ≥2 可用区容灾；API 元数据未强制最少数组项，E2E 以测试 VPC 实际 PrivateLink 支持可用区的交换机为准。
- 无可选输入参数；无幂等 `ClientToken`（元数据未提供），不虚构幂等键。

响应与回读：CreatePrivateLinkEndpoint 返回 `EndpointId`（`crep-`）、`Status`、`Code`、`Success`、`RequestId`。默认以 (`InstanceId`,`ServiceId`,`EndpointId`) 调 GetPrivateLinkEndpoint 轮询（建议 interval 5s、timeout 300s，可 `--timeout` 覆盖），`RUNNING` 成功、`FAILED` 失败终态、`PENDING`/`CREATING` 为 pending；等待成功后按 get 字段映射输出资源视图。`--no-wait` 仅返回 `id`/`status`（受理凭证），不声称就绪。权限 `cr:CreatePrivateLinkEndpoint`（create，ARN `acs:cr:{region}:{account}:instance/{InstanceId}/privatelinkendpoint/*`）。

## `ecctl acr instance privatelink-endpoint delete`

调用 API：

- [DeletePrivateLinkEndpoint](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deleteprivatelinkendpoint)：删除终端节点连接。
- [GetPrivateLinkEndpoint](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getprivatelinkendpoint)：删除后轮询确认 absent。

参数契约：`InstanceId`（`--instance`）、`ServiceId`（`--service`）、`EndpointId`（位置参数 `crep-id`）均必填。DeletePrivateLinkEndpoint 响应仅 `Code`/`Success`/`RequestId`（无 `Status`），删除为异步：默认轮询 get 直至命中 absence（归一 `NotFound`）确认消失，支持 `--no-wait`/`--timeout`。

删除语义：终端节点连接是叶子资源，删除仅移除该私网访问入口，**无级联子资源、无预检**，故不设 `--force`（仿 `ecs keypair` 叶子 delete 先例；`--force` 仅用于 namespace/repository 那类级联预检）。删除会中断经该终端节点的私网访问，但可重建恢复。权限 `cr:DeletePrivateLinkEndpoint`（delete，ARN `…/instance/{InstanceId}/privatelinkendpoint/{EndpointId}`）。

## `ecctl acr instance privatelink-endpoint get`

调用 API：[GetPrivateLinkEndpoint](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getprivatelinkendpoint)。

参数契约：`InstanceId`（`--instance`）、`ServiceId`（`--service`）、`EndpointId`（位置参数）均必填。输出资源视图：`id`/`status`/`vpc`/`security_group`/`service`/`instance`/`zones[]`（`zone_id`/`vswitch`/`ip`）/`owner_user_id`/`create_time`/`modify_time`（毫秒时间戳）。权限 `cr:GetPrivateLinkEndpoint`（get，ARN `…/privatelinkendpoint/{EndpointId}`）。

**NotFound 归一（cr 系关键）**：官方错误码表列 HTTP 404 `Endpoint.NotFound`，但 ACR cr/2018-12-01 大量错误实际以 **HTTP 200 + 响应体业务码**返回（见 `acr.repository` 先例：`REPO_NOT_EXIST`/`NAMESPACE_NOT_EXIST`），通用 caller 会把非 success 业务码统一归 `CloudAPIError`（exit 2）而非 `NotFound`（exit 4）。因此 get/delete 的 absent 语义**必须在候选内做显式业务码归一**（per-product caller hook，仿 `pkg/aliyun/acr_repository.go` 的 `isACRRepository` 分发模式），保留原始 code/message/request_id 到 `actions[]`。真实 absence 业务码（预期形如 `ENDPOINT_NOT_EXIST`）须 live 裸调 `ecctl call cr GetPrivateLinkEndpoint` 实证后确定；E2E 消失断言（exit 4 + `error.kind=not_found`）以归一已实现为前提。

## `ecctl acr instance privatelink-endpoint list`

调用 API：[ListPrivateLinkEndpoints](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listprivatelinkendpoints)。

参数契约：`InstanceId`（`--instance`，必填）；`ServiceId` 可选过滤（`--filter service=<creps-id>`，不为过滤设独立 flag）。分页 `MaxResults`（`--limit`，取值 1~30、默认 30，故 `--limit` 默认取 API 最大值 30）、`NextToken`（`--next-token`，紧跟 `--limit`）。仅 token 分页，按设计规则暴露 `--next-token/--limit`，不暴露 `--page`；输出 `pagination.next_token`，不输出 `page`/`next_page`。响应含 `TotalCount`（有意义总数）时输出顶层 `total`。列表项字段较 get 少（无 `SecurityGroupId`/`Zones`）：`id`/`status`/`vpc`/`service`/`instance`/`owner_user_id`/`create_time`/`modify_time`。权限 `cr:ListPrivateLinkEndpoints`（list，ARN `…/instance/{InstanceId}/privatelinkendpoint/*`）。

## 权限与计费前提

- RAM 权限点：`cr:CreatePrivateLinkEndpoint`/`GetPrivateLinkEndpoint`/`ListPrivateLinkEndpoints`/`DeletePrivateLinkEndpoint`；E2E 前置另需终端节点服务 `cr:CreatePrivateLinkEndpointService`/`GetPrivateLinkEndpointService`/`DeletePrivateLinkEndpointService`（#239 接口族）、实例新购/退订（bssopenapi `CreateInstance`/`RefundInstance`）与 VPC/交换机/安全组创建删除权限。执行端 RAM 身份需具备上述权限，live 首调实证（NoPrivilege/AuthenticationFailed 时交维护者，不视为设计阻塞）。
- **白名单（硬前置）**：官方文档明确「终端节点访问控制功能当前按白名单开放，需先提交工单申请加入白名单」。测试账号须已加入白名单，否则 create 失败（`AuthenticationFailed`/`Forbidden.CreateServiceLinkedRole` 等）；未获准时交维护者申请，不虚构可用性。跨账号场景需服务关联角色 `AliyunServiceRoleForContainerRegistryAccessCustomerPrivateLink` 与 VPC 共享（本 E2E 为同账号，不涉及）。
- **地域**：终端节点只能创建在与 ACR 实例同地域、且支持 PrivateLink 的 VPC。E2E 实例地域 cn-beijing 支持 PrivateLink（官方地域表可用区 D/F/G/H/I/J/K/L）；E2E 候选地域 cn-hangzhou/cn-zhangjiakou/cn-heyuan 亦在支持列表。
- **计费**：开启终端节点访问控制（建服务）不收费；添加终端节点并产生流量后按 PrivateLink 标准计费（终端节点弹性网卡 + 流量）。E2E 实例为每 run 新购：`acr instance create` 生成订阅订单并自动支付（包年包月预付费，无免费额度）；清理由 `acr instance delete` 经 BSS `RefundInstance` 退订并立即释放（`ImmediatelyRelease=1`），仅退还实付金额、已使用代金券不退、退订后实例不可恢复。`RefundInstance` 仅支持直销客户且产品支持不保证，若返回产品支持限制须由维护者提交工单申请开通。E2E 短暂创建连接、极小流量、实例用后即退，净成本小但非零；新购或退订被权限/产品支持阻塞时如实记录交维护者，不伪造通过。
- **网络与配额**：需 cn-beijing VPC + 至少一个 PrivateLink 支持可用区的交换机 + 安全组（均免费，全部经 create-mode fixture 每 run 新建，不复用已有资源）；开启终端节点访问控制占用实例 1 个专有网络额度，创建前确认余量（新购实例额度余量充足）。
- 实例前置（维护者 2026-12-15 指示）：E2E 全部资源每 run 新建，不复用已有资源，不使用 `requires_prerequisites`。ACR 企业版实例由 run-scoped create fixture 新购（`ecctl acr instance create`，basic、period 1、site cn、地域 cn-beijing，默认等待 RUNNING），用例结束后 fixture teardown 退订释放（`ecctl acr instance delete`，即 `RefundInstance` `ImmediatelyRelease=1`，默认等待 absent）。2026-11-30 维护者对 acr/instance 的自动化 E2E 排除（`e2e/coverage.yaml` exclusions）继续有效：本资源不为 acr/instance 增加覆盖或 registry 条目，实例新购/退订在此仅作为本资源 E2E 的 run-scoped 前置；该前置的实际执行须另行取得维护者针对当前候选的明确授权，本设计批准不授权新 live 调用、额外预算或资源操作。

## 兼容性

- 纯新增：acr 产品新资源，不改任何既有资源行为；公开面，无隐藏资源。
- **元数据依赖与合并顺序**：本资源与 #239（`acr.instance.privatelink-endpoint-service`）共享同一元数据前置。元数据锁更新须按 `docs/design/resource-spec.md` §18 以**隔离批次 PR** 显式执行（固定完整 SHA 下载、`make metadata-sync`、保留旧 baseline、增量确认 drift、解决整批后才接受新 baseline），不得混入本资源 PR、不得下载浮动 master。合并顺序：**元数据更新批次 → 本资源**（#239 与本资源可并行，均基于含 8 接口的快照）；本资源 E2E 以 run-scoped 终端节点服务为前置，不依赖 #239 资源先交付。实现基于最新 `origin/main`，若 main 已含该快照则直接实施，否则先协调隔离元数据更新。候选修订 `ac4af8ef`（分析时上游 HEAD，已验证含 8 接口）；实现按批次记录 SHA 固定。
- **NotFound 业务码归一**：见 get 节；属 cr 系既有 per-product 归一模式的扩展（`acr_repository.go` 先例），非新转译类型；原始 code/message/request_id 保留 `actions[]`。
- **drift-baseline 增量**：新增 binding/probe 须增量补 `drift-baseline.json` 条目（勿全量重建，见 #151 教训）；本资源 binding/probe 均为资源级 `cr`，无跨产品 `api_product` 路由。元数据批次的 missing 叶子亦按增量确认。
- 共享面（`specs/acr/product.yaml` resources 列表、`pkg/spec/catalog_generated.go`、`e2e/coverage.yaml`）只追加不重写已交付内容；specs 操作与本文档章节顺序固定 create、delete、get、list（无 update API）。

## 验证与清理（E2E）

- 执行端：获准执行端 profile `<executor-profile>`（External credential_process，`ECCTL_ALIYUN_CONFIG_PATH=<private-aliyun-config-path>`，pin AccountId `<account-id>` / RAMUser `<ram-user-id>`）。均为占位符；真实取值仅保留在私有执行配置（`e2e.local.yaml`）与 Harness 任务上下文，公开文档不出现真实账号、RAM 身份、实例/资源组 ID、profile 名或私有路径。
- 地域固定 cn-beijing；全部资源每 run 新建（create-mode fixture），不复用已有资源，用例与 fixture 均不使用 `requires_prerequisites`；`e2e.local.yaml` 仅保留执行端凭证/profile 等执行配置，不含共享资源 ID。白名单属账号能力 preflight 输入，不是资源前置。
- 前置 provisioning（全部 run-scoped create fixture，按 `needs` 拓扑序；用例仅以 `needs` 声明 fixture ID；依赖元数据含 8 接口 + 白名单）：
  1. 测试网络：使用 stack 既有 create-mode `vpc`/`vswitch`/`security_group` fixture 节点（均每 run 新建并 teardown）；交换机可用区须落在 cn-beijing PrivateLink 支持可用区（D/F/G/H/I/J/K/L）。
  2. ACR 实例：`ecctl acr instance create --name <run-前缀> --spec basic --period 1 --site cn`（地域 cn-beijing，默认等待 RUNNING，timeout 覆盖新购开通时长）；teardown `ecctl acr instance delete` 退订释放。
  3. 终端节点服务：`ecctl call cr CreatePrivateLinkEndpointService`（`InstanceId`+`ModuleName=Registry`）→ 轮询 `GetPrivateLinkEndpointService` 至 `RUNNING`（状态含 `VERIFYING`，未就绪时 create 连接会报 `EndpointService.NotReady`）；teardown `ecctl acr instance privatelink-endpoint-service delete`（默认 `--force=false`，先经 `ListPrivateLinkEndpoints` 证明无关联终端节点后再调用 `DeletePrivateLinkEndpointService`）。
  4. 确认实例专有网络额度余量、身份 pin 通过后才执行写操作。
- 用例（run-scoped，run-id 前缀）：
  1. `create --instance … --service … --vpc … --sg … --zone zone-id=…,vswitch=…` → 断言 `actions[].action_name=CreatePrivateLinkEndpoint`，回读 `id`（`crep-`）、`status=RUNNING`、`vpc`/`service`/`zones` 一致。
  2. `get <crep-id> --instance … --service …` → 断言字段一致（含 `zones[].ip`）。
  3. `list --instance … --filter service=…` → 断言含本连接、token 分页输出正确（`--limit 1` 时 `pagination.next_token`/`has_more`）。
  4. `delete <crep-id> --instance … --service …` → 断言 deleted；`get` → `NotFound` exit 4（依赖业务码归一已实现）。
- 清理顺序（逆拓扑）：**先删本 run 创建的终端节点连接（用例 teardown），再删 run-scoped 终端节点服务，再退订释放 run-scoped ACR 实例，最后网络 fixture**（服务删除按当前主线 #299/#306 须由 `ListPrivateLinkEndpoints` 证明无关联终端节点，无法证空即拒绝；实例退订前确认其下无本 run 残留资源）；失败残留连接优先清理，仍限 run-scoped；全程只操作本 run 创建的资源。
- 门禁：先 `make -C e2e lint`；public 用例 `--ecctl-bin e2e/bin/ecctl-public --surface public`；离线校验整个匹配能力面；live delta 要求本资源 create/get/list/delete 各操作 `live-pass`、无新增 `offline`/invalid 条目。白名单/权限未获准导致无法 live 时，如实记录前置缺口交维护者，不伪造 live-pass。
- 续办轮（仅离线）：只做主干重基、生成物重算、离线门禁与既有实测证据核验，不新增云操作、实测、资源变更或购买；本设计批准不授权新 live、额外预算或资源操作。历史实测 run `240r4cd0d4b2` 及其清理日记绑定旧候选 head `c289e47`（原样保留、不重放清理）；既有 e2e 用例与 registry `live-pass` 指纹不变，本轮不重跑 live。#299/#306 仅收紧兄弟资源 `acr.instance.privatelink-endpoint-service` 的 delete 预检（确有依赖与无法证空互斥分流），不改变本资源命令契约；旧报告未保留该预检的空列表原始响应，空响应字段按官方文档与版本匹配元数据离线核对，不记为新实测断言。

## 暂不进入主命令面的 API

- 终端节点服务 API 族（CreatePrivateLinkEndpointService/GetPrivateLinkEndpointService/ListPrivateLinkEndpointServices/DeletePrivateLinkEndpointService）：属兄弟资源 `acr.instance.privatelink-endpoint-service`（#239），本资源仅用作 E2E 前置（裸 API provisioning），不新增命令。
- 无 update/其他专属 action：cr/2018-12-01 未提供终端节点连接的修改类接口，命令面仅 create/delete/get/list。

## 来源

- 官方文档（已逐项核对请求参数、必填与条件必填、RAM 授权、错误码）：
  - <https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createprivatelinkendpoint>
  - <https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getprivatelinkendpoint>
  - <https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listprivatelinkendpoints>
  - <https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deleteprivatelinkendpoint>
  - <https://help.aliyun.com/zh/acr/user-guide/configuring-access-control-for-endpoint-nodes>（白名单/计费/同地域/配额）
  - <https://help.aliyun.com/zh/privatelink/regions-and-zones-that-support-private-network-connections>（cn-beijing 及候选地域支持）
- 版本匹配元数据：aliyun-openapi-meta@`ac4af8ef6f91fa5171a958d8ed5a9cee5c91644c`（canonical/cr/2018-12-01，8 个 PrivateLink 接口 JSON 逐项核对）；设计时固定锁 `674230d8a80b` 差异比对（cr 恰增 8 接口）；当前实现基线锁 `0ad5159c3f0438bd776df27582e6c70335f1cf9c`（cr/2018-12-01 共 127 操作）已含全部 8 接口（2026-12-22 基线 `64f740de` 复核）。
- 先例：`docs/design/acr/namespace.md`/`repository.md`（ACR 设计格式、HTTP200 业务码归一；其共享实例前置形态不适用本资源，本资源按维护者指示全部每 run 新建）；`rg policy version`（嵌套命令形态）；`ecs keypair`（叶子 delete）；`acr instance` create/delete（实例新购/退订的 fixture 能力来源）。