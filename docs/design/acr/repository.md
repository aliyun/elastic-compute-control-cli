# acr repository

资源：镜像仓库（容器镜像服务 ACR 企业版实例内的镜像仓库）

优先级：P1

别名：`repo`

规范资源 ID：`acr.repository`（顶层资源，实例以父引用 flag `--instance` 表达，参考 `ack nodepool --cluster`，不压平为 `acr.instance.repository`）

API 产品码：`cr`；API 版本：`2018-12-01`；风格：RPC（query 参数，HTTP|HTTPS，GET|POST）。固定元数据锁 `aliyun/aliyun-openapi-meta@8bf66d26550db93f246074b900baeab4a8fa83de` 已含 `cr/2018-12-01`，与 OpenAPI Explorer 一致；本轮（2026-12-15）已对初始 pin 674230d8a80b 离线核对 ListRepoTag/ListRepository/GetRepository 契约，并逐页读取官方文档交叉核对（见文末来源）；2026-12-17 rebase 后锁前移至 8bf66d26550d，经逐项比对三个 API 的请求必填项、分页与响应结构零变更（仅文档措辞与重要性评分更新）。

kind：`regional`；identity.field：`id`（RepoId，前缀 `crr-`），同时支持 `namespace+name` 自然键；output_root：one=`repository`、many=`repositories`。

本文件只描述 `ecctl acr repository` 的 interface 级命令设计：每个操作命令对应哪些 ACR API，不展开完整 flag、参数结构和输出结构；仅在多 API 分流或条件必填归一时标明必要的特殊开关。最终字段名和参数细节在资源 spec（`specs/acr/repository.yaml`）中定义。

## 设计目标与范围

覆盖企业版实例内镜像仓库的全生命周期 CRUD：`create / update / delete / get / list`。镜像仓库是实例内的免费资源，创建/删除不产生新计费；付费前置是企业版实例本身（`acr.instance`，只读 list/get，已合入 main，不在本子项范围）。

本轮增量（resource_update，维护者 2026-12-15 指令「acr repo 增加镜像版本展示/过滤」「acr repo 需支持 tag 属性」，Issue #232 rescope）：为已合入的 `acr.repository` 新增镜像版本（OCI Tag）**展示**与**过滤**，全部只读，经 `cr/2018-12-01 ListRepoTag`：

- 展示：`get --with-tags` 在仓库详情中附带镜像版本列表（附加详情，默认不触发）。
- 过滤：`list --filter tag=<name>` 按镜像版本名精确匹配过滤仓库（派生过滤，ListRepository 无 tag 参数）。

additive 约束：不改既有 create/update/delete/get/list 的默认行为与输出；不改 delete 空检查（`ensure_repository_empty`）对 ListRepoTag 的内部消费。镜像版本的完整生命周期与逐页列表属于兄弟子项 `tag.image-version`（tag 产品下新增资源，仍调 cr RepoTag API），不在本资源重复建设；本资源只做仓库视角的附带展示与存在性过滤。

命令形态：

```bash
ecctl acr repository list --instance <cri-id> [--filter repo-namespace=<ns>] [--filter tag=<name>]
ecctl acr repository get <crr-id> --instance <cri-id> [--with-tags]
ecctl acr repository get --instance <cri-id> --namespace <ns> --name <repo>
ecctl acr repository create --instance <cri-id> --namespace <ns> --name <repo> --repo-type PRIVATE --summary <text>
ecctl acr repository update <crr-id> --instance <cri-id> --repo-type PUBLIC --summary <text>
ecctl acr repository delete <crr-id> --instance <cri-id>          # 仅允许删除空仓库（逐页确认无镜像）
ecctl acr repository delete <crr-id> --instance <cri-id> --force  # 跳过空检查，级联删除全部镜像
```

`--instance` 是所有操作的必填父引用（InstanceId，`cri-` 前缀）。`--namespace`（RepoNamespaceName）与 `--name`（RepoName）成对出现，作为 RepoId 之外的自然键。

不在本期范围：个人版实例（`cr/2016-06-07` ROA，不在固定元数据锁内）；镜像 tag/层主命令、Chart 仓库（`*ChartRepository`）、仓库构建（`RepoBuildType`/构建规则）、触发器、同步规则、VPC 访问控制等长尾能力（见文末「暂不进入主命令面的 API」）。`ListRepoTag` 在本资源内仅作为 delete 的内部前置查询、`get --with-tags` 的附加详情查询与 `list --filter tag=` 的派生过滤查询，不暴露独立主命令；tag 主命令面由 `tag.image-version` 承载。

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

实现落点：空检查是跨 API 派生，spec schema 无法表达，用 Go before-hook 替换现有 `validate_delete_force`；`pkg/i18n` 新增 `RepositoryNotEmpty` 消息（en/zh），旧 `RepositoryDeleteRequiresForce` 随旧语义退役；spec 中 `--force` 描述更新为「跳过空检查并确认级联删除全部镜像」。delete 不隐式删除命名空间或其他依赖资源；命名空间清理是独立操作（`ecctl acr namespace delete`）。删除是异步接口：官方文档未声明同步/异步语义，2026-12-17 live R3 实证 DeleteRepository 返回 `deleted=true` 后短暂窗口内 GetRepository 仍返回 `RepoStatus=DELETING`（实测约 5s，空仓库 `--force` 删除同样存在该窗口），随后归一 `REPO_NOT_EXIST`（NotFound exit 4）；证据 RequestId `01A28210-7907-5079-B587-3137FFED9020`（DeleteRepository）→ 立即 get exit 0 DELETING → `01A28211-2FAF-586F-9A2C-25B3D48C64CF`（REPO_NOT_EXIST）。消失断言相应定义为「删除后以 GetRepository **有限轮询**确认 NotFound（exit 4）」：固定间隔+超时上限，DELETING 窗口内不判失败，超时仍未 NotFound 才判失败，不无限重试；CLI delete 的行为与输出不变（不加等待，见下文 runner 轮询扩展）。

残余风险：预检与删除之间存在竞态窗口，窗口内其他客户端推送的镜像仍可能被级联删除；delete 参考页如实说明该非原子语义，并建议删除前暂停流水线与其他写入者。

## `ecctl acr repository get`

调用 API：

- [GetRepository](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getrepository)：查询仓库详情。
- [ListRepoTag](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listrepotag)：查询镜像版本（Tag）列表。**仅当显式传入 `--with-tags` 时调用**；默认 get 路径不变。

必填：`--instance`（InstanceId）；定位键为位置参数 `<crr-id>` 或 `--namespace+--name` 二选一（API 原生支持两种键，直接透传）。

注意事项：返回 RepoId/RepoName/RepoNamespaceName/RepoType/RepoStatus/Summary/Detail/TagImmutability/RepoBuildType/ResourceGroupId/CreateTime/ModifiedTime/InstanceId。明确请求的仓库不存在时归一为 `NotFound`（exit 4），原始 code/message/request_id 保留在 `actions[]`。CreateTime/ModifiedTime 为毫秒 UNIX 时间戳。

### `--with-tags` 附加详情（本轮新增）

触发 flag：`--with-tags`（boolean，默认 false）。get workflow 在 detail probe 之后追加一个 `when: input.with_tags` 的 tags probe（`merge: true`），与 `specs/ecs/instance.yaml` 的 `with_tags` 先例同构。

ListRepoTag 契约（官方文档与固定元数据 674230d8a80b 逐项核对一致，8bf66d26550d 复核契约零变更）：请求 `InstanceId`（必填）、`RepoId`（必填）、`NextToken`/`MaxResults`（可选，优先级高于已 deprecated 的 `PageNo`/`PageSize`，PageSize ≤ 100）；响应 `Images[]`（Tag/Digest/ImageId/ImageSize/Status/ImageCreate/ImageUpdate）、`NextToken`、`TotalCount`（string）、`Code`、`IsSuccess`、`RequestId`。RAM 授权项 `cr:ListRepositoryTag`（操作名≠授权项）。

RepoId 解析：tags probe 只接受 RepoId。get 的 detail probe 以 `as: repo` 捕获仓库视图，tags probe 用 `ids: [$context.repo.id]` 取回读到的 RepoId——位置参数与 name 对两条路径统一覆盖，**不新增 GetRepository 调用**（name 对解析已由 detail probe 完成）。

请求与输出语义：

- tags probe 固定 `MaxResults: 100`（API 上限），单次调用取第一页；不暴露 get 级分页 flag。
- 输出并入仓库视图（snake_case）：`tags[]`（每项 `tag`/`digest`/`image_id`/`image_size`/`status`/`image_create`/`image_update`，`image_create`/`image_update` 为毫秒 UNIX 时间戳字符串，`image_size` 单位 Byte）；`tag_count`（TotalCount 转 int，>0 时输出）；`tags_next_token`（仅当存在下一页时输出）。
- `tags` 声明 `default_empty_array: true`：`--with-tags` 下空仓库也显式输出 `tags: []`，与「未请求附加详情」可区分；`tag_count=0` 按空白字段省略规则省略。
- tags probe 不映射 response 级 `next_token`，get 输出不产生 `pagination`；截断时调用方凭 `tags_next_token` 知情。
- 超过 100 个 tag 的完整逐页列表不在 get 内展开：使用 `ecctl tag image-version list --repo <crr-id> --instance <cri-id> [--next-token ...]`（兄弟子项交付）。设计取舍：get 是详情视图，全量拉取（可能 >10k tag）会把只读详情变成重查询并引入 fail-closed 失败面，故拒绝。
- 错误形态：ListRepoTag 的 HTTP200+业务码由既有 caller 层归一（`REPO_NOT_EXIST` → `NotFound` exit 4，其余失败 → `CloudAPIError`，见 `pkg/aliyun/acr_repository.go`）；`--with-tags` 查询失败时整个 get 失败（fail-closed，不返回半截详情），原始 code/message/request_id 保留 `actions[]`。

## `ecctl acr repository list`

调用 API：

- [ListRepository](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listrepository)：查询实例下仓库列表。
- [ListRepoTag](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listrepotag)：派生过滤查询。**仅当 `--filter tag=<非空值>` 时**，对当前页每个仓库逐一调用（存在性匹配，命中即停）；无 tag 过滤时 list 路径与 API 调用完全不变。

必填：`--instance`（InstanceId）。分页：`--limit`（MaxResults，默认 100，API 上限 100）、`--next-token`（NextToken）。筛选全部走 `--filter`：`repo-status`（RepoStatus，枚举 `NORMAL`/`DELETING`/`DELETED`/`ALL`）、`repo-name`（RepoName）、`repo-namespace`（RepoNamespaceName）、`tag`（本轮新增，镜像版本名精确匹配，派生过滤，见下节）。

注意事项（分页方式）：ListRepository 同时支持 token 与 page 分页，官方文档将 `PageNo`/`PageSize` 标为 deprecated，并说明 `NextToken`/`MaxResults` 优先级高于 `PageNo`/`PageSize`。按设计规则优先暴露 `--next-token/--limit`，不暴露 `--page`；`--next-token` 在参数分类中紧跟 `--limit`。输出 `pagination.next_token`，不输出 `page`/`next_page`。响应含 `TotalCount`（文档释义「总数量」），在当前分页返回有意义总数时输出顶层 `total`。列表项字段与 get 视图一致（RepoId/RepoName/RepoNamespaceName/RepoType/RepoStatus/Summary/TagImmutability 等）。

### `--filter tag=` 派生过滤（本轮新增）

ListRepository 无 tag 过滤参数（官方文档与元数据均只有 InstanceId/RepoStatus/RepoName/RepoNamespaceName/分页参数），镜像版本过滤只能经 ListRepoTag 派生。语义决定如下：

- **匹配语义**：`--filter tag=<name>` 保留「含有名为 `<name>` 的镜像版本」的仓库；精确匹配、区分大小写（OCI tag 语义）；不做前缀/模糊匹配。重复传 `--filter tag=a --filter tag=b` 按既有 filter 冲突规则报 `ConflictingParameters`（exit 1，客户端错误，零 API 调用）；空值等同未过滤（与既有 filter 行为一致）。
- **作用域与分页**：过滤作用于 ListRepository **当前页**返回的仓库；`pagination.next_token` 仍是 ListRepository 的页 token，`pagination.returned` 为过滤后数量。要穷尽所有含某 tag 的仓库，调用方按 `--next-token` 逐页推进直到 token 为空。可与原生 filter（repo-status/repo-name/repo-namespace）叠加：原生过滤在服务端生效，tag 过滤在客户端对已返回页生效。
- **total 省略**：tag 过滤生效时，ListRepository 的 TotalCount 是未过滤总数，对过滤结果无意义，**必须省略顶层 `total`**（输出规则：不得用未过滤总数伪造过滤后总数）。无 tag 过滤时 total 行为不变。
- **成本与上限**：每仓库逐页 ListRepoTag（MaxResults=100）直到命中或穷尽，命中即停；单仓库页数上限复用 delete 空检查的 `maxRepositoryTagPages=100`（即 10k tag），token 重复或超限报 `IncompletePagination`（fail-closed，与空检查一致）。最坏情况一页 100 仓库 × 100 页，文档如实告知成本；建议与 `--filter repo-namespace=` 联用缩小候选集。
- **失败语义**：任一 ListRepoTag 调用失败（含 HTTP200 业务码失败、仓库在查询间隙被删除的 `REPO_NOT_EXIST`）整个 list 失败（fail-closed，与空检查一致），不静默丢仓库；原始 code/message/request_id 保留 `actions[]`。
- **留痕**：派生查询经 `record_api_calls` 记入 `actions[]`（与 delete 空检查同模式），过滤后 `actions[]` 含 ListRepository 与各 ListRepoTag 调用。
- **不做 list 级 `--with-tags`**：那会让每次 list 无条件 N+1 拉取全部仓库的 tag，成本与收益不成比例；展示走 `get --with-tags`，拒绝该备选。

### 引擎扩展点：probe `hooks.after`（本轮新增，最小通用扩展）

派生过滤是「对 probe 结果逐项跨 API 派生后筛选」，现有 spec schema 与 hook 面（binding before/after_error、FieldMapper、BindingItemNormalizer）均无法表达：probe 无 hook 挂点，FieldMapper 无 caller 访问。按「Go hook 只处理 spec 难以表达的跨 API 派生」的规则，新增**最小** probe 级 after hook 扩展，镜像 binding hooks 的既有模式：

- spec schema：`probes.<name>.hooks`，字段 `after: [hook 名]`、`api_calls`、`record_api_calls`（复用 `HookAPICall` 声明模式做 drift 覆盖与留痕）；loader 校验 after 名非空、api_calls 引用的 hook 必须已声明（镜像 binding 校验）。
- hook 签名（`specs/hooks.go`）：`AfterProbe(ctx, caller OperationCaller, input map[string]any, items []map[string]any) (AfterProbeResult, error)`，`AfterProbeResult{Items []map[string]any; Filtered bool}`。`Filtered=true` 时引擎以过滤后 items 为准并置 `Total=len(Items)`、`HasTotal=false`（total 省略的引擎落点）；`Filtered=false` 时结果原样保留。
- 引擎挂点：`runProbe` 在响应映射后执行声明的 after hook；hook 错误按 probe 失败处理（WithActions）。未声明 hooks 的 probe 行为逐字节不变（向后兼容）。
- 资源实现：`specs/acr/repository.go` 注册 `filter_repositories_by_tag`——读 `input["tag"]`（filter target 字段，不进 ListRepository 请求），空值直接返回 `Filtered=false`；非空时对每个 item 以 `input["instance"]`+`item["id"]` 逐页 ListRepoTag（CallRaw + 复用 `repositoryTagQueryError` 业务码守卫），精确匹配 `Images[].Tag`，命中保留、穷尽丢弃。
- spec 落点：`schema.fields.tag`（string，仅作 filter target，不进任何 API 请求）、`operations.list.filters.tag: {target: tag}`、list probe `hooks.after: [filter_repositories_by_tag]` + `api_calls` 声明 ListRepoTag（phase: derive，condition: `input.tag != ""`）。
- 该扩展属 API 转译，须在 `docs/design/cli-design-rules.md` §7 登记（条目文本见下），经本设计审批人工 review。

cli-design-rules §7 登记条目（实施时追加）：

> acr repository tag 派生过滤: `list --filter tag=<name>` 在 ListRepository 当前页上逐仓库经 ListRepoTag 精确匹配镜像版本名（命中即停，单仓库 100 页上限，超限/业务码失败 fail-closed），过滤后省略顶层 total，pagination.next_token 仍为 ListRepository 页 token。派生经 probe `hooks.after` 扩展点（`filter_repositories_by_tag`）实现，ListRepository 请求不携带 tag 参数。该转译经 acr.repository 设计审批（docs/design/acr/repository.md）人工 review。

## `ecctl acr repository release delete`

调用 API：

- [DeleteChartRelease](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-deletechartrelease)：精确删除单个 Chart 版本。
- [ListChartRelease](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listchartrelease)：`--force=false`（默认）时的存在性预检与删除后回读。

Chart 版本是 Chart 类型仓库下的版本子资源，作为 `repository` 的 `release` 子命令承载。资源建模、键归一、预检/回读流程与验收断言见独立批准的 [acr.repository.release 中文资源设计](./repository-release.md)。

## `ecctl acr repository release list`

调用 API：

- [ListChartRelease](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listchartrelease)：查询 Chart 仓库下 Chart 版本列表。

注意事项：Chart 版本是 Chart 仓库的附属对象，作为 `repository` 的 `release` 子命令承载；分页（`--page`/`--limit` 映射 PageNo/PageSize）、`--filter chart` 语义与输出字段见 [acr.repository.release 中文资源设计](./repository-release.md)。

## `ecctl acr repository build-record create`

调用 API：

- [CreateBuildRecordByRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createbuildrecordbyrule)：按构建规则（`--rule`，BuildRuleId）触发一次镜像构建。
- [CreateBuildRecordByRecord](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createbuildrecordbyrecord)：按已有构建记录（`--from-record`，BuildRecordId）重跑构建。
- [GetRepoBuildRecordStatus](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getrepobuildrecordstatus)：默认终态等待的探针。
- [GetRepoBuildRecord](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getrepobuildrecord)：等待后回读资源视图。

注意事项：`--rule` 与 `--from-record` 互斥且必居其一（同时传或都不传为客户端错误 exit 1，无云调用）；默认等待构建进入终态（SUCCESS/FAILED/CANCELED，timeout 10m，支持 `--no-wait`/`--timeout`），创建成功即 exit 0。`--from-record` 的线上响应仅含 Code/IsSuccess/RequestId，新记录 ID 取该次调用的 RequestId（2026-12-18 live 实测）。资源建模、参数契约与验收断言见独立批准的 [acr.repository.build-record 中文资源设计](./repository-build-record.md)。

## `ecctl acr repository build-record get`

调用 API：

- [GetRepoBuildRecord](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getrepobuildrecord)：查询构建记录详情（InstanceId + BuildRecordId，不发送 RepoId）。
- [GetRepoBuildRecordStatus](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getrepobuildrecordstatus)：`--with-status`（条件必填 `--repository`）附加权威构建状态。

注意事项：输出根 `build_record`，读路径不产生 mutation `actions[]`；`--with-status` 缺少 `--repository` 为客户端错误 exit 1。字段与错误归一见 [acr.repository.build-record 中文资源设计](./repository-build-record.md)。

## `ecctl acr repository build-record list`

调用 API：

- [ListRepoBuildRecord](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listrepobuildrecord)：按仓库分页查询构建记录（InstanceId + RepoId 必填，PageNo/PageSize 页码分页）。

注意事项：仅页码分页（`--page`/`--limit`，不暴露 `--next-token`/`--filter`）；输出根 `build_records`，`TotalCount` 转整数为顶层 `total`，PageNo/PageSize 映射为 `pagination.page/page_size`。详见 [acr.repository.build-record 中文资源设计](./repository-build-record.md)。

## `ecctl acr repository build-record cancel`

调用 API：

- [CancelRepoBuildRecord](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-cancelrepobuildrecord)：取消运行中的构建（InstanceId + RepoId + BuildRecordId 全必填）。
- [GetRepoBuildRecordStatus](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getrepobuildrecordstatus)：默认终态等待的探针。
- [GetRepoBuildRecord](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getrepobuildrecord)：等待后回读最终状态。

注意事项：对已终态记录的取消被云侧幂等受理，CLI exit 0 并回读保持的原终态（2026-12-18 live 实测）；默认等待终态（timeout 5m，支持 `--no-wait`/`--timeout`），输出 `build_record` 与 `actions[]`。详见 [acr.repository.build-record 中文资源设计](./repository-build-record.md)。

## `ecctl acr repository build-record logs`

调用 API：

- [ListRepoBuildRecordLog](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-listrepobuildrecordlog)：查询构建日志（InstanceId + BuildRecordId 必填，RepoId 可选，`--offset` 为日志行偏移）。

注意事项：请求侧无 PageSize 参数，`--offset` 为行偏移游标（默认 0）；输出根 `build_record_logs`，`pagination{page,page_size,total}` 取自响应 PageNo/PageSize/TotalCount。详见 [acr.repository.build-record 中文资源设计](./repository-build-record.md)。
## `ecctl acr repository artifact-build-rule create`

调用 API：

- [CreateArtifactBuildRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createartifactbuildrule)：为镜像仓库创建加速镜像构建规则，返回 `BuildRuleId`。
- [GetArtifactBuildRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getartifactbuildrule)：创建后回读规则视图（同步默认）。

注意事项：加速镜像构建规则是镜像仓库的附属对象，作为 `repository` 的 `artifact-build-rule` 子命令承载；`--instance`/`--repository` 定位仓库范围，`ScopeType=REPOSITORY` 与 `ArtifactType=ACCELERATED_IMAGE` 固定下发，`--parameters` 键归一与输出字段见独立批准的 [acr.repository.artifact-build-rule 中文资源设计](./repository-artifact-build-rule.md)。

## `ecctl acr repository artifact-build-rule get`

调用 API：

- [GetArtifactBuildRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getartifactbuildrule)：按 InstanceId + ScopeType + ScopeId + ArtifactType + BuildRuleId 读取规则详情。

注意事项：`--instance`、`--repository` 与位置参数 `<build-rule-id>` 必填；absence 业务码归一与输出视图见 [acr.repository.artifact-build-rule 中文资源设计](./repository-artifact-build-rule.md)。

## 权限与计费前提

- RAM 权限：`cr:CreateRepository`、`cr:GetRepository`、`cr:ListRepository`、`cr:UpdateRepository`、`cr:DeleteRepository`、`cr:ListRepositoryTag`（delete 空检查、`get --with-tags`、`list --filter tag=` 派生过滤；OpenAPI 操作名仍为 `ListRepoTag`，RAM 授权项以官方文档「授权信息」表为准是 `cr:ListRepositoryTag`，访问级别 get；资源类型 `Repository`，按实例/仓库资源级授权）。本轮不新增任何权限点。E2E 身份已实证持有 AdministratorAccess，覆盖上述权限。一次性非空 fixture 准备另需 `cr:GetAuthorizationToken`、`cr:CreateInstanceEndpointAclPolicy`、`cr:DeleteInstanceEndpointAclPolicy`（同样被 AdministratorAccess 覆盖）。
- 计费：镜像仓库本身免费；付费前置是企业版实例（Subscription 预付费，经 BSS 售卖创建，不在 `cr/2018-12-01`）。本子项不创建/变配实例，零新增预算。
- 配额（官方文档实证，企业版基础版）：命名空间限额 15、公开仓库限额 1000（私有仓库共享同额度）。E2E run-scoped 创建 1 命名空间 + 2 仓库；长-lived 非空 fixture 占 1 命名空间 + 1 仓库（2 个 tag），远低于配额。来源：[个人版与企业版差异](https://help.aliyun.com/zh/acr/product-overview/differences-between-personal-edition-instances-and-enterprise-edition-instances)。

## TagImmutability 语义

`TagImmutability` 是仓库级开关。官方文档：开启后除 `latest` 版本外，存量和新增的其他镜像版本均不可覆盖（推送被阻断）。它影响后续镜像 push 行为，不影响本子项的仓库 CRUD。本子项仅将其作为 boolean 属性创建/读取/更新；E2E 断言 create 设 true → get 回读 true、update 改 false → get 回读 false，该断言本身不依赖镜像推送（非空 fixture 的一次性最小镜像推送是独立准备步骤，见验证与清理）。来源：[保持容器镜像版本的不可变](https://help.aliyun.com/zh/acr/user-guide/turn-on-immutable-image-version)。

## 兼容性

资源已合入 main（create/update/delete/get/list 均 live-pass，2026-11-30）。本轮为 **additive 更新**，无公开兼容性破坏：

- 新增 `with_tags` control（仅 get）、`tag` schema 字段与 list filter key、tags probe、get workflow 的 `as: repo` 捕获与条件 tags step、list probe after hook。未传 `--with-tags`/`--filter tag=` 时，get/list 的 API 调用、输出字段、分页与 total 行为逐字节不变；create/update/delete 完全不动，delete 空检查 hook 不改。
- probe `hooks.after` 引擎扩展向后兼容：未声明 hooks 的 probe 走原路径；loader 对无 hooks 的 spec 校验不变。
- 共享面：`specs/acr/repository.yaml`、`pkg/spec/catalog_generated.go`（`make generate`）、`pkg/spec/loader.go`+`specs/hooks.go`+`pkg/engine/probe.go`（新增扩展点，additive）、`e2e/internal/scenario`+`e2e/internal/runner`+`e2e/internal/caselint`+`e2e/CASE_AUTHORING.md`（opt-in `poll` 断言级有限轮询扩展，additive，未声明 poll 的用例行为与字节不变）、`e2e/coverage.yaml`、`drift-baseline.json` 增量、`docs/design/cli-design-rules.md` §7 登记、website repository en/zh 参考页（gen:reference 再生成）。与兄弟子项 `tag.image-version`（tag 产品，specs/tag/）无强依赖、可并行；共享 catalog/coverage/drift-baseline 以先合入者为基、后者 rebase 追加，仅追加本资源条目，避免重复修改已交付共享文件。本子项从最新 `origin/main`（当前 2ff9036）实施。
- ListRepoTag 已被 delete binding 的 `api_calls` 声明消费，本轮 probe hook 复用同一 API，drift 覆盖不新增未声明 API；probe `api_calls` 声明为留痕增量。

## 验证与清理

授权执行端：本机 ARUN。身份 `<e2e-profile>`（External credential_process，`ECCTL_ALIYUN_CONFIG_PATH=<private-aliyun-config-path>`，pin AccountId `<account-id>` / RAMUser `<ram-user-id>`）。地域固定 `cn-beijing`。真实身份、实例与配置路径值仅存在于 run-local `e2e.local.yaml` 与私有配置，不写入仓库。

地域绑定前置：测试账号在 cn-beijing 持有 RUNNING 的 Enterprise_Basic 实例 `<cri-instance-id>`（ResourceGroupId `<resource-group-id>`），经只读 ListInstance 实证；默认候选地域均 TotalCount=0。在 `e2e.local.yaml` 的 cn-beijing profile 声明 `acr.instance` 前置（mode=lookup，不 teardown），用例 `requires_prerequisites: [acr.instance]`。严禁删除共享实例，不对共享实例做任何变配。一次性 fixture 准备涉及的公网 ACL 临时增删在下文「共享实例公网 ACL 临时授权请求」中**显式请求本设计批准授权**；未获批准则 fixture 步骤不执行，按真实阻塞走人工 Gate，不自动降级为离线例外。

### 镜像版本展示/过滤的 E2E 覆盖（本轮新增/变更）

变更操作面：`get`（新增 `--with-tags` 路径）、`list`（新增 `--filter tag=` 路径）。create/update/delete 行为不变，但用例文件新增步骤会改变 case fingerprint，故 live 轮整案重跑 repository-lifecycle（5 操作一并复核）。断言（public 面，run-id 前缀命名）：

1. 空仓库展示：对 run-scoped 仓库 `<run-repo-a>` 执行 `ecctl acr repository get <repo_id> --instance ... --with-tags` → `tags: []` 显式输出、无 `tag_count`（0 省略）、`actions[]` 含 ListRepoTag；默认 get（不带 --with-tags）输出与基线一致、`actions[]` 无 ListRepoTag。
2. name 对展示：`get --namespace <run-ns> --name <run-repo-a> --instance ... --with-tags` → 与步骤 1 视图一致，`actions[]` 仅 GetRepository+ListRepoTag（无额外 GetRepository 解析调用）。
3. 无匹配过滤：`list --instance ... --filter tag=ecctl-absent-<run-id>` → 无仓库命中（repositories 空/省略）、**无顶层 total**、pagination 正常。
4. 客户端冲突：`list --filter tag=a --filter tag=b` → exit 1 `ConflictingParameters`，零 API 调用。
5. 非空展示（fixture 步骤，`requires_prerequisites: [acr.repository_image]`）：`get <fixture-repo-id> --instance ... --with-tags` → `tags` 含 v1/v2（每项 tag/digest/image_size/status/image_create/image_update 非空断言）、`tag_count=2`、无 `tags_next_token`。
6. 命中过滤（fixture）：`list --instance ... --filter repo-namespace=<fixture-ns> --filter tag=v1` → 含 fixture 仓库、无顶层 total；`--filter tag=ecctl-absent-<run-id>`（同 namespace 约束）→ 不含 fixture 仓库。
7. 既有 delete 安全语义步骤（空检查、非空拒删、--force、name 对删除）保留，非空拒删步骤继续以 ListRepoTag `TotalCount>=1` 守卫；仅两处消失断言（步骤 6/8 删除后的 get）由「立即 NotFound」改为「有限轮询 NotFound（exit 4）」，以匹配异步删除契约（见下文「消失断言的有限轮询」）。

fixture 就绪前步骤 5/6 不进入 live 执行（与既有非空拒删步骤同一 gate）；展示/过滤的 live-pass 断言以 fixture 就绪为前提，不预设离线例外。

### 共享实例公网 ACL 临时授权请求（需本设计批准明确授权）

本轮显式请求：批准本设计即授权执行 Agent 在 live 阶段为准备非空 fixture 对共享实例公网 endpoint ACL 做**一次临时精确 /32 增删**，边界如下，超出即属未授权：

- 仅新增一条 `Entry=<runner 出口 IP>/32`（准备时实时解析）、`EndpointType=internet`、`ModuleName=Registry`、Comment 带 run 标记；不修改/删除任何既有条目。
- 镜像推送完成后立即 DeleteInstanceEndpointAclPolicy 移除该条，并 ListInstanceEndpoint 回读确认与基线一致；失败路径也必须移除（teardown 兜底）。
- 除该条 ACL 外不对共享实例做任何变配；不删除/重建实例。
- 若批准时未授权该 ACL 增删（打回或附条件批准），fixture 准备不执行，live 阶段就具体缺项走人工 Gate。

### delete 安全语义的 E2E 覆盖（2026-11-30 轮已交付；本轮仅两处消失断言改为有限轮询，其余原样保留）

最小依赖与断言（run-id 前缀命名，public 面）：

1. `ecctl acr namespace create`（依赖，run-scoped 命名空间）→ 回读命名空间存在。
2. `ecctl acr repository create --instance <cri-instance-id> --namespace <run-ns> --name <run-repo-a> --repo-type PRIVATE --summary <text> --tag-immutability true` → 断言 id 前缀 `crr-`、name/namespace/repo-type/summary/tag-immutability 与入参一致；capture repo_id。
3. `ecctl acr repository get <repo_id> --instance ...` 与 name 对 `get --namespace <run-ns> --name <run-repo-a>` → 回读一致（自然键归一）。
4. `ecctl acr repository list --instance ... --filter repo-namespace=<run-ns>` → 列表含本仓库。
5. `ecctl acr repository update <repo_id> --instance ... --repo-type PUBLIC --summary <new-text> --tag-immutability false` → get 回读 repo-type=PUBLIC、summary 更新、tag-immutability=false。
6. 空仓库无 `--force` 删除：`ecctl acr repository delete <repo_id> --instance ...`（run-scoped 仓库无镜像）→ 成功，`actions[]` 含 ListRepoTag 空检查证据；随后 get 有限轮询断言 NotFound（exit 4）（`poll: {interval: 5s, timeout: 60s}`，容忍异步 DELETING 窗口）。
7. 非空仓库阻止（专用 fixture，见下节）：先以辅助 `ecctl call cr ListRepoTag` 断言 fixture `TotalCount >= 1`（防止 fixture 意外为空时误删）；`ecctl acr repository delete <fixture-repo-id> --instance ...`（无 `--force`）→ 断言 exit 1、code `RepositoryNotEmpty`、未发生删除；随后 get 回读 fixture 仍存在、ListRepoTag `TotalCount` 不变。该步骤声明步骤级 `requires_prerequisites: [acr.repository_image]`。该前置当前为待完成前提（见下节），fixture 就绪前本步骤不进入 live 执行；非空拒删的验证目标保留。
8. `--force` 跳过检查 + name 对删除：创建第二个 run-scoped 仓库 `<run-repo-b>` → `ecctl acr repository delete --instance ... --namespace <run-ns> --name <run-repo-b> --force` → 成功，`actions[]` 含 GetRepository 解析、不含 ListRepoTag（跳过证据）；随后 get 有限轮询断言 NotFound（exit 4）（poll 参数同步骤 6）。
9. 离线单测（CallRaw 层 mock，补齐 live 无法构造的形态）：多页遍历后页出现镜像 → 阻止；中途页查询失败 → 阻止且无 DeleteRepository 调用；HTTP200 业务码失败 → 阻止；全部页为空 → 放行；`--force` 时有镜像也跳过检查；name 对 + 无 `--force` 先解析后检查；`REPO_NOT_EXIST` → NotFound exit 4。

### 消失断言的有限轮询（runner opt-in 扩展，本轮新增）

背景与根因：live R3（2026-12-17，候选 85dc9c0）整案唯一失败步为基线用例步骤 `force-deleted repository is absent`——force 删除返回 `deleted=true` 后立即 GetRepository，服务端在异步 DELETING 窗口内返回 exit 0，用例期望 exit 4 not_found（R2 同步通过属时序偶然）。runner 现状无断言级重试：`stepRetryDelays` 仅覆盖瞬态网络错误，Step schema 无 retry/poll 字段，`run` 直接 exec 非 shell，无法在用例内写轮询循环。修复必须扩展 runner 或调整断言语义，二者均涉验收决策，故随本设计重审。

选定方案（A）：Step 新增 opt-in `poll` 字段（mapping，子字段 `interval`/`timeout`，Go duration 字符串如 `5s`/`60s`）。语义：执行步骤命令并评估 exit/expect/assert，任一不通过则等待 `interval` 后重跑整条步骤命令，直至全部通过或累计时间达到 `timeout`；通过时以该次尝试的输出为准（capture 取最终成功尝试）；超时失败时报告最后一次尝试的完整诊断与尝试次数。有界：尝试次数上限 = ⌊timeout/interval⌋+1，不无限重试；每次失败尝试记录尝试序号与失败摘要日志（RequestId 留痕）。既有瞬态网络错误重试保留为单次尝试内部行为，与 poll 正交、互不改变。

安全边界（caselint 强制校验）：`poll` 仅允许用于 `run` 为只读查询命令（`get`/`list`）且无 `teardown` 的步骤；对 mutation 命令（create/update/delete 等）、`local` action 或带 teardown 的步骤一律拒绝，杜绝断言失败触发重跑变更操作。取值约束：`0 < interval ≤ timeout ≤ 300s`。未声明 `poll` 的步骤与用例行为、字节逐字不变。

应用与参数：仅两处消失断言步骤 `deleted repository is absent` 与 `force-deleted repository is absent` 声明 `poll: {interval: 5s, timeout: 60s}`（实测 DELETING 窗口约 5s，60s 为 12 倍裕量，最多 13 次尝试）。验收目标「删除后 GetRepository NotFound（exit 4）、`$.error.kind=not_found`」不变，仅容忍异步窗口；仓库永不消失仍会在超时后失败，不弱化消失语义。

落点与验证：`e2e/internal/scenario/scenario.go`（Step 字段与解析）、`e2e/internal/runner/runner.go`（poll 执行环）、`e2e/internal/caselint/lint.go`（安全边界与取值校验）、`e2e/CASE_AUTHORING.md` §5（轮询用法与边界）、对应单测：首尝即过（零额外调用）、DELETING→NotFound 转移后通过、超时失败报告最后一次尝试与尝试次数、caselint 各拒绝形态（mutation/local/teardown/非法 duration/interval>timeout/超上限）、无 poll 用例行为不变。用例文件变更 → case fingerprint 变化 → live 轮整案重跑 repository-lifecycle（R2 修复本就要求整案重跑，不新增轮次负担）。CLI 生产代码零变更、零新增 API 调用声明、零新增 RAM 权限与计费。

已否决备选：B｜缺席断言放宽为接受 DELETING 或 not_found——改动最小但仓库永不消失也会通过，弱化「消失」验收语义，不采纳；C｜CLI delete 内加等待——违反 additive「不改既有 delete 行为/输出」约束，超出范围，不采纳。

### 专用非空 fixture（一次性准备，待完成前提）

事实（2026-11-30 轮只读实证，live 预检时复核现状）：共享实例内现有 2 个仓库均为空（ListRepoTag TotalCount=0）；`CreateRepoTag`/`CreateRepoSyncTask` 均要求已有源镜像，无法从零构造非空；执行端无 docker daemon；实例公网 endpoint 已启用但 ACL 仅放行 `127.0.0.1/32`，执行端出口 IP 被阻（连接超时）。因此当前唯一已识别的非空构造路径是一次性最小镜像推送，需对共享实例公网 ACL 临时增加一条精确 `/32` 白名单（准备完成后立即移除并回读核对）。该 ACL 增删已在上文「共享实例公网 ACL 临时授权请求」中显式请求本设计批准授权；获准后按下列步骤执行，未获准则不执行并走人工 Gate，不预设自动降级为离线例外。live 预检先只读复核 fixture 是否已存在（含兄弟子项已获准准备的可复用非空仓库）；已有获准非空 fixture 时直接复用并登记，跳过推送与 ACL 触点。

准备步骤（仅在本设计批准含 ACL 授权、或复用已获准 fixture 时执行；执行 Agent 操作，全程日志留痕；真实值不入仓库）：

1. 只读 ListInstanceEndpoint 记录 ACL 基线。
2. CreateInstanceEndpointAclPolicy（`InstanceId`、`EndpointType=internet`、`Entries=[{Entry: <runner-egress-ip>/32}]`、`ModuleName=Registry`、Comment 带 run 标记）——仅新增该条，不触碰既有条目；出口 IP 在准备时实时解析。
3. 创建专用命名空间 `<fixture-ns>` 与仓库 `<fixture-repo>`（PRIVATE，`ecctl acr namespace/repository create`）。
4. GetAuthorizationToken（`InstanceId`、`ExpiresInHours=1`）获取临时 Registry 凭证（凭证不落日志）。
5. 以标准 Docker Registry HTTP API V2 流程（token 鉴权）经 HTTPS 向 `<instance-name>-registry.cn-beijing.cr.aliyuncs.com` 推送最小 scratch 镜像（空 config + 最小 layer，KB 级），同一 manifest 打 2 个 tag（v1/v2）；用标准库 HTTP 客户端脚本实现，无 docker 依赖。
6. DeleteInstanceEndpointAclPolicy 移除第 2 步新增条目；ListInstanceEndpoint 回读确认 ACL 与基线一致。
7. ListRepoTag 回读 `TotalCount=2`；将 fixture 写入 `e2e.local.yaml` 前置 `acr.repository_image`（字段 `instance_id`、`repo_id`；mode=lookup，不 teardown）。`e2e/internal/prereqcheck` 的字段校验已登记（`ACRRepositoryImage`，instance_id/repo_id），无需新增。

fixture 归属与安全：专用命名空间/仓库仅含最小测试镜像，可再创建；用例永不删除 fixture（阻止断言本身 fail-closed，且步骤 7 有非空守卫）；若回归导致误删，用例失败且 fixture 可按上述步骤重建。fixture 长-lived、零计费。ACL 临时增删是对共享实例的唯一触点，移除后实例配置与基线一致。

### 已知服务端阻塞（记录，设计获批后处理）

UpdateRepository 服务端 InternalError 跨 R1/R2 持续（cn-beijing 企业版）：R1 对 3 个仓库、全参数形态（含仅必填最小请求）一致失败；官方 aliyun CLI 3.5.4 同凭证交叉验证同败；RAM AdministratorAccess 排除权限；跨 10 分钟重试同败。关键 RequestId：`01A22078-C4BF-52D8-B244-C077F1E1B413`、`01A2207A-F094-5BE7-BA7A-25FB8B240DE0`（aliyun CLI）、`01A2207E-7288-52CB-B85E-D5BF059D64D5`、`01A22094-D12D-5CFB-BC7E-B77EA95EB289`（R2 最终公开轮）。官方文档错误码表无 InternalError，公开勘误检索无果。设计获批后在 live 阶段复测 update；若持续，按 RequestId 另行发起人工 Gate（服务核查后复测或批准离线例外），不在本设计内盲目重试。

### 清理与门禁

清理顺序：先 run-scoped 仓库（teardown 兜底用 `--force`）后 run-scoped 命名空间（命名空间级联兜底）；teardown 钩子保证失败路径也清理 run-scoped 资源。fixture 与共享实例不清理。无新增付费资源、零预算消耗。

门禁：先跑 `make -C e2e lint`；public 用例 runner 参数 `--ecctl-bin e2e/bin/ecctl-public --surface public`。离线检查整个匹配能力面，拒绝无效条目；live 整案重跑 repository-lifecycle（变更操作 get/list 必须 `live-pass`，create/update/delete 随案复核）及必要依赖（namespace create/delete、instance lookup、repository_image lookup），逐项 `live-pass`、无新增 `offline`/invalid（经批准的例外除外）、清理已确认。UpdateRepository 既有服务端 InternalError 阻塞若复现，按上文「已知服务端阻塞」走人工 Gate，不盲目重试。

## 暂不进入主命令面的 API

- 镜像 tag/层主命令：`DeleteRepoTag`、`GetRepoTag`、`CreateRepoTag`、`ListRepoTagScanResult` 等（tag 生命周期与扫描）由兄弟子项 `tag.image-version` 承载，不在 acr 下重复建设。`ListRepoTag` 在本资源内仅作 delete 内部前置查询、`get --with-tags` 附加详情与 `list --filter tag=` 派生过滤，不暴露独立命令。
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
- 固定元数据锁 `aliyun/aliyun-openapi-meta@8bf66d26550db93f246074b900baeab4a8fa83de`（`cr/2018-12-01`；2026-12-15 经 `make metadata-prepare` 对初始 pin 674230d8a80b7797a10cf5cebce4a5f529796577 离线核对 ListRepoTag/ListRepository/GetRepository 请求必填项、分页优先级与响应字段；2026-12-17 rebase 锁前移，三个 API 契约逐项比对零结构变更）
- 官方文档页 2026-12-15 经 waza:read 本地抓取逐页核对：ListRepoTag（InstanceId/RepoId 必填、NextToken/MaxResults 优先、RAM `cr:ListRepositoryTag`、Images 字段）、ListRepository（InstanceId 必填、无 tag 参数、RepoStatus 枚举）、GetRepository（RepoId 或 name 对二选一）
