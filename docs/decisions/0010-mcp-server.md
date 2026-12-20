# 0010: MCP server transport and security

Status: Accepted (2026-12-21).

## Context
FlyEnv's MCP server listens on `127.0.0.1:7682` with a bearer token kept in its settings file, plus a Node bridge for stdio clients. devkit must not collide with it (hard rule 3), must keep secrets out of config (ADR 0007), and can't let an MCP call block on a sudo prompt.

## Decision
- `devkit mcp serve` speaks stdio by default. `--http` serves the streamable HTTP transport on `127.0.0.1:7692` (`--addr` changes it, loopback only), and the SDK's localhost protection stays on.
- HTTP needs `Authorization: Bearer <token>`. `devkit mcp token` creates the token in the secret store (ADR 0007) and prints it; `--rotate` replaces it.
- Tools return the `--json` output of the matching command as text content, with no output schema, so any client can read them. Read tools carry `readOnlyHint`; stop, restart, removal and down tools carry `destructiveHint`, so clients can ask before running them.
- Removing Podman machines, containers or images, creating machines, managing FTP users, the tunnel token and CA trust stay CLI-only.
- MCP requests run with `sudo.NonInteractive`. A privileged step never prompts: it fails, naming the reason and pointing to the CLI.

## Consequences
- pure-ftpd can't be started over MCP unless devkit itself runs as root.
- A client that needs a removal asks the user to run the CLI command.
