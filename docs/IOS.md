# iPhone pairing and shortcuts

For the new DozeDesk browser remote and one Control Center launcher, see [DozeDesk](DOZEDESK.md). This page documents the original immediate Screen Off shortcut, which remains compatible.

ScreenOff offers two modes. Choose the transport on the desktop installer, not on the phone:

- LAN: direct IPv4 HTTP to the local computer. No VPN action.
- Tailscale: direct HTTP through the Tailscale encrypted tunnel. Requires Tailscale installed and signed in on iPhone and desktop.

## Import

Scan the terminal QR or open the displayed pairing URL. The page is hosted by the same agent. Tap the button and open the downloaded signed .shortcut file. Confirm Add Shortcut. For generic templates paste the URL and complete Authorization value into the two Apple import questions.

On macOS, `--personalized` creates a signed file with these values already embedded. Apple receives the file for validation. Generic templates omit both values until the phone's import step.

Apple's signing and import confirmations are intentional platform requirements:
- https://support.apple.com/en-gb/guide/shortcuts-mac/apd455c82f02/mac
- https://support.apple.com/guide/shortcuts/apdf330fd3a0/ios
- https://support.apple.com/guide/shortcuts/apd735880972/ios

## Home Screen artwork

The single canonical artwork is SVG. For iOS Home Screen photo selection, tap Save Home Screen image to export a PNG from that SVG locally in the browser, then save it to Photos/Files. No separately designed raster icon is stored. In the shortcut's menu select Add to Home Screen, tap the icon preview, and choose the photo/file. The .shortcut file itself uses the standard Apple shortcut icon; the custom picture is not silently installed into the system launcher.

## Test checklist

1. LAN: turn Tailscale off on the phone, tap shortcut, grant network permission, verify the display sleeps and Mac/PC stays online.
2. LAN: move mouse to wake display.
3. Tailscale: with VPN connected, verify it remains connected after successful execution.
4. Tailscale: with VPN disconnected, verify it connects temporarily and returns to disconnected after success.
5. Tailscale: simulate unreachable server; note that iOS may stop before Disconnect. Manually restore VPN if needed.

Tailscale native Shortcuts documentation: https://tailscale.com/docs/features/mac-ios-shortcuts
