---
generated: true
generated_by: "website/scripts/gen-examples.mjs"
generated_command: "make build && npm --prefix website run gen:examples"
title: ecs 示例
sidebar_label: ECS
description: "管理云服务器 ECS 资源，涵盖实例、块存储云盘与快照、镜像、安全组、弹性网卡（ENI）、密钥对、启动模板以及云助手命令。"
---

# ecs 示例

管理云服务器 ECS 资源，涵盖实例、块存储云盘与快照、镜像、安全组、弹性网卡（ENI）、密钥对、启动模板以及云助手命令。

以下命令与公共面 `ecctl examples <topic>` 的输出逐字一致。参数与行为见[资源参考](../reference/products.md)。

产品级示例，来自 `ecctl examples ecs`：

```bash
ecctl ecs instance list --filter status=Running
ecctl ecs instance create --type <instance-type> --image <image-id> --sg <sg-id> --vswitch <vswitch-id> --name web-01
ecctl ecs sg create --vpc <vpc-id> --name web-sg
```

## ecs instance

管理实例资源

```bash
ecctl ecs instance list --filter status=Running
ecctl ecs instance create --type <instance-type> --image <image-id> --sg <sg-id> --vswitch <vswitch-id> --name web-01
ecctl ecs instance delete <instance-id>
```

## ecs assistant

管理云助手服务配置与 Agent 安装

```bash
ecctl ecs assistant get --region cn-hangzhou
ecctl ecs assistant install --instance-ids '["i-xxx"]' --region cn-hangzhou
```

## ecs auto-snapshot-policy

管理自动快照策略

```bash
ecctl ecs auto-snapshot-policy list
ecctl ecs auto-snapshot-policy create --name daily --time-points '["0"]' --repeat-weekdays '["1"]' --retention-days 7
ecctl ecs auto-snapshot-policy update <policy-id> --attach-disk-id '["d-xxx"]'
```

## ecs command

管理 ECS 云助手命令模板与执行记录

```bash
ecctl ecs command list --filter type=RunShellScript
ecctl ecs command get <command-id>
ecctl ecs command create --name uptime --type RunShellScript --command-content 'uptime'
ecctl ecs command invoke <command-id> --instance <instance-id>
```

## ecs disk

管理云盘资源

```bash
ecctl ecs disk list --filter status=Available
ecctl ecs disk create --zone cn-beijing-a --size 40 --category cloud_essd --name data-01
ecctl ecs disk attach <disk-id> --instance <instance-id>
ecctl ecs disk get <disk-id>
```

## ecs eni

管理弹性网卡

```bash
ecctl ecs eni list --filter status=Available
ecctl ecs eni get <eni-id>
ecctl ecs eni create --vswitch <vswitch-id> --sg <sg-id> --name web-eni
ecctl ecs eni attach <eni-id> --instance <instance-id>
```

## ecs image

管理 ECS 镜像资源

```bash
ecctl ecs image list --filter owner-alias=self
ecctl ecs image get <image-id>
ecctl ecs image create --instance <instance-id> --name web-snapshot-01
ecctl ecs image copy <image-id> --destination-region cn-hangzhou --name web-snapshot-01
```

## ecs keypair

管理 SSH 密钥对

```bash
ecctl ecs keypair list
ecctl ecs keypair create --name web-key
ecctl ecs keypair create --name imported-key --public-key "ssh-rsa AAAA..."
ecctl ecs keypair delete web-key
```

## ecs launch-template

管理 ECS 启动模板

```bash
ecctl ecs launch-template list
ecctl ecs launch-template create --name web-lt --image aliyun_3_x64_20G_alibase_20240528.vhd --type ecs.g6.large --sg sg-xxx --vswitch vsw-xxx
ecctl ecs launch-template update <launch-template-id> --create-version --image aliyun_3_x64_20G_alibase_20240528.vhd
ecctl ecs launch-template delete <launch-template-id> --version 2
```

## ecs port-range-list

管理 ECS 端口列表

```bash
ecctl ecs port-range-list list
ecctl ecs port-range-list create --name web-ports --max-entries 20 --entry port-range=80/80,description=http
ecctl ecs port-range-list get <port-range-list-id> --with-entries
```

## ecs prefix-list

管理前缀列表

```bash
ecctl ecs prefix-list list
ecctl ecs prefix-list create --name web-pl --address-family IPv4 --max-entries 10 --entry cidr=10.0.0.0/24,description=web
ecctl ecs prefix-list get <prefix-list-id> --with-associations
```

## ecs region

查询 ECS 地域

```bash
ecctl ecs region list
ecctl ecs region list --accept-language zh-CN
```

## ecs sg

管理安全组资源

```bash
ecctl ecs sg list --filter vpc=<vpc-id>
ecctl ecs sg create --name web-sg --vpc <vpc-id>
ecctl ecs sg authorize <sg-id> --rule tcp:80@0.0.0.0/0 --rule icmp:-1@0.0.0.0/0
ecctl ecs sg revoke <sg-id> --rule tcp:80@0.0.0.0/0
```

## ecs snapshot

管理云盘快照

```bash
ecctl ecs snapshot list --filter status=accomplished
ecctl ecs snapshot create --disk d-xxx --name backup-01
ecctl ecs snapshot copy <snapshot-id> --destination-region cn-hangzhou --name backup-copy
ecctl ecs snapshot delete <snapshot-id>
```

## ecs snapshot-group

管理快照一致性组

```bash
ecctl ecs snapshot-group list
ecctl ecs snapshot-group create --instance i-xxx --name app-group
ecctl ecs snapshot-group get <snapshot-group-id>
```

## ecs zone

查询地域内的 ECS 可用区

```bash
ecctl ecs zone list --region cn-hangzhou
ecctl ecs zone list --region cn-hangzhou --instance-charge-type PrePaid
```
