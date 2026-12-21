# 0014: Rename the Go project to envkit

Status: Accepted (2026-12-21).

## Context

The user requested a new project name. The rename changes the CLI, workspace
and repository names. The FlyEnv TypeScript reference stays on the legacy branch.

## Decision

- The [install script](../../scripts/install.sh) installs the new CLI name into
  the location chosen in [ADR 0011](0011-install-target.md).
- [State resolution](../../infra/paths/paths.go) prefers the new home override,
  accepts the old override, and reuses the previous default state directory if
  the new default does not exist. This keeps absolute paths used by running
  services and existing certificates intact.
- Keep the existing state markers, hosts block, Keychain namespace, and remote
  tunnel identities. Existing TLS site configurations remain valid.

## Consequences

- An existing default home can be used in place. A fresh installation uses the
  new default home name.
- Earlier ADRs use the former name where it was current.
