# acr instance custom-domain

资源：ACR 企业版实例自定义域名（为实例绑定自定义访问域名与 SSL 证书，通过 HTTPS 以自定义域名访问实例）

本文件第 2 版按维护者 2026-12-15 对第 1 版设计卡的回复修订（评论 b8a85900：「先确认下海外地域的实例是否需要备案，然后检查测试下是否有可用证书。E2E的实例需要新建，测试完删除。」）：补充海外地域备案结论与官方依据、测试账号证书只读核查结果，并将 E2E 实例由共享 lookup 改为 run-scoped 新建+测试后退订删除（维护者明确授权）。第 1 版的命令面、API 契约、错误归一框架与兼容性结论不变；Get 不存在业务码已由只读探针实证。

本文件第 3 版为验收 `acr-custom-domain-ram-policy-doc` 的续办补核（Issue #237 维护者授权补派，2026-12-21）：官方 cr 2018-12-01 授权元数据已收录 UpdateInstanceCustomizedDomain / DeleteInstanceCustomizedDomain 的授权项，核对与操作名一致，「权限与计费前提」「待核实契约」相应由推测改为已核实结论。命令面、API 契约、错误归一框架与兼容性结论不变，本轮不改资源行为、不为文档发起云调用。本版另按设计规范将命令章节排为 create/update/delete/get 顺序，并按设计自检规则将真实测试身份、实例与执行机路径值改用占位符（原值留私有执行记录）。

本文件第 4 版按维护者 2026-12-21 对第 3 版的打回意见修订，仍仅限验收项 `acr-custom-domain-ram-policy-doc`：把 API 单项授权与 ecctl 命令成功所需最小权限分开写——update 成功后固定执行 detail 回读，需 `cr:UpdateInstanceCustomizedDomain` 与 `cr:GetInstanceCustomizedDomain`，Get 不是可选；delete 只需 `cr:DeleteInstanceCustomizedDomain`，另行 get 验证才需 Get；create 因固定回读同理需 Create 与 Get（仅在设计卡说明）；不给单一操作捆绑两个写权限。参考文档落点改为在 `specs/acr/instance-custom-domain.yaml` update、delete 两操作 description 的 en/zh-CN 文案追加最小权限语句并再生成中英文参考页（精确文案见「权限与计费前提」，批准后实施），不手改生成页。已有 API 调用表与 spec workflow 及单测调用断言一致，无需改表；官方授权项与操作名一致，「如有出入同步更新示例」不触发。测试域名区、证书 ID/名称与角色 RoleId 改用占位符；保留既有占位符与规范章节顺序（create/update/delete/get）。历史付费与测试授权仅属历史记录，不适用于本轮；本轮仅做离线文档补核，不新增资源行为、云操作、付费、实测或权限授权。

本文件第 5 版按维护者 2026-12-21 对第 4 版的打回意见修订，仍仅限验收项 `acr-custom-domain-ram-policy-doc`：原工单仅派发 Update/Delete 最小权限文案，故将 spec 文案改动范围由四操作收窄为 update、delete 两操作 description 的 en/zh-CN 及对应必要生成物；create、get 两操作的独立描述与示例保持不变，其命令权限依赖（create 固定回读需 Create 与 Get）仅在本设计卡说明。第 4 版关于 update 固定回读、delete 单独执行与另行 get 的权限结论经核实正确，保留。已按最新 origin/main 基线复核 spec workflow、单测调用断言与参考页生成链路。本轮仍仅做离线文档补核，不新增资源行为、云操作、付费、实测或权限授权。

本文件第 6 版按维护者 2026-12-22 对 Issue #237 续办派发（R237-03、R237-04）修订，仍仅做纯文档措辞修正：澄清 delete 章节「调用 API」列表的 `GetInstanceCustomizedDomain` 仅在用户另行执行 get 验证时调用、delete 命令本身不回读，与「权限与计费前提」一致；将权限章节 spec description 文案块标题由「拟追加…批准后实施」改为已实施表述，块内 yaml 文案与 `specs/acr/instance-custom-domain.yaml` update、delete description 保持逐字节一致；并按维护者 2026-12-22 对第 6 版评审意见，将紧邻的「参考文档落点」段落明确标注为第 4/5 版历史实施说明并修正时态，保留 yaml 精确内容与既有权限边界。命令面、API 契约、错误归一框架与兼容性结论不变；本轮不改 spec、代码或生成物，不新增云调用、实测、付费或权限授权。

本文件第 7 版按 Issue #237 续办验收 `R237-02` 的 live 实测与维护者兼容性复核修订，实测结论与兼容兜底分开记录：在获准测试环境使用运行专属 Basic 实例（ap-southeast-1）对未绑定域名分别执行 update 与 delete 探针，**实测结论**为 Update 返回 `DOMAIN_NOT_EXIST` 并归一 `NotFound`（exit 4）、Delete 返回 `Code=success`/`IsSuccess=true` 的幂等成功（exit 0、`deleted: true`，无 absence 业务码）、随后 get 返回 `DOMAIN_NOT_EXIST`/NotFound（exit 4）。**兼容兜底**：Delete 探针只观测到 success，不能排除服务端在其它情形返回 `DOMAIN_NOT_EXIST`，且无明确相反契约，故保留既有 `DOMAIN_NOT_EXIST→NotFound`（exit 4）映射与回归测试（撤销初版候选对 Delete 映射的收窄），并补充未绑定幂等成功断言；既有退出码不变。同步更新 E2E 未绑定探针步骤与 `docs/design/cli-design-rules.md` 契约结论。命令面、输入/输出契约、spec workflow/emit、权限文案不变；本轮仅同步上述离线行为、单测、用例与设计结论，不新增云调用、预算或权限授权。

优先级：P2

别名：`cd`（资源名首字母缩写；自定义域名无稳定云生成 ID 前缀）

规范资源 ID：`acr.instance.custom-domain`（嵌套资源，父资源 `instance`；命令、schema ID 与文档索引保留完整路径，不压平为 `acr.custom-domain`。先例：`ack.policy.instance`、`rg.policy.version`）

API 产品码：`cr`；API 版本：`2018-12-01`；风格：RPC（query 参数，HTTPS，POST）。固定元数据锁 `aliyun/aliyun-openapi-meta@674230d8a80b7797a10cf5cebce4a5f529796577` 含 `cr/2018-12-01`（119 操作），其中 `CreateInstanceCustomizedDomain` / `GetInstanceCustomizedDomain` / `UpdateInstanceCustomizedDomain` / `DeleteInstanceCustomizedDomain` 四个 API 均已逐项核验；`make metadata-check` 离线校验通过。

kind：`regional`；identity.field：`domain`（实例+模块内自然键，无云生成 ID、无前缀）；output_root：one=`custom_domain`、many=`custom_domains`。

本文件只描述 `ecctl acr instance custom-domain` 的 interface 级命令设计：每个操作对应哪些 ACR API、必填/可选参数与关键语义；最终字段名和参数细节在资源 spec（`specs/acr/instance-custom-domain.yaml`，`parent: instance`）中定义。

## 设计目标与范围

覆盖企业版实例自定义域名的绑定生命周期：`create / get / update / delete`。自定义域名绑定本身免费，不产生新计费；付费前置是企业版实例本身（`acr.instance`）。按维护者 2026-12-15 指示，E2E 实例**该轮新建、测试完删除**（run-scoped create fixture，非共享 lookup）：ap-southeast-1 地域 Enterprise_Basic，经 BSS 订阅新购，测试后经 RefundInstance 退订释放。官方用户指南明确：**经济版实例不支持自定义域名功能**；Basic 满足前提。实例新建/退订属付费操作，已获维护者 2026-12-15 明确授权（见「E2E 前置与授权」；仅属历史，不适用于本轮文档补核）；`acr/instance` 的 coverage 排除条目不变（其自身操作仍不注册/不测试），本 fixture 仅为 custom-domain E2E 的前置 provisioning/cleanup，不计覆盖。

命令形态：

```bash
ecctl acr instance custom-domain create <domain> --instance <cri-id> --module Registry --cert-id <cert-id> [--cert-region-id <region>]
ecctl acr instance custom-domain get <domain> --instance <cri-id> --module Registry
ecctl acr instance custom-domain update <domain> --instance <cri-id> --module Registry --cert-id <cert-id> [--cert-region-id <region>]
ecctl acr instance custom-domain delete <domain> --instance <cri-id> --module Registry
```

- `<domain>` 位置参数：当前命令目标（自定义域名，如 `registry.example.com`）。
- `--instance`：所有操作必填的父引用（InstanceId，`cri-` 前缀）。
- `--module`：所有操作必填（ModuleName）。官方文档与元数据示例值为 `Registry`（镜像仓库）/ `Chart`（Chart 仓库），元数据无枚举约束，CLI 按字符串透传、不做客户端枚举校验、不设隐式默认值（四个 API 均将 ModuleName 标为必填，忠实转译）。本期 E2E 使用 `Registry`。
- `--cert-id`：create/update 必填（CertId，阿里云 SSL 证书服务中的证书 ID，数字字符串）。证书是内部子对象引用，flag 以 `-id` 结尾。
- `--cert-region-id`：create/update 可选（CertRegionId，证书所属地域，如 `cn-hangzhou`）。证书与实例跨地域时显式传入；省略时按 API 默认行为透传，不做客户端推断。

**无 list 操作**：固定元数据锁中 cr/2018-12-01 不存在 `ListInstanceCustomizedDomain` 或同类枚举 API（Domain 相关仅四个 CustomizedDomain API 与独立的 StorageDomainRoutingRule API 族）；`GetInstanceCustomizedDomain` 必须给定精确 Domain。因此本资源不提供 `list`，调用方需已知域名（控制台「仓库管理 > 域名管理」可查看清单）。如上游后续发布枚举 API，再按 additive 方式补 list。

**update 语义 = 证书重绑**：`UpdateInstanceCustomizedDomain` 的可变载荷只有 CertId/CertRegionId；Domain/ModuleName 是身份键，不支持改名。API 将 CertId 标为必填，即使只想确认证书绑定也须显式提供 `--cert-id`；CLI 不做隐式 read-modify-write 自动补全（与 acr.repository update 先例一致）。

**delete 无 `--force`**：删除仅解除实例上的域名绑定，不级联删除其他资源（SSL 证书保留在证书服务、DNS 解析记录不受影响、实例不受影响），API 亦无强制参数。沿用无级联删除先例 `rg policy version delete` / `ack policy instance delete`（均不暴露 force）。删除后以 Get 确认 NotFound 作为消失断言。

不在本期范围：个人版实例（`cr/2016-06-07` ROA，不在固定元数据锁）；`StorageDomainRoutingRule`（OSS 存储域名路由，独立 API 族，如需要另立资源）；DNS 解析管理（云解析/ PrivateZone，属其他产品）；SSL 证书生命周期（证书服务 cas，属其他产品）；实例接入点 ACL（`CreateInstanceEndpointAclPolicy` 等，独立能力）；Chart 模块的 E2E 实测（ModuleName 透传支持，但本期 E2E 只测 Registry）。

## 资源身份与定位

三元自然键 `(InstanceId, ModuleName, Domain)` 唯一确定一条自定义域名绑定；无云生成 ID。四个 API 均原生以三元键定位，get/update/delete 直接透传位置参数 `<domain>` + `--instance` + `--module`，**无需跨 API 派生或 resolve hook**。

Get 响应中的 `DomainType`（示例 `USER`）与 `EndpointType`（示例 `internet`）是只读视图字段，不作为输入。

## `ecctl acr instance custom-domain create`

调用 API：

- [CreateInstanceCustomizedDomain](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createinstancecustomizeddomain)：创建实例自定义域名（绑定域名+证书）。
- [GetInstanceCustomizedDomain](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getinstancecustomizeddomain)：创建成功后回读最新资源视图。

必填：`--instance`（InstanceId）、`--module`（ModuleName）、位置参数 `<domain>`（Domain）、`--cert-id`（CertId）。可选：`--cert-region-id`（CertRegionId）。官方文档与固定元数据逐项一致。

同步 API（响应仅 Code/IsSuccess/RequestId，无异步任务 ID）；成功后默认 Get 回读，输出最新资源视图。业务码失败（如域名已绑定、证书无效、经济版不支持）按 cr 业务码错误透传（exit 2），不做客户端归一。

## `ecctl acr instance custom-domain update`

调用 API：

- [UpdateInstanceCustomizedDomain](https://api.aliyun.com/api/cr/2018-12-01/UpdateInstanceCustomizedDomain)：更新实例自定义域名（重绑证书）。官方帮助中心未发布该 API 的独立文档页（slug 404，2026-12-14 实测，2026-12-21 复核仍未发布）；契约以固定元数据锁为准（[官方元数据仓库固定版本](https://github.com/aliyun/aliyun-openapi-meta/blob/674230d8a80b7797a10cf5cebce4a5f529796577/canonical/cr/2018-12-01/UpdateInstanceCustomizedDomain.json)，已与本地准备元数据逐字节核对一致），OpenAPI Explorer 可调试。
- [GetInstanceCustomizedDomain](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getinstancecustomizeddomain)：回读更新后的资源视图。

必填：`--instance`、`--module`、位置参数 `<domain>`、`--cert-id`（CertId，元数据标必填）。可选：`--cert-region-id`。

同步 API；成功后默认 Get 回读，断言证书绑定已更新。不存在时归一 NotFound（exit 4），见「错误归一」节。

## `ecctl acr instance custom-domain delete`

调用 API：

- [DeleteInstanceCustomizedDomain](https://api.aliyun.com/api/cr/2018-12-01/DeleteInstanceCustomizedDomain)：删除实例自定义域名（解除绑定）。官方帮助中心未发布独立文档页（slug 404，2026-12-14 实测，2026-12-21 复核仍未发布）；契约以固定元数据锁为准（[官方元数据仓库固定版本](https://github.com/aliyun/aliyun-openapi-meta/blob/674230d8a80b7797a10cf5cebce4a5f529796577/canonical/cr/2018-12-01/DeleteInstanceCustomizedDomain.json)，经 `make metadata-check` 对固定锁 manifest 哈希离线校验），OpenAPI Explorer 可调试。
- [GetInstanceCustomizedDomain](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getinstancecustomizeddomain)：不在 delete 命令内调用；delete 命令不回读，仅用户另行执行 get 验证绑定已消失时才调用（NotFound，exit 4）。

必填：`--instance`、`--module`、位置参数 `<domain>`。无 `--force`（无级联，见范围节）。同步 API；emit 契约 `deleted: true`（specs delete lint）。未绑定的域名实测返回 `Code=success`/`IsSuccess=true` 的幂等成功（exit 0、`deleted: true`，无 absence 业务码）；若服务端返回 `DOMAIN_NOT_EXIST` 仍按兼容兜底归一 `NotFound`（exit 4），见「错误归一」。不隐式删除证书、DNS 记录或实例。

## `ecctl acr instance custom-domain get`

调用 API：

- [GetInstanceCustomizedDomain](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getinstancecustomizeddomain)：查询实例自定义域名。

必填：`--instance`、`--module`、位置参数 `<domain>`。

返回视图字段（官方文档与元数据一致）：InstanceId、ModuleName、Domain、CertId、DomainType、EndpointType、RegionId、CreateTime、ModifiedTime。CreateTime/ModifiedTime 为毫秒 UNIX 时间戳，按整数透传（与 acr.repository 先例一致）。输出 snake_case：`instance`、`module`、`domain`、`cert_id`、`domain_type`、`endpoint_type`、`region_id`、`create_time`、`modified_time`（最终映射以 spec 为准）。

明确请求的域名绑定不存在时归一为 `NotFound`（exit 4），原始 code/message/request_id 保留在 `actions[]`；归一实现见「错误归一」节。

## 错误归一（cr HTTP200 业务码）

cr 产品大量错误以 HTTP 200 + 响应体业务码返回（#147 已实证 `REPO_NOT_EXIST` / `NAMESPACE_NOT_EXIST` 等），通用 caller 会把非 success 业务码统一映射 `CloudAPIError`（exit 2），不经过 NotFound 归一。CustomizedDomain 四 API 的官方错误码表仅列 500 SystemError / 403 NoPrivilege，**未文档化不存在业务码**。

设计：

- 实测结论（2026-12-22 R237-02）：Get/Update 对未绑定域名返回业务码 `DOMAIN_NOT_EXIST`；Delete 对未绑定域名返回 `Code=success`/`IsSuccess=true` 的幂等成功（CLI 走通用成功路径 exit 0、`deleted: true`，delete 命令不回读），未观测到 absence 业务码。
- 兼容兜底：Delete 探针仅实证 success，不能排除服务端在其它情形返回 `DOMAIN_NOT_EXIST`；无明确相反契约，保留既有 Get/Update/Delete 对 `DOMAIN_NOT_EXIST` 的 `NotFound`（exit 4、`$.error.kind=not_found`）归一并保留回归测试，另行补充未绑定幂等成功断言，不改变既有退出码。若后续实测证明 Delete 永不返回该码且确需改变退出码，先给出依据并走原设计审批。其它未观测业务码（含镜像/Chart/namespace 族码）不做推测性映射，按通用 `CloudAPIError`（exit 2）透传。
- 实现沿用 `pkg/aliyun/acr_repository.go` 的 per-product 业务码归一模式（按 Resource/ApiProduct 分发，新增 custom-domain 分支或文件），仅在 custom-domain 分支对 Get/Update/Delete 的 `DOMAIN_NOT_EXIST` 归一，不改动通用 caller 对其他产品/资源的行为；原始 code/message/request_id 保留在 `actions[]`（`ecerrors.WithRawCause` + `WithRequestID`）。
- **不存在与幂等语义已实证**：2026-12-15 以 E2E 身份（STS pin 核对）对共享实例 `<cri-shared-id>`（cn-beijing）发起只读 `GetInstanceCustomizedDomain`（不存在域名，无副作用），返回 HTTP 200 + `Code=DOMAIN_NOT_EXIST`（"Domain not exist."，RequestId 01A2799A-D469-5F39-A40D-152898E7EE15；证据 `<probe-evidence-dir>`）。2026-12-22 R237-02 在运行专属 Basic 实例 `<cri-run-id>`（ap-southeast-1）上对未绑定域名 `<unbound-domain>` 实测：Update 返回 HTTP 200 `Code=DOMAIN_NOT_EXIST` → CLI `NotFound` exit 4；Delete 返回 HTTP 200 `Code=success`/`IsSuccess=true` → CLI exit 0 `deleted: true`（无 absence 业务码）；随后 Get 返回 `DOMAIN_NOT_EXIST` → `NotFound` exit 4（原始 API 与 CLI 双回执见 `<probe-evidence-dir>`）。官方错误码表未文档化 absence 码，后续服务行为变化需重新实测。E2E 消失断言（delete 后另行 get，exit 4）以 Get 归一已实现为前提。
- Create 的业务码失败透传 `CloudAPIError`（exit 2），不归一。

该归一属于 CLI 设计规则已登记的 NotFound 跨资源语义转译，随本设计卡送人工 review。

## 权限与计费前提

- API 单项授权（官方逐项核实，每个 API 恰对应一个授权项）：`cr:CreateInstanceCustomizedDomain`（访问级别 update）、`cr:GetInstanceCustomizedDomain`（访问级别 get）经官方帮助中心「授权信息」表核实（2026-12-14）；`cr:UpdateInstanceCustomizedDomain` / `cr:DeleteInstanceCustomizedDomain`（访问级别 update）经官方 cr 2018-12-01 api-docs.json 逐项核实（2026-12-21 抓取，见「来源」）：ram.ramActions 与两操作 ramActions 一致，授权项与操作名一致，authLevel=resource（资源级），必选资源类型 Instance：`acs:cr:{#regionId}:{#accountId}:instance/{#InstanceId}`，无条件关键字、无关联操作。官方帮助中心仍未发布 Update/Delete 两 API 独立文档页（slug 404，2026-12-21 复核），授权项以官方 api-docs.json 为准。
- ecctl 命令成功所需最小权限（与 API 单项授权分开；均授予在目标实例 ARN `acs:cr:{#regionId}:{#accountId}:instance/{#InstanceId}` 上）：
  - `create`：`cr:CreateInstanceCustomizedDomain` + `cr:GetInstanceCustomizedDomain`。创建成功后 CLI 固定以 detail 探针（GetInstanceCustomizedDomain）回读，Get 是命令成功的必需权限，不是可选。
  - `update`：`cr:UpdateInstanceCustomizedDomain` + `cr:GetInstanceCustomizedDomain`。`specs/acr/instance-custom-domain.yaml` 的 update workflow 在 update_domain 成功后固定执行 detail 探针，Get 同样不是可选。
  - `delete`：仅 `cr:DeleteInstanceCustomizedDomain`。delete workflow 只调用 delete_domain 并 emit `deleted: true`，不回读；用户另行执行 get 确认绑定已不存在时才另需 `cr:GetInstanceCustomizedDomain`。
  - `get`：`cr:GetInstanceCustomizedDomain`。
  - 不给单一操作捆绑两个写权限：每个 mutation 命令恰含一个写授权项。依据：spec workflow（create/update 以 `probe: detail` 收尾，delete 以 emit 收尾）与 `pkg/cli/spec_resource/acr_custom_domain_test.go` 调用断言（TestACRCustomDomainCreateMapsTripleKeyAndCertificate 断言 2 次调用 Create→Get；TestACRCustomDomainUpdateRebindsCertificate 断言 2 次调用 Update→Get；TestACRCustomDomainDeleteEmitsDeleted 断言仅 1 次调用 Delete；TestACRCustomDomainGetMapsTripleKey 断言 1 次调用 Get）。E2E 身份 2026-12-15 已实证持有 AdministratorAccess，覆盖上述权限（历史观察）。
- 参考文档落点（第 4/5 版历史实施说明；验收「修订设计卡与参考文档中的最小权限策略文案」，相关实施已随第 5 版设计合入 main）：en/zh 参考页（`website/docs/reference/resources/acr/instance-custom-domain.md` 与 zh-Hans 对应页）由 `website/scripts/gen-reference.mjs` 从 spec 操作 description 生成（操作段落渲染 action.description，zh 经 `ecctl schema --lang zh-CN`），第 5 版实施前无最小权限文案。原验收仅派发 Update/Delete 最小权限文案，第 5 版因此在 `specs/acr/instance-custom-domain.yaml` update、delete 两操作 description 的 en/zh-CN 各追加一句最小权限语句（精确文案见下），create、get 两操作的独立描述与示例保持不变；并已随第 5 版以 `make generate` 再生成 `pkg/spec/catalog_generated.go`、以 `make build && npm --prefix website run gen:reference` 再生成 en/zh 参考页；不手改生成页，不改 bindings/probes/workflow、输入字段与参数契约。已有 API 调用表与实际行为一致（create/update 表列写 API + GetInstanceCustomizedDomain「Every time the command runs」，delete 表仅列 DeleteInstanceCustomizedDomain，与 spec workflow 及上述单测断言一致），无需改表；官方授权项与操作名一致，「如有出入同步更新示例」未触发，示例命令不变。

已实施的 spec description 精确文案（仅 update、delete 两操作；保留原首句，仅追加权限句；已写入 `specs/acr/instance-custom-domain.yaml` 并再生成中英文参考页）：

```yaml
# specs/acr/instance-custom-domain.yaml operations.update/delete.description
update:
  en: Rebind the SSL certificate of a custom domain. Requires cr:UpdateInstanceCustomizedDomain and cr:GetInstanceCustomizedDomain on the target instance; after the update succeeds the CLI always reads the binding back with GetInstanceCustomizedDomain.
  zh-CN: 重新绑定自定义域名的 SSL 证书。需在目标实例上授予 cr:UpdateInstanceCustomizedDomain 与 cr:GetInstanceCustomizedDomain；更新成功后 CLI 固定通过 GetInstanceCustomizedDomain 回读绑定视图。
delete:
  en: Unbind a custom domain from an instance module. Requires only cr:DeleteInstanceCustomizedDomain on the target instance; a separate get to confirm the binding is gone additionally requires cr:GetInstanceCustomizedDomain.
  zh-CN: 解除实例模块的自定义域名绑定。仅需在目标实例上授予 cr:DeleteInstanceCustomizedDomain；另行执行 get 确认绑定已不存在时另需 cr:GetInstanceCustomizedDomain。
```

- 服务角色前置（官方用户指南）：账号须存在 RAM 角色 `AliyunContainerRegistryCustomizedDomainRole`，信任策略允许 `cr.aliyuncs.com` 扮演（`sts:AssumeRole`），并授予 `AliyunYundunCertReadOnlyAccess`（账号级），ACR 才能读取 SSL 证书。**已只读核验满足（2026-12-15）**：角色存在（RoleId `<role-id>`），信任策略 Principal.Service=`cr.aliyuncs.com`，已附加系统策略 `AliyunYundunCertReadOnlyAccess`（RequestId 01A27997-1B68-56B3-A5F9-70B86FA2B755 / 01A27997-310F-5047-940D-9B0051FCFDD1；证据 `ram-role-customdomain.json` / `ram-role-policies.json`）。
- 域名前置（海外备案结论）：官方用户指南「如果ACR实例在无需备案的Region，则域名无需备案」；官方 ICP FAQ「如域名解析指向服务器为非中国内地服务器，则无需对网站进行工信备案，但是需要进行公安备案」。该轮 E2E 实例建在 **ap-southeast-1（海外，无需工信备案）**，域名无需 ICP 备案。公安备案针对向公众提供服务的网站；该 E2E 仅做 API 级绑定/回读/解除，不配置 DNS 解析、不提供网站访问，不构成需公安备案的网站服务行为；如未来需真实 HTTPS 访问验证，另行评估备案义务（不在本期）。测试域名须由维护者授权：拟用账号既有测试域名区 `<test-domain-zone>` 的 run-scoped 子域名（如 `acr-237-<run>.<test-domain-zone>`，单标签 ≤63 字符，小写字母/数字/连字符），由通配证书覆盖；Agent 不自行注册/购买域名。
- 证书前置（2026-12-15 只读核查，cas `ListUserCertificateOrder`，共 6 张，证据 `cas-list-cert.json`）：候选 A=`<cert-id-a>`（`<cert-name-a>`，CN/SAN=`<test-domain-zone>,*.<test-domain-zone>`，自签 CA，2026-08-22→2028-08-21，ISSUED）；B=`<cert-id-b>`（`<cert-name-b>`，同域通配，自签 CA，指纹不同（A≠B），2026-06-02→2027-06-02，ISSUED）→ update A→B 强断言可用。备选（若 ACR 拒绝自签证书，live 实证后启用）：`<cert-id-alt1>`（Let's Encrypt，`*.<alt-subzone-1>.<test-domain-zone>`，公信，→2027-01-10，域名改用 `acr-237-<run>.<alt-subzone-1>.<test-domain-zone>`）或 `<cert-id-alt2>`（DigiCert，`<alt-subzone-2>.<test-domain-zone>`，公信，→2027-04-08）。证书为账号既有资产，本子项不创建/购买证书。**自签证书是否被 ACR 绑定接受为待 live 实证契约**（备选已就绪）。CertRegionId：证书详情无地域字段（`cas-cert-detail-<cert-id-a>.json`），省略透传；若跨地域绑定失败再显式传 `cn-hangzhou`（元数据示例值），live 实证。
- 计费：域名绑定本身免费。E2E 实例新建为付费操作（2026-12-15 维护者授权，仅属历史，本轮不发起付费）：只读询价实证 ap-southeast-1 Basic 1 个月 TradePrice ¥399.16（原价 ¥1024，合同优惠 3.898 折；`GetSubscriptionPrice` RequestId 01A27998-BFC2-5C2D-AA3E-F46EA9EAEE0E，**未下单**）；最大预算敞口 ¥399.16。测试完经 RefundInstance 退订：仅退还实付金额、已使用代金券不退、不可恢复；当日新建当日退订，净成本为已使用部分。不删除证书、不改 DNS。

## E2E 前置与授权（需维护者确认域名/证书选择）

本节与「验证与清理」汇总 2026-12-15 live 轮与 2026-12-22 R237-02 续办轮的记录（各轮授权仅适用于该轮）；本轮按已留存证据做离线修订，不发起新的云调用。

授权执行端：本机 ARUN。身份：现有 E2E profile `<e2e-profile>`（External credential_process）；STS GetCallerIdentity 已 pin 核对 AccountId `<account-id>` / RAMUser `<ram-user>` / UserId `<user-id>`（RequestId 01A27996-526E-55D1-864A-138FF92EBA15，pin 文件 `<identity-pin-file>`）。E2E 地域 **ap-southeast-1**（海外，免工信备案；fixture 与用例步骤显式 `--region`）。真实身份、实例与配置路径值仅存在于 run-local `e2e.local.yaml` 与私有配置，不写入仓库。

授权来源：维护者奇潭 2026-12-15 设计卡回复（评论 b8a85900）「E2E的实例需要新建，测试完删除」——明确授权该轮 E2E 新建实例并测试后删除（含付费新购与退订）。

前置清单：

1. **`acr.instance` run-scoped create fixture（本轮新建，测试完删除）**：`fixtures/stack.yaml` 新增节点（id 如 `acr_custom_domain_instance`，`resource: acr/instance`，`mode: create`，`lifetime: execution`）；run=`ecctl acr instance create --name {{.resource_prefix}}-cd --spec basic --period 1 --site cn --region ap-southeast-1`（默认等待 RUNNING，≤600s；名称 3~30 字符约束，run-scoped 前缀）；capture 实例 id；teardown=`ecctl acr instance delete <id> --site cn --region ap-southeast-1`（RefundInstance 退订释放，等待 absent ≤300s）。先例：ACK 付费集群 create fixture（`ack_shared_cluster`）。caselint 排除规则仅禁止排除资源作为用例 primary/covers，fixture provisioning 不受限；`acr/instance` coverage 排除条目不变。只读询价已实证该地域/规格/站点组合可购（见计费）。
2. **lookup 前置 `acr.custom_domain`（账号既有资产，不可自建）**：
   - `domain_zone`：维护者授权的测试域名区 `<test-domain-zone>`（账号既有测试域名，证书证据充分）；用例生成 run-scoped 单标签子域名 `<label>.<test-domain-zone>`（通配证书覆盖）；
   - `cert_id`=`<cert-id-a>`、`cert_id_alt`=`<cert-id-b>`（两张同域通配、不同指纹证书，update A→B 强断言）；
   - `cert_region_id`（可选）：省略透传，跨地域失败时显式 cn-hangzhou。
   - mode=lookup，不 teardown；在 `e2e/internal/prereqcheck` 按既有 declarative field contract 模式登记字段校验；具体值记入 run-local `e2e.local.yaml`。
3. RAM 角色 `AliyunContainerRegistryCustomizedDomainRole`：**已只读核验满足**（见「权限与计费前提」）。

域名注册/备案与证书购买属付费或不可逆操作，不在授权内，Agent 不自行执行。若 live 阶段自签证书被 ACR 拒绝且备选公信证书也不可用，或实例新购/退订遇产品支持限制，届时另行发起人工 Gate，不静默跳过、不伪造 live-pass。

## 验证与清理

用例：`e2e/cases/acr/custom-domain-lifecycle.yaml`（public 面；`resource: acr/custom-domain`，嵌套资源按产品内子资源名登记，先例 `rg/version`；suite 级 `needs: [acr_custom_domain_instance]`（create fixture）+ `requires_prerequisites: [acr.custom_domain]`（域名区+证书 lookup）；serial；步骤显式 `--region ap-southeast-1`，`--instance {{.acr_custom_domain_instance}}`）。

最小依赖与断言（run-scoped 仅域名绑定本身）：

1. create：`--module Registry --cert-id {{cert_id}}` 绑定 run-scoped 子域名 → exit 0；回读视图 `domain`/`module`/`instance`/`cert_id == cert_id`。
2. get：三元键回读 → `cert_id == cert_id`，`domain_type`/`endpoint_type` 字段存在。
3. update：`--cert-id {{cert_id_alt}}` → exit 0；get 回读 `cert_id == cert_id_alt`（单证书 fallback：同证书重绑，断言 exit 0 + `cert_id == cert_id`）。
4. delete：解除绑定 → exit 0，`deleted: true`。
5. 消失断言：delete 后另行 get → exit 4，`$.error.kind=not_found`，`actions[0].code=DOMAIN_NOT_EXIST`（依赖 Get 业务码归一已实现）。
6. 只读负例：get 不存在的未绑定域名 → exit 4，`actions[0].code=DOMAIN_NOT_EXIST`（兼作 Get absence 业务码实证探针，无副作用）。
7. 未绑定 update 探针：对同一未绑定域名执行 update → exit 4、`NotFound`、`actions[0].code=DOMAIN_NOT_EXIST`（不创建绑定）。
8. 未绑定 delete 探针：对同一未绑定域名执行 delete → exit 0、`deleted: true`、仅一次 DeleteInstanceCustomizedDomain 调用（服务端幂等成功，无 absence 业务码）。

teardown：delete 域名绑定（失败路径兜底），get 确认 exit 4。清理顺序：先 run-scoped 域名绑定 delete → 再实例 fixture teardown（RefundInstance 退订释放）→ list/get 回读确认实例 absent。域名区/证书为账号既有资产，永不清理；不改 DNS。实例退订不可恢复，teardown 精确绑定本轮新建实例的 capture id，只删本轮实例。

门禁：先跑 `make -C e2e lint`；runner 参数 `--ecctl-bin e2e/bin/ecctl-public --surface public`。离线检查整个匹配能力面，拒绝无效条目；live 仅跑变更操作 create/get/update/delete 及必要依赖（instance create fixture + custom_domain lookup），逐项 `live-pass`、无新增 `offline`/invalid、清理已确认（含实例退订 absent 回读）。`e2e/coverage.yaml` 登记 `acr/custom-domain` 四操作。live 轮次按 AGENTS.md 上限三轮（复现、诊断、最终公开验证）。

单测（`--lang en`）：四操作请求映射（三元键 + CertId/CertRegionId 条件传递）、create/update 后 Get 回读、delete emit `deleted: true` 与未绑定幂等成功（exit 0、`deleted: true`）、Get/Update/Delete 的 `DOMAIN_NOT_EXIST` 归一 NotFound（兼容兜底回归）、Delete 其它非 success 业务码与 Create 透传、spec lint（操作顺序 create,update,delete,get；delete emit 契约）。

## 兼容性

相对 `origin/main` 为既有产品 `acr` 下的纯新增嵌套资源，additive，不改动既有 instance/namespace/repository 命令面与引擎行为。spec 用现有 `schema_version: 2` + `parent: instance` 能力（ack policy-instance / rg policy-version 先例），无需引擎扩展。

第 4/5 版为纯文档修订：仅在 `specs/acr/instance-custom-domain.yaml` update、delete 两操作 description 的 en/zh-CN 文案追加最小权限语句，并随之再生成 `pkg/spec/catalog_generated.go` 与 website en/zh 参考页；create、get 的描述与示例不变，不改 bindings/probes/workflow、输入字段与参数契约、命令面与引擎行为，不新增云调用。第 3 版未改 specs 与生成物。

第 7 版按 R237-02 live 实测补充未绑定 update/delete 探针与文档结论：Delete 未绑定域名实测为服务端幂等成功（exit 0、`deleted: true`），同时按维护者兼容性复核保留既有 `DOMAIN_NOT_EXIST→NotFound`（exit 4）映射与回归测试，不改变既有退出码。命令面、输入/输出契约、spec workflow/emit、权限文案与共享注册机制不变，无 spec/生成物/website 变更。

共享面与合并顺序：`specs/acr/product.yaml` resources 列表（追加 `instance-custom-domain`）、`pkg/spec/catalog_generated.go`（改 specs 后 `make generate` 并提交生成物）、`e2e/coverage.yaml` 注册表、`e2e/fixtures/stack.yaml`（新增实例 create fixture 节点）、website en/zh 参考页（`reference/resources/acr/instance-custom-domain.md`）与索引。兄弟任务 #232（acr.repo-tag）、#233（acr.chart-namespace）、#234（acr.chart-repository）、#235（chart-repository.release）与本项相互独立、无依赖；各自从最新 `origin/main` 实施，仅追加自己的条目，rebase 解决共享文件冲突，避免重复修改已交付子项的共享文件。

用户可见文案放 `pkg/i18n` 或 spec localized text（en/zh-CN）；断言精确文案的测试显式 `--lang en`。

## 待核实契约

1. **不存在与幂等业务码（已实证 2026-12-22）**：Get/Update 未绑定域名返回 `DOMAIN_NOT_EXIST`，CLI 归一 NotFound（exit 4）；Delete 未绑定域名返回 `Code=success`/`IsSuccess=true` 的幂等成功（exit 0、`deleted: true`），无 absence 业务码。兼容兜底保留 Delete 对 `DOMAIN_NOT_EXIST` 的既有 NotFound（exit 4）映射与回归测试。详见「错误归一」。
2. **Update/Delete RAM 授权项（已核实 2026-12-21）**：官方 cr 2018-12-01 api-docs.json 的 ram.ramActions 与两操作 ramActions 已收录 `cr:UpdateInstanceCustomizedDomain` / `cr:DeleteInstanceCustomizedDomain`，与操作名一致，资源级 Instance ARN、无条件关键字；最小权限文案已按此修订（见「权限与计费前提」）。
3. **ModuleName 有效值集**：官方示例 Registry/Chart，无枚举；本期透传不校验，E2E 用 Registry。
4. **create/update 后 Get 回读即时一致性**：默认同步回读；若 live 实证存在延迟，再为 spec 增加有界等待探针并另行记录。
5. **CertRegionId 省略时的默认行为**：证书详情无地域字段；省略透传，跨地域失败时显式 cn-hangzhou，live 实证。
6. **自签证书接受度**：ACR 绑定是否接受自签 CA 证书未文档化；live 实证，备选公信证书已就绪（`<cert-id-alt1>` / `<cert-id-alt2>`）。
7. **海外地域自定义域名支持**：ap-southeast-1 企业版实例自定义域名功能可用性无地域限制文档；live 实证（create 绑定失败则诊断）。
8. **BSS 新购/退订全路径**：只读询价已实证可购；真实 CreateInstance→RUNNING 与 RefundInstance→absent 全路径 live 实证（#147 已实证 RefundInstance 可达性，无产品支持限制）。

## 来源

- [CreateInstanceCustomizedDomain - 创建实例自定义域名](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createinstancecustomizeddomain)（请求参数、授权信息、错误码，2026-12-14 抓取核实）
- [GetInstanceCustomizedDomain - 查询实例自定义域名](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getinstancecustomizeddomain)（请求/返回参数、授权信息，2026-12-14 抓取核实）
- Update/Delete 官方帮助中心 slug 404（2026-12-14 实测，2026-12-21 复核仍未发布）；契约依据固定元数据锁：[UpdateInstanceCustomizedDomain.json](https://github.com/aliyun/aliyun-openapi-meta/blob/674230d8a80b7797a10cf5cebce4a5f529796577/canonical/cr/2018-12-01/UpdateInstanceCustomizedDomain.json)（与本地准备元数据逐字节一致）、[DeleteInstanceCustomizedDomain.json](https://github.com/aliyun/aliyun-openapi-meta/blob/674230d8a80b7797a10cf5cebce4a5f529796577/canonical/cr/2018-12-01/DeleteInstanceCustomizedDomain.json)（`make metadata-check` 对 manifest 哈希离线校验通过）
- OpenAPI Explorer：[UpdateInstanceCustomizedDomain](https://api.aliyun.com/api/cr/2018-12-01/UpdateInstanceCustomizedDomain)、[DeleteInstanceCustomizedDomain](https://api.aliyun.com/api/cr/2018-12-01/DeleteInstanceCustomizedDomain)
- [官方 cr 2018-12-01 API 元数据 api-docs.json](https://api.aliyun.com/meta/v1/products/cr/versions/2018-12-01/api-docs.json)（2026-12-21 抓取，sha256 f8ad8207236ca5e165839a8b1ad62e4773ad4632f42d2b4436f992915a2b041a）：ram.ramActions 与 UpdateInstanceCustomizedDomain / DeleteInstanceCustomizedDomain 的 ramActions 收录授权项 `cr:UpdateInstanceCustomizedDomain` / `cr:DeleteInstanceCustomizedDomain`，authLevel=resource，资源类型 Instance `acs:cr:{#regionId}:{#accountId}:instance/{#InstanceId}`，无条件关键字、无关联操作
- [通过自定义域名访问容器镜像服务企业版实例](https://help.aliyun.com/zh/acr/user-guide/use-a-custom-domain-name-to-access-a-container-registry-enterprise-edition-instance)（经济版不支持、已备案域名、SSL 证书 TLS1.1/1.2、云解析、RAM 角色前置，2026-12-14 抓取核实）
- [配置使用自定义域名时的RAM访问控制](https://help.aliyun.com/zh/acr/user-guide/grant-permissions-to-a-ram-role-before-you-use-a-custom-domain-name)（AliyunContainerRegistryCustomizedDomainRole、AliyunYundunCertReadOnlyAccess、信任 cr.aliyuncs.com，2026-12-14 抓取核实）
- [未备案域名解析至不同地区是否可以访问？](https://help.aliyun.com/zh/icp-filing/not-for-the-record-dns-can-access-to-different-areas)（非中国内地服务器无需工信备案、需公安备案，2026-12-15 抓取核实）
- [ICP备案FAQ](https://help.aliyun.com/zh/icp-filing/basic-icp-service/support/faq-about-icp-filing-preparations)（中国内地节点备案要求，2026-12-15 抓取核实）
- 只读探针证据（2026-12-15，本机 ARUN，STS pin 核对）：私有执行记录目录 `<probe-evidence-dir>`（ecctl-237-plan-r2：sts-identity.json、cas-list-cert.json、cas-cert-detail-<cert-id-a>.json、ram-role-customdomain.json、ram-role-policies.json、bss-price-sg.json、cr-get-absent-domain.json）
- 固定元数据锁 `aliyun/aliyun-openapi-meta@674230d8a80b7797a10cf5cebce4a5f529796577`（cr/2018-12-01，119 操作）
- 先例：`docs/design/acr/repository.md`（cr 业务码归一、update 必填透传、毫秒时间戳）、`docs/design/acr/instance.md`（共享实例与地域绑定）、`specs/ack/policy-instance.yaml` / `specs/rg/policy-version.yaml`（嵌套资源与无级联 delete）
