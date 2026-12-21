# DozeDesk system architecture

**Current implementation: v0.4.3**, built with Go 1.26.12. This document describes implemented behavior, not a proposed future design. [Runtime lifecycle](socket-activation.md) · [API](../API.md) · [Security](../SECURITY.md) · [Validation](TESTING.md)

## Product boundary and design decisions

DozeDesk is a local-first bedside computer remote: one iPhone Control Center shortcut opens a mobile web panel, while a separate Screen Off shortcut immediately requests display sleep. No dedicated phone app, required cloud relay, account, database, external UI server or mandatory VPN. Further capabilities remain subject to validation; future ideas are in the [roadmap](../ROADMAP.md).

```mermaid
flowchart TD
    Phone["iPhone / mobile browser"] -->|URL-only shortcut| UI["Embedded web panel"]
    Legacy["Screen Off shortcut"] -->|Bearer key| API1["Legacy /status and /sleep"]
    Setup["Local CLI + QR"] --> Pair["Pairing page / one-time browser invitation"]
    Pair --> UI
    UI -->|Scoped device cookie| API2["Browser API"]
    API1 --> Gate["Exact endpoint / subnet / Host checks"]
    API2 --> Gate
    Gate --> Engine["Serialized fixed-action Go engine"]
    Engine --> OS["Platform adapters"]
    Engine --> Timer["Owner-bound persisted timer"]
    Engine --> State["Private JSON state"]
    OS --> Mac["macOS: pmset, AppleScript, optional m1ddc, CoreGraphics"]
    UI --> Locale["Static locale selection and dictionary"]
    OS --> Win["Windows: Win32, Core Audio, DXVA2"]
    Launch["macOS GUI launchd + address retry"] --> Engine
    Run["Windows HKCU Run: one agent"] --> Engine
```

## Component map

| Source | Responsibility |
| --- | --- |
| `cmd/dozedesk/main.go` | Minimal executable entry |
| `internal/dozedesk/cli.go` | Config, interface detection, CLI, health checks |
| `server.go` | Exact address/subnet/Host checks, security headers, legacy API, pairing UI |
| `remote.go` | One-time browser grants, cookie authentication, scoped actions, local device management |
| `display_audit.go` | Central display request wrapper, source and outcome audit |
| `timer.go` | Persistent single-owner timer, cancellation, late expiry, at-most-once execution |
| `media_mpv_unix.go`, `player.go` | Fixed private UNIX-socket player protocol; bounded state and commands |
| `cli_locale.go`, platform locale files | CLI-only locale selection; no worker dictionary allocation |
| `locale.go`, `assets/i18n.js`, `assets/locales/` | Allowlisted static locale delivery and browser-only language selection |
| `launcher.go` | Endpoint-specific signed URL-only launcher cache |
| `shortcut.go` | Embedded assets, QR pairing workflow and Apple signing |
| `activation_darwin.go`, `socket_server.go` | Legacy socket activation and idle lifecycle (up to v0.4.3) |
| `platform_darwin.go`, `platform_windows.go` | Native display command, install/autostart/rollback |
| `gamma_darwin.go`, `scenes.go` | Validated software dimming, passive session worker lease, viewing presets |
| `preferences.go` | Capability selection and per-device preset validation |
| `share_link.go` | Local opt-in official iCloud URL registry |
| `control_darwin.go`, `control_windows.go`, `brightness_windows.go` | OS-specific audio, brightness and media adapters |
| `migration*.go` | Explicit one-way migration from prior product naming |
| `assets/` | Local HTML/CSS/JS, SVG and three signed generic shortcut templates |

One Go module, three direct third-party dependencies (QR, plist, purego). Plain JavaScript and CSS are embedded at build time; no frontend build/runtime dependency. Language catalogs are loaded on demand, one at a time in the browser; language selection stays in browser localStorage and does not change control state. [Localization](../LOCALIZATION.md). The browser sends slider values on release, polls while visible, and uses no persistent WebSocket. State is read from the computer; unsupported features are disabled.

## Transport and authorization

LAN is the default. Tailscale is optional and requires the user to have a working tailnet. Each configured endpoint binds an exact private IPv4 address. A pairing-only LAN endpoint may serve the initial page for a Tailscale installation, but cannot execute control API actions. No public forwarding.

Two distinct credentials:

- Legacy random bearer key: health and immediate display sleep only. A 15-minute pairing page may disclose the key for native shortcut import.
- Browser one-time 256-bit invitation (10 minutes), redeemed for a 256-bit host-only HttpOnly SameSite=Strict cookie. Only the SHA-256 digest and device record are stored. Default permission covers display/audio/timer; media is opt-in through the local CLI. Permission overrides are stored separately from identity to avoid restoring a revoked device.

Browser mutations require exact HTTP Origin, a fixed custom header, bounded JSON and allowlisted actions. No arbitrary shell, filesystem, shutdown, unlock or general remote desktop. Trusted LAN HTTP is unencrypted; Tailscale provides transport encryption. See [security details](../SECURITY.md).

## Native actions and capability detection

macOS display sleep calls `pmset displaysleepnow`. Audio uses built-in AppleScript Standard Additions, not a CoreAudio helper. Brightness prefers a compatible existing m1ddc executable and successful DDC read/range query. CoreGraphics software fallback scales a validated original RGB color table, verifies readback and retains the same worker passively for the service session after a gamma write. No extra daemon. Media uses fixed AppleScript commands for an already-running Spotify or Music; permissions may be required.

Windows display sleep posts a Win32 monitor-power request. Audio uses the default Core Audio endpoint; absolute volume uses the existing x64 syscall path or a typed ARM64 call through purego, gated by an OS CRT float/pointer ABI self-check. Brightness uses DXVA2 only for an unambiguous supported primary monitor. Opt-in media sends global media key requests; explicit pause is not guaranteed, so Good Night never toggles a potentially paused player on Windows.

Hardware and app support are conditional. State response exposes audio/brightness availability and media permission/capability rather than inventing measurements. An accepted display or media command is not proof of physical effect. See [support matrix](../DOZEDESK.md).

## Persistent state and timer

The per-user configuration directory is `~/Library/Application Support/DozeDesk` on macOS and `%APPDATA%\\DozeDesk` on Windows.

| Item | Purpose |
| --- | --- |
| `config.json` | Schema version, legacy token, port, endpoints and pairing IP |
| `pair.json`, `pair/` | Current legacy pairing capability and optional personalized files |
| `remote-invites/` | Hash-indexed expiring one-time invitations; URL-only launchers use separate cache |
| `remote-devices/` | Device records, media override, per-device preferences (obsolete per-device launcher files are no longer used) |
| `launchers-v2/` | Endpoint-specific signed URL-only launcher cache |
| `gamma-state/` | Bounded original and intended/previous display calibration journal |
| `icloud-share.json` | Optional owner-registered Apple share URL, no credential |
| `timer.pending` | Owner digest and Unix due time |
| `timer-result.json` | Last completed scene result (local record, not a live UI history API) |
| `display-actions.jsonl`, `display-actions.jsonl.previous` | Bounded local display request/response journal |
| `runtime.log`, `agent.log` | Local diagnostic logs where present |

JSON writes use temporary files and rename. There is one timer per computer, 1–180 minutes, owner-controlled. The single login worker restores pending state after restart. Before execution, check ownership/expiry and remove the pending file to claim at most once. More than five minutes late means discard. Crash after claim can cause a missed or partial scene, not automatic repetition. No OS wake lock or sleep policy change. Since v0.4.2 the timer loop blocks without a pending timer and receives schedule/cancel notifications; the sticky gamma session stops idle ticks after one idle compaction. The separate software-dimming session lease is in-memory only; it is not a launchd PathState or auto-replay mechanism. [Shared-display ADR](brightness-v0.4.1.md).

## Installation and evolution

The permanent bootstrap resolves a regular release once, verifies its matching SHA-256 manifest, and executes the native installer. Plain upgrade preserves existing config bytes; old ScreenOff state is moved by the migration routine, old autostart stopped and retired after health succeeds. See [operations](../OPERATIONS.md).

Since v0.4.4, the installed worker starts at GUI login and owns exact-address listeners that retry after network delays. Historically, `KeepAlive=false` was superseded by timer PathState. [Historical ADR](../history/adr-002-v0.2.0.md) · [Naming migration audit](maintenance-v0.3.1.md) · [Security build audit](security-v0.3.2.md).

## Rejected alternatives

A dedicated iOS app adds distribution/signing overhead; Shortcuts-only menus are weak for sliders and live status; a full PWA needs an HTTPS trust setup and cannot control an offline computer; persistent WebSockets/another agent add idle cost; a general-purpose shell enlarges the security boundary. These trade-offs motivated the current design, not a claim that alternative products are inferior in every scenario.

## References

[Apple launch_activate_socket](https://developer.apple.com/documentation/xpc/launch_activate_socket) · [Apple Control Center Shortcuts](https://support.apple.com/guide/shortcuts/run-shortcuts-from-control-center-apd06a9201d4/ios) · [Microsoft endpoint volume](https://learn.microsoft.com/en-us/windows/win32/coreaudio/endpoint-volume-controls) · [Monitor configuration](https://learn.microsoft.com/en-us/windows/win32/monitor/monitor-configuration-functions) · [m1ddc](https://github.com/waydabber/m1ddc).

The optional player adapter is an IPC client, not another worker. It opens a short-lived connection only for a media-authorized query or command. The primary browser sends the observed player kind on a mutation. A missing mpv socket does not silently redirect the action to Spotify/Music. The existing Good Night permission and explicit-pause semantics remain intact. [Media guide](../MEDIA.md).
