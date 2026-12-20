# 0003: Approved third-party dependencies

Status: Accepted (2026-12-21).

## Context
Agents working in parallel tend to pick different libraries for the same job. Clean architecture also forbids third-party code in `core`.

## Decision

| Package | Allowed in | Purpose |
|---|---|---|
| `github.com/spf13/cobra` | `apps/devkit` | CLI commands and generated CLI docs |
| `github.com/modelcontextprotocol/go-sdk` | `apps/devkit` | MCP server, stdio + streamable HTTP |
| `github.com/miekg/dns` | `infra` | DNS server module (P4) |
| `github.com/fclairamb/ftpserverlib` | `infra` | ftp-srv module (P5) |

Everything else uses the standard library. That includes HTTP, JSON, x509/TLS, tar/gzip, and processes. xz-compressed archives, such as static nginx, are extracted with the system `tar`.

## Consequences
- Adding a package needs a new ADR that supersedes this one and the user's approval.
- `core` and `modules` stay dependency-free.
