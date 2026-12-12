# Installation, migration and operations

Current release: v0.4.0. Use the latest regular release through the [one-command installers](../README.md#quick-start). No Go runtime, administrator account, Python, Docker or separate server is needed for normal use.

## First install and update

Choose LAN (default), Tailscale or both. Default port 18745. The bootstrap resolves one release tag and verifies the archive SHA-256 before extraction and checking the executable version. This is download integrity verification, not independent code signing. Inspect the installer if desired.

Run the same installer for upgrades. A plain install with an existing config preserves its address, port, network mode and key; no new pairing page is generated. Browser device records and pending timer state remain in the data directory. Prefer to complete/cancel timers before maintenance.

The rename migration from ScreenOff to DozeDesk requires a plain install (or --no-pair), refuses a conflicting new state directory or pending legacy timer, stops the old service, moves state, installs and checks the new one, then removes obsolete executable/autostart entries. It attempts rollback on failure; this is not an atomic transaction across power loss. If interrupted, inspect both directories and services before retrying. Do not delete either config blindly. Do not downgrade in place using old ScreenOff binaries. [Migration evidence](engineering/maintenance-v0.3.1.md).

## CLI and paths

| Command | Purpose |
| --- | --- |
| `dozedesk install` | Install or preserve config on upgrade |
| `dozedesk install --mode lan --lan-ip 192.168.1.10 --port 18745` | Explicit reconfiguration example |
| `dozedesk install --mode tailscale` / `--mode both` | Optional network modes |
| `dozedesk pair [--personalized]` | Legacy QR + separate browser invite |
| `dozedesk remote pair [--personalized] [--advanced]` | Direct browser invite |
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
| Browser 401 | Generate a fresh remote invite; old legacy key cannot authorize browser |
| Legacy 401 | Verify dedicated Authorization value or regenerate legacy shortcut |
| 403 | Exact Host/origin, subnet, and relevant media grant |
| Expired QR | Use remote pair or pair as appropriate; browser invite expires earlier than legacy page |
| Brightness unavailable | Wake display; verify primary connection, DDC/CI setting or supported macOS color table. Optional m1ddc install. |
| Media unavailable | Enable only for intended device; supported player must be running on macOS, automation permission may be needed |
| Timer cannot be replaced | Existing timer belongs to another device; cancel from that device |
| Screen immediately wakes | Stop remote input, move mouse only to wake intentionally; OS/display/player assertions may differ |
| Worker still present | Visible page polling, pending timer or active software dimming; inspect launchd without triggering HTTP |
| Windows no display effect | Interactive session, real driver/display support; VM does not prove monitor behavior |

macOS: `launchctl print gui/$(id -u)/eu.hktse.dozedesk` (does not wake worker). Read local runtime.log and agent.log where present. Logs and configuration may contain network details; redact before sharing. No permanent debug service is needed.

Windows optional Private firewall configuration is in `scripts/install.ps1 -AllowPrivateFirewall`; requires elevation only for that explicit option. Old ScreenOff-Private rules may require manual owner-approved replacement after migration. Do not expose a public port.

## Uninstall

Normal uninstall stops autostart and cancels pending timer, retains config and CLI for reuse. --purge also removes local pairing/device state, keys and logs, invalidating existing phone authorizations; it does not delete the CLI itself. Remove binaries manually if desired. Optional firewall rules are not silently removed; if created, remove the relevant named rule from elevated PowerShell. No user media files or system power settings are changed.

[Security](SECURITY.md) · [Architecture](engineering/dozedesk-architecture.md) · [Testing](engineering/TESTING.md).

## Unexpected display blanking

DozeDesk v0.3.3 records display requests in two private local JSONL files, with no background collector. On macOS inspect them without activating the worker:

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

The Mac uses m1ddc if installed and the primary display answers, otherwise public CoreGraphics software dimming. Software 100% returns the original color table; the worker exits when no other work remains. It is not a hardware backlight reading. No DDC control is attempted on inactive/asleep/mirrored displays. If another display tool changes calibration, DozeDesk does not repeatedly fight it. Process termination, sleep, reconfiguration or upgrade may end a software dim; no automatic re-darkening at login.

Uninstall stops the agent and cancels timers, then verifies/removes or restores owned calibration records. If an unavailable/disconnected display prevents safe restoration, the command returns an error and retains the record rather than discarding it. Wake/reconnect the original display as primary and retry. Do not blindly delete calibration records while the effect is active.

For true hardware DDC check the monitor OSD DDC/CI setting, direct display cable and adapter support. A compatible m1ddc executable is optional; the ordinary software path requires no Homebrew. [Brightness engineering report](engineering/brightness-v0.4.0.md).
