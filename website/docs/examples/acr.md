---
generated: true
generated_by: "website/scripts/gen-examples.mjs"
generated_command: "make build && npm --prefix website run gen:examples"
title: acr examples
sidebar_label: ACR
description: "Manage Container Registry enterprise edition resources"
---

# acr examples

Manage Container Registry enterprise edition resources

Every command below matches the public-surface output of `ecctl examples <topic>` verbatim. See the [resource reference](../reference/products.md) for parameters and behavior.

Product examples from `ecctl examples acr`:

```bash
ecctl acr instance list
ecctl acr instance get <cri-id>
ecctl acr repository list --instance <cri-id>
ecctl acr repository create --instance <cri-id> --namespace <ns> --name <repo> --repo-type PRIVATE --summary <text>
```

## acr repository artifact-build-rule

Manage repository-level accelerated image build rules in an ACR Enterprise Edition instance

```bash
ecctl acr repository artifact-build-rule create --instance <cri-id> --repository <crr-id>
ecctl acr repository artifact-build-rule create --instance <cri-id> --repository <crr-id> --parameters '{"image_index_only":false,"priority":3}'
ecctl acr repository artifact-build-rule get <crabr-id> --instance <cri-id> --repository <crr-id>
```

## acr artifact-build-task

Query details and build logs of accelerated artifact build tasks (ArtifactBuildTask) in an ACR Enterprise Edition instance and cancel a task; distinct from accelerated image build rules (BuildRuleId) and repository source build records (BuildRecordId)

```bash
ecctl acr artifact-build-task get <build-task-id> --instance <cri-id>
ecctl acr artifact-build-task logs <build-task-id> --instance <cri-id> --page 1 --limit 100
ecctl acr artifact-build-task cancel <build-task-id> --instance <cri-id>
ecctl acr artifact-build-task cancel <build-task-id> --instance <cri-id> --no-wait
```

## acr artifact-subscription-task

Trigger and track artifact subscription tasks of an ACR Enterprise Edition instance

```bash
ecctl acr artifact-subscription-task create --instance <cri-id> --rule <crasr-id>
ecctl acr artifact-subscription-task get <crast-id> --instance <cri-id>
ecctl acr artifact-subscription-task get <crast-id> --instance <cri-id> --with-results
ecctl acr artifact-subscription-task list --instance <cri-id>
```

## acr repository build-record

Manage image build executions (build records) of a repository in an ACR Enterprise Edition instance

```bash
ecctl acr repository build-record create --instance <cri-id> --repository <crr-id> --rule <crbr-id>
ecctl acr repository build-record get <build-record-id> --instance <cri-id> --with-status --repository <crr-id>
ecctl acr repository build-record list --instance <cri-id> --repository <crr-id> --page 1 --limit 100
ecctl acr repository build-record logs <build-record-id> --instance <cri-id> --offset 0
```

## acr chart

Manage Helm Chart namespaces and repositories in an ACR Enterprise Edition instance

```bash
ecctl acr chart list --chart-type namespace --instance <cri-id>
ecctl acr chart get <name> --chart-type namespace --instance <cri-id>
ecctl acr chart create --chart-type repository --instance <cri-id> --namespace <ns> --name <repo>
ecctl acr chart delete <name> --chart-type namespace --instance <cri-id>
```

## acr instance custom-domain

Manage custom access domains and SSL certificate bindings for an ACR Enterprise Edition instance

```bash
ecctl acr instance custom-domain create <domain> --instance <cri-id> --module Registry --cert-id <cert-id>
ecctl acr instance custom-domain get <domain> --instance <cri-id> --module Registry
ecctl acr instance custom-domain update <domain> --instance <cri-id> --module Registry --cert-id <cert-id>
ecctl acr instance custom-domain delete <domain> --instance <cri-id> --module Registry
```

## acr instance endpoint

Manage network access endpoints (internet / VPC) of an ACR Enterprise Edition instance

```bash
ecctl acr instance endpoint list --instance <cri-id>
ecctl acr instance endpoint get internet --instance <cri-id>
ecctl acr instance endpoint update internet --instance <cri-id> --acl-entry +192.0.2.0/24
ecctl acr instance endpoint enable --instance <cri-id> --module Chart
```

## acr event-rule

Manage event center notification rules of an ACR Enterprise Edition instance by instance and RuleId (list rule summaries, derived get, update event type/scope/channel/config, delete, and attach event history)

```bash
ecctl acr event-rule list --instance <cri-id>
ecctl acr event-rule get <crecr-id> --instance <cri-id>
ecctl acr event-rule update <crecr-id> --instance <cri-id> --event-type cr:Artifact:BuildCompleted --event-scope INSTANCE
ecctl acr event-rule delete <crecr-id> --instance <cri-id>
```

## acr instance

Query Container Registry enterprise edition instances

```bash
ecctl acr instance list
ecctl acr instance list --filter status=RUNNING
ecctl acr instance get <cri-id>
```

## acr namespace

Manage Container Registry enterprise edition namespaces

```bash
ecctl acr namespace list --instance <cri-id>
ecctl acr namespace get <namespace-name> --instance <cri-id>
ecctl acr namespace create --instance <cri-id> --name <namespace-name>
ecctl acr namespace delete <namespace-name> --instance <cri-id>
```

## acr instance privatelink-endpoint

Manage PrivateLink endpoint connections that access an ACR Enterprise Edition instance through a private endpoint service

```bash
ecctl acr instance privatelink-endpoint create --instance <cri-id> --service <creps-id> --vpc <vpc-id> --sg <sg-id> --zone zone-id=<zone-id>,vswitch=<vsw-id>
ecctl acr instance privatelink-endpoint get <crep-id> --instance <cri-id> --service <creps-id>
ecctl acr instance privatelink-endpoint list --instance <cri-id> --filter service=<creps-id>
ecctl acr instance privatelink-endpoint delete <crep-id> --instance <cri-id> --service <creps-id>
```

## acr instance privatelink-endpoint-service

Manage PrivateLink endpoint services of Container Registry enterprise edition instances

```bash
ecctl acr instance privatelink-endpoint-service list --instance <cri-id>
ecctl acr instance privatelink-endpoint-service get <service-id> --instance <cri-id>
ecctl acr instance privatelink-endpoint-service create --instance <cri-id>
ecctl acr instance privatelink-endpoint-service delete <service-id> --instance <cri-id>
```

## acr repository release

Manage Helm Chart releases (versions) in a Chart repository of an ACR Enterprise Edition instance

```bash
ecctl acr repository release list --instance <cri-id> --namespace <ns> --repository <repo>
ecctl acr repository release list --instance <cri-id> --namespace <ns> --repository <repo> --filter chart=<name> --page 2 --limit 30
ecctl acr repository release delete <version> --instance <cri-id> --namespace <ns> --repository <repo> --chart <chart-name>
ecctl acr repository release delete <version> --instance <cri-id> --namespace <ns> --repository <repo> --chart <chart-name> --force
```

## acr repository

Manage image repositories in an ACR Enterprise Edition instance

```bash
ecctl acr repository list --instance <cri-id>
ecctl acr repository get <crr-id> --instance <cri-id>
ecctl acr repository create --instance <cri-id> --namespace <ns> --name <repo> --repo-type PRIVATE --summary <text>
ecctl acr repository update <crr-id> --instance <cri-id> --repo-type PUBLIC --summary <text>
```

## acr rule

Manage ACR Enterprise Edition rules (repository build and webhook trigger; instance scan, delivery chain, artifact subscription, artifact lifecycle, image sync, and storage domain routing) selected by --rule-type

```bash
ecctl acr rule list --rule-type build --instance <cri-id> --repository <crr-id>
ecctl acr rule get <crscnr-id> --rule-type scan --instance <cri-id>
ecctl acr rule create --rule-type trigger --instance <cri-id> --repository <crr-id> --trigger-name <name> --trigger-url <webhook-url> --trigger-type ALL
ecctl acr rule delete <cralr-id> --rule-type lifecycle --instance <cri-id>
```

## acr sync-task

Manage ACR Enterprise Edition image synchronization task execution records (manual or rule-triggered create, get, list, cancel)

```bash
ecctl acr sync-task create --instance <cri-id> --repository <crr-id> --tag <tag> --target-region <region> --target-instance <cri-id> --target-namespace <ns> --target-repo <repo> --target-tag <tag>
ecctl acr sync-task create --instance <cri-id> --repository <crr-id> --tag <tag> --rule <crsr-id>
ecctl acr sync-task list --instance <cri-id> --filter namespace=<ns> --page 1 --limit 100
ecctl acr sync-task cancel <rst-id> --instance <cri-id>
```
