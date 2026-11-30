---
generated: true
generated_by: "website/scripts/gen-examples.mjs"
generated_command: "make build && npm --prefix website run gen:examples"
title: ecs examples
sidebar_label: ECS
description: "Manage Elastic Compute Service (ECS) resources, including instances, block storage disks and snapshots, images, security groups, elastic network interfaces, key pairs, launch templates, and Cloud Assistant commands."
---

# ecs examples

Manage Elastic Compute Service (ECS) resources, including instances, block storage disks and snapshots, images, security groups, elastic network interfaces, key pairs, launch templates, and Cloud Assistant commands.

Every command below matches the public-surface output of `ecctl examples <topic>` verbatim. See the [resource reference](../reference/products.md) for parameters and behavior.

Product examples from `ecctl examples ecs`:

```bash
ecctl ecs instance list --filter status=Running
ecctl ecs instance create --type <instance-type> --image <image-id> --sg <sg-id> --vswitch <vswitch-id> --name web-01
ecctl ecs sg create --vpc <vpc-id> --name web-sg
```

## ecs instance

Manage instance resources

```bash
ecctl ecs instance list --filter status=Running
ecctl ecs instance create --type <instance-type> --image <image-id> --sg <sg-id> --vswitch <vswitch-id> --name web-01
ecctl ecs instance delete <instance-id>
```

## ecs assistant

Manage Cloud Assistant service settings and agent installation

```bash
ecctl ecs assistant get --region cn-hangzhou
ecctl ecs assistant install --instance-ids '["i-xxx"]' --region cn-hangzhou
```

## ecs auto-snapshot-policy

Manage automatic snapshot policies

```bash
ecctl ecs auto-snapshot-policy list
ecctl ecs auto-snapshot-policy create --name daily --time-points '["0"]' --repeat-weekdays '["1"]' --retention-days 7
ecctl ecs auto-snapshot-policy update <policy-id> --attach-disk-id '["d-xxx"]'
```

## ecs command

Manage ECS Cloud Assistant command templates and invocations

```bash
ecctl ecs command list --filter type=RunShellScript
ecctl ecs command get <command-id>
ecctl ecs command create --name uptime --type RunShellScript --command-content 'uptime'
ecctl ecs command invoke <command-id> --instance <instance-id>
```

## ecs disk

Manage disk resources

```bash
ecctl ecs disk list --filter status=Available
ecctl ecs disk create --zone cn-beijing-a --size 40 --category cloud_essd --name data-01
ecctl ecs disk attach <disk-id> --instance <instance-id>
ecctl ecs disk get <disk-id>
```

## ecs eni

Manage elastic network interfaces

```bash
ecctl ecs eni list --filter status=Available
ecctl ecs eni get <eni-id>
ecctl ecs eni create --vswitch <vswitch-id> --sg <sg-id> --name web-eni
ecctl ecs eni attach <eni-id> --instance <instance-id>
```

## ecs image

Manage ECS image resources

```bash
ecctl ecs image list --filter owner-alias=self
ecctl ecs image get <image-id>
ecctl ecs image create --instance <instance-id> --name web-snapshot-01
ecctl ecs image copy <image-id> --destination-region cn-hangzhou --name web-snapshot-01
```

## ecs keypair

Manage SSH key pairs

```bash
ecctl ecs keypair list
ecctl ecs keypair create --name web-key
ecctl ecs keypair create --name imported-key --public-key "ssh-rsa AAAA..."
ecctl ecs keypair delete web-key
```

## ecs launch-template

Manage ECS launch templates

```bash
ecctl ecs launch-template list
ecctl ecs launch-template create --name web-lt --image aliyun_3_x64_20G_alibase_20240528.vhd --type ecs.g6.large --sg sg-xxx --vswitch vsw-xxx
ecctl ecs launch-template update <launch-template-id> --create-version --image aliyun_3_x64_20G_alibase_20240528.vhd
ecctl ecs launch-template delete <launch-template-id> --version 2
```

## ecs port-range-list

Manage ECS port range lists

```bash
ecctl ecs port-range-list list
ecctl ecs port-range-list create --name web-ports --max-entries 20 --entry port-range=80/80,description=http
ecctl ecs port-range-list get <port-range-list-id> --with-entries
```

## ecs prefix-list

Manage prefix lists

```bash
ecctl ecs prefix-list list
ecctl ecs prefix-list create --name web-pl --address-family IPv4 --max-entries 10 --entry cidr=10.0.0.0/24,description=web
ecctl ecs prefix-list get <prefix-list-id> --with-associations
```

## ecs region

Query ECS regions

```bash
ecctl ecs region list
ecctl ecs region list --accept-language zh-CN
```

## ecs sg

Manage security group resources

```bash
ecctl ecs sg list --filter vpc=<vpc-id>
ecctl ecs sg create --name web-sg --vpc <vpc-id>
ecctl ecs sg authorize <sg-id> --rule tcp:80@0.0.0.0/0 --rule icmp:-1@0.0.0.0/0
ecctl ecs sg revoke <sg-id> --rule tcp:80@0.0.0.0/0
```

## ecs snapshot

Manage disk snapshots

```bash
ecctl ecs snapshot list --filter status=accomplished
ecctl ecs snapshot create --disk d-xxx --name backup-01
ecctl ecs snapshot copy <snapshot-id> --destination-region cn-hangzhou --name backup-copy
ecctl ecs snapshot delete <snapshot-id>
```

## ecs snapshot-group

Manage snapshot-consistent groups

```bash
ecctl ecs snapshot-group list
ecctl ecs snapshot-group create --instance i-xxx --name app-group
ecctl ecs snapshot-group get <snapshot-group-id>
```

## ecs zone

Query ECS zones in a region

```bash
ecctl ecs zone list --region cn-hangzhou
ecctl ecs zone list --region cn-hangzhou --instance-charge-type PrePaid
```
