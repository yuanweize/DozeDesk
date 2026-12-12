# Security and privacy

## Threat model

DozeDesk / ScreenOff is a narrowly scoped agent for a private LAN or Tailscale. It is not a general remote desktop or secure internet gateway. The legacy key permits only the original display sleep request; the separate DozeDesk device credential permits a fixed, typed set of display/audio/timer actions and opt-in media controls. It cannot run arbitrary commands, access files, unlock a computer or shut down the operating system.

- 32 random bytes for the API key, 24 random bytes for an independent pairing capability.
- The API key is sent in the Authorization header, never in the request URL.
- Pairing capability expires after 15 minutes; the newest link replaces the prior link.
- The pairing link can reveal the key, so treat it like a secret until expiration.
- Exact Host and Origin checks, source subnet restriction, private interface binding, POST-only action, no permissive CORS, no caching, no external scripts, timeouts and rate limiting.
- Configuration and personalized shortcuts are stored in the user's configuration folder. On Unix, files use 0600 permissions and the state directory is private. Windows uses the user's AppData permissions.
- LAN HTTP has no encryption. Use trusted Wi-Fi with WPA2/WPA3 and do not forward its port or expose it via a public tunnel. Tailscale provides encrypted transport if desired.
- Personalized macOS signing sends a copy of the shortcut, including its dedicated API key, to Apple for validation. Use the credential-free generic template if that is unacceptable.
- Native signed shortcuts and the initial pairing page require explicit user confirmation. No telemetry or analytics is included.

## Revocation

If the key is exposed, stop the agent with `screenoff uninstall --purge`, then install again to generate a new random key. Existing imported shortcuts are invalid until re-paired. If Windows retained the optional firewall rule, remove it from an elevated PowerShell with `Remove-NetFirewallRule -Name ScreenOff-Private`. The app does not open a public firewall rule.

## Report issues

Report security issues privately to the maintainer; never paste real keys, local pairing links, or personalized shortcuts in public issue trackers. Redact network details if sensitive.

## Socket activation (macOS)

launchd retains the exact configured private IPv4 listeners even after the worker exits. The worker validates the inherited listener addresses, remote subnet, Host, Origin and authentication before any operation. A connection can activate a worker even if it is later rejected; private network only. Fixed address availability remains required at registration/login.

## Known limitations

No end-to-end TLS on LAN, no physical monitor state sensing, no guarantee of VPN cleanup if iOS stops an action on error, and fixed private IP per configuration (DHCP reservation recommended). Initial v0.1.0 Windows runtime and generic iOS import are not yet verified on physical devices.


## DozeDesk browser credentials (0.3)

- A locally generated 256-bit invitation expires in ten minutes, is single-use, and travels in the URL fragment (not request path). Redemption consumes the invitation before issuing a fresh 256-bit device cookie. Only SHA-256 digest and device metadata are persisted; the raw cookie is not stored by the server.
- Default scope: display sleep, supported brightness, volume, mute, Good Night and bounded timer. Media is separate opt-in, configured by the computer owner via local CLI. The legacy bearer key is never accepted on the browser API, and browser cookies are not accepted on legacy routes.
- Exact Host and source subnet checks, exact Origin plus X-DozeDesk header on POST, strict JSON decoding, bounded request body, no CORS, host-only HttpOnly SameSite=Strict cookie, no third-party scripts, no permission self-escalation. Device records are individually revocable; cookie expires after 180 days.
- HTTP does not encrypt cookies or requests. A malicious network observer can steal credentials; use trusted Wi-Fi or the encrypted Tailscale transport. Do not expose this service publicly. No TLS reverse proxy setup is claimed by this release.
- The URL-only launcher contains the panel address, no device cookie or API key. Personalized signing can send the local URL to Apple; the generic template contains no address or credentials.
- Timer is owner-bound, limited to 180 minutes, persists locally, expires if more than five minutes late, and is consumed before executing an allowlisted scene. No repeat after a crash during effects. Revocation prevents future execution; an already accepted action cannot be recalled.
