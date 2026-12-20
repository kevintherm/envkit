#!/usr/bin/env bash
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"

go list -f '{{ $path := .ImportPath }}{{range .Imports}}{{printf "%s %s\n" $path .}}{{end}}' \
  ./core/... ./infra/... ./modules/... ./apps/devkit/... |
  awk '
    function layer(path) {
      sub(/^github\.com\/kevintherm\/devkit\//, "", path)
      split(path, parts, "/")
      return parts[1]
    }
    {
      from = layer($1)
      local_import = $2 ~ /^github\.com\/kevintherm\/devkit\//
      to = layer($2)
      external = !local_import && $2 ~ /^[^\/]*\./
      if ((from == "core" && (external || (local_import && to != "core") || $2 ~ /^(os|net)(\/|$)/)) ||
          (from == "modules" && (external || (local_import && to != "core" && to != "modules"))) ||
          (from == "infra" && local_import && to != "core" && to != "infra")) {
        print $1 " may not import " $2 > "/dev/stderr"
        failed = 1
      }
    }
    END { exit failed }
  '
