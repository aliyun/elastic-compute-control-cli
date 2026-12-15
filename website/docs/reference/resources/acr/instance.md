---
generated: true
generated_by: "website/scripts/gen-reference.mjs"
generated_command: "make build && npm --prefix website run gen:reference"
title: acr instance
sidebar_label: instance
description: "Query Container Registry enterprise edition instances"
---

# acr instance

Query Container Registry enterprise edition instances

Run `ecctl acr instance <action> -h` for usage, or `ecctl schema acr.instance.<action> --full` for the complete, agent-readable spec of every parameter and behavior.

## create

```bash
ecctl acr instance create [flags]
```

Create (subscribe to) an enterprise edition instance. Paid operation: creates a subscription order that is paid automatically (prepaid); there is no free tier.

- Kind: `mutation` · Risk: medium
- Synchronous: waits for `RUNNING` (waiter `running_after_create`, timeout `600s`); use `--no-wait` to skip.
- Idempotent via `ClientToken`.

| API | When called | Purpose |
|---|---|---|
| `CreateInstance` | Every time the command runs. | Perform the resource operation. |
| `GetInstance` | When `--no-wait` is not specified. | Poll until the resource reaches the target state. (repeated) |
| `GetInstance` | When `--no-wait` is not specified. | Return the final resource view. (cached; no additional request) |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--name` | string | ✓ | instance name (3-30 characters; lowercase letters, digits, and separators, not at the start or end) |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--default-oss-bucket` | boolean |  | use the default OSS bucket for instance storage (default: `true`) |
| `--instance-storage-name` | string |  | custom OSS bucket name; required when default-oss-bucket is false |
| `--period` | integer |  | subscription period in months (default: `1`) |
| `--renew-period` | integer |  | auto-renewal period in months; required when renewal-status is auto |
| `--renewal-status` | string |  | renewal status for a new purchase (default: `manual`) |
| `--site` | string |  | purchase site; selects ProductType and the BSS endpoint (default: `cn`) |
| `--spec` | string |  | instance edition for a new purchase (default: `basic`) |

## delete

```bash
ecctl acr instance delete <id> [flags]
```

Delete (refund and release) an enterprise edition instance. Billing-impacting and irreversible: only the actually paid amount is refunded, used vouchers are not refunded, and a refunded instance cannot be recovered. Refund is available only to direct-sales customers; product support is not guaranteed, and product-support restrictions require the maintainer to request enablement via a ticket. OSS storage is retained by default; --delete-option default-oss-bucket additionally cleans up the instance's default OSS bucket after release. Cleanup conflicts with --no-wait and runs only after the instance is released: it deletes the default bucket `<instance-id>-registry` only when the bucket belongs to the pinned account and the configured region and is empty (no objects, versions, delete markers, or pending multipart uploads; OSS DeleteBucket re-validates emptiness server-side). Custom, unverified, or non-empty buckets are retained with a reason for manual cleanup. Refund and cleanup are reported separately in delete_option_results; a cleanup failure preserves the refund order_id and exits 2. Cleanup requires oss:GetBucketInfo, oss:ListObjects, oss:ListObjectVersions, oss:ListMultipartUploads, and oss:DeleteBucket in addition to bss:RefundBatchRemainRefund and cr:ListInstance.

- Kind: `mutation` · Risk: high
- Synchronous: waits for `absent` (waiter `deleted_after_delete`, timeout `300s`); use `--no-wait` to skip.
- Idempotent via `ClientToken`.

| API | When called | Purpose |
|---|---|---|
| `RefundInstance` | Every time the command runs. | Perform the resource operation. |
| `ListInstance` | When `--no-wait` is not specified. | Poll until the resource reaches the target state. (repeated) |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--region` | string | ✓ | Alibaba Cloud region |
| `--delete-option` | string |  | residual resource cleanup option; repeatable. default-oss-bucket deletes the instance's default OSS bucket only after the instance is released, ownership is confirmed, and the bucket is empty |
| `--site` | string |  | purchase site; selects ProductType and the BSS endpoint (default: `cn`) |

## get

```bash
ecctl acr instance get <id> [flags]
```

Get an enterprise edition instance

- Kind: `read` · Risk: low

| API | When called | Purpose |
|---|---|---|
| `GetInstance` | Every time the command runs. | Read the resource view. |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--region` | string | ✓ | Alibaba Cloud region |
| `--fields` | string |  | comma-separated resource fields to include |

## list

```bash
ecctl acr instance list [flags]
```

List enterprise edition instances

- Kind: `read` · Risk: low

| API | When called | Purpose |
|---|---|---|
| `ListInstance` | Every time the command runs. | Read the resource view. |

| Parameter | Type | Required | Description |
|---|---|---|---|
| `--region` | string | ✓ | Alibaba Cloud region |
| `--fields` | string |  | comma-separated resource fields to include |
| `--filter` | key_value |  | filter expression key=value |
| `--limit` | integer |  | maximum instances to return (default: `100`) |
| `--page` | integer |  | results page to return (default: `1`) |
