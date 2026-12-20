# 0009: Services that must run as root

Status: Accepted (2026-12-21). Refines the last consequence of [0005](0005-no-helper-daemon.md).

## Context
Stock Pure-FTPd calls `setgroups(2)` at login and can't serve users unless it runs as root (see [findings](../findings/storage.md)). ADR 0005 expected sudo-launched services to run under a `sudo` parent that relays signals. A detached `sudo -n` doesn't work: sudo's credential cache is tied to the terminal, and a `Setsid` child has none.

## Decision
- A module asks for root with `ProcessSpec.Elevation`, giving a reason and a PID file in `$DEVKIT_HOME/run`.
- [infra/proc](../../infra/proc/elevated.go) runs the binary through `infra/sudo` in the foreground. The binary must daemonize itself. devkit then reads the PID file and applies the usual ownership checks (start time and the marker in the command line) before recording the PID as elevated.
- Stop signals go through `sudo /bin/kill`, and only after the same ownership check passes.
- Elevated services get no environment variables, because sudo drops them.

## Consequences
- Starting or stopping pure-ftpd can prompt for a password. Non-interactive callers fail with the reason line.
- The service's own log goes to syslog, not `$DEVKIT_HOME/logs`. That keeps root-owned files out of devkit's log directory.
