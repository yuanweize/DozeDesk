# Security and privacy

**Current baseline: v0.4.3.** DozeDesk is a narrowly scoped controller for a trusted private LAN or Tailscale, not a general-purpose remote desktop or secure internet gateway. No public forwarding, shell execution, file browsing, OS shutdown or unlock. No analytics, required account or cloud relay.

## Two separate credential systems

| | Legacy Screen Off | Browser remote |
| --- | --- | --- |
| Authority | /status and /sleep only | Display, audio, available brightness, viewing presets, Good Night, owner-bound timer; optional media |
| Secret | Random 32-byte bearer key | Random 32-byte device cookie |
| Pairing | Random 24-byte capability, 15 minutes; newest legacy page replaces previous | Random 32-byte invite, ten minutes, single redemption |
| Persistence | Key in private config.json | Hash-indexed device record, expires after 180 days |
| Revocation | Purge and reinstall to rotate all credentials | Local device-specific revoke |
| Native shortcut | Generic asks for URL and Authorization; personalized file embeds dedicated key | URL-only launcher contains no cookie or key |

The bearer key is never put into the legacy request URL. A legacy pairing page can reveal it; protect the entire link. Direct browser invitations are sent in the URL fragment (not HTTP path), removed from browser history before redemption via POST. The invitation registry stores only a digest, but the combined legacy pairing state can contain the browser invitation URL; all local pairing state is sensitive. Personalized legacy shortcuts also contain the bearer key. The server stores device token digests, not the raw device cookie.

Browser cookie is host-only, HttpOnly, SameSite=Strict, path /remote/. In ordinary HTTP mode Secure cannot be set. No automatic transfer of legacy key privileges to browser or vice versa. Device records and independent media overrides are checked for each action; an orphan override cannot resurrect a revoked identity.

## Request boundary

- Bind exact configured private IPv4 endpoints, check source subnet and exact Host. Reject a mismatched Origin if supplied. Browser POSTs additionally require matching Origin and `X-DozeDesk: 1`.
- Pairing-only LAN endpoint permits initial legacy pairing page but not control operations.
- No permissive CORS; no-store, no-referrer, frame denial, restrictive CSP, no external scripts and browser permissions policy.
- Fixed typed action IDs, ranges, bounded JSON, serialized actions and rate limits. No user-supplied shell command. Legacy POST /sleep is separate from browser API.
- HTTP header/read/write timeouts and bounded header size. A connection can activate a macOS worker before rejection.
- State directory private on macOS (0700, sensitive files 0600); Windows relies on per-user AppData permissions. Local account compromise is outside this boundary.

These measures defend ordinary cross-origin requests and narrow authorized effects. They do not authenticate the transport itself, prevent all denial-of-service or defend against a malicious device on an untrusted network.

## Transport

LAN HTTP is plaintext. Use a trusted home network; do not expose via router port forwarding, public tunnels or untrusted Wi-Fi. Tailscale is optional and provides encrypted transport while its network is connected. No native TLS listener or supported reverse-proxy TLS setup in this release. Exact address must remain available (DHCP reservation recommended).

## Permissions and revocation

List devices with `dozedesk remote devices`. Use `dozedesk remote enable-media ID` or `disable-media ID` only for an intended device. The device cannot elevate itself through the browser. `dozedesk remote revoke ID` invalidates that browser grant and prevents future timer effects once ownership is rechecked. Already accepted actions cannot be undone. Cookie expiry or cleared browser storage requires fresh pairing.

If the legacy key or broader local state is compromised, stop with `dozedesk uninstall --purge` and reinstall. This invalidates all phone grants and cancels pending timer, not just the exposed legacy key. Do not share real keys, local pairing links, config files or signed personalized shortcuts. If a Windows firewall rule was explicitly installed, remove the applicable DozeDesk-Private (or historical ScreenOff-Private) rule with administrator approval.

## Apple signing and privacy

Public generic templates contain no personalized values. Optional macOS signing sends the relevant shortcut to Apple: legacy personalized shortcut includes the dedicated key; browser launcher includes only the panel URL. Decline personalized signing to use generic files. Apple import and network permission confirmations remain manual. The legacy Tailscale shortcut tries to restore its original VPN state on success, but iOS may stop execution on errors. The browser launcher does not manage VPN.

## Timers and native effects

One owner-bound timer, limited to 180 minutes; persisted until claimed. More than five minutes late is discarded. Claim before executing avoids automatic repeat but can leave a missed or partial scene after a crash. No wake lock, whole-system sleep or automatic wake. Screen/media command acknowledgement does not verify physical panel or player state.

## Build security and reporting

Production v0.4.3 uses Go 1.26.12, with govulncheck 1.11.0 in native CI/release verification. Previous local Go 1.26.5 reported 22 reachable standard-library advisories; patched scan returned no known vulnerabilities. This is point-in-time static analysis, not a penetration test. See [security build audit](engineering/security-v0.3.2.md).

Report privately via [security policy](../SECURITY.md). [API](API.md) · [Operations](OPERATIONS.md) · [Test boundaries](engineering/TESTING.md).

## Display action diagnostics (v0.3.3)

Only an authorized native display request is journaled, immediately before and after the OS call. The private local JSONL files contain UTC timestamp, fixed source, validated peer IP (where applicable), a 12-character device digest prefix and request outcome, not raw credentials, cookies, URL fragments or user-provided payloads. Rotate at 128 KiB, retain one previous file; total approximately 256 KiB. No new listener, polling or telemetry. A write failure is reported in the existing runtime log and does not block the requested display action. Purge removes both files. Treat peer addresses and diagnostic files as private.

## URL-only launcher delivery (v0.3.4)

The launcher route is intentionally readable without a browser cookie on a configured control endpoint, because file download/import may occur outside the paired browser cookie context. The unsupported local-HTTP import scheme was removed in v0.3.5. It contains only the endpoint URL, which the requesting client already knows. It never contains an invite, API key or device cookie. All control and device state routes still require their existing credentials. Endpoint-specific signed files live under launchers-v2; obsolete per-device launcher files are no longer used.


## Current display and sharing boundary

Brightness writes target only the detected active, non-mirrored primary display on Mac. Software values are limited to 15–100%; validated finite per-channel color tables and a bounded private calibration journal are required. No arbitrary gamma data or VCP command is exposed to remote clients. The session lease keeps the same worker passive after a native gamma write to avoid the observed OS exit reset of external calibration. No wake lock, boot replay, polling writes or attempt to override changed external calibration. Viewing scenes cannot call display sleep or media commands.

An optional official iCloud share URL can be registered only by the local CLI. It is not a control credential and is returned only to an authorized browser. URL shape validation does not validate the contents of an Apple-hosted shortcut; inspect it before sharing/importing. No automatic Apple account access or upload occurs.


v0.4.1 stores bounded, validated preferences per authenticated device, not globally. A preference save requires the same origin and mutation header as other control operations and does not change native state. Gamma ownership is in-memory and scoped to the current process/display; stale journal entries cannot authorize restoration.

## Locale resources (v0.4.2)

Only allowlisted embedded language files and a static script are served on the dedicated locale routes, under existing Host/subnet/origin checks. Catalogs contain UI strings, never credentials, host values or user data. The browser requests one selected catalog and stores only a language code in localStorage. No external translation requests, analytics, new permission or control endpoint. Text is assigned as text nodes/attributes, not interpreted as translated HTML. The API protocol and access rules are unchanged.


## Optional local mpv IPC (v0.4.3)

mpv JSON IPC itself is not a secure remote protocol. The macOS adapter connects only to a fixed mpv.sock inside the current owner's private state directory (0700, owned by that UID), rejects symlinks/non-sockets/foreign owners, uses bounded deadlines, JSON message IDs and response size limits, and forwards only fixed playback actions. It never accepts a caller-selected socket path, raw command/property, media path, URL, shell operation or arbitrary arguments. Player status is exposed only to media-authorized devices and contains no paths/titles. The owner must explicitly configure or launch the media player with that private socket; no background player or public IPC endpoint is created. A process running as the same OS user is already inside this trust boundary.
