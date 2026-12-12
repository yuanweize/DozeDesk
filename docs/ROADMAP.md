# Release scope and future roadmap

## Current release boundary: 0.4.2

v0.4.2 adds automatic/manual browser localization, 16 locale catalogs and lower passive runtime overhead on top of configurable presets and shared-display safety. Further feature work requires a measured benefit and appropriate hardware/permission validation. Do not silently enable extra control permissions or install optional adapters.

## Deferred (not committed to a schedule)

- Additional languages and native-speaker translation review; CLI and native shortcut localization.
- Plex Companion, IINA and other player-specific media adapters; actual playback state, seek, subtitles and audio track control.
- External display DDC/CI validation on real hardware, multiple displays, input-source selection, optional supported adapter integration without an extra resident service.
- Windows ARM64 absolute volume setter ABI validation, physical x64/ARM64 audio and monitor tests.
- iPhone physical import, Control Center and standalone Safari cookie-store acceptance; optional native control widget only if the web launcher is insufficient.
- Optional HTTPS transport, discovery/address change handling, Home Assistant integration and additional scenes.
- Physical system sleep/reboot timer behavior; no wake lock or wake promise.

Each future change needs a measured benefit, real capability checks, a security review and reproducible evidence. Keep the Go binary and zero-worker macOS idle architecture for read-only/hardware-only sessions without a timer. No arbitrary shell, unlock, file management or full remote desktop by default.

See [current support matrix](DOZEDESK.md), [architecture](engineering/dozedesk-architecture.md), [acceptance boundaries](engineering/TESTING.md) and [current performance](engineering/performance.md). Deferred items are not implemented or scheduled.
