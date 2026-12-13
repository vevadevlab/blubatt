#!/bin/bash
# 用法：install.sh <blubatt.app 所在目錄>　安裝到 ~/Applications 並載入 LaunchAgent
set -euo pipefail
[ $# -eq 1 ] || { echo "用法：$0 <blubatt.app 所在目錄>" >&2; exit 2; }
SRC="$(cd "$(dirname "$0")" && pwd)"
LABEL=dev.veva.blubatt
PLIST="$HOME/Library/LaunchAgents/$LABEL.plist"

mkdir -p "$HOME/Applications" "$HOME/Library/LaunchAgents"
launchctl bootout "gui/$(id -u)/$LABEL" 2>/dev/null || true
rm -rf "$HOME/Applications/blubatt.app"
cp -R "$1/blubatt.app" "$HOME/Applications/blubatt.app"
# plist 內路徑用 __HOME__ 佔位，安裝時換成實際家目錄
sed "s|__HOME__|$HOME|g" "$SRC/$LABEL.plist" > "$PLIST"
launchctl bootstrap "gui/$(id -u)" "$PLIST"
echo "已安裝 blubatt，之後開機會自動啟動。鍵盤或滑鼠連上這台 Mac 後，電量會出現在選單列；沒有連線時不顯示任何東西。"
