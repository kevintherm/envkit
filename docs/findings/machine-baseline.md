# Machine baseline

Observed 2026-12-21 with `go version`, `ls /opt/homebrew/Cellar`, `ls ~/Library/FlyEnv` and `lsof -iTCP -sTCP:LISTEN`.

- macOS on arm64. Go 1.27.3 is at `/opt/homebrew/bin/go`, and Homebrew is at `/opt/homebrew`.
- Homebrew kegs relevant to the scope:

  | Formula | Version |
  |---|---|
  | `php@8.3` | 8.3.36_1 |
  | `php` | 8.5.12_1 |
  | `mysql` | 26.10.0_1 |
  | `postgresql@16` | 16.15_1 |
  | `redis` | 8.10.3 |

- FlyEnv:
  - FlyEnv.app is in `/Applications`.
  - Its data is in `~/Library/FlyEnv`, about 9.5 GB. Its settings are in `~/Library/Application Support/FlyEnv`.
  - It has a root helper installed as the LaunchDaemon `com.flyenv.helper`.
  - Its static nginx build is at `~/Library/FlyEnv/app/nginx-1.28.0`.
- No FlyEnv services were listening at the time.
- The old Electron project had about 217k lines of TS/Vue. About 55k of those were in the fork service modules, plus a 13k-line Go helper. All of it is still on `legacy` for reference.
