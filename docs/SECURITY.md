# Security and privacy

## Threat model

ScreenOff is a single-purpose agent for a private LAN or Tailscale. It is not a general remote desktop or secure internet gateway. The only state-changing operation is an authenticated display sleep request. It cannot run arbitrary commands, access files, unlock a computer or shut down the operating system.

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
