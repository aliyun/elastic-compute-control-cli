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
- 生命周期：`create` 为同步创建接口（立即返回 BuildRuleId），默认回读 GetArtifactBuildRule 输出规则视图；加速镜像转换任务本身异步执行，不在本资源等待范围。规则无删除/更新/列表 API；实测删除仓库不级联删除规则，实例存续期间无回收接口，唯一回收路径是释放所属实例（见「实测契约」）。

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
- 实例规格前提（官方文档 + live 实证）：加速镜像构建规则创建仅限企业版标准版和高级版，基础版不支持；金融云、政务云地域暂不支持加速镜像转换。按需加载用户指南称「仅索引模式支持基础版、标准版或高级版」，与 Create API 文档不一致：口径差异已按 Create 约束由 live 实测落定，`Enterprise_Basic` 含仅索引模式一律拒绝（见「实测契约」）。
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
- 实例前提：付费前置是企业版实例（`acr.instance`，BSS 预付费，不在 cr/2018-12-01）。创建规则要求标准版或高级版实例；实测 `Enterprise_Basic` 一律返回 `INSTANCE_SPECIFICATION_NOT_SUPPORT`（含仅索引模式，见「实测契约」）。E2E 前置为 run-scoped 企业版标准版实例（`acr instance create --spec standard --period 1 --site cn`，cn-beijing），同轮退订释放（预算与授权见「验证与清理」）；命名空间/仓库免费。若维护者提供既有标准版/高级版实例作前置可免新购，但须显式接受该实例存续期间本轮规则无法删除（规则无删除 API 且删仓不级联），或提供可释放的专属实例。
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
- 预检（先于规则写操作）：创建本轮专属标准版实例 `ecctl acr instance create --spec standard --period 1 --site cn`（cn-beijing，付费操作，见「授权与预算」），轮询 `ecctl acr instance get` 至 RUNNING 且 `InstanceSpecification=Enterprise_Standard`；创建 run-scoped 命名空间与仓库（`acr namespace create` + `acr repository create`）；以不存在的 `crabr-` 调 `artifact-build-rule get` 确认 absence 归一（`BUILD_RULE_NOT_EXIST` → exit 4）后再执行创建。实例创建失败（含 `OSS_TOO_MANY_BUCKETS`）保留 RequestId 交维护者，不静默跳过。
- 用例（run-scoped 命名空间/仓库名，run-id 前缀）：
  1. `create --instance <cri-id> --repository <crr-id> --parameters '{"image_index_only":false,"priority":3}'` → 断言 `actions[]` 含 `CreateArtifactBuildRule`（及回读 `GetArtifactBuildRule`）、stdout `build_rule.id` 以 `crabr-` 开头，回读字段与创建参数一致。
  2. `get <crabr-id> --instance <cri-id> --repository <crr-id>` → 断言 `id`、`scope_type=REPOSITORY`、`scope_id=<crr-id>`、`artifact_type=ACCELERATED_IMAGE`；`parameters` 按 live 回读断言（`priority` 为数值，`image_index_only` 为布尔）。
  3. `get` 不存在 `crabr-` → 按首轮实测 absence 业务码归一为 `NotFound`（exit 4）。
- 验收明确要求的可选行为（仅索引模式与附加参数）：依赖参数 `--parameters` 的 `image_index_only`、`priority`（`priority_file` 如需验证，传单行绝对路径的 Base64，如 `/home/test/` 的 `L2hvbWUvdGVzdC8=`）；预期 create 后 get 回读与传入一致。仅索引模式与附加参数在本轮专属标准版实例上验证（基础版一律拒绝，见「实测契约」）；不放宽断言接受静默丢弃。
- 清理顺序（依赖逆序；无 DeleteArtifactBuildRule API，规则回收依赖释放本轮专属实例，见「实测契约」）：
  1. 删除 run-scoped 仓库：`ecctl acr repository delete <repo> --instance <cri-id> --namespace <ns> --force`（仓库内有规则等子对象时需 `--force`），轮询 `acr repository get` 至 `NotFound`（exit 4；DeleteRepository 异步 DELETING 窗口，使用 e2e `poll` 断言机制）。不断言删仓后规则消失（实测删仓不级联删规则），也不以「规则仍存在」作反向断言，避免把未文档化的云侧 GC 时序变成硬门禁。
  2. 删除 run-scoped 命名空间：`ecctl acr namespace delete <ns> --instance <cri-id> --force`（空命名空间可省 `--force`），轮询至 `NotFound`；仓库异步 DELETING 期间的 `DependencyViolation` 属预期，待仓库消失后重试。
  3. 退订本轮专属实例：`ecctl acr instance delete <cri-id> --site cn --delete-option default-oss-bucket`（RefundInstance，仅退还实付金额、已使用代金券不退、实例不可恢复），轮询 `acr instance get` 回读 `INSTANCE_NOT_EXIST` 确认释放。退订失败保留 RequestId 人工 Gate 交维护者，不静默跳过。
  4. 默认桶清理：`<instance-id>-registry` 在 External profile（无 expected_account_id）下被 delete-option 保守标记 retained。由执行 Agent 按归属证据链核验（桶名=本轮实例 ID+`-registry`、GetBucketInfo Owner.ID=STS pin 账号、CreationDate 在本轮窗口、不在 run 前 ListBuckets 清单），确认全部键位于 `docker/registry/v2/` 或本轮 ns/repo 的 `recyclebin/` 前缀后，逐版本 DeleteObject 清空 → 三重空桶探测 → DeleteBucket → GetBucketInfo 回读 NotFound。共享桶/既有桶/归属不明桶禁止此路径。
  5. 规则随实例释放不可达：`artifact-build-rule get <crabr-id>` 返回 `INSTANCE_NOT_EXIST`（exit 2 service 透传，非 NotFound），确认无可达残留规则。
  - 只清理本 run 创建的资源，不触碰共享实例与既有仓库/命名空间；禁止在共享实例上创建规则（规则无删除 API 且删仓不级联，会留下实例存续期间无法删除的规则）。
- 授权与预算：E2E 常设预算为每轮 1 个 run-scoped 企业版标准版实例（cn-beijing，1 个月订阅）+ 免费 run-scoped 命名空间/仓库，实例同轮退订。只读询价 `GetSubscriptionPrice` 原价 1390 CNY、实付 541.82 CNY（合同优惠 3.898 折，RequestId `01A28B13-BFA3-5517-BB9E-3BD497787232`）；单轮最大预算敞口为实付 541.82 CNY，同轮退订后净成本为已使用部分。先例：`acr.rule` 的 run 自建 advanced 源实例、`acr.instance.custom-domain` 与 privatelink 的付费实例 E2E。该常设预算须维护者在本次设计审批中确认；若维护者提供既有标准版/高级版实例作前置可免新购（须显式接受规则残留，见「权限与计费前提」）。账号 OSS 桶数量已接近上限（观察时 180 个），注意 `OSS_TOO_MANY_BUCKETS`：默认桶创建受阻时先释放桶配额或改用可清理的既有空桶（`--default-oss-bucket=false --instance-storage-name <bucket>`），不静默跳过。
- 门禁：先 `make -C e2e lint`；public 用例 `--ecctl-bin e2e/bin/ecctl-public --surface public`；离线校验整个匹配能力面；live delta 要求本资源 `create`、`get` 均 `live-pass`，无新增 `offline`/invalid 条目；命名空间/仓库依赖操作保持既有 `live-pass`。

## 实测契约（live 实证，2026-12-18/19）

- 规格前提：`Enterprise_Basic` 对 Create 一律返回 `INSTANCE_SPECIFICATION_NOT_SUPPORT`，与可选参数无关——完整参数（RequestId `01A2893E-10B2-5E25-ABCE-659C2BBC0A24`）、仅必填四参数（`01A2893F-0949-57DA-8609-A64D9C0754FD`）、仅索引模式 `{"image_index_only":true}`（`01A2893F-4639-503A-8595-44A4118FEA9D`）三次同码；`Enterprise_Standard` 创建成功。按需加载指南与 Create API 文档对基础版的口径差异以 Create 约束为准。
- Get absence：不存在的 `crabr-` 返回 HTTP 200 + `Code=BUILD_RULE_NOT_EXIST`（RequestId `01A2890C-397E-54A0-8926-D579DBF9E25C`），归一后 CLI exit 4（RequestId `01A28918-EF68-55D6-A8B5-BE08F0C6E8AB`）。
- `Parameters` 持久化：create 传 `{"image_index_only":false,"priority":3}`，get 回读一致（`priority` 数值、`image_index_only` 布尔）。
- 删仓不级联：`GetRepository` 已 `REPO_NOT_EXIST` 后 >3 分钟（含 13 次 5s 轮询），`GetArtifactBuildRule` 仍返回完整规则；观察窗口有界，不对云侧最终 GC 做断言。实例存续期间无规则回收 API。
- 实例退订后规则不可达：get 返回 HTTP 200 + `Code=INSTANCE_NOT_EXIST`（RequestId `01A28B1B-2D62-505A-AFBA-ED1A0865FC20`），CLI exit 2 service 透传，不做推测性 NotFound 归一。
- 默认桶：External profile（无 expected_account_id）下 `--delete-option default-oss-bucket` 对桶保守 retained；仓库 `delete --force` 后元数据移入桶内 `recyclebin/` 前缀、blob 残留，实例退订后 ACR 不再 GC，须由执行 Agent 按归属证据链清理（见清理顺序）。

## 待核实契约（live 观察项，不阻塞设计）

- CreateArtifactBuildRule 写入侧 `priority_file` 字段的持久化与回读形态（`image_index_only`、`priority` 已实证持久化，见「实测契约」）；若服务端忽略部分字段，按观察记录并在实现轮调整参数契约（不改变命令面）。
- 重复创建同一仓库规则的返回语义（新 ID/覆盖/业务码错误）；不预设幂等，仅观察。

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
- live 实证（2026-12-18/19，cn-beijing，run `248live1-f9885c` / `248live3-a7c3`）：规格前提、absence 码、`Parameters` 持久化、删仓不级联与退订后不可达，见「实测契约」；原始证据保留在执行端本地 `ecctl-248-live-r1/`、`ecctl-248-live-r3/` 任务目录，不进入仓库。
- 仓库先例：`docs/design/acr/namespace.md`（`Parameters` 键归一与权限前提）、`docs/design/acr/rule.md`（本资源排除声明）、`docs/design/acr/repository-release.md`（嵌套资源命令形态与独立设计文档）。