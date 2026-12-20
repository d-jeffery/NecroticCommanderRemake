#!/bin/sh
# Builds the browser version into build/web, or the directory given.
set -eu

out=${1:-build/web}
root=$(dirname "$0")/..
mkdir -p "$out"
out=$(cd "$out" && pwd)
cd "$root"

# -s -w leaves out debug information, which makes the download smaller.
GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o "$out/game.wasm" .
# This file must come from the same Go version as the build.
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" "$out/"
cp web/* "$out/"
echo "Built $out"
