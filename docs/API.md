# Local API reference

Current contract: v0.4.3. The API is local HTTP on the configured exact private IPv4 address, default port 18745. Example addresses are illustrative. No public access, arbitrary command endpoint, CORS or TLS listener.

## Endpoints

| Method | Path | Authorization |
| --- | --- | --- |
| GET | `/status` | Legacy Bearer key |
| POST | `/sleep` | Legacy Bearer key |
| GET | `/p/<code>` | 15-minute legacy capability |
| GET | `/p/<code>/download/lan` or `/p/<code>/download/tailscale` | Legacy capability, configured mode |
| GET | `/remote/` and embedded CSS/JS/SVG | Private endpoint; page itself is not a control grant |
| POST | `/remote/api/pair` | Single-use invitation in JSON + browser mutation headers |
| GET | `/remote/api/state` | Device cookie |
| GET | `/remote/shortcut` | Private endpoint; URL-only launcher, no cookie required |
| GET | `/i18n.js`, `/locales/<supported-locale>.json` | Private endpoint, public static catalog; no control grant |
| POST | `/remote/api/preferences` | Device cookie + browser mutation headers |
| POST | `/remote/api/action` | Device cookie + browser mutation headers |

All requests must originate within the configured subnet and use the exact Host address/port. An Origin, if present, must match. Browser POSTs additionally require the exact Origin and `X-DozeDesk: 1`. A pairing-only interface does not serve remote controls. Legacy key and device cookie are not interchangeable.

## Legacy API

```bash
# Replace address and supply the dedicated key privately.
curl -fsS -H "Authorization: Bearer $DOZEDESK_KEY" http://192.168.1.10:18745/status
```

Status returns `ok`, `service: "screenoff"` (intentionally retained protocol identifier), `product: "DozeDesk"`, `version` and `mode`. POST /sleep requires the same authorization, and returns a display sleep request acknowledgement, not monitor state. Repeated successful legacy actions within one second return `already-requested`. A declared body over 4096 bytes is refused. No body parameters are used to execute commands.

## Browser pairing and state

Generate a private invitation on the computer with `dozedesk remote pair`. The URL fragment is not transmitted with the page request; the JS removes the fragment from history and redeems the code as JSON (`code`, optional `name`). The reply sets the device cookie; the browser handles it automatically. Never publish or reuse an invite. It expires in ten minutes or on first redemption.

State contains `ok`, `host`, `version`, `mode`, `audio` (volume/muted object or null), `brightness` (percentage or null), `brightness_mode` (hardware/software or empty), `brightness_capabilities` (hardware/software percentage or null, software_active, conflict, monitor_control, software_session), `preferences` (per-device brightness_method and three presets), `icloud_share_url` (empty or locally registered official URL), `media`, `advanced`, `shortcut_preconfigured`, `volume_writable`, and `timer` (null or due Unix seconds and owned boolean). For an advanced device, optional `player` is null or an object with kind (mpv/spotify/music/system), and, only for a responding mpv session, paused, optional position/duration seconds, seekable, audio_tracks and subtitle_tracks. No file names, titles or paths. Other media adapters expose availability rather than actual state; volume_writable is a platform capability flag, not proof every audio output supports it.

## Fixed browser actions

JSON object: `action` plus the applicable `value` integer, `enabled` boolean or optional expected `method` string for brightness and `player` string for media. Unknown fields and trailing JSON are rejected. Maximum body 2048 bytes. Actions are serialized with a worker-wide 120 ms minimum interval for browser mutations.

| Action | Parameter | Default / advanced |
| --- | --- | --- |
| `display.off` | None | Default |
| `audio.volume` | value 0–100 | Default, adjustable output |
| `audio.mute` | enabled boolean | Default |
| `display.brightness` | hardware 5–100; software 15–100; optional expected method | Default, selected backend |
| `display.release` | None | Restore only an owned current software table |
| `scene.normal`, `scene.movie`, `scene.nightmovie` | Optional expected method | Default; configurable presets (default 100/45/20%, Night movie cap 25%); no sleep/pause/unmute |
| `media.toggle`, `media.next`, `media.previous` | Optional expected player | Advanced |
| `media.pause` | Optional expected player | Advanced, explicit pause supported only where implemented |
| `media.seekback`, `media.seekforward`, `media.subtitle`, `media.audio` | Fixed ±10 seconds or track cycle, expected player mpv | Advanced, private mpv IPC only |
| `scene.goodnight` | None | Default; optional supported pause with media grant |
| `timer.set` | value 1–180 minutes | Default, one owner per computer |
| `timer.cancel` | None | Timer owner |

Successful simple actions return `ok: true` and action. Viewing scenes return brightness/audio outcomes, including partial failure (502). Good Night reports individual mute/display-request/media-pause outcomes and can return 502 for partial failure. Timer cancellation does not undo actions already started.

Typical errors: 400 invalid JSON/action/range, 401 missing/expired/revoked credential, 403 forbidden origin/subnet or media scope, 404 unknown route/expired legacy page, 405 invalid legacy method, 409 unavailable brightness or stale brightness method, 413 oversized declared legacy body, 429 action rate limit, 500/502/503 native or service failure. An expired browser invitation returns 403. Timer ownership failures return 502 in this release.

This is an implementation reference, not a stable versioned third-party SDK. Browser API is intended for same-origin use by the bundled panel. [Security model](SECURITY.md) · [Operations](OPERATIONS.md).


## Per-device preferences

Authenticated same-origin POST to `/remote/api/preferences` accepts a complete preferences object with brightness_method (auto/hardware/software) and normal/movie/nightmovie, each containing integer brightness 15–100, volume_mode keep/cap/set and integer volume 0–100. The response includes the saved preferences. Invalid values, unknown fields, unavailable explicitly selected methods and unauthorized requests are rejected. Saving never executes native controls. Preferences are stored with the paired browser's hashed device ID and removed on revoke. Auto selects hardware first; explicit selections never silently fall back. The optional action method is a stale-method guard for slider and viewing-scene mutations.

The language preference is browser-local (not part of the device preferences API). Static locale resources remain subject to exact Host and source-subnet checks and are available on pairing-only endpoints; no control grant is created. Machine action identifiers and JSON fields remain language-independent. The UI localizes common errors/outcomes; unrecognized server diagnostics remain English for English UI or use a localized generic error. See [locale design](LOCALIZATION.md).

The media adapter rejects stale/unsupported player kinds and unsupported actions rather than forwarding arbitrary IPC. For a known mpv selection, loss of its socket fails the action instead of redirecting it to a different player. [Media setup and boundaries](MEDIA.md).
