# macOS 部署

需求：Mac 已有 Command Line Tools（含 swiftc）。腳本訊息跟系統語言走：中文顯示繁體中文，其他顯示英文。

1. 在 Mac 上取得原始碼（`git clone` 或下載壓縮檔）。
2. 建置：`bash macos/build.sh <輸出目錄>`，產出 `<輸出目錄>/blubatt.app`（ad-hoc 簽章）。
3. 安裝：`bash macos/install.sh <輸出目錄>`，複製到 `~/Applications/`，登入時自動啟動；從選單結束後不會自己再跑起來。
4. 更新：重跑步驟 2、3。
5. 移除：`bash macos/uninstall.sh`（會刪除程式、登入時自動啟動設定與偏好設定）。

解析測試（需 `testdata/pmset/`）：
`swiftc -swift-version 5 -parse-as-library macos/Parse.swift macos/ParseTest.swift -o parsetest && ./parsetest testdata/pmset`

繪圖測試（檢查三種樣式、電量條顏色與長度、淺深色可見與高度，並輸出 PNG）：
`swiftc -swift-version 5 -parse-as-library macos/Parse.swift macos/Render.swift macos/RenderTest.swift -o rendertest && ./rendertest testdata/pmset <輸出目錄>`

樣式存在 UserDefaults：`defaults read dev.veva.blubatt style`（值為 `number`／`numberAndBar`／`battery`；沒有值＝「數字加電量條」）。

診斷：以環境變數 `BLUBATT_PMSET` 指定替代的 pmset 路徑（例如 `/bin/false` 應顯示 `?`）。

選單列收合工具：Mac 若使用 Thaw、Bartender、Ice 等選單列收合工具，需把 blubatt 設成「永遠顯示」，否則預設會被收進「«」收合區。
