# envkit: agent guide

envkit is a Go rewrite of FlyEnv. It is a command-line tool with no GUI that manages local web servers, runtimes, databases and supporting services on macOS, with Linux as a secondary target. It runs beside an existing FlyEnv install without touching it.

This file is the entry point. It holds the hard rules and the workflow. Everything else lives in `docs/`, and each fact is written in exactly one file there (see "Single source of truth" below). **Read this file, then the docs your task touches, before you change anything.**

The original TypeScript implementation on branch `legacy` is reference only. Read it with `git show origin/legacy:<path>` or `git grep <pattern> origin/legacy -- <path>`.

## Doc map

| Question | Read |
|---|---|
| How is the code layered? What may import what? | [docs/architecture.md](docs/architecture.md) |
| How do I write code, tests, CLI output and config? | [docs/conventions.md](docs/conventions.md) |
| Which modules are in scope, and in what order? | [docs/scope.md](docs/scope.md) |
| What is done, and what's next? | [docs/progress.md](docs/progress.md) |
| What did we learn about FlyEnv or this machine? | [docs/findings/](docs/findings/README.md) |
| Why was X decided? | [docs/decisions/](docs/decisions/README.md) |
| What is waiting on the user? | [docs/questions.md](docs/questions.md) |

## Hard rules

1. **Never write to FlyEnv's files.** Never write to `~/Library/FlyEnv`, `~/Library/Application Support/FlyEnv`, `/Library/Application Support/FlyEnv` or FlyEnv.app. Reading from them, for discovery or import, is allowed.
2. **All envkit state lives under `ENVKIT_HOME`.** Resolve every path through `infra/paths`, including the existing-state fallback in [ADR 0014](docs/decisions/0014-envkit-name.md).
3. **No runtime collisions with FlyEnv.** envkit uses its own sockets and pid files (`$ENVKIT_HOME/run`, never `/tmp`), its own hosts-file block (`# DEVKIT-BEGIN`/`# DEVKIT-END`) and its own root CA. Before starting a service, check that its port is free, and fail with the name of the process holding it.
4. **Only signal processes envkit started.** Before signalling a PID, confirm that its command line contains a `$ENVKIT_HOME` path. Never kill by process name.
5. **No privileged helper daemon.** Run `sudo` only at the moment it's needed, and say why.
6. **Install only with `scripts/install.sh`** (to `~/.local/bin`, [ADR 0014](docs/decisions/0014-envkit-name.md)); never into launchd. Smoke tests use a scratch `ENVKIT_HOME` and non-default ports, never the installed binary's default home.
7. **Stay within [docs/scope.md](docs/scope.md).** Ask before porting anything that isn't listed there.
8. **No file over 200 lines.** This includes docs and tests. Run `scripts/check-lines.sh`. Exempt: `go.sum`, `LICENSE` and `testdata/`.
9. **Respect the dependency rule.** Dependencies point inward only (see [docs/architecture.md](docs/architecture.md)). Run `scripts/check-deps.sh` to verify imports in workspace mode.

## Single source of truth

- Each fact has exactly one home in `docs/`. Other docs link to it; they don't restate it. If you find a fact written in two places, delete one copy and link to the other.
- Once behaviour is implemented, **the code is its source of truth.** Docs record intent, decisions and findings, and link to the file that implements them (`modules/nginx/defaults.go`). They don't copy constants, flags or schemas. The CLI reference is generated from cobra (`envkit docs gen`) and is never hand-written.
- Module status lives only in [docs/progress.md](docs/progress.md). Decisions live only in `docs/decisions/` (one ADR per file).
- When a doc nears 200 lines, split it by topic and add the new file to its folder's README index.

## Workflow for every task

1. Pick the next open item in [docs/progress.md](docs/progress.md), in phase order, unless the user names one.
2. Read the FlyEnv reference for it (`git show origin/legacy:src/fork/module/<X>/index.ts`). Record anything non-obvious in `docs/findings/`.
3. Write a failing test, implement it, then run the checks:
   ```
   go work sync
   go vet ./core/... ./infra/... ./modules/... ./apps/envkit/...
   go test ./core/... ./infra/... ./modules/... ./apps/envkit/...
   scripts/check-deps.sh
   scripts/check-lines.sh
   ```
4. A task is **done** when:
   - tests pass;
   - integration tests pass, or are skipped with the reason written down;
   - `envkit status` shows the module correctly;
   - FlyEnv's dirs were only read, never written;
   - every file is ≤ 200 lines.
5. Update [docs/progress.md](docs/progress.md), plus findings and decisions if anything changed.
6. Use `main` as the base for development. Commit, push or open PRs only when the user asks.
