#!/bin/bash
# ATL-275 size experiment. pgconn imports os/user, which has no js/wasip1 code; the overlay adds a stub to GOROOT.
set -e
here=$(cd "$(dirname "$0")" && pwd -W 2>/dev/null || pwd)
goroot=$(go env GOROOT | tr '\\' '/')
printf '{"Replace":{"%s/src/os/user/zz_wasm_stub.go":"%s/os_user_stub.go"}}' "$goroot" "$here" > "$here/overlay.json"
GOOS=js GOARCH=wasm go build -overlay="$here/overlay.json" -trimpath -ldflags="-s -w" \
  -tags kamslim,kamnoint,nomsgpack -o kam.wasm ./cmd/kam-wasm
