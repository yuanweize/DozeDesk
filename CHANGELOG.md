# Changelog

> Entries describe their original releases. For current behavior see the [documentation index](docs/README.md).

## 0.4.4 — macOS login startup recovery

- Start one native agent at GUI login and supervise it with launchd; retry each configured private IPv4 address if LAN or Tailscale is late.
- Keep fixed-address binding, paired devices, the legacy key and timer data; no wildcard listener, privilege escalation or second daemon.
- Verify the live worker version before reporting a successful upgrade and retain rollback of config, binary and LaunchAgent.
- Test login startup without a request, listener recovery after an unavailable bind, and automatic worker restart on macOS.

## 0.4.3 — CLI localization, optional media IPC and ARM64 verification

- Add 16-language CLI help, setup/pairing/status and common messages, OS locale detection and global language override without loading dictionaries in the agent.
- Add explicitly configured private macOS IINA/mpv JSON IPC with bounded playback state, play/pause, fixed seek and supported track cycling; retain existing permissions and reject arbitrary commands.
- Add 1–180 minute custom sleep timer in the mobile UI, retain presets.
- Use typed ARM64 Core Audio setter with runtime ABI self-check; add native Windows ARM64 and isolated real mpv CI verification.
- Update documentation, locale checks and mobile browser regressions. Physical hardware and IINA graphical app acceptance remain conditional.

## 0.4.2 — Browser localization and passive runtime optimization

- Add 16 embedded locales, browser-priority detection, top-right manual selection, persisted browser preference, Simplified/Traditional Chinese and Arabic RTL.
- Localize pairing and remote pages, including settings, capability feedback, common errors and accessibility labels; load only the selected locale without an external translation service or Go i18n dependency.
- Use notification-based idle timer waiting, stop idle ticks for a settled sticky gamma session, release unused Go heap once, and compare gamma tables without temporary scaled arrays.
- Preserve current live-state control, preset authorization, independent hardware/software brightness and passive coexistence with external writers.
- Add generated catalog parity checks to CI, real mobile-browser locale tests, actual external writer and microbenchmark evidence, and update current documentation.

## 0.4.1 — Configurable presets and shared-display safety

- Per-device Auto/Hardware/Software selection based on live capability; Auto prefers hardware. Backend selection and preset saves have no native side effects.
- Edit all three viewing presets (brightness and keep/cap/set audio policy); no automatic scene reapplication, unmute, media or sleep action.
- Rebase explicit software adjustments on the current externally changed color table. Only this process may own its matching table; hardware changes never restore software dimming.
- Retain the single passive worker after a gamma write to prevent the experimentally reproduced macOS process-exit reset of a newer external color table.
- Compact mobile settings and main layout, clear availability labels, grouped controls and persistent settings drafts. Native and browser regression evidence.

## 0.4.0 — Viewing modes and macOS brightness fallback

- Add Normal, Movie and Night Movie presets that never request display sleep or media actions; Night Movie limits rather than raises volume.
- Prefer readable hardware DDC through optional m1ddc, and fall back to validated public CoreGraphics software color tables on supported Mac displays.
- Preserve original calibration and verify native readback; use an in-memory lease for the same worker only while software dim is active, then return to zero idle workers.
- Preserve audio mute state on native volume changes; report backend capability and partial scene outcomes.
- Accept optional owner-registered official iCloud shortcut links; no automatic Apple publishing or unsupported local import.
- Real installed Mac brightness, lease, browser UI and resource evidence; updated bilingual docs and screenshots.

## 0.3.5 — Mobile UI and reliable shortcut setup

- Remove the local HTTP Shortcuts import scheme rejected by an actual iPhone; retain signed file delivery and provide a clear manual URL/Open URLs alternative. No claim of automatic iCloud sharing.
- Replace inline settings with a native dialog, persistent close control, backdrop and keyboard dismissal, and a scrollable mobile sheet.
- Serialize refresh/action state, discard stale replies, disable unavailable/disconnected/busy controls, and make muted/unsupported states explicit.
- Refine responsive layout, touch targets, settings copy feedback, safe areas and light/dark styling. Add actual mobile browser regression evidence and screenshots.
- No new control capabilities or runtime dependency.

## 0.3.4 — Shortcut launcher and in-place upgrade fixes

- Correct the native URL action parameter (WFURLActionURL) and regenerate the signed generic launcher.
- Use endpoint-specific URL-only signed launchers; allow the separate importer to retrieve them without a browser cookie. Control routes remain authenticated.
- Attempt direct Shortcuts import, with a signed-file fallback. Actual iOS direct import remains an acceptance check.
- Preserve existing macOS launchd sockets during same-definition upgrades and verify the running worker version; roll back on failure.

## 0.3.3 — Display diagnostics and complete distribution docs

- Consolidate current v0.3.2 architecture, runtime lifecycle, API, operations, test matrix, resource evidence and bilingual user guides.
- Archive original v0.2.0 architecture as historical evidence.
- Ensure future native ZIP distributions include the documentation-linked policies and both bootstrap files; validate their local links before packaging.
- Centralize native display requests behind a bounded local source/outcome journal; redact credentials and keep read-only requests side-effect free.
- Add mocked regression tests for all display request sources, failure, rotation and credential isolation. No additional daemon or control capability.

## 0.3.2 — Security maintenance

- Build with Go 1.26.12 (security patch dated 2026-12-08).
- Require reachable vulnerability scanning on each native CI and release verification platform; retain Go 1.23 source-compatibility check separately.
- No new control features or configuration changes. Supersedes 0.3.1.

## 0.3.1 — Naming, migration and maintenance

- Rename repository, module, CLI, package, application state and autostart to DozeDesk.
- Migrate ScreenOff installations without changing existing credentials, addresses or browser grants.
- Retain the old /sleep and /status API contract, and historical releases.
- Audit, cleanup, resource measurements and future roadmap; no new user-facing control capabilities.

## 0.3.0 — DozeDesk

- Mobile-first local control panel with persistent per-device pairing, scoped authentication, display/audio controls, Good Night and sleep timer.
- Preserve the original ScreenOff API, CLI, configuration and permanent installation URLs.
- Optional native media and hardware-aware brightness; never fabricate device capabilities.
- macOS socket activation remains idle-free when no timer is pending; restart-safe pending timers and explicit late-expiry policy.
- Signed URL-only Control Center launcher, generic import template and optional preconfigured macOS signing.

## 0.2.3 — 2026-12-12

- Permanent version-free installation URLs backed by GitHub latest regular release assets.
- Resolve the release tag once, then verify the matching SHA-256 manifest and native executable.
- Re-running the installer preserves existing connection settings and pairing by default.
- Publish regular releases while retaining the documented physical hardware testing limitations.

## 0.2.2 — 2026-12-12

- Organize source as cmd/screenoff plus internal/screenoff; maintain all existing protocols and socket activation behavior.
- Replace raster branding with a minimal, canonical SVG and optional on-device Home Screen image export.
- Add pinned-release, checksum-verified one-command installers for macOS and Windows.
- Clarify preview release links and Go version badges; test minimum module Go version.

## 0.2.1 — 2026-12-12

- Public repository launch, live CI/release badges, security policy, issue/PR templates, and release validation.
- Release archives isolated by version; source archive and SHA-256 manifest.
- No change to macOS API protocol or existing pairing configuration.

## 0.2.0 — 2026-12-12

- macOS launchd socket activation via the public launch_activate_socket API; 20-second idle exit.
- Preserve the existing URL and API key on update. Wait for old socket release; restore config, binary and LaunchAgent when registration or health checks fail.
- Test real native activation with a disposable launchd job and add a Windows hosted-VM lifecycle smoke workflow.
- Add actual resource/latency charts, raw evidence, limitations and migration documentation.
- Windows retains its lightweight single-agent design; no physical Windows monitor acceptance claimed.

## 0.1.0 — 2026-12-12

- Initial native Go agent and CLI.
- LAN-first, optional Tailscale or dual transport.
- Private QR pairing, signed iOS shortcut downloads, custom icon and mobile-friendly pairing page.
- Credential-free templates for Windows; opt-in personalized signing on macOS.
- macOS LaunchAgent and Windows per-user autostart.
- Authorization, network and pairing restrictions; automated tests.
- Cross-platform release packaging.

Preview: physical Windows and iOS end-to-end verification pending.
