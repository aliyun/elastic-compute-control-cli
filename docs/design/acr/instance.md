# acr.instance

资源：容器镜像服务 ACR 企业版实例（list/get 只读 + create 订阅新购 + delete 退订释放；整个资源撤出自动化 E2E）

优先级：P2

别名：无（`instance` 已是短名；产品名 `acr` 无需别名）

本文件描述 `ecctl acr instance` 的 interface 级命令设计：每个操作命令对应哪些 API，以及范围边界、兼容性、验证与清理。本轮（第 4 版）按维护者 2026-11-30 对第 3 版设计卡的回复修订：「delete 本期还是需要的，使用 BSS RefundInstance 的通用退订 API，先实际看看 e2e 的测试账号能调通，如果遇到限制，我去提供工单申请，但是资源文档中需要明确的说明这个行为」。据此：保留第 3 版的 BSS 订阅 create 设计、全部占位符（测试账号、RAM 身份、实例/资源组 ID、测试 profile 与私有配置路径一律占位符）与**整个 acr.instance 资源（含 PR #149 已合入的只读 list/get）撤出自动化 E2E** 的决定（复审补充未被撤销）；新增 delete 设计，走 BSS `RefundInstance` 通用退订 API，并已用 e2e 测试账号以虚构实例 ID 实测可达（见「生命周期与命令面边界」探针结论）；RefundInstance 的产品支持/工单申请/直销限制/不可恢复等行为在 delete 章节与后续资源参考页中明确说明。本轮仅修订设计，新版设计卡经人工批准后才继续开发；create/delete 均属付费/计费影响操作，永不进入自动化 live E2E。

## 产品与资源身份

- CLI 产品名 `acr`，`api_product: cr`，API 版本 `2018-12-01`，RPC 风格（官方 API 概览与元数据一致）。list/get 使用 cr。
- create/delete 使用 BSS 售卖 OpenAPI：`api_product: bssopenapi`，API 版本 `2017-12-14`，RPC 风格。固定元数据锁 aliyun-openapi-meta@`77bb12a9a78a6620000924a9af5c5a5235f28c19` 已含 `bssopenapi/2017-12-14`（94 操作，含 CreateInstance/RefundInstance），本地 `make metadata-prepare` 离线核验。
- 接入点：cr 为地域化 `cr.<region>.aliyuncs.com`（元数据 `location_service_code: acr`，无全局接入点）；bssopenapi 按元数据 regional_endpoints，中国站地域 → `business.aliyuncs.com`，国际站地域 → `business.ap-southeast-1.aliyuncs.com`。`kind: regional`；实例地域由用户配置地域决定，`ListInstance`/`GetInstance` 均无 `RegionId` 请求参数。
- `identity.field: id`，前缀 `cri-`；`output_root` one=`instance`、many=`instances`。
- 命令形态：`ecctl acr instance list`、`ecctl acr instance get <cri-id>`、`ecctl acr instance create --name <name> [...]`、`ecctl acr instance delete <cri-id> [...]`。
- `expose_default_resource` 评估结论：不适用（同第 1 版）。当前加载器要求默认资源 `resource == product` 才能直达产品级命令，而本资源 canonical ID 由父项固定为 `acr.instance`，且同产品还有 `acr.namespace`、`acr.repository` 兄弟资源；不提供 `ecctl acr list/get` 捷径，不修改共享加载器。
- 元数据依据：固定锁已含 `cr/2018-12-01`（119 操作）与 `bssopenapi/2017-12-14`（94 操作），与 OpenAPI Explorer `api-docs.json` 逐项一致。

## 生命周期与命令面边界

- `cr/2018-12-01` 的 119 个操作中没有 `CreateInstance`/`DeleteInstance`（本地元数据与 Explorer 双重核对）。
- 企业版实例通过 BSS 售卖 [CreateInstance](https://help.aliyun.com/zh/acr/developer-reference/createinstance-1) 购买（`ProductCode=acr`、`SubscriptionType=Subscription` 预付费、自动支付、`Period` 按月）。本轮实现 create，契约见下文。
- **delete 本轮实现，走 BSS [RefundInstance](https://help.aliyun.com/zh/user-center/developer-reference/api-bssopenapi-2017-12-14-refundinstance) 通用退订 API**（维护者 2026-11-30 设计卡回复明确指示）。契约与行为边界：
  - RefundInstance 是 BSS 通用退订 API，官方接口说明：退订只退还实付金额的部分，已使用的代金券不退还；资源一经退订无法恢复；**该接口仅支持直销客户调用，分销客户无法使用**；「如果调用后错误码提示产品不支持，可提交工单申请云产品允许开通此功能」，即产品支持不保证，官方文档未列出 `acr` 为已支持产品。这些行为必须在资源文档（本设计与网站参考页）中明确说明。
  - **测试账号可达性实测（2026-11-30，本机 ARUN，STS pin 确证 `<test-account-id>` / RAMUser `<test-ram-user-id>`）**：以虚构实例 ID（不存在、非共享前置实例）+ `ProductCode=acr` + `ProductType=acr_ee_public_cn` + `ImmediatelyRelease=1` 调用中国站接入点 `business.aliyuncs.com`，返回 HTTP 400 `ResourceNotExists`（"The specific resource is not exists."，RequestId 01A22A40-CB81-5EFF-8335-674841852464）——请求已通过 API 适用性/授权校验到达实例查找层，**未出现 `NotApplicable`/`NotAuthorized` 等产品支持限制**，测试账号当前可调用，无需工单。空 `ProductType` 返回 HTTP 400 `InvalidParameter`（RequestId 01A22A41-049C-512D-BCD8-408AD4C9C126），故 acr 退订必须传站点 `ProductType`，官方「无特殊说明传入空字符串」的通用指引不适用于 acr。探针零资源影响：仅使用虚构 ID，未触碰任何真实实例，零付费。证据：本机 `~/.local/state/ecctl-147-instance-plan-r2/`（sts-identity.json、probe1/2/3 命令与响应）。
  - **探针边界**：可达性实测仅证明 API 对测试账号/产品组合开放并到达实例查找，不证明真实付费实例的退订成功全路径（须付费新购实例才能实证，本轮不自动化执行）。如未来真实调用遇到产品支持限制（如 `NotApplicable`），维护者已承诺提交工单申请云产品开通；该限制与工单路径须写入资源文档。
  - ACR 官方[退款说明](https://help.aliyun.com/zh/acr/product-overview/refund-policy)：包年包月实例可在「费用与成本 → 订单管理 → 退订管理」控制台自助退订；确认退订后实例停止计费并立即删除，对应 OSS 存储默认不删除。控制台自助退订作为人工备选路径单独记录，不作为自动化清理依据。
  - BSS [ReleaseInstance](https://help.aliyun.com/zh/user-center/developer-reference/api-bssopenapi-2017-12-14-releaseinstance)：官方文档明确「本接口仅提供虚商伙伴使用，用于主动释放终端用户账下实例」「非指定虚商伙伴调用此接口，会被校验拦截」；测试账号非虚商伙伴，不适用。
  - BSS `ReleaseExpiredPrepaidInstance`（固定元数据锁内核验）：语义为「主动释放已到期停机的预付费实例」，仅覆盖已到期停机实例，不能作为新购实例的主动清理路径。
  - 先例对照：`docs/design/cli-design-rules.md` 登记的 `lingjun vcc delete → RefundVcc` 转译（delete_to_absent + list 探针 absent 等待）为本轮 delete 的建模先例；ACR 的依据是维护者明确指示 + 测试账号实测可达，而非官方 acr 支持文档，故产品支持风险须显式文档化（见上）。
  - E2E 边界：维护者「实例设计复审补充」的整个资源撤出自动化 E2E 指示未被撤销，本轮继续有效（见「自动化 E2E 撤出与覆盖登记」）；delete 的加入不恢复任何自动化 live E2E。恢复自动化 E2E（含付费 create+delete 生命周期）须经新一轮设计批准与明确预算授权。
- 本版本没有实例属性修改 API，不实现 update；`ChangeResourceGroup` 属资源组治理，本期不纳入。
- 个人版实例使用 `2016-06-07` ROA API，不在固定元数据锁内，不在本期范围。`ListInstance`/`GetInstance` 是企业版实例契约：`InstanceSpecification` 在固定元数据中仅 `Enterprise_Basic`/`Enterprise_Standard`/`Enterprise_Advanced` 枚举。
- 规格边界：ACR CreateInstance 官方文档的 `InstanceType` 取值含 `Economy`（经济版）/`Basic`/`Standard`/`Advanced`。本期 create 仅纳入 `Basic`/`Standard`/`Advanced`：固定元数据的 GetInstance 回读契约未枚举经济版规格，且无经济版实例可供回读实证；`Economy` 留待后续版本在有回读证据后补充。

## `ecctl acr instance create --name <name>`

调用 API：

- [CreateInstance（ACR 售卖）](https://help.aliyun.com/zh/acr/developer-reference/createinstance-1) / [CreateInstance（BSS OpenAPI）](https://help.aliyun.com/zh/user-center/developer-reference/api-bssopenapi-2017-12-14-createinstance)：`bssopenapi/2017-12-14`，RPC，HTTPS，创建新购实例订单并**自动支付**。
- 回读：`cr/2018-12-01` [GetInstance](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getinstance)（等待 RUNNING）。

命令形态与输入：

```
ecctl acr instance create --name <name> [--spec basic|standard|advanced]
    [--period <月数>] [--site cn|intl]
    [--renewal-status manual|auto] [--renew-period <月数>]
    [--default-oss-bucket true|false] [--instance-storage-name <bucket>]
    [--no-wait] [--timeout <duration>] [--idempotency-key <key>]
```

- `--name`（必填）→ `Parameter InstanceName`。官方规则：3~30 个字符，小写字母、数字、分隔符（不能在首位或末位）；非法规则由 API 报错透传。
- `--spec`（默认 `basic`）→ `Parameter InstanceType`：`basic→Basic`、`standard→Standard`、`advanced→Advanced`。`Economy` 本期不纳入（见边界）。
- 实例地域 → `Parameter Region`：取用户配置地域（`$context.region`），与 list/get 的地域语义一致；开服地域以官方「开服地域」文档为准，不支持地域由 API 报错透传。
- `--site`（默认 `cn`）→ `ProductType`：`cn→acr_ee_public_cn`（中国站）、`intl→acr_ee_public_intl`（国际站，官方英文文档明确）。站点同时决定 BSS 接入点：`cn→business.aliyuncs.com`、`intl→business.ap-southeast-1.aliyuncs.com`，与实例地域解耦（中国站账号在国际地域创建实例仍走中国站接入点）。
- `--period`（默认 `1`）→ `Period`，单位月；订阅新购必填（本命令固定订阅，恒发送）。按年付费产品需 12 的整数倍，由 API 校验透传。
- `--renewal-status`（默认 `manual`）→ `RenewalStatus`：`manual→ManualRenewal`、`auto→AutoRenewal`。
- `--renew-period` → `RenewPeriod`，单位月；**条件必填**：`--renewal-status auto` 时必须提供且大于 0（spec `require_when` 建模，客户端先校验）。
- `--default-oss-bucket`（默认 `true`）→ `Parameter DefaultOssBucket`（`true`/`false`）。
- `--instance-storage-name` → `Parameter InstanceStorageName`；**条件必填**：`--default-oss-bucket false` 时必须提供（`require_when` 建模）。
- `--idempotency-key` → `ClientToken`：复用引擎现有幂等机制（`idempotency.field: ClientToken`，固定前缀），服务端对相同 ClientToken 直接返回上次结果，避免重复下单重复扣费。
- `--no-wait`：下单成功后立即返回 `id`/`order_id`，不声称实例就绪；默认等待 RUNNING。
- 固定请求参数：`ProductCode=acr`、`SubscriptionType=Subscription`。`Parameter.N.Code/Value` 按官方 N=1..n 组装（InstanceType/InstanceName/Region/DefaultOssBucket[/InstanceStorageName]），复用引擎现有 repeatList 请求映射（同 ecs Tag.N 先例），不新增 Go 行为 hook。
- 本期不建模的可选售卖参数：`image_scanner`（扫描引擎）、`NamespaceQuota`/`RepoQuota`/`vpc_num`（额外配额）——均为 additive 扩展，留待后续；`PricingCycle` 官方仅限部分 ddos 产品类型，不适用于 acr，不建模。

响应与回读：

- CreateInstance 响应：`Code`（`Success`）、`Success`（bool）、`Message`、`RequestId`、`Data.InstanceId`（`cri-` 前缀）、`Data.OrderId`。输出 `id` ← `Data.InstanceId`、`order_id` ← `Data.OrderId`。
- 默认等待：以 `Data.InstanceId` 调 GetInstance 轮询（建议 interval 5s、timeout 600s，可 `--timeout` 覆盖），`RUNNING` 成功；`PENDING`/`STARTING` 为 pending；`INIT_ERROR` 为失败终态。等待成功后按 get 字段映射输出实例详情（id/name/status/spec/resource_group/tags/create_time/modified_time）。
- `--no-wait` 输出仅 `id`/`order_id`（下单受理凭证），不输出未回读的状态。

权限与计费前提：

- RAM 权限点：`bss:ModifyInstance`（CreateInstance 的官方授权 Action，访问级别 create，全部资源，条件关键字 `bssapi:ProductCode`/`bssapi:ProductType`）；默认等待回读另需 `cr:GetInstance`。
- **付费操作**：创建即生成订单并自动支付（包年包月预付费），无免费额度；命令 help 与文档必须显著提示计费。账户余额/信用不足等下单失败由 BSS 业务码透传。
- 错误默认透传：BSS HTTP-200 业务码错误（`Success=false`/`Code!=Success`）与 HTTP 错误均保留原始 code/message/request_id，走引擎通用错误归类，不新增 ACR/BSS 专属转译 hook。

## `ecctl acr instance delete <cri-id>`

调用 API：

- [RefundInstance（BSS OpenAPI）](https://help.aliyun.com/zh/user-center/developer-reference/api-bssopenapi-2017-12-14-refundinstance)：`bssopenapi/2017-12-14`，RPC，HTTPS，退订不再需要的实例（生成退款订单）。
- 回读：`cr/2018-12-01` [ListInstance](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listinstance)（等待实例从列表消失）。

命令形态与输入：

```
ecctl acr instance delete <cri-id> [--site cn|intl]
    [--no-wait] [--timeout <duration>] [--idempotency-key <key>]
```

- `<cri-id>`（必填，positional）→ `InstanceId`。单 ID 删除，与 `lingjun vcc delete` 同形态；不做批量。
- `--site`（默认 `cn`）→ `ProductType`：`cn→acr_ee_public_cn`、`intl→acr_ee_public_intl`，与 create 的站点语义一致；站点同时决定 BSS 接入点（`cn→business.aliyuncs.com`、`intl→business.ap-southeast-1.aliyuncs.com`）。**实测空 `ProductType` 返回 `InvalidParameter`，故恒发送站点值**，不采用官方「空字符串」通用指引。
- 固定请求参数：`ProductCode=acr`、`ImmediatelyRelease=1`（立即释放；ACR 退订即立即删除实例，对应 OSS 存储默认保留不删除）。不暴露 `ImmediatelyRelease=0`（先停机仅部分商品支持，ACR 无支持证据）。
- `--idempotency-key` → `ClientToken`：复用引擎现有幂等机制（同 create），服务端对相同 ClientToken 返回第一次结果，避免重复退订订单。
- `--no-wait`：退订订单受理后立即返回 `id`/`order_id`，不声称实例已删除；默认等待列表确认消失。
- `--timeout`：覆盖等待超时（默认 300s）。

响应与回读：

- RefundInstance 响应：`Code`（`Success`）、`Success`（bool）、`Message`、`RequestId`、`Data.OrderId`（退订成功返回退款订单 id）、`Data.HostId`（执行站点）。输出 `id` ← 请求 `InstanceId`、`order_id` ← `Data.OrderId`。
- 默认等待：waiter `deleted_after_delete`，`probe: list`（ListInstance）、`target: absent`、interval 5s、timeout 300s，按 id 匹配直至实例不在列表 → deleted 终态；输出 `deleted: true` 与 `id`/`order_id`（符合 specs delete emit 契约）。`--no-wait` 输出 `deletion_requested: true` 与 `id`/`order_id`。
- **选择 list 探针而非 get 探针的原因**：cr `GetInstance` 的 HTTP-200 缺实例业务码（如 `INSTANCE_NOT_EXIST`）当前归一 `CloudAPIError`（已知非阻塞发现 IR147-F1，独立跟进），get 探针的 absent 判定依赖 NotFound 归类会不可靠；list 探针按 id 缺失判定，不依赖该归类，且与 `lingjun vcc delete → RefundVcc` 先例一致。本轮不扩大范围修复 IR147-F1。

权限与计费前提：

- RAM 权限点：**`bss:RefundBatchRemainRefund`**（RefundInstance 官方授权表核实，操作名≠授权项；访问级别 update，全部资源，必选）；默认等待回读另需 `cr:ListInstance`。
- **计费影响/不可恢复操作**：退订生成退款订单，只退还实付金额部分，已使用代金券不退还；资源一经退订无法恢复。命令 help 与文档必须显著提示。退订金额/配额类失败（`NoRestValueError`/`ExceedRefundQuotaError` 等）由 BSS 错误码透传。
- 直销限制：RefundInstance 仅支持直销客户调用，分销客户无法使用；文档须说明。

错误语义：

- HTTP 400 `ResourceNotExists`（"The specific resource is not exists."）：实例不存在或已退订/释放，走引擎现有通用 NotFound 归类（exit 4，消息含 "not exist" 命中现有 `isCloudNotFound` 路径），不新增专属 hook。
- `NotApplicable`（API 对用户不适用，含产品支持限制）/`NotAuthorized`（未授权）：原始 code/message/request_id 透传；资源文档指引「产品支持限制由维护者提交工单申请开通」。
- 其余官方错误码（`ResourceStatusError`/`InvalidOwner`/`InvalidParameter`/`MissingParameter`/`BindMirrorInstanceError`/`ExceedRefundQuotaError`/`ExistUnPaidOrderError`/`ExistRefundingOrderError`/`NoRestValueError`）与 HTTP-200 业务码错误均保留原始 code/message/request_id 透传，走引擎通用错误归类。

## `ecctl acr instance get <cri-id>`

调用 API：

- [GetInstance](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getinstance)：查询单个企业版实例信息。

契约：

- 请求参数仅 `InstanceId`（query，string，必填），由位置参数 `<cri-id>` 提供。
- RAM 权限点 `cr:GetInstance`（get），资源 `acs:cr:{#regionId}:{#accountId}:instance/{#InstanceId}`；只读，无计费影响。
- 响应字段映射（snake_case 输出，空白字段按规则省略）：

| 输出字段 | API 字段 | 说明 |
| --- | --- | --- |
| `id` | `InstanceId` | `cri-` 前缀 |
| `name` | `InstanceName` | 实例名 |
| `status` | `InstanceStatus` | 原值透传，见下 |
| `spec` | `InstanceSpecification` | `Enterprise_Basic`/`Enterprise_Standard`/`Enterprise_Advanced` |
| `resource_group` | `ResourceGroupId` | 资源组 ID |
| `tags` | `Tags` | `TagKey/TagValue` 数组经现有全局 tags 字段映射器归一为 map |
| `create_time` | `CreateTime` | UNIX 毫秒时间戳，原值透传（本 API 为 integer） |
| `modified_time` | `ModifiedTime` | UNIX 毫秒时间戳，原值透传（本 API 为 integer） |
| `instance_issue` | `InstanceIssue` | 实例问题（如 `OSS_TOO_MANY_BUCKETS`），空则省略 |

注意事项：

- `status` 原值透传大写枚举：`PENDING`/`INIT_ERROR`/`STARTING`/`RUNNING`/`STOPPING`/`STOPPED`/`DELETING`/`DELETED`；get 不等待、不过滤状态。
- `GetInstance` 响应不含 `RegionId`（与 `ListInstance` 不同），get 输出不含 `region` 字段。
- 错误默认透传：原始 code/message/request_id 保留在 `actions[]`。显式请求 ID 且实例不存在时走引擎现有通用 NotFound 归类（exit 4），不新增 ACR 专属 hook。已知非阻塞发现 IR147-F1（cr HTTP-200 业务码错误归一 CloudAPIError exit 2）按已记录跟进，不在本轮扩大范围。
- 默认路径只调用 `GetInstance`；`--with-usage`/`--with-endpoint` 本期不实现。

## `ecctl acr instance list`

调用 API：

- [ListInstance](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listinstance)：查询企业版实例列表。

契约（与已合入实现一致，本轮不变）：

- 请求参数全部可选：`PageNo`（int）、`PageSize`（int）、`InstanceStatus`（string 枚举）、`ResourceGroupId`（string）、`InstanceName`（string，官方已标 deprecated，不建模）。`--page`/`--limit` 映射 page 分页，`status`/`resource_group` 走 `--filter`。
- RAM 权限点 `cr:ListInstance`（list），资源 `acs:cr:{#regionId}:{#accountId}:instance/*`；只读，无计费影响。
- 响应映射：`Instances[]` → `instances[]`；`TotalCount` → 顶层 `total`；分页输出 `pagination.page`，有下一页时 `pagination.next_page`。
- 列表项字段：`id`/`name`/`status`/`spec`/`region`（`RegionId`）/`resource_group`/`tags`/`create_time`/`modified_time`/`instance_issue`。`CreateTime`/`ModifiedTime` 在本 API 为字符串型毫秒时间戳，原值透传。
- 空列表是合法结果。

## 嵌套资源 `instance custom-domain`

自定义域名作为 `instance` 的嵌套子资源交付（#237，规范资源 ID `acr.instance.custom-domain`），完整设计见 [docs/design/acr/instance-custom-domain.md](./instance-custom-domain.md)。三元自然键 `(InstanceId, ModuleName, Domain)` 定位，无云生成 ID；命令面 `ecctl acr instance custom-domain create/get/update/delete`，无 list（固定元数据锁无枚举 API）。以下按操作登记其 API 契约，细节以该设计卡为准。

## `ecctl acr instance custom-domain create`

调用 API：

- [CreateInstanceCustomizedDomain](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createinstancecustomizeddomain)：为实例模块绑定自定义域名与 SSL 证书。
- [GetInstanceCustomizedDomain](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getinstancecustomizeddomain)：创建成功后回读绑定视图。

## `ecctl acr instance custom-domain update`

调用 API：

- [UpdateInstanceCustomizedDomain](https://api.aliyun.com/api/cr/2018-12-01/UpdateInstanceCustomizedDomain)：重绑证书（仅 CertId/CertRegionId 可变，Domain/ModuleName 为身份键）。
- [GetInstanceCustomizedDomain](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getinstancecustomizeddomain)：回读更新后的绑定视图。

## `ecctl acr instance custom-domain delete`

调用 API：

- [DeleteInstanceCustomizedDomain](https://api.aliyun.com/api/cr/2018-12-01/DeleteInstanceCustomizedDomain)：解除域名绑定，不级联删除证书/DNS/实例。

## `ecctl acr instance custom-domain get`

调用 API：

- [GetInstanceCustomizedDomain](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getinstancecustomizeddomain)：按三元键查询绑定；不存在归一 NotFound（exit 4）。

## 暂不进入主命令面的 API

- `GetInstanceUsage`、`GetInstanceEndpoint`/`ListInstanceEndpoint`/`GetInstanceVpcEndpoint`：后续 `get --with-usage`/`--with-endpoint` 扩展。
- `GetInstanceCount`、`ListInstanceRegion`：统计/元数据查询。
- `ChangeResourceGroup`：资源组归属变更，后续可评估为 `update --resource-group`。
- BSS `InquiryPriceRefundInstance`（退订询价）：后续 delete 前置询价扩展，本期不建模；`ReleaseInstance`（虚商伙伴专用）、`ReleaseExpiredPrepaidInstance`（仅限已到期停机实例）不适用本资源主动清理，不建模；`QueryAvailableInstances`/`GetSubscriptionPrice`（售卖查询/询价）本期不纳入。
- 实例接入点 ACL、VPC 联动等写 API：不在本期范围。自定义域名写 API 已作为嵌套资源 `instance custom-domain` 交付（#237，见上文与 docs/design/acr/instance-custom-domain.md）。
- 废弃参数：`ListInstance.InstanceName`（不建模过滤）。

## 兼容性

- 纯新增：在已合入的 `specs/acr/instance.yaml` 上新增 create/delete 操作与对应 probe/binding/waiter，list/get 行为与输出零变化，CLI 能力面不变；其已合入的自动化用例按维护者指示撤出（见「自动化 E2E 撤出与覆盖登记」）。无破坏性变更。
- **共享 spec 机制扩展（additive）**：现有引擎每个资源绑定单一 `api_product`，无法表达「同一资源内 create/delete 走 bssopenapi、list/get 走 cr」。本轮为 spec schema 增加可选的 probe 级 `api_product` 与 `endpoint_region` 字段：缺省时行为与现状完全一致；声明时引擎按现有 caller 工厂以同一 profile/配置/凭证 pin 构建对应产品 caller，`endpoint_region` 仅固定接入点解析地域（不影响 `$context.region` 与实例 Region 参数）。现有全部 specs 不使用新字段，行为零变化；`make generate` 提交再生成 catalog。拒绝的替代方案：Go hook 内自建 BSS caller（绕过统一凭证/配置安全面，违反 specs 优先约定）。
- 共享面：`pkg/spec` loader、`pkg/engine` caller 解析、`pkg/spec/catalog_generated.go`、`e2e/coverage.yaml` 与 e2e 覆盖工具（exclusions 机制，见下节）。兄弟子项合并顺序 instance→namespace→repository；instance 只读部分已合入 main，本轮从最新 `origin/main`（`8454f24`）实施，仅增量修改本资源相关文件与上述 additive 共享扩展，避免重复修改已交付子项的共享文件。
- E2E 撤出兼容性：注册表移除 acr.instance 条目（而非降级为 offline），基线 19 条 offline 记录逐字不变，delta 门禁无新增 offline/invalid；CI 与 `make review-e2e` 的调用参数不变，能力面门禁按 exclusions 列表豁免。
- schema 自省新增 `acr.instance create`/`acr.instance delete`；drift 检查需登记 bssopenapi CreateInstance/RefundInstance 新绑定。

## 自动化 E2E 撤出与覆盖登记

批准来源：维护者 2026-11-30「实例设计复审补充」（工作项 6cc8501f 描述，优先于最初分派范围）与本设计卡的人工批准。维护者同日设计卡回复新增 delete（RefundInstance），但未撤销撤出指示，本轮撤出范围不变。撤出动作在设计批准后的实施轮执行，本轮仅修订设计。

撤出清单（相对当前 main `8454f24`）：

1. 删除 `e2e/cases/acr/instance-lifecycle.yaml`（PR #149 合入的只读用例）。
2. `e2e/coverage.yaml` 移除 acr.instance 的 get/list 条目，经 `registry init` 刷新 summary：315 operations / missing_cases 2 / passed 294 / not_passed 19；create/delete 实现后为 317 / 4 / 294 / 19。被排除操作无注册表条目、计入 missing_cases，exclusions 列表是权威记录。
3. `e2e/e2e.yaml`：移除 instance 只读用例注释块，保留 `acr.instance` 前置 bundle 供兄弟资源使用的说明。
4. `e2e/OPERATION_COVERAGE.md`：登记 exclusions 机制与 acr.instance 例外（原因与批准来源）。
5. 根 `AGENTS.md`「E2E Surface and Cleanup Gates」追加一句：维护者批准的资源级 E2E 排除登记在 `e2e/coverage.yaml` 的 `exclusions` 列表（含原因与批准来源）；被排除资源无注册表操作条目、无自动化用例，能力面门禁按该列表豁免。
6. 私有 `e2e.local.yaml`（gitignored）：保留 cn-beijing profile 与 `acr.instance` lookup bundle，供 namespace/repository 兄弟用例使用；共享实例本身仍严禁删除或变配。

覆盖登记机制（additive e2e 共享工具扩展）：

- `e2e/coverage.yaml` 新增可选顶层 `exclusions` 列表（registry v3 additive 可选字段；strict decode KnownFields 接受新字段，工具与注册表同 commit 提交）：

```yaml
exclusions:
  - resource: acr/instance
    reason: create/delete 均为付费/计费影响操作且退订不可恢复；维护者 2026-11-30 指示整个资源撤出自动化 E2E（delete 经 RefundInstance 实现后该指示未被撤销）
    approval: 工作项 6cc8501f 维护者 2026-11-30 实例设计复审补充与本资源设计人工批准
```

- 语义：资源级排除覆盖该资源当前与未来全部操作；被排除资源不得有注册表操作条目，也不得以该资源为主资源（`resource:`）的自动化用例；跨资源依赖步骤（如兄弟用例读取前置实例）仍合法。
- `coverage` gap 命令：新增可选 `--registry`；读取 exclusions 后从声明能力集合中扣除，操作 gap 与资源 gap 同时豁免；`e2e/Makefile` 的 `lint`、`coverage-resources`、`coverage-operations` 传 `--registry coverage.yaml`。
- `lint cases`：被排除资源仍是合法命令资源（资源声明检查放行）；拒绝主资源为被排除资源的用例。
- `registry check`：校验 exclusions 条目（resource 存在于 specs、reason/approval 非空、不重复）；拒绝被排除资源的操作条目；`covered_missing_entry` 与 `--fail-on-not-live` 跳过被排除能力。
- `registry init`：保留既有 exclusions；生成条目时跳过被排除能力；存在主用例覆盖被排除资源时拒绝。
- CI（`.github/workflows/ci.yml`）与 `make review-e2e` 的 `lint cases`/`registry check` 调用不变：exclusions 从注册表文件自身读取。
- 安全性：重新加入 acr.instance 用例或注册表条目会使 lint/check 失败；恢复自动化 E2E 须经新一轮设计批准显式移除排除。
- 单测：exclusions 校验正负向、gap 豁免、init 保留与跳过、兄弟跨资源步骤、重新引入拒绝、summary 算术。

## 验证与清理

离线验证：

- `make metadata-prepare`、`make generate`（提交生成物）、`make test`、`make lint`；spec 变更通过 drift 检查。
- 单测覆盖（`--lang en`）：create 请求映射（ProductCode/SubscriptionType/ProductType 站点分支、Parameter.N 组装、Period/RenewalStatus/RenewPeriod 与 DefaultOssBucket/InstanceStorageName 条件必填）、ClientToken 幂等、响应提取（Data.InstanceId/OrderId）、`--no-wait`、waiter 状态迁移（RUNNING/INIT_ERROR/PENDING）、BSS 业务码错误透传；delete 请求映射（ProductCode=acr/ImmediatelyRelease=1/ProductType 站点分支恒发送）、ClientToken 幂等、响应提取（Data.OrderId）、`deleted: true` emit 契约、`--no-wait`、list 探针 absent 等待（含实例仍在列表的 pending 与消失终态）、`ResourceNotExists` → NotFound（exit 4）、`NotApplicable`/`NotAuthorized` 及其余 BSS 错误码透传；probe 级 api_product/endpoint_region 扩展的缺省兼容性与 caller 选择。
- e2e 工具单测与离线门禁：exclusions 机制单测（见上节）；`make -C e2e lint`、`make -C e2e validate`/`validate-full`、public+full 双面 `registry check` 全绿；基线 19 条 offline 记录逐字不变，无新增 offline/invalid。

自动化 live E2E：无（整个资源）。

- **整个 acr.instance 资源不支持自动化 E2E**：list/get 已合入用例与注册表 live-pass 记录按维护者复审补充撤出（见「自动化 E2E 撤出与覆盖登记」）；create 创建即付费（包年包月自动支付），delete 退订不可恢复且退款金额受退订规则约束，两者永不进入自动化 live E2E。本轮唯一 live 动作为 issue_plan 阶段经维护者指示的 RefundInstance 可达性探针（虚构实例 ID，零资源影响、零付费）。零预算消耗、零新增付费资源、零清理。
- delta 门禁以注册表条目为准：撤出仅移除条目，不新增 offline/invalid；与 AGENTS.md「离线审查覆盖整个能力面」的张力经维护者批准的 exclusions 登记解决（批准来源记录于 `exclusions[].approval` 与本设计）。
- 前置声明（供兄弟资源用例）：namespace/repository 用例在忽略的 `e2e.local.yaml` 声明 cn-beijing 地域 profile，`prerequisites` 声明 `acr.instance`（mode=lookup，`instance_id: <test-instance-id>`，RUNNING/Enterprise_Basic）。不 teardown；**严禁删除或变配该共享实例**。
- 执行端（兄弟用例与未来人工验证）：本机 ARUN，身份 `<test-profile>`（External credential_process，`ECCTL_ALIYUN_CONFIG_PATH=<private-aliyun-config-path>`，pin AccountId `<test-account-id>` / RAMUser `<test-ram-user-id>`）。真实值仅存在于本机私有配置与执行证据，不进入仓库文档。
- 清理：无（不执行任何自动化 live）。如未来人工验证 create/delete 生命周期，计费与退订金额须人工确认；清理优先走 `ecctl acr instance delete`（RefundInstance，ImmediatelyRelease=1），失败时备选「费用与成本 → 订单管理 → 退订管理」控制台自助退订（立即删除实例，OSS 存储默认保留），并人工确认清理完成。控制台退订仅是人工备选路径，不作为自动化清理依据。

## 待核实契约的结论

- ListInstance 是否含个人版实例：不含（文档字段语义与父项只读实测一致）。
- GetInstance 对 PENDING 实例的返回：状态枚举包含 `PENDING`，get 按契约透传状态、不做状态门禁。
- `--with-usage`/`--with-endpoint`：本期不纳入。
- 站点/版本：中国站 `acr_ee_public_cn`、国际站 `acr_ee_public_intl`（官方英文文档）；InstanceType 本期 Basic/Standard/Advanced，Economy 无回读证据暂不纳入。
- 删除 API：按维护者 2026-11-30 设计卡回复采用 BSS RefundInstance 通用退订 API。测试账号实测可达（虚构 ID → HTTP 400 ResourceNotExists，无 NotApplicable/NotAuthorized 产品支持限制，无需工单）；空 ProductType → InvalidParameter，acr 必须传站点 ProductType（cn→acr_ee_public_cn / intl→acr_ee_public_intl）。官方授权项为 `bss:RefundBatchRemainRefund`（操作名≠授权项，官方授权表核实）。产品支持不保证、仅直销客户、退订不可恢复、只退实付金额等行为已文档化；真实付费实例退订全路径未实测（不自动化），遇产品支持限制由维护者提交工单。ReleaseInstance 虚商伙伴专用、ReleaseExpiredPrepaidInstance 仅限已到期停机实例，均不适用。整个资源撤出自动化 E2E 的指示未被撤销，继续有效。
- 幂等：CreateInstance/RefundInstance `ClientToken` 官方支持，服务端返回上次结果；复用引擎幂等机制。

## 来源

- [ListInstance - 查询实例列表](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listinstance)
- [GetInstance - 查询实例信息](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getinstance)
- [CreateInstance（ACR 售卖，中文站）](https://help.aliyun.com/zh/acr/developer-reference/createinstance-1)
- [CreateInstance（ACR 售卖，国际站英文，ProductType=acr_ee_public_intl）](https://www.alibabacloud.com/help/en/acr/developer-reference/createinstance-1)
- [CreateInstance（BSS OpenAPI）](https://help.aliyun.com/zh/user-center/developer-reference/api-bssopenapi-2017-12-14-createinstance)
- [RefundInstance（BSS OpenAPI，产品支持不保证、仅直销客户、退订不可恢复；授权项 bss:RefundBatchRemainRefund）](https://help.aliyun.com/zh/user-center/developer-reference/api-bssopenapi-2017-12-14-refundinstance)
- [ReleaseInstance（BSS OpenAPI，虚商伙伴专用，非指定调用方被拦截）](https://help.aliyun.com/zh/user-center/developer-reference/api-bssopenapi-2017-12-14-releaseinstance)
- ReleaseExpiredPrepaidInstance（BSS OpenAPI，主动释放已到期停机的预付费实例；固定元数据锁 canonical/bssopenapi/2017-12-14 内核验）
- [容器镜像服务 ACR 包年包月退款说明（控制台自助退订，立即删除）](https://help.aliyun.com/zh/acr/product-overview/refund-policy)
- [API 概览（cr/2018-12-01，RPC）](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-overview)
- [OpenAPI Explorer cr/2018-12-01 api-docs.json](https://api.aliyun.com/meta/v1/products/cr/versions/2018-12-01/api-docs.json)
- 固定元数据锁 aliyun/aliyun-openapi-meta@`77bb12a9a78a6620000924a9af5c5a5235f28c19`（cr/2018-12-01 119 操作、bssopenapi/2017-12-14 94 操作，本地离线核验；2026-11-30 本轮复核 CreateInstance/RefundInstance/ReleaseInstance/ReleaseExpiredPrepaidInstance 参数与站点接入点）。上述官方页面已于 2026-11-30 重新抓取核对。
- RefundInstance 测试账号可达性探针（2026-11-30，本机 ARUN，STS pin 确证）：证据目录 `~/.local/state/ecctl-147-instance-plan-r2/`（sts-identity.json、probe1-refund-fake-id.json、probe2-refund-fake-id-cn-type.json、probe3-refund-fake-id-empty-type.json 及对应命令记录）；关键 RequestId：01A22A40-CB81-5EFF-8335-674841852464（ResourceNotExists）、01A22A41-049C-512D-BCD8-408AD4C9C126（空 ProductType → InvalidParameter）。探针仅用虚构实例 ID，零资源影响、零付费。
