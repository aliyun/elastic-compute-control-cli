# acr instance scan-rule

资源：ACR 扫描规则（企业版实例内的镜像漏洞扫描 / 内容分析规则）

优先级：P1（ACR 扩展首批，承接 #147）

别名：`sr`

canonical ID：`acr.instance.scan-rule`（嵌套资源，parent=instance）；`kind=regional`；API 产品 `cr`，版本 `2018-12-01`，RPC 风格。依据固定元数据锁 aliyun-openapi-meta@674230d8a80b7797a10cf5cebce4a5f529796577（`internal/openapimeta/manifest.json`）与官方文档逐项核对，CreateScanRule/GetScanRule/ListScanRule/UpdateScanRule/DeleteScanRule 五个操作均在锁内元数据中。

本文件描述 `ecctl acr instance scan-rule` 的 interface 级命令设计：每个操作对应哪些 ACR API、参数契约与输出归一；不展开完整 flag 与输出结构。

## 资源身份与 CLI 作用域

- 嵌套资源命令：`ecctl acr instance scan-rule <action> [scan-rule-id] --instance <cri-id>`。命令、schema ID 与文档索引保留完整 `acr.instance.scan-rule` 路径，不压平为 `acr.scan-rule`；`scan-rule` 不是父资源 `acr instance` 的 action，无 schema 歧义。
- spec 文件 `specs/acr/instance-scan-rule.yaml`（`resource: scan-rule`、`parent: instance`，沿用 `specs/ack/policy-instance.yaml` 先例）；`specs/acr/product.yaml` 的 resources 列表追加 `instance-scan-rule`。
- 身份：`identity.field=id`，前缀 `crscnr-`（ScanRuleId）；`output_root` one=`scan_rule`、many=`scan_rules`。
- 父引用 `--instance` 在所有操作必填，映射 `InstanceId`。get/update/delete 用位置参数 `[scan-rule-id]`；create 用 `--rule-name`（目标尚不存在）。
- 生命周期：create/update 为同步接口，无异步任务 ID，mutation 默认回读 GetScanRule 资源视图；delete 默认等待 absent（GetScanRule 返回不存在），支持 `--no-wait`/`--timeout`。
- 用户可见文案走 `pkg/i18n` message ID；stdout snake_case，不泄漏 PascalCase 包装层。

## `ecctl acr instance scan-rule create`

调用 API：

- [CreateScanRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createscanrule)：创建扫描或内容分析规则。
- [GetScanRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getscanrule)：创建后回读资源视图。

参数契约（官方文档与固定元数据一致）：

- 必填：`InstanceId`（`--instance`）、`RuleName`（`--rule-name`，1-256 字符）、`ScanScope`（`--scan-scope`，枚举 INSTANCE/NAMESPACE/REPO）、`TriggerType`（`--trigger-type`，枚举 MANUAL/AUTO）、`RepoTagFilterPattern`（`--repo-tag-filter-pattern`，触发扫描的 tag 匹配正则）。
- 可选：`ScanType`（`--scan-type`，枚举 VUL/SBOM，云侧默认 VUL）、`Namespaces`（`--namespaces`，JSON 字符串数组，元数据 `param_style=json`）、`RepoNames`（`--repo-names`，JSON 字符串数组，`param_style=json`）。
- 条件必填/互斥（官方文档原文，由 `validate_scan_scope` before hook 客户端校验，见「条件校验 hook」节）：
  - `ScanScope=INSTANCE`：Namespaces、RepoNames 必须为空；
  - `ScanScope=NAMESPACE`：Namespaces 不能为空，RepoNames 必须为空；
  - `ScanScope=REPO`：Namespaces 必须恰好一个，RepoNames 不能为空。
- 响应：`RequestId`、`Code`、`ScanRuleId`；`id_from=$.ScanRuleId`。官方示例 `Code: 0`（integer），元数据示例 `"success"`，两处类型不一致：CLI 原样透传，成功判定以 HTTP 成功 + ScanRuleId 返回为准，实际值记入 live 观察。
- 权限 `cr:CreateScanRule`，ARN `acs:cr:{region}:{account}:instance/{instanceId}/scanrule/*`。
- `TriggerType=AUTO` 会在镜像推送时自动发起扫描；E2E 对 INSTANCE 级规则使用 MANUAL，避免影响共享实例上的其他用例。

## `ecctl acr instance scan-rule update`

调用 API：

- [UpdateScanRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-updatescanrule)：更新扫描规则。
- [GetScanRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getscanrule)：更新后回读。

官方接口说明原文：「此 API 白名单开放，请提交工单获取支持。」

参数契约：

- 必填：`InstanceId`、`ScanRuleId`（位置参数）、`RuleName`、`ScanScope`、`TriggerType`、`RepoTagFilterPattern`。API 为全量替换语义（四个业务字段均标必填），CLI 将这四个字段全部设为 required，不做隐式 read-modify-write，不隐式补齐未传字段。
- 可选：`Namespaces`/`RepoNames`（条件校验同 create）。
- 请求无 `ScanType` 参数：扫描类型不可经 update 修改；需要变更类型时删除后重建，文档如实说明。
- 白名单拒绝时原样透传云侧错误：exit 2，`actions[]` 保留原始 code/message/request_id，不做 CLI 侧转译、降级或重试。验收以此区分「云侧权限限制」与「CLI 错误」：CLI 错误表现为 exit 1 的参数/校验错误且不产生云 API 调用。
- 响应：`RequestId`、`Code`、`ScanRuleId`（Code 类型不一致同 create，live 观察）。
- 权限 `cr:UpdateScanRule`，ARN `instance/{instanceId}/scanrule/{scanRuleId}`。

## `ecctl acr instance scan-rule delete`

调用 API：

- [DeleteScanRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deletescanrule)：删除扫描规则。

参数契约：官方文档与元数据将 `InstanceId`/`ScanRuleId` 均标可选，但二者是定位规则的自然键；CLI 恒发两者（位置参数 id + 必填 `--instance`），不暴露无键删除。

删除语义：仅删除自动化扫描规则本身，不级联删除镜像、命名空间或已有扫描结果，无破坏性级联，因此不设 `--force` 预检（对照 namespace/repository 的级联语义）。默认等待 absent（GetScanRule 返回不存在），`--no-wait`/`--timeout` 可控；emit `deleted: true`。权限 `cr:DeleteScanRule`，ARN `instance/{instanceId}/scanrule/{scanRuleId}`。

## `ecctl acr instance scan-rule get`

调用 API：

- [GetScanRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getscanrule)：查询规则详情。

参数契约：必填 `InstanceId` + `ScanRuleId`（1-100 字符）。

输出字段（`$.ScanRule` 映射）：`id`、`instance`、`rule_name`、`scan_scope`、`trigger_type`、`namespaces`、`repo_names`、`repo_tag_filter_pattern`、`scan_type`、`create_time`、`update_time`。

文档质量注意：GetScanRule 响应对 `TriggerType`（ALL/TAG_LIST/TAG_REG_EXP）与 `ScanType`（cve/sca）的描述与请求枚举（MANUAL/AUTO、VUL/SBOM）及示例值（AUTO/SBOM）不一致，疑似沿用事件规则文档。以请求枚举为权威口径，输出原样透传，live 观察记录实际返回值。`CreateTime`/`UpdateTime` 元数据标 int64，List 文档注明 UNIX 毫秒时间戳，Get 文档示例异常；原样透传，live 观察确认单位。

不存在时归一 `NotFound`（exit 4），原始云错误码保留在 `actions[]`；具体错误码以 live 观察为准并写入 probe absent 规则。权限 `cr:GetScanRule`。

## `ecctl acr instance scan-rule list`

调用 API：

- [ListScanRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listscanrule)：列出实例内扫描规则。

参数契约与分页：

- `InstanceId` 文档/元数据标可选；CLI 嵌套资源恒发（`--instance` 必填）。
- 仅 page 分页（`PageNo`/`PageSize`，无 NextToken）→ 暴露 `--page`/`--limit`，不暴露 `--next-token`。`--limit` 默认 100；PageSize 上限文档未给出，live 观察实际接受值。
- 筛选全部走 `--filter`：`scan-type=VUL|SBOM`（→`ScanType`）。云侧默认 VUL：不传 filter 时只返回漏洞扫描规则；查看内容分析规则必须显式 `--filter scan-type=SBOM`；API 无 ALL 取值。文档与帮助文案如实说明该默认行为。
- API 无 RuleName 过滤参数；按名称查找由调用方对结果做客户端过滤，E2E 成员断言同样走客户端 jsonpath。

输出：`TotalCount` 为 integer（与 ListNamespace 的字符串不同，无需转换）→ `total`；分页输出 `pagination.page`/`next_page`/`has_more`。列表项字段同 get（List 响应项无 `InstanceId`，输出 `instance` 取自输入）。权限 `cr:ListScanRule`（访问级别 get，ARN `instance/{instanceId}/scanrule/*`）。

## 条件校验 hook 与转译登记

- `validate_scan_scope`：create/update binding 的 before hook（`specs/acr/scan-rule.go`，沿用 `specs/hooks.go` 注册机制）。spec 的 `require_when`/`conflicts` 仅支持字段存在性条件，无法表达「ScanScope 取某值时字段必填/禁填/数组长度」的值条件约束，按仓库指令用 Go hook 承担 spec 无法表达的校验。
- 校验规则即 create 节三条；违反时返回客户端错误（exit 1，`pkg/i18n` message ID），不调用云 API。不改变云 API 行为，不吞云侧错误。
- 实施时将该客户端校验登记到 [cli-design-rules.md](../cli-design-rules.md) 转译登记节；本设计审批即其人工 review。

## 权限与计费前提

- 前提：已有 ACR 企业版实例（付费资源）。本资源不创建、删除或变配实例；扫描规则本身免费。`AUTO` 触发会在镜像推送时自动发起扫描（扫描能力为企业版自带）。
- UpdateScanRule 需白名单（提交工单开通）；测试身份未加白时按 update 节的透传断言验收，不视为 CLI 缺陷。
- RAM 权限点：`cr:CreateScanRule`/`cr:GetScanRule`/`cr:ListScanRule`/`cr:UpdateScanRule`/`cr:DeleteScanRule`，资源 ARN 见各操作节。

## 兼容性

- 纯新增嵌套资源：不修改既有资源的 schema、flag、输出与错误行为；共享面（`specs/acr/product.yaml`、`pkg/spec/catalog_generated.go`、`e2e/coverage.yaml`）只追加不重写已交付内容。
- 改 specs 后运行 `make generate` 并提交生成物；离线阶段跑 spec lint 与全能力面检查，确认既有 binding/probe 不受影响。
- live delta 仅本资源 5 个新操作；`acr/instance` 维持既有 E2E exclusion（付费 create/delete，维护者批准撤出自动化），本资源只复用其 lookup-only 前置实例，不触碰该 exclusion。
- 交付物：资源规格、本设计、中文资源参考文档 `website/i18n/zh-Hans/docusaurus-plugin-content-docs/current/reference/resources/acr/instance-scan-rule.md`、生命周期 E2E 用例；合并评审通知附中文资源文档链接。

## 验证与清理（E2E）

- 用例 `e2e/cases/acr/scan-rule-lifecycle.yaml`，surface public，`requires_prerequisites: [acr.instance]`（cn-beijing region profile 的受保护 lookup 实例，永不创建/删除/变配）。执行端：现有获准 E2E runner，与 namespace/repository 用例同一测试身份（可信 STS pin）、地域来自私有配置；live 前先 `make -C e2e lint`。
- 本次运行专属依赖由执行 Agent 自建自清：2 条扫描规则 + 1 个命名空间（均免费），名称带 run 前缀；清理顺序：扫描规则 → 命名空间；清理 journal 确认。预算上限即上述资源，无付费创建。
- 步骤与断言：
  1. create INSTANCE+MANUAL 规则（`--repo-tag-filter-pattern '^<prefix>-.*'`）→ `id` 前缀 `crscnr-`，回读 `scan_scope=INSTANCE`、`trigger_type=MANUAL`、`scan_type=VUL`（默认值观察）、pattern 一致；`actions[]` 含 CreateScanRule；teardown delete。
  2. get → 字段与 create 输入一致。
  3. list `--limit 1` → `pagination.limit/returned` 与 `has_more` 断言；默认 list（VUL）经客户端成员断言包含该规则。
  4. update 改 `--rule-name`/`--repo-tag-filter-pattern`（其余必填字段原值重发）→ 成功路径断言回读新值；若云侧白名单拒绝，断言 exit 2 且 `actions[]` 保留原始云错误码（无 CLI 转译）。两种结局均满足验收，记录实际结局与错误码。
  5. create NAMESPACE+AUTO+SBOM 规则（`--namespaces '["<run-ns>"]' --scan-type SBOM`，命名空间为本 run 自建）→ 条件参数与 SBOM 行为验证；`list --filter scan-type=SBOM` 成员断言。若实例不支持 SBOM，记录云错误后改 VUL 做一次诊断重跑（遵守每操作三轮上限）。
  6. 客户端校验负例：NAMESPACE 缺 `--namespaces`、REPO 传两个 namespace → exit 1，无云 API 调用。
  7. delete 两条规则 → get 归一 `NotFound`（exit 4）确认 absent；随后删除命名空间并确认清理。

## 待核实契约（live 观察项，不阻塞设计）

- 各操作 `Code` 的实际类型与成功值（文档 integer 0 vs 字符串 "success"）。
- `CreateTime`/`UpdateTime` 实际单位（List 文档 UNIX 毫秒；Get 文档示例异常）。
- `PageSize` 实际上限与默认值；不存在 ScanRuleId 的云错误码（get/delete absent 规则）。
- 测试身份 UpdateScanRule 白名单实际行为；共享实例对 SBOM 的支持。

## 暂不进入主命令面的 API

- 扫描任务/扫描结果类 API 不属于本 Issue 的五接口范围，不在本资源暴露；后续需求另行立项。

## 来源

- Issue：https://github.com/aliyun/elastic-compute-control-cli/issues/244
- [CreateScanRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createscanrule)、[GetScanRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getscanrule)、[ListScanRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listscanrule)、[UpdateScanRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-updatescanrule)、[DeleteScanRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deletescanrule)（2026-12-14 经 waza:read 本地抓取核对）
- 固定元数据锁 aliyun-openapi-meta@674230d8a80b7797a10cf5cebce4a5f529796577（`internal/openapimeta/manifest.json`，cr/2018-12-01 canonical JSON）
- 先例：`docs/design/acr/namespace.md`、`docs/design/acr/repository.md`、`specs/ack/policy-instance.yaml`、`e2e/cases/acr/namespace-lifecycle.yaml`