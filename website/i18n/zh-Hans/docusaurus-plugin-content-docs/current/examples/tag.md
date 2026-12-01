---
generated: true
generated_by: "website/scripts/gen-examples.mjs"
generated_command: "make build && npm --prefix website run gen:examples"
title: tag 示例
sidebar_label: TAG
description: "管理标签治理资源"
---

# tag 示例

管理标签治理资源

以下命令与公共面 `ecctl examples <topic>` 的输出逐字一致。参数与行为见[资源参考](../reference/products.md)。

产品级示例，来自 `ecctl examples tag`：

```bash
ecctl tag resource list --filter arn=<resource-arn>
ecctl tag resource apply --arn <resource-arn> --tag env=prod
ecctl tag policy list
ecctl tag associated-resource-rule list
```

## tag associated-resource-rule

管理关联资源标签规则

```bash
ecctl tag associated-resource-rule list
ecctl tag associated-resource-rule create --setting-name <setting-name> --tag-keys env,owner
```

## tag policy

管理标签策略

```bash
ecctl tag policy list
ecctl tag policy get <policy-id> --with-status
ecctl tag policy create --name cost --content @policy.json --user-type RD
ecctl tag policy attach <policy-id> --target <account-id> --target-type ACCOUNT
```

## tag resource

管理跨产品资源标签

```bash
ecctl tag resource list --filter arn=<resource-arn>
ecctl tag resource apply --arn <resource-arn> --tag env=prod
ecctl tag resource remove --arn <resource-arn> --tag-key env
ecctl tag resource list --filter tag.env=prod --resource-type ALIYUN::VPC::VPC
```
