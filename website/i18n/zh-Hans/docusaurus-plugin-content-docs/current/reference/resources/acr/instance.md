---
generated: true
generated_by: "website/scripts/gen-reference.mjs"
generated_command: "make build && npm --prefix website run gen:reference"
title: acr instance
sidebar_label: instance
description: "查询容器镜像服务企业版实例"
---

# acr instance

查询容器镜像服务企业版实例

运行 `ecctl acr instance <action> -h` 查看用法，或 `ecctl schema acr.instance.<action> --full` 获取该命令完整的结构化规格——每个参数与行为，便于 Agent 读取和填参。

## create

```bash
ecctl acr instance create [flags]
```

创建（订阅新购）企业版实例。付费操作：生成订阅订单并自动支付（包年包月预付费），无免费额度。

- 类型：`mutation` · 风险：medium
- 同步：等待 `RUNNING`（waiter `running_after_create`，超时 `600s`）；用 `--no-wait` 跳过等待。
- 通过 `ClientToken` 幂等。

| API | 调用时机 | 用途 |
|---|---|---|
| `CreateInstance` | 每次执行命令时 | 执行资源操作。 |
| `GetInstance` | 未指定 `--no-wait` 时 | 轮询等待资源达到目标状态。（重复调用） |
| `GetInstance` | 未指定 `--no-wait` 时 | 返回最终资源视图。（复用等待结果，不额外请求） |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--name` | string | ✓ | 实例名称（3~30 个字符；小写字母、数字、分隔符，不能位于首位或末位） |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--default-oss-bucket` | boolean |  | 使用默认 OSS Bucket 作为实例存储（默认：`true`） |
| `--instance-storage-name` | string |  | 自定义 OSS Bucket 名称；default-oss-bucket 为 false 时必填 |
| `--period` | integer |  | 订阅周期，单位月（默认：`1`） |
| `--renew-period` | integer |  | 自动续费周期，单位月；renewal-status 为 auto 时必填 |
| `--renewal-status` | string |  | 新购续费状态（默认：`manual`） |
| `--site` | string |  | 购买站点；决定 ProductType 与 BSS 接入点（默认：`cn`） |
| `--spec` | string |  | 新购实例版本（默认：`basic`） |

## delete

```bash
ecctl acr instance delete <id> [flags]
```

删除（退订释放）企业版实例。计费影响且不可恢复：仅退还实付金额，已使用代金券不退还，退订后的实例无法恢复。仅支持直销客户调用；产品支持不保证，若返回产品支持限制须由维护者提交工单申请开通。OSS 存储默认保留；--delete-option default-oss-bucket 在实例释放后额外清理该实例的默认 OSS Bucket。清理与 --no-wait 互斥，且仅在实例已释放后执行：仅当默认桶 `<实例ID>-registry` 归属当前 pin 账号、位于配置地域且为空（无对象、历史版本、删除标记、未完成分片上传；OSS DeleteBucket 服务端再次校验空桶）时才删除。自定义桶、归属无法核验的桶与非空桶保留并给出原因，需人工处理。退订与清理在 delete_option_results 中分开报告；清理失败时保留退款订单号 order_id 并以退出码 2 结束。清理除 bss:RefundBatchRemainRefund 与 cr:ListInstance 外，另需 oss:GetBucketInfo、oss:ListObjects、oss:ListObjectVersions、oss:ListMultipartUploads、oss:DeleteBucket 权限。

- 类型：`mutation` · 风险：high
- 同步：等待 `absent`（waiter `deleted_after_delete`，超时 `300s`）；用 `--no-wait` 跳过等待。
- 通过 `ClientToken` 幂等。

| API | 调用时机 | 用途 |
|---|---|---|
| `RefundInstance` | 每次执行命令时 | 执行资源操作。 |
| `ListInstance` | 未指定 `--no-wait` 时 | 轮询等待资源达到目标状态。（重复调用） |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--region` | string | ✓ | Alibaba Cloud region |
| `--delete-option` | string |  | 残留资源清理选项，可重复。default-oss-bucket 在实例已释放、默认桶归属已确认且桶为空时才删除该实例的默认 OSS Bucket |
| `--site` | string |  | 购买站点；决定 ProductType 与 BSS 接入点（默认：`cn`） |

## get

```bash
ecctl acr instance get <id> [flags]
```

获取企业版实例

- 类型：`read` · 风险：low

| API | 调用时机 | 用途 |
|---|---|---|
| `GetInstance` | 每次执行命令时 | 读取资源视图。 |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--region` | string | ✓ | Alibaba Cloud region |
| `--fields` | string |  | 要包含的资源字段，使用逗号分隔 |

## list

```bash
ecctl acr instance list [flags]
```

列出企业版实例

- 类型：`read` · 风险：low

| API | 调用时机 | 用途 |
|---|---|---|
| `ListInstance` | 每次执行命令时 | 读取资源视图。 |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--region` | string | ✓ | Alibaba Cloud region |
| `--fields` | string |  | 要包含的资源字段，使用逗号分隔 |
| `--filter` | key_value |  | 过滤表达式 key=value |
| `--limit` | integer |  | 最多返回实例数量（默认：`100`） |
| `--page` | integer |  | 返回结果页码（默认：`1`） |
