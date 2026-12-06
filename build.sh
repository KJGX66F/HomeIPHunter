#!/usr/bin/env bash
set -e
cd "$(dirname "$0")"
mkdir -p dist
# 交付文件名带版本号（避免下载目录重名）：VERSION 单一来源 = server.go 的 version 字段去掉 -prototype 后缀。
VERSION="${VERSION:-$(sed -n 's/.*"version": "\([0-9.]*\)-prototype".*/\1/p' server.go | head -1)}"
[ -n "$VERSION" ] || VERSION="0.0.0"
GO_BIN="${GO_BIN:-$(command -v go || echo "$HOME/workspace/tools/go/bin/go")}"
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 "$GO_BIN" build -trimpath -ldflags "-s -w -H windowsgui" -o "dist/家宽猎手.exe" .
cp "停止后台.bat" "使用说明.txt" dist/
echo "构建完成：dist/家宽猎手.exe"
# 打包成带版本号的 zip（与交付文件名一致）
ZIP_NAME="HomeIPHunter-Windows-v${VERSION}.zip"
rm -f "$ZIP_NAME"
if command -v zip >/dev/null 2>&1; then
  (cd dist && zip -qr "../$ZIP_NAME" .)
else
  python3 -c "import zipfile,os; z=zipfile.ZipFile('$ZIP_NAME','w',zipfile.ZIP_DEFLATED); [z.write(os.path.join(r,f), os.path.relpath(os.path.join(r,f),'dist')) for r,_,fs in os.walk('dist') for f in fs]; z.close()"
fi
echo "打包完成：$ZIP_NAME"
