# acr repository

资源：镜像仓库（容器镜像服务 ACR 企业版实例内的镜像仓库）

优先级：P1

别名：`repo`

规范资源 ID：`acr.repository`（顶层资源，实例以父引用 flag `--instance` 表达，参考 `ack nodepool --cluster`，不压平为 `acr.instance.repository`）

API 产品码：`cr`；API 版本：`2018-12-01`；风格：RPC（query 参数，HTTP|HTTPS，GET|POST）。固定元数据锁 `aliyun/aliyun-openapi-meta@77bb12a9a78a6620000924a9af5c5a5235f28c19` 已含 `cr/2018-12-01`（119 操作），与 OpenAPI Explorer 一致。

kind：`regional`；identity.field：`id`（RepoId，前缀 `crr-`），同时支持 `namespace+name` 自然键；output_root：one=`repository`、many=`repositories`。

本文件只描述 `ecctl acr repository` 的 interface 级命令设计：每个操作命令对应哪些 ACR API，不展开完整 flag、参数结构和输出结构；仅在多 API 分流或条件必填归一时标明必要的特殊开关。最终字段名和参数细节在资源 spec（`specs/acr/repository.yaml`）中定义。

## 设计目标与范围

覆盖企业版实例内镜像仓库的全生命周期 CRUD：`create / update / delete / get / list`。镜像仓库是实例内的免费资源，创建/删除不产生新计费；付费前置是企业版实例本身（`acr.instance`，只读 list/get，已合入 main，不在本子项范围）。

命令形态：

```bash
ecctl acr repository list --instance <cri-id> [--filter repo-namespace=<ns>]
ecctl acr repository get <crr-id> --instance <cri-id>
ecctl acr repository get --instance <cri-id> --namespace <ns> --name <repo>
ecctl acr repository create --instance <cri-id> --namespace <ns> --name <repo> --repo-type PRIVATE --summary <text>
ecctl acr repository update <crr-id> --instance <cri-id> --repo-type PUBLIC --summary <text>
ecctl acr repository delete <crr-id> --instance <cri-id>          # 仅允许删除空仓库（逐页确认无镜像）
ecctl acr repository delete <crr-id> --instance <cri-id> --force  # 跳过空检查，级联删除全部镜像
```

`--instance` 是所有操作的必填父引用（InstanceId，`cri-` 前缀）。`--namespace`（RepoNamespaceName）与 `--name`（RepoName）成对出现，作为 RepoId 之外的自然键。

不在本期范围：个人版实例（`cr/2016-06-07` ROA，不在固定元数据锁内）；镜像 tag/层主命令、Chart 仓库（`*ChartRepository`）、仓库构建（`RepoBuildType`/构建规则）、触发器、同步规则、VPC 访问控制等长尾能力（见文末「暂不进入主命令面的 API」）。`ListRepoTag` 本期仅作为 delete 的内部前置查询，不暴露独立主命令。

## 资源身份与条件必填归一

RepoId（`crr-`）是稳定主键；`RepoNamespaceName+RepoName` 是实例内自然键。各 API 对两种键的支持以官方文档为准，存在差异，CLI 统一归一为「RepoId 或 name 对二选一」：

- `GetRepository`：官方文档明确「支持通过 RepoId 查询，或通过 RepoNamespaceName+RepoName 查询」。get 直接透传用户给定的键，不做额外查询。
- `DeleteRepository`：官方文档请求参数表将 `RepoId` 标为必填（是），`RepoName`/`RepoNamespaceName` 标为否；固定元数据将三者均标为 optional。文档与元数据不一致。为只使用有据行为，delete 以 RepoId 为准：用户给 name 对时，先经 `GetRepository`（文档支持 name 对）解析出 RepoId，再调用 `DeleteRepository`。
- `UpdateRepository`：官方文档 `RepoId` 标为否，`RepoName`/`RepoNamespaceName` 参数存在但无明确「二选一」说明。与 delete 一致，update 给 name 对时同样先经 `GetRepository` 解析 RepoId，再调用 `UpdateRepository`，避免依赖未明示的替代键行为。
- `ListRepoTag`（delete 内部前置查询）：官方文档与元数据均将 `InstanceId`/`RepoId` 标为必填，不支持 name 对。name 对路径的 delete 必须先经 `GetRepository` 解析 RepoId，空检查在解析之后执行。

该 name 对 → RepoId 的解析是跨 API 派生，spec schema 无法表达，用 Go hook 实现（参考仓库现有派生 hook 模式）。给 RepoId 时不触发额外查询。位置参数 `<crr-id>` 与 `--namespace+--name` 互斥：同时给出或都不给出（get/update/delete）报客户端错误（exit 1）。`--namespace` 与 `--name` 必须成对，缺一报错。

## `ecctl acr repository create`

调用 API：

- [CreateRepository](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createrepository)：创建镜像仓库。
- [GetRepository](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getrepository)：以返回的 RepoId 回读仓库视图。

必填：`--instance`（InstanceId）、`--namespace`（RepoNamespaceName）、`--name`（RepoName）、`--repo-type`（RepoType，枚举 `PUBLIC`/`PRIVATE`）、`--summary`（Summary）。可选：`--detail`（Detail）、`--tag-immutability`（TagImmutability，boolean）。

注意事项：CreateRepository 是同步接口，响应返回 `RepoId`（`crr-`）；创建后默认以 GetRepository 回读完整仓库视图（RepoType/RepoStatus/Summary/TagImmutability 等）再输出。仓库须落在已存在的命名空间内；命名空间不存在时透传原始 OpenAPI 错误。E2E 的命名空间依赖由 `ecctl acr namespace create` 先行创建（见验证与清理）。

## `ecctl acr repository update`

调用 API：

- [GetRepository](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getrepository)：仅当以 name 对定位时，解析 RepoId。
- [UpdateRepository](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-updaterepository)：更新仓库信息。
- [GetRepository](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getrepository)：回读更新后的仓库视图。

必填：`--instance`（InstanceId）、`--repo-type`（RepoType）、`--summary`（Summary）；定位键为位置参数 `<crr-id>` 或 `--namespace+--name` 二选一。可选：`--detail`（Detail）、`--tag-immutability`（TagImmutability）。

注意事项：UpdateRepository 在官方文档与元数据中均将 `RepoType`、`Summary` 标为必填，即使本次只改 `--detail` 或 `--tag-immutability`，调用方也须显式提供当前 `--repo-type` 与 `--summary`。CLI 不做隐式 read-modify-write 自动补全，保持「只转译、不隐式改变云 API 行为」。更新是同步接口，默认回读最新视图。

## `ecctl acr repository delete`

调用 API：

- [GetRepository](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getrepository)：仅当以 name 对定位时，解析 RepoId。
- [ListRepoTag](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listrepotag)：未显式给出 `--force` 时，逐页确认仓库镜像为空（内部前置查询，不暴露主命令）。
- [DeleteRepository](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deleterepository)：删除镜像仓库。

必填：`--instance`（InstanceId）；定位键为位置参数 `<crr-id>` 或 `--namespace+--name` 二选一。`--force` 默认 `false`。

安全语义（维护者 2026-11-30 修订指令，取代旧版「无 `--force` 一律拒绝」设计）：

- 无 `--force`：解析出 RepoId 后调用 ListRepoTag（`InstanceId`+`RepoId`，`MaxResults=100`，token 分页），按底层分页语义沿 `NextToken` 逐页遍历直至耗尽：
  - 任一页 `Images` 非空 → 阻止删除，报客户端错误 `RepositoryNotEmpty`（exit 1），消息包含仓库标识与 `--force` 指引；不调用 DeleteRepository。
  - 任一页查询失败 → 阻止删除（fail-closed），不调用 DeleteRepository；错误按既有归一透传（服务错误 exit 2；`REPO_NOT_EXIST` 归一 NotFound exit 4）。
  - 仅当所有页均为空时，才调用 DeleteRepository。
- 显式 `--force`：跳过 ListRepoTag 空检查，直接 DeleteRepository。官方文档明确「这个操作会将存在于该仓库下的所有镜像一并删除」，`--force` 即对该级联风险的显式确认。name 对路径仍先经 GetRepository 解析 RepoId。
- cr 的 HTTP200+业务码错误形态同样适用于 ListRepoTag（R1 已实证 `REPO_NOT_EXIST` 以 HTTP200 返回）：`Code != success` 或 `IsSuccess=false` 一律按查询失败处理并阻止删除，不得因 HTTP200 视为成功。

ListRepoTag 契约（官方文档与固定元数据逐项核对一致）：请求 `InstanceId`（必填）、`RepoId`（必填）、`PageNo`/`PageSize`（可选，文档标 deprecated，PageSize ≤ 100）、`NextToken`/`MaxResults`（可选，优先级高于 PageNo/PageSize）；响应 `Images[]`（Tag/Digest/ImageId/ImageSize/Status/ImageCreate/ImageUpdate）、`NextToken`、`TotalCount`、`Code`、`IsSuccess`。文档错误码表列 500 SystemError、403 NoPrivilege，未列 HTTP200 业务码形态，后者以 R1 实测为准。

实现落点：空检查是跨 API 派生，spec schema 无法表达，用 Go before-hook 替换现有 `validate_delete_force`；`pkg/i18n` 新增 `RepositoryNotEmpty` 消息（en/zh），旧 `RepositoryDeleteRequiresForce` 随旧语义退役；spec 中 `--force` 描述更新为「跳过空检查并确认级联删除全部镜像」。delete 不隐式删除命名空间或其他依赖资源；命名空间清理是独立操作（`ecctl acr namespace delete`）。删除是同步接口，删除后以 GetRepository 确认 NotFound（exit 4）作为消失断言。

残余风险：预检与删除之间存在竞态窗口，窗口内其他客户端推送的镜像仍可能被级联删除；delete 参考页如实说明该非原子语义，并建议删除前暂停流水线与其他写入者。

## `ecctl acr repository get`

调用 API：

- [GetRepository](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getrepository)：查询仓库详情。

必填：`--instance`（InstanceId）；定位键为位置参数 `<crr-id>` 或 `--namespace+--name` 二选一（API 原生支持两种键，直接透传）。

注意事项：返回 RepoId/RepoName/RepoNamespaceName/RepoType/RepoStatus/Summary/Detail/TagImmutability/RepoBuildType/ResourceGroupId/CreateTime/ModifiedTime/InstanceId。明确请求的仓库不存在时归一为 `NotFound`（exit 4），原始 code/message/request_id 保留在 `actions[]`。CreateTime/ModifiedTime 为毫秒 UNIX 时间戳。

## `ecctl acr repository list`

调用 API：

- [ListRepository](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listrepository)：查询实例下仓库列表。

必填：`--instance`（InstanceId）。分页：`--limit`（MaxResults，默认 100，API 上限 100）、`--next-token`（NextToken）。筛选全部走 `--filter`：`repo-status`（RepoStatus，枚举 `NORMAL`/`DELETING`/`DELETED`/`ALL`）、`repo-name`（RepoName）、`repo-namespace`（RepoNamespaceName）。

注意事项（分页方式）：ListRepository 同时支持 token 与 page 分页，官方文档将 `PageNo`/`PageSize` 标为 deprecated，并说明 `NextToken`/`MaxResults` 优先级高于 `PageNo`/`PageSize`。按设计规则优先暴露 `--next-token/--limit`，不暴露 `--page`；`--next-token` 在参数分类中紧跟 `--limit`。输出 `pagination.next_token`，不输出 `page`/`next_page`。响应含 `TotalCount`（文档释义「总数量」），在当前分页返回有意义总数时输出顶层 `total`。列表项字段与 get 视图一致（RepoId/RepoName/RepoNamespaceName/RepoType/RepoStatus/Summary/TagImmutability 等）。

## `ecctl acr repository release delete`

调用 API：

- [DeleteChartRelease](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deletechartrelease)：精确删除单个 Chart 版本。
- [ListChartRelease](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listchartrelease)：`--force=false`（默认）时的存在性预检与删除后回读。

Chart 版本是 Chart 类型仓库下的版本子资源，作为 `repository` 的 `release` 子命令承载。资源建模、键归一、预检/回读流程与验收断言见独立批准的 [acr.repository.release 中文资源设计](./repository-release.md)。

## `ecctl acr repository release list`

调用 API：

- [ListChartRelease](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listchartrelease)：查询 Chart 仓库下 Chart 版本列表。

注意事项：Chart 版本是 Chart 仓库的附属对象，作为 `repository` 的 `release` 子命令承载；分页（`--page`/`--limit` 映射 PageNo/PageSize）、`--filter chart` 语义与输出字段见 [acr.repository.release 中文资源设计](./repository-release.md)。

## 权限与计费前提

- RAM 权限：`cr:CreateRepository`、`cr:GetRepository`、`cr:ListRepository`、`cr:UpdateRepository`、`cr:DeleteRepository`、`cr:ListRepositoryTag`（delete 空检查；OpenAPI 操作名仍为 `ListRepoTag`，RAM 授权项以官方文档「授权信息」表为准是 `cr:ListRepositoryTag`，访问级别 get；资源类型 `Repository`，按实例/仓库资源级授权）。E2E 身份已实证持有 AdministratorAccess，覆盖上述权限。一次性非空 fixture 准备另需 `cr:GetAuthorizationToken`、`cr:CreateInstanceEndpointAclPolicy`、`cr:DeleteInstanceEndpointAclPolicy`（同样被 AdministratorAccess 覆盖）。
- 计费：镜像仓库本身免费；付费前置是企业版实例（Subscription 预付费，经 BSS 售卖创建，不在 `cr/2018-12-01`）。本子项不创建/变配实例，零新增预算。
- 配额（官方文档实证，企业版基础版）：命名空间限额 15、公开仓库限额 1000（私有仓库共享同额度）。E2E run-scoped 创建 1 命名空间 + 2 仓库；长-lived 非空 fixture 占 1 命名空间 + 1 仓库（2 个 tag），远低于配额。来源：[个人版与企业版差异](https://help.aliyun.com/zh/acr/product-overview/differences-between-personal-edition-instances-and-enterprise-edition-instances)。

## TagImmutability 语义

`TagImmutability` 是仓库级开关。官方文档：开启后除 `latest` 版本外，存量和新增的其他镜像版本均不可覆盖（推送被阻断）。它影响后续镜像 push 行为，不影响本子项的仓库 CRUD。本子项仅将其作为 boolean 属性创建/读取/更新；E2E 断言 create 设 true → get 回读 true、update 改 false → get 回读 false，该断言本身不依赖镜像推送（非空 fixture 的一次性最小镜像推送是独立准备步骤，见验证与清理）。来源：[保持容器镜像版本的不可变](https://help.aliyun.com/zh/acr/user-guide/turn-on-immutable-image-version)。

## 兼容性

相对 `origin/main` 为纯新增产品 `acr` 下的新增资源，additive，不改动既有产品命令面。相对 2026-11-28 批准的旧版设计，delete 语义按维护者 2026-11-30 指令由「无 `--force` 一律拒绝」改为「空检查 + `--force` 跳过」；资源尚未合入/发布，无公开兼容性破坏。共享文件合并顺序 `instance → namespace → repository`（`acr.instance` #149 已合入 main）：`specs/acr/product.yaml` 的 resources 列表、`pkg/spec/catalog_generated.go`（`make generate`）、`e2e/coverage.yaml` 注册表为共享面。本子项从最新 `origin/main` 实施（rebase），仅追加 repository 相关条目，避免重复修改已交付子项的共享文件；改 specs 后必须 `make generate` 并提交生成物。website en/zh 参考页随 delete 新语义同步更新。本子项 E2E 依赖 `acr.namespace` 子项先合入（用 `ecctl acr namespace create` 建依赖命名空间）。

## 验证与清理

授权执行端：本机 ARUN。身份 `<e2e-profile>`（External credential_process，`ECCTL_ALIYUN_CONFIG_PATH=<private-aliyun-config-path>`，pin AccountId `<account-id>` / RAMUser `<ram-user-id>`）。地域固定 `cn-beijing`。真实身份、实例与配置路径值仅存在于 run-local `e2e.local.yaml` 与私有配置，不写入仓库。

地域绑定前置：测试账号在 cn-beijing 持有 RUNNING 的 Enterprise_Basic 实例 `<cri-instance-id>`（ResourceGroupId `<resource-group-id>`），经只读 ListInstance 实证；默认候选地域均 TotalCount=0。在 `e2e.local.yaml` 的 cn-beijing profile 声明 `acr.instance` 前置（mode=lookup，不 teardown），用例 `requires_prerequisites: [acr.instance]`。严禁删除共享实例，不对共享实例做任何变配；下述一次性 fixture 准备涉及的公网 ACL 变更不在本设计批准的授权范围内，须在现有 E2E 授权框架下另行获得明确授权后才可执行。

### delete 安全语义的 E2E 覆盖（本轮新增/变更）

最小依赖与断言（run-id 前缀命名，public 面）：

1. `ecctl acr namespace create`（依赖，run-scoped 命名空间）→ 回读命名空间存在。
2. `ecctl acr repository create --instance <cri-instance-id> --namespace <run-ns> --name <run-repo-a> --repo-type PRIVATE --summary <text> --tag-immutability true` → 断言 id 前缀 `crr-`、name/namespace/repo-type/summary/tag-immutability 与入参一致；capture repo_id。
3. `ecctl acr repository get <repo_id> --instance ...` 与 name 对 `get --namespace <run-ns> --name <run-repo-a>` → 回读一致（自然键归一）。
4. `ecctl acr repository list --instance ... --filter repo-namespace=<run-ns>` → 列表含本仓库。
5. `ecctl acr repository update <repo_id> --instance ... --repo-type PUBLIC --summary <new-text> --tag-immutability false` → get 回读 repo-type=PUBLIC、summary 更新、tag-immutability=false。
6. 空仓库无 `--force` 删除：`ecctl acr repository delete <repo_id> --instance ...`（run-scoped 仓库无镜像）→ 成功，`actions[]` 含 ListRepoTag 空检查证据；随后 get 断言 NotFound（exit 4）。
7. 非空仓库阻止（专用 fixture，见下节）：先以辅助 `ecctl call cr ListRepoTag` 断言 fixture `TotalCount >= 1`（防止 fixture 意外为空时误删）；`ecctl acr repository delete <fixture-repo-id> --instance ...`（无 `--force`）→ 断言 exit 1、code `RepositoryNotEmpty`、未发生删除；随后 get 回读 fixture 仍存在、ListRepoTag `TotalCount` 不变。该步骤声明步骤级 `requires_prerequisites: [acr.repository_image]`。该前置当前为待完成前提（见下节），fixture 就绪前本步骤不进入 live 执行；非空拒删的验证目标保留。
8. `--force` 跳过检查 + name 对删除：创建第二个 run-scoped 仓库 `<run-repo-b>` → `ecctl acr repository delete --instance ... --namespace <run-ns> --name <run-repo-b> --force` → 成功，`actions[]` 含 GetRepository 解析、不含 ListRepoTag（跳过证据）；随后 get 断言 NotFound。
9. 离线单测（CallRaw 层 mock，补齐 live 无法构造的形态）：多页遍历后页出现镜像 → 阻止；中途页查询失败 → 阻止且无 DeleteRepository 调用；HTTP200 业务码失败 → 阻止；全部页为空 → 放行；`--force` 时有镜像也跳过检查；name 对 + 无 `--force` 先解析后检查；`REPO_NOT_EXIST` → NotFound exit 4。

### 专用非空 fixture（一次性准备，待完成前提）

事实（本轮只读实证）：共享实例内现有 2 个仓库均为空（ListRepoTag TotalCount=0）；`CreateRepoTag`/`CreateRepoSyncTask` 均要求已有源镜像，无法从零构造非空；执行端无 docker daemon；实例公网 endpoint 已启用但 ACL 仅放行 `127.0.0.1/32`，执行端出口 IP 被阻（连接超时）。因此当前唯一已识别的非空构造路径是一次性最小镜像推送，需对共享实例公网 ACL 临时增加一条精确 `/32` 白名单（准备完成后立即移除并回读核对）。测试镜像须在现有 E2E 授权和已获准的前置下准备；批准本设计不构成对该 ACL 增删的授权。上述暂不可行事实记录为待完成前提，在设计获批后的验证阶段另行处理（获得对共享实例 ACL 变更的明确授权，或经其他获准途径准备测试镜像），不预设自动降级为离线例外。

准备步骤（候选方案，仅在获得对共享实例 ACL 变更的明确授权后执行；执行 Agent 操作，全程日志留痕；真实值不入仓库）：

1. 只读 ListInstanceEndpoint 记录 ACL 基线。
2. CreateInstanceEndpointAclPolicy（`InstanceId`、`EndpointType=internet`、`Entries=[{Entry: <runner-egress-ip>/32}]`、`ModuleName=Registry`、Comment 带 run 标记）——仅新增该条，不触碰既有条目；出口 IP 在准备时实时解析。
3. 创建专用命名空间 `<fixture-ns>` 与仓库 `<fixture-repo>`（PRIVATE，`ecctl acr namespace/repository create`）。
4. GetAuthorizationToken（`InstanceId`、`ExpiresInHours=1`）获取临时 Registry 凭证（凭证不落日志）。
5. 以标准 Docker Registry HTTP API V2 流程（token 鉴权）经 HTTPS 向 `<instance-name>-registry.cn-beijing.cr.aliyuncs.com` 推送最小 scratch 镜像（空 config + 最小 layer，KB 级），同一 manifest 打 2 个 tag（v1/v2）；用标准库 HTTP 客户端脚本实现，无 docker 依赖。
6. DeleteInstanceEndpointAclPolicy 移除第 2 步新增条目；ListInstanceEndpoint 回读确认 ACL 与基线一致。
7. ListRepoTag 回读 `TotalCount=2`；将 fixture 写入 `e2e.local.yaml` 前置 `acr.repository_image`（字段 `instance_id`、`repo_id`；mode=lookup，不 teardown），并在 `e2e/internal/prereqcheck` 按既有 declarative field contract 模式登记字段校验。

fixture 归属与安全：专用命名空间/仓库仅含最小测试镜像，可再创建；用例永不删除 fixture（阻止断言本身 fail-closed，且步骤 7 有非空守卫）；若回归导致误删，用例失败且 fixture 可按上述步骤重建。fixture 长-lived、零计费。ACL 临时增删是对共享实例的唯一触点，移除后实例配置与基线一致。

### 已知服务端阻塞（记录，设计获批后处理）

UpdateRepository 服务端 InternalError 跨 R1/R2 持续（cn-beijing 企业版）：R1 对 3 个仓库、全参数形态（含仅必填最小请求）一致失败；官方 aliyun CLI 3.5.4 同凭证交叉验证同败；RAM AdministratorAccess 排除权限；跨 10 分钟重试同败。关键 RequestId：`01A22078-C4BF-52D8-B244-C077F1E1B413`、`01A2207A-F094-5BE7-BA7A-25FB8B240DE0`（aliyun CLI）、`01A2207E-7288-52CB-B85E-D5BF059D64D5`、`01A22094-D12D-5CFB-BC7E-B77EA95EB289`（R2 最终公开轮）。官方文档错误码表无 InternalError，公开勘误检索无果。设计获批后在 live 阶段复测 update；若持续，按 RequestId 另行发起人工 Gate（服务核查后复测或批准离线例外），不在本设计内盲目重试。

### 清理与门禁

清理顺序：先 run-scoped 仓库（teardown 兜底用 `--force`）后 run-scoped 命名空间（命名空间级联兜底）；teardown 钩子保证失败路径也清理 run-scoped 资源。fixture 与共享实例不清理。无新增付费资源、零预算消耗。

门禁：先跑 `make -C e2e lint`；public 用例 runner 参数 `--ecctl-bin e2e/bin/ecctl-public --surface public`。离线检查整个匹配能力面，拒绝无效条目；live 仅跑变更操作（create/update/delete/get/list）及必要依赖（namespace create/delete、instance lookup、repository_image lookup），逐项 `live-pass`、无新增 `offline`/invalid（经批准的例外除外）、清理已确认。

## 暂不进入主命令面的 API

- 镜像 tag/层主命令：`DeleteRepoTag`、`GetRepoTag`、`ListRepoTagScanResult` 等（tag 生命周期与扫描，长尾）。`ListRepoTag` 本期仅作 delete 内部前置查询，不暴露独立命令。
- Chart 仓库：`CreateChartRepository`/`GetChartRepository`/`ListChartRepository`/`UpdateChartRepository`/`DeleteChartRepository`（Helm Chart，独立资源类别）。
- 仓库构建：`CreateRepoBuildRule`/`ListRepoBuildRule`/`StartRepoBuildByRule` 等（构建规则与触发）。
- 同步/触发器/访问控制：`CreateRepoSyncRule`、`CreateRepoTrigger`、`CreateInstanceVpcEndpointLinkedVpc` 等。
- fixture 准备专用：`GetAuthorizationToken`、`CreateInstanceEndpointAclPolicy`、`DeleteInstanceEndpointAclPolicy` 仅用于一次性非空 fixture 准备（`ecctl call` 或官方 CLI），不进入主命令面。
- 个人版（`cr/2016-06-07` ROA）：不在固定元数据锁，本期不支持。

如后续需要，按真实对象类别另立资源（如 `acr.repo-tag`、`acr.chart-repository`），不为本子项 API 细节单独成命令。

## 来源

- [CreateRepository](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createrepository)
- [GetRepository](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getrepository)
- [ListRepository](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listrepository)
- [UpdateRepository](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-updaterepository)
- [DeleteRepository](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deleterepository)
- [ListRepoTag](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listrepotag)
- [GetAuthorizationToken](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getauthorizationtoken)
- [CreateInstanceEndpointAclPolicy](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createinstanceendpointaclpolicy)
- [DeleteInstanceEndpointAclPolicy](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deleteinstanceendpointaclpolicy)
- [个人版与企业版差异（配额）](https://help.aliyun.com/zh/acr/product-overview/differences-between-personal-edition-instances-and-enterprise-edition-instances)
- [保持容器镜像版本的不可变（TagImmutability）](https://help.aliyun.com/zh/acr/user-guide/turn-on-immutable-image-version)
- 固定元数据锁 `aliyun/aliyun-openapi-meta@77bb12a9a78a6620000924a9af5c5a5235f28c19`（`cr/2018-12-01`，119 操作）
