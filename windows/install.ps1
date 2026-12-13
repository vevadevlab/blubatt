# blubatt install script (PowerShell 5.1). Run from the folder that contains blubatt.exe.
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
        Write-Host "ERROR: blubatt was not installed, and nothing was changed."
        Write-Host "This PowerShell window is running inside another app, so files would be saved to that app's private storage instead of your real user folder."
        Write-Host "Open `"Windows PowerShell`" from the Start menu and run this script again."
        exit 1
    }
}
Assert-RealFileSystem
$src = Join-Path $PSScriptRoot 'blubatt.exe'
if (-not (Test-Path $src)) { throw "blubatt.exe not found next to this script: $src" }

$dir = Join-Path $env:LOCALAPPDATA 'blubatt'
$exe = Join-Path $dir 'blubatt.exe'

# Stop any running copy first so the file can be replaced
# Try taskkill without /f first (sends WM_CLOSE so the app removes its tray icon); force-kill only if still running
taskkill /im blubatt.exe 2>$null | Out-Null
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
    Write-Host "ERROR: the installation could not be confirmed (startup entry ok: $runOk, program file present: $fileOk)."
    Write-Host "This usually means PowerShell is running inside another app."
    Write-Host "Open `"Windows PowerShell`" from the Start menu and run this script again."
    exit 1
}

Start-Process -FilePath $exe
Write-Host "Installed to $exe and started."
Write-Host "First time only: Settings > Personalization > Taskbar > Other system tray icons, turn on both blubatt entries."
Write-Host "No icon yet? An icon appears only while a keyboard or mouse is connected to this PC. After signing in, Windows may take a few minutes to start blubatt."
