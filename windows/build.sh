#!/usr/bin/env bash
# 在 Linux 上交叉編譯 Windows 版 blubatt；產物放 ../dist/
set -euo pipefail
cd "$(dirname "$0")"

WINRES="$(command -v go-winres || true)"
[ -z "$WINRES" ] && [ -x "$(go env GOPATH)/bin/go-winres" ] && WINRES="$(go env GOPATH)/bin/go-winres"
if [ -z "$WINRES" ]; then
  echo "找不到 go-winres；請先執行：go install github.com/tc-hib/go-winres@latest" >&2
  exit 1
fi

# 圖示每次重產（輸出固定、很快）
go run ./tools/genicon
# 產生 rsrc_windows_amd64.syso（圖示、版本資訊、manifest）
"$WINRES" make --arch amd64

mkdir -p ../dist
export GOOS=windows GOARCH=amd64 CGO_ENABLED=0
go build -ldflags "-H=windowsgui -s -w" -o ../dist/blubatt.exe .
go build -ldflags "-s -w" -o ../dist/blubatt-console.exe .
ls -la ../dist/
