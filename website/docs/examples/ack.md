---
generated: true
generated_by: "website/scripts/gen-examples.mjs"
generated_command: "make build && npm --prefix website run gen:examples"
title: ack examples
sidebar_label: ACK
description: "Manage Container Service for Kubernetes (ACK) clusters across their full lifecycle, including node pools, addons, kubeconfig access, version upgrades, cluster checks and inspection reports, and alert rules."
---

# ack examples

Manage Container Service for Kubernetes (ACK) clusters across their full lifecycle, including node pools, addons, kubeconfig access, version upgrades, cluster checks and inspection reports, and alert rules.

Every command below matches the public-surface output of `ecctl examples <topic>` verbatim. See the [resource reference](../reference/products.md) for parameters and behavior.

Product examples from `ecctl examples ack`:

```bash
ecctl ack list
ecctl ack get <cluster-id> --with-resources --with-tags
ecctl ack create --name prod --type ManagedKubernetes --vswitch <vsw-id>
ecctl ack upgrade <cluster-id> --version <kubernetes-version>
```

## ack

Manage ACK clusters

```bash
ecctl ack list
ecctl ack get <cluster-id> --with-resources --with-tags
ecctl ack create --name prod --type ManagedKubernetes --vswitch <vsw-id>
ecctl ack upgrade <cluster-id> --version <kubernetes-version>
```

## ack addon

Manage ACK cluster addons

```bash
ecctl ack addon list --cluster <cluster-id>
ecctl ack addon list --catalog --cluster-type ManagedKubernetes --cluster-version 1.28.3-aliyun.1 --cluster-spec ack.pro.small --cluster-profile Default
ecctl ack addon create coredns --cluster <cluster-id> --version <version> --config @config.json
ecctl ack addon upgrade coredns --cluster <cluster-id> --version <version>
```

## ack alert

Manage ACK alert rule state and contact-group bindings

```bash
ecctl ack alert update --cluster <cluster-id> --enabled=true --rule-id <rule-id>
ecctl ack alert update --cluster <cluster-id> --enabled=false --ruleset-id <ruleset-id>
ecctl ack alert update --cluster <cluster-id> --ruleset-id <ruleset-id> --group-id <group-id>
```

## ack audit

Manage ACK cluster API Server audit log

```bash
ecctl ack audit get --cluster <cluster-id>
ecctl ack audit update --cluster <cluster-id> --enabled --project k8s-log-<cluster-id>
```

## ack check

Manage ACK cluster check reports

```bash
ecctl ack check create --cluster <cluster-id> --type ClusterUpgrade
ecctl ack check get <check-id> --cluster <cluster-id>
ecctl ack check list --cluster <cluster-id> --filter type=ClusterUpgrade
```

## ack inspect config

Manage cluster inspection config

```bash
ecctl ack inspect config get --cluster <cluster-id>
ecctl ack inspect config update --cluster <cluster-id> --enabled --recurrence 'FREQ=DAILY;BYHOUR=10;BYMINUTE=15'
```

## ack audit control-plane-log

Manage ACK managed cluster control plane component logs

```bash
ecctl ack audit control-plane-log get --cluster <cluster-id>
ecctl ack audit control-plane-log update --cluster <cluster-id> --components apiserver,kcm --project k8s-log-<cluster-id>
```

## ack event

Query ACK control-plane events

```bash
ecctl ack event list --cluster <cluster-id>
ecctl ack event list --by-region
ecctl ack event list --cluster <cluster-id> --type nodepool_upgrade
```

## ack inspect

Manage ACK cluster inspection configs and reports

```bash
ecctl ack inspect config get --cluster <cluster-id>
ecctl ack inspect report create --cluster <cluster-id>
```

## ack policy instance

Manage ACK policy instances in a cluster

```bash
ecctl ack policy instance list --cluster c-xxx
ecctl ack policy instance get ACKAllowedRepos --cluster c-xxx
ecctl ack policy instance create ACKAllowedRepos --cluster c-xxx --action warn --parameters @policy-params.json
```

## ack kubeconfig

Manage ACK kubeconfig credentials

```bash
ecctl ack kubeconfig create --cluster <cluster-id>
ecctl ack kubeconfig list --cluster <cluster-id>
ecctl ack kubeconfig revoke --cluster <cluster-id>
```

## ack node

Manage ACK cluster nodes

```bash
ecctl ack node list --cluster <cluster-id>
ecctl ack node get <node-id> --cluster <cluster-id>
ecctl ack node delete <node-id> --cluster <cluster-id> --release
ecctl ack node attach --cluster <cluster-id> --instance <instance-id>
```

## ack nodepool

Manage ACK nodepool resources

```bash
ecctl ack nodepool list --cluster <cluster-id>
ecctl ack nodepool get <nodepool-id> --cluster <cluster-id>
ecctl ack nodepool update <nodepool-id> --cluster <cluster-id> --desired-size 3
```

## ack permission

Manage ACK RAM user and role permissions

```bash
ecctl ack permission list --user-id <ram-user-id>
ecctl ack permission get --user-id <ram-user-id>
ecctl ack permission update --user-id <ram-user-id> --permission cluster=<cluster-id>,role-type=cluster,role-name=dev
ecctl ack permission delete --user-id <ram-user-id> --cluster <cluster-id>
```

## ack policy

Manage ACK policy catalog entries

```bash
ecctl ack policy list
ecctl ack policy get ACKAllowedRepos
```

## ack region

Query ACK-supported regions

```bash
ecctl ack region list
ecctl ack region list --region cn-hangzhou
```

## ack inspect report

Trigger and query inspection reports

```bash
ecctl ack inspect report create --cluster <cluster-id>
ecctl ack inspect report get <report-id> --cluster <cluster-id>
ecctl ack inspect report list --cluster <cluster-id>
```

## ack task

Query and control ACK asynchronous tasks

```bash
ecctl ack task get <task-id> --cluster <cluster-id>
ecctl ack task list --cluster <cluster-id> --filter status=running
ecctl ack task pause <task-id>
ecctl ack task cancel <task-id>
```

## ack template

Manage ACK orchestration templates

```bash
ecctl ack template list
ecctl ack template get <template-id>
ecctl ack template create --name web --content @template.yaml --template-type kubernetes
ecctl ack template update <template-id> --content @template.yaml
```

## ack trigger

Manage ACK application redeploy triggers

```bash
ecctl ack trigger list --cluster <cluster-id> --namespace default --name web
ecctl ack trigger get <trigger-id> --cluster <cluster-id> --namespace default --name web
ecctl ack trigger create --cluster <cluster-id> --project default/web --action redeploy
ecctl ack trigger delete <trigger-id> --cluster <cluster-id>
```

## ack version

Query ACK Kubernetes version metadata

```bash
ecctl ack version list --region cn-beijing --cluster-type ManagedKubernetes
ecctl ack version list --region cn-beijing --filter cluster-type=ManagedKubernetes --runtime containerd
ecctl ack version list --region cn-beijing --cluster-type ManagedKubernetes --kubernetes-version 1.31.1-aliyun.1 --query-upgradable-version
```

## ack vuls

Manage ACK vulnerability scans and vulnerability views

```bash
ecctl ack vuls create --cluster c-xxx
ecctl ack vuls list --cluster c-xxx
ecctl ack vuls list --cluster c-xxx --nodepool np-xxx
```
