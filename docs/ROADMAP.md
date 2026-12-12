# Development freeze and future roadmap

## Current release boundary: 0.3.5

Maintenance and security patch only: naming migration, stale artifact cleanup, security review, regression tests, reproducible resource measurements and documentation. Current scope is sufficient for the bedside use case. Do not silently enable extra control permissions or install optional adapters.

## Deferred (not committed to a schedule)

- Plex Companion, IINA and other player-specific media adapters; actual playback state, seek, subtitles and audio track control.
- External display DDC/CI validation on real hardware, multiple displays, input-source selection, optional supported adapter integration without an extra resident service.
- Windows ARM64 absolute volume setter ABI validation, physical x64/ARM64 audio and monitor tests.
- iPhone physical import, Control Center and standalone Safari cookie-store acceptance; optional native control widget only if the web launcher is insufficient.
- Optional HTTPS transport, discovery/address change handling, Home Assistant integration and additional scenes.
- Physical system sleep/reboot timer behavior; no wake lock or wake promise.

Each future change needs a measured benefit, real capability checks, a security review and reproducible evidence. Keep the Go binary and zero-idle macOS worker architecture unless a measured requirement justifies changing it. No arbitrary shell, unlock, file management or full remote desktop by default.

See [current support matrix](DOZEDESK.md), [architecture](engineering/dozedesk-architecture.md), [acceptance boundaries](engineering/TESTING.md) and [current performance](engineering/performance.md). The documentation refresh is maintenance only; it does not authorize implementation of these items.
