---
generated: true
generated_by: "website/scripts/gen-examples.mjs"
generated_command: "make build && npm --prefix website run gen:examples"
title: ack 示例
sidebar_label: ACK
description: "管理容器服务 Kubernetes 版（ACK）集群的完整生命周期，涵盖节点池、组件（Addon）、kubeconfig 访问、版本升级、集群检查与巡检报告以及告警规则。"
---

# ack 示例

管理容器服务 Kubernetes 版（ACK）集群的完整生命周期，涵盖节点池、组件（Addon）、kubeconfig 访问、版本升级、集群检查与巡检报告以及告警规则。

以下命令与公共面 `ecctl examples <topic>` 的输出逐字一致。参数与行为见[资源参考](../reference/products.md)。

产品级示例，来自 `ecctl examples ack`：

```bash
ecctl ack list
ecctl ack get <cluster-id> --with-resources --with-tags
ecctl ack create --name prod --type ManagedKubernetes --vswitch <vsw-id>
ecctl ack upgrade <cluster-id> --version <kubernetes-version>
```

## ack

管理 ACK 集群

```bash
ecctl ack list
ecctl ack get <cluster-id> --with-resources --with-tags
ecctl ack create --name prod --type ManagedKubernetes --vswitch <vsw-id>
ecctl ack upgrade <cluster-id> --version <kubernetes-version>
```

## ack addon

管理 ACK 集群组件

```bash
ecctl ack addon list --cluster <cluster-id>
ecctl ack addon list --catalog --cluster-type ManagedKubernetes --cluster-version 1.28.3-aliyun.1 --cluster-spec ack.pro.small --cluster-profile Default
ecctl ack addon create coredns --cluster <cluster-id> --version <version> --config @config.json
ecctl ack addon upgrade coredns --cluster <cluster-id> --version <version>
```

## ack alert

管理 ACK 报警规则状态及联系人组绑定

```bash
ecctl ack alert update --cluster <cluster-id> --enabled=true --rule-id <rule-id>
ecctl ack alert update --cluster <cluster-id> --enabled=false --ruleset-id <ruleset-id>
ecctl ack alert update --cluster <cluster-id> --ruleset-id <ruleset-id> --group-id <group-id>
```

## ack audit

管理 ACK 集群 API Server 审计日志

```bash
ecctl ack audit get --cluster <cluster-id>
ecctl ack audit update --cluster <cluster-id> --enabled --project k8s-log-<cluster-id>
```

## ack check

管理 ACK 集群检查报告

```bash
ecctl ack check create --cluster <cluster-id> --type ClusterUpgrade
ecctl ack check get <check-id> --cluster <cluster-id>
ecctl ack check list --cluster <cluster-id> --filter type=ClusterUpgrade
```

## ack inspect config

管理集群巡检配置

```bash
ecctl ack inspect config get --cluster <cluster-id>
ecctl ack inspect config update --cluster <cluster-id> --enabled --recurrence 'FREQ=DAILY;BYHOUR=10;BYMINUTE=15'
```

## ack audit control-plane-log

管理 ACK 托管集群控制面组件日志

```bash
ecctl ack audit control-plane-log get --cluster <cluster-id>
ecctl ack audit control-plane-log update --cluster <cluster-id> --components apiserver,kcm --project k8s-log-<cluster-id>
```

## ack event

查询 ACK 控制面事件

```bash
ecctl ack event list --cluster <cluster-id>
ecctl ack event list --by-region
ecctl ack event list --cluster <cluster-id> --type nodepool_upgrade
```

## ack inspect

管理 ACK 集群巡检配置和报告

```bash
ecctl ack inspect config get --cluster <cluster-id>
ecctl ack inspect report create --cluster <cluster-id>
```

## ack policy instance

管理集群中的 ACK 策略实例

```bash
ecctl ack policy instance list --cluster c-xxx
ecctl ack policy instance get ACKAllowedRepos --cluster c-xxx
ecctl ack policy instance create ACKAllowedRepos --cluster c-xxx --action warn --parameters @policy-params.json
```

## ack kubeconfig

管理 ACK KubeConfig 凭证

```bash
ecctl ack kubeconfig create --cluster <cluster-id>
ecctl ack kubeconfig list --cluster <cluster-id>
ecctl ack kubeconfig revoke --cluster <cluster-id>
```

## ack node

管理 ACK 集群节点

```bash
ecctl ack node list --cluster <cluster-id>
ecctl ack node get <node-id> --cluster <cluster-id>
ecctl ack node delete <node-id> --cluster <cluster-id> --release
ecctl ack node attach --cluster <cluster-id> --instance <instance-id>
```

## ack nodepool

管理 ACK 节点池资源

```bash
ecctl ack nodepool list --cluster <cluster-id>
ecctl ack nodepool get <nodepool-id> --cluster <cluster-id>
ecctl ack nodepool update <nodepool-id> --cluster <cluster-id> --desired-size 3
```

## ack permission

管理 ACK RAM 用户和角色权限

```bash
ecctl ack permission list --user-id <ram-user-id>
ecctl ack permission get --user-id <ram-user-id>
ecctl ack permission update --user-id <ram-user-id> --permission cluster=<cluster-id>,role-type=cluster,role-name=dev
ecctl ack permission delete --user-id <ram-user-id> --cluster <cluster-id>
```

## ack policy

管理 ACK 策略库条目

```bash
ecctl ack policy list
ecctl ack policy get ACKAllowedRepos
```

## ack region

查询 ACK 支持的地域

```bash
ecctl ack region list
ecctl ack region list --region cn-hangzhou
```

## ack inspect report

触发和查询巡检报告

```bash
ecctl ack inspect report create --cluster <cluster-id>
ecctl ack inspect report get <report-id> --cluster <cluster-id>
ecctl ack inspect report list --cluster <cluster-id>
```

## ack task

查询和控制 ACK 异步任务

```bash
ecctl ack task get <task-id> --cluster <cluster-id>
ecctl ack task list --cluster <cluster-id> --filter status=running
ecctl ack task pause <task-id>
ecctl ack task cancel <task-id>
```

## ack template

管理 ACK 编排模板

```bash
ecctl ack template list
ecctl ack template get <template-id>
ecctl ack template create --name web --content @template.yaml --template-type kubernetes
ecctl ack template update <template-id> --content @template.yaml
```

## ack trigger

管理 ACK 应用重新部署触发器

```bash
ecctl ack trigger list --cluster <cluster-id> --namespace default --name web
ecctl ack trigger get <trigger-id> --cluster <cluster-id> --namespace default --name web
ecctl ack trigger create --cluster <cluster-id> --project default/web --action redeploy
ecctl ack trigger delete <trigger-id> --cluster <cluster-id>
```

## ack version

查询 ACK Kubernetes 版本元数据

```bash
ecctl ack version list --region cn-beijing --cluster-type ManagedKubernetes
ecctl ack version list --region cn-beijing --filter cluster-type=ManagedKubernetes --runtime containerd
ecctl ack version list --region cn-beijing --cluster-type ManagedKubernetes --kubernetes-version 1.31.1-aliyun.1 --query-upgradable-version
```

## ack vuls

管理 ACK 漏洞扫描和漏洞视图

```bash
ecctl ack vuls create --cluster c-xxx
ecctl ack vuls list --cluster c-xxx
ecctl ack vuls list --cluster c-xxx --nodepool np-xxx
```
