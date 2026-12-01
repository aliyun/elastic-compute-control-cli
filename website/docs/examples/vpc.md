---
generated: true
generated_by: "website/scripts/gen-examples.mjs"
generated_command: "make build && npm --prefix website run gen:examples"
title: vpc examples
sidebar_label: VPC
description: "Manage Virtual Private Cloud (VPC) networking, including isolated VPCs and the vSwitches that carve them into zone-level subnets for IP address planning."
---

# vpc examples

Manage Virtual Private Cloud (VPC) networking, including isolated VPCs and the vSwitches that carve them into zone-level subnets for IP address planning.

Every command below matches the public-surface output of `ecctl examples <topic>` verbatim. See the [resource reference](../reference/products.md) for parameters and behavior.

Product examples from `ecctl examples vpc`:

```bash
ecctl vpc list
ecctl vpc create --name prod-vpc --cidr 10.0.0.0/16
ecctl vpc vswitch list --filter vpc=<vpc-id>
ecctl vpc vswitch create --vpc <vpc-id> --zone cn-beijing-a --cidr 10.0.1.0/24
```

## vpc

Manage VPC resources

```bash
ecctl vpc list
ecctl vpc create --name prod-vpc --cidr 10.0.0.0/16
ecctl vpc get <vpc-id>
ecctl vpc vswitch create --vpc <vpc-id> --zone cn-beijing-a --cidr 10.0.1.0/24
```

## vpc vswitch

Manage VSwitch resources

```bash
ecctl vpc vswitch list --filter vpc=<vpc-id>
ecctl vpc vswitch create --vpc <vpc-id> --zone cn-beijing-a --cidr 10.0.1.0/24 --name app-a
ecctl vpc vswitch update <vswitch-id> --name app-a-renamed
ecctl vpc vswitch delete <vswitch-id>
```
