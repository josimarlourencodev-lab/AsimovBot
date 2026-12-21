#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

mkdir -p bin

echo "==> binários locais"
CGO_ENABLED=0 go build -trimpath -o bin/gateway ./cmd/gateway
CGO_ENABLED=0 go build -trimpath -o bin/edge ./cmd/edge
CGO_ENABLED=0 go build -trimpath -o bin/plugin-echo ./cmd/plugin-echo

echo "==> plugin de exemplo"
cp bin/plugin-echo plugins/examples/echo/plugin-echo

echo "==> edge para Raspberry Pi Zero 2 W (arm64)"
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -o bin/edge-arm64 ./cmd/edge

echo "==> testes"
go test ./...

echo "Pronto. Rode ./bin/gateway"
