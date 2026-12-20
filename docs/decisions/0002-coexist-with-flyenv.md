# 0002: Coexist with FlyEnv: own state, read-only reuse

Status: Accepted (2026-12-21, user choice "Read existing, own dir").

## Context
The user keeps FlyEnv.app installed, with about 9.5 GB of service data in `~/Library/FlyEnv`. devkit has to run beside it, and must not break FlyEnv or be broken by it.

## Decision
- All devkit state lives in `DEVKIT_HOME` (default `~/Library/DevKit`).
- FlyEnv's binaries, under `app/` and through the `env/` symlinks, may be discovered and **executed** in place. FlyEnv's files are never written.
- devkit has its own sockets and pid files, its own hosts block, its own root CA and its own data dirs.
- Sites are imported by parsing FlyEnv's vhost files ([findings/flyenv-layout.md](../findings/flyenv-layout.md)).

## Consequences
- The two tools can run at the same time as long as their ports differ. A port clash is detected and reported, never resolved silently.
- If FlyEnv deletes a version that devkit was using, devkit reports it as not installed. It doesn't try to repair it.
- Database data isn't shared. The user can copy it into devkit on request ([ADR 0012](0012-flyenv-data-import.md)).
