# 0001: Clean architecture, enforced by separate Go modules

Status: Superseded by [ADR 0006](0006-workspace-import-check.md).

## Context
FlyEnv's TS code mixed UI state, IPC, process control and policy, which led to long files and hard-to-test lifecycles. The user asked for clean architecture in a monorepo with files of at most 200 lines. Inside a single Go module, layering is only a convention, and agents violate conventions under time pressure.

## Decision
- One repo, one Go workspace (`go.work`), four Go modules: `core`, `infra`, `modules`, `apps/devkit`.
- Dependencies point inward. `core` imports nothing from the repo and no third-party code. `infra` and `modules` import only `core`, and they don't import each other. `apps/devkit` is the only composition root.
- Modules get their capabilities through `core/boundary` interfaces, which `apps/devkit/internal/wire` injects.

## Consequences
- An import that breaks the layering fails to compile, because the module's `go.mod` doesn't require the forbidden module.
- `go.work` is required for local builds. A release build uses `go build` from the workspace root.
- Interfaces add some ceremony, but they make every module testable with fakes and keep the safety policy (port checks, ownership checks) in one place: `core/usecase`.
- Adding a new delivery mechanism, such as a TUI, means adding a new app. The core stays untouched.
