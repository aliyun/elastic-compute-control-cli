---
generated: true
generated_by: "website/scripts/gen-examples.mjs"
generated_command: "make build && npm --prefix website run gen:examples"
title: tag examples
sidebar_label: TAG
description: "Manage tag governance resources"
---

# tag examples

Manage tag governance resources

Every command below matches the public-surface output of `ecctl examples <topic>` verbatim. See the [resource reference](../reference/products.md) for parameters and behavior.

Product examples from `ecctl examples tag`:

```bash
ecctl tag resource list --filter arn=<resource-arn>
ecctl tag resource apply --arn <resource-arn> --tag env=prod
ecctl tag policy list
ecctl tag associated-resource-rule list
```

## tag associated-resource-rule

Manage associated resource tag rules

```bash
ecctl tag associated-resource-rule list
ecctl tag associated-resource-rule create --setting-name <setting-name> --tag-keys env,owner
```

## tag policy

Manage tag policies

```bash
ecctl tag policy list
ecctl tag policy get <policy-id> --with-status
ecctl tag policy create --name cost --content @policy.json --user-type RD
ecctl tag policy attach <policy-id> --target <account-id> --target-type ACCOUNT
```

## tag resource

Manage tags on cross-product resources

```bash
ecctl tag resource list --filter arn=<resource-arn>
ecctl tag resource apply --arn <resource-arn> --tag env=prod
ecctl tag resource remove --arn <resource-arn> --tag-key env
ecctl tag resource list --filter tag.env=prod --resource-type ALIYUN::VPC::VPC
```
