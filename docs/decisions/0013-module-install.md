# 0013: Install module binaries

Status: Accepted (2026-12-21).

## Context

Users want devkit to obtain a version it can discover and run, including alongside an existing FlyEnv installation. This decision concerns module binaries. Devkit's own install target remains in [ADR 0011](0011-install-target.md).

## Decision

- Use exact catalog releases for the current platform. Accept a direct HTTPS artifact with an explicit SHA-256 for a supported module. Resolve hashes from the publisher when the source provides supported metadata. Node.js hashes are read over HTTPS from its release manifest without PGP verification.
- Download into a private staging directory inside devkit state. Verify each artifact before extracting it, confine extraction to the package directory, and publish an install only after the module's required executables are present. A retry can reuse an existing install of that version.
- Run archive extraction without executing vendor install scripts. Packages that require a script or another system installer can use their package manager when available.
- Let users explicitly delegate to Homebrew for a registered formula. Homebrew manages its shared prefix and dependencies. The adapter asks Homebrew to skip linking, upgrades of installed formulas, dependent checks, and automatic cleanup. Reuse the installed formula when usable. Keep service selection and startup separate.

See the [archive installer](../../infra/online/install.go) and [Homebrew adapter](../../infra/brew/install.go).

## Consequences

- Catalog entries without a usable publisher hash need a trusted supplied hash. Catalog availability and package layouts depend on the platform.
- Homebrew owns the version offered for its formula. It can update dependencies needed for a new formula, and FlyEnv can discover packages in the shared Cellar.
