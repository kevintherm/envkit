---
title: Automation and MCP
description: Read service state as JSON or connect an MCP client to envkit.
permalink: /automation/
---

## Shell scripts

```sh
envkit status --json
envkit versions node --json
envkit site list --json
```

Use `envkit <command> --help` to check the flags and usage for your installed build. A lifecycle command reports the outcome per service when asked to handle several targets.

## MCP over stdio

Configure your MCP client to run `envkit mcp serve`. An absolute binary path is useful when the client launches with a different PATH:

```json
{
  "command": "/absolute/path/to/.local/bin/envkit",
  "args": ["mcp", "serve"]
}
```

Use `command -v envkit` in your terminal to find that path. The shape of the enclosing MCP configuration depends on your client.

## MCP over local HTTP

```sh
envkit mcp token
envkit mcp serve --http
```

Set the client's streamable HTTP URL to `http://127.0.0.1:7692/` and send the token in the `Authorization: Bearer` header. Keep the token private. The server listens on loopback and prompts for no administrator credentials. Run operations that need an interactive administrator prompt in your terminal. See [the MCP decision](https://github.com/kevintherm/envkit/blob/main/docs/decisions/0010-mcp-server.md) for supported operations and transport details.
