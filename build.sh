#!/usr/bin/env bash
set -e
cd "$(dirname "$0")"
mkdir -p dist
GO_BIN="${GO_BIN:-$(command -v go || echo "$HOME/workspace/tools/go/bin/go")}"
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 "$GO_BIN" build -trimpath -ldflags "-s -w -H windowsgui" -o "dist/家宽猎手.exe" .
cp "停止后台.bat" "使用说明.txt" dist/
echo "构建完成：dist/家宽猎手.exe"
