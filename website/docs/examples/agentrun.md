---
generated: true
generated_by: "website/scripts/gen-examples.mjs"
generated_command: "make build && npm --prefix website run gen:examples"
title: agentrun examples
sidebar_label: AGENTRUN
description: "Manage AgentRun sandbox templates and isolated sandbox instances."
---

# agentrun examples

Manage AgentRun sandbox templates and isolated sandbox instances.

Every command below matches the public-surface output of `ecctl examples <topic>` verbatim. See the [resource reference](../reference/products.md) for parameters and behavior.

Product examples from `ecctl examples agentrun`:

```bash
ecctl agentrun template list
ecctl agentrun sandbox list
ecctl agentrun sandbox create --template-name <template-name>
```

## agentrun sandbox

Manage isolated AgentRun sandbox instances.

```bash
ecctl agentrun sandbox list
ecctl agentrun sandbox get <sandbox-id>
ecctl agentrun sandbox create --template-name <template-name>
```

## agentrun template

Manage AgentRun sandbox templates and their MCP service.

```bash
ecctl agentrun template list
ecctl agentrun template get <template-name>
ecctl agentrun template create --name code-template --template-type CodeInterpreter --cpu 2 --memory 4096 --network-configuration @network.json
ecctl agentrun template enable <template-name> --transport streamable-http --enabled-tools '["execute_code"]'
```
