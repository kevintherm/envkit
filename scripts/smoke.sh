#!/usr/bin/env bash
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"

case "${1:-}" in
  --compatibility)
    go test -count=1 -tags integration -run '^Test(ManagedProject|ProxyParity)$' -v ./apps/envkit/internal/wire
    exit
    ;;
  --p1)
    go test -count=1 -tags integration -run '^TestP1Stack$' -v ./apps/envkit/internal/wire
    exit
    ;;
  --p3)
    go test -count=1 -tags integration -run '^TestP3Runtimes$' -v ./apps/envkit/internal/wire
    exit
    ;;
  --p4)
    go test -count=1 -tags integration -run '^TestP4' -v ./apps/envkit/internal/wire
    exit
    ;;
  --p5)
    go test -count=1 -tags integration -run '^TestP5' -v ./apps/envkit/internal/wire
    exit
    ;;
  --data)
    go test -count=1 -tags integration -run '^TestDataImport$' -v ./apps/envkit/internal/wire
    exit
    ;;
  --p6)
    go test -count=1 -tags integration -run '^TestP6' -v ./apps/envkit/internal/wire
    exit
    ;;
  --p2)
    go test -count=1 -tags integration -run '^TestP2WebServers$' -v ./apps/envkit/internal/wire
    exit
    ;;
esac

scratch="$(mktemp -d)"
trap 'rm -rf -- "$scratch"' EXIT
export ENVKIT_HOME="$scratch/envkit"
export FLYENV_HOME="$scratch/flyenv"
export HOMEBREW_CELLAR="$scratch/cellar"
mkdir -p "$ENVKIT_HOME/app/nginx-99.99.99/sbin"
fixture="$ENVKIT_HOME/app/nginx-99.99.99/sbin/nginx"
printf '#!/bin/sh\nexit 99\n' >"$fixture"
chmod +x "$fixture"

go build -o "$scratch/envkit-cli" ./apps/envkit/cmd/envkit
bin="$scratch/envkit-cli"
"$bin" modules --json >"$scratch/modules.json"
"$bin" versions nginx --json >"$scratch/versions.json"
"$bin" status nginx --json >"$scratch/status.json"
grep -q '"name": "nginx"' "$scratch/modules.json"
grep -q '"version": "99.99.99"' "$scratch/versions.json"
grep -q '"source": "envkit"' "$scratch/versions.json"
grep -q '"state": "stopped"' "$scratch/status.json"
test ! -e "$ENVKIT_HOME/run"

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
