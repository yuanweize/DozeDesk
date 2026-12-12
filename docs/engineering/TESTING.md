# Testing and release acceptance

**Current baseline: v0.3.5.** Distinguish source checks, disposable VM integration, installed-host measurements and physical device acceptance. Passing CI does not establish every hardware capability.

## Verified evidence

The table below retains the recorded v0.3.2 release evidence. v0.3.3 adds mocked display-audit source/outcome/rotation tests, and checks distribution-local document links. Consult the current tag workflow for new release results.

| Check | Result and boundary |
| --- | --- |
| Go tests and vet | Passed on macOS, Windows and Ubuntu |
| Go Race Detector | Passed locally on macOS |
| Go 1.23 source compatibility | Passed Linux minimum-version job; not a production toolchain recommendation |
| Four release targets | macOS ARM64/AMD64 and Windows AMD64/ARM64 cross-build/package passed |
| Reachable vulnerability checks | v0.3.2 native CI/release checks passed with Go 1.26.12 and govulncheck 1.11.0 |
| macOS launchd | Actual disposable socket activation, two idle exits, persisted timer recovery after killing test worker; native display effects mocked |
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
DOZEDESK_LAUNCHD_CI=1 go test ./internal/dozedesk -run '^TestNative(LaunchdIntegration|TimerRestart)$' -v -count=1
bash scripts/test-bootstrap.sh
```

The Windows VM lifecycle script requires a disposable GitHub Actions runner; it rebuilds and installs the previous release, then migrates and uninstalls it. Do not run that script on a normal production desktop. The Windows bootstrap smoke script tests archive integrity. The release workflow checks tag/binary version, platform tests, native lifecycle, vulnerability scans and package construction before publishing. For future releases, the packaging script validates local document links in every staged native distribution before ZIP creation. Python 3 is a developer/CI requirement for this check, not an installed runtime dependency.

## Test coverage and invariants

- Legacy bearer isolation from browser cookie; one-time invite expiry/replay, origin and Host/subnet checks, cookie scope, action ranges, strict JSON and media opt-in.
- Device revocation and separate permission override cannot restore a revoked record.
- Timer ownership, persistence across worker reconstruction/restart, cancellation, late expiry and at-most-once claim before effects.
- Socket activation preserves listener identity and avoids idle shutdown during live connections.
- No arbitrary command endpoint, no real monitor sleep in automated tests, no public exposure or secrets in test outputs.

## Physical acceptance still pending

Windows physical display and actual adjustable audio hardware (VM audio skipped), Windows ARM64 absolute volume setter, supported external DDC hardware, actual iPhone Shortcut import/Control Center and standalone Safari cookies, physical media commands, real OS reboot/sleep timer behavior and prolonged endurance. The Mac browser same-value audio write is not proof every audio output or arbitrary volume transition works. Apple signing is not physical iPhone acceptance.

New capability work is deferred in the [roadmap](../ROADMAP.md). Do not mark an unperformed or skipped test as passed.

## v0.3.5 UI acceptance

Real installed Mac service, isolated Chrome mobile touch emulation: fresh browser pairing, five repeated settings open/close cycles, refresh while settings is open, close via button/Escape/backdrop, 320/375/390/430 CSS-pixel viewport widths with no horizontal overflow, actual emulated network loss and reconnection, offline action disabling, signed file delivery and no JavaScript exceptions. No display, media or audio effects were executed. [JSON evidence](../evidence/dozedesk-v0.3.5-ui.json). Reproduce on a configured Mac with Chrome and Node supporting native WebSocket: `node scripts/test-mobile-ui.mjs`. Physical iPhone import remains unverified; the failed v0.3.4 local import scheme is intentionally absent.
