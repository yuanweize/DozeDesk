# DozeDesk — capabilities and daily use

**Current release: v0.4.3.** [Documentation](README.md) · [iPhone guide](IOS.md) · [Operations](OPERATIONS.md)

DozeDesk (formerly ScreenOff) is the local-first bedside remote. Since 0.3.1 the canonical repository, executable, package and application state use DozeDesk. Existing /sleep endpoint, browser cookies, device grants and network configuration are preserved on migration.

## Pair once

For a new installation, scan the normal QR and tap **Open DozeDesk**. The browser redeems an expiring single-use invitation and remembers this device. Existing installations can run:

```bash
~/.local/bin/dozedesk remote pair --personalized
```

On Windows use the installed `dozedesk.exe remote pair`. The personalized option is macOS-only and optionally signs a URL-only launcher with Apple; the dedicated browser credential is never included. Otherwise a generic signed launcher asks for the panel URL once.

Open DozeDesk in the same browser you plan to use from your shortcut; use Settings → Control Center & shortcuts → Download signed shortcut. A registered official Apple link is optional. Confirm Add Shortcut. In iPhone Control Center choose Add a Control → Shortcut → DozeDesk. This single entry opens the entire mobile panel. Keep your existing Screen Off shortcut if immediate display sleep is desirable. Home Screen web shortcuts are optional; a different browser or Safari's standalone website may have a separate cookie store and require a new pairing invite. No dedicated phone app is required. Native iOS import and Control Center selection still require the user's confirmations.

The panel URL is permanent while the computer address stays unchanged. A QR invitation expires after ten minutes and can be used once. Browser credentials expire after 180 days or when browser storage is cleared, whichever comes first. If necessary, generate another QR. Tailscale mode requires a connected tailnet; the web launcher does not automatically connect or disconnect VPN. In Both mode the generated browser invite selects one configured endpoint (normally the pairing/LAN address), not an automatic failover between addresses.

## Languages

The CLI also supports system-language detection and global --lang. The browser selects a supported language automatically; use the top-right selector to override it. The selection persists in the same browser and covers pairing, main controls and settings. See [all supported languages](LOCALIZATION.md).

## Capabilities

| Feature | macOS | Windows |
| --- | --- | --- |
| Display sleep | Existing pmset action | Existing Win32 action |
| System volume and mute | Native Standard Additions, no third-party dependency; output must be adjustable | Native Core Audio endpoint, x64 absolute volume; ARM64 typed scalar setter gated by runtime ABI self-check; physical endpoint acceptance remains conditional |
| Brightness | Primary display: optional m1ddc DDC first, CoreGraphics software dimming fallback | Native DXVA2 DDC, unambiguous supported primary monitor only |
| Media | Opt-in Spotify/Music when running; optional private IINA/mpv IPC with actual progress, seek and tracks; macOS automation permission may be needed | Opt-in global play/pause, next/previous key requests; no player state |
| Normal / Movie / Night movie | Configurable defaults 100% / 45% / 20%; Night movie defaults to volume cap 25% | Same configurable presets when brightness is supported |
| Good night | Mute and display sleep; explicit pause of supported running app only if media enabled | Mute and display sleep, never toggle a possibly paused player |
| Sleep timer | Persistent timer; same worker remains active while pending | Persistent timer in existing single agent |
| Full system sleep, shutdown, unlock, arbitrary commands | Not included | Not included |

The slider reflects the actual selected backend. Hardware DDC requires a compatible display/connection and optional m1ddc installation on Apple Silicon (`brew install m1ddc`). macOS can instead use public CoreGraphics color tables, 15–100%, without another installed tool. Software 100% restores the currently owned baseline; it is not maximum hardware backlight. Software dimming may affect color/HDR. Inactive/asleep/mirrored or unsupported displays are not forced. Only the primary display is targeted.

Viewing presets never request display sleep or media actions. Default Normal and Movie leave audio unchanged; Night movie dims first and caps volume at 25%. Each viewing preset can keep, cap or set volume; only explicit Set may raise it. All preserve mute and playback. Partial outcomes are reported. Good Night and Screen Off remain separate explicit end-of-session actions.

Settings chooses Auto (prefer hardware, then software), Hardware or Software. Unavailable explicit methods do not silently substitute another method. Saving per-browser preferences never writes brightness or audio. A hardware write does not clear a software effect; Release DozeDesk dimming is separate. A later external color-table edit relinquishes DozeDesk ownership; only the next explicit user adjustment adopts the current table as its baseline. Software percentages are relative to that baseline, not a universal absolute backlight percentage.

See [shared-display engineering](engineering/brightness-v0.4.1.md).

Optional [IINA/mpv setup](MEDIA.md) is implemented. Plex Companion, other app-specific controls, richer metadata, audio device switching, multi-display configuration, wake-on-LAN and HTTPS service-worker PWA are deferred [roadmap items](ROADMAP.md), not simulated capabilities. The mobile UI is an ordinary local web application; offline control is not possible.

## Permissions

Default pairing grants only display, adjustable audio, brightness if supported and a bounded sleep timer. The existing screen-off key is not a full-control credential. Device management is local:

```bash
dozedesk remote devices
dozedesk remote enable-media FULL_DEVICE_ID
dozedesk remote disable-media FULL_DEVICE_ID
dozedesk remote revoke FULL_DEVICE_ID
```

Alternatively use `dozedesk remote pair --advanced` for a new media-enabled device. Only the computer owner can change these permissions. No browser prompt can elevate its own grant.

## Timer behavior

Good Night requests mute and display sleep, plus explicit pause of a supported running macOS player only if the device has media permission. It does not shut down the computer or guarantee the player stopped. The API reports partial failure.

One active timer per computer, owned by its paired device. Schedule for 1–180 minutes via the API or mobile custom input; quick presets remain 15, 30 and 60 minutes. The timer persists to disk and the phone can disconnect. macOS launchd keeps or restarts its single worker only while the pending timer file exists; the ordinary idle timeout resumes after completion/cancellation unless a native software session already requires the passive worker. Windows uses the existing resident agent.

The task is claimed before any action, so a crash after claim may cause a partial/missed scene, but it will not silently repeat. A timer more than five minutes late (e.g. computer slept/offline) expires instead of unexpectedly muting or blanking the computer later. Revoking the owner or uninstalling cancels future actions; a command already in progress cannot be undone. No wake lock or computer sleep policy is changed.

## Network and privacy

No account, cloud relay, analytics, external JavaScript or mobile app. The same Go binary serves the embedded HTML/CSS/JS. On macOS, closed/backgrounded panel stops network polling; after its idle grace, no extra DozeDesk worker remains unless a timer is pending or a native software-dimming session has begun. Local HTTP is not encrypted. Use a trusted LAN or private encrypted Tailscale connection; do not port-forward this service. Browser cookie is host-only, HttpOnly, SameSite=Strict, scoped to /remote/. In HTTP mode it cannot use Secure cookies. Exact Host/subnet/origin validation and a fixed mutation header prevent ordinary browser cross-origin attacks; they do not prevent network sniffing on an untrusted LAN. See [security details](SECURITY.md).

## Verification

See [actual test matrix](engineering/TESTING.md) and [current performance report](engineering/performance.md). Windows hosted-VM tests include real migration and browser authorization, but physical audio and monitor effects remain unverified. iPhone import and real hardware DDC still require device acceptance. Mac software dimming and Movie mode have passed actual installed-service tests.
