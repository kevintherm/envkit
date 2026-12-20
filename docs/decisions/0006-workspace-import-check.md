# 0006: Check layer imports in the Go workspace

Status: Accepted (2026-12-21). Supersedes [ADR 0001](0001-clean-architecture-multi-module.md).

## Context

The workspace puts all four modules in the build list, so an import between workspace modules can compile without a corresponding requirement in the importing module's `go.mod`.

## Decision

Keep the four-module layout and check imports with [scripts/check-deps.sh](../../scripts/check-deps.sh). The allowed directions are defined in [architecture.md](../architecture.md#layers).
