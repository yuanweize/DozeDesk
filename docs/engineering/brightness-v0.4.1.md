# ADR — Shared display ownership and user preferences

## Contract

DozeDesk is event-driven. A poll reads current values; a settings save persists preferences only; an explicit slider/preset/release action may change native state once. No desired-state reconciler, repeated brightness write, automatic re-darkening or wake assertion. Auto prefers readable hardware DDC and falls back to software. Explicit selection refuses unavailable methods rather than silently switching; stale slider/scene method values are rejected. Hardware and software controls are independent.

Each authenticated browser stores its own validated presets. All three are editable, defaults 100/45/20% and keep/keep/cap25. Audio options keep, cap, set. Only Set may increase volume, no preset unmute or media/sleep command. Saving/resetting a preset does not run it.

## External tools

DDC reads current hardware level and caches only range briefly, not current level. Gamma has no universal cross-application absolute brightness value. A software percent is relative to the current calibration baseline. Repeated owned adjustments use the original table to avoid cumulative scaling. A changed external table invalidates ownership; only a new explicit adjustment captures the latest table as a new baseline. No stale disk record may claim ownership after restart. A matching readback verifies the requested change; a simultaneous external write may cause the action to fail rather than retry. A separate native process and MonitorControl are not coordinated by a shared lock.

Actual macOS 27 experiment: DozeDesk set 90%, a second CoreGraphics process set 85%; three read-only queries left 85% untouched. When the old worker exited, macOS reset the table to 100%. This disproves the v0.4.0 assumption that relinquishing the worker is safe after an external change.

Decision: after any native gamma write the same worker remains passive for the service/login session, even after its own dim is released. Read-only/hardware-only workloads still exit normally. No extra helper, gamma polling or auto-reapplication. Explicit service stop, crash, upgrade or logout can still reset system gamma. This is a conservative compatibility tradeoff, not a promise that every external tool or simultaneous native call can be coordinated. MonitorControl is detected for UI information; DozeDesk does not edit its settings, stop it or use its private APIs.

## Evidence

[Native external writer experiment](../evidence/dozedesk-v0.4.1-external-dimming.json) · [Mobile settings regression](../evidence/dozedesk-v0.4.1-ui.json) · [Custom preset](../evidence/dozedesk-v0.4.1-custom-preset.json) · [Passive resource sample](../evidence/dozedesk-v0.4.1-resources.json). The external writer is an independent Swift CoreGraphics process, not automation of MonitorControl's GUI. The existing ASUS DDC failure remains a hardware limitation. Prior v0.4.0 brightness and resource reports remain historical. Test scripts require developer tools only, not runtime dependencies.

[Original v0.4.0 brightness ADR](brightness-v0.4.0.md) · [Lifecycle](socket-activation.md).
