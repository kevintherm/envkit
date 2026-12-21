# FlyEnv MCP server

Sources (2026-12-21): `legacy:src/main/core/MCPServer.ts`, `MCPTools.ts`, `MCPConfigManager.ts`, `MCPBridgeManager.ts` and `mcpToolMetadata.ts`.

## Transport and configuration

- Uses the Streamable HTTP transport (`@modelcontextprotocol/sdk`), bound to `127.0.0.1` only.
- A stdio bridge script (`flyenv-mcp-stdio.mjs`) is copied into the user-data dir so that stdio-only clients can connect.
- Config covers transport, port, an access token, a tool whitelist and an approval policy. It's stored separately from the main app config.

## Tool surface

| Area | Operations |
|---|---|
| Services | list services, service status, list service versions, list online versions, install, start, stop, stop all of a type, restart |
| Sites | list, create, update, delete, resolve site runtime, resolve site URLs |
| Files | list log files, list config files, managed file map |
| Connections | database connection info, service exec info (binary paths, env) |

- `MCPConfigManager.ts`: HTTP defaults to `127.0.0.1:7682`, with a bearer token generated on first start and stored in FlyEnv's settings.

## For envkit

- `apps/envkit/internal/mcp` maps each tool to the same `core/usecase` that the CLI calls, and returns the same JSON as `--json`. The tool list is in [tools_read.go](../../apps/envkit/internal/mcp/tools_read.go) and [tools_write.go](../../apps/envkit/internal/mcp/tools_write.go).
- Both transports come from the Go binary, so no bridge script is needed. Security choices are in [ADR 0010](../decisions/0010-mcp-server.md).
- Expose only the in-scope modules ([scope.md](../scope.md)).
