# blubatt

**鍵盤、滑鼠還剩多少電，直接顯示在 Windows 系統匣或 macOS 選單列。**

繁體中文 · [English](#english)

blubatt 是給 Logitech 藍牙鍵盤、滑鼠用的極小桌面工具。電量數字常駐在畫面角落，不必打開 Logi Options+ 或系統設定去查；裝置沒連在這台電腦上就不顯示。沒有設定畫面、沒有通知、不連網、不改裝置設定。免費，開放原始碼（MIT）。

blubatt 是非官方的獨立專案，與 Logitech 沒有隸屬、贊助或背書關係。

> ### 💛 支持 blubatt
>
> blubatt 免費、沒有廣告，原始碼全部公開。如果它幫你省下了時間，而你也願意贊助，對我們是很大的鼓勵。贊助完全自由，不贊助也能使用全部功能。謝謝你。
>
> **[☕ 在 Ko-fi 請我們喝杯咖啡](https://ko-fi.com/vevadev)**

<img src="assets/blubatt-windows-tray.png" width="240" alt="Windows 系統匣：鍵盤與滑鼠各一格電量數字"> <img src="assets/macos-menubar.png" width="284" alt="macOS 選單列：鍵盤與滑鼠圖示加電量數字">

Windows 系統匣（左）與 macOS 選單列（右）：數字為電量百分比。

**狀態：0.1.0。** 在 MX Keys S、MX Anywhere 3S、K850、M720 Triathlon 四款裝置上實際使用中；其他機型沒有測過。目前沒有預先編譯的下載檔，要[從原始碼建置](#安裝)。

## 你會看到什麼

| 情況 | Windows 系統匣 | macOS 選單列 |
|---|---|---|
| 一般 | 鍵盤、滑鼠各一格，深灰底白字的電量數字 | 鍵盤、滑鼠圖示各帶一個電量數字 |
| 電量 100% | 顯示 `F` | 顯示 100 |
| 電量 20% 以下 | 圖示變紅 | 數字旁加警示符號 |
| 讀不到電量 | 顯示 `?` | 顯示 `?` |
| 裝置沒連在這台電腦 | 不顯示 | 不顯示 |
| 同類型連了兩台 | 顯示電量較低的那一台 | 兩台都列出 |

每 15 秒更新一次。Windows 上把滑鼠停在圖示上，會顯示裝置名稱與百分比。用 Logitech Flow 把鍵鼠切到另一台電腦時，這台的圖示會自動消失，切回來自動出現。

## 支援範圍

- **只支援藍牙直連。** blubatt 只找藍牙裝置（Windows）或讀取系統的配件清單（macOS）；透過 Logi Bolt 或 Unifying 接收器連線的裝置沒有測過，預期不會顯示。
- **實測機型**：MX Keys S、MX Anywhere 3S、K850、M720 Triathlon。
- **其他機型**：blubatt 用裝置名稱判斷鍵盤或滑鼠（名稱含 Keys、Keyboard、Mouse、Anywhere、Master，或是 K、M 加數字開頭）。名稱符合的其他藍牙鍵盤、滑鼠（包含其他廠牌）也可能顯示，但沒有測過；名稱不符合的不會顯示。耳機、手寫筆等其他裝置不顯示。
- **系統**：Windows 10／11，64 位元（只在 Windows 11 實測）。macOS 版在自己的 Mac 上建置後使用；實測的 macOS 版本沒有記錄。
- 不需要安裝 Logi Options+，也可以和它同時執行（在上述四款裝置、Windows 上實測）。blubatt 只讀電量，不讀寫 Logi Options+ 的檔案，也不改裝置設定。

## 安裝

目前沒有預先編譯的下載檔，請依下列說明自行從原始碼編譯。

### Windows

需要：Go 1.27.4 以上、[go-winres](https://github.com/tc-hib/go-winres)，以及能執行 bash 的環境（建置腳本只在 Linux 上實測）。

1. 建置：`cd windows && ./build.sh`，產物在倉庫根目錄的 `dist/`：`blubatt.exe`，以及回報問題時用的 `blubatt-console.exe`。
2. 把 `dist/blubatt.exe`、`windows/install.ps1`、`windows/uninstall.ps1` 放進 Windows 電腦的同一個資料夾。
3. 從開始功能表開啟「Windows PowerShell」，在那個資料夾執行：
   `powershell -ExecutionPolicy Bypass -File .\install.ps1`
   `-ExecutionPolicy Bypass` 只對這一次執行有效，不會更改系統的執行原則；`install.ps1`、`uninstall.ps1` 都是純文字，可以先打開看內容。
   請不要用其他應用程式內建的終端機執行，原因見 [windows/DEPLOY.md](windows/DEPLOY.md)。
4. 只需要做一次：到「設定＞個人化＞工作列＞其他系統匣圖示」，把 blubatt 的兩個項目都打開。圖示順序可以直接在工作列上拖曳，Windows 會記住。

安裝不需要系統管理員權限，之後登入會自動啟動。

### macOS

需要：Command Line Tools（`xcode-select --install`）。

1. 在 Mac 上取得原始碼（`git clone` 或下載壓縮檔）。
2. 建置：`bash macos/build.sh <輸出目錄>`
3. 安裝：`bash macos/install.sh <輸出目錄>`

程式會裝到 `~/Applications/`，之後開機自動啟動，不需要管理員權限。blubatt 只讀系統已有的電量資訊，不需要藍牙、輔助使用等任何權限。macOS 13 以上在安裝時會跳出「已加入背景項目」的系統通知，這是開機自動啟動的正常提示。

### 裝好之後

- 圖示只在鍵盤或滑鼠連上這台電腦時出現。裝完什麼都沒看到，先確認裝置是用藍牙連在這台電腦上。
- 結束程式：Windows 在圖示上按右鍵選「結束 blubatt」；macOS 點選單列上的電量，選「結束 blubatt」。
- 移除：Windows 執行 `powershell -ExecutionPolicy Bypass -File .\uninstall.ps1`；macOS 執行 `bash macos/uninstall.sh`。兩者都會移除程式與開機自動啟動的設定。

完整步驟與驗證方式見 [windows/DEPLOY.md](windows/DEPLOY.md)、[macos/DEPLOY.md](macos/DEPLOY.md)。

## 常見狀況

| 狀況 | 原因與做法 |
|---|---|
| Windows 重開機後沒看到圖示 | Windows 會把開機啟動的程式錯開執行，登入後可能要等幾分鐘圖示才出現（實測約 4 分鐘）。 |
| Windows 裝好了，系統匣沒有圖示 | 確認「其他系統匣圖示」裡兩個項目都已打開，且鍵鼠連在這台電腦上。 |
| macOS 選單列沒有顯示 | 沒有連線的鍵鼠時本來就不顯示。如果有用選單列收合工具（Thaw、Bartender、Ice 等），把 blubatt 設成「永遠顯示」。 |
| 顯示 `F` | 電量 100%（只有 Windows 版）。 |
| 顯示 `?` | 這次沒讀到電量，15 秒後會再讀一次。K850、M720 在 Windows 上讀不到時會持續顯示 `?`，不會退回不準的數值。 |
| 數字和另一台電腦或 Logi Options+ 顯示的不一樣 | 電量由裝置與作業系統各自更新，時間點不同。macOS 在裝置連線期間不會更新數值，重新連線後才刷新。 |
| Windows 找不到圖示可以結束程式 | 在 PowerShell 執行 `taskkill /im blubatt.exe`。 |

回報問題請到 [Issues](https://github.com/vevadevlab/blubatt/issues)，並附上：Windows 版 `blubatt-console.exe --dump` 的輸出，或 macOS 的 `pmset -g accps` 輸出，以及裝置型號與作業系統版本。Issues 是公開的。Windows 的輸出會列出這台電腦上所有回報電量的藍牙裝置名稱（不只鍵盤、滑鼠，也包含沒連線的）；macOS 的輸出會列出系統電源清單中的所有項目，包含這台 Mac 的電池與其他配件（例如耳機）。貼出來之前請先看一眼，把不想公開的名稱刪掉。

## 已知限制

目前沒有的：

- 不顯示是否正在充電，也沒有低電量通知（低電量時只有圖示變紅或加警示符號）。
- 沒有自動更新；要更新就重新建置、重新執行安裝腳本。
- 程式沒有程式碼簽章，也沒有公證。自己建置、在本機安裝不受影響；如果執行檔是從別處下載或由別人傳來的，Windows SmartScreen 或 macOS Gatekeeper 可能會擋下。
- K850、M720 在 Windows 上顯示的是分級值（例如 50，下一級 20），不是連續百分比。

還沒驗證的：

- 透過 Logi Bolt、Unifying 接收器連線的裝置（見「支援範圍」）。
- K850、M720 在 Mac 上用的是系統提供的數值，可能顯示偏高。
- MX Keys S、MX Anywhere 3S：Windows 版會先向裝置查詢（HID++），查得到就顯示那個值；這兩款的 HID++ 讀值沒有和其他來源比對過。查不到時才改用系統提供的標準電量，這個值實測與設定頁一致。
- Windows 版每 15 秒向裝置查詢一次電量，對裝置耗電的影響沒有量測過。
- 睡眠喚醒只測過短時間（Mac 約 10 秒、Windows 約 64 秒），更長時間的睡眠沒測過。

## 運作方式

| | Windows | macOS |
|---|---|---|
| 語言 | Go（純 Go，`CGO_ENABLED=0`） | Swift 單檔 AppKit |
| 電量來源 | 以 HID++ 唯讀查詢裝置（feature `0x1004`／`0x1000`）；查不到時改用藍牙裝置的標準電量屬性 | 內建指令 `pmset -g accps` |
| 是否連線 | 藍牙裝置的連線屬性 | 裝置有沒有出現在 `pmset` 清單 |
| 開機自動啟動 | 目前使用者的 `Run` 登錄值 | LaunchAgent |

Windows 版採用 HID++ 的原因：K850、M720 的標準電量屬性固定回報 100，不能用。blubatt 只送出「查功能」與「讀電量」兩種請求，不送任何會改變裝置設定的指令。設計與實測紀錄見 [docs/design.md](docs/design.md)。

### 目錄與測試

- `windows/`：Windows 版原始碼、建置與安裝腳本。測試：`cd windows && go test ./...`
- `macos/`：macOS 版原始碼、建置與安裝腳本。解析測試的執行方式見 [macos/DEPLOY.md](macos/DEPLOY.md)。
- `testdata/pmset/`：`pmset` 輸出的測試資料（已去識別）。
- [docs/design.md](docs/design.md)：設計與實測紀錄。

## 商標與非官方聲明

blubatt 是獨立的開源專案，不是 Logitech 的產品，與 Logitech 沒有隸屬、贊助或背書關係。Logitech、Logi、Logi Options+、Logitech Flow、MX Keys、MX Anywhere、Logi Bolt、Unifying 及其他 Logitech 產品名稱，是 Logitech 的商標或註冊商標；Windows 是 Microsoft 的商標；macOS、AirPods 是 Apple 的商標；其他名稱屬於各自的所有人。本文提到這些名稱，只是為了說明 blubatt 與哪些產品搭配使用。blubatt 不含 Logitech 的任何程式碼，也不讀寫 Logi Options+ 的檔案。

## 授權

MIT，Copyright (c) 2026 VEVA DEV contributors，見 [LICENSE](LICENSE)。第三方元件見 [NOTICE](NOTICE)。

## 💛 謝謝你用 blubatt

blubatt 由 VEVA DEV 開發與維護，免費提供。如果它對你有幫助，而你也願意贊助，對我們是很大的鼓勵，也讓我們更有動力繼續改進。贊助完全自由，不贊助也能使用全部功能；回報問題、分享給需要的人，同樣是很大的幫助。

**[☕ 在 Ko-fi 請我們喝杯咖啡](https://ko-fi.com/vevadev)**

## English

**blubatt shows the battery level of your Logitech Bluetooth keyboard and mouse in the Windows system tray or the macOS menu bar.** No need to open Logi Options+ or system settings to check. A device that is not connected to this computer is not shown. No settings, no notifications, no network access; it only reads the battery level and never changes device settings. Free and open source (MIT). The interface and documentation are in Traditional Chinese.

blubatt is an unofficial, independent project. It is not affiliated with, sponsored by or endorsed by Logitech.

<img src="assets/blubatt-windows-tray.png" width="240" alt="Windows system tray: one battery-level number each for keyboard and mouse"> <img src="assets/macos-menubar.png" width="284" alt="macOS menu bar: keyboard and mouse icons with battery-level numbers">

Windows system tray (left) and macOS menu bar (right): the numbers are battery percentages.

- **Bluetooth only.** Devices connected through a Logi Bolt or Unifying receiver have not been tested and are not expected to show up.
- **Tested with** MX Keys S, MX Anywhere 3S, K850 and M720 Triathlon. Other Bluetooth keyboards and mice may show up if their name matches the built-in rules, but they are untested.
- **Windows** (10/11, 64-bit; tested on Windows 11 only): one tray icon each for keyboard and mouse, with the percentage drawn on it. `F` means 100%, a red icon means 20% or less, `?` means the level could not be read.
- **macOS**: keyboard and mouse symbols with the percentage in the menu bar; a warning symbol at 20% or less. Built and used on your own Mac; the macOS version used for testing was not recorded.
- **Known limits:** no charging indicator and no low-battery notification; K850 and M720 report coarse levels on Windows (for example 50, then 20) rather than a continuous percentage; the HID++ readings that blubatt shows for MX Keys S and MX Anywhere 3S have not been checked against another source; the effect of the 15-second battery query on device battery life (Windows) has not been measured; the programs are not code-signed and there is no auto-update.

### Install (build from source; there are no prebuilt downloads)

Windows: needs Go 1.27.4 or later, [go-winres](https://github.com/tc-hib/go-winres) and a bash environment (the build script has only been tested on Linux).

1. `cd windows && ./build.sh`. The output goes to `dist/` at the repository root.
2. Copy `dist/blubatt.exe`, `windows/install.ps1` and `windows/uninstall.ps1` into one folder on the Windows PC.
3. Open "Windows PowerShell" from the Start menu and run `powershell -ExecutionPolicy Bypass -File .\install.ps1` in that folder. `-ExecutionPolicy Bypass` applies to this one run only and does not change the system policy; both scripts are plain text you can read first.
4. Once only: Settings > Personalization > Taskbar > Other system tray icons, turn on both blubatt entries.

macOS: needs the Command Line Tools (`xcode-select --install`).

1. `bash macos/build.sh <output folder>`
2. `bash macos/install.sh <output folder>`

macOS 13 or later shows a "Background Items Added" notification during installation; this is the normal notice for a program that starts at login.

To remove: run `uninstall.ps1` on Windows (same way as `install.ps1`), `bash macos/uninstall.sh` on macOS. The only menu item, "結束 blubatt", means "Quit blubatt". To report a problem, open an issue at [Issues](https://github.com/vevadevlab/blubatt/issues) and attach the output of `blubatt-console.exe --dump` (Windows; the file is in `dist/` next to `blubatt.exe`) or `pmset -g accps` (macOS). On Windows the output lists the names of all Bluetooth devices that report a battery level, including ones that are not connected; on macOS it lists every item in the system power list, including the Mac's own battery and other accessories such as earphones. Issues are public, so remove any names you do not want to share. More detail (in Traditional Chinese): [windows/DEPLOY.md](windows/DEPLOY.md), [macos/DEPLOY.md](macos/DEPLOY.md).

Logitech, Logi, Logi Options+, Logitech Flow, MX Keys, MX Anywhere, Logi Bolt, Unifying and other Logitech product names are trademarks or registered trademarks of Logitech. Windows is a trademark of Microsoft; macOS and AirPods are trademarks of Apple. Other names belong to their respective owners. They are used here only to say which devices blubatt works with.

**[☕ Buy us a coffee on Ko-fi](https://ko-fi.com/vevadev)**
