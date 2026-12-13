#!/bin/bash
# 移除：停止 LaunchAgent、移除 plist、~/Applications/blubatt.app 與偏好檔
set -euo pipefail
LABEL=dev.veva.blubatt
launchctl bootout "gui/$(id -u)/$LABEL" 2>/dev/null || true
rm -f "$HOME/Library/LaunchAgents/$LABEL.plist"
rm -rf "$HOME/Applications/blubatt.app"
# AppKit 會把 NSStatusItem 的位置與可見旗標寫進偏好檔；網域不存在時 defaults delete 會失敗，故用 || true。
# 先 defaults delete（經 cfprefsd，避免快取把內容寫回），再 rm 殘留的 plist 檔。
defaults delete "$LABEL" 2>/dev/null || true
rm -f "$HOME/Library/Preferences/$LABEL.plist"
echo "已移除 blubatt（程式、開機自動啟動與偏好設定）。"
