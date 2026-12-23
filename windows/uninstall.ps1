# blubatt uninstall script (PowerShell 5.1).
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
        Say "錯誤：blubatt 沒有移除，任何東西都沒有改動。" "ERROR: blubatt was not removed, and nothing was changed."
        Say "這個 PowerShell 視窗是在別的應用程式裡執行的，改動只會影響該程式的私有位置，不是你真正的使用者資料夾。" "This PowerShell window is running inside another app, so changes would only affect that app's private storage instead of your real user folder."
        Say "請從開始功能表開啟「Windows PowerShell」，再執行一次這支腳本。" 'Open "Windows PowerShell" from the Start menu and run this script again.'
        exit 1
    }
}
Assert-RealFileSystem

# Try taskkill without /f first (sends WM_CLOSE so the app removes its tray icon); force-kill only if still running
# PowerShell 5.1 treats redirected stderr as a terminating error under 'Stop' (taskkill writes to stderr when blubatt is not running)
& { $ErrorActionPreference = 'Continue'; taskkill /im blubatt.exe 2>$null | Out-Null }
for ($i = 0; $i -lt 10 -and (Get-Process -Name blubatt -ErrorAction SilentlyContinue); $i++) { Start-Sleep -Milliseconds 300 }
Get-Process -Name blubatt -ErrorAction SilentlyContinue | Stop-Process -Force
Start-Sleep -Milliseconds 500

$run = 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Run'
Remove-ItemProperty -Path $run -Name 'blubatt' -ErrorAction SilentlyContinue
# Icon style choice
Remove-Item -Path 'HKCU:\Software\blubatt' -Recurse -Force -ErrorAction SilentlyContinue

$dir = Join-Path $env:LOCALAPPDATA 'blubatt'
if (Test-Path $dir) { Remove-Item -Path $dir -Recurse -Force }
# Verify through WMI, which MSIX package virtualization does not redirect.
$reg = [wmiclass]'root\default:StdRegProv'
$r = $reg.GetStringValue(2147483649, 'Software\Microsoft\Windows\CurrentVersion\Run', 'blubatt')
$runGone = ($r.ReturnValue -ne 0) -or (-not $r.sValue)
$exe = Join-Path $dir 'blubatt.exe'
$fileGone = -not (Get-WmiObject -Class CIM_DataFile -Filter ("Name='" + ($exe -replace '\\','\\') + "'"))
if (-not ($runGone -and $fileGone)) {
    Say "警告：無法確認移除成功（自動啟動項目已移除：$runGone，程式檔已移除：$fileGone）。" "WARNING: the removal could not be confirmed (startup entry removed: $runGone, program file removed: $fileGone)."
    Say "通常是因為 PowerShell 在別的應用程式裡執行。" "This usually means PowerShell is running inside another app."
    Say "請從開始功能表開啟「Windows PowerShell」，再執行一次這支腳本。" 'Open "Windows PowerShell" from the Start menu and run this script again.'
    exit 1
}
Say "blubatt 已移除。" "blubatt removed."
