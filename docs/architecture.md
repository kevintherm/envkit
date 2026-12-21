# Architecture

devkit uses clean architecture inside a Go-workspace monorepo. Each layer is its own Go module. [ADR 0006](decisions/0006-workspace-import-check.md) records how the workspace checks the import rule.

## Layers

```
            ┌───────────────────────────────┐
            │ apps/devkit (composition root)│  cobra CLI, MCP server, wiring
            └──────┬─────────────┬──────────┘
                   │             │
        ┌──────────▼───┐   ┌─────▼────────┐
        │   modules    │   │    infra     │  adapters: processes, fs, network
        └──────┬───────┘   └─────┬────────┘
               │                 │
            ┌──▼─────────────────▼──┐
            │         core          │  domain + use cases + boundary interfaces
            └───────────────────────┘
```

| Go module | Path | May import | Must not import |
|---|---|---|---|
| `core` | `core/` | stdlib only (no `os/exec`, `net`, `os` file I/O) | anything else in the repo, any third-party package |
| `infra` | `infra/` | `core`, stdlib, approved deps | `modules`, `apps` |
| `modules` | `modules/` | `core`, stdlib, `embed` | `infra`, `apps` |
| `apps/devkit` | `apps/devkit/` | everything | — |

`modules` deliberately can't see `infra`. A service module describes **what** to run: binaries, args, generated config, readiness check, stop signal. It receives capabilities, such as a process runner and a file writer, through `core/boundary` interfaces. That keeps every module unit-testable with fakes and unable to bypass the safety rules in `infra`.

## core

- `core/domain`: plain types with no behaviour that needs I/O. Examples: `Version` (parse, compare, `MajorMinor`), `Install` (module, version, root, source, bins), `InstanceID`, `Site`, `Group`, `PortSpec`, `Status`, `Outcome` (`ok|failed|skipped|unknown`).
- [core/boundary](../core/boundary) contains adapter interfaces. Add the remaining interfaces with the features that first consume them. A `Provisioner` prepares remote state before a service's plan, as the [tunnel use case](../core/usecase/tunnel_provision.go) does, and its environment reaches the process only through `ServiceInput.Env`.
  - Called by use cases, implemented by `infra`: `ProcessRunner`, `PortProbe`, `FileStore`, `ConfigRepo`, `HostsFile`, `CertAuthority`, `Catalog` (online versions), `ArchiveInstaller`, `BrewInstaller`, `Privileged` (sudo), `Commands` (external CLIs such as podman).
  - Implemented by `modules`, looked up through a `Registry`: `Module`, `Service`, `Runtime`, `Tool`, `VhostRenderer`.
- `core/usecase`: one file per use case, each a struct whose dependencies are boundary interfaces: `StartService`, `StopService`, `Status`, `InstallVersion`, `UseVersion`, `AddSite`, `ImportFlyEnvSites`, `SyncHosts`, `GroupUp`, `GroupDown`, `Doctor`. Use cases own the policy: port checks before start, batch outcome reporting, ownership checks before stop. Adapters own only the mechanism.

## modules

`modules/<name>/` holds one package per selected module. A typical file split, each file ≤ 200 lines:

```
modules/nginx/
  module.go        Register(), metadata (name, kind, phase)
  discover.go      binary layout inside an install root
  defaults.go      default ports, stop signal (single source of truth for these values)
  render.go        main config rendering
  vhost.go         VhostRenderer for sites
  templates/       embed.FS templates (*.tmpl)
  *_test.go        golden-file tests against testdata/
```

Modules register into a `core/boundary.Registry` that `apps/devkit` builds explicitly, in `apps/devkit/internal/wire`. There's no `init()` magic and no package-level state.

## infra

There is one package per adapter. Examples:
- `infra/paths`: the layout of `DEVKIT_HOME` and the FlyEnv root.
- `infra/proc`: detached start, pid files, ownership check, signal + wait + kill.
- `infra/discover`: scans the Homebrew Cellar, FlyEnv's `app/` and `env/` dirs (read-only) and `$DEVKIT_HOME/app`.
- `infra/online`: the one-env and Node.js catalogs, digest resolution, and archive installation. `infra/brew` delegates formula installation to Homebrew.
- Also: `infra/config` (atomic JSON), `infra/hosts`, `infra/ca` (crypto/x509), `infra/sudo`, `infra/portprobe`.

## apps/devkit

- `cmd/devkit/main.go` stays tiny: it calls `wire.Build()` and runs the root command.
- `internal/wire` is the composition root. It constructs the infra adapters, registers the modules, and builds the use cases.
- `internal/cli` holds the cobra commands. Each command parses flags, calls exactly one use case and formats the result as a table or as `--json`.
- `internal/mcp` is the MCP server. It's a second delivery adapter over **the same use cases**, and never shells out to the CLI.

## Process model for services

This is the mechanism, implemented in `infra/proc`. The parameters are supplied by each module.
1. The use case checks the ports. If they're free, the module renders its config files into `$DEVKIT_HOME/server/<module>/` through `FileStore`.
2. `ProcessRunner` starts the binary in **foreground mode**, detached (`Setsid`). Its stdout and stderr go to `$DEVKIT_HOME/logs/<instance>.log`, and its PID goes to `$DEVKIT_HOME/run/<instance>.pid`.
3. The readiness check (TCP or unix-socket dial) must pass before its timeout. If it doesn't, the use case reports the last 20 log lines.
4. Stop: verify ownership (hard rule 4), send the module's stop signal, wait up to 10 s, then `KILL`, then re-check before removing the pid file.
5. Services that must run as root are the exception to step 2: they start through sudo and daemonize themselves ([ADR 0009](decisions/0009-root-services.md)).

Instance IDs: `<module>` for single-instance services. PHP-FPM uses `php-<major.minor>`, because several FPM versions can run side by side. Database data dirs are keyed by `<major.minor>`, or by the major version for services whose second number is a patch release (PostgreSQL), so patch upgrades keep their data.
