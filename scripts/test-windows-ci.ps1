# Integration smoke test for disposable GitHub-hosted Windows VMs only.
# No display sleep, firewall changes, privileges, or real user data.
$ErrorActionPreference = 'Stop'
if ($env:GITHUB_ACTIONS -ne 'true') { throw 'Run this script only on a disposable GitHub Actions runner.' }
$runKey = 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Run'
if ((Get-ItemProperty -Path $runKey -Name ScreenOff -ErrorAction SilentlyContinue)) {
    throw 'Existing ScreenOff autostart detected; refuse to overwrite.'
}
$root = Join-Path $env:RUNNER_TEMP ("screenoff-ci-" + [guid]::NewGuid().ToString('N'))
$oldAppData = $env:APPDATA
New-Item -ItemType Directory -Force $root | Out-Null
$env:APPDATA = Join-Path $root 'AppData'
New-Item -ItemType Directory -Force $env:APPDATA | Out-Null
$cli = Join-Path $root 'screenoff.exe'
$agent = Join-Path $root 'screenoff-agent.exe'
$installed = $false
try {
    & go build -trimpath -ldflags '-s -w' -o $cli ./cmd/screenoff
    if ($LASTEXITCODE -ne 0) { throw 'Windows CLI build failed' }
    & go build -trimpath -ldflags '-s -w -H=windowsgui' -o $agent ./cmd/screenoff
    if ($LASTEXITCODE -ne 0) { throw 'Windows agent build failed' }
    & $cli install --mode lan --no-pair --port 18745
    if ($LASTEXITCODE -ne 0) { throw 'Windows install or health check failed' }
    $installed = $true
    $registered = (Get-ItemProperty -Path $runKey -Name ScreenOff).ScreenOff
    if (-not $registered.Contains($env:APPDATA)) { throw 'Unexpected autostart command' }
    $cfg = Get-Content -Raw (Join-Path $env:APPDATA 'ScreenOff\config.json') | ConvertFrom-Json
    $url = 'http://' + $cfg.endpoints[0].ip + ':' + $cfg.port
    $headers = @{ Authorization = 'Bearer ' + $cfg.token }
    $status = Invoke-RestMethod -Uri "$url/status" -Headers $headers -TimeoutSec 5 -NoProxy
    if (-not $status.ok -or $status.service -ne 'screenoff') { throw 'Invalid authenticated response' }
    # New browser pairing is distinct from the original screen-off bearer key.
    $pairOutput = (& $cli remote pair | Out-String)
    if ($LASTEXITCODE -ne 0) { throw 'Remote pair failed' }
    $match = [regex]::Match($pairOutput, '/remote/#([a-f0-9]{64})')
    if (!$match.Success) { throw 'No remote invite generated' }
    $browserHeaders = @{ Origin = $url; 'X-DozeDesk' = '1' }
    $paired = Invoke-RestMethod -Method POST -Uri "$url/remote/api/pair" -Headers $browserHeaders -ContentType 'application/json' -Body (@{code=$match.Groups[1].Value; name='CI phone'} | ConvertTo-Json -Compress) -SessionVariable browser -TimeoutSec 10 -NoProxy
    if (!$paired.ok) { throw 'Browser pair failed' }
    $remoteState = Invoke-RestMethod -Uri "$url/remote/api/state" -WebSession $browser -TimeoutSec 12 -NoProxy
    if (!$remoteState.ok -or $remoteState.advanced) { throw 'Invalid remote state or default permissions' }
    $legacyDenied = Invoke-WebRequest -Uri "$url/remote/api/state" -Headers $headers -NoProxy -SkipHttpErrorCheck
    if ($legacyDenied.StatusCode -ne 401) { throw 'Legacy key escalated' }
    $unknown = Invoke-WebRequest -Method POST -Uri "$url/remote/api/action" -WebSession $browser -Headers $browserHeaders -ContentType 'application/json' -Body '{"action":"media.toggle"}' -NoProxy -SkipHttpErrorCheck
    if ($unknown.StatusCode -ne 403) { throw 'Default device obtained advanced media control' }
    if ($null -ne $remoteState.audio -and $remoteState.volume_writable) {
      Start-Sleep -Milliseconds 150
      $volume = [int]$remoteState.audio.volume
      $set = Invoke-RestMethod -Method POST -Uri "$url/remote/api/action" -WebSession $browser -Headers $browserHeaders -ContentType 'application/json' -Body (@{action='audio.volume';value=$volume} | ConvertTo-Json -Compress) -TimeoutSec 10 -NoProxy
      if (!$set.ok) { throw 'CoreAudio volume request failed' }
      $readback = Invoke-RestMethod -Uri "$url/remote/api/state" -WebSession $browser -TimeoutSec 12 -NoProxy
      if ([math]::Abs([int]$readback.audio.volume-$volume) -gt 1) { throw 'CoreAudio volume readback mismatch' }
      Write-Output 'PASS: Windows endpoint audio read/write/readback.'
    } else { Write-Output 'SKIP physical audio endpoint: no writable default endpoint on VM.' }
    Start-Sleep -Milliseconds 150
    $scheduled = Invoke-RestMethod -Method POST -Uri "$url/remote/api/action" -WebSession $browser -Headers $browserHeaders -ContentType 'application/json' -Body '{"action":"timer.set","value":15}' -TimeoutSec 10 -NoProxy
    if (!$scheduled.ok) { throw 'Timer schedule failed' }
    Start-Sleep -Milliseconds 150
    $cancelled = Invoke-RestMethod -Method POST -Uri "$url/remote/api/action" -WebSession $browser -Headers $browserHeaders -ContentType 'application/json' -Body '{"action":"timer.cancel"}' -TimeoutSec 10 -NoProxy
    if (!$cancelled.ok) { throw 'Timer cancel failed' }
    Write-Output 'PASS: Windows browser pairing, scoped authorization, remote state and persistent timer schedule/cancel.'
    $denied = Invoke-WebRequest -Method POST -Uri "$url/sleep" -TimeoutSec 5 -NoProxy -SkipHttpErrorCheck
    if ($denied.StatusCode -ne 401) { throw 'Unauthenticated sleep request was not rejected' }
    $process = Get-CimInstance Win32_Process -Filter "Name='screenoff-agent.exe'" | Where-Object { $_.ExecutablePath -eq (Join-Path $env:APPDATA 'ScreenOff\bin\screenoff-agent.exe') }
    if (@($process).Count -ne 1) { throw 'Expected exactly one installed agent' }
    & $cli uninstall --purge
    if ($LASTEXITCODE -ne 0) { throw 'Uninstall failed' }
    $installed = $false
    if (Get-ItemProperty -Path $runKey -Name ScreenOff -ErrorAction SilentlyContinue) { throw 'Autostart still present' }
    if (Test-Path (Join-Path $env:APPDATA 'ScreenOff\config.json')) { throw 'Configuration retained after purge' }
    Write-Output 'PASS: Windows native binaries, actual user autostart, agent process, LAN health, authentication, uninstall. Physical monitor behavior not exercised.'
} finally {
    # Even on install failure, only clean resources in this disposable runner.
    if (Test-Path $cli) { & $cli uninstall --purge }
    $env:APPDATA = $oldAppData
    Remove-Item -Recurse -Force $root -ErrorAction SilentlyContinue
}
