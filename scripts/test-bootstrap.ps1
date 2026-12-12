$ErrorActionPreference = 'Stop'
Set-Location (Split-Path $PSScriptRoot -Parent)
$version = 'v' + (& go run ./cmd/dozedesk version)
if ($LASTEXITCODE -ne 0) { throw 'Version unavailable' }
$arch = if ([System.Runtime.InteropServices.RuntimeInformation]::OSArchitecture.ToString() -eq 'Arm64') {'arm64'} else {'amd64'}
$name = "DozeDesk-$version-windows-$arch"
$work = Join-Path ([IO.Path]::GetTempPath()) ('dozedesk-test-' + [guid]::NewGuid().ToString('N'))
$folder = Join-Path $work $name
New-Item -ItemType Directory -Force $folder | Out-Null
try {
    & go build -o (Join-Path $folder 'dozedesk.exe') ./cmd/dozedesk
    if ($LASTEXITCODE -ne 0) { throw 'Build failed' }
    Copy-Item (Join-Path $folder 'dozedesk.exe') (Join-Path $folder 'dozedesk-agent.exe')
    $zip = Join-Path $work "$name.zip"
    Compress-Archive -Path $folder -DestinationPath $zip
    ((Get-FileHash $zip -Algorithm SHA256).Hash.ToLowerInvariant() + "  ./$name.zip") | Set-Content -Encoding ascii (Join-Path $work 'SHA256SUMS.txt')
    & ./scripts/bootstrap.ps1 -Version $version -ArchiveDir $work -VerifyOnly
    Add-Content -LiteralPath $zip -Value 'corrupt'
    $rejected = $false
    try { & ./scripts/bootstrap.ps1 -Version $version -ArchiveDir $work -VerifyOnly } catch {
        if ($_.Exception.Message -notlike '*SHA-256 mismatch*') { throw }
        $rejected = $true
    }
    if (!$rejected) { throw 'Corrupted archive was accepted' }
    Write-Output 'PASS: Windows bootstrap verifies valid archives and rejects a modified archive.'
} finally { Remove-Item -LiteralPath $work -Recurse -Force -ErrorAction SilentlyContinue }
