# ADR — Viewing presets and adaptive brightness

**Status:** historical implementation in v0.4.0, superseded by the [v0.4.1 shared-display ADR](brightness-v0.4.1.md). Target: primary display, not a multi-monitor manager.

## Motivation and alternatives

Good Night is intentionally an end-of-session action. Normal, Movie, Night Movie instead keep the display on and do not send media commands. Night Movie limits existing audio to 25% only after brightness succeeds; it never raises volume or changes mute. Native volume mutation explicitly preserves mute state.

[MonitorControl](https://github.com/MonitorControl/MonitorControl) demonstrates a hardware-first / software fallback architecture. [m1ddc](https://github.com/waydabber/m1ddc) (MIT, tested 1.3.4) is a small optional Apple Silicon DDC/CI executable. It was installed on the development Mac via Homebrew (86.5 KB installed, no service). No MonitorControl application code is copied or bundled, and DozeDesk does not install a second display manager. Public CoreGraphics functions are loaded via the existing purego dependency. Windows retains native DXVA2 primary-monitor control; built-in laptop brightness and ambiguous/multi-display mappings require further physical acceptance.

## Actual implementation

1. Prefer readable DDC/CI hardware brightness using a fixed luminance-only command, detected active main display and validated range/readback. Temporarily back off after DDC failures; avoid repeated immediate probes.
2. On supported macOS, use CoreGraphics color tables. Preserve all three original channels and scale relative to that baseline (software 15–100%, 100 restores calibration). Never claim this is hardware backlight.
3. Validate finite bounded table entries and capacity. Match display identity (vendor/model/serial/unit/current ID) and full applied/prior table. Save an atomic bounded calibration journal before mutation; support interrupted writes without reusing mismatched baselines. Do not fight external changes. Verify readback. Do not send power/input VCP commands.
4. Actual macOS 27 test disproved an initially assumed zero-worker dim: after the owning worker exited, the system returned to 100%. The solution is an in-memory lease for the existing worker while the dim remains active, with a bounded periodic check after idle timeout. No new daemon, launchd KeepAlive path for gamma, wake lock, automatic re-darkening or boot replay. Restore to 100% and idle exit resumes. Sleep, crash, upgrade or external color calibration can end a dim.
5. Native APIs can be unsupported on certain displays, especially mirrored/virtual/HDR configurations. Software dimming can affect color/HDR and does not guarantee backlight power reduction. The slider reports actual backend and disables unsafe/unavailable control.

## Verification

On Apple M4 Mac mini, macOS 27.0.1, ASUS PB277: m1ddc recognized the display but could not read luminance even after wake. A separate public CoreGraphics 1024-entry probe read, scaled to 90%, read back and restored successfully. Initial Go UUID symbol lookup failed on this host; use verified public display identification functions instead.

Final installed service passed: 100% → 85% (readback), retained brightness after 22 seconds without phone requests, Movie 45%, 100% restoration, idle exit. No display sleep or media command; original audio preserved. Real Night Movie volume cap skipped because the output was unmuted; mocked regression verifies cap/no-raise/no-unmute/no-sleep. Same-value native audio write passed separately. Full-state worker single sample: 8,129 KiB physical footprint, 17,440 KiB RSS, 0.4% instantaneous CPU. This is not a controlled benchmark or long-term CPU estimate.

[Brightness evidence](../evidence/dozedesk-v0.4.0-brightness.json) · [Resource sample](../evidence/dozedesk-v0.4.0-resources.json) · [UI tests](../evidence/dozedesk-v0.4.0-ui.json). Actual hardware DDC, Windows physical monitor, iPhone import, long sleep/wake and complete multi-display handling remain distinct acceptance tasks.

For DDC troubleshooting, check monitor OSD DDC/CI enablement, connection/cable/dock and adapter support. No claim that a particular cable is the root cause. For Apple sharing see [iPhone setup](../IOS.md).
