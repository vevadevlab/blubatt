#!/bin/bash
# 移除：停止 LaunchAgent、移除 plist、~/Applications/blubatt.app 與偏好檔
set -euo pipefail
# 訊息語言跟 app 一致：系統偏好語言第一順位是中文用繁體中文，其他一律英文。
case "$(defaults read -g AppleLanguages 2>/dev/null | sed -n 2p | tr -d ' ",')" in zh*) zh=1 ;; *) zh= ;; esac
say() { if [ -n "$zh" ]; then echo "$1"; else echo "$2"; fi; }
LABEL=dev.veva.blubatt
launchctl bootout "gui/$(id -u)/$LABEL" 2>/dev/null || true
rm -f "$HOME/Library/LaunchAgents/$LABEL.plist"
rm -rf "$HOME/Applications/blubatt.app"
# AppKit 會把 NSStatusItem 的位置與可見旗標寫進偏好檔；網域不存在時 defaults delete 會失敗，故用 || true。
# 先 defaults delete（經 cfprefsd，避免快取把內容寫回），再 rm 殘留的 plist 檔。
defaults delete "$LABEL" 2>/dev/null || true
rm -f "$HOME/Library/Preferences/$LABEL.plist"
say "已移除 blubatt（程式、登入時自動啟動與偏好設定）。" "blubatt has been removed (app, start at login and preferences)."
