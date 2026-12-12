# Run from the extracted release or source directory. No silent firewall changes.
[CmdletBinding()]
param(
 [ValidateSet('lan','tailscale','both','')][string]$Mode = '',
 [string]$LanIP = '',
 [ValidateRange(1024,65535)][int]$Port = 18745,
 [switch]$AllowPrivateFirewall
)
$ErrorActionPreference = 'Stop'
Set-Location (Split-Path $PSScriptRoot -Parent)
if (Test-Path .\screenoff.exe) { $cli = (Resolve-Path .\screenoff.exe).Path }
else {
 if (!(Get-Command go -ErrorAction SilentlyContinue)) { throw 'Go 1.23+ is required for source builds. Alternatively use the release ZIP.' }
 New-Item -ItemType Directory -Force dist | Out-Null
 $env:CGO_ENABLED='0'
 & go build -trimpath -ldflags '-s -w' -o dist/screenoff.exe ./cmd/screenoff
 if ($LASTEXITCODE -ne 0) { throw 'CLI build failed' }
 & go build -trimpath -ldflags '-s -w -H=windowsgui' -o dist/screenoff-agent.exe ./cmd/screenoff
 if ($LASTEXITCODE -ne 0) { throw 'Agent build failed' }
 $cli = (Resolve-Path .\dist\screenoff.exe).Path
}
if ($AllowPrivateFirewall) {
 $identity = [Security.Principal.WindowsIdentity]::GetCurrent()
 $principal = [Security.Principal.WindowsPrincipal]::new($identity)
 if (!$principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) { throw 'Run elevated only if you explicitly request the Private-network firewall rule.' }
 if (Get-NetFirewallRule -Name 'ScreenOff-Private' -ErrorAction SilentlyContinue) { Remove-NetFirewallRule -Name 'ScreenOff-Private' }
 $agent = Join-Path $env:APPDATA 'ScreenOff\bin\screenoff-agent.exe'
 New-NetFirewallRule -Name 'ScreenOff-Private' -DisplayName 'ScreenOff (Private networks)' -Direction Inbound -Action Allow -Profile Private -Protocol TCP -LocalPort $Port -RemoteAddress LocalSubnet -Program $agent | Out-Null
}
$argsList = @('install','--port',"$Port")
if ($Mode) { $argsList += @('--mode',$Mode) }
if ($LanIP) { $argsList += @('--lan-ip',$LanIP) }
& $cli @argsList
if ($LASTEXITCODE -ne 0) { throw "ScreenOff installation failed ($LASTEXITCODE)" }
