#!/usr/bin/env bash
# Fail before Go does: a module's files may hold 500 MiB in all, unpacked, and
# go get refuses one with more. The limit here leaves room for the next PHP.
set -euo pipefail

. "$(dirname "$0")/env.sh"
cd "$ROOT"
limit=$((480 * 1024 * 1024))
total="$({ git ls-files -co --exclude-standard | while IFS= read -r f; do [[ ! -f "$f" ]] || echo "$f"; done
  find php icu version.go -type f; } | sort -u | tr '\n' '\0' | xargs -0 cat | wc -c)"
echo "the module has $((total / 1024 / 1024)) MiB of files; the limit is $((limit / 1024 / 1024))"
((total <= limit)) || { echo "too large for a Go module: leave something out" >&2; exit 1; }
