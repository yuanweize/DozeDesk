# Testing and release acceptance

**Current baseline: v0.4.3.** Distinguish source checks, disposable VM integration, installed-host measurements and physical device acceptance. Passing CI does not establish every hardware capability.

## Historical v0.4.2 verification

See the newest acceptance section below. The v0.4.1 release was independently rechecked: [CI 5/5](https://github.com/yuanweize/DozeDesk/actions/runs/48980302015), [Release 4/4](https://github.com/yuanweize/DozeDesk/actions/runs/48980302011), all five ZIPs and both bootstrap files downloaded and verified against the published SHA-256 manifest; macOS latest bootstrap --verify-only passed.

## Historical v0.3.2 evidence

The table below retains the recorded v0.3.2 release evidence. v0.3.3 adds mocked display-audit source/outcome/rotation tests, and checks distribution-local document links. Consult the current tag workflow for new release results.

| Check | Result and boundary |
| --- | --- |
| Go tests and vet | Passed on macOS, Windows and Ubuntu |
| Go Race Detector | Passed locally on macOS |
| Go 1.23 source compatibility | Passed Linux minimum-version job; not a production toolchain recommendation |
| Four release targets | macOS ARM64/AMD64 and Windows AMD64/ARM64 cross-build/package passed |
| Reachable vulnerability checks | v0.3.2 native CI/release checks passed with Go 1.26.12 and govulncheck 1.11.0 |
| macOS launchd | Disposable login worker starts without HTTP, retries after an unavailable bind and restarts after a kill; legacy socket activation/timer regression tests remain |
| Installed Mac upgrade | Original config byte-identical across rename and security rebuild; authenticated health checks; old service removed |
| Windows hosted VM | Real v0.3.0 → DozeDesk migration, byte-identical config, old agent/autostart removal, browser pairing, scope restrictions, timer schedule/cancel and uninstall |
| Installer integrity | Valid archive accepted, modified archive rejected; canonical and redirected old macOS install URLs downloaded v0.3.2 |
| Mobile browser smoke (v0.3.0) | Real Mac, isolated headless Chrome 390 CSS px: pairing, HttpOnly cookie, invite removed from history, native same-value audio write/readback, timer schedule/cancel, screenshots; private label redacted |
| v0.3.2 resources | Real installed binary, cold/warm requests, full state, pending timer and zero final idle workers |

Release evidence: [CI v0.3.2](https://github.com/yuanweize/DozeDesk/actions/runs/48954774314) · [Release workflow](https://github.com/yuanweize/DozeDesk/actions/runs/48954777425) · [v0.3.2 assets](https://github.com/yuanweize/DozeDesk/releases/tag/v0.3.2). Earlier browser evidence is [versioned here](../evidence/dozedesk-browser-macos.json); latest resource data and caveats are in [performance](performance.md).

## Local developer checks

Use the security-patched toolchain recommended by go.mod:

```bash
go version
go mod verify
go test ./...
go test -race ./...
go vet ./...
python3 scripts/check-docs.py
go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...
```

On macOS only, run the disposable native lifecycle checks:

```bash
DOZEDESK_LAUNCHD_CI=1 go test ./internal/dozedesk -run '^TestNative(LaunchdIntegration|TimerRestart|LoginAutostart)$' -v -count=1
bash scripts/test-bootstrap.sh
```

The Windows VM lifecycle script requires a disposable GitHub Actions runner; it rebuilds and installs the previous release, then migrates and uninstalls it. Do not run that script on a normal production desktop. The Windows bootstrap smoke script tests archive integrity. The release workflow checks tag/binary version, platform tests, native lifecycle, vulnerability scans and package construction before publishing. The packaging script validates local document links in every staged native distribution before ZIP creation. Python 3 is a developer/CI requirement for this check, not an installed runtime dependency.

## Test coverage and invariants

- Legacy bearer isolation from browser cookie; one-time invite expiry/replay, origin and Host/subnet checks, cookie scope, action ranges, strict JSON and media opt-in.
- Device revocation and separate permission override cannot restore a revoked record.
- Timer ownership, persistence across worker reconstruction/restart, cancellation, late expiry and at-most-once claim before effects.
- Socket activation preserves listener identity and avoids idle shutdown during live connections.
- No arbitrary command endpoint, no real monitor sleep in automated tests, no public exposure or secrets in test outputs.

## Physical acceptance still pending

Windows physical display and actual adjustable audio hardware (VM audio skipped), Windows ARM64 physical endpoint read/write, supported external DDC hardware, actual iPhone Shortcut import/Control Center and standalone Safari cookies, physical media commands, real OS reboot/sleep timer behavior and prolonged endurance. The Mac browser same-value audio write is not proof every audio output or arbitrary volume transition works. Apple signing is not physical iPhone acceptance.

New capability work is deferred in the [roadmap](../ROADMAP.md). Do not mark an unperformed or skipped test as passed.

## v0.3.5 UI acceptance

Real installed Mac service, isolated Chrome mobile touch emulation: fresh browser pairing, five repeated settings open/close cycles, refresh while settings is open, close via button/Escape/backdrop, 320/375/390/430 CSS-pixel viewport widths with no horizontal overflow, actual emulated network loss and reconnection, offline action disabling, signed file delivery and no JavaScript exceptions. No display, media or audio effects were executed. [JSON evidence](../evidence/dozedesk-v0.3.5-ui.json). Reproduce the current UI test on a configured Mac with Chrome and Node supporting native WebSocket: `node scripts/test-mobile-ui.mjs`; historical screenshots/results retain their version labels. Physical iPhone import remains unverified; the failed v0.3.4 local import scheme is intentionally absent.


## v0.4.0 actual installed Mac acceptance

- Optional m1ddc 1.3.4 identified the physical ASUS display, but DDC read returned communication errors even awake; no claim of hardware backlight acceptance.
- Public CoreGraphics 1024-entry table read/write/restore probe succeeded; Go production service read back 85% and Movie 45%, restored 100% and preserved audio.
- Initial idle-exit experiment failed because the software table reverted; conditional same-worker lease subsequently retained dimming for 22 seconds without requests, followed by idle exit after restoration.
- Night movie no-sleep/no-unmute/volume-cap invariants passed mocked tests. Native Night movie was skipped because the active output was unmuted; same-value audio write/readback passed separately.
- Real local Chromium mobile browser: three viewing mode buttons, actual software backend label, no unregistered iCloud link, previous settings and offline regression checks, 320/375/390/430 px; no JS exceptions.
- Calibration journal recovery and external/cross-display mismatch tests; strict optional share URL shape and authenticated delivery tests.

[Brightness raw evidence](../evidence/dozedesk-v0.4.0-brightness.json) · [UI evidence](../evidence/dozedesk-v0.4.0-ui.json) · [Resource sample](../evidence/dozedesk-v0.4.0-resources.json). Physical iPhone import, Apple iCloud link creation, Windows physical hardware, actual hardware DDC and long sleep/wake endurance remain unverified. Native test changes the live display; use only with explicit permission and restore the original state.

```bash
python3 scripts/test-viewing-macos.py
node scripts/test-mobile-ui.mjs
```


## v0.4.1 actual shared-display and settings acceptance

- Independent CoreGraphics process set the same display to 85% after DozeDesk set 90%. The original v0.4.0-style exit strategy reproduced an unwanted macOS reset to 100%; the final passive session strategy preserved 85% across repeated reads and 22 seconds with no requests.
- A subsequent explicit 90% command used the external 85% baseline (76.5% readback); releasing DozeDesk restored 85%, and the test restored the original table. MonitorControl was running but its GUI was not automated.
- Real device preferences save caused no brightness/audio mutation; a custom Movie 87% preset executed only on tap and restored correctly.
- Chromium mobile regression: independent pairing, persistent preferences, preserved unsaved draft during refresh, reset/save, backend selection, 320/375/390/430 widths, settings dismissal, network loss/reconnect, signed file, no JavaScript exceptions. Physical iPhone remains untested.
- Mocked tests cover per-device preference isolation, origin/authentication, invalid ranges, explicit method and stale-method rejection, custom scenes, external rebase and no stale ownership. Windows physical hardware and DDC are not demonstrated by this suite.

[External writer evidence](../evidence/dozedesk-v0.4.1-external-dimming.json) · [Custom preset evidence](../evidence/dozedesk-v0.4.1-custom-preset.json) · [UI evidence](../evidence/dozedesk-v0.4.1-ui.json) · [Resource sample](../evidence/dozedesk-v0.4.1-resources.json).

Opt-in actual display test (requires an awake, unused Mac display and developer tools): `python3 scripts/test-external-dimming-macos.py`. Browser-only test: `node scripts/test-mobile-ui.mjs`.


## v0.4.2 localization and passive runtime acceptance

- Generated 16 locale catalogs, 137 messages each; key/placeholder parity and allowlisted route tests passed.
- Actual installed Mac service and Chromium mobile test: automatic cs-CZ selection, all 16 language switches, 320/390 px layouts, Arabic RTL, manual Traditional Chinese persistence and fallback matching. Existing settings, pairing, offline recovery and signed-file tests passed; no JS exceptions.
- Actual independent Swift CoreGraphics writer revalidated the 85% external adjustment across the idle interval, then explicit relative dimming and restoration. MonitorControl was running; its own UI was not automated.
- Disposable native launchd activation and killed-worker timer recovery passed. Native display effects mocked in CI. The timer loop waits for notifications when no timer exists and still checks a pending timer once per second.
- Three-run Gamma comparison benchmark and separate passive resource sample: [raw evidence](../evidence/dozedesk-v0.4.2-resources.json).

[UI evidence](../evidence/dozedesk-v0.4.2-ui.json) · [External writer evidence](../evidence/dozedesk-v0.4.2-external-dimming.json) · [Locale coverage](../LOCALIZATION.md). Full physical iPhone, Windows hardware, real hardware DDC and native-speaker translation review remain open; browser emulation is not a physical-device guarantee.


## v0.4.3 acceptance

- CLI: all 16 catalogs and system/explicit language precedence; exact version output; unknown technical diagnostic preservation. Browser: all 16 languages and narrow layout regression, actual installed API scheduling 179 minutes then cancellation, no native sleep/audio action. [Browser evidence](../evidence/dozedesk-v0.4.3-ui.json).
- Private mpv: unit tests cover owner-only directory, socket type/symlink rejection, fixed command allowlist, response ID handling, advanced-only state and operations. CI additionally runs a real isolated mpv process on Linux with synthetic 30-second media, null audio/video output and two audio tracks plus one subtitle track; source test and release verify must pass.
- Windows ARM64: native windows-11-arm runner verifies the existing pinned purego ARM64 float/pointer argument and return path against the OS C runtime; volume write is gated by this probe at runtime. Actual endpoint read/write is performed only if the disposable VM has an adjustable endpoint. Physical hardware remains a separate test.
- The development Mac has IINA 1.4.4 and Plex 1.115.0. Standalone loading of IINA's bundled libmpv failed due to a missing libass rpath, then a libplacebo symbol/version mismatch. The installed IINA application and preferences were not changed; IINA GUI integration remains unverified. Standard mpv IPC is tested independently in CI. Plex Companion and physical device acceptance remain deferred.
