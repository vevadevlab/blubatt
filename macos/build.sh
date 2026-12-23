#!/bin/bash
# 用法：build.sh <輸出目錄>　在 Mac 上編譯並組出 blubatt.app（ad-hoc 簽章）
set -euo pipefail
# 訊息語言跟 app 一致：系統偏好語言第一順位是中文用繁體中文，其他一律英文。
case "$(defaults read -g AppleLanguages 2>/dev/null | sed -n 2p | tr -d ' ",')" in zh*) zh=1 ;; *) zh= ;; esac
say() { if [ -n "$zh" ]; then echo "$1"; else echo "$2"; fi; }
[ $# -eq 1 ] || { say "用法：$0 <輸出目錄>" "Usage: $0 <output directory>" >&2; exit 2; }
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
  say "圖示已產生" "Icon generated"
else
  say "警告：圖示產生失敗，已略過（程式仍可使用，只是 Finder 裡顯示預設圖示）" \
    "Warning: could not generate the icon; skipped (the app still works, Finder just shows the default icon)" >&2
fi

codesign --force --sign - "$APP"
say "完成：$APP" "Done: $APP"
