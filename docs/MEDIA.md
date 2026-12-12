# Optional media controls

DozeDesk's core display/audio/timer functions require no player integration. The computer owner must explicitly grant media control to a paired device with `dozedesk remote enable-media FULL_DEVICE_ID` or pair using `dozedesk remote pair --advanced`. Revocation and existing device scopes still apply.

## macOS: IINA / mpv

v0.4.3 implements a local client for the documented [mpv JSON IPC protocol](https://mpv.io/manual/stable/). IINA uses mpv and its installed CLI accepts `--mpv-*` options. DozeDesk does not edit player preferences or open a player itself. To opt in for a selected local video (replace the example file path):

```bash
socket="$(dozedesk media socket)"
/Applications/IINA.app/Contents/MacOS/iina-cli --no-stdin --mpv-input-ipc-server="$socket" "/path/to/movie.mkv"
```

Or for an existing standalone mpv installation:

```bash
mpv --input-ipc-server="$(dozedesk media socket)" "/path/to/movie.mkv"
```

Use one explicitly configured instance for this socket. Close it before launching another with the same socket. In IINA an owner can also configure the equivalent mpv option manually if the version supports it. An active responding session appears automatically on authorized devices. A missing, non-private or nonresponding socket does not grant access. No external tools are installed by DozeDesk; the player is optional.

Available controls: play/pause, previous/next playlist entry, explicit pause, position/duration, seek backward/forward 10 seconds on seekable media, subtitle cycling when tracks exist, and audio track cycling when multiple audio tracks exist. Position is a current sample, not a continuously synchronized playback clock. No remote file selection, script execution, arbitrary property access or full media library browsing. If a previously displayed mpv player disappears, its action fails rather than falling through to another player.

Spotify/Music use the existing bounded AppleScript controls if running; macOS may ask for automation permission. Windows retains global media-key requests (no player state or precise seek; explicit pause is not guaranteed). Plex Companion is not implemented: [Plex supported receivers](https://support.plex.tv/articles/203082707-supported-plex-companion-apps/) and [remote control requirements](https://support.plex.tv/articles/201812803-plex-companion-remote-control-issues/) vary by client. Do not substitute browser automation or expose a Plex token.

## Security and verification

mpv warns that its IPC is unauthenticated and not intended to be secure. The socket is fixed in the owner's private DozeDesk directory, not /tmp or a public port. The client verifies directory/socket ownership and type, uses bounded connection/read deadlines, and sends only predefined actions. Do not configure this socket on shared/network storage or expose it over TCP. An advanced device never receives the media file path or title. [Security model](SECURITY.md).

CI runs actual standalone mpv on disposable Linux with a synthetic clip and no physical output, while macOS unit tests exercise the same UNIX socket client. The development Mac's installed IINA 1.4.4 bundled library failed standalone loading (rpath and libplacebo symbol mismatch); installed files were not changed. GUI-level IINA and physical player acceptance remain conditional, not asserted from the protocol test. [Testing](engineering/TESTING.md).

Developers can run `python3 scripts/test-mpv-ipc.py` with mpv, ffmpeg and Go installed, using an isolated disposable session. This is not a runtime dependency.
