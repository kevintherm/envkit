# 0004: Default ports and privileged ports

Status: Accepted (2026-12-21).

## Context
FlyEnv's nginx listens on 78 and 443 as root, and its mysql uses 3306. devkit should start without root and should never fight FlyEnv silently.

## Decision
- Web servers default to unprivileged ports (nginx 8080/8443). Other services keep their conventional ports (mysql 3306, postgresql 5432, redis 6379), so that existing app configs keep working.
- The actual values live in each module's `defaults.go`, which is their single source of truth.
- Before every start, check that the port is free. On a clash, fail, naming the holder process and the `devkit config set` command that changes the port.
- Ports below 1024 are allowed when the user configures them. Starting such a service goes through `sudo` ([ADR 0005](0005-no-helper-daemon.md)), and nginx then gets `user <login> staff;` so that its workers can read home directories.

## Consequences
- By default, site URLs include a port (`http://site.test:8080`).
- Running FlyEnv's mysql and devkit's mysql at the same time needs a port change on one side.
