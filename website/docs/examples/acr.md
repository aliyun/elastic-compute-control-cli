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

## acr repository

Manage image repositories in an ACR Enterprise Edition instance

```bash
ecctl acr repository list --instance <cri-id>
ecctl acr repository get <crr-id> --instance <cri-id>
ecctl acr repository create --instance <cri-id> --namespace <ns> --name <repo> --repo-type PRIVATE --summary <text>
ecctl acr repository update <crr-id> --instance <cri-id> --repo-type PUBLIC --summary <text>
```

## acr instance rule

Manage ACR Enterprise Edition instance rules (scan, delivery chain, artifact subscription, artifact lifecycle, and image sync) selected by --rule-type

```bash
ecctl acr instance rule list --instance <cri-id> --rule-type scan
ecctl acr instance rule get <rule-id> --instance <cri-id> --rule-type scan
ecctl acr instance rule create --instance <cri-id> --rule-type scan --rule-name <name> --scan-scope INSTANCE --trigger-type MANUAL --repo-tag-filter-pattern '.*'
ecctl acr instance rule delete <rule-id> --instance <cri-id> --rule-type sync
```
