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

## acr repository artifact-build-rule

管理 ACR 企业版实例内镜像仓库的加速镜像构建规则

```bash
ecctl acr repository artifact-build-rule create --instance <cri-id> --repository <crr-id>
ecctl acr repository artifact-build-rule create --instance <cri-id> --repository <crr-id> --parameters '{"image_index_only":false,"priority":3}'
ecctl acr repository artifact-build-rule get <crabr-id> --instance <cri-id> --repository <crr-id>
```

## acr artifact-build-task

查询 ACR 企业版实例内加速制品构建任务（ArtifactBuildTask）的详情与构建日志并取消任务；区别于加速镜像构建规则（BuildRuleId）与镜像仓库源码构建记录（BuildRecordId）

```bash
ecctl acr artifact-build-task get <build-task-id> --instance <cri-id>
ecctl acr artifact-build-task logs <build-task-id> --instance <cri-id> --page 1 --limit 100
ecctl acr artifact-build-task cancel <build-task-id> --instance <cri-id>
ecctl acr artifact-build-task cancel <build-task-id> --instance <cri-id> --no-wait
```

## acr artifact-subscription-task

触发并追踪 ACR 企业版实例的制品订阅任务

```bash
ecctl acr artifact-subscription-task create --instance <cri-id> --rule <crasr-id>
ecctl acr artifact-subscription-task get <crast-id> --instance <cri-id>
ecctl acr artifact-subscription-task get <crast-id> --instance <cri-id> --with-results
ecctl acr artifact-subscription-task list --instance <cri-id>
```

## acr repository build-record

管理 ACR 企业版实例内镜像仓库的镜像构建执行（构建记录）

```bash
ecctl acr repository build-record create --instance <cri-id> --repository <crr-id> --rule <crbr-id>
ecctl acr repository build-record get <build-record-id> --instance <cri-id> --with-status --repository <crr-id>
ecctl acr repository build-record list --instance <cri-id> --repository <crr-id> --page 1 --limit 100
ecctl acr repository build-record logs <build-record-id> --instance <cri-id> --offset 0
```

## acr chart

管理 ACR 企业版实例内的 Helm Chart 命名空间与仓库

```bash
ecctl acr chart list --chart-type namespace --instance <cri-id>
ecctl acr chart get <name> --chart-type namespace --instance <cri-id>
ecctl acr chart create --chart-type repository --instance <cri-id> --namespace <ns> --name <repo>
ecctl acr chart delete <name> --chart-type namespace --instance <cri-id>
```

## acr instance custom-domain

管理 ACR 企业版实例的自定义访问域名与 SSL 证书绑定

```bash
ecctl acr instance custom-domain create <domain> --instance <cri-id> --module Registry --cert-id <cert-id>
ecctl acr instance custom-domain get <domain> --instance <cri-id> --module Registry
ecctl acr instance custom-domain update <domain> --instance <cri-id> --module Registry --cert-id <cert-id>
ecctl acr instance custom-domain delete <domain> --instance <cri-id> --module Registry
```

## acr instance endpoint

管理 ACR 企业版实例的网络访问入口（公网 / VPC）

```bash
ecctl acr instance endpoint list --instance <cri-id>
ecctl acr instance endpoint get internet --instance <cri-id>
ecctl acr instance endpoint update internet --instance <cri-id> --acl-entry +192.0.2.0/24
ecctl acr instance endpoint enable --instance <cri-id> --module Chart
```

## acr event-rule

按企业版实例与 RuleId 管理 ACR 事件中心通知规则（规则摘要列表、派生详情、更新事件类型/范围/渠道/配置、删除，以及附加事件历史）

```bash
ecctl acr event-rule list --instance <cri-id>
ecctl acr event-rule get <crecr-id> --instance <cri-id>
ecctl acr event-rule update <crecr-id> --instance <cri-id> --event-type cr:Artifact:BuildCompleted --event-scope INSTANCE
ecctl acr event-rule delete <crecr-id> --instance <cri-id>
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

## acr instance privatelink-endpoint

管理经 PrivateLink 终端节点服务私网访问 ACR 企业版实例的终端节点连接

```bash
ecctl acr instance privatelink-endpoint create --instance <cri-id> --service <creps-id> --vpc <vpc-id> --sg <sg-id> --zone zone-id=<zone-id>,vswitch=<vsw-id>
ecctl acr instance privatelink-endpoint get <crep-id> --instance <cri-id> --service <creps-id>
ecctl acr instance privatelink-endpoint list --instance <cri-id> --filter service=<creps-id>
ecctl acr instance privatelink-endpoint delete <crep-id> --instance <cri-id> --service <creps-id>
```

## acr instance privatelink-endpoint-service

管理容器镜像服务企业版实例的 PrivateLink 终端节点服务

```bash
ecctl acr instance privatelink-endpoint-service list --instance <cri-id>
ecctl acr instance privatelink-endpoint-service get <service-id> --instance <cri-id>
ecctl acr instance privatelink-endpoint-service create --instance <cri-id>
ecctl acr instance privatelink-endpoint-service delete <service-id> --instance <cri-id>
```

## acr repository release

管理 ACR 企业版实例内 Chart 仓库下的 Helm Chart 版本

```bash
ecctl acr repository release list --instance <cri-id> --namespace <ns> --repository <repo>
ecctl acr repository release list --instance <cri-id> --namespace <ns> --repository <repo> --filter chart=<name> --page 2 --limit 30
ecctl acr repository release delete <version> --instance <cri-id> --namespace <ns> --repository <repo> --chart <chart-name>
ecctl acr repository release delete <version> --instance <cri-id> --namespace <ns> --repository <repo> --chart <chart-name> --force
```

## acr repository

管理 ACR 企业版实例内的镜像仓库

```bash
ecctl acr repository list --instance <cri-id>
ecctl acr repository get <crr-id> --instance <cri-id>
ecctl acr repository create --instance <cri-id> --namespace <ns> --name <repo> --repo-type PRIVATE --summary <text>
ecctl acr repository update <crr-id> --instance <cri-id> --repo-type PUBLIC --summary <text>
```

## acr rule

管理 ACR 企业版规则（仓库源码构建与 Webhook 触发器；实例扫描、云原生交付链、制品订阅、制品生命周期、镜像同步、存储域名路由），由 --rule-type 选择类型

```bash
ecctl acr rule list --rule-type build --instance <cri-id> --repository <crr-id>
ecctl acr rule get <crscnr-id> --rule-type scan --instance <cri-id>
ecctl acr rule create --rule-type trigger --instance <cri-id> --repository <crr-id> --trigger-name <name> --trigger-url <webhook-url> --trigger-type ALL
ecctl acr rule delete <cralr-id> --rule-type lifecycle --instance <cri-id>
```

## acr sync-task

管理 ACR 企业版镜像同步任务执行记录（手动或按规则创建、详情、列表、取消）

```bash
ecctl acr sync-task create --instance <cri-id> --repository <crr-id> --tag <tag> --target-region <region> --target-instance <cri-id> --target-namespace <ns> --target-repo <repo> --target-tag <tag>
ecctl acr sync-task create --instance <cri-id> --repository <crr-id> --tag <tag> --rule <crsr-id>
ecctl acr sync-task list --instance <cri-id> --filter namespace=<ns> --page 1 --limit 100
ecctl acr sync-task cancel <rst-id> --instance <cri-id>
```
