# blubatt uninstall script (PowerShell 5.1).
$ErrorActionPreference = 'Stop'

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
        Write-Host "ERROR: blubatt was not removed, and nothing was changed."
        Write-Host "This PowerShell window is running inside another app, so changes would only affect that app's private storage instead of your real user folder."
        Write-Host "Open `"Windows PowerShell`" from the Start menu and run this script again."
        exit 1
    }
}
Assert-RealFileSystem

# Try taskkill without /f first (sends WM_CLOSE so the app removes its tray icon); force-kill only if still running
taskkill /im blubatt.exe 2>$null | Out-Null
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
    Write-Host "WARNING: the removal could not be confirmed (startup entry removed: $runGone, program file removed: $fileGone)."
    Write-Host "This usually means PowerShell is running inside another app."
    Write-Host "Open `"Windows PowerShell`" from the Start menu and run this script again."
    exit 1
}
Write-Host "blubatt removed."
