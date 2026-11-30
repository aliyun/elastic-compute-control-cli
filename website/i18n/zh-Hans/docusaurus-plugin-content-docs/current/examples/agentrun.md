---
generated: true
generated_by: "website/scripts/gen-examples.mjs"
generated_command: "make build && npm --prefix website run gen:examples"
title: agentrun 示例
sidebar_label: AGENTRUN
description: "管理 AgentRun 沙箱模板和隔离沙箱实例。"
---

# agentrun 示例

管理 AgentRun 沙箱模板和隔离沙箱实例。

以下命令与公共面 `ecctl examples <topic>` 的输出逐字一致。参数与行为见[资源参考](../reference/products.md)。

产品级示例，来自 `ecctl examples agentrun`：

```bash
ecctl agentrun template list
ecctl agentrun sandbox list
ecctl agentrun sandbox create --template-name <template-name>
```

## agentrun sandbox

管理隔离的 AgentRun 沙箱实例。

```bash
ecctl agentrun sandbox list
ecctl agentrun sandbox get <sandbox-id>
ecctl agentrun sandbox create --template-name <template-name>
```

## agentrun template

管理 AgentRun 沙箱模板及其 MCP 服务。

```bash
ecctl agentrun template list
ecctl agentrun template get <template-name>
ecctl agentrun template create --name code-template --template-type CodeInterpreter --cpu 2 --memory 4096 --network-configuration @network.json
ecctl agentrun template enable <template-name> --transport streamable-http --enabled-tools '["execute_code"]'
```
