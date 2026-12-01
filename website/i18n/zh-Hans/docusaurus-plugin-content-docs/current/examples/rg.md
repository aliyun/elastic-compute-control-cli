---
generated: true
generated_by: "website/scripts/gen-examples.mjs"
generated_command: "make build && npm --prefix website run gen:examples"
title: rg 示例
sidebar_label: RG
description: "管理资源组治理资源"
---

# rg 示例

管理资源组治理资源

以下命令与公共面 `ecctl examples <topic>` 的输出逐字一致。参数与行为见[资源参考](../reference/products.md)。

产品级示例，来自 `ecctl examples rg`：

```bash
ecctl rg group list
ecctl rg group get <group-id>
ecctl rg policy list --filter policy-type=Custom
ecctl rg policy version list --policy-name my-policy --policy-type Custom
```

## rg admin-setting

管理资源组管理员设置

```bash
ecctl rg admin-setting get
ecctl rg admin-setting update --creator-as-admin=true
```

## rg associated-transfer

管理关联资源随转组设置

```bash
ecctl rg associated-transfer list
```

## rg group

管理资源组

```bash
ecctl rg group list
ecctl rg group get <group-id> --with-counts
ecctl rg group create --name prod-rg --display-name Production
ecctl rg group update <group-id> --display-name Production
```

## rg notification

管理资源组事件通知

```bash
ecctl rg notification get
ecctl rg notification enable
ecctl rg notification disable
```

## rg policy

管理权限策略

```bash
ecctl rg policy list
ecctl rg policy get <policy-name> --policy-type Custom
ecctl rg policy create --name my-policy --policy-document @policy.json
ecctl rg policy attach <policy-name> --policy-type Custom --principal-type IMSUser --principal-name user1 --resource-group rg-123
```

## rg resource

管理资源组中的资源

```bash
ecctl rg resource list <group-id>
ecctl rg resource list --filter service=ecs --filter resource-type=instance
ecctl rg resource update <target-group-id> --resource resource-id=i-xxx,resource-type=instance,service=ecs,region-id=cn-hangzhou
```

## rg role

管理 RAM 角色

```bash
ecctl rg role list
ecctl rg role get <role-name>
ecctl rg role create --name my-role --assume-role-policy-document @trust.json
ecctl rg role update <role-name> --description "updated role"
```

## rg service-linked-role

管理服务关联角色

```bash
ecctl rg service-linked-role create --service-name polardb.aliyuncs.com
```

## rg policy version

管理权限策略版本

```bash
ecctl rg policy version list --policy-name my-policy --policy-type Custom
ecctl rg policy version get <version-id> --policy-name my-policy --policy-type Custom
ecctl rg policy version create --policy-name my-policy --policy-document @policy.json
ecctl rg policy version update <version-id> --policy-name my-policy --set-as-default
```
