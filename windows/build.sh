#!/usr/bin/env bash
# 在 Linux 上交叉編譯 Windows 版 blubatt；產物放 ../dist/
set -euo pipefail
cd "$(dirname "$0")"
# 訊息語言跟系統 locale：中文用繁體中文，其他一律英文。
case "${LC_ALL:-${LC_MESSAGES:-${LANG:-}}}" in zh*) zh=1 ;; *) zh= ;; esac
say() { if [ -n "$zh" ]; then echo "$1"; else echo "$2"; fi; }

WINRES="$(command -v go-winres || true)"
[ -z "$WINRES" ] && [ -x "$(go env GOPATH)/bin/go-winres" ] && WINRES="$(go env GOPATH)/bin/go-winres"
if [ -z "$WINRES" ]; then
  say "找不到 go-winres；請先執行：go install github.com/tc-hib/go-winres@latest" \
    "go-winres not found; run: go install github.com/tc-hib/go-winres@latest" >&2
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
