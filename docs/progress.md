# Progress

This is the only place where status is tracked. Statuses are `todo`, `doing`, `done` and `blocked`. Add a dated note whenever a status changes.

## P0: core

| Item | Status | Notes |
|---|---|---|
| Branch `go-rewrite`; old TS/Electron tree removed, LICENSE kept | done | 2026-12-21, uncommitted |
| Go workspace: `core`, `infra`, `modules`, `apps/envkit` | done | 2026-12-21 |
| Docs structure + `scripts/check-lines.sh` | done | 2026-12-21 |
| `infra/paths` | done | 2026-12-21, FlyEnv overlap and symlink tests |
| `core/domain` | done | 2026-12-21, version ordering and foundation types |
| `core/boundary` interfaces | done | 2026-12-21, P0 adapters and registry |
| `infra/config` | done | 2026-12-21, atomic updates preserve unknown fields |
| `infra/proc` + `infra/portprobe` | done | 2026-12-21, detached lifecycle and occupied-port integration tests passed on macOS |
| `infra/discover` | done | 2026-12-21, verified against fixtures and local P1 installs |
| `infra/online` | done | 2026-12-21, one-env catalog tested with a local HTTP fixture and a live nginx query |
| `apps/envkit` wire + CLI skeleton | done | 2026-12-21, status verified with a scratch home against local P1 installs |
| `scripts/smoke.sh` | done | 2026-12-21, P0 CLI smoke passed. |

## P1: current stack

| Item | Status | Notes |
|---|---|---|
| nginx | done | 2026-12-21, HTTP and HTTPS served from scratch configuration. Static asset media types and socket readiness verified with a local PHP site. |
| php (CLI + FPM) | done | 2026-12-21, CLI selection and parallel PHP 8.3/8.5 FPM verified |
| mysql | done | 2026-12-21, initialized and verified healthy on an alternate port |
| postgresql | done | 2026-12-21, initialized, queried through its own socket, and restarted |
| redis | done | 2026-12-21, answered PING on an alternate port |
| sites + FlyEnv import | done | 2026-12-21, served PHP through nginx and imported insight.test into scratch state |
| hosts | done | 2026-12-21, atomic replacement and shared loopback addresses verified against fixtures. |
| CA / SSL | done | 2026-12-21, verified nginx HTTPS against the generated CA. System keychain trust skipped to preserve the machine configuration. |
| startup groups | done | 2026-12-21, scratch stack brought up and stopped. Regression tests verify fail-fast startup and resuming a partially running group. |

The macOS stack passed [the P1 smoke test](../scripts/smoke.sh). The prototype enables automatic CA trust on macOS and supports unprivileged listener ports.

## P2: additional web servers

| Item | Status | Notes |
|---|---|---|
| Apache | done | 2026-12-21, system Apache served PHP over HTTP and HTTPS in scratch state |
| Caddy | done | 2026-12-21, verified PHP-FPM and HTTPS with a scratch release binary |
| FrankenPHP | done | 2026-12-21, verified embedded PHP and HTTPS with a scratch release binary |
| HTTP Serve | done | 2026-12-21, verified a configured static root, occupied-port handling, and lifecycle through the Go CLI |

The [P2 smoke test](../scripts/smoke.sh) exercised all four servers on macOS. Linux cross-build passed.

## P3: runtimes and RoadRunner

| Item | Status | Notes |
|---|---|---|
| Node.js | done | 2026-12-21, selected the local toolchain and verified the upstream version index |
| Go | done | 2026-12-21, verified the selected Go executable and its toolchain root |
| Java | done | 2026-12-21, verified JDK discovery and switched to the other installed JDK in the smoke test |
| Rust | done | 2026-12-21, verified rustup toolchain discovery and selection |
| Swoole CLI | done | 2026-12-21, selected and ran a verified release staged in scratch space |
| RoadRunner | done | 2026-12-21, served a static project on an alternate port and verified status and shutdown. The HTTP worker profile passed config tests. End-to-end worker testing was skipped because the scratch fixture has no PHP worker dependencies. |

The [P3 smoke test](../scripts/smoke.sh) exercised all six modules on macOS.

## P4: networking

| Item | Status | Notes |
|---|---|---|
| mkcert | done | 2026-12-21, `site add --tls --ca mkcert` issued a verified pair with a scratch `CAROOT`, and nginx served it over HTTPS for an alias. `mkcert -install` (system trust) was not run. |
| DNS server | done | 2026-12-21, native resolver answered site names, a wildcard from `records.hosts`, and a forwarded public name on an alternate port |
| Numa | done | 2026-12-21, a verified 0.25.4 release staged in scratch space answered a site zone and its health API on alternate ports |
| cloudflared | done | 2026-12-21, discovered the Homebrew install and exported its environment |
| Cloudflare Tunnel | done | 2026-12-21, provisioning tested against a fake Cloudflare API, including the DNS overwrite guard. cloudflared ran with an unregistered tunnel, readiness failed on `/ready`, and the process was stopped with no token in logs or config. A real tunnel was not started because it needs the user's Cloudflare account. |

The [P4 smoke test](../scripts/smoke.sh) runs both P4 integration tests on macOS.

## P5: mail, FTP and storage

| Item | Status | Notes |
|---|---|---|
| mailpit | done | 2026-12-21, Mailpit 1.35.1 staged in scratch space stored a message sent with SMTP AUTH and listed it through the UI API |
| ftp-srv | done | 2026-12-21, native server: an upload succeeded and a wrong password was refused, through `curl` and a unit test that also covers symlink and `..` escapes |
| pure-ftpd | done, sudo path unverified | 2026-12-21, generated config, passwd and PureDB checked against Pure-FTPd 1.0.54 without root (see [findings](findings/storage.md)). The sudo start, upload and stop wait for the user ([questions](questions.md)). |
| minio | done | 2026-12-21, the catalog build answered its health check on alternate ports |
| rustfs | done | 2026-12-21, RustFS 1.1.0 answered its health check on alternate ports |

The [P5 smoke test](../scripts/smoke.sh) covers all five modules and skips pure-ftpd unless sudo credentials are cached.

## P6

| Item | Status | Notes |
|---|---|---|
| podman | done | 2026-12-21, the podman 6.2.1 remote client in scratch space listed machines with a scratch `HOME`, and its connection error passed through. Machine, container and image commands against a running VM were tested with a fake podman only, because no machine was created. |
| MCP server | done | 2026-12-21, an SDK client over stdio added a site, started and stopped redis, and saw a sudo-only start fail without prompting. Over HTTP, a request without the token got 401 and a client with it listed the tools. |

The [P6 smoke test](../scripts/smoke.sh) runs both items.

## Migration

| Item | Status | Notes |
|---|---|---|
| FlyEnv database import | done | 2026-12-21, MySQL 26.10 and PostgreSQL 16 data built in a fake FlyEnv tree were imported, started, and accepted their original credentials. The real FlyEnv MySQL data was listed but not copied. ([ADR 0012](decisions/0012-flyenv-data-import.md)) |

## Release

| Item | Status | Notes |
|---|---|---|
| Install the prototype beside FlyEnv | done | 2026-12-21, the user accepted and installed the prototype ([ADR 0011](decisions/0011-install-target.md)) |
| Install module binaries | done | 2026-12-21, published Node.js and nginx binaries installed into scratch envkit state. The catalog pass also installed Caddy, FrankenPHP, Go, Swoole CLI, RoadRunner, Numa, Cloudflared, Mailpit, MinIO and RustFS. PHP, MySQL, Java and mkcert used explicit checksums. The real Homebrew test reused Redis. A fresh formula install ran against a temporary Cellar fixture to avoid changing the shared prefix. See [ADR 0013](decisions/0013-module-install.md) and the [catalog findings](findings/online-catalog.md). |
| Promote the Go rewrite to the default branch | done | 2026-12-21, `main` carries the Go rewrite and `legacy` preserves the FlyEnv TypeScript tree. |
| Rename the Go project to envkit | done | 2026-12-21, renamed the CLI and Go workspace paths. Existing state remains readable under [ADR 0014](decisions/0014-envkit-name.md). The integration suite passed with skips for optional modules whose executables were unavailable. |
| Vite and Go development workflow | done | 2026-12-21, in a scratch home on alternate ports, a Vite 8 React app and a Go backend served through nginx HTTPS. `/api` reached Go, the HMR WebSocket upgraded, and edits rebuilt Go. A failed build kept the last backend serving. Interrupt and `SIGKILL` both left no child processes. ([ADR 0015](decisions/0015-dev-workflow.md)) |
| Development site backend paths | done | 2026-12-21, on the user's Vite and Go project, `/storage` and `/storage-upload` reached Go and look-alike paths stayed with Vite. A 2.5 MB upload passed nginx without a 413. ([ADR 0016](decisions/0016-dev-backend-paths.md)) |
| Portless HTTPS redirect for development sites | done | 2026-12-22, verified in a scratch Fedora home on alternate ports. On the live test site, the bare hostname redirected and Helium opened the app with a trusted certificate. |
| Publish user guides | done | GitHub Pages builds the guides in [docs/](index.md) from `main`. |

The install verification used scratch homes. The race integration suite skipped modules without binaries at discovery time. Podman had no installed client and Pure-FTPd required cached sudo credentials. A second pass used catalog-installed binaries for the remaining smoke tests.

## FlyEnv workflow coverage

| Item | Status | Notes |
|---|---|---|
| Workspace migration preview and import | done | 2026-12-22, fixture verified read-only preview, ordered group and version import, and safe rejection of shell operators. The desktop project and group records are supplied as an explicit export. |
| Project runtime profiles and managed commands | done | 2026-12-22, real Python served a scratch project from a group, with verified profile environment, status, log output, and shutdown. |
| Site setup, diagnostics, and boot startup | done | 2026-12-22, a scratch Fedora user unit served a real Vite and Go site over Caddy HTTPS and was disabled afterward. System CA installation passed in an Ubuntu container. Full machine reboot was outside this verification. |
| Start services from a site | done | 2026-12-22, scratch PHP 8.3, MySQL, Redis and nginx served a local `.com` TLS site. A blocked TLS port left the existing site serving and retry kept the nginx PID. Real Vite assets, HMR upgrades, and Go routing passed. PHP 7.4 used a discovery fixture because no executable was installed. System hosts, CA trust and port forwarding were skipped to keep the smoke test unprivileged. ([ADR 0020](decisions/0020-site-startup.md)) |
| General per-site proxy rules and development server selection | done | 2026-12-22, real nginx, Apache, Caddy, and FrankenPHP passed TLS, proxy path and query preservation, static fallback, and WebSocket upgrade tests. |
| Custom development hostnames | done | 2026-12-22, repeated the HTTPS and WebSocket integration matrix with `.example.net` development hostnames. Linux unit naming tests and the Linux build passed. Live Fedora startup verification was skipped because Tailscale was stopped. |
| Python, MariaDB, and MongoDB | done | 2026-12-22, Python discovery and MongoDB startup and shutdown passed on Fedora 44. Python discovery and MariaDB startup, SQL query and shutdown passed in Debian 12 and Ubuntu 24.04 containers. |
