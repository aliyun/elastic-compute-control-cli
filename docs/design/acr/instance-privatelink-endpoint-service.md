# acr.instance.privatelink-endpoint-service 资源设计

来源：[Issue #239](https://github.com/aliyun/elastic-compute-control-cli/issues/239)，承接 #147。在已有 `acr` 产品下新增嵌套资源，按实例与 ServiceId 管理 ACR 企业版实例的 PrivateLink 终端节点服务（开通、状态查询、token 分页列表、删除）。基线 `origin/main` `ea4b6b4052f2aae8a5de9d0b49156f9e3b46c143`；实现基于元数据候选 revision `ac4af8ef6f91fa5171a958d8ed5a9cee5c91644c`（上游 master，已含全部 8 个 ACR PrivateLink 接口）。

## 资源身份与 CLI 作用域

- 规范 ID：`acr.instance.privatelink-endpoint-service`；`parent: instance`；spec 文件 `specs/acr/privatelink-endpoint-service.yaml`（`schema_version: 2`，`product: acr`，`api_product: cr`，`kind: regional`）。命令、schema 自省与文档索引保留完整嵌套路径，不压平。
- 命令形态：`ecctl acr instance privatelink-endpoint-service <action> [service-id] --instance <cri-id>`。长资源名设产品内别名 `creps`（ServiceId 稳定前缀 `creps-`，如 `creps-7da1ad476b7349****`）；别名只作输入捷径，canonical 名不变。兄弟资源 #240 终端节点连接 ID 前缀为 `crep-`，两者别名不冲突。
- identity：`field: id`，`prefix: creps-`，probe 映射 `id: $.ServiceId`；`output_root` one `privatelink_endpoint_service` / many `privatelink_endpoint_services`（沿 `ecs launch-template` 多词资源 snake_case 约定）。
- 生命周期：create 开通（异步，PENDING/CREATING/VERIFYING → RUNNING，FAILED 为失败态）；delete 关闭（DELETING → 不存在）。状态枚举以固定元数据为准：`PENDING/CREATING/VERIFYING/RUNNING/DELETING/FAILED`。本 API 族无修改类接口，不实现 update。
- 公开面资源，非隐藏面。地域随 profile 解析（`$context.region`），实例必须与调用地域一致。

## `ecctl acr instance privatelink-endpoint-service create`

开通实例的终端节点访问控制，创建 PrivateLink 终端节点服务。

- API：`CreatePrivateLinkEndpointService`（cr `2018-12-01`，RPC POST，HTTPS）。参数全部为 query：`InstanceId`（string，必填）、`ModuleName`（string，必填，枚举仅 `Registry`）。无条件必填项；无 ClientToken。响应：`ServiceId`、`Status`、`Code`、`RequestId`、`Success`。
- CLI 输入：`--instance`（必填，ACR 企业版实例 ID）；`--module-name`（默认 `Registry`，spec `default`，当前唯一合法值，为未来模块保留显式覆盖）；controls `no_wait`、`timeout`。
- workflow：binding `create_privatelink_endpoint_service`（`id_from: $.ServiceId`，`request_id_from: $.RequestId`，`require_all` InstanceId/ModuleName）→ wait `running_after_create`（probe `detail`，target `RUNNING`，pending `PENDING/CREATING/VERIFYING`，failure `FAILED`，interval 5s，timeout 600s，`wait_unless: input.no_wait`）→ probe `detail` as final → emit。默认同步等待 RUNNING 并回读资源视图；`--no-wait` 返回创建时状态。
- 输出：`actions[]`（含 CreatePrivateLinkEndpointService 与回读 request_id）+ 最新服务视图；不输出顶层 request_id。
- 原始错误透传进 `actions[]`：`EndpointService.AlreadyExists`（同一模块仅一个服务，400）、`OperationDenied.InstanceAccess`（白名单未开通或实例访问配置不可修改，400）、`Forbidden.CreateServiceLinkedRole`（服务关联角色创建被拒，403）、`Instance.NotFound`（404）、`InvalidParameter.InstanceId/ModuleName`（400）。不做幂等伪装：AlreadyExists 原样报错，不自动改为 get。

## `ecctl acr instance privatelink-endpoint-service delete`

关闭实例的终端节点访问控制，删除终端节点服务。

- API：`DeletePrivateLinkEndpointService`（RPC POST）。query：`InstanceId`（必填）、`ServiceId`（必填）。响应仅 `Code/RequestId/Success`，无状态字段，删除结果以回读为准。
- CLI 输入：位置参数 `<service-id>`（必填）+ `--instance`（必填）；controls `force`（默认 false）、`no_wait`、`timeout`。
- `--force=false` 安全默认：delete binding 的 before hook `ensure_privatelink_endpoint_service_empty` 调 `ListPrivateLinkEndpoints`（InstanceId + ServiceId，MaxResults=1）预检，`TotalCount>0` 时以客户端 `DependencyViolation`（exit 2）拒绝，不调用 DeletePrivateLinkEndpointService，不隐式删除任何终端节点；`--force` 跳过预检，显式接受服务端行为。预检与删除是两次独立 API 调用，存在竞态窗口（与 acr.namespace 先例一致，spec 描述中明示）。hook 以 `api_calls` 登记 ListPrivateLinkEndpoints preflight 供 drift 覆盖。
- 双 binding 形态沿 namespace 先例：`delete_privatelink_endpoint_service`（before hook，`unless: input.force`）与 `delete_privatelink_endpoint_service_force`（`when: input.force`），同一 API。
- workflow：binding → wait `absent_after_delete`（probe `detail`，target `absent`，pending `DELETING`，interval 2s，timeout 300s）；Get 返回 404 `EndpointService.NotFound` 视为 absent。`--no-wait` 跳过等待。
- 原始错误透传：`EndpointService.NotFound`（404，单资源 delete 明确 ID，归一 NotFound exit 4）、`OperationDenied.InstanceAccess`（400）、`Instance.NotFound`（404）、`InvalidParameter.*`（400）。官方 Delete 错误码未列依赖冲突码，服务端对仍有终端节点时的行为未证实，故预检是 CLI 侧保守防线。
- 本条「delete 预检转译」需登记到 `docs/design/cli-design-rules.md` 第 7 节 API 转译，随本设计一并人工 review。

## `ecctl acr instance privatelink-endpoint-service get`

- API：`GetPrivateLinkEndpointService`（RPC POST）。query：`InstanceId`（必填）、`ServiceId`（必填）。默认主详情 API，无 `--with-*` 附加详情。
- CLI：位置参数 `<service-id>` + `--instance`（必填）。
- probe `detail` 字段映射（snake_case）：`id: $.ServiceId`、`status: $.Status`、`instance: $.InstanceId`、`module_name: $.ModuleName`、`create_time: $.CreateTime`、`modify_time: $.ModifyTime`（int64 毫秒时间戳，原样输出）、`zones: $.Zones`。`Zones` 是字符串数组，每项为 JSON 对象字符串（如 `{"cn-shanghai-a":"vsw-xxx"}`），按原始形态透传，不做二次解析或结构转译。
- 404 `EndpointService.NotFound` / `Instance.NotFound` → NotFound exit 4。

## `ecctl acr instance privatelink-endpoint-service list`

- API：`ListPrivateLinkEndpointServices`（RPC POST）。query：`InstanceId`（必填）、`NextToken`（可选）、`MaxResults`（可选，1~30，默认 30）。仅 token 分页，无 PageNumber/PageSize，无筛选参数。
- CLI：`--instance`（必填）；`--limit` 默认 30（API 最大值小于 100，取 API 最大值）；`--next-token` 在参数分类中紧跟 `--limit`。不设计 `--filter` 键（API 无筛选参数），不暴露 `--page`。
- probe `list` 映射：`items: $.Services`、`total: $.TotalCount`、`request_id: $.RequestId`、`id: $.ServiceId`、`state: $.Status`；item 字段 `id/status/instance/module_name/create_time/modify_time`。
- 输出：`privatelink_endpoint_services[]` + `pagination`（`limit/returned/has_more/next_token`）+ 顶层 `total`（API 返回有意义的 TotalCount）。无下一页时不输出 `next_token`；不输出 `page/next_page`。
- 原始错误透传：`InvalidParameter.NextToken`、`ExpiredParameter.NextToken`、`InvalidPageQuery`、`InvalidArgument`（400）、`Instance.NotFound`（404）。

## 权限与计费前提

- RAM 权限点（官方授权信息）：`cr:CreatePrivateLinkEndpointService`（resource 级，`acs:cr:{region}:{account}:instance/{InstanceId}/privatelinkendpointservice/*`）、`cr:GetPrivateLinkEndpointService` / `cr:DeletePrivateLinkEndpointService`（`.../privatelinkendpointservice/{ServiceId}`）、`cr:ListPrivateLinkEndpointServices`（instance 级）；delete 预检另需 `cr:ListPrivateLinkEndpoints`。
- 前提（官方用户文档）：ACR 企业版实例；实例所在地域支持 PrivateLink；**终端节点访问控制按白名单开放，需提交工单加入白名单**；跨账号场景目标账号需服务关联角色 `AliyunServiceRoleForContainerRegistryAccessCustomerPrivateLink`（Create 报 `Forbidden.CreateServiceLinkedRole` 即此类权限缺失）。
- 计费：开通终端节点访问控制不收费，但占用实例 1 个专有网络访问额度；终端节点产生流量后按 PrivateLink 标准计费（终端节点属 #240，本资源不创建终端节点，不产生 PrivateLink 流量费）。

## 兼容性

- 纯新增资源，不改任何已合入资源的行为与输出；CLI 能力面仅新增本资源四个操作。
- 元数据锁更新：`674230d8a80b7797a10cf5cebce4a5f529796577` → `ac4af8ef6f91fa5171a958d8ed5a9cee5c91644c`（`make metadata-sync METADATA_ARCHIVE=<tar.gz> METADATA_REVISION=<40hex>`）。cr 2018-12-01 操作数 119→127，差值恰为 8 个 PrivateLink 接口（本资源 4 个 Service + #240 4 个 Endpoint）；全快照 363→364 产品（新增 agentices）、27615→27932 操作。
- 完整 `specdrift compare` 差异报告（base/candidate 固定、binding/probe 口径）已核验：1700 条字段差异中 1699 条为 `importance_score` 非语义评分变化；唯一语义差异为 vpc vswitch `probe:list` DescribeVSwitches 响应新增 `Ipv6Only`（additive，compatible，无需 spec 改动）；acr 的 67 条差异全部为 importance_score，现有 acr 绑定零语义影响；32 条 skipped bindings 全部为 sandbox non-POP provider，与本候选无关。
- drift baseline 按增量先例：`bin/specdrift detect -spec-dir specs` 取 missing 叶子逐个登记，不全量重建；`detect -check` 须全 0。新绑定（4 个 Service API + ListPrivateLinkEndpoints preflight）随 spec 登记。
- 共享文件与合并顺序：本项与 #240 共享元数据锁、`pkg/spec/catalog_generated.go`、drift baseline 与 `e2e/coverage.yaml`；先合入者落地共享文件，后者从最新 `origin/main` rebase，仅增量修改本资源文件，避免重复修改已交付共享文件。#240 依赖本资源（终端节点连接需要服务已开通），本项不依赖 #240。
- `make generate` 再生成 catalog 并提交；参考文档由 `make build && npm --prefix website run gen:reference` 生成（`website/docs/reference/resources/acr/instance-privatelink-endpoint-service.md`）。

## 验证与清理（E2E）

- 执行端：本机 ARUN；身份为测试 profile（External credential_process，私有 `ECCTL_ALIYUN_CONFIG_PATH`，pin AccountId/RAMUser，真实值仅存本机私有配置与执行证据）；地域 cn-beijing；预算：零新增付费（开通免费、不创建终端节点）。
- 前置：忽略的 `e2e.local.yaml` 声明 `prerequisites` `acr.instance`（mode=lookup，共享 Enterprise_Basic RUNNING 实例，沿 namespace/repository 用例先例）。**严禁删除或变配该共享实例**；本资源 create/delete 只开关该实例的终端节点访问控制，不改实例规格与计费。
- 只读预检（live 前）：`ecctl acr instance privatelink-endpoint-service list --instance <shared>` 验证白名单与功能可用性；若白名单未开通、地域未发布或专有网络额度不足（create 报 `OperationDenied.InstanceAccess`），live 受阻交维护者，不擅自修改共享实例的既有访问配置腾挪额度。
- 用例 `cases/acr/privatelink-endpoint-service-lifecycle.yaml`（注册表键 `acr/privatelink-endpoint-service`，沿 rg/version 嵌套资源先例；`requires_prerequisites: [acr.instance]`，serial）：
  1. create：断言 `actions[]` 含 CreatePrivateLinkEndpointService、回读 `status=RUNNING`、`id` 前缀 `creps-`、`module_name=Registry`；capture `service_id`；teardown `delete <service-id> --instance <shared> --force`。
  2. get：断言 id/status/instance/module_name 与 create 一致。
  3. list：`--limit 1` token 分页，断言 `pagination.limit=1`、`next_token` 形态与本页包含/可达本服务；按 `--next-token` 翻页回读本服务。
  4. delete（默认 force=false）：预检无关联终端节点后删除，等待 absent。
  5. get 已删除服务：断言 exit 4 NotFound。
- 清理顺序：先删本 run 创建的服务（teardown 兜底 `--force`）→ 回读 absent 确认；共享实例与其既有配置零改动；清理 journal 仅 replay 本 run 的 ecctl delete 命令。
- 门禁：`make -C e2e lint`；公共面 runner `--ecctl-bin e2e/bin/ecctl-public --surface public`；离线覆盖整个匹配能力面；live 只跑本资源四个操作及必要依赖，逐项 `live-pass`、无新增 offline/invalid；基线 offline 例外按原记录。
- 离线验证：`make metadata-prepare`、`make test`、`make lint`（含 specgen -check 与 specdrift）、schema 自省断言嵌套 ID 与 parent、参考文档生成与 website 测试。

## 暂不进入主命令面的 API

- `CreatePrivateLinkEndpoint` / `GetPrivateLinkEndpoint` / `ListPrivateLinkEndpoints` / `DeletePrivateLinkEndpoint`：终端节点连接管理，属 #240 `acr.instance.privatelink-endpoint` 独立工作项；本资源仅将 `ListPrivateLinkEndpoints` 用作 delete 预检（api_calls 登记，不生成命令）。
- 本 API 族无 update/修改类接口；无询价、废弃接口。

## 来源

- [Issue #239](https://github.com/aliyun/elastic-compute-control-cli/issues/239)（维护者 xiao201208，COLLABORATOR）。
- 官方 API 文档（cr 2018-12-01）：[CreatePrivateLinkEndpointService](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createprivatelinkendpointservice)、[GetPrivateLinkEndpointService](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getprivatelinkendpointservice)、[ListPrivateLinkEndpointServices](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listprivatelinkendpointservices)、[DeletePrivateLinkEndpointService](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deleteprivatelinkendpointservice)。
- OpenAPI Explorer 官方元数据（已逐接口核对参数、必填项、枚举、错误码与 RAM 授权）：[Create](https://api.aliyun.com/meta/v1/products/cr/versions/2018-12-01/apis/CreatePrivateLinkEndpointService/api.json)、[Get](https://api.aliyun.com/meta/v1/products/cr/versions/2018-12-01/apis/GetPrivateLinkEndpointService/api.json)、[List](https://api.aliyun.com/meta/v1/products/cr/versions/2018-12-01/apis/ListPrivateLinkEndpointServices/api.json)、[Delete](https://api.aliyun.com/meta/v1/products/cr/versions/2018-12-01/apis/DeletePrivateLinkEndpointService/api.json)。
- [终端节点访问控制用户文档（白名单、地域、SLR、配额与计费）](https://help.aliyun.com/zh/acr/user-guide/configuring-access-control-for-endpoint-nodes)。
- 固定元数据：`aliyun/aliyun-openapi-meta` 候选 revision `ac4af8ef6f91fa5171a958d8ed5a9cee5c91644c`（ssh ls-remote 核实为 master HEAD；codeload 归档逐文件核对 8 个 PrivateLink 接口契约）；base revision `674230d8a80b7797a10cf5cebce4a5f529796577`（仓库当前锁）。