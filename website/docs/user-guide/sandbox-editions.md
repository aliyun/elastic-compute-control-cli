---
title: Sandbox Editions
description: Complete placeholder-only examples for the Container Edition (ACS Agent Sandbox) and the Speed Edition (FC cloud sandbox), with capability differences and sources.
---

# Sandbox Editions

This page gives one complete, copy-and-adapt example per sandbox edition:
connect, prepare templates, create a sandbox, query and change its state, then
clean everything up. Every value in angle brackets is a placeholder. The page
contains no real API keys, account IDs, cluster domains, kubeconfig content, or
registry credentials.

The examples use commands available since v0.3.0. The default endpoints
described here apply to builds with the Sandbox 2026-08-20 migration.
Speed Edition test results below are from Hangzhou on 2026-12-28.

## Edition Mapping

The edition names follow the official
[Agent Sandbox product overview](https://help.aliyun.com/zh/agent-sandbox/product-overview/agent-sandbox-overview):

| Edition | Product | ecctl backend | Data-plane credential | Management entry |
| --- | --- | --- | --- | --- |
| Container Edition (容器版) | ACS Agent Sandbox | `ECCTL_SANDBOX_BACKEND=acs` | sandbox-manager API key in `E2B_API_KEY` | Kubernetes SandboxSet plus sandbox-manager HTTP APIs |
| Speed Edition (极速版) | Agent Sandbox Speed Edition (FC) | `ECCTL_SANDBOX_BACKEND=fc` | FC cloud sandbox API key in `E2B_API_KEY` | E2B-compatible APIs plus native Sandbox OpenAPI |

`ecctl sbx` is an alias of `ecctl sandbox`. Both editions are different from
`ecctl agentrun sandbox`, which uses the AgentRun OpenAPI. The official E2B
service and self-hosted E2B (`ECCTL_SANDBOX_BACKEND=e2b`) are out of scope here;
the historical [Sandbox trial guide](https://github.com/aliyun/elastic-compute-control-cli/blob/main/docs/sandbox-guide.zh-CN.md)
(Chinese) covers the trial-package context for all three backends.

## Conventions and Prerequisites

- Install ecctl v0.3.0 or later; see
  [Installation](../getting-started/installation.md).
  The `sbx api-key` and `sbx volume` commands used below, for example
  `sbx api-key create` and `sbx volume update`, first shipped in the public
  v0.3.0 release; earlier releases such as v0.2.5 do not have them. The
  commands match the public surface of the v0.3.0 release. Put the new `ecctl`
  first on `PATH`, or invoke it by absolute path, so an older install does not
  shadow it, and confirm with `ecctl --version`.
- Run the examples in Bash with `jq` available. Default output is JSON; created
  resources are returned under a root such as `.sandbox`, `.template`, `.team`,
  `.api_key`, `.volume`, or `.template_cache`.
- Replace every `<placeholder>` before running a command. Never paste real
  keys, account UIDs, private domains, or kubeconfig content into commands,
  files, logs, or issues.
- `--timeout-seconds` sets the remote sandbox lifetime; `--timeout` sets the
  wait budget of the CLI operation. They are different knobs.
- Delete waits until the API confirms absence by default. A delete timeout or
  query failure exits non-zero and must not be treated as completed cleanup.
- Neither edition exposes `exec`, SSH, PTY, file transfer, or `run_code`
  through ecctl. Use the E2B SDK of the matching backend for those operations.

## Container Edition (ACS): Connection

Prerequisites, prepared by the cluster administrator
([official guide](https://help.aliyun.com/zh/cs/user-guide/connect-to-agent-sandbox-using-the-e2b-sdk)):

- An ACS cluster with `ack-agent-sandbox-controller` v0.5.14-release.1 or later
  and `ack-sandbox-manager` v0.6.0 or later, an Ingress controller, and a domain
  with TLS. The examples use the native protocol entry `api.<domain>`.
- A ready SandboxSet, which becomes the base template pool.
- An API key from sandbox-manager. The admin key is high-privilege; prefer a
  tenant key for daily use
  ([key and team management](https://help.aliyun.com/zh/agent-sandbox/manage-api-keys-and-teams)).

Point the CLI at the cluster entry. Replace `sandbox.example.com` with the
domain configured in the `ack-sandbox-manager` component:

```bash
export ECCTL_SANDBOX_BACKEND=acs
export E2B_DOMAIN=sandbox.example.com
export E2B_API_URL=https://api.sandbox.example.com
```

Only when the cluster uses a private CA, add the PEM file provided by the
administrator. Domain verification stays enabled:

```bash
export ECCTL_SANDBOX_CA_FILE=/absolute/path/to/ca.pem
```

Enter the key interactively so it stays out of shell history:

```bash
read -r -s -p 'Sandbox API Key: ' E2B_API_KEY
printf '\n'
export E2B_API_KEY
```

All remote endpoints must use HTTPS; only literal loopback addresses may use
HTTP. ecctl does not install cluster components and does not read kubeconfig.

## Container Edition (ACS): Complete Example

Base templates come from SandboxSet resources; `ecctl sbx template create` is
rejected locally for this backend. The administrator prepares `sandboxset.yaml`
following the official guide, then applies it with Kubernetes tooling:

```bash
kubectl apply -f sandboxset.yaml
kubectl get sandboxsets -n default
```

List the templates and pick one backed by a ready SandboxSet:

```bash
ecctl sbx template list --limit 20
```

```bash
TEMPLATE_ID='<template-id>'
ecctl sbx template get "$TEMPLATE_ID"
```

Create a sandbox with a run marker in metadata, then read it back and find it
by that marker:

```bash
RUN_ID="example-$(date +%Y%m%d%H%M%S)"
ecctl sbx create --template "$TEMPLATE_ID" --timeout-seconds 300 --timeout 180s --metadata "{\"example_run\":\"$RUN_ID\"}" > sandbox-created.json
SBX_ID=$(jq -er '.sandbox.id' sandbox-created.json)
ecctl sbx get "$SBX_ID"
ecctl sbx list --filter "metadata.example_run=$RUN_ID"
```

Extend the lifetime, then pause and resume. Pause and resume depend on the
cluster checkpoint capability; expect a server-side rejection when the cluster
does not provide it:

```bash
ecctl sbx update "$SBX_ID" --timeout-seconds 600
ecctl sbx pause "$SBX_ID"
ecctl sbx resume "$SBX_ID" --timeout-seconds 600
```

Only when the cluster has a checkpoint driver, create a snapshot template,
restore a new sandbox from it, and clean both up. The snapshot response carries
the new template ID in `.sandbox.snapshot_template`:

```bash
ecctl sbx snapshot "$SBX_ID" --snapshot-name "$RUN_ID-snapshot" > snapshot.json
SNAPSHOT_ID=$(jq -er '.sandbox.snapshot_template' snapshot.json)
ecctl sbx create --template "$SNAPSHOT_ID" --timeout-seconds 300 --timeout 300s > restored.json
RESTORED_ID=$(jq -er '.sandbox.id' restored.json)
ecctl sbx get "$RESTORED_ID"
ecctl sbx delete "$RESTORED_ID"
ecctl sbx template delete "$SNAPSHOT_ID"
```

Finish by deleting the original sandbox and confirming the run marker is gone.
Base SandboxSet templates cannot be deleted through the CLI; manage them with
Kubernetes tooling:

```bash
ecctl sbx delete "$SBX_ID" --timeout 300s
ecctl sbx list --filter "metadata.example_run=$RUN_ID"
```

## Container Edition (ACS): Capability Boundaries

The CLI rejects the operations below locally with `UnsupportedOperation`
before sending any request; the implementation is
[`pkg/e2bapi/capabilities.go`](https://github.com/aliyun/elastic-compute-control-cli/blob/main/pkg/e2bapi/capabilities.go).
The official ACS compatibility table lists `create`, `get_info`, `list`,
`kill`, `beta_pause`, `connect`, `set_timeout`, `commands.run`, and
`files.read`/`files.write` as supported, and upload/download URLs, logs,
metrics, network, lifecycle events, and volumes as unsupported.

| Operation | CLI behavior | Official statement |
| --- | --- | --- |
| `refresh`, `fork`, `logs`, `metrics` | Locally rejected | logs/metrics unsupported; refresh/fork not listed |
| `create --network`, `create --volume-mount`, `update --network` | Locally rejected | network and volumes unsupported |
| `template create/update/publish/unpublish` | Locally rejected | Base templates are managed as SandboxSet resources |
| `template build-status/build-logs/tag-list/tag-assign/tag-delete` | Locally rejected | Not part of the ACS compatibility surface |
| `template delete` | Allowed for snapshot templates | SandboxSet-backed deletion is rejected server-side (`UnsupportedACSTemplateDeletion`) |
| `pause`, `resume`, `snapshot` | Sent to the cluster | `beta_pause` supported; snapshot depends on the checkpoint driver and is not listed in the official table |

The trial guide records dated ACS observations for sandbox lifecycle and
snapshot flows against sandbox-manager v0.6.6; treat them as observations, not
as guarantees for every cluster.

## Speed Edition (FC): Connection

The Speed Edition has two credential paths:

- The E2B-compatible data plane uses an FC cloud sandbox API key in
  `E2B_API_KEY`. Create the key in the Function Compute console or through the
  native OpenAPI below
  ([official key guide](https://help.aliyun.com/zh/functioncompute/create-api-key)).
- Native Sandbox OpenAPI operations (`sbx team`, `sbx api-key`, `sbx quota`,
  `sbx volume`, `sbx template-cache`, and `sbx template --openapi`) use Alibaba
  Cloud profile credentials (AK, STS, or another supported mode) plus a region;
  see [Configuration](../getting-started/configuration.md). They do not use
  `E2B_API_KEY`.

Configure the E2B-compatible endpoint. `cn-hangzhou` is an example region; the
key, endpoint, templates, and sandboxes must all belong to the same region:

```bash
export ECCTL_SANDBOX_BACKEND=fc
export E2B_DOMAIN=cn-hangzhou.sandbox.aliyuncs.com
export E2B_API_URL=https://api.cn-hangzhou.sandbox.aliyuncs.com
```

When `E2B_API_URL` and `E2B_DOMAIN` are unset, ecctl derives the endpoint from
the configured region and validates it against the
[Sandbox endpoint metadata](https://api.aliyun.com/meta/v1/products/Sandbox/endpoints.json),
falling back to `cn-hangzhou`. Native commands use `Sandbox/2026-08-20`.
Regions listed only by FCSandbox in the bundled metadata keep their regional
FC endpoints for both APIs. Explicit E2B URLs and domains keep precedence.
Keep the same account, region, and Team when [switching endpoints](https://help.aliyun.com/en/functioncompute/fc-sandbox-upgrade-to-agent-sandbox-migration-guide).

Enter the data-plane key interactively:

```bash
read -r -s -p 'Sandbox API Key: ' E2B_API_KEY
printf '\n'
export E2B_API_KEY
```

## Speed Edition (FC): Teams, Keys, and Quotas

A Team is the ownership and isolation boundary; every API key binds to exactly
one Team, and templates, sandboxes, and volumes follow that Team
([official Team guide](https://help.aliyun.com/zh/functioncompute/create-team)).
The commands in this section use Alibaba Cloud profile credentials and
`--region`, not `E2B_API_KEY`.

List existing teams, then create one for this example:

```bash
ecctl sbx team list --region cn-hangzhou
ecctl sbx team create --name example-team --region cn-hangzhou
```

Record `.team.id` from the create output, then read the team back and create an
API key for it. `--show-value` returns the plaintext key once, in
`.api_key.api_key_value`; record `.api_key.id` as well. Do not write the
plaintext into files, logs, or shell history:

```bash
TEAM_ID='<team-id>'
ecctl sbx team get "$TEAM_ID" --region cn-hangzhou
ecctl sbx api-key create --name example-key --team-id "$TEAM_ID" --show-value --region cn-hangzhou
```

Enter the returned plaintext as the data-plane key, then query the key and the
team quota. `quota update` sets the team CPU and memory quota:

```bash
API_KEY_ID='<api-key-id>'
read -r -s -p 'Sandbox API Key: ' E2B_API_KEY
printf '\n'
export E2B_API_KEY
ecctl sbx api-key get "$API_KEY_ID" --region cn-hangzhou
ecctl sbx quota get "$TEAM_ID" --region cn-hangzhou
ecctl sbx quota update "$TEAM_ID" --cpu-cores 8 --memory-gb 16 --region cn-hangzhou
```

## Speed Edition (FC): Templates and Sandboxes

List templates through the E2B-compatible path and through the native OpenAPI
path. Built-in templates such as `code-interpreter-v1` depend on the account
and region:

```bash
ecctl sbx template list --limit 20
ecctl sbx template list --openapi --team-id "$TEAM_ID" --region cn-hangzhou
```

```bash
TEMPLATE_ID='<template-id>'
ecctl sbx template get "$TEMPLATE_ID"
```

To build a custom template through the E2B-compatible path, choose a
`linux/amd64` image that the service can pull in the same region. Specify
memory explicitly. In Hangzhou, 2 cores with 2048 MiB worked and 2 cores
with 1024 MiB failed during the build.

```bash
ecctl sbx template create --name example-python --from-image python:3.12 --cpu-count 2 --memory-mb 2048 --timeout 15m
```

Optional: build through the native OpenAPI path, which exposes the FC runtime
and build configuration. Save this as `runtime-config.json`, replacing the
image placeholder:

```json
{"sandboxConfig":{"image":"<image-address>","generation":1}}
```

```bash
ecctl sbx template create --name example-fc-native --team-id "$TEAM_ID" --openapi --runtime-config @runtime-config.json --region cn-hangzhou --timeout 15m
```

`generation` selects the runtime generation. Generation 2 (MicroVM) requires an
allowlisted account and region, supports `startCommand`/`readyCommand` and
`osType` inside `sandboxConfig`, and is the only generation that supports
snapshots; generation 1 rejects those fields. Image and distribution
requirements differ per generation; see
[building custom image templates](https://help.aliyun.com/zh/functioncompute/build-a-custom-image-template).
Record `.template.id` from either create output for the cleanup step.

For an eligible custom template, set `TEMPLATE_ID` to its ID before warming
the cache. Skip this step for built-in templates and generation 2 templates
using official public runtime images. The platform [warms them automatically](https://help.aliyun.com/zh/agent-sandbox/template-cache).

```bash
ecctl sbx template-cache create --template-id "$TEMPLATE_ID" --team-id "$TEAM_ID" --region cn-hangzhou
ecctl sbx template-cache get "$TEMPLATE_ID" --team-id "$TEAM_ID" --region cn-hangzhou
ecctl sbx template-cache list --team-id "$TEAM_ID" --region cn-hangzhou
```

Create a sandbox with a run marker, read it back, list it by the marker, and
extend its lifetime:

```bash
RUN_ID="example-$(date +%Y%m%d%H%M%S)"
ecctl sbx create --template "$TEMPLATE_ID" --timeout-seconds 300 --timeout 180s --metadata "{\"example_run\":\"$RUN_ID\"}" > sandbox-created.json
SBX_ID=$(jq -er '.sandbox.id' sandbox-created.json)
ecctl sbx get "$SBX_ID"
ecctl sbx list --filter "metadata.example_run=$RUN_ID"
ecctl sbx update "$SBX_ID" --timeout-seconds 600
```

Pause and resume depend on the runtime generation of the template: generation 1
requires an allowlisted account, generation 2 supports them by default. When
the account is not allowlisted, delete the sandbox instead of pausing it:

```bash
ecctl sbx pause "$SBX_ID"
ecctl sbx resume "$SBX_ID" --timeout-seconds 600
```

Only for allowlisted accounts with generation 2 templates, create a snapshot
and restore a new sandbox from it. Snapshots are retained for 7 days by default
and are independent of the source sandbox and template
([official snapshot guide](https://help.aliyun.com/zh/functioncompute/snapshots)).
The restore uses the snapshot ID as the template argument. Delete the restored
sandbox before deleting the snapshot; a snapshot occupied by a restored sandbox
cannot be deleted. The official deletion entry point is the SDK method
`Sandbox.deleteSnapshot(snapshotId | qualifiedName)` (Python:
`Sandbox.delete_snapshot`). The example below passes the snapshot UUID to
`ecctl sbx template delete` on the E2B endpoint. In a generation 2 FC live test
in Hangzhou, this command and the SDK method deleted separate snapshots, and
both deletions were confirmed by listing snapshots again:

```bash
ecctl sbx snapshot "$SBX_ID" --snapshot-name "$RUN_ID-snapshot" > snapshot.json
SNAPSHOT_ID=$(jq -er '.sandbox.snapshot_template' snapshot.json)
ecctl sbx create --template "$SNAPSHOT_ID" --timeout-seconds 300 --timeout 300s > restored.json
RESTORED_ID=$(jq -er '.sandbox.id' restored.json)
ecctl sbx get "$RESTORED_ID"
ecctl sbx delete "$RESTORED_ID"
ecctl sbx template delete "$SNAPSHOT_ID"
```

Clean up the sandbox and confirm the run marker is gone:

```bash
ecctl sbx delete "$SBX_ID" --timeout 300s
ecctl sbx list --filter "metadata.example_run=$RUN_ID"
```

If you created the optional cache, delete it:

```bash
ecctl sbx template-cache delete "$TEMPLATE_ID" --team-id "$TEAM_ID" --region cn-hangzhou
```

If you created the optional custom templates, delete them through the matching
path. Record the create outputs first:

```bash
CUSTOM_TEMPLATE_ID='<custom-template-id>'
ecctl sbx template delete "$CUSTOM_TEMPLATE_ID"
FC_TEMPLATE_ID='<native-template-id>'
ecctl sbx template delete "$FC_TEMPLATE_ID" --openapi --team-id "$TEAM_ID" --region cn-hangzhou
```

## Speed Edition (FC): Volumes and Cleanup

Volume configurations are managed through the native Sandbox OpenAPI. The
E2B Volume API is not part of the FC compatibility path, so do not rely on
`sbx create --volume-mount` for this backend. Mounting storage into a sandbox
follows the official Extensions documentation (dynamic OSS mounts and
mount-by-volume-name); this page only manages the volume configurations.

Save this as `oss-volume.json`, replacing the placeholders with an existing
bucket in the same region:

```json
{"bucketName":"<bucket-name>","bucketPath":"<bucket-path>","endpoint":"<oss-endpoint>","readOnly":false}
```

```bash
ecctl sbx volume create --name example-volume --team-id "$TEAM_ID" --oss-volume-config @oss-volume.json --region cn-hangzhou
ecctl sbx volume list --team-id "$TEAM_ID" --region cn-hangzhou
```

Record `.volume.id`, then read, update, and delete the configuration:

```bash
VOLUME_ID='<volume-id>'
ecctl sbx volume get "$VOLUME_ID" --team-id "$TEAM_ID" --region cn-hangzhou
ecctl sbx volume update "$VOLUME_ID" --team-id "$TEAM_ID" --oss-volume-config @oss-volume.json --region cn-hangzhou
ecctl sbx volume delete "$VOLUME_ID" --team-id "$TEAM_ID" --region cn-hangzhou
```

After all sandboxes, templates, caches, and volumes of the team are released,
disable and delete the API key, then delete the team. The official key guide
requires disabling a key before deletion:

```bash
ecctl sbx api-key update "$API_KEY_ID" --status inactive --region cn-hangzhou
ecctl sbx api-key delete "$API_KEY_ID" --region cn-hangzhou
ecctl sbx team delete "$TEAM_ID" --timeout 300s --region cn-hangzhou
```

## Capability Differences and Sources

Status words: documented = stated by the official source; rejected = the CLI
refuses locally before any request; unverified = not confirmed by official
documentation or by a live run in this delivery.

| Capability | Container Edition (ACS) | Speed Edition (FC) |
| --- | --- | --- |
| Sandbox create/get/list/delete, timeout update | Documented [2] | Documented [3] |
| Pause / resume | Documented (`beta_pause`), depends on cluster capability [2] | Generation 1 allowlist; generation 2 default [3] |
| Snapshot and restore | Depends on the checkpoint driver; not in the official table; dated trial observations [2][9] | Allowlist plus generation 2 only; 7-day retention [3][4] |
| `refresh` / `fork` | Rejected [5] | `refresh` succeeded. The direct `fork` route returned HTTP 404 on both endpoints for the same running sandbox. Snapshot and restore succeeded. |
| `logs` | Rejected [5] | The API returned an array. Log collection uses Extensions [3]. |
| `metrics` | Rejected [5] | Legacy E2B metrics endpoint documented at 1-minute granularity; the newer Metrics API is unsupported [3][6] |
| `update --network` | Rejected [5] | Documented as compatible; not live-verified [3] |
| `create --network`, `create --volume-mount` | Rejected [5] | Volume API not compatible; create-time network parameters unverified [3] |
| Template list/get | Documented [2] | Documented [3] |
| Template create/build | Rejected; base templates are SandboxSet resources [2][5] | Documented image build; `--openapi` exposes generation and FC extensions [3][7] |
| Template update/publish/unpublish/build-status/build-logs/tag operations | Rejected [5] | All passed with a temporary Team and a regional runtime image. |
| Team, API key, quota, volume, template-cache management | sandbox-manager HTTP APIs, not the `sbx` native subresources [8] | Native Sandbox OpenAPI via `sbx team/api-key/quota/volume/template-cache` and `--openapi` [3][10] |
| `exec`, files, code interpreter | No CLI commands; E2B SDK [2] | No CLI commands; E2B SDK [3] |

Sources, read on 2026-12-02:

1. [Agent Sandbox product overview](https://help.aliyun.com/zh/agent-sandbox/product-overview/agent-sandbox-overview)
2. [ACS: connect with the E2B SDK](https://help.aliyun.com/zh/cs/user-guide/connect-to-agent-sandbox-using-the-e2b-sdk)
3. [FC: E2B compatibility explanation](https://help.aliyun.com/zh/functioncompute/e2b-compatibility-explanation)
4. [FC: snapshots (invite-only)](https://help.aliyun.com/zh/functioncompute/snapshots)
5. [`pkg/e2bapi/capabilities.go` on main](https://github.com/aliyun/elastic-compute-control-cli/blob/main/pkg/e2bapi/capabilities.go)
6. [FC: use the cloud sandbox via the CLI](https://help.aliyun.com/zh/functioncompute/using-the-cloud-sandbox-via-the-cli)
7. [FC: build a custom image template](https://help.aliyun.com/zh/functioncompute/build-a-custom-image-template)
8. [ACS: manage API keys and teams](https://help.aliyun.com/zh/agent-sandbox/manage-api-keys-and-teams)
9. [Sandbox trial guide (Chinese, dated observations)](https://github.com/aliyun/elastic-compute-control-cli/blob/main/docs/sandbox-guide.zh-CN.md)
10. [FC: create a team](https://help.aliyun.com/zh/functioncompute/create-team) and [create an API key](https://help.aliyun.com/zh/functioncompute/create-api-key)
