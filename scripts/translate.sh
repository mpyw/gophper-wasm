#!/usr/bin/env bash
# Translate .build/php.wasm into the Go package php/, with wasm2go.
# Run scripts/build.sh first. It takes about 7 minutes on a fast machine, and
# 9 GB of memory.
set -euo pipefail

. "$(dirname "$0")/env.sh"
cd "$ROOT"
WASM="$BUILD/php.guarded.wasm"
OUT="$BUILD/php"
# env.sh's CC compiles to wasm. Go would compile its own C code with it.
export CGO_ENABLED=0
# In a workspace, go list -m prints every module of it.
export GOWORK=off
go run ./scripts/stackguard "$BUILD/php.stripped.wasm" "$WASM"

rm -rf "$OUT"
mkdir -p "$OUT"
# wasm2go turns the Go compiler's own listings into assembly, so its output
# depends on the Go version it runs on. A newer Go builds the result.
GOTOOLCHAIN="$WASM2GO_TOOLCHAIN" go run "github.com/goccy/wasm2go/cmd/wasm2go@$WASM2GO_VERSION" \
  -i "$WASM" -out-dir "$OUT" -pkg php -import "$(go list -m)/php"
rm -f "$OUT/go.mod"

# wasm2go guards the memory on Linux and macOS only.
cp scripts/translate/linearmem_windows.go.txt "$OUT/base/linearmem_windows.go"
other="$OUT/base/linearmem_other.go"
[[ "$(head -1 "$other")" == "//go:build !unix" ]] || { echo "$other: unexpected build constraint" >&2; exit 1; }
sed -i.bak '1s/.*/\/\/go:build !unix \&\& !windows/' "$other"
rm "$other.bak"

# A module may hold 500 MiB.
go run ./scripts/minify "$OUT"

rm -rf "$ROOT/php"
mv "$OUT" "$ROOT/php"
scripts/check-size.sh
