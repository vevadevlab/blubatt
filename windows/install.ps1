# blubatt install script (PowerShell 5.1). Run from the folder that contains blubatt.exe.
$ErrorActionPreference = 'Stop'

# Messages follow the Windows display language: Traditional Chinese for Chinese, English otherwise.
$zh = (Get-UICulture).Name -like 'zh*'
function Say([string]$z, [string]$e) { if ($zh) { Write-Host $z } else { Write-Host $e } }

# Probe the real file system through WMI (not redirected by MSIX package virtualization).
# Runs before anything is touched; exits if the write did not reach the real location.
function Assert-RealFileSystem {
    $probePath = Join-Path $env:LOCALAPPDATA ('blubatt-probe-' + [guid]::NewGuid().ToString('N') + '.tmp')
    $visible = $false
    try {
        Set-Content -Path $probePath -Value 'probe'
        $visible = [bool](Get-WmiObject -Class CIM_DataFile -Filter ("Name='" + ($probePath -replace '\\','\\') + "'"))
    } finally {
        Remove-Item -Path $probePath -Force -ErrorAction SilentlyContinue
    }
    if (-not $visible) {
        Say "錯誤：blubatt 沒有安裝，任何東西都沒有改動。" "ERROR: blubatt was not installed, and nothing was changed."
        Say "這個 PowerShell 視窗是在別的應用程式裡執行的，檔案會存到該程式的私有位置，不是你真正的使用者資料夾。" "This PowerShell window is running inside another app, so files would be saved to that app's private storage instead of your real user folder."
        Say "請從開始功能表開啟「Windows PowerShell」，再執行一次這支腳本。" 'Open "Windows PowerShell" from the Start menu and run this script again.'
        exit 1
    }
}
Assert-RealFileSystem
$src = Join-Path $PSScriptRoot 'blubatt.exe'
if (-not (Test-Path $src)) { throw $(if ($zh) { "這支腳本旁邊找不到 blubatt.exe：$src" } else { "blubatt.exe not found next to this script: $src" }) }

$dir = Join-Path $env:LOCALAPPDATA 'blubatt'
$exe = Join-Path $dir 'blubatt.exe'

# Stop any running copy first so the file can be replaced
# Try taskkill without /f first (sends WM_CLOSE so the app removes its tray icon); force-kill only if still running
# PowerShell 5.1 treats redirected stderr as a terminating error under 'Stop' (taskkill writes to stderr when blubatt is not running)
& { $ErrorActionPreference = 'Continue'; taskkill /im blubatt.exe 2>$null | Out-Null }
for ($i = 0; $i -lt 10 -and (Get-Process -Name blubatt -ErrorAction SilentlyContinue); $i++) { Start-Sleep -Milliseconds 300 }
Get-Process -Name blubatt -ErrorAction SilentlyContinue | Stop-Process -Force
Start-Sleep -Milliseconds 500

New-Item -ItemType Directory -Force -Path $dir | Out-Null
Copy-Item -Path $src -Destination $exe -Force

# Start at logon
$run = 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Run'
Set-ItemProperty -Path $run -Name 'blubatt' -Value ('"' + $exe + '"')

# Verify through WMI, which MSIX package virtualization does not redirect.
# If the file or Run value only exists in the virtualized copy, this fails.
$expectedRun = '"' + $exe + '"'
$reg = [wmiclass]'root\default:StdRegProv'
$r = $reg.GetStringValue(2147483649, 'Software\Microsoft\Windows\CurrentVersion\Run', 'blubatt')
$runOk = ($r.ReturnValue -eq 0) -and ($r.sValue -eq $expectedRun)
$fileOk = [bool](Get-WmiObject -Class CIM_DataFile -Filter ("Name='" + ($exe -replace '\\','\\') + "'"))
if (-not ($runOk -and $fileOk)) {
    Say "錯誤：無法確認安裝成功（自動啟動項目正確：$runOk，程式檔存在：$fileOk）。" "ERROR: the installation could not be confirmed (startup entry ok: $runOk, program file present: $fileOk)."
    Say "通常是因為 PowerShell 在別的應用程式裡執行。" "This usually means PowerShell is running inside another app."
    Say "請從開始功能表開啟「Windows PowerShell」，再執行一次這支腳本。" 'Open "Windows PowerShell" from the Start menu and run this script again.'
    exit 1
}

Start-Process -FilePath $exe
Say "已安裝到 $exe 並啟動。" "Installed to $exe and started."
Say "首次使用：到「設定 > 個人化 > 工作列 > 其他系統匣圖示」，把兩個 blubatt 項目都打開。" "First time only: Settings > Personalization > Taskbar > Other system tray icons, turn on both blubatt entries."
Say "還沒看到圖示？只有鍵盤或滑鼠連上這台電腦時才會出現。登入 Windows 後，blubatt 可能要幾分鐘才啟動。" "No icon yet? An icon appears only while a keyboard or mouse is connected to this PC. After signing in, Windows may take a few minutes to start blubatt."
