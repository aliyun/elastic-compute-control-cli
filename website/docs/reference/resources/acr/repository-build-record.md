---
generated: true
generated_by: "website/scripts/gen-reference.mjs"
generated_command: "make build && npm --prefix website run gen:reference"
title: acr repository build-record
sidebar_label: repository build-record
description: "Manage image build executions (build records) of a repository in an ACR Enterprise Edition instance"
---

# acr repository build-record

Manage image build executions (build records) of a repository in an ACR Enterprise Edition instance

Run `ecctl acr repository build-record <action> -h` for usage, or `ecctl schema acr.repository.build-record.<action> --full` for the complete, agent-readable spec of every parameter and behavior.

## create

```bash
ecctl acr repository build-record create [flags]
```

Trigger an image build by build rule (--rule) or rerun an existing build record (--from-record); by default wait for a terminal build status and read the record back

- Kind: `mutation` · Risk: medium
- Synchronous: waits for `terminal` (waiter `terminal_after_create`, timeout `600s`); use `--no-wait` to skip.

| API | When called | Purpose |
|---|---|---|
| `CreateBuildRecordByRule` | When `--rule` is specified. | Perform the resource operation. |
| `CreateBuildRecordByRecord` | When `--from-record` is specified. | Perform the resource operation. |
| `GetRepoBuildRecordStatus` | When `--no-wait` is not specified. | Poll until the resource reaches the target state. (repeated) |
| `GetRepoBuildRecord` | When `--no-wait` is not specified. | Read the resource view. |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | ACR Enterprise Edition instance ID (InstanceId) |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--repository` | string | ✓ | image repository ID (RepoId) |
| `--from-record` | string |  | source build record ID to rerun (BuildRecordId) |
| `--rule` | string |  | build rule ID that triggers the build (BuildRuleId) |

## get

```bash
ecctl acr repository build-record get <id> [flags]
```

Get a build record; --with-status additionally attaches the authoritative build status

- Kind: `read` · Risk: low

| API | When called | Purpose |
|---|---|---|
| `GetRepoBuildRecord` | Every time the command runs. | Read the resource view. |
| `GetRepoBuildRecordStatus` | When `--with-status` is specified. | Read the resource view. |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | ACR Enterprise Edition instance ID (InstanceId) |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--fields` | string |  | comma-separated resource fields to include |
| `--repository` | string |  | image repository ID (RepoId) |
| `--with-status` | boolean |  | attach the authoritative build status from GetRepoBuildRecordStatus (requires --repository) |

## list

```bash
ecctl acr repository build-record list [flags]
```

List build records of a repository with page-number pagination

- Kind: `read` · Risk: low

| API | When called | Purpose |
|---|---|---|
| `ListRepoBuildRecord` | Every time the command runs. | Read the resource view. |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | ACR Enterprise Edition instance ID (InstanceId) |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--repository` | string | ✓ | image repository ID (RepoId) |
| `--fields` | string |  | comma-separated resource fields to include |
| `--limit` | integer |  | maximum build records to return per page (default: `100`) |
| `--page` | integer |  | results page to return (default: `1`) |

## cancel

```bash
ecctl acr repository build-record cancel <id> [flags]
```

Cancel a running build; by default wait for a terminal build status and read the record back

- Kind: `mutation` · Risk: medium
- Synchronous: waits for `terminal` (waiter `canceled_after_cancel`, timeout `300s`); use `--no-wait` to skip.

| API | When called | Purpose |
|---|---|---|
| `CancelRepoBuildRecord` | Every time the command runs. | Perform the resource operation. |
| `GetRepoBuildRecordStatus` | When `--no-wait` is not specified. | Poll until the resource reaches the target state. (repeated) |
| `GetRepoBuildRecord` | When `--no-wait` is not specified. | Read the resource view. |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | ACR Enterprise Edition instance ID (InstanceId) |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--repository` | string | ✓ | image repository ID (RepoId) |

## logs

```bash
ecctl acr repository build-record logs <id> [flags]
```

Read build logs of a build record with line-offset paging

- Kind: `read` · Risk: low

| API | When called | Purpose |
|---|---|---|
| `ListRepoBuildRecordLog` | Every time the command runs. | Read the resource view. |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--instance` | string | ✓ | ACR Enterprise Edition instance ID (InstanceId) |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--offset` | integer |  | log line offset to start from (forward paging uses the previous offset plus the returned page size) (default: `0`) |
| `--repository` | string |  | image repository ID (RepoId) |
