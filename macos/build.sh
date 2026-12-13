#!/bin/bash
# 用法：build.sh <輸出目錄>　在 Mac 上編譯並組出 blubatt.app（ad-hoc 簽章）
set -euo pipefail
[ $# -eq 1 ] || { echo "用法：$0 <輸出目錄>" >&2; exit 2; }
SRC="$(cd "$(dirname "$0")" && pwd)"
OUT="$1"
APP="$OUT/blubatt.app"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

rm -rf "$APP"
mkdir -p "$APP/Contents/MacOS" "$APP/Contents/Resources"
swiftc -O -swift-version 5 -parse-as-library "$SRC/Parse.swift" "$SRC/Render.swift" "$SRC/blubatt.swift" -o "$APP/Contents/MacOS/blubatt"
cp "$SRC/Info.plist" "$APP/Contents/Info.plist"

# 圖示：失敗就略過（app 仍可用）
if swiftc -swift-version 5 -parse-as-library "$SRC/tools/mkicon.swift" -o "$TMP/mkicon" \
   && "$TMP/mkicon" "$TMP/blubatt.iconset" && iconutil -c icns "$TMP/blubatt.iconset" -o "$APP/Contents/Resources/blubatt.icns"; then
  echo "圖示已產生"
else
  echo "警告：圖示產生失敗，已略過（程式仍可使用，只是 Finder 裡顯示預設圖示）" >&2
fi

codesign --force --sign - "$APP"
echo "完成：$APP"
