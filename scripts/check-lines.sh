#!/usr/bin/env bash
# Fails when any tracked or new source/doc file exceeds the line limit.
# Exempt: go.sum, go.work.sum, LICENSE, and anything under testdata/ (golden files).
set -euo pipefail

limit="${LINE_LIMIT:-200}"
cd "$(git rev-parse --show-toplevel)"

fail=0
while IFS= read -r f; do
  [[ -f "$f" ]] || continue
  case "$f" in
    *go.sum|*go.work.sum|LICENSE|*/testdata/*) continue ;;
  esac
  n=$(wc -l <"$f" | tr -d ' ')
  if (( n > limit )); then
    echo "too long: $f ($n > $limit lines)"
    fail=1
  fi
done < <(git ls-files --cached --others --exclude-standard)

if (( fail )); then
  echo "split these files; see docs/conventions.md#file-size"
  exit 1
fi
echo "ok: all files <= $limit lines"
