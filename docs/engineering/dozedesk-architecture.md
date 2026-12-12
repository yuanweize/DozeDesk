# ADR-003 — DozeDesk local-first bedside remote

The real use case is controlling a movie or display from bed without a small remote desktop, a separate phone app, or a permanent cloud connection. Keep the existing binary, installation channels, signed legacy shortcut and private LAN API. Historical 0.3.0 decision: display name DozeDesk, repository and CLI ScreenOff. Superseded by the 0.3.1 migration; the API contract stays compatible.

## Design

```mermaid
flowchart TD
 C[iPhone Control Center URL shortcut] --> W[Local mobile browser]
 W --> P[Same-origin scoped device API]
 L[Legacy Screen Off shortcut] --> O[Legacy display-only API]
 P --> E[Single Go worker]
 O --> E
 E --> A[Allowlisted OS adapters]
 E --> T[Persistent owner-bound timer]
 E --> S[Hash-only device registry]
 D[launchd socket activation] --> E
 T --> K[launchd PathState while pending]
 K --> E
```

Do not require Node, WebView, external frontend server, Electron, database or extra agent. Plain embedded HTML/CSS/JS is sufficient for a small control panel; introducing a frontend build tool is unnecessary at this size. Poll every 15 seconds only while visible, commit slider value on release, use no permanent WebSocket. Preserve actual system state and render unsupported controls disabled. Do not require HTTPS certificate setup for trusted local HTTP, but explicitly document plaintext transport and optional Tailscale.

Separate old display-only key from per-device, hash-indexed browser grants. One-time invite, HttpOnly cookie, local permission control, strict request decoding, fixed actions and origin/subnet validation. No shell endpoint. Revoke devices locally. User chooses whether to enable advanced media. Native brightness reads must succeed before writes. Physical devices and player support differ; no simulated status.

Timer tasks persist to private state file. macOS KeepAlive PathState is true only while pending and worker idle exit checks that state; Windows uses current agent. At-most-once claim before side effects, short late-execution grace, no repeating past-due tasks; cancelled/revoked tasks are not run. No system sleep inhibition. While pending the same worker remains active; no second daemon. Full OS sleep/reboot behavior and physical displays remain acceptance boundaries.

## Why not the alternatives?

| Approach | Decision |
| --- | --- |
| Dedicated iOS app / WidgetKit | Future option; unnecessary app install, signing and App Store distribution for current scope |
| Shortcuts-only menu | Keep direct screen-off; one URL launcher is easier for sliders, status and timer |
| Full PWA / offline cache | Local control needs live network; HTTPS service worker requires additional trust setup |
| Persistent WebSocket or separate UI server | Unnecessary for infrequent actions; undermines zero-idle process |
| General remote shell | Too broad and dangerous |
| Native API + optional display adapter | Prefer native endpoint APIs; DDC and media capabilities are hardware/app dependent |

References: Apple Control Center Shortcuts https://support.apple.com/guide/shortcuts/run-shortcuts-from-control-center-apd06a9201d4/ios ; Microsoft Core Audio endpoint volume https://learn.microsoft.com/en-us/windows/win32/coreaudio/endpoint-volume-controls ; Windows monitor configuration https://learn.microsoft.com/en-us/windows/win32/monitor/monitor-configuration-functions ; m1ddc https://github.com/waydabber/m1ddc . Existing measured v0.2.0 data remains historical, not a v0.3 benchmark.


## Validation completed on the development Mac

- Real isolated Chrome mobile viewport (390 CSS px) opened a genuine one-time local pairing link, received HttpOnly/SameSite Strict cookie, removed the invite fragment, showed live state, and wrote/read back the existing 75% system volume without changing it.
- The real browser scheduled a 15-minute timer, verified the pending record owner, cancelled it and checked the state cleared. Test device revoked and browser profile removed.
- Two actual rendered dark/light screenshots are included under docs/screenshots; only the private computer name was redacted.
- Native launchd integration repeated two socket activations and idle exits. A separate disposable native launchd timer job was killed while pending; the persisted timer survived restart, executed exactly once through mocked native actions, then exited. This is not a physical display or OS reboot test.
- Unit tests cover old key isolation, one-time invitation/replay, origin/header enforcement, strict JSON and range checks, scope restrictions, cookie persistence across worker reconstruction, revocation, timer ownership, late expiry and at-most-once execution. Go race and vet passed locally.
- Production update preserved the original configuration byte for byte; no system power setting or existing shortcut changed.
- Current Mac brightness capability is unavailable; UI correctly disables it. Physical display sleep and media effects were intentionally not triggered during browser tests.
- See ../evidence/dozedesk-browser-macos.json. Cloud CI includes native timer restart and Windows browser/API smoke; consult actual run results. A Windows VM without a writable audio endpoint cannot validate audio hardware.
