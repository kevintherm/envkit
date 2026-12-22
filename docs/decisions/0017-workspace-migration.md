# 0017: Explicit workspace export and import

Status: Accepted (2026-12-22).

## Context

Project and startup-group records are in the FlyEnv desktop renderer's IndexedDB. Service directories and generated virtual hosts alone cannot recover those records.

## Decision

Accept an explicit JSON export from the renderer. Preview translated sites, profiles and startup groups before copying config. Treat shell syntax, inline environment values and root execution as settings that need review. Keep database migration under the existing guarded workflow in [ADR 0012](0012-flyenv-data-import.md).

## Consequences

The migration keeps source storage read-only and avoids a Chromium database parser. A profile runs an argument vector directly. A detached profile uses the envkit process runner and needs a local readiness port before it can be a startup-group member.
