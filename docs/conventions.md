# Conventions

## File size

- Hard cap: **200 lines per file**, enforced by `scripts/check-lines.sh`. It covers Go code, tests, templates, docs and scripts. Exempt: `go.sum`, `go.work.sum`, `LICENSE` and `testdata/`.
- Split by responsibility, not at arbitrary points. A file named after one concept (`render.go`, `stop.go`) is the target. Splitting into `foo_part2.go` is not allowed.
- Tests: one `_test.go` per source file, and split the table-driven cases into `testdata/` when they grow.

## Go

- The toolchain is set in `go.work`. Module paths are `github.com/kevintherm/envkit/{core,infra,modules,apps/envkit}`.
- Prefer the standard library. Third-party packages need an ADR. The approved list lives in [ADR 0003](decisions/0003-dependencies.md).
- Keep `gofmt` and `go vet` clean. If `staticcheck` is installed, it must be clean too.
- Errors: wrap them with context (`fmt.Errorf("start nginx: %w", err)`). Define sentinel errors in `core/domain` (`ErrPortInUse`, `ErrNotOwned`, `ErrNotInstalled`). Panic only in `main`.
- No package-level mutable state. Dependencies are passed through constructors.
- Every I/O function takes a `context.Context`, and every external command has a timeout.
- External commands always use `exec.CommandContext` with an argument slice. Never build a `sh -c` string.
- Put platform code in `_darwin.go` / `_linux.go` files inside `infra`. `core` and `modules` stay platform-neutral. When a difference is unavoidable, they ask for the platform through an interface.
- Comments say *why*. Don't write comments that restate the code.

## CLI

- One cobra command per file in `apps/envkit/internal/cli/`. The reference is generated with `envkit docs gen`, never written by hand.
- Each command does three things: parse flags, call one use case, render the result.
- Output is a human-readable table by default. Every read command also supports `--json`, and that JSON schema is the one the MCP server returns.
- Exit codes: `0` means OK, `1` means the operation failed (including partial batch failure), `2` means a usage error.
- Destructive commands ask for confirmation unless `--yes` is passed.

Planned command surface (each line becomes a file under `cli/`):
```
modules | versions <m> [--online] | install <m> [<v>] [--brew] | use <m> <v>
start|stop|restart <m>[@v]... | status [m] | logs <m>[@v] [-f]
config get|set <m>.<key> [value] | env [--shell zsh] | doctor
site add|up|list|rm|import-flyenv | hosts sync | ca init|trust
group create|add|rm|list|up|down <name> | mcp serve [--http [--addr a]] | mcp token
```

## Failure semantics

- Direct service batches attempt every target. Startup groups follow the ordering and failure behavior in [the services guide](services.md#group-a-stack). Each item reports an `Outcome` (`ok|failed|skipped|unknown`), and the command exits 1 if any required item failed.
- A supplementary step, such as a DNS cache flush after a hosts write, reports only its own failure. It never rolls back or fails the step it follows.
- A stop counts only once it's verified. A PID is stopped only after a re-check shows it's gone.
- Every `return err` in a use case needs an answer to one question: what happens to the work already completed? Partial results are preserved and reported.

## Config

- The file is `$ENVKIT_HOME/config.json` with `"schema": <int>`. Writes are atomic (temp file + rename). Unknown fields are preserved so that downgrades don't lose data.
- Module settings live under `modules.<name>` (`version`, `ports`, `autostart`, plus module keys). `sites`, `groups` and `mcp` are top-level keys.
- Default values, ports included, live in each module's `defaults.go`, and only there. The reason default ports avoid FlyEnv is in [ADR 0004](decisions/0004-default-ports.md).
- Generated config files start with a managed header in the file format’s comment syntax. envkit regenerates only files that still carry that header.

## Testing

- Unit tests sit next to the code. `core` and `modules` are tested with fakes of the `boundary` interfaces, with no real processes or filesystem.
- Golden files: rendered configs are compared against `testdata/*.golden`, which are updated with `go test ./... -update`.
- Integration tests are tagged `//go:build integration` and live in `infra` and `apps/envkit`. They use real binaries, a `t.TempDir()` as `ENVKIT_HOME` and free random ports. They skip when the binary is missing and print the reason.
- [scripts/smoke.sh](../scripts/smoke.sh) verifies the CLI with a scratch home. Run the P1 stack smoke with `--p1`. It verifies nginx and PHP over HTTP and HTTPS and tears down the services. Run the additional web-server smoke with `--p2`. Run the runtime and RoadRunner smoke with `--p3`, the networking smoke with `--p4`, the mail, FTP and storage smoke with `--p5`, the podman and MCP smoke with `--p6`, and the FlyEnv data import smoke with `--data`. Each uses available binaries and reports skips individually.
- Run `scripts/smoke.sh --compatibility` for managed projects and the reverse proxy matrix. To test with binaries already staged in a separate scratch home, set `ENVKIT_TEST_ARCHIVES` to that home's `app/` directory.

## Docs

- See "Single source of truth" in `AGENTS.md`. Each folder has a `README.md` index, and new files are added to it.
- Findings carry a date and cite a source (a file path on `legacy`, a command, or a URL).
- ADRs are numbered, never rewritten, and superseded by a newer ADR.

## Git

- Use `main` as the base for development. Commit, push or open PRs only when the user asks.
- Commit subjects use the imperative mood and one logical change per commit (`Add nginx service module`).
