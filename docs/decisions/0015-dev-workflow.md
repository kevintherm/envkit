# 0015: First-party Vite and Go development workflow

Status: Accepted (2026-12-21). The fixed `/api` route is superseded by [ADR 0016](0016-dev-backend-paths.md), and the `.test` restriction is superseded by [ADR 0019](0019-development-hostnames.md).

## Context

The user asked for one command that runs `npm run dev` for a React frontend,
rebuilds a Go backend on every change, and serves both at one local HTTPS
hostname. FlyEnv has no equivalent, so this extends [scope](../scope.md) at the
user's request.

## Decision

- `envkit dev init` stores a [development project](../../core/domain/dev.go) on
  an nginx HTTPS `.test` site in place of a document root. The
  [nginx virtual host](../../modules/nginx/vhost.go) sends `/api` and `/api/*`
  to the Go port and everything else, including WebSocket upgrades, to Vite.
- `envkit dev` runs in the foreground and never registers a managed service.
  It starts nginx if needed, then runs the [session](../../infra/dev/run.go):
  Vite on a loopback port with `--strictPort`, and a
  [watcher](../../infra/dev/watch.go) that polls Go inputs, builds into
  `$ENVKIT_HOME/run/dev`, and swaps the backend only after a successful build.
- Each child runs under a [supervisor](../../infra/proc/foreground.go) that
  leads its own process group. Its command line carries the session directory
  under `$ENVKIT_HOME`, and it verifies that marker before signalling the group.
  The supervisor exits when its parent's stdin pipe closes, so a killed
  `envkit dev` leaves no orphans.
- The backend receives `HOST`, `PORT` and `ADDR`. Vite receives the site
  hostname through `__VITE_ADDITIONAL_SERVER_ALLOWED_HOSTS`.

## Consequences

- Polling avoids a file-watcher dependency, at the cost of a 400 ms delay.
- The `/api` prefix is fixed. Projects that need other routes keep using a
  plain site and their own proxy.
- Development ports must be distinct across development sites and ≥ 1024.
