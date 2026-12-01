---
generated: true
generated_by: "website/scripts/gen-examples.mjs"
generated_command: "make build && npm --prefix website run gen:examples"
title: sandbox examples
sidebar_label: SANDBOX
description: "Manage E2B sandboxes and templates, and native FC OpenAPI templates, template caches, teams, quotas, volumes, and API keys."
---

# sandbox examples

Manage E2B sandboxes and templates, and native FC OpenAPI templates, template caches, teams, quotas, volumes, and API keys.

Every command below matches the public-surface output of `ecctl examples <topic>` verbatim. See the [resource reference](../reference/products.md) for parameters and behavior.

Product examples from `ecctl examples sandbox`:

```bash
ecctl sandbox list --filter state=running
ecctl sbx template create --name python --from-image python:3.12
ecctl sandbox team list --region cn-hangzhou
ecctl sandbox api-key list --region cn-hangzhou
```

## sandbox api-key

Manage native FC sandbox API keys.

```bash
ecctl sandbox api-key list --region cn-hangzhou
ecctl sandbox api-key create --name dev --team-id <team-id> --region cn-hangzhou
ecctl sandbox api-key reset <api-key-id> --show-value --region cn-hangzhou
```

## sandbox quota

Manage native FC sandbox team CPU and memory quotas.

```bash
ecctl sandbox quota list --region cn-beijing
ecctl sandbox quota get <team-id> --region cn-beijing
ecctl sandbox quota update <team-id> --cpu-cores 32 --memory-gb 64 --region cn-beijing
```

## sandbox

Manage the lifecycle and control-plane state of E2B sandboxes.

```bash
ecctl sandbox list --filter state=running
ecctl sandbox get <sandbox-id>
ecctl sandbox create --template base --timeout-seconds 300
ecctl sandbox pause <sandbox-id>
```

## sandbox team

Manage FC Agent Sandbox teams.

```bash
ecctl sandbox team list --region cn-hangzhou
ecctl sandbox team get <team-id> --region cn-hangzhou
ecctl sandbox team create --name dev --region cn-hangzhou
```

## sandbox template

Manage sandbox templates; use --openapi for native FC templates with Aliyun credentials.

```bash
ecctl sandbox template list
ecctl sandbox template get <template-id>
ecctl sandbox template create --name python --from-image python:3.12
ecctl sandbox template publish <template-id>
```

## sandbox template-cache

Manage native FC sandbox template image caches.

```bash
ecctl sandbox template-cache create --template-id <template-id> --team-id <team-id> --region cn-beijing
ecctl sandbox template-cache list --team-id <team-id> --region cn-beijing
```

## sandbox volume

Manage native FC sandbox volume configurations.

```bash
ecctl sandbox volume create --name workspace --team-id <team-id> --oss-volume-config @oss.json --region cn-hangzhou
ecctl sandbox volume list --team-id <team-id> --region cn-hangzhou
ecctl sandbox volume get <volume-id> --team-id <team-id> --region cn-hangzhou
ecctl sandbox volume update <volume-id> --team-id <team-id> --oss-volume-config @oss.json --region cn-hangzhou
```
