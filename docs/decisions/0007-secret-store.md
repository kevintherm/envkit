# 0007: Keep API tokens in the Keychain, never in config

Status: Accepted (2026-12-21). This was open question 3; Claude implemented the proposed option during P4, so the user can still overrule it.

## Context
Cloudflare Tunnel needs an API token that can create tunnels and edit DNS. `config.json` is plain JSON that users read, copy and share.

## Decision
- [infra/secret](../../infra/secret/store.go) stores the token in the macOS login Keychain, scoped per `DEVKIT_HOME`. It is written through `security -i` on stdin so the value never appears in argv.
- On Linux, and when `DEVKIT_SECRET_STORE=file`, the token goes in a 0600 file under `$DEVKIT_HOME/secrets`.
- `devkit tunnel token set` reads the token from stdin, not from a flag.
- The tunnel run token reaches cloudflared through `TUNNEL_TOKEN` in its environment, never its arguments.

## Consequences
- Tests and smoke runs set `DEVKIT_SECRET_STORE=file`, so they never touch the user's Keychain.
- A Linux secret-service backend can replace the file later without changing the boundary.
