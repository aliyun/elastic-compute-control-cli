---
generated: true
generated_by: "website/scripts/gen-examples.mjs"
generated_command: "make build && npm --prefix website run gen:examples"
title: rg examples
sidebar_label: RG
description: "Manage resource group governance resources"
---

# rg examples

Manage resource group governance resources

Every command below matches the public-surface output of `ecctl examples <topic>` verbatim. See the [resource reference](../reference/products.md) for parameters and behavior.

Product examples from `ecctl examples rg`:

```bash
ecctl rg group list
ecctl rg group get <group-id>
ecctl rg policy list --filter policy-type=Custom
ecctl rg policy version list --policy-name my-policy --policy-type Custom
```

## rg admin-setting

Manage resource group administrator settings

```bash
ecctl rg admin-setting get
ecctl rg admin-setting update --creator-as-admin=true
```

## rg associated-transfer

Manage associated resource follow transfer group settings

```bash
ecctl rg associated-transfer list
```

## rg group

Manage resource groups

```bash
ecctl rg group list
ecctl rg group get <group-id> --with-counts
ecctl rg group create --name prod-rg --display-name Production
ecctl rg group update <group-id> --display-name Production
```

## rg notification

Manage resource group event notifications

```bash
ecctl rg notification get
ecctl rg notification enable
ecctl rg notification disable
```

## rg policy

Manage resource group policies

```bash
ecctl rg policy list
ecctl rg policy get <policy-name> --policy-type Custom
ecctl rg policy create --name my-policy --policy-document @policy.json
ecctl rg policy attach <policy-name> --policy-type Custom --principal-type IMSUser --principal-name user1 --resource-group rg-123
```

## rg resource

Manage resources across resource groups

```bash
ecctl rg resource list <group-id>
ecctl rg resource list --filter service=ecs --filter resource-type=instance
ecctl rg resource update <target-group-id> --resource resource-id=i-xxx,resource-type=instance,service=ecs,region-id=cn-hangzhou
```

## rg role

Manage RAM roles

```bash
ecctl rg role list
ecctl rg role get <role-name>
ecctl rg role create --name my-role --assume-role-policy-document @trust.json
ecctl rg role update <role-name> --description "updated role"
```

## rg service-linked-role

Manage service-linked roles

```bash
ecctl rg service-linked-role create --service-name polardb.aliyuncs.com
```

## rg policy version

Manage policy versions

```bash
ecctl rg policy version list --policy-name my-policy --policy-type Custom
ecctl rg policy version get <version-id> --policy-name my-policy --policy-type Custom
ecctl rg policy version create --policy-name my-policy --policy-document @policy.json
ecctl rg policy version update <version-id> --policy-name my-policy --set-as-default
```
