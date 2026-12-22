# Architecture decision records

ADRs are numbered and immutable. To change a decision, add a new ADR that supersedes the old one, and mark the old one `Superseded by NNNN`.

Template: **Context** (why the decision was needed), **Decision** (what was chosen), **Consequences** (costs and rules that follow).

| ADR | Title | Status |
|---|---|---|
| [0001](0001-clean-architecture-multi-module.md) | Clean architecture, enforced by separate Go modules | Superseded by 0006 |
| [0002](0002-coexist-with-flyenv.md) | Coexist with FlyEnv: own state, read-only reuse | Accepted |
| [0003](0003-dependencies.md) | Approved third-party dependencies | Accepted |
| [0004](0004-default-ports.md) | Default ports and privileged ports | Accepted |
| [0005](0005-no-helper-daemon.md) | No privileged helper daemon; sudo on demand | Accepted |
| [0006](0006-workspace-import-check.md) | Check layer imports in the Go workspace | Accepted |
| [0007](0007-secret-store.md) | Keep API tokens in the Keychain, never in config | Accepted |
| [0008](0008-ftp-dependencies.md) | Dependencies for the FTP modules | Accepted |
| [0009](0009-root-services.md) | Services that must run as root | Accepted |
| [0010](0010-mcp-server.md) | MCP server transport and security | Accepted |
| [0011](0011-install-target.md) | Install target | Accepted |
| [0012](0012-flyenv-data-import.md) | Import FlyEnv database data on request | Accepted |
| [0013](0013-module-install.md) | Install module binaries | Accepted |
| [0014](0014-envkit-name.md) | Rename the Go project to envkit | Accepted |
| [0015](0015-dev-workflow.md) | First-party Vite and Go development workflow | Accepted, routing extended by 0016 and 0018, hostname restriction superseded by 0019 |
| [0016](0016-dev-backend-paths.md) | Configurable backend paths for development sites | Accepted |
| [0017](0017-workspace-migration.md) | Explicit workspace export and import | Accepted |
| [0018](0018-proxy-routes.md) | Shared reverse proxy routes | Accepted |
| [0019](0019-development-hostnames.md) | User-selected development hostnames | Accepted |
| [0020](0020-site-startup.md) | Start the stack from the site | Accepted |
