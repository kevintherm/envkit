# 0005: No privileged helper daemon; sudo on demand

Status: Accepted (2026-12-21).

## Context
FlyEnv installs a root LaunchDaemon (`com.flyenv.helper`, built from about 13k lines of Go) to handle the hosts file, certificate trust and privileged ports. That is a permanent root-level attack surface and adds install complexity. devkit is a CLI that the user runs from a terminal, where `sudo` is available interactively.

## Decision
- No daemon. `infra/sudo` runs `sudo -v` in the foreground when a step needs root, then `sudo -n <argv>` for the step itself.
- Steps that need root: writing `/etc/hosts`, trusting the CA in the System keychain, and starting a service on a port below 1024.
- Each privileged step prints one line before the prompt saying what it's for.

## Consequences
- The MCP server and other non-interactive callers can't run privileged steps. They get a clear error naming the CLI command the user should run.
- Stopping a sudo-launched service signals the `sudo` parent, which relays the signal. The ownership check still applies.
