#!/usr/bin/env bash
# Builds devkit into ~/.local/bin (ADR 0011). No sudo, no launchd agent.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"

bin_dir="${DEVKIT_BIN_DIR:-$HOME/.local/bin}"
mkdir -p "$bin_dir"
go build -trimpath -o "$bin_dir/devkit" ./apps/devkit/cmd/devkit
echo "installed $bin_dir/devkit"

case ":$PATH:" in
  *":$bin_dir:"*) ;;
  *) echo "add to your shell profile: export PATH=\"$bin_dir:\$PATH\"" ;;
esac
