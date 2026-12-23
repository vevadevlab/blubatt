# blubatt Windows 部署

> 請從開始功能表開啟「Windows PowerShell」來執行安裝與移除。不要用其他桌面應用程式內建的終端機：有些應用程式是套件形式，在裡面執行時檔案與登錄設定會被寫到該應用程式的私有位置，blubatt 看起來裝好了，重開機卻不會自動啟動。安裝腳本會自動檢查，發現這種情況會直接停止，不會改到任何東西。技術細節見 `docs/design.md`。

## 路徑

- 安裝位置：`%LOCALAPPDATA%\blubatt\blubatt.exe`（Win11 的系統匣顯示設定綁這個路徑，不要換位置）
- 開機自啟：`HKCU\Software\Microsoft\Windows\CurrentVersion\Run` 的 `blubatt` 值
- 建置：在 Linux 的 `windows/` 執行 `./build.sh`（需要 Go 與 go-winres），產物在倉庫根目錄的 `dist/`（`blubatt.exe`、`blubatt-console.exe`）

## 安裝

1. 把 `dist\blubatt.exe`、`windows\install.ps1`、`windows\uninstall.ps1` 放在 Windows 電腦的同一個資料夾。
2. PowerShell 執行：`powershell -ExecutionPolicy Bypass -File .\install.ps1`（會先結束舊的、複製、寫入開機自啟、啟動）。
3. 首次須到 設定＞個人化＞工作列＞其他系統匣圖示，打開 blubatt（兩格都要）。只需設一次。
4. 驗證安裝成功（在一般 PowerShell／cmd）：
   - `reg query HKCU\Software\Microsoft\Windows\CurrentVersion\Run /v blubatt` 應列出 `blubatt` 值，指向 `%LOCALAPPDATA%\blubatt\blubatt.exe`。
   - `dir %LOCALAPPDATA%\blubatt\blubatt.exe`（PowerShell 用 `Test-Path $env:LOCALAPPDATA\blubatt\blubatt.exe`）應存在。
   - 兩項都成立才算裝好；任一項不成立，多半是在套件環境內執行，請改用一般 PowerShell 重跑。

圖示順序由 Windows 決定，首次可在工作列直接拖曳調整（鍵盤在左、滑鼠在右），Windows 會記住。

## 移除

`powershell -ExecutionPolicy Bypass -File .\uninstall.ps1`（結束行程、刪除開機自啟值、樣式設定 `HKCU\Software\blubatt` 與資料夾）。

## 注意

- 不要手動另開第二份 blubatt.exe；要重啟就重跑 `install.ps1`。
- 圖示隱藏時無法右鍵結束，可用 `taskkill /im blubatt.exe`。

## 樣式與語言

樣式存在 `HKCU\Software\blubatt` 的 `Style`（`number`／`numberAndBar`／`battery`；沒有值＝「數字加電量條」）。選單與滑鼠停留提示的文字依 Windows 顯示語言：中文顯示繁體中文，其他一律英文；安裝、移除腳本的訊息與錯誤文字（含 `--dump`）也是同一規則；建置腳本 `build.sh` 看執行環境的語系設定（`LC_ALL`、`LC_MESSAGES`、`LANG`）。

## 診斷

`blubatt-console.exe --dump`：以純文字列出目前的樣式（第一行 `style=`）、藍牙節點、連線旗標與電量（顯示值 `battery`、系統標準值 `std`、HID++ 讀值或錯誤 `hidpp`、充電狀態原始值 `charge`）（正式版沒有主控台，收不到輸出）。

## 注意：開機後圖示延遲出現

Windows 會把這類開機啟動項目錯開執行，實測登入後約 4 分鐘圖示才出現。這是 Windows 的行為，不是程式問題。
