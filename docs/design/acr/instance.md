# acr.instance

资源：容器镜像服务 ACR 企业版实例（list/get 只读 + create 订阅新购 + delete 退订释放，delete 可选 `--delete-option default-oss-bucket` 清理默认 OSS 桶；资源纳入自动化 E2E，运行专属付费生命周期）

优先级：P2

别名：无（`instance` 已是短名；产品名 `acr` 无需别名）

本文件描述 `ecctl acr instance` 的 interface 级命令设计：每个操作命令对应哪些 API，以及范围边界、兼容性、验证与清理。本轮（第 4 版）按维护者 2026-11-30 对第 3 版设计卡的回复修订：「delete 本期还是需要的，使用 BSS RefundInstance 的通用退订 API，先实际看看 e2e 的测试账号能调通，如果遇到限制，我去提供工单申请，但是资源文档中需要明确的说明这个行为」。据此：保留第 3 版的 BSS 订阅 create 设计、全部占位符（测试账号、RAM 身份、实例/资源组 ID、测试 profile 与私有配置路径一律占位符）与**整个 acr.instance 资源（含 PR #149 已合入的只读 list/get）撤出自动化 E2E** 的决定（复审补充未被撤销）；新增 delete 设计，走 BSS `RefundInstance` 通用退订 API，并已用 e2e 测试账号以虚构实例 ID 实测可达（见「生命周期与命令面边界」探针结论）；RefundInstance 的产品支持/工单申请/直销限制/不可恢复等行为在 delete 章节与后续资源参考页中明确说明。本轮仅修订设计，新版设计卡经人工批准后才继续开发；create/delete 均属付费/计费影响操作，永不进入自动化 live E2E。**（本段为第 4 版历史决定；整资源撤出与「永不进入自动化 live E2E」已由维护者 2026-12-14 指示撤销，现行设计见第 7 版与「自动化 E2E 纳入与覆盖登记」。）**

第 5 版（Issue [#254](https://github.com/aliyun/elastic-compute-control-cli/issues/254)）曾提出一次性布尔 `--cleanup-oss`，维护者 2026-12-14 设计评审驳回：「重新设计新增的 --cleanup-oss 参数，先调研其他资源删除残留资源是如何实现的，建议使用 --delete-option(s)，具有扩展性。」第 6 版据此重新设计：为 `delete` 增加可扩展残留资源清理选项 `--delete-option <type>`（可重复，初始枚举 `default-oss-bucket`），省略时行为与第 4 版完全一致（退订释放、OSS 存储默认保留）；指定 `default-oss-bucket` 时在确认默认桶归属且实例已释放后，仅删除空桶（OSS `DeleteBucket` 服务端复核），退订与清理分开报告。先例调研结论见 delete 章节「残留资源清理调研」；选项语义、归属确认、空桶判定与报告契约沿用第 5 版已核验内容。第 4 版的 create/delete/list/get 契约、占位符、整个资源撤出自动化 E2E 的决定全部保留不变。本版新增跨产品 OSS 清理属破坏性高风险扩展，须经新一轮设计人工批准后才开发；不恢复任何自动化 live E2E。归属确认机制与 `--no-wait` 交互语义仍为两个待维护者核定的设计决策（见 delete 章节「`--delete-option`」）。**（第 6 版「保留撤出/不恢复自动化 live E2E」已由第 7 版撤销；`--delete-option` 参数设计保留。）**

第 7 版（本轮）按维护者 2026-12-14 对第 6 版设计卡的回复修订：「资源需要纳入自动化测试流程中，并且指定删除默认的OSS bucket」。据此：(1) **撤销 2026-11-30 的整资源 E2E 撤出决定**，acr.instance 重新纳入自动化 E2E——新增运行专属（run-scoped）付费生命周期用例 `e2e/cases/acr/instance-lifecycle.yaml`，create 新购最便宜规格（basic、1 个月、cn 站点）的运行专属实例，delete 显式 `--delete-option default-oss-bucket` 退订释放并清理默认空桶，断言实例消失与桶 `NoSuchBucket`；移除 `e2e/coverage.yaml` 的 acr/instance exclusions 条目，注册表经 `registry init` 恢复 create/delete/get/list 条目（见「自动化 E2E 纳入与覆盖登记」）。(2) 第 6 版的 `--delete-option` 参数设计、归属确认、空桶判定、分开报告契约全部保留。(3) **OSS 承载修正**：现有 caller 工厂已把产品 `oss` 路由到 `OSSUtilCaller`（`pkg/cli/api.go`、`pkg/aliyun/ossutil_caller.go`，复用统一凭证/身份 pin），清理 hook 复用该既有路由，仅需 additive 扩充 `ossUtilOperations` 元数据（ListObjectVersions/ListMultipartUploads），不再新增 `CallerForProduct`/SDK caller。付费生命周期的预算授权以本设计卡的人工批准为准（每运行至多一个新购实例并在同运行退订，零续费、不触碰共享前置实例）。归属确认机制与 `--no-wait` 交互语义仍为待维护者核定的设计决策。

## 产品与资源身份

- CLI 产品名 `acr`，`api_product: cr`，API 版本 `2018-12-01`，RPC 风格（官方 API 概览与元数据一致）。list/get 使用 cr。
- create/delete 使用 BSS 售卖 OpenAPI：`api_product: bssopenapi`，API 版本 `2017-12-14`，RPC 风格。固定元数据锁 aliyun-openapi-meta@`674230d8a80b7797a10cf5cebce4a5f529796577`（当前 main，第 5/6 版复核）已含 `bssopenapi/2017-12-14`（94 操作，含 CreateInstance/RefundInstance）与 `cr/2018-12-01`（119 操作），本地 `make metadata-prepare` 离线核验，操作数与第 4 版锁 `77bb12a9` 一致。
- `--delete-option default-oss-bucket` 的 OSS 数据面 API（GetBucketInfo/ListObjectsV2/ListObjectVersions/ListMultipartUploads/DeleteBucket）**不在固定元数据锁内**：aliyun-openapi-meta 不含 OSS 数据面产品（仅 OssAdmin/OssAgent/OssSddp 等管控产品，均非桶数据面）。OSS 数据面契约以官方 API 文档（OSS API 版本 `2019-05-17`）为准。**承载复用既有 `ecctl call oss` 路径**：caller 工厂已把产品 `oss` 路由到 `OSSUtilCaller`（适配 aliyun CLI `ossutil api` 子命令，凭证经环境变量传递并强制身份 pin，与现有 `ecctl call oss` 同一运行时依赖），其 `ossUtilOperations` 已含 GetBucketInfo/ListObjects(→list-objects-v2)/DeleteBucket；本轮仅 additive 扩充 ListObjectVersions/ListMultipartUploads 两项元数据，不新增 caller、不自建绕过凭证安全面的客户端。
- 接入点：cr 为地域化 `cr.<region>.aliyuncs.com`（元数据 `location_service_code: acr`，无全局接入点）；bssopenapi 按元数据 regional_endpoints，中国站地域 → `business.aliyuncs.com`，国际站地域 → `business.ap-southeast-1.aliyuncs.com`。`kind: regional`；实例地域由用户配置地域决定，`ListInstance`/`GetInstance` 均无 `RegionId` 请求参数。
- OSS 数据面接入点为地域化 `<bucket>.oss-<region>.aliyuncs.com`（virtual-hosted style）；`--delete-option default-oss-bucket` 的桶地域取用户配置地域（`$context.region`，与实例地域一致），由既有 `OSSUtilCaller` 按解析地域构建（复用统一凭证 acquirer 与身份 pin，同现有 `ecctl call oss` 路径），不沿用 pinned fixture 的 cn-hangzhou/桶名文法限制。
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
  - E2E 边界：维护者 2026-12-14 设计卡回复「资源需要纳入自动化测试流程中，并且指定删除默认的OSS bucket」，撤销 2026-11-30 的整资源撤出指示；acr.instance 以运行专属付费生命周期重新纳入自动化 E2E，delete 显式清理默认空桶（见「自动化 E2E 纳入与覆盖登记」）。预算授权以本设计卡人工批准为准，每运行至多一个新购实例并在同运行退订。
- **`--delete-option default-oss-bucket`（第 6 版重新设计，可选破坏性清理）**：ACR 官方[退款说明](https://help.aliyun.com/zh/acr/product-overview/refund-policy)明确退订后「对应 OSS 存储不会默认删除」；官方[存储说明](https://help.aliyun.com/zh/acr/user-guide/configure-ram-access-control-when-using-a-custom-oss-bucket)明确默认 OSS Bucket 由 ACR 经服务关联角色创建、命名 `<ACR实例ID>-registry`、位于用户自己的账号下，自定义 Bucket 须是创建实例前已存在的桶。本轮为 delete 增加显式 opt-in 的可扩展残留清理选项 `--delete-option`（初始枚举 `default-oss-bucket`），在退订释放后清理该默认空桶；省略时零行为变化。清理以实例已释放为前提，与 `--no-wait` 互斥（见 delete 章节）。该清理路径经运行专属付费实例纳入自动化生命周期 E2E（见「自动化 E2E 纳入与覆盖登记」），严禁触碰共享前置实例。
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
    [--delete-option default-oss-bucket] [--no-wait] [--timeout <duration>] [--idempotency-key <key>]
```

- `<cri-id>`（必填，positional）→ `InstanceId`。单 ID 删除，与 `lingjun vcc delete` 同形态；不做批量。
- `--site`（默认 `cn`）→ `ProductType`：`cn→acr_ee_public_cn`、`intl→acr_ee_public_intl`，与 create 的站点语义一致；站点同时决定 BSS 接入点（`cn→business.aliyuncs.com`、`intl→business.ap-southeast-1.aliyuncs.com`）。**实测空 `ProductType` 返回 `InvalidParameter`，故恒发送站点值**，不采用官方「空字符串」通用指引。
- 固定请求参数：`ProductCode=acr`、`ImmediatelyRelease=1`（立即释放；ACR 退订即立即删除实例，对应 OSS 存储默认保留不删除）。不暴露 `ImmediatelyRelease=0`（先停机仅部分商品支持，ACR 无支持证据）。
- `--idempotency-key` → `ClientToken`：复用引擎现有幂等机制（同 create），服务端对相同 ClientToken 返回第一次结果，避免重复退订订单。
- `--no-wait`：退订订单受理后立即返回 `id`/`order_id`，不声称实例已删除；默认等待列表确认消失。
- `--timeout`：覆盖等待超时（默认 300s）。
- `--delete-option <type>`（第 6 版重新设计；spec control `delete_option`，type string，repeatable，enum `[default-oss-bucket]`，无默认值）：可扩展残留资源清理选项，显式 opt-in，可重复传入。初始值 `default-oss-bucket`：退订释放后尝试清理该实例的默认 OSS 空桶。省略时行为与第 4 版完全一致（OSS 存储保留）。未知取值由逐项 enum 校验在客户端拒绝（exit 1，不调用任何云 API）。**与 `--no-wait` 互斥**（spec `conflicts` 建模，客户端先校验，exit 1）：清理以实例已释放为前提，`--no-wait` 在释放前返回，无法安全清理；拒绝组合而非隐式强制等待，避免静默覆盖用户显式标志。契约见下「`--delete-option`」；先例调研与命名依据见「残留资源清理调研」。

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

### 残留资源清理调研（第 6 版）

按维护者评审要求，先调研现有资源「删除时清理残留/关联资源」的实现：

- **ACK cluster delete（最接近先例，按类型可扩展选项）**：`specs/ack/ack.yaml` 建模 cs `DeleteCluster` 的 `delete_options`（对象数组 JSON/@file 透传）、`retain_all_resources`、`retain_resources`，另有 `--force` control。固定元数据锁 canonical/cs/2015-12-15/DeleteCluster 核验：`delete_options` 为 `[{resource_type, delete_mode}]`，`resource_type ∈ SLB|ALB|SLS_Data|SLS_ControlPlane|PrivateZone`，`delete_mode ∈ delete|retain`；各类型默认行为不同（SLB 默认删除，ALB/SLS_Data/SLS_ControlPlane/PrivateZone 默认保留），按类型显式声明覆盖默认；旧 `keep_slb` 布尔参数官方已废弃，由 `delete_options` 的 `SLB` 取代——官方演进方向即「一次性布尔收敛为按类型可扩展选项」。
- **ACK addon uninstall**：`--force` → `cleanup_cloud_resources=true`（API 仅单一清理开关，粗粒度布尔即可表达）。
- **ACR namespace/repository delete**：`--force` → 服务端级联删除；不加 `--force` 时 CLI 先逐页空检查（两次 API 调用、非原子，风险已文档化）。
- **VPC delete**：`--force` → `ForceDelete=true`，由服务端清理依赖资源。
- **ECS instance/image delete**：`--force` → 强制释放运行中实例 / 强制删除仍被引用的镜像。
- **cli-design-rules 约束**：delete 必须保持 `--force=false` 安全默认，不得隐式解绑或删除依赖资源；标量数组用自然单数可重复 flag（`--a v1 --a v2`），对象数组用 JSON/@file。

结论：ACR 实例残留清理采用 ACK 的「按类型可扩展选项」模式，而非一次性布尔。ACR 当前选项是纯标量 token（无逐项参数），按标量数组规则用自然单数可重复 `--delete-option`；ACK 的复数 `--delete-options` 因其 item 是双字段对象而走 JSON/@file 透传，两者形态不同、各按对应规则表达。未来选项需要逐项参数时，按 ACK 对象数组 JSON/@file 模式 additive 演进。初始枚举仅 `default-oss-bucket`（当前唯一有官方文档与可核验契约的残留类型）；未来新增残留类型以枚举值 + hook 分支扩展，不改 flag 形态。

### `--delete-option`（第 6 版重新设计）

调用 API（OSS 数据面，官方 API 版本 `2019-05-17`，经 `alibabacloud-oss-go-sdk-v2` 承载，统一凭证/身份 pin）：

- [GetBucketInfo](https://help.aliyun.com/zh/oss/developer-reference/getbucketinfo)：回读桶归属证据（`BucketInfo.Bucket.Owner.ID`、`Location`、`CreationDate`）。RAM 授权项 `oss:GetBucketInfo`。
- [ListObjectsV2（GetBucketV2）](https://help.aliyun.com/zh/oss/developer-reference/listobjectsv2)：当前对象判空，`max-keys=1`，`Contents`/`KeyCount` 非空即非空。RAM 授权项 `oss:ListObjects`。
- [ListObjectVersions（GetBucketVersions）](https://help.aliyun.com/zh/oss/developer-reference/listobjectversions)：历史版本与删除标记判空，`max-keys=1`，`Version`/`DeleteMarker` 任一非空即非空。RAM 授权项 `oss:ListObjectVersions`。
- [ListMultipartUploads](https://help.aliyun.com/zh/oss/developer-reference/listmultipartuploads)：未完成分片上传判空，`max-uploads=1`，`Upload` 非空即非空。RAM 授权项 `oss:ListMultipartUploads`。
- [DeleteBucket](https://help.aliyun.com/zh/oss/developer-reference/deletebucket)：删除空桶，**服务端再次校验桶为空**（非空返回 `BucketNotEmpty`）；仅桶拥有者可删除。RAM 授权项 `oss:DeleteBucket`。

执行时序（仅指定 `--delete-option default-oss-bucket` 时）：退订 binding（RefundInstance）→ `deleted_after_delete` list 探针等待实例从列表消失（实例已释放）→ 清理 hook（按请求选项分派）→ 分开报告。清理严格后置于释放等待之后；`--no-wait` 已被 `conflicts` 拒绝，故清理路径恒以实例已释放为前提。

归属确认（保守证据链，全部满足才删除；任一不满足或无法核验 → 保留桶并说明原因，记为 `retained`）：

1. 桶名 == `<instance-id>-registry`（查询线索，由被退订实例 id 推导；官方默认桶命名规则）。
2. `GetBucketInfo` 成功且 `Owner.ID` == 当前凭证 pin 账号（同账号；账号取自统一凭证身份 pin，与退订所用身份一致）。
3. `Location` == `oss-<$context.region>`（同地域；cr 为地域化产品，实例与默认桶均在用户配置地域）。

**自定义桶排除依据（已核验）**：自定义存储须是创建实例前已存在的桶（CreateInstance `InstanceStorageName` 条件必填，官方「已存在的Bucket」），而实例 id 由 CreateInstance 返回、创建时才生成，故自定义桶不可能命名为 `<instance-id>-registry`。因此「桶名匹配 + 同账号 + 同地域」即可在可核验范围内确认该桶为 ACR 默认桶；自定义桶天然不匹配名称线索。

**残留风险（显式披露）**：cr `2018-12-01` 全部 119 操作与 OSS 数据面 API 均不返回「该桶由 ACR 为某实例创建」的显式归属字段（本地元数据 + 官方文档双重核验，cr 无桶/存储查询 API，GetInstance 响应无桶字段）。理论上存在「实例创建后手工创建的同名、同账号、同地域空桶」被误清理的残留风险，由 opt-in + 仅空桶 + 服务端复核三重边界约束（误清理对象必为空桶，无数据损失）。维护者如要求更强归属确认，可增补「退订前 GetInstance 回读 `CreateTime`，要求桶 `CreationDate` ≥ 实例 `CreateTime`」的时间关联校验（provisioning 期创建）；本轮推荐方案不含该前置回读（避免额外 cr 调用与 IR147-F1 缺实例归类纠缠），作为待维护者核定的可选增强。

空桶判定：`ListObjectsV2`/`ListObjectVersions`/`ListMultipartUploads` 各取 `max-keys/max-uploads=1` 探测是否存在对象/历史版本/删除标记/未完成分片上传，任一非空 → 保留桶并提示人工处理（`retained`，原因区分对象/版本/删除标记/分片上传）。三项均空才调用 `DeleteBucket`，由服务端再次校验空桶。

清理结果与报告（退订与清理分开报告，`actions[]` 保留各 OSS 动作原始 code/message/request_id）：

- `cleaned`：`DeleteBucket` 成功；或已确认归属的目标桶返回 `NoSuchBucket`（视为清理完成，幂等）。
- `retained`：归属未确认（名称/账号/地域任一不符或无法核验）、桶非空（对象/版本/删除标记/分片上传）、或服务端 `BucketNotEmpty`。保留桶，输出桶名与原因，提示人工处理。
- `failed`：清理过程中云 API 失败（如 `AccessDenied`、网络错误等），保留桶，输出桶名与失败原因。
- 退款成功但清理 `retained`/`failed` 时，输出仍保留退订 `id`/`order_id`（退款订单号）+ 清理桶名 + 原因，便于单独补清理。

输出字段（additive，仅指定 `--delete-option` 时出现）：`delete_option_results` 数组，每个请求选项一条 —— `option`（选项名）、`status`（`cleaned`/`retained`/`failed`）；`default-oss-bucket` 条目另含 `bucket`（目标桶名）与 `reason`（保留/失败原因，cleaned 时省略）。退订 `id`/`order_id`/`deleted` 契约不变。退出码（待维护者核定）：全部选项 `cleaned`/`retained`（有意安全保留）exit 0；任一选项 `failed`（云 API 失败）exit 2 且保留退订信息。

权限与计费前提：

- 清理所需 RAM 授权项（OSS 官方授权表，操作名≠授权项时以授权表为准）：`oss:GetBucketInfo`、`oss:ListObjects`、`oss:ListObjectVersions`、`oss:ListMultipartUploads`、`oss:DeleteBucket`；退订本身另需 `bss:RefundBatchRemainRefund` 与 `cr:ListInstance`（同第 4 版）。
- 计费：`DeleteBucket` 删除空桶本身不产生对象存储费用变化（桶无对象）；退订计费影响同第 4 版（不可恢复、仅退实付金额）。命令 help 与中文资源文档须说明清理的 RAM 权限、`--no-wait` 互斥、失败/保留后的处理方式（人工补清理路径）。

错误语义：OSS `NoSuchBucket`（已确认归属桶）→ `cleaned`；`BucketNotEmpty` → `retained`（原因：桶非空）；`AccessDenied` 等其余 OSS 错误 → `failed`，原始 code/message/request_id 保留于 `actions[]`。归属核验阶段 `GetBucketInfo` 返回 `NoSuchBucket`（桶不存在）→ `cleaned`（目标桶已不存在，视为清理完成）；`AccessDenied` 等无法核验归属 → `retained`（原因：归属无法核验）。

实现承载（cross-API 派生，AGENTS.md「Go hook 承载 spec 难以表达的派生」）：归属证据链比对、三项判空、条件删除与分类报告由 `specs/acr/instance.go` 的清理 hook 承载（按请求选项分派，`default-oss-bucket` 分支即上述契约）；spec 声明 `delete_option` control（string，repeatable，enum `[default-oss-bucket]`）、`conflicts`、清理 workflow 步骤（`hook: delete_option_cleanup`，`when: has(input.delete_option)`，后置于释放等待）与输出。共享引擎 `validateParamEnum` 当前仅校验标量字符串、跳过 repeatable 的 `[]string` 值：本轮 additive 扩展为对 repeatable 值逐项 enum 校验（现有 specs 无 repeatable+enum 组合，行为零变化），保证未知选项在任何云调用前被客户端拒绝。共享 additive 扩展见「兼容性」。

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
## `ecctl acr instance endpoint update`

调用 API：

- [CreateInstanceEndpointAclPolicy](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createinstanceendpointaclpolicy) / [DeleteInstanceEndpointAclPolicy](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deleteinstanceendpointaclpolicy)：公网入口（EndpointType=Internet）CIDR 白名单增删，`--acl-entry +/-` 按方向合并为批量 `Entries`。
- [CreateInstanceVpcEndpointLinkedVpc](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createinstancevpcendpointlinkedvpc) / [DeleteInstanceVpcEndpointLinkedVpc](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deleteinstancevpcendpointlinkedvpc)：VPC/交换机关联增删，`--linked-vpc +/-` 逐项调用。
- [GetInstanceEndpoint](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getinstanceendpoint) / [GetInstanceVpcEndpoint](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getinstancevpcendpoint)：变更后回读入口属性。

注意事项：位置参数 `endpoint_type`（internet|vpc）分流；公网/VPC 参数隔离用纯 spec `require_when`+`conflicts`。完整契约见子资源设计 [instance-endpoint.md](instance-endpoint.md)。

## `ecctl acr instance endpoint get`

调用 API：

- [GetInstanceEndpoint](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getinstanceendpoint)：internet 入口详情（EndpointType=Internet）。
- [GetInstanceVpcEndpoint](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getinstancevpcendpoint)：vpc 入口详情。

注意事项：位置参数 `endpoint_type`（internet|vpc）分流主详情 API；`inner` 入口无详情 API，get 不接受。完整契约见 [instance-endpoint.md](instance-endpoint.md)。

## `ecctl acr instance endpoint list`

调用 API：

- [ListInstanceEndpoint](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listinstanceendpoint)：列出实例某模块（`--module`，默认 Registry）的网络访问入口。

注意事项：该 API 无分页参数，list 不暴露 `--limit/--page/--next-token`；`inner` 入口仅列表透传。完整契约见 [instance-endpoint.md](instance-endpoint.md)。

## `ecctl acr instance endpoint enable`

调用 API：

- [UpdateInstanceEndpointStatus](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-updateinstanceendpointstatus)：开启公网入口（Enable=true，EndpointType=Internet）。
- [GetInstanceEndpoint](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getinstanceendpoint)：回读确认 Enable=true 且 Status=RUNNING。

注意事项：仅公网入口支持状态开关，隐含作用于 internet，不带 `endpoint_type` 位置参数；waiter 稳态等待 Enable=true 且 Status=RUNNING（默认 300s 超时 / 2s 间隔）。完整契约见 [instance-endpoint.md](instance-endpoint.md)。

## `ecctl acr instance endpoint disable`

调用 API：

- [UpdateInstanceEndpointStatus](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-updateinstanceendpointstatus)：关闭公网入口（Enable=false，EndpointType=Internet）。
- [GetInstanceEndpoint](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getinstanceendpoint)：回读确认 Enable=false 且 Status 缺失。

注意事项：仅公网入口支持状态开关；waiter 稳态等待 Enable=false 且 Status 缺失（默认 300s 超时 / 2s 间隔），`--no-wait`/`--timeout` 控制等待。完整契约见 [instance-endpoint.md](instance-endpoint.md)。

## `ecctl acr instance privatelink-endpoint-service create`

调用 API：

- [CreatePrivateLinkEndpointService](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createprivatelinkendpointservice)：开通实例的终端节点访问控制，创建 PrivateLink 终端节点服务。
- [GetPrivateLinkEndpointService](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getprivatelinkendpointservice)：默认等待 RUNNING 并回读服务视图。

注意事项：嵌套资源 `privatelink-endpoint-service`（别名 `creps`）作为 `instance` 的子命令承载，完整契约见 [instance-privatelink-endpoint-service.md](instance-privatelink-endpoint-service.md)。`--module-name` 默认 `Registry`；`--no-wait` 返回创建时状态。开通免费但占用实例 1 个专有网络访问额度，功能按白名单开放。

## `ecctl acr instance privatelink-endpoint-service delete`

调用 API：

- [ListPrivateLinkEndpoints](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listprivatelinkendpoints)：`--force=false` 时预检无关联终端节点，仅当响应明确证明为空（`TotalCount` 为有效非负整数 0、`Endpoints` 缺失或空数组、`NextToken` 缺失或空串）才放行；其余响应以客户端 `DependencyViolation`（exit 2）拒绝。拒绝文案按互斥条件分流、确有依赖优先：`TotalCount` 为有效正整数或 `Endpoints` 为可解析的非空数组时沿用原文案，无确定依赖证据且无法证空时使用 `ACRPrivateLinkEndpointEmptyUnverified`；两类拒绝均保留 `ListPrivateLinkEndpoints` action 与 `RequestId`。
- [DeletePrivateLinkEndpointService](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deleteprivatelinkendpointservice)：删除终端节点服务。
- [GetPrivateLinkEndpointService](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getprivatelinkendpointservice)：默认等待 absent。

注意事项：`--force` 跳过预检，显式接受服务端删除行为；预检与删除是两次独立调用，存在竞态窗口。该转译登记于 cli-design-rules 第 7 节。

## `ecctl acr instance privatelink-endpoint-service get`

调用 API：

- [GetPrivateLinkEndpointService](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getprivatelinkendpointservice)：获取终端节点服务。

## `ecctl acr instance privatelink-endpoint-service list`

调用 API：

- [ListPrivateLinkEndpointServices](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listprivatelinkendpointservices)：列出实例的终端节点服务（token 分页）。

## 嵌套资源 `instance privatelink-endpoint`

PrivateLink 终端节点连接作为 `instance` 的嵌套子资源交付（#240，规范资源 ID `acr.instance.privatelink-endpoint`），完整设计见 [docs/design/acr/instance-privatelink-endpoint.md](./instance-privatelink-endpoint.md)。三元组 `(InstanceId, ServiceId, EndpointId)` 定位，EndpointId 云生成（`crep-` 前缀）；命令面 `ecctl acr instance privatelink-endpoint create/delete/get/list`，无 update API。依赖含 ACR PrivateLink 接口的元数据批次（#256）与 RUNNING 状态的终端节点服务（#239 接口族，仅作 E2E 前置，不新增命令）。以下按操作登记其 API 契约，细节以该设计卡为准。

## `ecctl acr instance privatelink-endpoint create`

调用 API：

- [CreatePrivateLinkEndpoint](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createprivatelinkendpoint)：在客户端 VPC 创建接口终端节点。InstanceId/ServiceId/SecurityGroupId/VpcId/Zones 全部必填；Zones 为 JSON 对象数组，按设计规则以可重复自然单数 flag 内联 `--zone zone-id=…,vswitch=…`；无 ClientToken 幂等参数。
- [GetPrivateLinkEndpoint](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getprivatelinkendpoint)：创建后轮询至 RUNNING（PENDING/CREATING 为 pending，FAILED 为失败终态；默认 5s 间隔 / 300s 超时，`--timeout` 可覆盖；`--no-wait` 仅返回 id/status）。

## `ecctl acr instance privatelink-endpoint delete`

调用 API：

- [DeletePrivateLinkEndpoint](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deleteprivatelinkendpoint)：异步受理删除（响应仅 Code/Success/RequestId）。
- [GetPrivateLinkEndpoint](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getprivatelinkendpoint)：删除后轮询直至 absent（NotFound 归一 exit 4）。叶子资源无级联子资源、无预检，不提供 `--force`。

## `ecctl acr instance privatelink-endpoint get`

调用 API：

- [GetPrivateLinkEndpoint](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getprivatelinkendpoint)：按三元组查询；输出 id/status/vpc/security_group/service/instance/zones[]（zone_id/vswitch/ip）/owner_user_id/create_time/modify_time。HTTP 200 业务码 absence（预期形如 ENDPOINT_NOT_EXIST）经 per-product caller hook 显式归一 NotFound，真实码以 live 裸调实证为准；HTTP 404 Endpoint.NotFound 走通用归一。

## `ecctl acr instance privatelink-endpoint list`

调用 API：

- [ListPrivateLinkEndpoints](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listprivatelinkendpoints)：InstanceId 必填，ServiceId 可选过滤（`--filter service=<creps-id>`）。仅 token 分页（`--limit` 1~30 默认 30、`--next-token`），输出 `pagination.next_token` 与 `total`；列表项无 security_group/zones。

## 暂不进入主命令面的 API

- `GetInstanceUsage`：后续 `get --with-usage` 扩展。`GetInstanceEndpoint`/`ListInstanceEndpoint`/`GetInstanceVpcEndpoint` 已由子资源 `acr.instance.endpoint` 承载（见 [instance-endpoint.md](instance-endpoint.md)）。
- `GetInstanceCount`、`ListInstanceRegion`：统计/元数据查询。
- `ChangeResourceGroup`：资源组归属变更，后续可评估为 `update --resource-group`。
- BSS `InquiryPriceRefundInstance`（退订询价）：后续 delete 前置询价扩展，本期不建模；`ReleaseInstance`（虚商伙伴专用）、`ReleaseExpiredPrepaidInstance`（仅限已到期停机实例）不适用本资源主动清理，不建模；`QueryAvailableInstances`/`GetSubscriptionPrice`（售卖查询/询价）本期不纳入。
- 实例接入点 ACL、VPC 联动写 API 已由子资源 `acr.instance.endpoint` 承载（见 [instance-endpoint.md](instance-endpoint.md)）；自定义域名写 API 已作为嵌套资源 `instance custom-domain` 交付（#237，见上文与 docs/design/acr/instance-custom-domain.md）；其余写 API 不在本期范围。
- 废弃参数：`ListInstance.InstanceName`（不建模过滤）。

## 兼容性

- 纯新增：在已合入的 `specs/acr/instance.yaml` 上新增 create/delete 操作与对应 probe/binding/waiter，list/get 行为与输出零变化，CLI 能力面不变；自动化用例先按维护者 2026-11-30 指示撤出、再按 2026-12-14 指示以运行专属付费生命周期重新纳入（见「自动化 E2E 纳入与覆盖登记」）。无破坏性变更。
- **第 6 版兼容性（纯增量 opt-in）**：`delete` 新增可选 control `delete_option`（string，repeatable，enum `[default-oss-bucket]`，无默认值）与 `conflicts`（`delete_option` × `no_wait`）；省略 `--delete-option` 时 delete 的请求映射、waiter、emit 与输出与第 4 版逐字一致，list/get/create 零变化。新增清理输出字段 `delete_option_results` 仅在指定选项时出现，不改变既有字段。无破坏性变更；破坏性清理行为本身由显式 opt-in + 仅空桶 + 服务端复核约束，经本轮设计人工批准。
- **共享 spec 机制扩展（additive）**：现有引擎每个资源绑定单一 `api_product`，无法表达「同一资源内 create/delete 走 bssopenapi、list/get 走 cr」。本轮为 spec schema 增加可选的 probe 级 `api_product` 与 `endpoint_region` 字段：缺省时行为与现状完全一致；声明时引擎按现有 caller 工厂以同一 profile/配置/凭证 pin 构建对应产品 caller，`endpoint_region` 仅固定接入点解析地域（不影响 `$context.region` 与实例 Region 参数）。现有全部 specs 不使用新字段，行为零变化；`make generate` 提交再生成 catalog。拒绝的替代方案：Go hook 内自建 BSS caller（绕过统一凭证/配置安全面，违反 specs 优先约定）。
- **第 6/7 版共享扩展（additive，跨产品 OSS 清理承载）**：
  - spec schema 新增可选 workflow `hook` 步骤类型（`pkg/spec/loader.go` `WorkflowStep.Hook` + 校验）：声明时引擎在 workflow 中调用已注册 hook（携带执行上下文与可路由产品的 caller），缺省时现有 binding/wait/probe/emit 步骤行为零变化。现有全部 specs 不使用该步骤，行为零变化。拒绝的替代方案：把归属/判空/条件删除派生硬塞进线性 spec probe/binding 的 `when` 表达式（泄漏派生逻辑、违反 spec-first），或 before-hook 短路 binding（无法表达「安全保留并非错误」）。
  - **OSS 承载复用既有路由（第 7 版修正）**：caller 工厂 `defaultAPICallerFactoryResolved`（`pkg/cli/api.go`）已把产品 `oss` 路由到 `aliyun.NewOSSUtilCallerWithRegionSource`（`pkg/aliyun/ossutil_caller.go`，适配 aliyun CLI `ossutil api` 子命令、凭证经环境变量传递并强制身份 pin），无需新增 `CallerForProduct`/SDK caller。`ossUtilOperations`（`pkg/aliyun/ossutil_metadata.go`）已含 GetBucketInfo/ListObjects(→list-objects-v2，支持 MaxKeys)/DeleteBucket；本轮 additive 扩充 `ListObjectVersions`(→list-object-versions)、`ListMultipartUploads`(→list-multipart-uploads) 两项元数据（参数/响应映射按官方契约，offline 单测以 mock runner 核验）。运行时依赖 aliyun CLI（同既有 `ecctl call oss`）；运行时缺失 → 清理记 `failed` 并给原因，退订不受影响。拒绝的替代方案：hook 内自建 OSS 客户端（绕过统一凭证/配置安全面），或泛化 pinned fixture SDK 路径（更多新代码且偏离既有 oss call 模式）。
  - hook 经 `OperationCaller` 暴露产品路由（`pkg/engine` `operationHookCaller` 扩展），使清理 hook 能以同一凭证面调用 cr（退订/回读）与 oss（清理）；`specs/acr/instance.go` 注册清理 hook `delete_option_cleanup`（按请求选项分派）。
  - `pkg/cli/resource.go` `validateParamEnum` additive 扩展：值为 `[]string` 且声明 enum 时逐项校验（现有 specs 无 repeatable+enum 组合，行为零变化）；未知 `--delete-option` 值在输入解析阶段即 exit 1。
  - 共享面：`pkg/spec/loader.go`（hook 步骤）、`pkg/engine/operation.go`（hook 产品路由）、`pkg/aliyun/ossutil_metadata.go`（两项 OSS 操作元数据）、`pkg/cli/resource.go`（逐项 enum 校验）、`pkg/spec/catalog_generated.go`（`make generate`）。第 7 版从 `origin/main` 实施，仅增量修改本资源相关文件与上述 additive 共享扩展；所有新字段/步骤/元数据缺省不触发，现有资源行为零变化。
- 共享面：`pkg/spec` loader、`pkg/engine` caller 解析、`pkg/spec/catalog_generated.go`、`e2e/coverage.yaml` 与 e2e 覆盖工具（exclusions 机制，见下节）。兄弟子项合并顺序 instance→namespace→repository；instance 只读部分已合入 main，本轮从最新 `origin/main`（`8454f24`）实施，仅增量修改本资源相关文件与上述 additive 共享扩展，避免重复修改已交付子项的共享文件。
- E2E 纳入兼容性：移除 `e2e/coverage.yaml` 的 acr/instance exclusions 条目，`registry init` 恢复 create/delete/get/list 条目（初始 offline/not-run），live 通过后 live-pass；基线 offline 记录逐字不变，delta 门禁要求变更/新增操作 live-pass、分支完成无新增 offline/invalid；CI 与 `make review-e2e` 调用参数不变。exclusions 机制作为共享工具能力保留供其他资源使用。
- schema 自省新增 `acr.instance create`/`acr.instance delete`；drift 检查需登记 bssopenapi CreateInstance/RefundInstance 新绑定。
- 第 6/7 版 schema 自省：`acr.instance delete` 新增 `delete_option` control（repeatable，enum）与 `conflicts`；drift 检查需登记 OSS 清理绑定（OSS 不在固定元数据锁，drift 登记按 OSS 操作名处理，具体登记方式实施轮核定）。`e2e/coverage.yaml` 移除 acr/instance exclusions 条目并恢复 create/delete/get/list 注册表条目（见「自动化 E2E 纳入与覆盖登记」）。

## 自动化 E2E 纳入与覆盖登记

批准来源：维护者 2026-12-14 对第 6 版设计卡的回复（工作项 ecbfffda 评论 27dc0895）：「资源需要纳入自动化测试流程中，并且指定删除默认的OSS bucket」。该指示撤销 2026-11-30「实例设计复审补充」的整资源撤出决定；acr.instance 以运行专属付费生命周期重新纳入自动化 E2E，delete 显式清理默认空桶。纳入动作在设计批准后的实施轮执行，本轮仅修订设计。历史撤出（PR #149 只读用例移除、exclusions 登记）由本版纳入取代；exclusions 作为共享工具机制保留供其他资源使用。

纳入清单（相对 main）：

1. 新增 `e2e/cases/acr/instance-lifecycle.yaml`（主用例，`resource: acr/instance`，surface public，serial）：覆盖 create/get/list/delete 全命令面（撤出期移除的只读用例由本生命周期用例取代）。
2. `e2e/coverage.yaml`：移除 acr/instance 的 exclusions 条目；经 `registry init` 恢复 create/delete/get/list 条目（初始 offline/not-run），summary 由工具刷新。
3. `e2e/e2e.yaml`：更新注释块——acr.instance 现有自动化生命周期用例；保留供兄弟资源使用的 `acr.instance` lookup 前置 bundle 说明。
4. `e2e/OPERATION_COVERAGE.md`：移除 acr/instance 例外行（exclusions 机制文档保留）。
5. `e2e/sweep.yaml`：`non_sweepable` 追加 acr/instance（reason: provider-limitation——CreateInstance 不接受 E2E 标签、list 无运行标签过滤；review_after 实施轮核定），恢复路径为用例 teardown + 运行专属清理 journal。
6. 私有 `e2e.local.yaml`（gitignored）：保留 cn-beijing profile 与 `acr.instance` lookup bundle 供 namespace/repository 兄弟用例；共享实例仍严禁删除或变配。instance 生命周期用例无需账号前置（自购运行专属实例），地域按 e2e.yaml candidates。

用例设计（instance-lifecycle.yaml，付费边界与清理）：

- 付费边界：create 为包年包月预付费自动支付，取最便宜 `--spec basic --period 1 --site cn`，运行唯一名 `{{.resource_prefix}}-inst`；不续费；delete 经 RefundInstance（ImmediatelyRelease=1）同运行退订，仅退实付金额、已用代金券不退。本设计卡的人工批准即该运行专属付费生命周期的预算授权：每运行至多一个新购实例并在同运行退订，零续费、零共享实例复用。
- 步骤：
  1. create：`ecctl acr instance create --name {{.resource_prefix}}-inst --spec basic --period 1 --site cn --default-oss-bucket=true --timeout 15m`；断言 id 前缀 cri-、name、status RUNNING、spec basic、order_id 存在；capture instance_id；**同步骤注册 teardown** `ecctl acr instance delete {{.instance_id}} --delete-option default-oss-bucket --timeout 10m`。
  2. get：`ecctl acr instance get {{.instance_id}}`，断言 id/name/status。
  3. list：`ecctl acr instance list --filter name={{.resource_prefix}}-inst`，断言存在。
  4. delete（显式终态正常路径断言）：`ecctl acr instance delete {{.instance_id}} --delete-option default-oss-bucket --timeout 10m`；断言 `deleted: true`、order_id、`delete_option_results[0]` = {option: default-oss-bucket, status: cleaned, bucket: {{.instance_id}}-registry}。
  5. 桶消失辅助核验（非 coverage）：`ecctl call oss ListObjects --Bucket {{.instance_id}}-registry --region {{.region}}` → NoSuchBucket（既有 oss ListObjects NoSuchBucket → exit 4 归一）。
  6. 实例消失辅助核验：list filter name → 空（与 deleted:true waiter 双重确认）。
- teardown LIFO：显式 delete 后 create 步骤 teardown 再次 delete → ResourceNotExists NotFound（exit 4），按「已不存在」容忍（幂等清理）。
- 清理 journal：运行专属，仅回放经校验、region/surface/binary 匹配的 ecctl delete 命令。退订成功但桶清理 retained/failed 时用例按 status 断言失败；残留桶按失败处理文档人工判空 + DeleteBucket 补清理，严禁触碰共享实例。
- 共享前置实例（namespace/repository lookup）绝不被本用例创建/删除/变配。
- RefundInstance 直销/产品支持：测试账号 2026-11-30 探针可达；live 若遇 NotApplicable/产品支持限制，用例诚实失败，由维护者提交工单（不静默跳过）。

覆盖登记与 delta 门禁：

- 新条目初始 offline/not-run；仅当前用例字节的真实 live 运行可提升 live-pass（CASE_AUTHORING §7，禁止手改 fingerprint）。
- live_e2e 阶段运行 instance 生命周期（及必要兄弟用例）；变更/新增操作须 live-pass，分支完成无新增 offline/invalid；基线 offline 记录不变。
- exclusions 机制保留供其他资源；重新为 acr/instance 添加排除须新一轮维护者决定。
- 离线门禁：`make -C e2e lint`/`validate`/`validate-full`、public+full 双面 `registry check`；用例 lint（create 必有 teardown、单一主用例、canonical 身份、模板/stack 引用）。

## 验证与清理

离线验证：

- `make metadata-prepare`、`make generate`（提交生成物）、`make test`、`make lint`；spec 变更通过 drift 检查。
- 单测覆盖（`--lang en`）：create 请求映射（ProductCode/SubscriptionType/ProductType 站点分支、Parameter.N 组装、Period/RenewalStatus/RenewPeriod 与 DefaultOssBucket/InstanceStorageName 条件必填）、ClientToken 幂等、响应提取（Data.InstanceId/OrderId）、`--no-wait`、waiter 状态迁移（RUNNING/INIT_ERROR/PENDING）、BSS 业务码错误透传；delete 请求映射（ProductCode=acr/ImmediatelyRelease=1/ProductType 站点分支恒发送）、ClientToken 幂等、响应提取（Data.OrderId）、`deleted: true` emit 契约、`--no-wait`、list 探针 absent 等待（含实例仍在列表的 pending 与消失终态）、`ResourceNotExists` → NotFound（exit 4）、`NotApplicable`/`NotAuthorized` 及其余 BSS 错误码透传；probe 级 api_product/endpoint_region 扩展的缺省兼容性与 caller 选择。
- e2e 工具单测与离线门禁：exclusions 机制单测（见上节）；`make -C e2e lint`、`make -C e2e validate`/`validate-full`、public+full 双面 `registry check` 全绿；基线 19 条 offline 记录逐字不变，无新增 offline/invalid。
- 第 6/7 版 `--delete-option` 离线单测（`--lang en`，mock OSS caller，零 live）：未知选项值逐项 enum 拒绝（exit 1，零云调用）；`conflicts` 拒绝 `--delete-option` × `--no-wait`（exit 1）；省略 `--delete-option` 时 delete 请求/emit/输出与第 4 版逐字一致（回归）；归属证据链（名称匹配/不匹配、`Owner.ID` 同/异账号、`Location` 同/异地域、`GetBucketInfo` 失败/`NoSuchBucket`/`AccessDenied` 各分支）；三项判空（对象/历史版本/删除标记/分片上传各自非空 → retained，均空才 DeleteBucket）；`DeleteBucket` 成功/`NoSuchBucket` → cleaned、`BucketNotEmpty` → retained、`AccessDenied` 等 → failed；退款成功但清理 retained/failed 时保留 `id`/`order_id` + 桶名 + 原因；`delete_option_results` 逐选项条目与退出码（cleaned/retained exit 0、failed exit 2）；workflow `hook` 步骤、`OSSUtilCaller` ListObjectVersions/ListMultipartUploads 元数据扩充与逐项 enum 校验扩展的缺省兼容性（现有 specs 零变化）。

自动化 live E2E：必需（运行专属付费生命周期，见「自动化 E2E 纳入与覆盖登记」）。

- **acr.instance 重新纳入自动化 E2E**：维护者 2026-12-14 指示撤销 2026-11-30 撤出决定。`instance-lifecycle.yaml` 自购运行专属实例（basic、1 个月、cn 站点、预付费自动支付），get/list 回读，delete 显式 `--delete-option default-oss-bucket` 退订释放并清理默认空桶，断言 `deleted: true`、`delete_option_results[0].status == cleaned`、桶 `NoSuchBucket`、实例列表消失。create 即付费、delete 退订不可恢复且仅退实付金额——预算授权以本设计卡人工批准为准，每运行至多一个新购实例并在同运行退订，零续费。
- 第 6 版 `--delete-option default-oss-bucket` 的清理路径经该运行专属付费实例进入自动化 live E2E；其正确性另由上述离线单测（mock OSS caller）覆盖。清理目标仅限本次运行新购实例的默认空桶，严禁触碰共享前置实例与任何非本次资源。
- delta 门禁以注册表条目为准：移除 exclusions、恢复 create/delete/get/list 条目（初始 offline/not-run），live 通过后 live-pass；变更/新增操作须 live-pass，分支完成无新增 offline/invalid，基线 offline 记录不变。
- 前置声明（供兄弟资源用例）：namespace/repository 用例在忽略的 `e2e.local.yaml` 声明 cn-beijing 地域 profile，`prerequisites` 声明 `acr.instance`（mode=lookup，`instance_id: <test-instance-id>`，RUNNING/Enterprise_Basic）。不 teardown；**严禁删除或变配该共享实例**。
- 执行端（兄弟用例与未来人工验证）：本机 ARUN，身份 `<test-profile>`（External credential_process，`ECCTL_ALIYUN_CONFIG_PATH=<private-aliyun-config-path>`，pin AccountId `<test-account-id>` / RAMUser `<test-ram-user-id>`）。真实值仅存在于本机私有配置与执行证据，不进入仓库文档。
- 清理：create 步骤 teardown + 显式 delete 步骤 + 运行专属清理 journal 三层；delete 自带 `--delete-option default-oss-bucket` 清理默认空桶，运行结束确认实例消失与桶 `NoSuchBucket`。退订失败备选「费用与成本 → 订单管理 → 退订管理」控制台自助退订（立即删除实例，OSS 存储默认保留），残留桶人工判空 + DeleteBucket 补清理，并人工确认清理完成。控制台退订仅是人工备选路径，不作为自动化清理依据。

## 待核实契约的结论

- ListInstance 是否含个人版实例：不含（文档字段语义与父项只读实测一致）。
- GetInstance 对 PENDING 实例的返回：状态枚举包含 `PENDING`，get 按契约透传状态、不做状态门禁。
- `--with-usage`/`--with-endpoint`：本期不纳入。
- 站点/版本：中国站 `acr_ee_public_cn`、国际站 `acr_ee_public_intl`（官方英文文档）；InstanceType 本期 Basic/Standard/Advanced，Economy 无回读证据暂不纳入。
- 删除 API：按维护者 2026-11-30 设计卡回复采用 BSS RefundInstance 通用退订 API。测试账号实测可达（虚构 ID → HTTP 400 ResourceNotExists，无 NotApplicable/NotAuthorized 产品支持限制，无需工单）；空 ProductType → InvalidParameter，acr 必须传站点 ProductType（cn→acr_ee_public_cn / intl→acr_ee_public_intl）。官方授权项为 `bss:RefundBatchRemainRefund`（操作名≠授权项，官方授权表核实）。产品支持不保证、仅直销客户、退订不可恢复、只退实付金额等行为已文档化；真实付费实例退订全路径经运行专属生命周期用例自动化实测（第 7 版纳入），遇产品支持限制由维护者提交工单。ReleaseInstance 虚商伙伴专用、ReleaseExpiredPrepaidInstance 仅限已到期停机实例，均不适用。2026-11-30 整资源撤出自动化 E2E 的指示已由维护者 2026-12-14 撤销，资源重新纳入自动化 E2E（第 7 版）。
- 幂等：CreateInstance/RefundInstance `ClientToken` 官方支持，服务端返回上次结果；复用引擎幂等机制。
- 默认桶归属（第 5 版）：cr `2018-12-01` 无桶/存储查询 API（119 操作本地元数据核验，GetInstance 响应无桶字段），OSS 数据面 API 亦无「由 ACR 为某实例创建」显式归属字段。官方默认桶命名 `<ACR实例ID>-registry`、由 ACR 经服务关联角色创建于用户账号下；自定义桶须创建实例前已存在，故不可能匹配默认桶名。归属确认采用「桶名线索 + 同账号（Owner.ID）+ 同地域（Location）」保守证据链，任一不符或无法核验即保留；残留风险（创建后手工同名空桶）显式披露并由 opt-in+仅空桶+服务端复核约束。可选增强（退订前 GetInstance CreateTime 时间关联）留待维护者核定。
- `--no-wait` 交互（第 5/6 版）：`--delete-option` 与 `--no-wait` 互斥（spec conflicts，客户端校验 exit 1）；清理恒后置于释放等待。拒绝组合而非强制等待，避免静默覆盖用户标志。待维护者核定。
- 残留清理参数形态（第 6 版）：按维护者 2026-12-14 评审要求调研 ACK cluster `delete_options`（按类型可扩展，官方 `keep_slb` 布尔已废弃收敛入选项）、ack addon/acr namespace/acr repository/vpc/ecs 的 `--force` 先例与 cli-design-rules 标量数组规则；采用自然单数可重复 `--delete-option`（初始枚举 `default-oss-bucket`），替代第 5 版一次性布尔 `--cleanup-oss`。详见 delete 章节「残留资源清理调研」。
- OSS 数据面契约（第 5 版，官方 API 版本 2019-05-17）：GetBucketInfo 返回 Owner.ID/Location/CreationDate（授权 oss:GetBucketInfo）；ListObjectsV2 max-keys 默认 100、Contents/KeyCount（oss:ListObjects）；ListObjectVersions Version/DeleteMarker、max-keys 1~999（oss:ListObjectVersions）；ListMultipartUploads Upload、max-uploads 默认/最大 1000（oss:ListMultipartUploads）；DeleteBucket 仅桶拥有者、服务端校验空桶、NoSuchBucket/BucketNotEmpty（oss:DeleteBucket）。OSS 不在固定元数据锁，经既有 `OSSUtilCaller`（`ecctl call oss` 路径）承载，第 7 版 additive 扩充 ListObjectVersions/ListMultipartUploads 元数据。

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
- 第 5 版来源（2026-12-14 重新抓取核对）：
  - [Issue #254 · ACR 实例退订支持可选清理默认 OSS 桶](https://github.com/aliyun/elastic-compute-control-cli/issues/254)（需求与验收条件原文）。
  - 第 6 版补充来源（2026-12-14 调研与重新设计）：维护者设计评审回复（工作项 ecbfffda 评论 5b7db86c，要求调研残留清理先例并改用可扩展 `--delete-option(s)`）；`specs/ack/ack.yaml` delete 建模与固定元数据锁 canonical/cs/2015-12-15/DeleteCluster（`delete_options` resource_type/delete_mode 枚举、`keep_slb` 废弃说明）；`specs/ack/addon.yaml`（cleanup_cloud_resources）、`specs/acr/namespace.yaml`/`specs/acr/repository.yaml`（force 级联 + 空检查）、`specs/vpc/vpc.yaml`（ForceDelete）、`specs/ecs/instance.yaml`/`specs/ecs/image.yaml`（force）；`docs/design/cli-design-rules.md`（delete 安全默认、标量数组自然单数可重复 flag、对象数组 JSON/@file）；`pkg/cli/resource.go`（repeatable StringArray 解析与 validateParamEnum 现状，逐项 enum 校验 additive 扩展依据）。
  - 第 7 版补充来源（2026-12-14 纳入自动化 E2E 与 OSS 承载修正）：维护者设计评审回复（工作项 ecbfffda 评论 27dc0895，「资源需要纳入自动化测试流程中，并且指定删除默认的OSS bucket」）；`e2e/CASE_AUTHORING.md`（生命周期用例形状、create teardown、registry 刷新、non_sweepable）、`e2e/README.md`（ECS renewal 自购一月预付费实例先例）、`e2e/cases/ecs/image-lifecycle.yaml`（`ecctl call oss` 桶创建/判空/删除辅助路径）、`e2e/sweep.yaml`（acr namespace/repository non_sweepable 先例）；`pkg/cli/api.go` `defaultAPICallerFactoryResolved`（产品 oss → OSSUtilCaller 既有路由）、`pkg/aliyun/ossutil_caller.go`/`ossutil_metadata.go`（现有 9 操作与 ListObjects→list-objects-v2 映射）。
  - [配置使用自定义OSS Bucket时的RAM访问控制（默认桶由 ACR 经服务关联角色创建、命名 <实例ID>-registry、位于用户账号；自定义桶须已存在）](https://help.aliyun.com/zh/acr/user-guide/configure-ram-access-control-when-using-a-custom-oss-bucket)
  - [容器镜像服务 ACR 包年包月退款说明（退订后 OSS 存储不会默认删除）](https://help.aliyun.com/zh/acr/product-overview/refund-policy)
  - [GetBucketInfo（Owner.ID/Location/CreationDate；oss:GetBucketInfo）](https://help.aliyun.com/zh/oss/developer-reference/getbucketinfo)
  - [ListObjectsV2（GetBucketV2；Contents/KeyCount；oss:ListObjects）](https://help.aliyun.com/zh/oss/developer-reference/listobjectsv2)
  - [ListObjectVersions（GetBucketVersions；Version/DeleteMarker；oss:ListObjectVersions）](https://help.aliyun.com/zh/oss/developer-reference/listobjectversions)
  - [ListMultipartUploads（Upload；oss:ListMultipartUploads）](https://help.aliyun.com/zh/oss/developer-reference/listmultipartuploads)
  - [DeleteBucket（仅桶拥有者、服务端校验空桶、NoSuchBucket/BucketNotEmpty；oss:DeleteBucket）](https://help.aliyun.com/zh/oss/developer-reference/deletebucket)
  - 固定元数据锁 aliyun/aliyun-openapi-meta@`674230d8a80b7797a10cf5cebce4a5f529796577`（当前 main；cr/2018-12-01 119 操作、bssopenapi/2017-12-14 94 操作，本地 make metadata-prepare 离线核验；OSS 数据面不在锁内，仅 OssAdmin/OssAgent/OssSddp 管控产品）。
  - 仓库现有 OSS 集成：`pkg/cli/api.go` caller 工厂把产品 `oss` 路由到 `pkg/aliyun/ossutil_caller.go` `OSSUtilCaller`（适配 aliyun CLI `ossutil api`、凭证环境变量 + 身份 pin），`ossutil_metadata.go` 含 GetBucketInfo/ListObjects/DeleteBucket 等 9 操作；`go.mod` 另直接依赖 `github.com/aliyun/alibabacloud-oss-go-sdk-v2 v1.6.1`（`pkg/aliyun/oss_fixture_read.go` pinned fixture SDK 路径，本清理不复用）。
- RefundInstance 测试账号可达性探针（2026-11-30，本机 ARUN，STS pin 确证）：证据目录 `~/.local/state/ecctl-147-instance-plan-r2/`（sts-identity.json、probe1-refund-fake-id.json、probe2-refund-fake-id-cn-type.json、probe3-refund-fake-id-empty-type.json 及对应命令记录）；关键 RequestId：01A22A40-CB81-5EFF-8335-674841852464（ResourceNotExists）、01A22A41-049C-512D-BCD8-408AD4C9C126（空 ProductType → InvalidParameter）。探针仅用虚构实例 ID，零资源影响、零付费。
