---
generated: true
generated_by: "website/scripts/gen-examples.mjs"
generated_command: "make build && npm --prefix website run gen:examples"
title: sandbox 示例
sidebar_label: SANDBOX
description: "管理 E2B 沙箱及模板，以及原生 FC OpenAPI 模板、模板缓存、团队、配额、存储卷和访问密钥。"
---

# sandbox 示例

管理 E2B 沙箱及模板，以及原生 FC OpenAPI 模板、模板缓存、团队、配额、存储卷和访问密钥。

以下命令与公共面 `ecctl examples <topic>` 的输出逐字一致。参数与行为见[资源参考](../reference/products.md)。

产品级示例，来自 `ecctl examples sandbox`：

```bash
ecctl sandbox list --filter state=running
ecctl sbx template create --name python --from-image python:3.12
ecctl sandbox team list --region cn-hangzhou
ecctl sandbox api-key list --region cn-hangzhou
```

## sandbox api-key

管理原生 FC 沙箱访问密钥。

```bash
ecctl sandbox api-key list --region cn-hangzhou
ecctl sandbox api-key create --name dev --team-id <team-id> --region cn-hangzhou
ecctl sandbox api-key reset <api-key-id> --show-value --region cn-hangzhou
```

## sandbox quota

管理原生 FC 沙箱团队的 CPU 和内存配额。

```bash
ecctl sandbox quota list --region cn-beijing
ecctl sandbox quota get <team-id> --region cn-beijing
ecctl sandbox quota update <team-id> --cpu-cores 32 --memory-gb 64 --region cn-beijing
```

## sandbox

管理 E2B 沙箱的生命周期和控制面状态。

```bash
ecctl sandbox list --filter state=running
ecctl sandbox get <sandbox-id>
ecctl sandbox create --template base --timeout-seconds 300
ecctl sandbox pause <sandbox-id>
```

## sandbox team

管理 FC 云沙箱团队。

```bash
ecctl sandbox team list --region cn-hangzhou
ecctl sandbox team get <team-id> --region cn-hangzhou
ecctl sandbox team create --name dev --region cn-hangzhou
```

## sandbox template

管理沙箱模板；使用 --openapi 通过阿里云凭证管理原生 FC 模板。

```bash
ecctl sandbox template list
ecctl sandbox template get <template-id>
ecctl sandbox template create --name python --from-image python:3.12
ecctl sandbox template publish <template-id>
```

## sandbox template-cache

管理原生 FC 沙箱模板镜像缓存。

```bash
ecctl sandbox template-cache create --template-id <template-id> --team-id <team-id> --region cn-beijing
ecctl sandbox template-cache list --team-id <team-id> --region cn-beijing
```

## sandbox volume

管理原生 FC 沙箱存储卷配置。

```bash
ecctl sandbox volume create --name workspace --team-id <team-id> --oss-volume-config @oss.json --region cn-hangzhou
ecctl sandbox volume list --team-id <team-id> --region cn-hangzhou
ecctl sandbox volume get <volume-id> --team-id <team-id> --region cn-hangzhou
ecctl sandbox volume update <volume-id> --team-id <team-id> --oss-volume-config @oss.json --region cn-hangzhou
```
