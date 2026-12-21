# Release scope and remaining acceptance

## Current release boundary: 0.4.4

Implemented: 16-language browser and CLI, configurable viewing presets, shared-display passive safety, optional private macOS IINA/mpv IPC with playback state and fixed seek/track actions, custom 1–180 minute timer, and native Windows ARM64 float ABI guard and CI. The owner explicitly grants media access and configures the socket; no additional resident worker or dependency is required.

## Remaining items and acceptance gates

| Item | Status / next acceptance |
| --- | --- |
| Native-speaker translations and generic Apple import questions | Browser and common CLI messages implemented; professional language review, localized generic signed Apple templates and bootstrap/low-level diagnostics remain optional follow-up |
| IINA graphical app and Plex Companion | mpv protocol implemented; real IINA GUI acceptance requires a functioning compatible installation and owner-enabled private socket. Plex client capabilities/authentication need specific receiver tests |
| DDC hardware, multiple displays, input-source selection | Current primary-display hardware/software implementation remains supported. Physical DDC and safe multi-display identity/readback require actual monitors. Do not send unsupported VCP writes |
| Windows physical audio/display | Native ARM64 ABI probe and CI added; endpoint and display effects still require actual hardware |
| iPhone import and Control Center | Existing signed file and documented optional iCloud share link; physical iPhone acceptance remains required |
| Optional HTTPS, address changes, discovery, Home Assistant | Require a separate trust/certificate/address migration design; no insecure public listener, automatic port forwarding or new always-on service |
| Sleep/reboot timer behavior | Current persisted timer and worker restart tested; physical whole-system sleep/reboot still unverified, no wake promise |

See [media](MEDIA.md), [localization](LOCALIZATION.md), [architecture](engineering/dozedesk-architecture.md), [acceptance boundaries](engineering/TESTING.md). No arbitrary shell, unlock, file management or full remote desktop by default.
