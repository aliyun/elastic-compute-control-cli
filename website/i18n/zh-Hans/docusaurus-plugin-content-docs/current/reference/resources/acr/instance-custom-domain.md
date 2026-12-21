---
generated: true
generated_by: "website/scripts/gen-reference.mjs"
generated_command: "make build && npm --prefix website run gen:reference"
title: acr instance custom-domain
sidebar_label: instance custom-domain
description: "管理 ACR 企业版实例的自定义访问域名与 SSL 证书绑定"
---

# acr instance custom-domain

管理 ACR 企业版实例的自定义访问域名与 SSL 证书绑定

运行 `ecctl acr instance custom-domain <action> -h` 查看用法，或 `ecctl schema acr.instance.custom-domain.<action> --full` 获取该命令完整的结构化规格——每个参数与行为，便于 Agent 读取和填参。

## create

```bash
ecctl acr instance custom-domain create <domain> [flags]
```

为实例模块绑定自定义域名与 SSL 证书

- 类型：`mutation` · 风险：medium

| API | 调用时机 | 用途 |
|---|---|---|
| `CreateInstanceCustomizedDomain` | 每次执行命令时 | 执行资源操作。 |
| `GetInstanceCustomizedDomain` | 每次执行命令时 | 读取资源视图。 |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--cert-id` | string | ✓ | SSL 证书服务中的证书 ID（CertId） |
| `--instance` | string | ✓ | ACR 企业版实例 ID（InstanceId） |
| `--module` | string | ✓ | 域名生效的模块名（ModuleName），例如 Registry 或 Chart |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--cert-region-id` | string |  | SSL 证书所属地域（CertRegionId）；证书与实例跨地域时显式传入 |

## update

```bash
ecctl acr instance custom-domain update <domain> [flags]
```

重新绑定自定义域名的 SSL 证书。需在目标实例上授予 cr:UpdateInstanceCustomizedDomain 与 cr:GetInstanceCustomizedDomain；更新成功后 CLI 固定通过 GetInstanceCustomizedDomain 回读绑定视图。

- 类型：`mutation` · 风险：medium

| API | 调用时机 | 用途 |
|---|---|---|
| `UpdateInstanceCustomizedDomain` | 每次执行命令时 | 执行资源操作。 |
| `GetInstanceCustomizedDomain` | 每次执行命令时 | 读取资源视图。 |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--cert-id` | string | ✓ | SSL 证书服务中的证书 ID（CertId） |
| `--instance` | string | ✓ | ACR 企业版实例 ID（InstanceId） |
| `--module` | string | ✓ | 域名生效的模块名（ModuleName），例如 Registry 或 Chart |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--cert-region-id` | string |  | SSL 证书所属地域（CertRegionId）；证书与实例跨地域时显式传入 |

## delete

```bash
ecctl acr instance custom-domain delete <domain> [flags]
```

解除实例模块的自定义域名绑定。仅需在目标实例上授予 cr:DeleteInstanceCustomizedDomain；另行执行 get 确认绑定已不存在时另需 cr:GetInstanceCustomizedDomain。

- 类型：`mutation` · 风险：high

| API | 调用时机 | 用途 |
|---|---|---|
| `DeleteInstanceCustomizedDomain` | 每次执行命令时 | 执行资源操作。 |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | ACR 企业版实例 ID（InstanceId） |
| `--module` | string | ✓ | 域名生效的模块名（ModuleName），例如 Registry 或 Chart |
| `--region` | string | ✓ | Alibaba Cloud region |

## get

```bash
ecctl acr instance custom-domain get <domain> [flags]
```

获取自定义域名绑定

- 类型：`read` · 风险：low

| API | 调用时机 | 用途 |
|---|---|---|
| `GetInstanceCustomizedDomain` | 每次执行命令时 | 读取资源视图。 |

| 参数 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `--instance` | string | ✓ | ACR 企业版实例 ID（InstanceId） |
| `--module` | string | ✓ | 域名生效的模块名（ModuleName），例如 Registry 或 Chart |
| `--region` | string | ✓ | Alibaba Cloud region |
| `--fields` | string |  | 要包含的资源字段，使用逗号分隔 |
