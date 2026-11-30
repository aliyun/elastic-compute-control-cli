---
generated: true
generated_by: "website/scripts/gen-examples.mjs"
generated_command: "make build && npm --prefix website run gen:examples"
title: lingjun 示例
sidebar_label: LINGJUN
description: "管理灵骏集群、节点组及高性能网络资源。"
---

# lingjun 示例

管理灵骏集群、节点组及高性能网络资源。

以下命令与公共面 `ecctl examples <topic>` 的输出逐字一致。参数与行为见[资源参考](../reference/products.md)。

产品级示例，来自 `ecctl examples lingjun`：

```bash
ecctl lingjun cluster list
ecctl lingjun cluster create --name train-cluster --cluster-type <type> --node-groups @node-groups.json
ecctl lingjun vpd create --name train-vpd --cidr 10.0.0.0/16
```

## lingjun cluster

管理灵骏集群资源

```bash
ecctl lingjun cluster list
ecctl lingjun cluster create --name train-cluster --cluster-type Lite --node-groups @node-groups.json
ecctl lingjun cluster get <cluster-id> --with-nodes
ecctl lingjun cluster update <cluster-id> --extend @extend-node-groups.json
```

## lingjun eni

管理灵骏弹性网卡

```bash
ecctl lingjun eni list --filter status=Available
ecctl lingjun eni get <leni-id> --with-ips
ecctl lingjun eni create --subnet <vswitch-id> --vpd <vpc-id> --zone cn-wulanchabu-b --security-group <sg-id>
```

## lingjun er

管理灵骏 HUB（Enterprise Router）资源

```bash
ecctl lingjun er list --filter master-zone=cn-wulanchabu-b
ecctl lingjun er get er-xxx --with-attachments --with-route-maps --with-routes
ecctl lingjun er create --name er-main --master-zone cn-wulanchabu-b
ecctl lingjun er update er-xxx --attachment +instance=vpd-xxx,instance_type=VPD,name=vpd-attach,auto_receive_all_route=true
```

## lingjun node-group

管理灵骏节点组资源

```bash
ecctl lingjun node-group create --cluster c-xxx --name training-ng --node-group @node-group.json
ecctl lingjun node-group update ng-xxx --name training-ng-renamed
ecctl lingjun node-group delete ng-xxx
ecctl lingjun node-group get ng-xxx
```

## lingjun subnet

管理灵骏子网资源

```bash
ecctl lingjun subnet list --filter vpd=<vpd-id>
ecctl lingjun subnet get <subnet-id>
ecctl lingjun subnet create --vpd <vpd-id> --zone cn-wulanchabu-b --cidr 10.0.1.0/24 --name train-subnet
ecctl lingjun subnet update <subnet-id> --vpd <vpd-id> --zone cn-wulanchabu-b --name train-subnet
```

## lingjun vpd

管理灵骏网段资源

```bash
ecctl lingjun vpd list
ecctl lingjun vpd create --name train-vpd --cidr 10.0.0.0/16
ecctl lingjun vpd get <vpd-id> --with-routes --with-grants
ecctl lingjun vpd update <vpd-id> --cidr +172.16.0.0/16
```
