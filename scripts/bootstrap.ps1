# Resolve the latest stable release once, verify SHA-256, then run its installer.
[CmdletBinding()]
param(
    [ValidatePattern('^(?:v[0-9]+\.[0-9]+\.[0-9]+)?$')][string]$Version = '',
    [ValidateSet('','lan','tailscale','both')][string]$Mode = '',
    [string]$LanIP = '',
    [ValidateRange(1024,65535)][int]$Port = 18745,
    [switch]$VerifyOnly,
    [string]$ArchiveDir = ''
)
$ErrorActionPreference = 'Stop'
if ($env:OS -ne 'Windows_NT') { throw 'Use bootstrap.sh on macOS.' }
try { $cpu = [System.Runtime.InteropServices.RuntimeInformation]::OSArchitecture.ToString() } catch { $cpu = '' }
if (!$cpu) { $cpu = $env:PROCESSOR_ARCHITEW6432 }
if (!$cpu) { $cpu = $env:PROCESSOR_ARCHITECTURE }
if ($cpu -eq 'X64') { $cpu = 'AMD64' }
switch ($cpu) {
    'AMD64' { $arch = 'amd64' }
    'ARM64' { $arch = 'arm64' }
    default { throw "Unsupported CPU: $cpu" }
}
if ($PSVersionTable.PSVersion.Major -lt 6) {
    [Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12
}
if (!$Version) {
    if ($ArchiveDir) { throw '-ArchiveDir requires -Version.' }
    $release = Invoke-RestMethod -Uri 'https://api.github.com/repos/yuanweize/DozeDesk/releases/latest' -Headers @{ 'User-Agent' = 'DozeDesk-Installer'; Accept = 'application/vnd.github+json' }
    $Version = [string]$release.tag_name
    if ($release.draft -or $release.prerelease -or $Version -notmatch '^v[0-9]+\.[0-9]+\.[0-9]+$') { throw 'No valid stable DozeDesk release available.' }
}
$brand = "DozeDesk"; $executable = "dozedesk"
if ($Version -match '^v0\.(1|2)\.\d+$' -or $Version -eq "v0.3.0") { $brand = "ScreenOff"; $executable = "screenoff" }
$name = "$brand-$Version-windows-$arch"
$base = "https://github.com/yuanweize/DozeDesk/releases/download/$Version"
$work = Join-Path ([IO.Path]::GetTempPath()) ('dozedesk-' + [guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $work | Out-Null
try {
    $zip = Join-Path $work "$name.zip"
    $manifest = Join-Path $work 'SHA256SUMS.txt'
    if ($ArchiveDir) {
        Copy-Item (Join-Path $ArchiveDir "$name.zip") $zip
        Copy-Item (Join-Path $ArchiveDir 'SHA256SUMS.txt') $manifest
    } else {
        Write-Host "Downloading DozeDesk $Version (Windows $arch)..."
        # Support Windows PowerShell 5.1 and PowerShell 7.
        if ($PSVersionTable.PSVersion.Major -lt 6) {
            [Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12
        }
        Invoke-WebRequest -UseBasicParsing -Uri "$base/$name.zip" -OutFile $zip
        Invoke-WebRequest -UseBasicParsing -Uri "$base/SHA256SUMS.txt" -OutFile $manifest
    }
    $pattern = '^([0-9a-fA-F]{64})\s+\*?(?:\./)?' + [regex]::Escape("$name.zip") + '$'
    $entries = @(Get-Content $manifest | Where-Object { $_ -match $pattern })
    if ($entries.Count -ne 1 -or $entries[0] -notmatch $pattern) { throw 'Missing or ambiguous SHA-256 entry.' }
    $expected = $Matches[1]
    if ((Get-FileHash -Algorithm SHA256 $zip).Hash -ne $expected) { throw 'SHA-256 mismatch; refusing to execute.' }
    Write-Host 'SHA-256 verified.'
    Expand-Archive -LiteralPath $zip -DestinationPath $work
    $folder = Join-Path $work $name
    $cli = Join-Path $folder "$executable.exe"
    $agent = Join-Path $folder "$executable-agent.exe"
    if (!(Test-Path -LiteralPath $cli -PathType Leaf) -or !(Test-Path -LiteralPath $agent -PathType Leaf)) { throw 'Release executable missing.' }
    $actualVersion = & $cli version
    if ($LASTEXITCODE -ne 0 -or $actualVersion -ne $Version.Substring(1)) { throw 'Release/binary version mismatch.' }
    if ($VerifyOnly) { Write-Host "Verified release $Version ($arch); no installation performed."; return }
    $installArgs = @('install')
    if ($PSBoundParameters.ContainsKey('Port')) { $installArgs += @('--port',"$Port") }
    if ($Mode) { $installArgs += @('--mode',$Mode) }
    if ($LanIP) { $installArgs += @('--lan-ip',$LanIP) }
    & $cli @installArgs
    if ($LASTEXITCODE -ne 0) { throw "DozeDesk installation failed ($LASTEXITCODE)." }
} finally {
    Remove-Item -LiteralPath $work -Recurse -Force -ErrorAction SilentlyContinue
}
