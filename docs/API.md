# Local API reference

Current contract: v0.4.0. The API is local HTTP on the configured exact private IPv4 address, default port 18745. Example addresses are illustrative. No public access, arbitrary command endpoint, CORS or TLS listener.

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

State contains `ok`, `host`, `version`, `mode`, `audio` (volume/muted object or null), `brightness` (percentage or null), `brightness_mode` (hardware/software or empty), `icloud_share_url` (empty or locally registered official URL), `media`, `advanced`, `shortcut_preconfigured`, `volume_writable`, and `timer` (null or due Unix seconds and owned boolean). Media availability is not actual playback state; volume_writable is a platform capability flag, not proof every audio output supports it.

## Fixed browser actions

JSON object: `action` plus the applicable `value` integer or `enabled` boolean. Unknown fields and trailing JSON are rejected. Maximum body 2048 bytes. Actions are serialized with a worker-wide 120 ms minimum interval for browser mutations.

| Action | Parameter | Default / advanced |
| --- | --- | --- |
| `display.off` | None | Default |
| `audio.volume` | value 0–100 | Default, adjustable output |
| `audio.mute` | enabled boolean | Default |
| `display.brightness` | hardware 5–100; software 15–100 | Default, detected backend |
| `scene.normal`, `scene.movie`, `scene.nightmovie` | None | Default; 100/45/20% brightness, Night movie caps volume at 25%; no sleep/pause/unmute |
| `media.toggle`, `media.next`, `media.previous` | None | Advanced |
| `media.pause` | None | Advanced, explicit pause supported only where implemented |
| `scene.goodnight` | None | Default; optional supported pause with media grant |
| `timer.set` | value 1–180 minutes | Default, one owner per computer |
| `timer.cancel` | None | Timer owner |

Successful simple actions return `ok: true` and action. Viewing scenes return brightness/audio outcomes, including partial failure (502). Good Night reports individual mute/display-request/media-pause outcomes and can return 502 for partial failure. Timer cancellation does not undo actions already started.

Typical errors: 400 invalid JSON/action/range, 401 missing/expired/revoked credential, 403 forbidden origin/subnet or media scope, 404 unknown route/expired legacy page, 405 invalid legacy method, 409 unavailable brightness, 413 oversized declared legacy body, 429 action rate limit, 500/502/503 native or service failure. An expired browser invitation returns 403. Timer ownership failures return 502 in this release.

This is an implementation reference, not a stable versioned third-party SDK. Browser API is intended for same-origin use by the bundled panel. [Security model](SECURITY.md) · [Operations](OPERATIONS.md).
