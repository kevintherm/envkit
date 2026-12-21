#!/usr/bin/env bash
# Builds envkit into ~/.local/bin (ADR 0011). No sudo, no launchd agent.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"

bin_dir="${ENVKIT_BIN_DIR:-${DEVKIT_BIN_DIR:-$HOME/.local/bin}}"
mkdir -p "$bin_dir"
go build -trimpath -o "$bin_dir/envkit" ./apps/envkit/cmd/envkit
echo "installed $bin_dir/envkit"

case ":$PATH:" in
  *":$bin_dir:"*) ;;
  *) echo "add to your shell profile: export PATH=\"$bin_dir:\$PATH\"" ;;
esac
