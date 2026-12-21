# Installation, migration and operations

Latest stable: v0.4.3. [v0.4.4 Apple Silicon preview](https://github.com/yuanweize/DozeDesk/releases/tag/v0.4.4) uses the new login-startup behavior and requires an explicit version selection. Use the latest regular release through the [one-command installers](../README.md#quick-start). No Go runtime, administrator account, Python, Docker or separate server is needed for normal use.

## First install and update

Choose LAN (default), Tailscale or both. Default port 18745. The bootstrap resolves one release tag and verifies the archive SHA-256 before extraction and checking the executable version. This is download integrity verification, not independent code signing. Inspect the installer if desired.

Run the same installer for upgrades. A plain install with an existing config preserves its address, port, network mode and key; no new pairing page is generated. Browser device records and preferences remain in the data directory. Cancel or complete a pending timer before upgrade; the installer refuses active pending timers.

The rename migration from ScreenOff to DozeDesk requires a plain install (or --no-pair), refuses a conflicting new state directory or pending legacy timer, stops the old service, moves state, installs and checks the new one, then removes obsolete executable/autostart entries. It attempts rollback on failure; this is not an atomic transaction across power loss. If interrupted, inspect both directories and services before retrying. Do not delete either config blindly. Do not downgrade in place using old ScreenOff binaries. [Migration evidence](engineering/maintenance-v0.3.1.md).

## CLI and paths

| Command | Purpose |
| --- | --- |
| `dozedesk install` | Install or preserve config on upgrade |
| `dozedesk install --mode lan --lan-ip 192.168.1.10 --port 18745` | Explicit reconfiguration example |
| `dozedesk install --mode tailscale` / `--mode both` | Optional network modes |
| `dozedesk pair [--personalized]` | Legacy QR + separate browser invite |
| `dozedesk remote pair [--personalized] [--advanced]` | Direct browser invite |
| `dozedesk remote launcher` | Prepare signed URL-only launchers on macOS |
| `dozedesk remote share-link URL-or-clear` | Register or clear an official Apple share URL |
| `dozedesk remote devices` | List device IDs and grants |
| `dozedesk remote enable-media ID` / `disable-media ID` | Local advanced permission change |
| `dozedesk remote revoke ID` | Revoke device |
| `dozedesk doctor` / `status` | Authenticated health check, no display change |
| `dozedesk version` | Installed version |
| `dozedesk uninstall [--purge]` | Stop and unregister; optional remove credentials/state |

macOS CLI: `~/.local/bin/dozedesk`. LaunchAgent: `~/Library/LaunchAgents/eu.hktse.dozedesk.plist`. State: `~/Library/Application Support/DozeDesk`.

Windows CLI: `%APPDATA%\\DozeDesk\\bin\\dozedesk.exe`; agent beside it; autostart HKCU Run value DozeDesk. If not on PATH, invoke the full path. The default installation does not modify global PATH. Developer scripts and source build examples assume a repository checkout.

Explicit reconfiguration recomputes endpoints and defaults for unspecified settings; pass the intended custom port/mode. It preserves the legacy token but a changed URL requires a new phone launcher, and browser cookies are host-scoped. Reserve the LAN IP via DHCP for the simplest experience.

## Pair phone and permissions

Use [iPhone guide](IOS.md). Basic browser pairing needs no key entry. The optional Apple signing of a legacy shortcut includes its dedicated key, whereas signing only the browser launcher includes its URL, not a control token. Generic files avoid sending personal values for signing.

## Diagnosis

| Symptom | Action |
| --- | --- |
| Page does not load | Verify same trusted network, configured address, guest isolation, local network permission and firewall; run doctor |
| IP or port changed | Reconfigure explicitly; generate new pairing/shortcut as needed |
| Wrong interface language | Use the top-right selector; Auto follows browser language priority; reset browser storage only if necessary (may also remove pairing) |
| Browser 401 | Generate a fresh remote invite; old legacy key cannot authorize browser |
| Legacy 401 | Verify dedicated Authorization value or regenerate legacy shortcut |
| 403 | Exact Host/origin, subnet, and relevant media grant |
| Expired QR | Use remote pair or pair as appropriate; browser invite expires earlier than legacy page |
| Brightness unavailable | Wake display; verify primary connection, DDC/CI setting or supported macOS color table. Optional m1ddc install. |
| Media unavailable | Enable only for intended device; supported player must be running on macOS, automation permission may be needed |
| Timer cannot be replaced | Existing timer belongs to another device; cancel from that device |
| Screen immediately wakes | Stop remote input, move mouse only to wake intentionally; OS/display/player assertions may differ |
| macOS worker is present with no requests | Expected since v0.4.4; one idle login agent is ready for requests |
| Windows no display effect | Interactive session, real driver/display support; VM does not prove monitor behavior |

macOS: `launchctl print gui/$(id -u)/eu.hktse.dozedesk` (does not wake worker). Read local runtime.log and agent.log where present. Logs and configuration may contain network details; redact before sharing. No permanent debug service is needed.

Windows optional Private firewall configuration is in `scripts/install.ps1 -AllowPrivateFirewall`; requires elevation only for that explicit option. Old ScreenOff-Private rules may require manual owner-approved replacement after migration. Do not expose a public port.

## macOS login startup

The installer registers one per-user LaunchAgent automatically. At GUI login it starts even before LAN or Tailscale is ready, retries each saved IPv4 bind independently (every five seconds while unavailable), and restarts the worker after an unexpected exit. It does not listen on fallback interfaces or change an address that has changed permanently. The worker is headless; nothing needs to be added to Open at Login. It does not run before user login, wake a sleeping Mac, or enable automatic login.

If unreachable after login, check System Settings → General → Login Items & Extensions for a blocked background item, then rerun the installer if needed. Use these commands to distinguish job registration, listener health, and a permanently changed address:

- Check job state: `launchctl print gui/$(id -u)/eu.hktse.dozedesk`.
- Check authenticated HTTP and saved endpoints: `~/.local/bin/dozedesk doctor`.
- Inspect `runtime.log` for “Waiting for … address”. If its saved IP changed, reserve it in DHCP or explicitly reconfigure the intended interface/IP; don't change pairing just to upgrade.
- The standalone timer and legacy activation tests remain for historical regression coverage. Current installs do not use launchd-owned TCP sockets.

## Uninstall

Normal uninstall stops autostart and cancels pending timer, retains config and CLI for reuse. --purge also removes local pairing/device state, keys and logs, invalidating existing phone authorizations; it does not delete the CLI itself. Remove binaries manually if desired. Optional firewall rules are not silently removed; if created, remove the relevant named rule from elevated PowerShell. No user media files or system power settings are changed.

[Security](SECURITY.md) · [Architecture](engineering/dozedesk-architecture.md) · [Testing](engineering/TESTING.md).

## Unexpected display blanking

Since v0.3.3 DozeDesk records display requests in two private local JSONL files, with no background collector. On macOS inspect them without activating the worker:

```bash
base="$HOME/Library/Application Support/DozeDesk"
for f in "$base/display-actions.jsonl.previous" "$base/display-actions.jsonl"; do
  if [ -f "$f" ]; then tail -n 40 "$f"; fi
done
launchctl print gui/$(id -u)/eu.hktse.dozedesk
pmset -g assertions
pmset -g custom
```

On Windows inspect `%APPDATA%\DozeDesk\display-actions.jsonl` and its previous file. Entries distinguish legacy, browser.display.off, browser.goodnight and timer.goodnight. A requested entry without an outcome may indicate interruption. native-request-accepted is not proof of actual panel power. Missing entries before 0.3.3, after rotation, or after a log-write failure cannot disprove earlier requests.

If no matching DozeDesk event exists, compare the actual time with OS display/power logs and remote desktop or computer-use activity. Check any privacy/black-screen mode, display driver, cable/dock, refresh-rate configuration and monitor power. Do not disable remote access or change system sleep settings blindly.


## Display brightness and calibration

Auto selects readable hardware DDC before CoreGraphics software dimming. Settings offers available explicit methods and per-device viewing presets. Saving has no native effect. Hardware and software are independent: choosing or writing hardware does not reset a gamma table. The user can release an owned software dim separately.

Read-only queries never write gamma or DDC. A changed external gamma table relinquishes ownership; the next explicit adjustment uses the current table as its new baseline. Software 100% means restore the baseline of the current DozeDesk adjustment, not an absolute hardware brightness. A stale record from a different process cannot claim ownership.

Real testing showed macOS 27 can restore system gamma when an earlier writer exits even if another app subsequently changed it. Thus after any native software gamma write the existing single worker stays passive for the current service/login session. No gamma polling, retries, power assertions or extra daemon are added. Since v0.4.2 the idle check stops after the passive session settles and the timer goroutine blocks when no timer exists; a one-time Go memory compaction returns releasable heap pages. Read-only/hardware-only sessions retain idle exit. Explicit uninstall, upgrade, crash or logout can still cause OS color restoration. Uninstall removes private calibration metadata after stopping the service, without a new process writing gamma.

For hardware DDC check the monitor OSD DDC/CI setting, direct display cable and adapter support. A compatible m1ddc executable is optional; the ordinary software path requires no Homebrew. [Shared-display report](engineering/brightness-v0.4.1.md).

## CLI localization and optional playback

Use `dozedesk --lang CODE COMMAND` or the DOZEDESK_LANG environment variable; see [language guide](LOCALIZATION.md). For optional private IINA/mpv playback control, use [the owner-only setup](MEDIA.md). If the socket is absent or not private, media controls fall back to existing supported players; DozeDesk never creates a player or configures one silently.
