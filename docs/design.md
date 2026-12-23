# blubatt 設計紀錄

這份文件是開發過程的設計與實測紀錄，給想了解實作或想貢獻的人看；使用方式請看 README。實測機型為 MX Keys S、MX Anywhere 3S、K850、M720 Triathlon；Windows 實測於 Windows 11，macOS 實測於 27.3.1（Apple 晶片），較早的實測（藍牙開關、睡眠喚醒、登入時自動啟動）在 27.2.1 上進行。

原則：第一性原理。逐項問「拿掉它，需求會壞嗎？」不會壞的就拿掉。

## 白話摘要

一個常駐的小工具：不開任何視窗，一眼看到「目前連在這台電腦上」的 Logitech 鍵盤與滑鼠還剩多少電；沒連線的就不顯示。電量值讀出來畫在系統匣或選單列：macOS 用作業系統公布的值（來自裝置的標準電池服務）；Windows 優先直接問裝置（Logitech HID++ 協定，只讀不改），因為 K850、M720 的標準電量實測不準。程式沒有設定檔，只記一個值（圖示樣式）：讀一次、畫一次。

## 需求

1. 一眼可見：**有連線才顯示、沒連線完全不顯示**（不顯示 `–` 或舊值）。Windows 要鍵盤、滑鼠各一個系統匣圖示。
2. Windows、macOS 原生輕量；不訂閱付費；Windows 版可在 Linux 交叉編譯；維護面最小。
3. 低電量通知已拿掉：≤20% 變紅即可（「數字加電量條」電量條變紅、「只顯示數字」整格變紅、「只顯示電池圖形」填色變紅）。
4. 裝置：MX Keys S、MX Anywhere 3S、M720 Triathlon、K850，皆藍牙直連，用 Logitech Flow 在 Windows 與 macOS 電腦間切換，同一時間只連一台主機。
5. 樣式：選單三選一「只顯示數字／數字加電量條／只顯示電池圖形」（英文 Number only／Number and bar／Battery graphic only），記住選擇、重開機沿用，預設「數字加電量條」。見下方「樣式」。
6. 語言：使用者看得到的介面文字依系統顯示語言，中文顯示繁體中文，其他一律英文。

## 已驗證事實

- Windows：DEVPKEY `{104EA319-6EE2-4701-BD47-8DDBF425BBE5} 2`（電量，Byte）；**`{83DA6326-97A6-4088-9453-A1923F573B29} 15`＝已連線旗標**（四台吻合；關機後 4 秒內翻 False、重連 4 秒內翻 True）；斷線後電量凍結成舊值，故必須先看旗標；`IsPresent`、`AlwaysShowDeviceAsConnected` 不可用。電量值只在改變時才更新。
- macOS：`pmset -g accps` 有電量；`ioreg`、`system_profiler`、公開 IOKit 都沒有；斷線 8 秒內該行消失；id 不穩用名稱；連線期間電量更新慢（但切換到本機時一出現就帶著當下的值，不需等待）；Flow 切換 Windows↔macOS 兩端反應 2–4 秒、互斥、電量值一致。
- Windows 標準電量不可全信：K850、M720 的 DEVPKEY 與 GATT 2A19 都回 100，HID++ feature `0x1000` 兩台都回 50（下一級 20、放電中）。兩台都不支援 `0x1001`、`0x1004`。MX 系列的標準電量隨使用變化且與設定頁一致。
- 排除：Options+／G HUB 私有介面、CoreBluetooth、逆向工程、WinRT。HID++ 原本排除，因上述實測改為 Windows 採用（唯讀）。

## 設計

**裝置類型（兩平台同一套名稱規則，轉大寫比對）**：鍵盤＝名稱含 `KEYS`／`KEYBOARD` 或 `K`＋數字開頭；滑鼠＝含 `MOUSE`／`ANYWHERE`／`MASTER` 或 `M`＋數字開頭；都不符（如 AirPods）不顯示。新裝置名稱不符規則時不會顯示，這種失敗看得出來，補一條規則即可（比 `ioreg PrimaryUsage`、`system_profiler` 更簡單）。

**樣式（兩平台）**

| 樣式 | Windows 系統匣（每裝置一格） | macOS 選單列（每裝置一段） |
|---|---|---|
| 數字加電量條（預設） | 深色圓角底、數字、下方電量條 | SF Symbols 圖示加數字、下方電量條，≤20% 加 ⚠ |
| 只顯示數字 | 方形深灰底、數字置中，≤20% 整格紅 | 圖示加數字，≤20% 加 ⚠，無電量條 |
| 只顯示電池圖形 | 深色圓角底、左字母 K／M、右直立圓角電量槽 | 直排 KBD／MSE、直立圓角電量槽；無數字、無 ⚠，百分比在 tooltip |

「只顯示電池圖形」的填色淺藍 (100,195,255)，由下往上，≤20% 改紅，0% 留一線；Windows 充電中不另加顏色，tooltip 照舊顯示「充電中」「已充飽」。Windows 沿用深色底板，不偵測主題；macOS 字母與外框用 `labelColor` 跟隨選單列。讀取失敗的 `?`、無裝置隱藏三種樣式行為一致（Windows 的 `?` 在「只顯示電池圖形」下畫成與「數字加電量條」相同的灰底圓角）。

儲存值 `number`／`numberAndBar`／`battery`：Windows 在 `HKCU\Software\blubatt` 的 `Style`（`uninstall.ps1` 移除；`--dump` 第一行印出讀到的值），macOS 在 UserDefaults（`dev.veva.blubatt`）的 `style`（`uninstall.sh` 移除）。缺少或不認得＝`numberAndBar`。啟動時讀一次，選單點選後立即寫入並重畫。

**語言（兩平台）**：啟動時判斷一次。Windows 取使用者偏好的顯示語言第一順位（`GetUserPreferredUILanguages`），macOS 取 `Locale.preferredLanguages` 第一順位；`zh` 開頭用繁體中文，其他（含讀取失敗）用英文。涵蓋選單、樣式名稱、「結束」、tooltip；字串直接寫在程式裡（`windows/text.go`、`macos/Render.swift`），不用多語系框架。建置、安裝、移除腳本與錯誤文字（含 `--dump`）同一規則：macOS 腳本讀 `AppleLanguages` 第一順位，PowerShell 讀 `Get-UICulture`，`windows/build.sh` 讀 locale，程式的錯誤文字用 `windows/text.go` 的 `say`；`.ps1` 存 UTF-8 BOM，PowerShell 5.1 才讀得到中文；`--dump` 的欄位名稱固定英文。

**取捨**：不做主題偵測、主題系統或樣式介面、自訂顏色、第四種樣式、其他設定值；代價是每個平台多兩段繪圖程式。

**Windows（Go，`CGO_ENABLED=0`、`x/sys/windows`，Linux 交叉編）**
- 讀值：`SetupDiGetClassDevsEx(nil,"BTHLE",0,DIGCF_ALLCLASSES|DIGCF_PRESENT,…)` 列舉 `BTHLE\DEV_…` 節點，以 `SetupDiGetDeviceProperty` 讀電量、旗標 15、`FriendlyName`；屬性不存在（`ERROR_NOT_FOUND`）略過。旗標為 True 才採用。
- HID++（`hidpp.go`／`hidpp_windows.go`，格式參照開源專案 Solaar）：只對已連線的鍵盤、滑鼠查。由裝置節點識別碼取藍牙位址，找同位址、VID `046D`、usage page `0xFF43`（輸入／輸出各 20 位元組）的 HID 介面；長報告 `0x11`、device index `0xFF`、software id `0x0D`。只送 Root.getFeature 與讀電量：依序 `0x1004`（function 1）、`0x1000`（function 0），回覆第一個位元組為百分比（0 或超過 100 視為無效；例外：`0x1000` 非放電狀態時回 0，狀態為充飽即視為 100）。每個請求時限 1 秒，在 UI 執行緒同步執行。Options+ 同時執行不受影響（實測）。
- 取值順序：HID++ 讀值；讀不到時 K850、M720 顯示 `?`（標準電量不可信），其他裝置改用標準電量。
- 陷阱：回傳型別可能是原始 `[]byte`（以 `%T` 在 Windows 實機確認，兩種型別都容錯）；布林真值是 `0xFF`，判斷寫「≠0」；電量只接受 0–100，超出視為讀取異常。
- 呈現：**固定兩格**——`uID=1` 鍵盤、`uID=2` 滑鼠（Win11 的「顯示在工作列」設定只需設一次，順序固定）。連線時顯示（圖示依樣式繪製；兩種有數字的樣式 100% 畫 `F`），斷線時以 `NIM_MODIFY` 設 `NIS_HIDDEN` 隱藏（不刪除，登記保留）。同類型連兩台時顯示電量較低者。tooltip（`szTip`）放裝置名稱、百分比，以及「充電中」或「已充飽」。
- 充電狀態：取自同一個 HID++ 電量回覆的第三個位元組，不多送請求。依 Linux 核心驅動 `drivers/hid/hid-logitech-hidpp.c`：兩個 feature 都是 1、2＝充電中，3＝充飽；4 在 `0x1000` 是慢速充電（充電中），在 `0x1004` 是充電錯誤（未充電）；其他值、回覆太短或讀取失敗＝未充電；例外：`0x1000` 充電中回報電量 0 時，電量視為讀不到，充電狀態仍保留。Solaar 對兩個 feature 共用一套值（4＝慢速充電），與核心驅動不同；這裡採核心驅動，因為它依 feature 分開定義。在 Logitech 公開的 `cpg-docs` 倉庫中沒有找到 `0x1004` 的規格。同類型多台時取顯示中那台。此行為沒有做過實機驗證。
- 每次輪詢先 `NIM_MODIFY`，失敗就 `NIM_ADD`（解決開機時工作列未就緒、explorer 重啟後圖示消失，取代 `TaskbarCreated` 處理）。每次換圖示對舊 `HICON` 呼叫 `DestroyIcon`（否則約兩週後撞 GDI 上限）。
- 讀取失敗（列舉出錯）：鍵盤格顯示灰色 `?`，不可偽裝成全部未連線。
- 單一執行緒：`main` 起始 `runtime.LockOSThread()`；視窗、訊息迴圈、`SetTimer`／`WM_TIMER` 同一執行緒，SetupAPI 在 `WM_TIMER` 內同步呼叫，不開 goroutine。`NOTIFYICONDATAW` 自行定義（`cbSize` 用 `unsafe.Sizeof`）。啟動先 `SetProcessDpiAwarenessContext(PER_MONITOR_AWARE_V2)`，圖示尺寸用 `GetSystemMetricsForDpi(SM_CXSMICON, dpi)`。
- 登入時自動啟動：HKCU `Run` 登錄值（由安裝腳本寫入）。**右鍵選單：「樣式」子選單與「結束 blubatt」**（`TrackPopupMenu`；與 macOS .app 對等）。圖示隱藏時無法點選，結束可用 `taskkill /im blubatt.exe`。
- **身份資訊**：以現成工具（如 `go-winres`）把圖示、版本資訊與 manifest（`PerMonitorV2` DPI 感知）嵌入 exe，工作管理員才顯示名稱與圖示；不自己手寫資源檔格式。
- 診斷：`--dump` 輸出純文字（供回報問題時比對；`-H=windowsgui` 無主控台，收不到輸出就另建除錯版）。

**macOS（原生 .app，Swift 單檔 AppKit）**
- 載體：`blubatt.app`（Info.plist 設 `LSUIElement`＝無 Dock 圖示、bundle id `dev.veva.blubatt`），安裝在 `~/Applications/`（免管理員）。原始碼 `macos/blubatt.swift` 在 macOS 上以 Command Line Tools 的 `swiftc -O -swift-version 5` 編譯，`macos/build.sh` 組出 .app 結構並 `codesign --force --sign -`（ad-hoc，免憑證）。自己建置、在本機安裝的 app 沒有 quarantine 標記，Gatekeeper 不擋。macOS 版在 Mac 上建置，原因：Swift 無法在 Linux 交叉編譯 macOS 程式；只需要 Command Line Tools。
- 讀值：`Process` 執行 `/usr/bin/pmset -g accps`（先 `readDataToEndOfFile()` 再 `waitUntilExit()`，幾毫秒，主執行緒同步即可）；解析為純函式：從右邊找 ` (id=` 切名稱、取百分比，套用名稱規則；第一行須為 `Now drawing from`，否則視為讀取異常。
- 呈現：`NSStatusItem` 的 `button.attributedTitle`（Parse 產出純文字如 `⌨80 🖱95`，由 `Render.swift` 依樣式轉成 attributed string；「數字加電量條」把每個裝置畫成一張高 18 點的圖，上為 SF Symbols 圖示加數字、下為橫向電量條），≤20% 加 `⚠`；同類型連兩台就都列出；讀取失敗顯示單一 `?`；**沒有任何連線裝置時 `statusItem.isVisible = false`（完全不顯示）**；有裝置再設回 true。`NSApp.setActivationPolicy(.accessory)`。選單：「樣式」子選單與「結束 blubatt」（.app 需要能正常結束）。`⌨`／`🖱`／`⚠` 兩種 emoji 字體不協調（實機驗證），已改為 SF Symbols（`keyboard`、`computermouse`、`exclamationmark.triangle`）圖示，圖示與數字顏色用 `labelColor` 於繪製時解析，自動跟隨選單列淺深色。
- 刷新：`Timer` 每 15 秒（單一常數）；啟動時立刻讀一次。
- 權限：純讀 `pmset` 與 NSStatusItem 不觸發任何 TCC 權限。
- 開機自啟：`~/Library/LaunchAgents/dev.veva.blubatt.plist`（`RunAtLoad`、`KeepAlive` 設為 `SuccessfulExit=false`：正常結束（選單「結束 blubatt」）不重啟，當掉或被訊號終止才重啟，指向 `~/Applications/blubatt.app/Contents/MacOS/blubatt`）；首次 `launchctl bootstrap gui/$(id -u) <plist>`，更新後 `launchctl kickstart -k gui/$(id -u)/dev.veva.blubatt`；launchd 以固定 Label 管理，天然單一實例。macOS 13+ 加入時會跳一次「已加入背景項目」通知（只是通知）。不用 SMAppService（暫無必要；改用時 ad-hoc 簽章 .app 能否註冊未驗證）。
- 陷阱：Swift 6 嚴格並行檢查使 Timer closure 改 UI 編譯不過，建置加 `-swift-version 5`。

**更新頻率**：電量無可靠事件，故輪詢；兩平台統一 **15 秒**（單一常數；讀一次只要幾毫秒，Flow 切換後顯示最慢 15 秒內跟上；實測 OS 層連線反應為 2–4 秒）。連線事件訂閱（CM_Register_Notification、藍牙通知）先不做，實測延遲不可接受再補。

**Flow 切換**：每台機器只顯示連在自己身上的裝置；不連在本機就不顯示。跨機同步顯示不做。手機不做。

## 簡化清單（已拿掉，需求不會壞）

低電量通知與去重狀態機、共用 Go package、macOS 的 SwiftBar 與 Go＋purego 方案（改為原生 Swift .app）、WinRT、圖示 golden PNG 與 fuzz 測試、`TaskbarCreated`、named mutex、除「樣式」「結束」外的選單項目、更新時間 tooltip、JSON 輸出、`ioreg`／`system_profiler` 類型判斷。

## 驗證

1. Windows：Linux 交叉建置，把執行檔放到 Windows 電腦；`--dump` 比對；GUI 以互動工作階段啟動目視確認。須測：explorer 殺掉後圖示回來、DPI 下數字清楚、睡眠喚醒、開機自啟、鍵鼠 Flow 雙向切換（兩台電腦都要測）、Win11 溢位區只需設一次（隱藏再顯示是否保留）、Smart App Control 是否擋未簽章 exe、旗標 15 在切到 Mac 與休眠後的行為、回傳型別（`%T`）。
2. macOS：在 Mac 上建置並安裝；繪圖檢查（`macos/RenderTest.swift`）；解析測試（`macos/ParseTest.swift` 讀 `testdata/pmset/*`，比對 `*.expected`，含格式異常；CLT 無 XCTest，用會 assert 的小執行檔）在 Mac 編譯執行；各狀態（兩台、只一台、都沒連、藍牙關）目視；環境變數 `BLUBATT_PMSET` 設成 `/bin/false` 時顯示 `?`；zh-TW 環境輸出格式確認；`kill -9` 後 launchd 重啟、重開機自動出現；無 Dock 圖示、無權限提示。
3. 最低驗收：(1) 不開視窗即可看到連在本機的鍵盤與滑鼠電量，數字與系統設定頁一致；(2) Flow 切走後本機該裝置的圖示／文字消失、切回自動出現；(3) 無需管理員權限、閒置 CPU 近 0。

## 不做

手機版、低電量通知、設定檔與設定畫面（只存樣式一個值）、歷史與圖表、Options+／G HUB 私有介面、macOS 端的 HID++、改裝置設定的 HID++ 指令、CoreBluetooth、WinRT、逆向工程、跨平台 UI 框架、共用程式庫、連線事件訂閱、跨機同步顯示、簽章憑證與公證、安裝程式與自動更新、樣式以外的持久化與遙測、用時間推斷連線、macOS 端的充電狀態（Windows 端用 HID++ 狀態欄位顯示；屬性 `…3` 實測無效）。

## 改變建議的條件

- 紅色提示不夠用、漏看低電量 → 補通知與去重。
- 旗標 15 在休眠或切換下不穩 → 先用 WinRT `ConnectionStatus` 確認真值，再評估是否在 Go 內呼叫 WinRT。
- 15 秒輪詢仍造成可感知延遲 → 補連線事件訂閱（先試把常數縮到 10 秒）。
- `pmset` 格式改變 → 先修解析；只有不再列出這些配件才改走 CoreBluetooth。
- Swift 在 Mac 上的建置因 CLT 更新而壞 → 修程式；不改回 Go＋purego。
- 名稱規則漏掉新裝置 → 補一條規則；若常發生才改用 `ioreg PrimaryUsage`。

## 實作決策

- 儲存庫結構：`windows/`（Go module）、`macos/`（`blubatt.swift`、`build.sh`、`ParseTest.swift`、`Info.plist`、LaunchAgent plist）、`testdata/`；建置產物 `dist/`（加進 `.gitignore`）；Go 版本與 module 路徑寫進 `go.mod`。
- 名稱規則會讓 Windows 上的 Microsoft Arc Mouse、Bluetooth Keyboard 也符合；接受現狀（同類型取電量較低者，tooltip 顯示裝置名稱），不另比對 VID。
- Windows exe 固定放 `%LOCALAPPDATA%\blubatt\blubatt.exe`（Win11 釘選設定綁路徑）；開機自啟以 HKCU `Run` 登錄值，由安裝腳本寫入。
- 圖示：內嵌 5×7 點陣字型，依 `SM_CXSMICON` 尺寸放大整數倍；0–99 顯示數字、100 顯示 `F`、`?` 灰底；深色圓角底 (32,32,36)、圓角外透明，上方白字、下方橫向電量條（灰軌道，填色依百分比：>40 綠、21–40 黃、≤20 紅；充電中藍，充飽維持百分比顏色；0% 也保留一小段）；`?` 為灰底、不畫電量條（以上為預設樣式，其他樣式見「樣式」）；以 PNG＋`CreateIconFromResourceEx` 產生（需自定義結構最少）。
- 錯誤：列舉出錯或讀屬性出現 `ERROR_NOT_FOUND` 以外錯誤＝整次讀取失敗，鍵盤格顯示 `?`；已連線且類型可判斷但電量不在 0–100，該格顯示 `?`。
- 啟動時立刻讀一次，不等第一次計時器。
- `--dump`：每台一行（名稱、類型、旗標 15、顯示電量 `battery`、標準電量 `std`、`%T`、`hidpp` 讀值／錯誤／`-` 未查、`charge` 充電狀態原始值／`-`），列出**全部**有電量屬性的節點含未連線者。
- macOS：輸出格式固定（一般 `⌨80 🖱95`、低電量 `⌨18⚠ 🖱95`、讀取失敗 `?`、無連線隱藏項目）；解析為純函式，`pmset` 路徑可由環境變數覆寫以便測試。

## 實作後的偏離與教訓

- **macOS 圖示**：設計寫「⌨80 🖱95」文字，實機發現 ⌨ 與 🖱 來自不同字體（小型單色符號與較大彩色 emoji），風格與高度不一致；改為 `Render.swift` 把標記字元換成 SF Symbols 的 `NSTextAttachment`，色彩用 `labelColor` 繪製時解析。`Parse` 與測試資料未動。
- **電量 GUID**：程式初版把電量屬性 GUID 的一個位元組打錯，會讀不到任何電量；單元測試測不到，審查抓出，現由 `props.go` 單一來源定義並有測試核對。
- **LaunchAgent KeepAlive**：初版無條件重啟，使選單「結束」失效；改為 `SuccessfulExit=false`（正常結束不重啟，當掉或被訊號終止才重啟）。
- **Windows 圖示順序**：由 Windows 依首次加入順序決定，不由程式控制；首次可在工作列拖曳調整（鍵盤左、滑鼠右），Windows 會記住。「其他系統匣圖示」清單兩個項目同名（Windows 以 exe 檔案說明命名）。
- **開機後約 4 分鐘才出現圖示**：Windows 對登錄檔 Run 項目錯開啟動，選擇接受，維持 HKCU Run。
- **MSIX 虛擬化（重要）**：從 MSIX 套件應用（例如某些桌面 app）內的 PowerShell 安裝時，檔案與 HKCU Run 會被透明轉向到套件私有目錄，真實位置不會有 blubatt。該環境的子行程本身**沒有套件身分**，`GetCurrentPackageFullName` 兩種環境都回 15700，無法偵測；改在安裝／移除腳本最前面以「寫入探針檔＋WMI（不受虛擬化影響）驗證」偵測，被虛擬化就中止且不動現有安裝，並保留安裝後 WMI 驗證當第二層。教訓：此類保護無法在 Linux 上測出，必須在 Windows 實機驗證。
- **不另做**：重開機後長時間睡眠、更長時間的洩漏取樣（目前兩輪藍牙開關與閒置 10 分鐘 handle／GDI／USER 全程持平，審查未發現洩漏）。
- **實測值**：Windows 連線旗標關機後 1–4 秒翻轉，藍牙關閉圖示約 7 秒內隱藏；Mac 藍牙關閉選單列項目 16 秒內消失、開啟約 12 秒回來；兩者與 15 秒輪詢一致。
- **標準電量固定回 100**：K850、M720 在工作列顯示兩個 `F`，實際為 50。初次驗證時只核對了 MX 兩台的 GATT 與設定頁（同一資料來源互相比對，無法發現裝置回報值不準）。改為 Windows 以 HID++ 為主。未驗證：MX 兩台的 HID++ 讀值（當時未連線）、睡眠喚醒當下的 HID++ 回應、每 15 秒查詢對裝置耗電的影響。

