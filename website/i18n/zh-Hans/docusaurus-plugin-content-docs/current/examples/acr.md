---
generated: true
generated_by: "website/scripts/gen-examples.mjs"
generated_command: "make build && npm --prefix website run gen:examples"
title: acr 示例
sidebar_label: ACR
description: "管理容器镜像服务企业版资源"
---

# acr 示例

管理容器镜像服务企业版资源

以下命令与公共面 `ecctl examples <topic>` 的输出逐字一致。参数与行为见[资源参考](../reference/products.md)。

产品级示例，来自 `ecctl examples acr`：

```bash
ecctl acr instance list
ecctl acr instance get <cri-id>
ecctl acr repository list --instance <cri-id>
ecctl acr repository create --instance <cri-id> --namespace <ns> --name <repo> --repo-type PRIVATE --summary <text>
```

## acr instance

查询容器镜像服务企业版实例

```bash
ecctl acr instance list
ecctl acr instance list --filter status=RUNNING
ecctl acr instance get <cri-id>
```

## acr namespace

管理容器镜像服务企业版命名空间

```bash
ecctl acr namespace list --instance <cri-id>
ecctl acr namespace get <namespace-name> --instance <cri-id>
ecctl acr namespace create --instance <cri-id> --name <namespace-name>
ecctl acr namespace delete <namespace-name> --instance <cri-id>
```

## acr repository

管理 ACR 企业版实例内的镜像仓库

```bash
ecctl acr repository list --instance <cri-id>
ecctl acr repository get <crr-id> --instance <cri-id>
ecctl acr repository create --instance <cri-id> --namespace <ns> --name <repo> --repo-type PRIVATE --summary <text>
ecctl acr repository update <crr-id> --instance <cri-id> --repo-type PUBLIC --summary <text>
```

## acr instance rule

管理 ACR 企业版实例规则（扫描、云原生交付链、制品订阅、制品生命周期、镜像同步），由 --rule-type 选择类型

```bash
ecctl acr instance rule list --instance <cri-id> --rule-type scan
ecctl acr instance rule get <rule-id> --instance <cri-id> --rule-type scan
ecctl acr instance rule create --instance <cri-id> --rule-type scan --rule-name <name> --scan-scope INSTANCE --trigger-type MANUAL --repo-tag-filter-pattern '.*'
ecctl acr instance rule delete <rule-id> --instance <cri-id> --rule-type sync
```
