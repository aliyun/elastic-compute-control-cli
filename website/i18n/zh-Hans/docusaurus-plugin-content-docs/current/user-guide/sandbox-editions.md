---
title: Sandbox 版本：容器版与极速版
description: 容器版（ACS Agent Sandbox）与极速版（FC 云沙箱）的完整占位符示例，含两版能力差异与依据。
---

# Sandbox 版本：容器版与极速版

本页为两个 sandbox 版本各提供一条可直接照做的完整示例：配置连接、准备模板、
创建沙箱、查询与状态操作，最后清理全部资源。所有尖括号中的值都是占位符。
本页不包含任何真实 API Key、账号 ID、集群域名、kubeconfig 内容或私有仓库凭证。

示例使用自 v0.3.0 起提供的公开命令。下文的默认接入点适用于已迁移到
`Sandbox/2026-08-20` 的构建。极速版实测记录来自 2026-12-28 的杭州地域。

## 版本对应关系

版本命名以官方
[Agent Sandbox 产品概述](https://help.aliyun.com/zh/agent-sandbox/product-overview/agent-sandbox-overview)
为准：

| 版本 | 产品 | ecctl 后端 | 数据面凭证 | 管理入口 |
| --- | --- | --- | --- | --- |
| 容器版（Container Edition） | ACS Agent Sandbox | `ECCTL_SANDBOX_BACKEND=acs` | sandbox-manager API Key，写入 `E2B_API_KEY` | Kubernetes SandboxSet 与 sandbox-manager HTTP 接口 |
| 极速版（Speed Edition） | FC 云沙箱（FC Agent Sandbox） | `ECCTL_SANDBOX_BACKEND=fc` | FC 云沙箱 API Key，写入 `E2B_API_KEY` | E2B 兼容接口与原生 Sandbox OpenAPI |

`ecctl sbx` 是 `ecctl sandbox` 的别名。两个版本都不同于使用 AgentRun OpenAPI 的
`ecctl agentrun sandbox`。E2B 官方服务与自托管 E2B（`ECCTL_SANDBOX_BACKEND=e2b`）
不在本页范围内；历史
[Sandbox 试用指南](https://github.com/aliyun/elastic-compute-control-cli/blob/main/docs/sandbox-guide.zh-CN.md)
覆盖三个后端的试用包背景。

## 约定与前置条件

- 先安装 ecctl v0.3.0 或更高版本，见
  [安装](../getting-started/installation.md)。
  下文使用的 `sbx api-key` 与 `sbx volume` 命令（如 `sbx api-key create`、
  `sbx volume update`）自公开发行版 v0.3.0 起才提供；v0.2.5 等更早的发行版
  没有这些命令。下文命令与 v0.3.0 发行版的公共面一致。请把新版 `ecctl` 置于
  `PATH` 最前面，或用绝对路径调用，避免被旧版安装遮蔽，并用 `ecctl --version`
  确认版本。
- 在 Bash 中执行示例，并准备 `jq`。默认输出为 JSON；创建成功的资源位于
  `.sandbox`、`.template`、`.team`、`.api_key`、`.volume`、`.template_cache`
  等根字段下。
- 执行前替换每个 `<占位符>`。不要把真实密钥、账号 UID、内网域名或 kubeconfig
  内容写入命令、文件、日志或 Issue。
- `--timeout-seconds` 设置远端沙箱存活时间；`--timeout` 设置本次 CLI 操作的
  等待预算。两者用途不同。
- 删除默认等到 API 确认资源不存在才成功。删除超时或查询失败会返回非零，
  不能视为已完成清理。
- 两个版本都不通过 ecctl 提供 `exec`、SSH、PTY、文件传输或 `run_code`。
  这些操作请使用对应后端的 E2B SDK。

## 容器版（ACS）：配置连接

前置条件由集群管理员准备
（[官方接入文档](https://help.aliyun.com/zh/cs/user-guide/connect-to-agent-sandbox-using-the-e2b-sdk)）：

- ACS 集群已安装 `ack-agent-sandbox-controller` v0.5.14-release.1 及以上、
  `ack-sandbox-manager` v0.6.0 及以上，并配置 Ingress Controller 与带 TLS 的
  域名。示例使用原生协议入口 `api.<domain>`。
- 已就绪的 SandboxSet，作为基础模板池。
- sandbox-manager 颁发的 API Key。admin Key 权限较大，日常建议使用租户 Key
  （[密钥与 Team 管理](https://help.aliyun.com/zh/agent-sandbox/manage-api-keys-and-teams)）。

将 CLI 指向集群入口，把 `sandbox.example.com` 替换为 `ack-sandbox-manager`
组件配置的实际域名：

```bash
export ECCTL_SANDBOX_BACKEND=acs
export E2B_DOMAIN=sandbox.example.com
export E2B_API_URL=https://api.sandbox.example.com
```

仅当集群使用私有 CA 时，追加管理员提供的 PEM 文件。域名校验仍然生效：

```bash
export ECCTL_SANDBOX_CA_FILE=/absolute/path/to/ca.pem
```

交互输入密钥，避免进入 Shell 历史：

```bash
read -r -s -p 'Sandbox API Key: ' E2B_API_KEY
printf '\n'
export E2B_API_KEY
```

所有远端端点必须使用 HTTPS；仅字面量环回地址允许 HTTP。ecctl 不会安装集群
组件，也不会读取 kubeconfig。

## 容器版（ACS）：完整示例

基础模板来自 SandboxSet 资源；此后端下 `ecctl sbx template create` 会被本地
拒绝。管理员按官方文档准备 `sandboxset.yaml`，再用 Kubernetes 工具创建：

```bash
kubectl apply -f sandboxset.yaml
kubectl get sandboxsets -n default
```

列出模板，选择一个由就绪 SandboxSet 支撑的模板：

```bash
ecctl sbx template list --limit 20
```

```bash
TEMPLATE_ID='<template-id>'
ecctl sbx template get "$TEMPLATE_ID"
```

创建沙箱并在 metadata 中写入运行标记，随后回读并按标记查询：

```bash
RUN_ID="example-$(date +%Y%m%d%H%M%S)"
ecctl sbx create --template "$TEMPLATE_ID" --timeout-seconds 300 --timeout 180s --metadata "{\"example_run\":\"$RUN_ID\"}" > sandbox-created.json
SBX_ID=$(jq -er '.sandbox.id' sandbox-created.json)
ecctl sbx get "$SBX_ID"
ecctl sbx list --filter "metadata.example_run=$RUN_ID"
```

延长存活时间，然后暂停与恢复。暂停与恢复依赖集群 checkpoint 能力；集群不具备
时会收到服务端拒绝：

```bash
ecctl sbx update "$SBX_ID" --timeout-seconds 600
ecctl sbx pause "$SBX_ID"
ecctl sbx resume "$SBX_ID" --timeout-seconds 600
```

仅当集群配置了 checkpoint 驱动时，创建快照模板、从快照恢复新沙箱并清理两者。
快照响应在 `.sandbox.snapshot_template` 中返回新模板 ID：

```bash
ecctl sbx snapshot "$SBX_ID" --snapshot-name "$RUN_ID-snapshot" > snapshot.json
SNAPSHOT_ID=$(jq -er '.sandbox.snapshot_template' snapshot.json)
ecctl sbx create --template "$SNAPSHOT_ID" --timeout-seconds 300 --timeout 300s > restored.json
RESTORED_ID=$(jq -er '.sandbox.id' restored.json)
ecctl sbx get "$RESTORED_ID"
ecctl sbx delete "$RESTORED_ID"
ecctl sbx template delete "$SNAPSHOT_ID"
```

最后删除原沙箱，并确认运行标记已无结果。基础 SandboxSet 模板不能通过 CLI
删除，请用 Kubernetes 工具管理：

```bash
ecctl sbx delete "$SBX_ID" --timeout 300s
ecctl sbx list --filter "metadata.example_run=$RUN_ID"
```

## 容器版（ACS）：能力边界

下列操作由 CLI 在发送任何请求前以 `UnsupportedOperation` 本地拒绝；实现见
[`pkg/e2bapi/capabilities.go`](https://github.com/aliyun/elastic-compute-control-cli/blob/main/pkg/e2bapi/capabilities.go)。
官方 ACS 兼容表列出 `create`、`get_info`、`list`、`kill`、`beta_pause`、
`connect`、`set_timeout`、`commands.run`、`files.read`/`files.write` 为支持，
上传下载 URL、logs、metrics、network、lifecycle events、volumes 为不支持。

| 操作 | CLI 行为 | 官方声明 |
| --- | --- | --- |
| `refresh`、`fork`、`logs`、`metrics` | 本地拒绝 | logs/metrics 不支持；refresh/fork 未列出 |
| `create --network`、`create --volume-mount`、`update --network` | 本地拒绝 | network 与 volumes 不支持 |
| `template create/update/publish/unpublish` | 本地拒绝 | 基础模板以 SandboxSet 资源管理 |
| `template build-status/build-logs/tag-list/tag-assign/tag-delete` | 本地拒绝 | 不属于 ACS 兼容面 |
| `template delete` | 快照模板可删除 | SandboxSet 基础模板由服务端拒绝（`UnsupportedACSTemplateDeletion`） |
| `pause`、`resume`、`snapshot` | 发送到集群 | `beta_pause` 支持；snapshot 依赖 checkpoint 驱动，官方兼容表未列出 |

试用指南记录了针对 sandbox-manager v0.6.6 的 ACS 沙箱生命周期与快照流程的
历史实测；请将其视为观察记录，而非对所有集群的保证。

## 极速版（FC）：配置连接

极速版有两条凭证路径：

- E2B 兼容数据面使用 FC 云沙箱 API Key，写入 `E2B_API_KEY`。密钥在函数计算
  控制台或下文的原生 OpenAPI 创建
  （[官方密钥文档](https://help.aliyun.com/zh/functioncompute/create-api-key)）。
- 原生 Sandbox OpenAPI 操作（`sbx team`、`sbx api-key`、`sbx quota`、
  `sbx volume`、`sbx template-cache`、`sbx template --openapi`）使用阿里云
  profile 凭证（AK、STS 或其他受支持模式）加地域，见
  [配置](../getting-started/configuration.md)。它们不使用 `E2B_API_KEY`。

配置 E2B 兼容端点。`cn-hangzhou` 为示例地域；密钥、端点、模板与沙箱必须属于
同一地域：

```bash
export ECCTL_SANDBOX_BACKEND=fc
export E2B_DOMAIN=cn-hangzhou.sandbox.aliyuncs.com
export E2B_API_URL=https://api.cn-hangzhou.sandbox.aliyuncs.com
```

未设置 `E2B_API_URL` 与 `E2B_DOMAIN` 时，ecctl 按配置地域推导端点，并用
[Sandbox 端点元数据](https://api.aliyun.com/meta/v1/products/Sandbox/endpoints.json)
校验，失败时回退 `cn-hangzhou`。原生管理命令默认使用 `Sandbox/2026-08-20`。
内嵌元数据中仅 FCSandbox 发布的地域，两个接口都沿用原地域的 FC 接入点。
显式指定的 E2B 地址仍然优先。[切换接入点](https://help.aliyun.com/zh/functioncompute/fc-sandbox-upgrade-to-agent-sandbox-migration-guide)时请保持账号、地域和 Team 不变。

交互输入数据面密钥：

```bash
read -r -s -p 'Sandbox API Key: ' E2B_API_KEY
printf '\n'
export E2B_API_KEY
```

## 极速版（FC）：团队、密钥与配额

Team 是资源归属与隔离边界；每个 API Key 只绑定一个 Team，模板、沙箱与存储卷
都归属该 Team（[官方 Team 文档](https://help.aliyun.com/zh/functioncompute/create-team)）。
本节命令使用阿里云 profile 凭证与 `--region`，不使用 `E2B_API_KEY`。

先列出现有团队，再为本示例创建一个：

```bash
ecctl sbx team list --region cn-hangzhou
ecctl sbx team create --name example-team --region cn-hangzhou
```

记录创建输出的 `.team.id`，回读团队并为其创建 API Key。`--show-value` 仅在
`.api_key.api_key_value` 中一次性返回明文；同时记录 `.api_key.id`。不要把
明文写入文件、日志或 Shell 历史：

```bash
TEAM_ID='<team-id>'
ecctl sbx team get "$TEAM_ID" --region cn-hangzhou
ecctl sbx api-key create --name example-key --team-id "$TEAM_ID" --show-value --region cn-hangzhou
```

将返回的明文输入为数据面密钥，然后查询密钥与团队配额。`quota update` 设置
团队 CPU 与内存配额：

```bash
API_KEY_ID='<api-key-id>'
read -r -s -p 'Sandbox API Key: ' E2B_API_KEY
printf '\n'
export E2B_API_KEY
ecctl sbx api-key get "$API_KEY_ID" --region cn-hangzhou
ecctl sbx quota get "$TEAM_ID" --region cn-hangzhou
ecctl sbx quota update "$TEAM_ID" --cpu-cores 8 --memory-gb 16 --region cn-hangzhou
```

## 极速版（FC）：模板与沙箱

分别通过 E2B 兼容路径与原生 OpenAPI 路径列出模板。`code-interpreter-v1` 等
内置模板以账号与地域实际可用为准：

```bash
ecctl sbx template list --limit 20
ecctl sbx template list --openapi --team-id "$TEAM_ID" --region cn-hangzhou
```

```bash
TEMPLATE_ID='<template-id>'
ecctl sbx template get "$TEMPLATE_ID"
```

通过 E2B 兼容路径构建自定义模板时，选用同地域服务可拉取的 `linux/amd64`
镜像，并显式指定内存。杭州实测使用 2 核和 2048 MiB 构建成功，使用 2 核和
1024 MiB 会被服务端拒绝。

```bash
ecctl sbx template create --name example-python --from-image python:3.12 --cpu-count 2 --memory-mb 2048 --timeout 15m
```

可选：通过原生 OpenAPI 路径构建，暴露 FC 运行时与构建配置。将以下内容保存为
`runtime-config.json`，替换镜像占位符：

```json
{"sandboxConfig":{"image":"<image-address>","generation":1}}
```

```bash
ecctl sbx template create --name example-fc-native --team-id "$TEAM_ID" --openapi --runtime-config @runtime-config.json --region cn-hangzhou --timeout 15m
```

`generation` 选择运行时代理。第二代（MicroVM）需要已开通白名单的账号与地域，
支持 `sandboxConfig` 内的 `startCommand`/`readyCommand` 与 `osType`，也是唯一
支持快照的代际；第一代提供这些字段会被拒绝。两代镜像与发行版要求不同，见
[构建自定义镜像模板](https://help.aliyun.com/zh/functioncompute/build-a-custom-image-template)。
记录任一创建输出的 `.template.id`，供清理步骤使用。

手动预热前，请将 `TEMPLATE_ID` 设为符合条件的自定义模板 ID。内置模板和使用
官方公共运行时镜像的二代模板由[平台自动预热](https://help.aliyun.com/zh/agent-sandbox/template-cache)，
请跳过这一步。

```bash
ecctl sbx template-cache create --template-id "$TEMPLATE_ID" --team-id "$TEAM_ID" --region cn-hangzhou
ecctl sbx template-cache get "$TEMPLATE_ID" --team-id "$TEAM_ID" --region cn-hangzhou
ecctl sbx template-cache list --team-id "$TEAM_ID" --region cn-hangzhou
```

创建带运行标记的沙箱，回读、按标记查询并延长存活时间：

```bash
RUN_ID="example-$(date +%Y%m%d%H%M%S)"
ecctl sbx create --template "$TEMPLATE_ID" --timeout-seconds 300 --timeout 180s --metadata "{\"example_run\":\"$RUN_ID\"}" > sandbox-created.json
SBX_ID=$(jq -er '.sandbox.id' sandbox-created.json)
ecctl sbx get "$SBX_ID"
ecctl sbx list --filter "metadata.example_run=$RUN_ID"
ecctl sbx update "$SBX_ID" --timeout-seconds 600
```

暂停与恢复取决于模板的运行时代际：第一代需要账号白名单，第二代默认支持。
账号未开通白名单时，请改用删除释放沙箱：

```bash
ecctl sbx pause "$SBX_ID"
ecctl sbx resume "$SBX_ID" --timeout-seconds 600
```

仅适用于已开通白名单且使用第二代模板的账号：创建快照并从快照恢复新沙箱。
快照自创建起默认保留 7 天，独立于源沙箱与源模板
（[官方快照文档](https://help.aliyun.com/zh/functioncompute/snapshots)）。
恢复时以快照 ID 作为模板参数。先删除恢复出的沙箱，再删除快照；被恢复沙箱
占用的快照无法删除。官方删除入口是 SDK 方法
`Sandbox.deleteSnapshot(snapshotId | qualifiedName)`（Python 为
`Sandbox.delete_snapshot`）。下方示例通过 E2B 端点执行
`ecctl sbx template delete`，参数为快照 UUID。杭州地域的 FC 二代环境中，已用
该命令和 SDK 方法分别删除两份快照，并通过重新查询快照列表确认两次删除：

```bash
ecctl sbx snapshot "$SBX_ID" --snapshot-name "$RUN_ID-snapshot" > snapshot.json
SNAPSHOT_ID=$(jq -er '.sandbox.snapshot_template' snapshot.json)
ecctl sbx create --template "$SNAPSHOT_ID" --timeout-seconds 300 --timeout 300s > restored.json
RESTORED_ID=$(jq -er '.sandbox.id' restored.json)
ecctl sbx get "$RESTORED_ID"
ecctl sbx delete "$RESTORED_ID"
ecctl sbx template delete "$SNAPSHOT_ID"
```

清理沙箱并确认运行标记已无结果：

```bash
ecctl sbx delete "$SBX_ID" --timeout 300s
ecctl sbx list --filter "metadata.example_run=$RUN_ID"
```

如创建了可选缓存，删除它：

```bash
ecctl sbx template-cache delete "$TEMPLATE_ID" --team-id "$TEAM_ID" --region cn-hangzhou
```

如创建了可选自定义模板，按对应路径删除。先记录创建输出：

```bash
CUSTOM_TEMPLATE_ID='<custom-template-id>'
ecctl sbx template delete "$CUSTOM_TEMPLATE_ID"
FC_TEMPLATE_ID='<native-template-id>'
ecctl sbx template delete "$FC_TEMPLATE_ID" --openapi --team-id "$TEAM_ID" --region cn-hangzhou
```

## 极速版（FC）：存储卷与清理

存储卷配置通过原生 Sandbox OpenAPI 管理。E2B Volume API 不属于 FC 兼容
路径，不要依赖此后端的 `sbx create --volume-mount`。把存储挂载进沙箱遵循官方
Extensions 文档（动态挂载 OSS、按 Volume 名称挂载）；本页只管理存储卷配置。

将以下内容保存为 `oss-volume.json`，占位符替换为同地域已有 Bucket：

```json
{"bucketName":"<bucket-name>","bucketPath":"<bucket-path>","endpoint":"<oss-endpoint>","readOnly":false}
```

```bash
ecctl sbx volume create --name example-volume --team-id "$TEAM_ID" --oss-volume-config @oss-volume.json --region cn-hangzhou
ecctl sbx volume list --team-id "$TEAM_ID" --region cn-hangzhou
```

记录 `.volume.id`，然后回读、更新并删除配置：

```bash
VOLUME_ID='<volume-id>'
ecctl sbx volume get "$VOLUME_ID" --team-id "$TEAM_ID" --region cn-hangzhou
ecctl sbx volume update "$VOLUME_ID" --team-id "$TEAM_ID" --oss-volume-config @oss-volume.json --region cn-hangzhou
ecctl sbx volume delete "$VOLUME_ID" --team-id "$TEAM_ID" --region cn-hangzhou
```

团队的沙箱、模板、缓存与存储卷全部释放后，先禁用再删除 API Key，最后删除
团队。官方密钥文档要求删除前先禁用：

```bash
ecctl sbx api-key update "$API_KEY_ID" --status inactive --region cn-hangzhou
ecctl sbx api-key delete "$API_KEY_ID" --region cn-hangzhou
ecctl sbx team delete "$TEAM_ID" --timeout 300s --region cn-hangzhou
```

## 能力差异与依据

状态词：官方声明 = 官方来源明确说明；本地拒绝 = CLI 在发送请求前拒绝；
未验证 = 官方文档未确认，本次交付也未实测。

| 能力 | 容器版（ACS） | 极速版（FC） |
| --- | --- | --- |
| 沙箱 create/get/list/delete、超时更新 | 官方声明 [2] | 官方声明 [3] |
| 暂停 / 恢复 | 官方声明（`beta_pause`），依赖集群能力 [2] | 第一代需白名单；第二代默认支持 [3] |
| 快照与恢复 | 依赖 checkpoint 驱动；官方兼容表未列出；试用指南有历史实测 [2][9] | 需白名单且仅第二代；默认保留 7 天 [3][4] |
| `refresh` / `fork` | 本地拒绝 [5] | `refresh` 调用成功。对同一运行中沙箱直接执行 `fork`，新旧接入点均返回 HTTP 404。快照创建与恢复实测通过。 |
| `logs` | 本地拒绝 [5] | 实测返回数组。日志采集使用 Extensions [3]。 |
| `metrics` | 本地拒绝 [5] | 官方 CLI 文档声明旧版 E2B metrics 端点可用（1 分钟粒度）；新版 Metrics API 暂不支持 [3][6] |
| `update --network` | 本地拒绝 [5] | 官方声明兼容；未实测 [3] |
| `create --network`、`create --volume-mount` | 本地拒绝 [5] | Volume API 不兼容；创建时 network 参数未验证 [3] |
| 模板 list/get | 官方声明 [2] | 官方声明 [3] |
| 模板 create/build | 本地拒绝；基础模板为 SandboxSet 资源 [2][5] | 官方声明支持镜像构建；`--openapi` 暴露代际与 FC 扩展 [3][7] |
| 模板 update/publish/unpublish/build-status/build-logs/tag 操作 | 本地拒绝 [5] | 使用临时 Team 和同地域运行时镜像，逐项实测通过。 |
| Team、API Key、配额、存储卷、模板缓存管理 | sandbox-manager HTTP 接口，不是 `sbx` 原生子资源 [8] | 原生 Sandbox OpenAPI：`sbx team/api-key/quota/volume/template-cache` 与 `--openapi` [3][10] |
| `exec`、文件、代码解释器 | 无 CLI 命令；使用 E2B SDK [2] | 无 CLI 命令；使用 E2B SDK [3] |

来源，读取于 2026-12-02：

1. [Agent Sandbox 产品概述](https://help.aliyun.com/zh/agent-sandbox/product-overview/agent-sandbox-overview)
2. [ACS：使用 E2B SDK 接入](https://help.aliyun.com/zh/cs/user-guide/connect-to-agent-sandbox-using-the-e2b-sdk)
3. [FC：E2B 兼容说明](https://help.aliyun.com/zh/functioncompute/e2b-compatibility-explanation)
4. [FC：快照（邀测）](https://help.aliyun.com/zh/functioncompute/snapshots)
5. [main 分支 `pkg/e2bapi/capabilities.go`](https://github.com/aliyun/elastic-compute-control-cli/blob/main/pkg/e2bapi/capabilities.go)
6. [FC：通过 CLI 使用云沙箱](https://help.aliyun.com/zh/functioncompute/using-the-cloud-sandbox-via-the-cli)
7. [FC：构建自定义镜像模板](https://help.aliyun.com/zh/functioncompute/build-a-custom-image-template)
8. [ACS：管理 API Key 与 Team](https://help.aliyun.com/zh/agent-sandbox/manage-api-keys-and-teams)
9. [Sandbox 试用指南（中文，历史实测记录）](https://github.com/aliyun/elastic-compute-control-cli/blob/main/docs/sandbox-guide.zh-CN.md)
10. [FC：创建 Team](https://help.aliyun.com/zh/functioncompute/create-team) 与[创建 API Key](https://help.aliyun.com/zh/functioncompute/create-api-key)
