# iPhone: one-tap computer remote

DozeDesk v0.3.2 requires no dedicated mobile app. The recommended entrance is a single Control Center shortcut opening the browser panel. Keep the separate Screen Off shortcut only if you want immediate display sleep without opening the panel.

## 1. Pair the phone

Connect to the same trusted Wi-Fi (LAN default), or to the selected Tailscale network. Scan the installer QR and tap **Open DozeDesk**. The browser redeems a one-time invitation automatically, without entering a key. The browser invitation expires after ten minutes (legacy pairing page after fifteen).

For an already installed computer, generate a fresh direct invite:

```bash
~/.local/bin/dozedesk remote pair --personalized
```

On Windows use `dozedesk.exe remote pair` (full installed path if needed). The Mac option signs a launcher with the panel URL only; no device cookie or API key is embedded. If signing is unavailable, the generic signed launcher asks for the panel URL once.

## 2. Add a single Control Center entry

Open the paired panel in Safari, tap **•••** and **Get Control Center shortcut**. Open the downloaded signed file in Shortcuts and confirm Add Shortcut; if the generic file asks for a URL, copy the panel URL from settings. Open Control Center, add a Shortcut control and select DozeDesk. Apple confirmation and control selection are manual platform steps.

Use the same Safari context for the launcher and pairing. A Home Screen web app is optional; its cookie storage may differ and require another invite. The panel is not an offline PWA. Browser authorization lasts up to 180 days or until revoked/cleared. New phone, changed address or cleared cookies may require fresh pairing.

## 3. Optional immediate Screen Off shortcut

Run `dozedesk pair` (or Mac `dozedesk pair --personalized`) and use the legacy download from the initial pairing page. Generic LAN/Tailscale templates ask for complete /sleep URL and Authorization (including Bearer) once. A personalized legacy file embeds the key and sends it to Apple for signing; this is optional and distinct from URL-only browser launcher signing.

LAN shortcut does not call Tailscale. Legacy Tailscale shortcut checks the current VPN state; if disconnected, it requests connection, waits five seconds, requests sleep and disconnects on normal success. If already connected, it leaves it connected. On network/intent error iOS can stop before disconnect; manually restore VPN if needed. The **browser launcher does not manage VPN automatically**; keep Tailscale connected while using a tailnet panel.

Optional Home Screen artwork: the legacy pairing page exports PNG from the canonical SVG in the browser. Choose it manually in the shortcut's Add to Home Screen icon preview. The signed file itself uses the standard Apple shortcut icon.

## 4. Acceptance checklist

- Pair in Safari, open/reopen panel from Control Center, verify state and a reversible volume adjustment.
- Verify old direct screen-off request, wake with physical mouse/keyboard, and check computer stays online subject to existing power policy.
- Schedule and cancel timer; verify a real timer only when ready for mute/display sleep.
- Test VPN connected/disconnected branches only if Tailscale is used.
- Test standalone Home Screen separately if desired.

The signed templates and desktop/browser delivery were tested; this full physical iPhone checklist remains an acceptance task, not a claim of completed tests.

[Apple Control Center](https://support.apple.com/guide/shortcuts/run-shortcuts-from-control-center-apd06a9201d4/ios) · [Apple signing](https://support.apple.com/en-gb/guide/shortcuts-mac/apd455c82f02/mac) · [Tailscale Shortcuts](https://tailscale.com/docs/features/mac-ios-shortcuts) · [Features](DOZEDESK.md).
