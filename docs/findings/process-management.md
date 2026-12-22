# FlyEnv process management

Source: `legacy:src/fork/module/Base/index.ts` (`_stopServer`, `waitPidFile`, `_stopTimeoutMs`), read on 2026-12-21.

## Start

- FlyEnv writes a launcher script (for example `server/redis/start-<v>.sh`) that runs the service under `nohup … &`. It captures stdout and stderr to `<module>-<v>-start-{out,error}.log`, then waits for the service's pid file to appear.
- envkit uses a simpler approach on purpose (see [architecture.md](../architecture.md#process-model-for-services)). It runs the service in the foreground, detached with `Setsid`, and readiness is decided by dialing the port or socket, not by a pid file appearing.

## Stop

FlyEnv's stop is deliberately defensive:
1. It takes a fresh process-list snapshot. If the snapshot fails, it aborts and keeps the pid files.
2. Candidate PIDs come from the app pid file, the module pid file and the version's recorded PID. On top of those, it searches the process list by name, keeping only processes whose command line contains an **owned marker** (the version or data-dir path). It excludes anything that looks like grep, shell wrappers, brew or `.app` bundles.
3. It sends the module's stop signal (`_stopSignal`) and waits up to `_stopTimeoutMs()`, 10 s by default, re-checking strictly.
4. It removes a pid file only after a fresh snapshot confirms that the PID is gone. A PID that is still alive but doesn't belong to the module is kept.

envkit keeps the same guarantees: verify ownership through a `$ENVKIT_HOME` path in the command line, wait 10 s, re-check before removing, and keep the pid file when the result is uncertain.

- 2026-12-21, local PHP-FPM integration run. PHP-FPM can change its command title immediately after a graceful stop signal. [The stop adapter](../../infra/proc/stop.go) waits for the original process identity and checks command-line ownership again before any escalation.
- 2026-12-22, Fedora nginx restart. `ps` briefly lost the nginx config path during startup, then reported the same PID with its full master-process title. [The start adapter](../../infra/proc/start.go) allows the marker to appear within the startup deadline. Five consecutive restarts passed in a scratch Fedora home.
