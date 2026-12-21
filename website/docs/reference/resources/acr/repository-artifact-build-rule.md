---
generated: true
generated_by: "website/scripts/gen-reference.mjs"
generated_command: "make build && npm --prefix website run gen:reference"
title: acr repository artifact-build-rule
sidebar_label: repository artifact-build-rule
description: "Manage repository-level accelerated image build rules in an ACR Enterprise Edition instance"
---

# acr repository artifact-build-rule

Manage repository-level accelerated image build rules in an ACR Enterprise Edition instance

Run `ecctl acr repository artifact-build-rule <action> -h` for usage, or `ecctl schema acr.repository.artifact-build-rule.<action> --full` for the complete, agent-readable spec of every parameter and behavior.

## create

```bash
ecctl acr repository artifact-build-rule create [flags]
```

Create an accelerated image build rule for a repository

- Kind: `mutation` · Risk: medium

| API | When called | Purpose |
|---|---|---|
| `CreateArtifactBuildRule` | Every time the command runs. | Perform the resource operation. |
| `GetArtifactBuildRule` | Every time the command runs. | Read the resource view. |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | ACR Enterprise Edition instance ID (InstanceId) |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--repository` | string | ✓ | repository ID that scopes the rule (ScopeId) |
| `--parameters` | object |  | additional parameters as a JSON object or @file |

## get

```bash
ecctl acr repository artifact-build-rule get <id> [flags]
```

Get an accelerated image build rule

- Kind: `read` · Risk: low

| API | When called | Purpose |
|---|---|---|
| `GetArtifactBuildRule` | Every time the command runs. | Read the resource view. |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | ACR Enterprise Edition instance ID (InstanceId) |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--repository` | string | ✓ | repository ID that scopes the rule (ScopeId) |
| `--fields` | string |  | comma-separated resource fields to include |
