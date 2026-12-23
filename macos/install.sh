#!/bin/bash
# 用法：install.sh <blubatt.app 所在目錄>　安裝到 ~/Applications 並載入 LaunchAgent
set -euo pipefail
# 訊息語言跟 app 一致：系統偏好語言第一順位是中文用繁體中文，其他一律英文。
case "$(defaults read -g AppleLanguages 2>/dev/null | sed -n 2p | tr -d ' ",')" in zh*) zh=1 ;; *) zh= ;; esac
say() { if [ -n "$zh" ]; then echo "$1"; else echo "$2"; fi; }
[ $# -eq 1 ] || { say "用法：$0 <blubatt.app 所在目錄>" "Usage: $0 <directory containing blubatt.app>" >&2; exit 2; }
[ -d "$1/blubatt.app" ] || { say "找不到 $1/blubatt.app，請先執行 build.sh；沒有任何改動。" "$1/blubatt.app not found; run build.sh first. Nothing was changed." >&2; exit 1; }
SRC="$(cd "$(dirname "$0")" && pwd)"
LABEL=dev.veva.blubatt
PLIST="$HOME/Library/LaunchAgents/$LABEL.plist"

mkdir -p "$HOME/Applications" "$HOME/Library/LaunchAgents"
launchctl bootout "gui/$(id -u)/$LABEL" 2>/dev/null || true
# 建置輸出目錄就是 ~/Applications 時，程式已在定位，不可先刪
if ! [ "$1/blubatt.app" -ef "$HOME/Applications/blubatt.app" ]; then
  rm -rf "$HOME/Applications/blubatt.app"
  cp -R "$1/blubatt.app" "$HOME/Applications/blubatt.app"
fi
# plist 內路徑用 __HOME__ 佔位，安裝時換成實際家目錄
sed "s|__HOME__|$HOME|g" "$SRC/$LABEL.plist" > "$PLIST"
launchctl bootstrap "gui/$(id -u)" "$PLIST"
say "已安裝 blubatt，之後登入會自動啟動。鍵盤或滑鼠連上這台 Mac 後，電量會出現在選單列；沒有連線時不顯示任何東西。" \
  "blubatt is installed and will start automatically at login. The battery level appears in the menu bar once a keyboard or mouse is connected to this Mac; nothing is shown while none is connected."
