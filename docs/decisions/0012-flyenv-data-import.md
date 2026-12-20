# 0012: Import FlyEnv database data on request

Status: Accepted (2026-12-21) by the user ("yes offer migrate"). Settles the last consequence of [0002](0002-coexist-with-flyenv.md).

## Decision
- `devkit site import-flyenv` mentions any FlyEnv MySQL or PostgreSQL data it finds. Nothing is copied until the user runs `devkit data import-flyenv <mysql|postgresql>`.
- The [import](../../core/usecase/data_import.go) copies the data for devkit's selected install. MySQL data must match its major.minor, PostgreSQL its major. It refuses when FlyEnv's server or devkit's server is running, or when devkit already has data there.
- The copy goes to a staging directory inside `DEVKIT_HOME`, then is renamed into place and marked initialized, so devkit never runs initdb over it. On macOS `cp -c` makes APFS clones, so FlyEnv's 9.4 GB MySQL data takes almost no time or extra space. FlyEnv's directory is only read.
- Users and passwords come across unchanged, so apps keep their FlyEnv credentials.
- PostgreSQL data is now keyed by major version (`data/postgresql/16`). Its second version number is a patch release, so keying by `16.15` would have stranded the data on the next patch upgrade.

## Consequences
- Data copied while FlyEnv later keeps running diverges: these are two separate databases.
