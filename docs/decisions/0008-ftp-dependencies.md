# 0008: Dependencies for the FTP modules

Status: Accepted (2026-12-21) by the user. Adds to [0003](0003-dependencies.md).

## Context
ADR 0003 approved `github.com/fclairamb/ftpserverlib` for ftp-srv. Two more packages turned out to be needed:
- ftpserverlib's `ClientDriver` interface embeds `afero.Fs`, so the driver has to import `github.com/spf13/afero`.
- Pure-FTPd and ftp-srv share one account list. Pure-FTPd checks passwords with libsodium, which accepts argon2id or scrypt hashes; macOS `crypt(3)` only offers DES. The standard library has neither algorithm.

## Decision

| Package | Allowed in | Purpose |
|---|---|---|
| `github.com/spf13/afero` | `infra` | the `afero.Fs` type required by ftpserverlib |
| `golang.org/x/crypto` (`argon2` only) | `infra` | argon2id FTP password hashes that Pure-FTPd and ftp-srv both verify |

## Consequences
- `golang.org/x/crypto` was already in the module graph through other dependencies. This ADR makes it a direct import.
- If this is rejected, the fallback is to drive `pure-pw` for hashing and drop ftp-srv's shared accounts, or to keep plaintext passwords as FlyEnv does. Both are worse.
