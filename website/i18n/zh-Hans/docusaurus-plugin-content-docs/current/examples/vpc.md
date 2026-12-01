---
generated: true
generated_by: "website/scripts/gen-examples.mjs"
generated_command: "make build && npm --prefix website run gen:examples"
title: vpc 示例
sidebar_label: VPC
description: "管理专有网络 VPC，涵盖隔离的 VPC 网络及其交换机（vSwitch），用于按可用区划分子网与 IP 地址规划。"
---

# vpc 示例

管理专有网络 VPC，涵盖隔离的 VPC 网络及其交换机（vSwitch），用于按可用区划分子网与 IP 地址规划。

以下命令与公共面 `ecctl examples <topic>` 的输出逐字一致。参数与行为见[资源参考](../reference/products.md)。

产品级示例，来自 `ecctl examples vpc`：

```bash
ecctl vpc list
ecctl vpc create --name prod-vpc --cidr 10.0.0.0/16
ecctl vpc vswitch list --filter vpc=<vpc-id>
ecctl vpc vswitch create --vpc <vpc-id> --zone cn-beijing-a --cidr 10.0.1.0/24
```

## vpc

管理 VPC 资源

```bash
ecctl vpc list
ecctl vpc create --name prod-vpc --cidr 10.0.0.0/16
ecctl vpc get <vpc-id>
ecctl vpc vswitch create --vpc <vpc-id> --zone cn-beijing-a --cidr 10.0.1.0/24
```

## vpc vswitch

管理交换机资源

```bash
ecctl vpc vswitch list --filter vpc=<vpc-id>
ecctl vpc vswitch create --vpc <vpc-id> --zone cn-beijing-a --cidr 10.0.1.0/24 --name app-a
ecctl vpc vswitch update <vswitch-id> --name app-a-renamed
ecctl vpc vswitch delete <vswitch-id>
```
