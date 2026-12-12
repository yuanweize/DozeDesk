<div align="center">
  <img src="internal/dozedesk/assets/icon.svg" width="112" alt="DozeDesk icon">
  <h1>DozeDesk</h1>
  <p><b>Stay comfy. Your computer, one tap away.</b></p>
  <p>A tiny, local-first bedside computer remote. No phone app. No required cloud.</p>
  <p><a href="#quick-start">Quick start</a> · <a href="docs/README.zh-CN.md">简体中文</a> · <a href="docs/README.md">Documentation</a> · <a href="docs/SECURITY.md">Security</a> · <a href="#troubleshooting">Troubleshooting</a></p>
  <p>
    <a href="https://github.com/yuanweize/DozeDesk/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/yuanweize/DozeDesk/actions/workflows/ci.yml/badge.svg"></a>
    <a href="https://github.com/yuanweize/DozeDesk/releases"><img alt="Release" src="https://img.shields.io/github/v/release/yuanweize/DozeDesk?sort=semver"></a>
    <a href="LICENSE"><img alt="License MIT" src="https://img.shields.io/badge/license-MIT-blue.svg"></a>
    <img alt="Platforms" src="https://img.shields.io/badge/platform-macOS%20%7C%20Windows-64748b">
    <img alt="Go module version" src="https://img.shields.io/github/go-mod/go-version/yuanweize/DozeDesk?logo=go">
  </p>
  <p><a href="https://github.com/yuanweize/DozeDesk/releases">Download</a> · <a href="https://github.com/yuanweize/DozeDesk/issues">Report an issue</a> · <a href="docs/engineering/performance.md">Engineering evidence</a></p>
</div>

DozeDesk is a lightweight bedside computer remote: adjust volume and display brightness, choose a viewing mode, request display sleep, or set a sleep timer without getting out of bed. Formerly ScreenOff. The existing Screen Off shortcut and legacy API still work; the installer migrates old local settings. Scan a QR code from your computer, open the private pairing page, and import a native iPhone shortcut. No required account, external relay, Docker, Python runtime, SSH or separate web server.

> **Current release: v0.4.3.** Go 1.26.12; 16-language browser and CLI UI, optional IINA/mpv private IPC, custom sleep timer, Windows ARM64 audio ABI self-check, and shared-display safety. Physical Windows audio/display, iPhone import and hardware DDC acceptance remain conditional or pending. [Full test matrix](docs/engineering/TESTING.md).

## From bed, in one tap

Watching a film? Need to turn down the volume, mute the computer or turn off the screen without getting up? Open the private mobile control panel from a single iPhone Control Center shortcut. No remote desktop connection and no mobile app installation.

- Volume and mute, hardware-aware brightness with macOS software fallback, three customizable viewing modes, screen off, Good Night, and a persistent, custom 1–180 minute sleep timer.
- Optional media controls, enabled per device by the computer owner; IINA/mpv local IPC adds playback progress, seek and track controls.
- Pair once with a QR code. Existing Screen Off shortcut remains compatible.
- Zero idle macOS application workers before a native software-dimming write in the current worker session, when there are no requests or pending timers.

<div align="center">
  <img src="docs/screenshots/dozedesk-v0.4.3-dark.png" width="285" alt="DozeDesk dark-mode mobile control panel">
  <img src="docs/screenshots/dozedesk-v0.4.3-light.png" width="285" alt="DozeDesk light-mode mobile control panel">
</div>

<p align="center"><sub>Actual v0.4.3 mobile browser screenshots; private host label and visible panel URL redacted where applicable.</sub></p>

[Settings screenshot](docs/screenshots/dozedesk-v0.4.3-settings.png) · [Documentation index](docs/README.md) · [Capabilities](docs/DOZEDESK.md) · [Roadmap](docs/ROADMAP.md)

Existing users: run `dozedesk remote pair --personalized` (macOS), or `dozedesk remote pair` (Windows). The normal installer QR also offers the new panel.

## Features

- **16 languages.** Automatic browser/CLI language matching, top-right browser selector, CLI --lang/DOZEDESK_LANG, Simplified/Traditional Chinese and Arabic RTL (browser). No translation service or frontend runtime framework. [Language coverage and contributions](docs/LOCALIZATION.md).

- **LAN first.** Automatically selects a private IPv4 interface using the OS route. Tailscale is optional; choose LAN, Tailscale or both during installation.
- **One native agent.** The same Go binary serves the tiny pairing UI and the legacy display endpoint plus scoped DozeDesk actions. On macOS, launchd owns the sockets; a worker starts on demand and exits after 20 seconds without active connections, a pending timer or a software-dimming session lease. No runtime third-party services. Windows packages include a console CLI and a GUI-subsystem agent; only the agent stays running.
- **Private pairing.** Terminal QR code, random expiring pairing link, signed .shortcut downloads, responsive local page and custom icon.
- **Browser pairing without manual key entry** on both platforms. A personalized Mac URL-only launcher also avoids entering the panel address. Generic launcher asks only for the URL; the separate legacy Screen Off template asks for URL and Authorization.
- **Native display control.** macOS uses `pmset displaysleepnow`; Windows posts `WM_SYSCOMMAND / SC_MONITORPOWER` in the logged-in user session.
- **Autostart.** macOS socket-activated LaunchAgent (no worker when genuinely idle), Windows per-user HKCU Run entry. No administrator account required for the agent.
- **Scoped API.** A display-only bearer key is separate from per-device browser grants. One-time invite, local revocation, optional media permissions, exact Host/origin/subnet checks, fixed actions, timeouts and rate limits. No arbitrary shell endpoint.

### Optional player integration

IINA/mpv on macOS can expose a private UNIX socket explicitly chosen by the local owner. DozeDesk detects an active session and provides progress, pause/play, ±10-second seek and supported track switching to media-authorized devices. It does not launch a player, change player settings, or forward arbitrary IPC commands. [Setup and compatibility](docs/MEDIA.md).

## Quick start

### macOS — one command

Paste into Terminal (Apple Silicon or Intel):

```bash
installer="$(curl -fsSL https://github.com/yuanweize/DozeDesk/releases/latest/download/bootstrap.sh)" && bash -c "$installer"
```

[Inspect the installer](scripts/bootstrap.sh) · [Download manually](https://github.com/yuanweize/DozeDesk/releases/latest)

The installer automatically selects the native architecture, resolves the latest stable release once, downloads the matching archive, verifies its SHA-256 checksum, extracts it into a temporary directory, runs interactive setup, and cleans up the temporary files. No Homebrew, Go, Python or administrator privileges needed.

The installer shows:
1. Local Wi-Fi / Ethernet (default)
2. Tailscale
3. Both

Select Local Wi-Fi for normal home use. The normal setup creates both a legacy pairing page and a one-time browser invitation. Browser pairing needs no key entry. Personalized signing is optional: the combined installer may send a legacy shortcut containing its dedicated key and a URL-only launcher to Apple for validation. Choose the bundled generic templates if you prefer not to send personal values. See [iPhone setup](docs/IOS.md).

After installation, to generate only a preconfigured browser launcher (URL, no key):

```bash
~/.local/bin/dozedesk remote pair --personalized
```

### Windows — one command

Paste into PowerShell (x64 or ARM64):

```powershell
$p = Join-Path ([IO.Path]::GetTempPath()) ("dozedesk-" + [guid]::NewGuid() + ".ps1"); Invoke-WebRequest -UseBasicParsing https://github.com/yuanweize/DozeDesk/releases/latest/download/bootstrap.ps1 -OutFile $p -ErrorAction Stop; try { powershell.exe -NoProfile -ExecutionPolicy Bypass -File $p } finally { Remove-Item -LiteralPath $p -Force -ErrorAction SilentlyContinue }
```

[Inspect the installer](scripts/bootstrap.ps1) · [Download manually](https://github.com/yuanweize/DozeDesk/releases/latest)

The bootstrap verifies the published SHA-256 before extraction and execution. The PowerShell execution policy override applies only to the child process; it does not change system policy. No global firewall changes are made. For manual installation, extract the ZIP and run `dozedesk.exe install` in CMD or double-click `install.cmd`.

If Windows Firewall asks, allow only the relevant trusted network. An elevated PowerShell can optionally run:

```powershell
.\scripts\install.ps1 -Mode lan -AllowPrivateFirewall
```

This creates a program- and port-specific rule scoped to Private networks and LocalSubnet. Do not change the execution policy globally or open a public port. For optional Tailscale use, configure a similarly scoped firewall rule for the Tailscale interface if needed.

**Windows signing:** uses bundled signed generic templates. Browser pairing is automatic; the generic panel launcher asks for its URL once. Only the optional legacy direct Screen Off shortcut requires both URL and Authorization. Apple personalized signing is available on macOS only.

### iPhone — one control for everything

1. Connect the phone to the same trusted Wi-Fi (or selected tailnet).
2. Scan the installer QR and choose **Open DozeDesk**. The browser pairs once; no manual API key entry.
3. In DozeDesk, tap **Settings** → **Control Center & shortcuts** → **Download signed shortcut**, open the downloaded file in Files/Shortcuts and confirm **Add Shortcut**. Alternatively create the two-action URL/Open URLs shortcut manually using the copied panel URL. If using the generic template, paste the panel URL once. If an owner registered an official iCloud share link, the same section also offers Apple Shortcuts.
4. Open iPhone Control Center → Add a Control → Shortcut → DozeDesk. One entry opens the entire remote. Adding a Home Screen web app is optional.
5. Keep the existing **Screen Off** shortcut if you want immediate display sleep without opening the panel.

The original legacy shortcut remains available on the initial pairing page. Its generic version still asks for URL and Authorization; this is not required for browser pairing. Apple's import and permission confirmations cannot be bypassed. See [DozeDesk setup](docs/DOZEDESK.md) and [iPhone setup](docs/IOS.md).

## CLI reference

| Command | Purpose |
| --- | --- |
| `dozedesk install` | Interactive setup and automatic startup |
| `dozedesk install --mode lan --personalized` | LAN + personalized signing (macOS only) |
| `dozedesk install --mode tailscale` | Tailscale API; use LAN for initial pairing if available |
| `dozedesk install --mode both` | Provide separate LAN and Tailscale shortcuts |
| `dozedesk install --lan-ip 192.168.1.10 --port 18745` | Override the detected private address/port |
| `dozedesk pair` | New combined pairing page and browser invitation |
| `dozedesk remote pair [--personalized]` | Pair the DozeDesk browser (optional URL-only signed launcher on Mac) |
| `dozedesk remote launcher` | Prepare URL-only signed launcher on macOS |
| `dozedesk remote share-link URL-or-clear` | Optional owner-provided official iCloud share link |
| `dozedesk remote devices` | List paired browser devices and permissions |
| `dozedesk remote enable-media ID` / `disable-media ID` | Local permission change |
| `dozedesk remote revoke ID` | Revoke browser grant |
| `dozedesk pair --personalized` | New preconfigured shortcut on macOS |
| `dozedesk status` / `dozedesk doctor` | Read-only connectivity and configuration checks |
| `dozedesk uninstall` | Stop agent, remove autostart, retain configuration |
| `dozedesk uninstall --purge` | Also remove settings and keys; retain CLI executable |
| `dozedesk version` | Version |

macOS installs the CLI at `~/.local/bin/dozedesk`. If that directory is not in PATH, use the full path. Windows installs the console CLI under `%APPDATA%\DozeDesk\bin\dozedesk.exe`. No global PATH or shell policy is changed. An existing ScreenOff installation migrates automatically with a plain install; old service and binary are retired after the new health check. An active sleep timer must finish or be cancelled first. On macOS, status/doctor triggers the worker; it exits automatically after the idle grace period unless a timer or an existing native software-dimming session requires it. Socket registration requires the configured IP address to be present at login; reserve it in DHCP and explicitly reconfigure the intended mode/address/port if the address changes; plain install reuses the saved configuration. Uninstall retains the executable so the CLI can be reused; remove the binaries manually if you no longer want them.

Run the same one-command installer to update. Existing configuration (transport, address, port and key) is preserved by default, and no new pairing link is required. To reconfigure, explicitly run `dozedesk install --mode lan` or another mode. Both bootstraps resolve the latest regular release once and then use its exact tag for all downloads; explicit `--version` (macOS) or `-Version` (Windows) selects a historical archive. Do not downgrade a migrated installation in place: older versions use a different service and state directory.

The legacy pairing link expires after 15 minutes; the separate DozeDesk browser invitation expires after ten minutes and is single-use. Run `dozedesk remote pair` for a fresh browser invitation or `dozedesk pair` for the combined legacy page. The launcher URL stays valid while the endpoint is unchanged; browser authorization expires after 180 days or revocation/storage clearing.

## Why DozeDesk?

Local-first control, no separate resident service. Hardware-only/read-only macOS workers exit after inactivity (unless a timer is pending). After the first native software gamma write the same worker stays passive for the service session, because macOS can reset another app's newer color table when an earlier writer exits. No automatic reapplication. v0.4.2 stops idle checks once the passive session is settled, waits for timer notifications when no timer exists, and releases unused Go memory once. Settings select Auto (hardware preferred), Hardware or Software according to detected capabilities; each paired browser can configure viewing presets. Saving preferences does not change the computer until a control is tapped.

[Shared display engineering report](docs/engineering/brightness-v0.4.1.md) · [Measured resources](docs/engineering/performance.md) · [Localization](docs/LOCALIZATION.md)


## How it works

```mermaid
flowchart TD
    Phone["iPhone Control Center"] -->|Open URL| Web["Embedded web panel"]
    Legacy["Screen Off shortcut"] -->|Bearer key| LegacyAPI["Legacy display API"]
    Web -->|Device cookie| RemoteAPI["Browser action API"]
    CLI["CLI / QR"] --> Pair["Pairing and device grants"]
    Pair --> Web
    RemoteAPI --> Worker["Single Go control engine"]
    LegacyAPI --> Worker
    Worker --> Adapters["Native display / audio / optional media"]
    Worker --> Timer["Persistent owner-bound timer"]
    Worker --> Dim["DDC or CoreGraphics software dimming"]
    Web --> Locale["One embedded locale catalog"]
    Launch["macOS: launchd sockets + pending timer PathState"] --> Worker
    Win["Windows: one user-session agent"] --> Worker
```

The browser launcher opens the panel, not a remote desktop. The separate legacy LAN shortcut sends only an authenticated display request; the legacy Tailscale shortcut connects temporarily when required, with best-effort cleanup on successful execution. Browser use over Tailscale requires the tunnel to remain connected. See [iPhone setup](docs/IOS.md).

| Layer | Current reference |
| --- | --- |
| Architecture and platform adapters | [System architecture](docs/engineering/dozedesk-architecture.md) |
| macOS / Windows lifecycle | [Socket activation and timer](docs/engineering/socket-activation.md) |
| Routes, credentials and action parameters | [Local API reference](docs/API.md) |
| Actual tests and physical acceptance boundaries | [Testing](docs/engineering/TESTING.md) |
| Resource measurements and historical comparison | [Performance](docs/engineering/performance.md) |

## Security model

Designed for a trusted home or office LAN or a private Tailscale network. On macOS, launchd binds only the configured private addresses and hands their sockets to the temporary worker; on Windows the agent binds those addresses itself. Both check the remote subnet and accept only authenticated allowlisted actions. LAN HTTP is not encrypted; do not use on untrusted Wi-Fi or expose to the internet. Prefer Tailscale when you need transport encryption or remote access. No UPnP, public tunnel or SSH is enabled. Browser grants expire after 180 days and can be individually revoked. Keep all pairing links and keys private. [Full security notes](docs/SECURITY.md).

### CLI language

```bash
dozedesk --lang zh-CN --help
dozedesk --lang cs doctor
DOZEDESK_LANG=en dozedesk remote pair
```

The explicit global language option goes before the command. Auto honors locale environment variables and the desktop locale; machine identifiers, version output and low-level technical diagnostics remain stable. [Localization](docs/LOCALIZATION.md).

## Troubleshooting

For unexpected screen blanking, inspect the local bounded display-action journal (introduced in v0.3.3). It distinguishes direct shortcuts, browser actions and timer effects without recording credentials. See [display diagnostics](docs/OPERATIONS.md#unexpected-display-blanking).

| Symptom | Check |
| --- | --- |
| Phone cannot load panel | Same trusted network, correct IP, no guest/client isolation, local network permission and firewall |
| Mac IP changed | Reserve IP in DHCP, or explicitly reconfigure and pair again |
| Wrong UI language | Select a language at the top right or Auto; browser storage remembers the choice |
| Browser 401 | Generate a fresh browser invite with `dozedesk remote pair` |
| Legacy 401 | Check the dedicated legacy key; it cannot authorize browser actions |
| Brightness/media unavailable | Display awake, available DDC or macOS software path; optional media grant |
| Worker does not exit | Visible browser polling, pending timer or a software-dimming session lease; inspect launchd without triggering HTTP |
| Screen immediately wakes | Stop mouse/remote input; check existing OS/display/player behavior |

For migration, timer ownership, paths, diagnosis and uninstall, see [operations](docs/OPERATIONS.md). DozeDesk does not change system sleep policy, inhibit sleep or guarantee physical display state.

## Source layout

```text
cmd/dozedesk/         CLI entrypoint
internal/dozedesk/    Application, native OS adapters and tests
  assets/              Embedded SVG, pairing UI and signed templates
scripts/               Bootstrap, source install, CI and release packaging
docs/                  Current user/engineering guides, versioned evidence, history
.github/               CI, release automation and contribution templates
```

A single module with a small public entrypoint and internal implementation avoids unnecessary package fragmentation.

## Build and test

Locale catalog generation and validation are developer-only Python commands; normal users need no Python. See [localization](docs/LOCALIZATION.md).

Go module minimum: 1.23 (source compatibility only; use a supported, patched toolchain for deployment). CI and release builds use the security-patched Go 1.26.12 on all platforms and also checks the minimum Go version on Linux. Three pinned Go build dependencies, including a Darwin FFI bridge for the public launch_activate_socket API; no third-party runtime process.

```bash
go mod download
python3 scripts/i18n/generate.py --check
go test ./...
go test -race ./...
go vet ./...
go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o dozedesk ./cmd/dozedesk
```

From the repository root, `./scripts/install.sh` (macOS) or `scripts/install.ps1` (Windows) builds from source and installs.

Build release packages for macOS arm64/amd64 and Windows amd64/arm64 on a machine with Go, Python 3 (documentation validation only) and ZIP support:

```bash
./scripts/package.sh
```

Regenerate **credential-free** signed templates on macOS only:

```bash
go run ./cmd/dozedesk build-templates
go test ./...
```

Do not commit personalized shortcuts, settings, tokens, pairing links or logs. See [contributing](CONTRIBUTING.md).

## License

MIT. Third-party dependencies retain their respective licenses; see `THIRD_PARTY_NOTICES.md`.
