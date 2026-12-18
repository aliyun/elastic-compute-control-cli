# acr repository artifact-build-rule

资源：ACR 镜像仓库加速镜像构建规则（容器镜像服务企业版实例内，仓库级加速镜像转换规则）

优先级：P1（ACR 扩展，承接 Issue #248 / 父范围 #147）

别名：`abr`（资源名 `artifact-build-rule` 含连字符，按仓库约定声明产品内别名；`ecctl acr repository abr <action>`，只作输入捷径，schema 自省与参考文档保留 canonical 名）

规范资源 ID：`acr.repository.artifact-build-rule`（嵌套资源，父资源 `acr.repository`；spec 文件 `specs/acr/repository-artifact-build-rule.yaml`，`parent: repository`，沿 `acr.repository.release` 的 `<parent>-<resource>` 命名先例；命令、schema 自省与文档索引保留完整嵌套路径，不压平为 `acr.artifact-build-rule`）

API 产品码：`cr`；API 版本：`2018-12-01`；风格：RPC（query 参数，HTTP|HTTPS，GET|POST）。固定元数据锁 `aliyun/aliyun-openapi-meta@aeefa2238d97887bc998f6f446633e61ac87eeef`（`internal/openapimeta/manifest.json`，cr/2018-12-01 共 127 操作）已含本资源的 `CreateArtifactBuildRule`、`GetArtifactBuildRule`，参数已逐项与官方帮助文档核对。

kind：`regional`；identity.field：`id`（`BuildRuleId`，`crabr-` 前缀）；output_root：one=`build_rule`（无 list 操作，不定义 many）。`--instance`（InstanceId，`cri-` 前缀）与 `--repository`（ScopeId，仓库 ID，`crr-` 前缀）为定位参数。

本文件只描述 `ecctl acr repository artifact-build-rule` 的 interface 级命令设计：每个操作命令对应哪些 ACR API、参数契约与输出归一；不展开完整 flag 与输出结构。最终字段名与参数细节在资源 spec（`specs/acr/repository-artifact-build-rule.yaml`）中定义。

## 设计目标与范围

覆盖仓库级加速镜像构建规则的创建与回读：`create`、`get`。锁定 OpenAPI 面仅此两个操作：cr/2018-12-01 元数据锁内不存在 `ListArtifactBuildRule`、`UpdateArtifactBuildRule`、`DeleteArtifactBuildRule`，因此命令面不提供 `update`、`delete`、`list`。加速镜像转换任务与日志 API（`ListArtifactBuildTaskLog`、`GetArtifactBuildTask`、`CancelArtifactBuildTask`）属独立任务类，不进入本资源命令面。

与既有资源边界：`acr.rule` 的 `build` 类型对应 `CreateRepoBuildRule`/`ListRepoBuildRule` 等源码构建规则，`docs/design/acr/rule.md` 已明确将加速镜像构建规则排除在 #248 之外、列为不同资源；本资源为独立嵌套资源，不改动 `acr.rule`。

命令形态：

```bash
ecctl acr repository artifact-build-rule create --instance <cri-id> --repository <crr-id> [--parameters '{"image_index_only":false,"priority":3}']
ecctl acr repository artifact-build-rule get <crabr-id> --instance <cri-id> --repository <crr-id>
```

## 资源身份与 CLI 作用域

- 层级：`ecctl acr repository artifact-build-rule <action>`，父资源 `acr.repository`（与 `acr.repository.release` 同层级模式）；`--instance` 与 `--repository` 在所有操作必填。
- 规则身份为 `BuildRuleId`（`crabr-` 前缀）；`create` 从响应 `BuildRuleId` 取 id 并回读规则视图，`get` 以位置参数 `<build-rule-id>` 定位。
- 两个 API 均要求 `ScopeType` 与 `ArtifactType`，且当前唯一合法枚举值分别为 `REPOSITORY`（仓库级生效）与 `ACCELERATED_IMAGE`（生成加速镜像）。这两个常量由绑定固定下发，不暴露为 CLI flag（资源本身只承载仓库级加速镜像规则，不要求调用方记忆 OpenAPI 枚举）；若未来 API 增加取值再增量暴露 flag。
- 输出视图（snake_case，去掉 `Code`/`IsSuccess`/`RequestId` 包装层）：`id`（BuildRuleId）、`scope_type`、`scope_id`、`artifact_type`、`parameters{image_index_only, priority, priority_file}`；空白字段按输出规则省略。mutation 输出 `actions[]` + 最新规则视图，不输出顶层 `request_id`。
- 生命周期：`create` 为同步创建接口（立即返回 BuildRuleId），默认回读 GetArtifactBuildRule 输出规则视图；加速镜像转换任务本身异步执行，不在本资源等待范围。

## `ecctl acr repository artifact-build-rule create`

调用 API：

- [CreateArtifactBuildRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createartifactbuildrule)：创建仓库级加速镜像构建规则，返回 `BuildRuleId`。
- [GetArtifactBuildRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getartifactbuildrule)：创建后回读规则视图（同步默认）。

参数契约（官方文档 + 固定元数据一致）：

- 必填：`InstanceId`（`--instance`）、`ScopeType`（固定 `REPOSITORY`）、`ScopeId`（`--repository`，仓库 ID）、`ArtifactType`（固定 `ACCELERATED_IMAGE`）。四参数在官方文档与元数据 `required:true` 一致。
- 可选：`Parameters`（附加参数，object；元数据 `param_style: json`）→ `--parameters`，接受 JSON 字符串或 `@file.json`，字段用 snake_case：`image_index_only`（boolean，是否开启仅索引模式）、`priority`（integer，任务优先级 1–5）、`priority_file`（string，加速镜像预取文件列表，每行一个绝对路径，Base64 编码）。
  - Create 官方文档仅标注 `Parameters` 为 object「附加参数」、未展开内部字段；内部字段以 GetArtifactBuildRule 响应字段与同名 `ArtifactBuildRuleParameters`（`acr.namespace` 的 `DefaultRepoConfiguration`，`specs/acr/namespace.go` 先例已含 `image_index_only`）对齐。
  - 键归一：before hook 将 snake_case 键映射为 API PascalCase（`image_index_only`→`ImageIndexOnly`、`priority`→`Priority`、`priority_file`→`PriorityFile`），未知键原样透传，沿用 `normalizeACRArtifactBuildRuleParameters` 先例。该映射为纯键名大小写转译，与 namespace 先例一致，不新增 `cli-design-rules.md` 第 7 节 API 转译条目。
  - 未传 `--parameters` 时请求不携带 `Parameters` 字段，不隐式发送 `{}`，避免改变云 API 默认行为。
- 权限：`cr:CreateArtifactBuildRule`；回读需 `cr:GetArtifactBuildRule`。
- 实例规格前提（官方文档）：加速镜像构建规则创建仅限企业版标准版和高级版，基础版不支持；金融云、政务云地域暂不支持加速镜像转换。按需加载用户指南称「仅索引模式支持基础版、标准版或高级版」，与 Create API 文档不一致：以 Create API 文档约束为准，并列入「待核实契约」由 live 首轮实证。
- 失败语义：Create 业务码原样透传（exit 2 等）；不做幂等伪装，重复为同一仓库创建规则的返回语义（新 ID/覆盖/业务码错误）官方未写明，live 仅观察不改写为 get。API 无 `DryRun` 参数，不提供 `--dry-run`。若创建成功但回读未命中规则，按失败处理（不伪装成功）。
- 注意事项：`--repository` 只接受仓库 ID（`crr-` 前缀，8 个仓库规则 API 均以 RepoId 为作用域）；不做 namespace+name 到 RepoId 的隐式解析，用户可先经 `ecctl acr repository get/list` 取得。

## `ecctl acr repository artifact-build-rule get`

调用 API：

- [GetArtifactBuildRule](https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getartifactbuildrule)：按 InstanceId + ScopeType + ScopeId + ArtifactType + BuildRuleId 读取规则详情。

参数契约：

- 必填性差异：官方文档五参数（`InstanceId`、`ScopeType`、`ScopeId`、`ArtifactType`、`BuildRuleId`）均标「必填」；固定元数据仅 `InstanceId` 的 `required:true`，其余四参数 `doc_required:true` 而 `required:false`。以官方文档为准，五参数全部必填：CLI 暴露 `--instance`、`--repository` 与位置参数 `<build-rule-id>`，固定下发 `ScopeType=REPOSITORY`、`ArtifactType=ACCELERATED_IMAGE`。
- probe 字段映射（snake_case）：`id: $.BuildRuleId`、`scope_type: $.ScopeType`、`scope_id: $.ScopeId`、`artifact_type: $.ArtifactType`、`parameters: $.Parameters`（内含 `image_index_only`、`priority`、`priority_file`）。`priority` 保持数值类型；`priority_file` 保持 API 返回的 Base64 字符串原样输出，不隐式解码（多行 Base64 项无法安全自动拆分）。
- absence 归一：GetArtifactBuildRule 对不存在规则返回的业务码官方未文档化（cr HTTP 200 + 业务码形态）。按 per-product 既有模式：live 首轮以不存在的 `crabr-` 只读探针观测业务码；观测到后将该码归一为顶层 `NotFound`（exit 4），原始 `code/message/request_id` 保留在 `actions[]`；未观测到的业务码不做推测性映射，保持透传（exit 2）。该转译登记 `docs/design/cli-design-rules.md` 第 7 节并经本设计人工 review（条目文本见下）。

`cli-design-rules.md` 第 7 节登记条目（实施时追加）：

> acr repository artifact-build-rule absence 归一: cr/2018-12-01 ArtifactBuildRule 族不存在错误以 HTTP 200 + 业务码返回，通用 caller 会归一为 CloudAPIError（exit 2）。live 首轮只读探针观测到 GetArtifactBuildRule 的 absence 业务码后，按既有 per-product 模式在 `pkg/aliyun/acr_artifact_build_rule.go` 将其归一为顶层 `NotFound`（exit 4），原始 code/message/request_id 保留 `actions[]`；Create 业务码透传。未观测到的业务码不做推测性映射。该转译经 acr.repository.artifact-build-rule 设计审批（docs/design/acr/repository-artifact-build-rule.md）人工 review。

## 权限与计费前提

- RAM 权限（官方授权信息表）：`cr:CreateArtifactBuildRule`（访问级别 create）、`cr:GetArtifactBuildRule`（访问级别 get），资源类型均为 `*Instance`，ARN `acs:cr:{region}:{account}:instance/{InstanceId}`，无条件关键字与关联操作。E2E 执行身份需同时具备两项权限（测试账号由 AdministratorAccess 覆盖，live 首调实证）。
- 实例前提：付费前置是企业版实例（`acr.instance`，BSS 预付费，不在 cr/2018-12-01）。创建规则要求标准版或高级版实例；本子项不创建/变配实例，不新增付费预算。共享测试实例规格由 live 首轮确认（见「待核实契约」）；若规格不支持，按阻塞路径向维护者申请，不自行新建付费实例。
- 规则本身与仓库/命名空间同属实例内配置对象：命名空间与仓库免费（企业版基础版公开仓库配额 1000），加速镜像转换产生的加速镜像存储按 ACR 企业版计费规则随实例计费，本资源命令面不触发额外购买动作。
- 地域限制：金融云、政务云暂不支持加速镜像转换；E2E 固定 cn-beijing。

## 兼容性

- 纯新增：acr 产品新增嵌套资源，不改任何既有资源的命令、输出或行为；公开面资源，无隐藏面。
- 与 `acr.rule` 关系：`acr.rule --rule-type build`（CreateRepoBuildRule 等）行为保持不变；本资源为独立命令路径，不并入 `acr.rule`。
- 共享文件纪律（实现子项遵守）：`specs/acr/product.yaml` 只追加 `repository-artifact-build-rule`；`pkg/spec/catalog_generated.go` 由 `make generate` 重新生成并提交；`specs/acr/repository-artifact-build-rule.yaml` 新建（`schema_version: 2`、`product: acr`、`api_product: cr`、`resource: artifact-build-rule`、`parent: repository`）；`docs/design/acr/repository.md` 追加本资源的 `## \`ecctl acr repository artifact-build-rule create\`` 与 `get` 引用小节（`specs/lint_test.go` 对嵌套资源按父文档 `docs/design/acr/repository.md` 校验动作章节与 spec 操作集一致）；`docs/design/cli-design-rules.md` 第 7 节追加 absence 归一登记条目；`e2e/coverage.yaml` 只追加本资源条目。
- 设计文档章节顺序固定为 `create`、`get`（无 update/delete/list），与 `docs/design/cli-design-rules.md` 及 `TestSpecLintDesignDocOperationsOrder` 对齐；资源名 `artifact-build-rule` 含连字符，spec 声明别名 `abr`（`TestSpecLintLongResourceNamesHaveAliases`）。
- 批准后字节绑定：本文件自批准起不得再做任何修改（含纯排版），如需修订走 issue_plan 重新送审。

## 验证与清理（E2E）

- 执行端：获准执行端 profile `<executor-profile>`（External credential_process，`ECCTL_ALIYUN_CONFIG_PATH=<private-aliyun-config-path>`，pin AccountId `<account-id>` / RAMUser `<ram-user-id>`；真实取值仅保留在私有执行配置 `e2e.local.yaml` 与 Harness 任务上下文，公开文档不出现账号、RAM 身份或私有路径）。
- 地域固定 cn-beijing（金融云/政务云不支持）。
- 预检（只读，先于写操作）：`ecctl acr instance get` 确认实例 RUNNING 与规格；`ecctl acr repository list --instance <cri-id>` 确认目标 run-scoped 仓库（或先经 `acr namespace create` + `acr repository create` 创建）；以不存在的 `crabr-` 调 `artifact-build-rule get` 观测 absence 业务码，确定归一码后再执行创建。
- 用例（run-scoped 命名空间/仓库名，run-id 前缀）：
  1. `create --instance <cri-id> --repository <crr-id> --parameters '{"image_index_only":false,"priority":3}'` → 断言 `actions[]` 含 `CreateArtifactBuildRule`（及回读 `GetArtifactBuildRule`）、stdout `build_rule.id` 以 `crabr-` 开头，回读字段与创建参数一致。
  2. `get <crabr-id> --instance <cri-id> --repository <crr-id>` → 断言 `id`、`scope_type=REPOSITORY`、`scope_id=<crr-id>`、`artifact_type=ACCELERATED_IMAGE`；`parameters` 按 live 回读断言（`priority` 为数值，`image_index_only` 为布尔）。
  3. `get` 不存在 `crabr-` → 按首轮实测 absence 业务码归一为 `NotFound`（exit 4）。
- 验收明确要求的可选行为（仅索引模式与附加参数）：依赖参数 `--parameters` 的 `image_index_only`、`priority`（`priority_file` 如需验证，传单行绝对路径的 Base64，如 `/home/test/` 的 `L2hvbWUvdGVzdC8=`）；预期 create 后 get 回读与传入一致。若服务端对基础版或仅索引模式返回不支持业务码，记录观察并交维护者裁定规格前提，不放宽断言接受静默丢弃。
- 清理顺序（无 DeleteArtifactBuildRule API，规则随所属仓库生命周期消失）：
  1. 删除 run-scoped 仓库：`ecctl acr repository delete <repo> --instance <cri-id> --namespace <ns> --force`（仓库内有规则等子对象时需 `--force`），轮询 `acr repository get` 至 `NotFound`（exit 4；DeleteRepository 异步 DELETING 窗口，使用 e2e `poll` 断言机制）。
  2. 删除 run-scoped 命名空间：`ecctl acr namespace delete <ns> --instance <cri-id> --force`（空命名空间可省 `--force`），轮询至 `NotFound`。
  3. 回读确认规则已不可取：`artifact-build-rule get <crabr-id>` 返回 absence（exit 4），确认无残留规则。
  - 只清理本 run 创建的资源，不触碰共享实例与既有仓库/命名空间。
- 授权与预算：沿用既有 E2E 授权（共享实例只读前置 + run-scoped 免费命名空间/仓库），零新增付费。若首轮 live 实测共享实例规格不支持 `CreateArtifactBuildRule`，停止写操作并通过 `harness ask` 向维护者申请标准版/高级版测试实例或明确替代验证方式。
- 门禁：先 `make -C e2e lint`；public 用例 `--ecctl-bin e2e/bin/ecctl-public --surface public`；离线校验整个匹配能力面；live delta 要求本资源 `create`、`get` 均 `live-pass`，无新增 `offline`/invalid 条目；命名空间/仓库依赖操作保持既有 `live-pass`。

## 待核实契约（live 观察项，不阻塞设计）

- 共享测试实例的规格是否满足 CreateArtifactBuildRule 的标准版/高级版要求（Create API 文档与按需加载指南对基础版口径不一致）。
- GetArtifactBuildRule 的 absence 业务码（官方未文档化）；观测后按第 7 节条目落地归一。
- CreateArtifactBuildRule 写入侧 `Parameters` 内部字段语义（文档仅称「附加参数」）：`image_index_only`、`priority`、`priority_file` 是否持久化及回读形态，由 create 后 get 回读实证；若服务端忽略部分字段，按观察记录并在实现轮调整参数契约（不改变命令面）。
- 重复创建同一仓库规则的返回语义（新 ID/覆盖/业务码错误）；不预设幂等，仅观察。
- 删除所属仓库后规则是否随之消失；清理后 `get` 回读实证。

## 暂不进入主命令面的 API

- `ListArtifactBuildTaskLog`、`GetArtifactBuildTask`、`CancelArtifactBuildTask`：加速镜像转换任务与日志属独立任务类，不在本资源创建/回读范围。
- `List/Update/DeleteArtifactBuildRule`：cr/2018-12-01 元数据锁不存在。
- 镜像构建记录类 API（`CreateBuildRecordByRule`/`ListRepoBuildRecord` 等）：属 `acr.rule` build 类型与后续范围。

## 来源

- 官方文档（2026-12-18 经 waza:read 本地抓取核对请求参数、必填性与约束）：
  - <https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-createartifactbuildrule>
  - <https://help.aliyun.com/zh/acr/developer-reference/api-cr-2018-12-01-getartifactbuildrule>
  - <https://help.aliyun.com/zh/acr/user-guide/load-resources-of-a-container-image-on-demand>
- 固定元数据：`aliyun/aliyun-openapi-meta@aeefa2238d97887bc998f6f446633e61ac87eeef`，cr/2018-12-01（127 操作），`internal/openapimeta/manifest.json` 已核验，`make metadata-check` 通过；`CreateArtifactBuildRule`、`GetArtifactBuildRule` canonical 定义逐项核对。
- 仓库先例：`docs/design/acr/namespace.md`（`Parameters` 键归一与权限前提）、`docs/design/acr/rule.md`（本资源排除声明）、`docs/design/acr/repository-release.md`（嵌套资源命令形态与独立设计文档）。