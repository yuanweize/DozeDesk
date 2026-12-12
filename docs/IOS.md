# iPhone: one-tap computer remote

DozeDesk v0.4.2 requires no dedicated mobile app. The recommended entrance is a single Control Center shortcut opening the browser panel. Keep the separate Screen Off shortcut only if you want immediate display sleep without opening the panel.

## 1. Pair the phone

Connect to the same trusted Wi-Fi (LAN default), or to the selected Tailscale network. Scan the installer QR and tap **Open DozeDesk**. The browser redeems a one-time invitation automatically, without entering a key. The browser invitation expires after ten minutes (legacy pairing page after fifteen).

For an already installed computer, generate a fresh direct invite:

```bash
~/.local/bin/dozedesk remote pair --personalized
```

On Windows use `dozedesk.exe remote pair` (full installed path if needed). The Mac option signs a launcher with the panel URL only; no device cookie or API key is embedded. If signing is unavailable, the generic signed launcher asks for the panel URL once.

## 2. Add a single Control Center entry

Both pairing and control pages select the browser language automatically. Change it in the top-right language selector; the preference is browser-local and independent of device authorization.

Open the paired panel in your usual browser (the same browser that will open from your shortcut), tap **Settings** → **Control Center & shortcuts** → **Download signed shortcut**, open the file in Files/Shortcuts and confirm Add Shortcut; if the generic file asks for a URL, copy the panel URL from that section. Open Control Center, add a Shortcut control and select DozeDesk. Apple confirmation and control selection are manual platform steps.

Use the same browser context for the launcher and pairing. Chrome and Safari can use separate cookie stores; changing the default browser may require fresh pairing. A Home Screen web app is optional; its cookie storage may differ and require another invite. The panel is not an offline PWA. Browser authorization lasts up to 180 days or until revoked/cleared. New phone, changed address or cleared cookies may require fresh pairing.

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

## Repairing launchers created before v0.3.4 (historical issue)

The previous URL action used an incorrect parameter name. Remove the broken DozeDesk shortcut and add the corrected one, or edit its URL action to the panel address. Existing browser pairing remains valid. On macOS, `dozedesk remote launcher` prepares signed URL-only launchers for configured endpoints without changing device grants. The v0.3.4 experimental local HTTP import scheme failed on a physical iPhone and was removed in v0.3.5. Apple documents iCloud share links and shortcut files. Local signing does not create an iCloud share link. There is no supported automatic silent import. Use the signed file or manually create URL → Open URLs in Shortcuts. iOS still requires user confirmation. See [Apple sharing guide](https://support.apple.com/guide/shortcuts/share-shortcuts-apdf01f8c054/ios).


## Optional official iCloud share link

Apple's supported sharing UI is separate from the signing CLI. On a Mac, import a URL-only DozeDesk shortcut into Shortcuts, inspect its actions, choose Share → Copy iCloud Link, and confirm sharing. Do not share any legacy bearer key or pairing invitation. An iCloud link can be opened by anyone who obtains it; use a generic URL-only launcher if publishing to multiple users.

The computer owner may register an actual Apple-issued link with `dozedesk remote share-link "https://www.icloud.com/shortcuts/<actual-32-hex-ID>"` (replace the placeholder with the real link). Use `dozedesk remote share-link clear` to remove it. Only a paired browser receives the configured URL and displays the Apple entry. The app validates the URL shape, not the contents of the shared workflow. DozeDesk does not automatically publish a shortcut, upload pairing secrets, create a share ID or silently install on a phone. Without a registered link, signed file download and manual URL/Open URLs creation remain the supported paths.

[Apple official sharing guide](https://support.apple.com/en-euro/guide/shortcuts-mac/apdf01f8c054/mac) · [Apple command-line signing](https://support.apple.com/en-gb/guide/shortcuts-mac/apd455c82f02/mac).
