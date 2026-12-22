# acr.instance.privatelink-endpoint-service 资源设计

来源：[Issue #239](https://github.com/aliyun/elastic-compute-control-cli/issues/239)，承接 #147。在已有 `acr` 产品下新增嵌套资源，按实例与 ServiceId 管理 ACR 企业版实例的 PrivateLink 终端节点服务（开通、状态查询、token 分页列表、删除）。基线 `origin/main` `2caace0bbe4bb079c35c648458a032066786de8d`；实现基于元数据候选 revision `ac4af8ef6f91fa5171a958d8ed5a9cee5c91644c`（上游 master，已含全部 8 个 ACR PrivateLink 接口）。

## 资源身份与 CLI 作用域

- 规范 ID：`acr.instance.privatelink-endpoint-service`；`parent: instance`；spec 文件 `specs/acr/instance-privatelink-endpoint-service.yaml`（`schema_version: 2`，`product: acr`，`api_product: cr`，`kind: regional`；嵌套资源文件名按仓库约定 `<parent>-<resource>.yaml`，沿 rg/policy-version、ack/inspect-config 先例，由 `pkg/spec/loader.go` LoadResourceWithParent 与 `specs/lint_test.go` TestSpecLintResourceMatchesFileName 强制）。命令、schema 自省与文档索引保留完整嵌套路径，不压平。
- 命令形态：`ecctl acr instance privatelink-endpoint-service <action> [service-id] --instance <cri-id>`。长资源名在 spec 显式声明产品内别名 `aliases: [creps]`（沿 acr.namespace `ns`、acr.repository `repo` 先例；ServiceId 稳定前缀 `creps-`，如 `creps-7da1ad476b7349****`），如 `ecctl acr instance creps list --instance <cri-id>`；别名只作输入捷径，schema 自省与参考文档保留 canonical 名。get 动作沿兄弟资源保留 `show/describe` 别名。兄弟资源 #240 终端节点连接 ID 前缀为 `crep-`，两者别名不冲突。
- identity：`field: id`，`prefix: creps-`，probe 映射 `id: $.ServiceId`；`output_root` one `privatelink_endpoint_service` / many `privatelink_endpoint_services`（沿 `ecs launch-template` 多词资源 snake_case 约定）。
- 生命周期：create 开通（异步，PENDING/CREATING/VERIFYING → RUNNING，FAILED 为失败态）；delete 关闭（DELETING → 不存在）。状态枚举以固定元数据为准：`PENDING/CREATING/VERIFYING/RUNNING/DELETING/FAILED`。本 API 族无修改类接口，不实现 update。
- 公开面资源，非隐藏面。地域随 profile 解析（`$context.region`），实例必须与调用地域一致。

## `ecctl acr instance privatelink-endpoint-service create`

开通实例的终端节点访问控制，创建 PrivateLink 终端节点服务。

- API：`CreatePrivateLinkEndpointService`（cr `2018-12-01`，RPC POST，HTTPS）。参数全部为 query：`InstanceId`（string，必填）、`ModuleName`（string，必填，枚举仅 `Registry`）。无条件必填项；无 ClientToken。响应：`ServiceId`、`Status`、`Code`、`RequestId`、`Success`。
- CLI 输入：`--instance`（必填，ACR 企业版实例 ID）；`--module-name`（默认 `Registry`，spec `default`，当前唯一合法值，为未来模块保留显式覆盖）；controls `no_wait`、`timeout`。
- workflow：binding `create_privatelink_endpoint_service`（`id_from: $.ServiceId`，`request_id_from: $.RequestId`，`require_all` InstanceId/ModuleName）→ wait `running_after_create`（probe `detail`，target `RUNNING`，pending `PENDING/CREATING/VERIFYING`，failure `FAILED`，interval 5s，timeout 1200s，`wait_unless: input.no_wait`）→ probe `detail` as final → emit。默认同步等待 RUNNING 并回读资源视图；`--no-wait` 返回创建时状态。
- 输出：`actions[]`（含 CreatePrivateLinkEndpointService 与回读 request_id）+ 最新服务视图；不输出顶层 request_id。
- 原始错误透传进 `actions[]`：`EndpointService.AlreadyExists`（同一模块仅一个服务，400）、`OperationDenied.InstanceAccess`（白名单未开通或实例访问配置不可修改，400）、`Forbidden.CreateServiceLinkedRole`（服务关联角色创建被拒，403）、`Instance.NotFound`（404）、`InvalidParameter.InstanceId/ModuleName`（400）。不做幂等伪装：AlreadyExists 原样报错，不自动改为 get。
- 默认 waiter 修订（R239-04，维护者 2026-12-18 批准）：`running_after_create` 默认超时 600s → 1200s（20 分钟）。依据：2026-12-17 原交付轮 live 实测 VERIFYING→RUNNING 579/546/577s（余量仅 21–53s）；2026-12-18 续办轮三轮公开 E2E create 均 >600s WaitTimeout（末态 VERIFYING，候选 spec/hook 相对 base 字节零变更，服务端当日持续变慢，非候选回归）。interval 5s、pending/failure 状态集、`--no-wait`/`--timeout` 语义均不变；delete 默认 300s 不变。

## `ecctl acr instance privatelink-endpoint-service delete`

关闭实例的终端节点访问控制，删除终端节点服务。

- API：`DeletePrivateLinkEndpointService`（RPC POST）。query：`InstanceId`（必填）、`ServiceId`（必填）。响应仅 `Code/RequestId/Success`，无状态字段，删除结果以回读为准。
- CLI 输入：位置参数 `<service-id>`（必填）+ `--instance`（必填）；controls `force`（默认 false）、`no_wait`、`timeout`。
- `--force=false` 安全默认：delete binding 的 before hook `ensure_privatelink_endpoint_service_empty` 调 `ListPrivateLinkEndpoints`（InstanceId + ServiceId，MaxResults=1）预检，仅在响应明确证明为空（TotalCount 为有效非负整数 0，Endpoints 缺失或空数组，NextToken 缺失或空串）时放行删除；其余响应一律以客户端 `DependencyViolation`（exit 2，保留 ListPrivateLinkEndpoints action 与 RequestId）拒绝（Issue #295 fail-closed 收紧），不调用 DeletePrivateLinkEndpointService，不隐式删除任何终端节点；预检调用失败同样拦截。`--force` 跳过预检，显式接受服务端行为。预检与删除是两次独立 API 调用，存在竞态窗口（与 acr.namespace 先例一致，spec 描述中明示）。hook 以 `api_calls` 登记 ListPrivateLinkEndpoints preflight 供 drift 覆盖。
- 拒绝文案按互斥条件分流（#295 R295-01，维护者 2026-12-22 评审要求：确有依赖优先）：先判「确有依赖」——`TotalCount` 解析为有效正整数（int/int64/float64 整数值/json.Number/十进制字符串），或 `Endpoints` 为可解析的非空数组（`[]any` 或 `[]map[string]any` 且 len>0）——任一命中即证明存在依赖，沿用 `DependencyViolation` 原文案（en `resource has dependencies`、zh-CN `资源存在依赖`）；仅当响应既无上述确定依赖证据、又不满足放行条件时才属「不可证空」，包括计数缺失/无效/负数/非整数或仅为 0、`Endpoints` 缺失或空数组但 `NextToken` 非空或类型不符、`Endpoints` 类型不可解析等，改用独立文案 ID `ACRPrivateLinkEndpointEmptyUnverified`（en `the ListPrivateLinkEndpoints response does not prove the endpoint service is empty; refusing to delete (use --force to skip the check)`、zh-CN `ListPrivateLinkEndpoints 响应无法证明终端节点服务为空，已拒绝删除（可用 --force 跳过预检）`）。两条件互斥、顺序固定：确有依赖优先于不可证空，即使同一响应同时含 `NextToken` 或无效计数也只报确有依赖，仅 `NextToken` 非空等无确定依赖证据的响应才用新文案。放行判定（TotalCount 有效非负整数 0 + Endpoints 缺失或空数组 + NextToken 缺失或空串）、请求形状、预检 API 调用错误的原样传递与 `--force` 语义均不变；两类拒绝的 `error.code` 均为 `DependencyViolation`、exit 2，`actions[]` 均保留 `ListPrivateLinkEndpoints` 与其 `RequestId`。文案 ID 登记于 `pkg/i18n`（en/zh-CN 双语），并按既有「通用错误码保留专属文案」路径在 `Localizer.ErrorPayload` 中按 `--lang` 输出对应语言。
- 本轮离线测试矩阵（spec 级 `specs/acr/instance_privatelink_endpoint_service_test.go` 与 CLI 级 `pkg/cli/spec_resource/acr_privatelink_endpoint_service_test.go`，精确文案断言显式选择 `--lang en`/`--lang zh-CN`）：每条拒绝用例均核对 `error.code=DependencyViolation`、exit 2、`actions[]` 仅含 `ListPrivateLinkEndpoints` 及其 `RequestId`、零 `DeletePrivateLinkEndpointService` 调用，并按上述互斥条件断言 message 与上下文。
  - 确有依赖（原文案）：`TotalCount>0`（含 `2`/`"3"`/`json.Number("2")` 等有效正整数形态）；`TotalCount=0` 或缺失/无效/负数/非整数 + `Endpoints` 非空；正常分页 `TotalCount=2` + `Endpoints` 1 条 + `NextToken` 非空（同时命中两类条件，按优先级报确有依赖）。
  - 不可证空（新文案）：仅 `NextToken` 非空或类型不符（`TotalCount` 为 `0`/`"0"` 或缺失/无效，`Endpoints` 缺失或空数组）；计数缺失/无效/负数/非整数且无有效非空列表；`Endpoints` 类型不可解析（如字符串/`nil`）且无有效正整数计数。
  - 放行：`TotalCount` 有效非负整数 0 + `Endpoints` 缺失或空数组 + `NextToken` 缺失或空串（沿用 5 种计数形态 × 5 种空形态矩阵）。
  - 预检调用失败原样传递、`--force` 跳过预检行为不变。
- 双 binding 形态沿 namespace 先例：`delete_privatelink_endpoint_service`（before hook，`unless: input.force`）与 `delete_privatelink_endpoint_service_force`（`when: input.force`），同一 API。
- workflow：binding → wait `absent_after_delete`（probe `detail`，target `absent`，pending `DELETING`，interval 2s，timeout 300s）；Get 返回 404 `EndpointService.NotFound` 视为 absent。`--no-wait` 跳过等待。
- 原始错误透传：`EndpointService.NotFound`（404，单资源 delete 明确 ID，归一 NotFound exit 4）、`OperationDenied.InstanceAccess`（400）、`Instance.NotFound`（404）、`InvalidParameter.*`（400）。官方 Delete 错误码未列依赖冲突码，服务端对仍有终端节点时的行为未证实，故预检是 CLI 侧保守防线。
- 本条「delete 预检转译」登记于 `docs/design/cli-design-rules.md` 第 7 节 API 转译，随本设计一并人工 review。#295 续办轮（R295-01/R295-03）同步后的条目全文如下，实施时整条替换既有条目：

> acr instance privatelink-endpoint-service delete --force=false: DeletePrivateLinkEndpointService 对仍有终端节点时的服务端行为未证实（官方 Delete 错误码未列依赖冲突码）。CLI 默认 `--force=false` 时在 delete binding 的 before hook 调 ListPrivateLinkEndpoints（InstanceId + ServiceId，MaxResults=1）预检，仅当响应明确证明为空（TotalCount 为有效非负整数 0、Endpoints 缺失或空数组、NextToken 缺失或空串）才放行；其余响应以客户端 `DependencyViolation`（exit 2）拒绝，不调用 DeletePrivateLinkEndpointService、不隐式删除任何终端节点。拒绝文案按互斥条件分流、确有依赖优先：TotalCount 解析为有效正整数，或 Endpoints 为可解析的非空数组，任一命中即证明确有依赖，沿用 DependencyViolation 原文案；仅当响应无上述确定依赖证据且无法证明为空（计数缺失/无效/负数/非整数或仅为 0、Endpoints 缺失或空数组但 NextToken 非空或类型不符、Endpoints 类型不可解析等）时，用独立文案 ACRPrivateLinkEndpointEmptyUnverified。确有依赖优先于不可证空：正常分页（TotalCount=2、Endpoints 1 条、NextToken 非空）与无效计数并存非空列表均报确有依赖，仅 NextToken 非空等无确定依赖证据的响应才报不可证空。两类拒绝均保留 ListPrivateLinkEndpoints action 与 RequestId，预检 API 调用错误原样传递。`--force` 跳过预检，显式接受服务端行为。预检与删除是两次独立 API 调用，存在竞态窗口（与 acr.namespace 先例一致）。预检以 api_calls 登记 ListPrivateLinkEndpoints preflight 供 drift 覆盖。该转译经 acr.instance.privatelink-endpoint-service 设计审批（docs/design/acr/instance-privatelink-endpoint-service.md）人工 review；#295 续办轮同步 fail-closed 判空与互斥文案分流后重新人工评审。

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
- 续办修订（R239-04）：仅放宽 create 默认 waiter 超时（600s→1200s），非破坏——无命令/flag/schema/exit-code 变更，`--timeout` 显式覆盖与 `--no-wait` 行为不变，仅默认等待预算延长（沿 ack/nodepool 3600s、ack/node 900s 等长 waiter 先例）。同步项：spec `waiters.running_after_create.timeout` 与 `controls.timeout` 描述（create 1200s）、`make generate` 再生成 catalog、参考页重生成（en/zh-Hans）、本设计文档与用例 runner 每步上限。
- 元数据锁更新：`674230d8a80b7797a10cf5cebce4a5f529796577` → `ac4af8ef6f91fa5171a958d8ed5a9cee5c91644c`（`make metadata-sync METADATA_ARCHIVE=<tar.gz> METADATA_REVISION=<40hex>`）。cr 2018-12-01 操作数 119→127，差值恰为 8 个 PrivateLink 接口（本资源 4 个 Service + #240 4 个 Endpoint）；全快照 363→364 产品（新增 agentices）、27615→27932 操作。
- 完整 `specdrift compare` 差异报告（base/candidate 固定、binding/probe 口径）已核验：1700 条字段差异中 1699 条为 `importance_score` 非语义评分变化；唯一语义差异为 vpc vswitch `probe:list` DescribeVSwitches 响应新增 `Ipv6Only`（additive，compatible，无需 spec 改动）；acr 的 67 条差异全部为 importance_score，现有 acr 绑定零语义影响；32 条 skipped bindings 全部为 sandbox non-POP provider，与本候选无关。
- drift baseline 按增量先例：`bin/specdrift detect -spec-dir specs` 取 missing 叶子逐个登记，不全量重建；`detect -check` 须全 0。新绑定（4 个 Service API + ListPrivateLinkEndpoints preflight）随 spec 登记。
- 共享文件与合并顺序：本项与 #240 共享元数据锁、`pkg/spec/catalog_generated.go`、drift baseline 与 `e2e/coverage.yaml`；先合入者落地共享文件，后者从最新 `origin/main` rebase，仅增量修改本资源文件，避免重复修改已交付共享文件。#240 依赖本资源（终端节点连接需要服务已开通），本项不依赖 #240。
- `make generate` 再生成 catalog 并提交；参考文档由 `make build && npm --prefix website run gen:reference` 生成（`website/docs/reference/resources/acr/instance-privatelink-endpoint-service.md`）。
- #295 续办修订（R295-01/R295-03，仅离线）：不改命令、flag、请求参数、binding/probe、放行/拒绝判定与 `--force` 语义；仅按「确有依赖优先」的互斥条件把无确定依赖证据的「不可证空」拒绝分支改为独立 i18n 文案 `ACRPrivateLinkEndpointEmptyUnverified`（确有依赖仍沿用 `DependencyViolation` 原文案；两类 `error.code` 均 `DependencyViolation`、exit 2、`actions[]` 均保留 `ListPrivateLinkEndpoints` 与 `RequestId`），并同步 spec `api_calls[].purpose`、`docs/design/acr/instance.md` 与 `docs/design/cli-design-rules.md` 第 7 节登记（重新人工评审）；`make generate` 再生成 catalog，en/zh-Hans 参考页重生成。兼容性结论：非破坏——CLI 契约（code/exit/actions/请求/输出/退出行为）不变，仅人读 `error.message` 文案按原因区分；按 `error.code` 判定的调用方不受影响。文案精确断言测试显式选择 `--lang en`/`--lang zh-CN`。

## 验证与清理（E2E）

- 执行端：本机 ARUN；身份为测试 profile（External credential_process，私有 `ECCTL_ALIYUN_CONFIG_PATH`，pin AccountId/RAMUser，真实值仅存本机私有配置与执行证据）；地域 cn-beijing。
- 不复用任何已有资源（维护者 2026-12-15 指示）：实例与终端节点服务均为本 run 自建的一次性资源。`e2e/fixtures/stack.yaml` 新增 fixture 节点 `acr_instance_privatelink`（`resource: acr/instance`，`mode: create`，`lifetime: execution`，本用例专用、不跨执行单元租用）：run `ecctl acr instance create --name {{.resource_prefix}}-pls --spec basic --period 1 --site cn`（默认等待 RUNNING，create waiter 600s），`at: $.instance` capture 实例 id；teardown `ecctl acr instance delete <instance-id> --site cn`（RefundInstance 退订并立即释放，等待 absent）。实例不支持 tag，归属以 run 唯一名称与清理 journal 为准。用例以 suite 级 `needs: [acr_instance_privatelink]` 引用，不再声明 `requires_prerequisites: [acr.instance]`，不读取 `e2e.local.yaml` 共享实例。
- 预算与计费：终端节点服务开通本身免费、不创建终端节点；实例前置为付费操作——每 run 生成一笔 Enterprise_Basic 包月预付费订单并自动支付，清理时经 RefundInstance 退还实付金额（已用代金券不退、退订不可恢复）。RefundInstance 仅支持直销客户：preflight 须确认测试账号可退订；若返回产品支持限制，停止 live 交维护者工单开通，不留不可清理的付费实例。
- 与 `acr/instance` E2E 排除的边界：排除（维护者 2026-11-30）针对该资源自身的自动化 E2E 用例与注册表操作条目，继续有效；本设计仅将 instance create/delete 用作本资源 run 的 fixture 前置，依据维护者 2026-12-15 对本工作项的明确指示，不为 acr/instance 新增用例或注册表条目。
- 只读预检（live 前）：fixture 实例 RUNNING 后，先在本 run 实例上 `ecctl acr instance creps list --instance <run-instance>` 验证白名单与功能可用性；若白名单未开通、地域未发布或专有网络额度不足（create 报 `OperationDenied.InstanceAccess`），live 受阻交维护者，fixture teardown 仍退订本 run 实例。
- 用例 `cases/acr/privatelink-endpoint-service-lifecycle.yaml`（注册表键 `acr/privatelink-endpoint-service`，沿 rg/version 嵌套资源先例；suite 级 `needs: [acr_instance_privatelink]`，serial；用例级 `timeout: 25m` 即 runner 每步上限 25 分钟，沿 sandbox/template-lifecycle 先例，覆盖 create 1200s waiter 与 API 开销）：
  1. create：用默认参数执行（不带 `--timeout`）；断言 `actions[]` 含 CreatePrivateLinkEndpointService、回读 `status=RUNNING`、`id` 前缀 `creps-`、`module_name=Registry`；capture `service_id`；teardown `delete <service-id> --instance <run-instance> --force`。
  2. get：断言 id/status/instance/module_name 与 create 一致。
  3. list：`--limit 1` token 分页，断言 `pagination.limit=1`、`next_token` 形态与本页包含/可达本服务（新建实例无其他服务，列表仅含本 run 服务）；按 `--next-token` 翻页回读本服务。
  4. delete（默认 force=false）：预检无关联终端节点后删除，等待 absent。
  5. get 已删除服务：断言 exit 4 NotFound。
- 清理顺序：先删本 run 创建的服务（teardown 兜底 `--force`）→ 回读 absent 确认 → fixture teardown 退订释放本 run 实例 → 回读实例 absent 确认；任何已有资源零改动；清理 journal 仅 replay 本 run 的 ecctl delete 命令（服务与实例）。
- 门禁：`make -C e2e lint`；公共面 runner `--ecctl-bin e2e/bin/ecctl-public --surface public`；离线覆盖整个匹配能力面；live 只跑本资源四个操作及必要依赖，逐项 `live-pass`、无新增 offline/invalid；基线 offline 例外按原记录。
- R239-04 验证轮：修订后以新候选执行一轮公开 E2E（create 默认参数），记录 VERIFYING→RUNNING 实际耗时与清理结果；若 1200s 仍 WaitTimeout，完成清理、记录结果并暂停在 E2E 阶段回报维护者。用例指纹变更后 registry 四操作经 `registry init` 重置为 `offline`（reason `case-changed`，新指纹），live 通过后记录 `live-pass`（新指纹）；最终态相对 base 无新增 offline/invalid。
- 离线验证：`make metadata-prepare`、`make test`、`make lint`（含 specgen -check 与 specdrift）、schema 自省断言嵌套 ID 与 parent、参考文档生成与 website 测试。
- #295 续办轮（R295-01/R295-03）仅离线：不新增云操作、实测、资源变更或购买，本设计批准不授权新 live、额外预算或资源操作；既有 e2e 用例与 registry `live-pass` 指纹不变（用例文件未改），本轮不重跑 live。验证以 `go test ./specs/acr/ ./pkg/cli/spec_resource/ -run PrivateLinkEndpointService -count=1`、`go test ./pkg/i18n/`、`make generate` 后 catalog 增量核对、en/zh-Hans 参考页重生成核对及 `make review-final` 离线门禁为准；拒绝分支覆盖上述离线测试矩阵（正常分页、无效计数与非空列表并存、仅 NextToken 等组合），逐项核对 code、exit、actions 与 RequestId。

## 暂不进入主命令面的 API

- `CreatePrivateLinkEndpoint` / `GetPrivateLinkEndpoint` / `ListPrivateLinkEndpoints` / `DeletePrivateLinkEndpoint`：终端节点连接管理，属 #240 `acr.instance.privatelink-endpoint` 独立工作项；本资源仅将 `ListPrivateLinkEndpoints` 用作 delete 预检（api_calls 登记，不生成命令）。
- 本 API 族无 update/修改类接口；无询价、废弃接口。

## 来源

- [Issue #239](https://github.com/aliyun/elastic-compute-control-cli/issues/239)（维护者 xiao201208，COLLABORATOR）。
- 官方 API 文档（cr 2018-12-01）：[CreatePrivateLinkEndpointService](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createprivatelinkendpointservice)、[GetPrivateLinkEndpointService](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getprivatelinkendpointservice)、[ListPrivateLinkEndpointServices](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listprivatelinkendpointservices)、[DeletePrivateLinkEndpointService](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deleteprivatelinkendpointservice)。
- OpenAPI Explorer 官方元数据（已逐接口核对参数、必填项、枚举、错误码与 RAM 授权）：[Create](https://api.aliyun.com/meta/v1/products/cr/versions/2018-12-01/apis/CreatePrivateLinkEndpointService/api.json)、[Get](https://api.aliyun.com/meta/v1/products/cr/versions/2018-12-01/apis/GetPrivateLinkEndpointService/api.json)、[List](https://api.aliyun.com/meta/v1/products/cr/versions/2018-12-01/apis/ListPrivateLinkEndpointServices/api.json)、[Delete](https://api.aliyun.com/meta/v1/products/cr/versions/2018-12-01/apis/DeletePrivateLinkEndpointService/api.json)。
- [终端节点访问控制用户文档（白名单、地域、SLR、配额与计费）](https://help.aliyun.com/zh/acr/user-guide/configuring-access-control-for-endpoint-nodes)。
- 固定元数据：`aliyun/aliyun-openapi-meta` 候选 revision `ac4af8ef6f91fa5171a958d8ed5a9cee5c91644c`（ssh ls-remote 核实为 master HEAD；codeload 归档逐文件核对 8 个 PrivateLink 接口契约）；base revision `674230d8a80b7797a10cf5cebce4a5f529796577`（仓库当前锁）。
- 维护者设计评审指示（Harness 工作项评论，2026-12-15，奇潭）：「需要有别名，e2e不复用已有资源。」本修订据此落实：spec 显式 `aliases: [creps]`；E2E 改为 run 自建一次性实例 fixture，不复用任何已有资源。
- 2026-12-15 实现前置检查修订：spec 文件名修正为 `instance-privatelink-endpoint-service.yaml`（仓库嵌套资源 `<parent>-<resource>.yaml` 强制约定），基线 SHA 同步为当前 `origin/main`；其余已批准内容不变。
- 维护者续办决定（Harness 工作项 3fd3d5d4 评论，2026-12-18 17:45，奇潭）：批准在续办工单加入 R239-04，create 默认 waiter 600s→1200s（20 分钟）；测试用例 runner 每步上限 25 分钟；create 用默认参数执行，保留 RUNNING 断言与清理验收；同步资源规格、帮助、设计与生成产物；用新候选做一次公开 E2E，记录到达 RUNNING 的耗时与清理结果，若 20 分钟仍超时则清理后暂停回报。R239-01/R239-03 保留，R239-02/R239-05 继续留原 Issue 待续办。