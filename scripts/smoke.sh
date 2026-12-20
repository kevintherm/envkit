#!/usr/bin/env bash
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"

case "${1:-}" in
  --p1)
    go test -count=1 -tags integration -run '^TestP1Stack$' -v ./apps/devkit/internal/wire
    exit
    ;;
  --p3)
    go test -count=1 -tags integration -run '^TestP3Runtimes$' -v ./apps/devkit/internal/wire
    exit
    ;;
  --p4)
    go test -count=1 -tags integration -run '^TestP4' -v ./apps/devkit/internal/wire
    exit
    ;;
  --p5)
    go test -count=1 -tags integration -run '^TestP5' -v ./apps/devkit/internal/wire
    exit
    ;;
  --data)
    go test -count=1 -tags integration -run '^TestDataImport$' -v ./apps/devkit/internal/wire
    exit
    ;;
  --p6)
    go test -count=1 -tags integration -run '^TestP6' -v ./apps/devkit/internal/wire
    exit
    ;;
  --p2)
    go test -count=1 -tags integration -run '^TestP2WebServers$' -v ./apps/devkit/internal/wire
    exit
    ;;
esac

scratch="$(mktemp -d)"
trap 'rm -rf -- "$scratch"' EXIT
export DEVKIT_HOME="$scratch/devkit"
export FLYENV_HOME="$scratch/flyenv"
export HOMEBREW_CELLAR="$scratch/cellar"
mkdir -p "$DEVKIT_HOME/app/nginx-99.99.99/sbin"
fixture="$DEVKIT_HOME/app/nginx-99.99.99/sbin/nginx"
printf '#!/bin/sh\nexit 99\n' >"$fixture"
chmod +x "$fixture"

go build -o "$scratch/devkit-cli" ./apps/devkit/cmd/devkit
bin="$scratch/devkit-cli"
"$bin" modules --json >"$scratch/modules.json"
"$bin" versions nginx --json >"$scratch/versions.json"
"$bin" status nginx --json >"$scratch/status.json"
grep -q '"name": "nginx"' "$scratch/modules.json"
grep -q '"version": "99.99.99"' "$scratch/versions.json"
grep -q '"source": "devkit"' "$scratch/versions.json"
grep -q '"state": "stopped"' "$scratch/status.json"
test ! -e "$DEVKIT_HOME/run"

exit_code=0
"$bin" versions >/dev/null 2>&1 || exit_code=$?
test "$exit_code" = 2
exit_code=0
"$bin" status missing >/dev/null 2>&1 || exit_code=$?
test "$exit_code" = 2
exit_code=0
"$bin" missing >/dev/null 2>&1 || exit_code=$?
test "$exit_code" = 2
echo "P0 smoke test passed"
