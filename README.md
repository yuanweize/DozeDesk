<div align="center">
  <img src="internal/dozedesk/assets/icon.svg" width="112" alt="DozeDesk icon">
  <h1>DozeDesk</h1>
  <p><b>Stay comfy. Your computer, one tap away.</b></p>
  <p>A tiny, local-first bedside computer remote. No phone app. No cloud.</p>
  <p><a href="#quick-start">Quick start</a> · <a href="docs/README.zh-CN.md">简体中文</a> · <a href="docs/SECURITY.md">Security</a> · <a href="#troubleshooting">Troubleshooting</a></p>
  <p>
    <a href="https://github.com/yuanweize/DozeDesk/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/yuanweize/DozeDesk/actions/workflows/ci.yml/badge.svg"></a>
    <a href="https://github.com/yuanweize/DozeDesk/releases"><img alt="Release" src="https://img.shields.io/github/v/release/yuanweize/DozeDesk?sort=semver"></a>
    <a href="LICENSE"><img alt="License MIT" src="https://img.shields.io/badge/license-MIT-blue.svg"></a>
    <img alt="Platforms" src="https://img.shields.io/badge/platform-macOS%20%7C%20Windows-64748b">
    <img alt="Go module version" src="https://img.shields.io/github/go-mod/go-version/yuanweize/DozeDesk?logo=go">
  </p>
  <p><a href="https://github.com/yuanweize/DozeDesk/releases">Download</a> · <a href="https://github.com/yuanweize/DozeDesk/issues">Report an issue</a> · <a href="docs/engineering/socket-activation.md">Engineering evidence</a></p>
</div>

DozeDesk is a lightweight bedside computer remote: adjust system volume, mute, request display sleep, set a sleep timer and run Good Night without getting out of bed. Formerly ScreenOff. The existing Screen Off shortcut and legacy API still work; the installer migrates old local settings. Scan a QR code from your computer, open the private pairing page, and import a native iPhone shortcut. No account, external relay, Docker, Python runtime, SSH or separate web server.

> **Release status:** Regular 0.x releases. macOS Apple Silicon host, Apple signing, authenticated HTTP, signed file delivery and real launchd on-demand activation/idle exit have been exercised. Windows x64/ARM64 binaries cross-compile; Windows hosted-VM validation results are shown in the live CI workflow linked above. Physical Windows monitor sleep and generic iPhone import still require device testing.

## From bed, in one tap

Watching a film? Need to turn down the volume, mute the computer or turn off the screen without getting up? Open the private mobile control panel from a single iPhone Control Center shortcut. No remote desktop connection and no mobile app installation.

- Volume and mute, hardware-aware display brightness, screen off, Good Night, and a persistent sleep timer.
- Optional media controls, enabled per device by the computer owner.
- Pair once with a QR code. Existing Screen Off shortcut remains compatible.
- Zero idle macOS application workers when there is no request or pending timer.

<div align="center">
  <img src="docs/screenshots/dozedesk-dark.png" width="285" alt="DozeDesk dark-mode mobile control panel">
  <img src="docs/screenshots/dozedesk-light.png" width="285" alt="DozeDesk light-mode mobile control panel">
</div>

<p align="center"><sub>Actual browser screenshots from the macOS integration test. Computer label redacted; the disabled brightness control reflects unavailable hardware.</sub></p>

[DozeDesk setup and support matrix](docs/DOZEDESK.md) · [Roadmap](docs/ROADMAP.md) · [Maintenance audit](docs/engineering/maintenance-v0.3.1.md) · [Security build audit](docs/engineering/security-v0.3.2.md)

Existing users: run `dozedesk remote pair --personalized` (macOS), or `dozedesk remote pair` (Windows). The normal installer QR also offers the new panel.

## Features

- **LAN first.** Automatically selects a private IPv4 interface using the OS route. Tailscale is optional; choose LAN, Tailscale or both during installation.
- **One native agent.** The same Go binary serves the tiny pairing UI and the legacy display endpoint plus scoped DozeDesk actions. On macOS, launchd owns the sockets; a worker starts on demand and exits after 20 seconds without active connections or a pending timer. No runtime third-party services. Windows packages include a console CLI and a GUI-subsystem agent; only the agent stays running.
- **Private pairing.** Terminal QR code, random expiring pairing link, signed .shortcut downloads, responsive local page and custom icon.
- **Zero manual address/key entry on macOS** when you opt into personalized Apple signing. Windows uses signed templates; the DozeDesk launcher asks only for the panel URL. The legacy Screen Off template asks for URL and Authorization.
- **Native display control.** macOS uses `pmset displaysleepnow`; Windows posts `WM_SYSCOMMAND / SC_MONITORPOWER` in the logged-in user session.
- **Autostart.** macOS socket-activated LaunchAgent (no idle worker), Windows per-user HKCU Run entry. No administrator account required for the agent.
- **Scoped API.** Random 256-bit bearer key, POST-only display action, exact Host/origin validation, same-subnet restriction, request timeouts, rate limiting, no arbitrary shell command endpoint.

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

Select Local Wi-Fi for normal home use. If you choose personalized signing, Apple receives a copy of the preconfigured shortcut for validation. If you decline, use the generic signed template and answer two import questions once. The service does not use Apple's signing network after setup.

For unattended local installation with preconfigured signing (explicit opt-in):

```bash
~/.local/bin/dozedesk install --mode lan --personalized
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

**Windows signing limitation:** Apple provides the signing CLI on macOS, not Windows. The installer cannot honestly mint a new signed, personalized iOS file on Windows without a Mac signer. Instead, it serves the already-signed LAN or Tailscale template selected at install time, plus copyable values for the two native import questions. You will not be asked to choose the transport again. No external signing service is required. Generic templates are included in the repository.

### iPhone — one control for everything

1. Connect the phone to the same trusted Wi-Fi (or selected tailnet).
2. Scan the installer QR and choose **Open DozeDesk**. The browser pairs once; no manual API key entry.
3. In DozeDesk, tap **•••** → **Get Control Center shortcut**, open the downloaded signed file, and confirm **Add Shortcut**. If using the generic template, paste the panel URL once.
4. Open iPhone Control Center → Add a Control → Shortcut → DozeDesk. One entry opens the entire remote. Adding a Home Screen web app is optional.
5. Keep the existing **Screen Off** shortcut if you want immediate display sleep without opening the panel.

The original legacy shortcut remains available on the initial pairing page. Its generic version still asks for URL and Authorization; this is not required for browser pairing. Apple's import and permission confirmations cannot be bypassed. See [DozeDesk setup](docs/DOZEDESK.md) and [legacy iPhone setup](docs/IOS.md).

## CLI reference

| Command | Purpose |
| --- | --- |
| `dozedesk install` | Interactive setup and automatic startup |
| `dozedesk install --mode lan --personalized` | LAN + personalized signing (macOS only) |
| `dozedesk install --mode tailscale` | Tailscale API; use LAN for initial pairing if available |
| `dozedesk install --mode both` | Provide separate LAN and Tailscale shortcuts |
| `dozedesk install --lan-ip 192.168.1.10 --port 18745` | Override the detected private address/port |
| `dozedesk pair` | New 15-minute QR and generic shortcut |
| `dozedesk remote pair [--personalized]` | Pair the DozeDesk browser (optional URL-only signed launcher on Mac) |
| `dozedesk remote devices` | List paired browser devices and permissions |
| `dozedesk pair --personalized` | New preconfigured shortcut on macOS |
| `dozedesk status` / `dozedesk doctor` | Read-only connectivity and configuration checks |
| `dozedesk uninstall` | Stop agent, remove autostart, retain configuration |
| `dozedesk uninstall --purge` | Also remove settings and keys; retain CLI executable |
| `dozedesk version` | Version |

macOS installs the CLI at `~/.local/bin/dozedesk`. If that directory is not in PATH, use the full path. Windows installs the console CLI under `%APPDATA%\DozeDesk\bin\dozedesk.exe`. No global PATH or shell policy is changed. An existing ScreenOff installation migrates automatically with a plain install; old service and binary are retired after the new health check. An active sleep timer must finish or be cancelled first. On macOS, status/doctor triggers the worker; it exits automatically after the idle grace period. Socket registration requires the configured IP address to be present at login; reserve it in DHCP and re-run install if the address changes or launchd cannot bind it. Uninstall retains the executable so the CLI can be reused; remove the binaries manually if you no longer want them.

Run the same one-command installer to update. Existing configuration (transport, address, port and key) is preserved by default, and no new pairing link is required. To reconfigure, explicitly run `dozedesk install --mode lan` or another mode. Both bootstraps resolve the latest regular release once and then use its exact tag for all downloads; explicit `--version` (macOS) or `-Version` (Windows) selects a historical archive. Do not downgrade a migrated installation in place: older versions use a different service and state directory.

The legacy pairing link expires after 15 minutes; the separate DozeDesk browser invitation expires after ten minutes and is single-use. Run `dozedesk pair` to replace it. The imported shortcut is not time-limited.

## Why DozeDesk?

Local-first control without a general-purpose remote shell, external relay or idle macOS application process when no timer is pending. The installed v0.3.2 M4 Mac measured 31–46 ms cold health latency, about 6.25 MiB health worker footprint and about 7.47 MiB full remote worker footprint; zero idle workers. See the report for the sampling limits.

![Measured worker footprint (v0.3.2)](docs/engineering/resources-v0.3.2.svg)

[Latest raw resource measurements and limitations](docs/engineering/security-v0.3.2.md)

## Engineering evidence

- [DozeDesk architecture and safety decisions](docs/engineering/dozedesk-architecture.md)
- [Actual mobile browser integration evidence](docs/evidence/dozedesk-browser-macos.json)
- [Architecture decision, measured resource use, and activation validation](docs/engineering/socket-activation.md)
- [Raw activation evidence](docs/evidence/activation-macos.json)

## How it works

```mermaid
flowchart LR
  I[iPhone Shortcut] -->|POST /sleep + Bearer key| L[launchd socket on macOS]
  L -->|On demand| A[DozeDesk worker / Windows agent]
  I -. Windows direct .-> A
  C[CLI setup] -->|15-minute pairing state| A
  A -->|pmset| M[macOS display sleep]
  A -->|Win32 monitor power request| W[Windows display sleep]
  I -. optional .-> T[Tailscale VPN]
  T -.-> L
```

The LAN shortcut contains only the HTTP request and a no-output action. It never uses Tailscale. The Tailscale version checks the connection state, connects only if needed, waits five seconds, sends the request, and disconnects only if it connected itself. iOS may stop execution on network errors; if that happens during a temporary VPN connection, you may need to disconnect it manually. No claim is made of transactional VPN cleanup.

### API

| Method | Path | Authorization | Result |
| --- | --- | --- | --- |
| GET | /status | Bearer key | Health (no screen action) |
| POST | /sleep | Bearer key | Requests display sleep |
| GET | /p/<pair-code> | Expiring pairing capability | Pairing UI |
| GET | /p/<pair-code>/download/lan | Expiring pairing capability | Signed LAN shortcut |
| POST | /remote/api/pair | Single-use invitation + same-origin | Pair browser |
| GET | /remote/api/state | Scoped device cookie | Real capabilities and state |
| POST | /remote/api/action | Scoped device cookie + same-origin | Fixed typed control actions |

`/sleep` returns success when the native command accepts the request, not proof the physical display has gone dark. The operating system or input activity can wake the display again. DozeDesk uses separate browser authorization and allowlisted actions; the old key cannot call them.

## Security model

Designed for a trusted home or office LAN or a private Tailscale network. On macOS, launchd binds only the configured private addresses and hands their sockets to the temporary worker; on Windows the agent binds those addresses itself. Both check the remote subnet and accept only authenticated allowlisted actions. LAN HTTP is not encrypted; do not use on untrusted Wi-Fi or expose to the internet. Prefer Tailscale when you need transport encryption or remote access. No UPnP, public tunnel or SSH is enabled. Keep the pairing link and key private. [Full security notes](docs/SECURITY.md).

## Troubleshooting

| Symptom | Check |
| --- | --- |
| Phone cannot load QR URL | Same network, correct IP, no guest/client isolation, allow local network access; check Windows Firewall |
| Mac IP changed | Reserve its IP in DHCP, or rerun installation to detect the new address and re-import |
| HTTP 401 | Re-pair using the current API key |
| HTTP 403 | Request must come from the configured subnet, using the exact address and port |
| Pairing page 404 | Expired/incorrect QR; generate a new link |
| Screen immediately wakes | Stop mouse/remote input, check media-player or display sleep assertions |
| Tailscale shortcut fails | Confirm Tailscale is installed/signed in; device reachable; disconnect manually if a temporary connection remains |
| Windows does not turn off monitor | Ensure an interactive signed-in desktop, correct display driver, supported monitor power behavior |
| No display after wake | Move the mouse or press a key; DozeDesk does not power down the computer |

DozeDesk never changes system sleep policy, prevents whole-system sleep, or guarantees video/audio continuation. Your existing power settings still apply.

## Source layout

```text
cmd/dozedesk/         CLI entrypoint
internal/dozedesk/    Application, native OS adapters and tests
  assets/              Embedded SVG, pairing UI and signed templates
scripts/               Bootstrap, source install, CI and release packaging
docs/                  Usage, architecture, security and measured evidence
.github/               CI, release automation and contribution templates
```

A single module with a small public entrypoint and internal implementation avoids unnecessary package fragmentation.

## Build and test

Go module minimum: 1.23 (source compatibility only; use a supported, patched toolchain for deployment). CI and release builds use the security-patched Go 1.26.12 on all platforms and also checks the minimum Go version on Linux. Three pinned Go build dependencies, including a Darwin FFI bridge for the public launch_activate_socket API; no third-party runtime process.

```bash
go mod download
go test ./...
go vet ./...
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o dozedesk ./cmd/dozedesk
```

From the repository root, `./scripts/install.sh` (macOS) or `scripts/install.ps1` (Windows) builds from source and installs.

Build release packages for macOS arm64/amd64 and Windows amd64/arm64 on a machine with Go and ZIP support:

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
