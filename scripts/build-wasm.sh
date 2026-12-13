#!/bin/sh
# Builds the Go engine to WebAssembly and copies it, with Go's loader, into both apps and the shared tests.
set -e
cd "$(dirname "$0")/.."
out=packages/shared/engine
mkdir -p "$out"
GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o "$out/maze.wasm" ./cmd/wasm
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" "$out/wasm_exec.js"
for app in play studio; do
	mkdir -p "apps/$app/static/engine"
	cp "$out/maze.wasm" "$out/wasm_exec.js" packages/shared/static/worker.js "apps/$app/static/engine/"
done
