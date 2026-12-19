#!/bin/bash
# ATL-275 size experiment. cgo stays off: os/user, which pgconn imports, has its wasm code only without cgo.
set -e
CGO_ENABLED=0 GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" \
  -tags kamslim,kamnoint,nomsgpack -o kam.wasm ./cmd/kam-wasm
