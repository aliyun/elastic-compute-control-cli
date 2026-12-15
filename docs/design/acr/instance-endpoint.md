# acr.instance.endpoint

资源：容器镜像服务 ACR 企业版实例的网络访问入口（公网 / VPC）。子资源，父资源 `acr.instance`。

优先级：P2（继承 acr 产品）

别名：无（`endpoint` 已是短名；完整命令路径 `ecctl acr instance endpoint`）。

本文件描述 `ecctl acr instance endpoint` 的 interface 级命令设计：每个操作命令对应哪些 cr API、范围边界、兼容性、验证与清理。本轮为第 2 版设计卡（R2 修订）：v1 已获批准并完成开发与离线验证，live E2E 实测发现 enable/disable 为异步过渡、只读用例断言与框架输出契约不符（见 enable/disable 章节与「待核实契约的结论」），v2 精化 waiter 等待目标为稳态并修正 E2E 断言约定，重新送人工批准。承接已关闭的 #147（PR #155 交付 acr.instance 只读 + create/delete）。

## 产品与资源身份

- CLI 产品名 `acr`，`api_product: cr`，API 版本 `2018-12-01`，RPC 风格（官方 API 概览明确「本产品（cr/2018-12-01）的 OpenAPI 采用 RPC 签名风格」）。
- 规范资源 ID：`acr.instance.endpoint`；`parent: instance`。spec 文件 `specs/acr/instance-endpoint.yaml`（`resource: endpoint`、`parent: instance`），并在 `specs/acr/product.yaml` 的 resources 列表追加 `instance-endpoint`。命令、schema ID、文档索引均保留完整 `<product>.<parent>.<resource>` 路径，不压平为 `acr.endpoint`。
- 接入点：cr 为地域化 `cr.<region>.aliyuncs.com`（同 acr.instance，`location_service_code: acr`，无全局接入点）。`kind: regional`；地域由用户配置地域决定，8 个入口 API 均无 `RegionId` 请求参数，实例归属地域即入口地域。
- 资源身份：入口没有独立云资源 ID，身份是复合键 `(instance, module, endpoint_type)`。
  - `--instance <cri-id>`：父实例 ID，必填，作用域 flag（同 ack policy instance 的 `--cluster`）。
  - `--module <Registry|Chart>`：访问模块，作用域 flag，默认 `Registry`。8 个 API 都接受 `ModuleName`；省略时服务端按 Registry 处理。module 是入口的作用域维度（与 instance 一样贯穿 list/get/update/enable/disable），不是集合过滤条件，故用作用域 flag 而非 `--filter`。
  - `identity.field: endpoint_type`，取值 `internet`（公网）/ `vpc`（专有网络）。无 ID 前缀。`output_root` one=`endpoint`、many=`endpoints`。
- 元数据依据：固定元数据锁 aliyun/aliyun-openapi-meta@`674230d8a80b7797a10cf5cebce4a5f529796577` 已含 `cr/2018-12-01`，8 个入口 API 全部在锁内，`make metadata-prepare`/`metadata-check` 离线核验通过；并与 OpenAPI Explorer `api-docs.json`（cr/2018-12-01，127 操作）及官方文档逐项一致。

## 生命周期与命令面边界

- 入口随实例存在，**没有独立的 create/delete**：cr/2018-12-01 无 CreateInstanceEndpoint/DeleteInstanceEndpoint。实例购买/退订由父资源 `acr.instance` 承载（付费、整资源撤出自动化 E2E）。本资源只做入口的查询、状态开关与入口属性（公网白名单、关联 VPC）增删，均为免费配置变更，不涉及计费。
- 入口类型：`ListInstanceEndpoint` 对 Registry 模块返回 `internet`、`vpc`、`inner` 三类；Chart 模块返回 `internet`、`vpc`。`inner` 为系统内部入口，无详情/变更 API，仅在 list 输出中透传，不进入 get/update/enable/disable 的命令面。
- 状态开关与白名单仅公网：`GetInstanceEndpoint`/`UpdateInstanceEndpointStatus`/`Create/DeleteInstanceEndpointAclPolicy` 的 `EndpointType` 官方明确「只支持 Internet」。VPC 入口的查询走 `GetInstanceVpcEndpoint`，关联 VPC 增删走 `Create/DeleteInstanceVpcEndpointLinkedVpc`（无 EndpointType 参数，隐含 vpc）。
- 命令面（5 个 action，均在 Action 词表内）：`list`、`get`、`update`、`enable`、`disable`。不提供 create/delete。
- 公网/VPC 参数隔离（Issue 验收项）：`update` 用位置参数 `endpoint_type` 选择入口类型，`internet` 只接受 `--acl-entry`，`vpc` 只接受 `--linked-vpc`（及 `--create-dns-record`）。隔离用纯 spec 的 `require_when` + `conflicts` 表达，无需 Go hook（见 update 章节）。

## `ecctl acr instance endpoint update`

修改入口属性：公网 CIDR 白名单增删、VPC/交换机关联增删。位置参数 `endpoint_type`（internet|vpc）选择入口类型并分流 API。

调用 API（按 endpoint_type 与 `+-` 方向分流）：

- internet + `--acl-entry +...`：[CreateInstanceEndpointAclPolicy](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createinstanceendpointaclpolicy)（EndpointType=Internet）。
- internet + `--acl-entry -...`：[DeleteInstanceEndpointAclPolicy](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deleteinstanceendpointaclpolicy)（EndpointType=Internet）。
- vpc + `--linked-vpc +...`：[CreateInstanceVpcEndpointLinkedVpc](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createinstancevpcendpointlinkedvpc)。
- vpc + `--linked-vpc -...`：[DeleteInstanceVpcEndpointLinkedVpc](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deleteinstancevpcendpointlinkedvpc)。
- 回读：internet 用 GetInstanceEndpoint，vpc 用 GetInstanceVpcEndpoint，确认变更后的入口属性。

参数与契约：

- `--acl-entry`（可重复，`+-` 前缀）：公网白名单条目。`+192.0.2.0/24` 添加、`-192.0.2.0/24` 删除；带说明用内联对象 `+entry=192.0.2.0/24,comment=<text>`。官方已将单值 `Entry`/`Comment` 标记 deprecated，改用批量 `Entries`（array of {Entry, Comment}）。spec 用 `Entries: {each: $prefixed_kv_objects($.acl_entry_changes,"+","entry"), fields: {Entry: $.entry, Comment: $.comment}}` 把同方向条目合并为一次 API 调用；删除同理用 `"-"`。`ModuleName` 透传 `--module`。
- `--linked-vpc`（可重复，`+-` 前缀）：关联 VPC/交换机。`+vpc=<vpc-id>,vswitch=<vsw-id>` 添加、`-vpc=<vpc-id>,vswitch=<vsw-id>` 删除。Create/DeleteInstanceVpcEndpointLinkedVpc 单调用只接受一对 VpcId/VswitchId，故用 binding 级 `each: $prefixed_kv_objects($.linked_vpc_changes,"+","vpc")` 逐项调用，映射 `VpcId: $.vpc`、`VswitchId: $.vswitch`、`ModuleName: $.module`。
- `--create-dns-record`（boolean，默认 false）：仅 vpc 添加关联时生效，映射 `EnableCreateDNSRecordInPvzt`。true 时若账号无 PrivateZone 服务关联角色会自动创建该角色并自动创建 PrivateZone 解析记录；false 时若角色已存在仍会自动创建解析记录。默认 false 以最小化副作用。
- 参数隔离（纯 spec）：
  - `require_when`：`when_any:[endpoint_type=internet] require_any:[acl_entry]`；`when_any:[endpoint_type=vpc] require_any:[linked_vpc]`。即 internet 必须带 `--acl-entry`、vpc 必须带 `--linked-vpc`，否则客户端缺参报错。
  - `conflicts`：`any:[acl_entry] with_any:[linked_vpc]`；`any:[create_dns_record] with_any:[acl_entry]`。即白名单参数与 VPC 参数不能同调用混用。
  - 组合效果：`update internet --linked-vpc ...` 因 internet⇒acl_entry 缺参被拒；`update vpc --acl-entry ...` 因 vpc⇒linked_vpc 缺参被拒；同时传两类参数被 conflicts 拒绝。全部为客户端错误（exit 1），不触达云 API。
- 幂等：白名单/关联 VPC 增删 API 无 ClientToken 参数；重复添加已存在条目/重复删除不存在条目以云 API 原始返回为准（透传 actions[]）。

## `ecctl acr instance endpoint get`

查询单个入口详情。位置参数 `endpoint_type`（internet|vpc）分流主详情 API。

调用 API：

- internet：[GetInstanceEndpoint](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getinstanceendpoint)（EndpointType=Internet）。返回 Status、Enable、AclEnable、AclEntries[{Entry,Comment}]、Domains[{Domain,Type}]。
- vpc：[GetInstanceVpcEndpoint](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getinstancevpcendpoint)。返回 Enable、Domains[]、LinkedVpcs[{VpcId,VswitchId,Ip,Status,DefaultAccess,Issue}]、ModuleName。

注意事项：get 默认即主详情 API，无附加 `--with-*`。`inner` 入口无详情 API，get 不接受 `inner`。禁用稳态入口仍可 get（只读探针确证：Chart internet Enable=false 时 GetInstanceEndpoint 正常返回 Enable=false，且无 Status 字段）；disable 后的短暂过渡态返回 Enable=false 且 Status=DELETING（live 实测，见 enable/disable 章节）。

## `ecctl acr instance endpoint list`

查询实例某模块的网络访问入口列表。

调用 API：[ListInstanceEndpoint](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listinstanceendpoint)。请求 `InstanceId`（必填）、`ModuleName`（透传 --module）、`Summary`（可选）。

注意事项：

- 该 API **无分页参数**（无 PageNo/PageSize/NextToken），一次返回该模块全部入口。list 不暴露 `--limit/--page/--next-token`，输出 `pagination` 仅含 `returned`/`has_more=false`，不伪造 total（同 rg policy version list 的无分页模式）。
- 输出 `endpoints[]`，每项透传 EndpointType、Enable、Status、AclEnable、AclEntries、Domains、LinkedVpcs。Registry 模块含 `inner` 项（透传，无命令面）。
- `Summary=true` 为简要模式（不返回 ACL 信息）。本期默认完整模式（Summary 省略/false）；如需简要视图可后续以模式开关暴露，不在本期扩面。

## `ecctl acr instance endpoint enable` / `disable`

公网入口能力开关（运行态访问能力的开通/关闭，属 Action 词表 enable/disable，参考 rg notification / agentrun template 先例）。

调用 API：[UpdateInstanceEndpointStatus](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-updateinstanceendpointstatus)。`Enable=true`（enable）/ `Enable=false`（disable），`EndpointType=Internet`，`ModuleName` 透传 --module。变更后回读 GetInstanceEndpoint 确认达到目标稳态（见下）。

注意事项：

- 仅公网入口支持状态开关（API EndpointType 只支持 Internet），故 enable/disable **不带 endpoint_type 位置参数**，隐含作用于 internet 入口；接受 `--instance`、`--module`。VPC 入口无状态开关 API。
- 等待目标（v2 修订）：状态开关为异步过渡，waiter 等待**稳态**而非仅 Enable 布尔。官方 GetInstanceEndpoint 的 Status ∈ {CREATING, RUNNING, DELETING}（文档 + 固定元数据核验）；live 实测 enable 返回后 Enable=true 立即可见但 Status=CREATING 持续约 68s 才转 RUNNING，期间紧随的 disable 被服务拒绝 INSTANCE_ACCESS_OPERATE_NOT_ALLOWED（RequestId 01A279C6-5FD0-54B8-892D-62F026D69BCA；该拒绝码官方文档未列，属观测行为）。
  - enable waiter：`enable=true` 且 `status=RUNNING`（match.fields 叠加；框架 waiterRequestedFieldsMatched 对缺失字段判不匹配，Status 未就绪时继续轮询，安全）。
  - disable waiter：`enable=false` 且 Status 缺失（match.excludes `status ∈ {CREATING,RUNNING,DELETING}` 表达，纯 spec）。live 实测 disable 返回后 Enable=false 立即可见但 Status=DELETING 短暂存在，禁用稳态无 Status；等待过渡完成，避免紧随的 enable 落入过渡态被同类拒绝。
- 等待超时：enable/disable 默认 timeout 300s、interval 2s（实测过渡约 68s，留余量；量级同 acr.instance delete 300s）。默认等待回读；提供 `--no-wait`/`--timeout` 控制（同 acr.instance 约定）。

## 兼容性

- 新增子资源，不改动 acr.instance/namespace/repository 既有命令、schema 或输出。共享 product.yaml 仅追加 resources 条目；catalog_generated.go 由 `make generate` 重新生成。
- 不新增 Exception/API 转译：入口 API 原始 code/message/request_id 透传 actions[]；NotFound 归一沿用全局规则（get 明确请求 ID 且云 API 返回不存在时）。
- 白名单批量参数用官方非弃用的 `Entries`，不依赖已 deprecated 的 `Entry`/`Comment` 单值，避免上游移除弃用参数时破坏。
- module 默认 Registry 与省略 ModuleName 的服务端行为一致；显式 Chart 走 Chart 入口。
- v2 waiter 精化仅改变 enable/disable 的默认等待目标与超时（120s→300s），命令面、参数与输出结构不变；本资源尚未发布，无对外兼容性影响。相对 v1 已批准设计的行为差异（enable/disable 返回时点从「Enable 达标」改为「稳态达标」）以本卡重新送审为准。

## 验证与清理

执行端与身份（本机 ARUN，只读基线已核验）：

- 身份 pin：STS GetCallerIdentity AccountId `1754580903499898` / RAMUser `229050894712721687`（user/qitan），与 e2e 测试账号一致（RequestId 01A27274-F1CB-5975-84B7-5B1177AA1E6D）。profile `ecctl-e2e-arun`（External credential_process，/etc/ecctl-harness/e2e-aliyun.json）。真实凭据仅存本机私有配置，不进仓库。
- 共享前置实例（lookup，绝不创建/删除/退订）：`cri-egnl7x14p5vw7qiu`，cn-beijing，Enterprise_Basic，RUNNING。
- 只读基线（2026-12-14，本机 ARUN）：
  - Registry internet：Enable=true，AclEnable=true，AclEntries=[{Entry:127.0.0.1/32, Comment:default}]，Status=RUNNING（RequestId 01A27275-29C2-5B24-A907-18EC4051EE6A）。
  - Registry vpc：Enable=true，LinkedVpcs=[]（RequestId 01A27275-2C33-523A-A11B-2F3744476870）。
  - Chart internet：Enable=false，AclEnable=false（RequestId 01A27276-7B86-5020-8CAA-15E2448BF863）。
  - Chart vpc：Enable=true，LinkedVpcs=[]。
  - Registry list 含 internet/vpc/inner；Chart list 含 internet/vpc（RequestId 01A27275-2DC1-5771-9437-32712B12C9DB）。

E2E 计划（live_e2e 阶段执行，按变更操作 + 必要依赖）：

- 本资源是新增子资源，独立于被排除的 acr.instance（排除理由仅针对实例 create/delete 付费/退订不可恢复）；入口操作均免费配置变更，需为本资源新增 coverage 条目与用例，复用 acr.instance lookup 前置。
- 白名单增删：用**运行专属条目**（如 TEST-NET `192.0.2.0/24`），add→回读 AclEntries 含该条目→remove→回读不含。**绝不删除共享实例既有的 127.0.0.1/32 基线条目**，保持 AclEnable 基线不变。
- 关联 VPC 增删：运行专属依赖——在实例地域 cn-beijing 自建临时 VPC + vSwitch（vpc/vswitch 免费、已有授权可自建），link→回读 LinkedVpcs 含该 VPC→unlink→回读不含，随后删除 vSwitch/VPC 并确认清理。`--create-dns-record` 默认 false 以避免 PrivateZone 角色/记录副作用。
- 状态开关：优先选 **Chart internet**（基线 Enable=false）做 enable→回读 Enable=true 且 Status=RUNNING→disable→回读 Enable=false 且无 Status，恢复基线且不切断任何在用公网访问；waiter 内建过渡等待（实测 CREATING→RUNNING 约 68s），用例无需 sleep/poll 原语。避免对已启用的 Registry internet 做禁用窗口。该操作仍属对共享实例访问配置的重配，live_e2e 前需按任务实际授权确认（Issue 已要求「优先用授权的隔离实例或运行专属的访问条目验收」）；若授权不足则状态开关项交维护者确认或降级为只读验证。
- 断言约定（v2 修正，R1 live 发现 B1）：只读 list/get 成功输出不含 actions（框架读路径 list 仅 pagination+items、get 仅 {endpoint:item}）；actions 断言仅用于 update/enable/disable 变更步骤与错误 envelope。用例只读成功步骤不得断言 actions。
- 清理顺序：先 unlink/删除运行专属白名单条目与关联 VPC，再删除自建 vSwitch/VPC；状态开关恢复基线。所有运行专属资源归属本次运行，清理 journal 记录 region/surface/binary。
- 离线：`make metadata-prepare`、`make generate`、`make test`、`make lint`、`make -C e2e lint`；整个匹配能力面离线校验，拒绝无效条目。

## 待核实契约的结论

- 入口无独立 create/delete：cr/2018-12-01 无对应 API（本地元数据 + Explorer 双重核对），入口随实例存在。
- EndpointType 取值：GetInstanceEndpoint/UpdateInstanceEndpointStatus/ACL API 官方「只支持 Internet」；list 返回 internet/vpc/inner（Registry）。inner 无详情/变更 API，仅 list 透传。
- 禁用态 get 行为：只读探针确证 Chart internet 禁用稳态 Enable=false 时 GetInstanceEndpoint 正常返回且无 Status 字段；live 实测 disable 后短暂 Status=DELETING（过渡态）。故 v2 waiter 以「Enable 达标 + Status 稳态」为目标（enable 等 RUNNING，disable 等 Status 缺失）。
- 状态开关异步性（live 观测，2026-12-15 run 236live1 + 诊断探针）：enable 后 Enable=true/Status=CREATING，约 68s 转 RUNNING；CREATING 期间 disable 被拒 INSTANCE_ACCESS_OPERATE_NOT_ALLOWED（RequestId 01A279C6-5FD0-54B8-892D-62F026D69BCA），RUNNING 后 disable 成功（RequestId 01A279CA-0A45-5CC1-BC20-9987E16B3184）；disable 后 Enable=false/Status=DELETING，稳态无 Status。UpdateInstanceEndpointStatus 官方文档未列过渡态拒绝码（仅 403 NoPrivilege / 500 SystemError），以上均为观测证据。
- 白名单批量：官方 Entry/Comment 已 deprecated，改用 Entries 批量（array of {Entry,Comment}）；本设计用 Entries。
- 白名单添加是否自动置 AclEnable=true、删除最后一条是否自动关闭 ACL：官方文档未明确。E2E 仅在已启用 ACL 的入口上增删运行专属条目、保留基线条目，不触发该边界；如后续需覆盖该行为另行核实。
- EnableCreateDNSRecordInPvzt 副作用：true 自动创建 PrivateZone 服务关联角色与解析记录；unlink 是否自动清理已创建的解析记录官方未明确，默认 false 规避，如需开启须人工确认清理边界。
- module 省略默认 Registry：只读探针确证省略 ModuleName 返回 Registry 入口；响应 ModuleName 字段为小写（如 registry），输出透传 API 原值。

## 来源

- [ListInstanceEndpoint - 查询实例网络访问入口列表](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listinstanceendpoint)
- [GetInstanceEndpoint - 查询实例的访问入口](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getinstanceendpoint)
- [GetInstanceVpcEndpoint - 获取实例VPC网络端点](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getinstancevpcendpoint)
- [UpdateInstanceEndpointStatus - 更新实例访问入口状态](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-updateinstanceendpointstatus)
- [CreateInstanceEndpointAclPolicy - 为实例访问入口（限公网）创建白名单策略](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createinstanceendpointaclpolicy)
- [DeleteInstanceEndpointAclPolicy - 为实例访问入口（限公网）删除白名单策略](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deleteinstanceendpointaclpolicy)
- [CreateInstanceVpcEndpointLinkedVpc - 为实例添加可访问实例的VPC实例](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createinstancevpcendpointlinkedvpc)
- [DeleteInstanceVpcEndpointLinkedVpc - 移除可访问实例的VPC实例](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deleteinstancevpcendpointlinkedvpc)
- [API 概览（cr/2018-12-01，RPC，实例访问控制管理）](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-overview)
- [OpenAPI Explorer cr/2018-12-01 api-docs.json](https://api.aliyun.com/meta/v1/products/cr/versions/2018-12-01/api-docs.json)
- 固定元数据锁 aliyun/aliyun-openapi-meta@`674230d8a80b7797a10cf5cebce4a5f529796577`（cr/2018-12-01，8 个入口 API 参数/响应逐项离线核验；2026-12-14 本轮 make metadata-prepare/check 通过）。上述官方页面已于 2026-12-14 抓取核对；GetInstanceEndpoint / UpdateInstanceEndpointStatus 于 2026-12-15 复核（Status 枚举与错误码表）。
- 只读基线探针（2026-12-14，本机 ARUN，STS pin 确证）：证据目录 `~/.local/state/ecctl-236-endpoint-plan-r1/`（sts-identity.json、baseline-list-endpoint.json、baseline-get-internet.json、baseline-get-vpc.json、baseline-list-chart.json、baseline-get-chart-internet-disabled.json）。探针仅只读，零资源影响、零付费，共享实例未被变更。
- live E2E R1 与诊断探针（2026-12-15，本机 ARUN，STS pin 同前）：证据目录 `~/.local/state/ecctl-236-endpoint-live-r1/`（run1/runner.log、run1/e2e-report.json、diag-enable.json、diag-transition-timing.txt、diag-disable-restore.json、run1-cleanup-disable-chart.json、sts-identity.json）。运行专属 VPC/vSwitch 已清理，Chart internet 已恢复禁用基线，共享实例无残留变更。