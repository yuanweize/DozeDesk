package dozedesk

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const remoteCookie = "dozedesk_device"
const remoteLifetime = 180 * 24 * time.Hour

var hex64 = regexp.MustCompile("^[0-9a-f]{64}$")

type deviceRecord struct {
	Shortcut bool   `json:"shortcut,omitempty"`
	ID       string `json:"id"`
	Name     string `json:"name"`
	Expires  int64  `json:"expires"`
	Advanced bool   `json:"advanced"`
}
type remoteInvite struct {
	Shortcut bool  `json:"shortcut,omitempty"`
	Expires  int64 `json:"expires"`
	Advanced bool  `json:"advanced"`
}
type AudioState struct {
	Volume int  `json:"volume"`
	Muted  bool `json:"muted"`
}
type remoteOps struct {
	audio               func() (AudioState, error)
	volume              func(int) error
	mute                func(bool) error
	brightness          func() (int, error)
	brightnessInfo      func() (int, string, error)
	brightnessCaps      func() brightnessCapabilities
	setBrightnessMethod func(string, int) error
	releaseBrightness   func() error
	canSetVolume        func() bool
	setBrightness       func(int) error
	media               func(string) error
	mediaAvailable      func() bool
	mediaDetails        func() *PlayerInfo
	mediaFor            func(string, string) error
}

func nativeRemoteOps() *remoteOps {
	return &remoteOps{audio: readAudio, volume: setAudioVolume, mute: setAudioMute, brightness: readBrightness, brightnessInfo: readBrightnessInfo, brightnessCaps: nativeBrightnessCapabilities, setBrightnessMethod: setNativeBrightness, releaseBrightness: releaseNativeBrightness, canSetVolume: volumeWritable, setBrightness: setBrightness, media: mediaAction, mediaAvailable: mediaAvailable, mediaDetails: nativeMediaInfo, mediaFor: nativeMediaActionFor}
}
func digest(s string) string           { d := sha256.Sum256([]byte(s)); return hex.EncodeToString(d[:]) }
func devicePath(dir, id string) string { return filepath.Join(dir, "remote-devices", id+".json") }
func readDevice(dir, id string) (deviceRecord, error) {
	var d deviceRecord
	if !hex64.MatchString(id) {
		return d, errors.New("invalid device")
	}
	if e := readJSON(devicePath(dir, id), &d); e != nil {
		return d, e
	}
	if d.ID != id || d.Expires <= time.Now().Unix() {
		return d, errors.New("expired device")
	}
	var permission struct {
		Advanced bool `json:"advanced"`
	}
	if e := readJSON(filepath.Join(dir, "remote-devices", id+".media.json"), &permission); e == nil {
		d.Advanced = permission.Advanced
	} else if !os.IsNotExist(e) {
		d.Advanced = false
	}

	return d, nil
}
func cleanupRemoteInvites(dir string) {
	folder := filepath.Join(dir, "remote-invites")
	files, _ := os.ReadDir(folder)
	for _, f := range files {
		id := strings.TrimSuffix(f.Name(), ".json")
		if !hex64.MatchString(id) || f.IsDir() {
			continue
		}
		path := filepath.Join(folder, id+".json")
		var inv remoteInvite
		if readJSON(path, &inv) == nil && inv.Expires <= time.Now().Unix() {
			_ = os.Remove(path)
			_ = os.Remove(filepath.Join(folder, id+".shortcut"))
		}
	}
}
func remotePair(dir string, c Config, advanced, personal bool) (string, error) {
	cleanupRemoteInvites(dir)
	code, e := randomHex(32)
	if e != nil {
		return "", e
	}
	var base string
	for _, ep := range c.Endpoints {
		if ep.Mode != "pair-only" && ep.IP == c.PairIP {
			base = ep.URL(c.Port) + "/remote/"
			break
		}
	}
	if base == "" {
		for _, ep := range c.Endpoints {
			if ep.Mode != "pair-only" {
				base = ep.URL(c.Port) + "/remote/"
				break
			}
		}
	}
	if base == "" {
		return "", errors.New("no remote endpoint")
	}
	inv := remoteInvite{Expires: time.Now().Add(10 * time.Minute).Unix(), Advanced: advanced}
	if personal {
		if e = prepareLauncher(dir, base); e == nil {
			inv.Shortcut = true
		} else {
			fmt.Fprintln(os.Stderr, "Warning: using generic DozeDesk shortcut:", e)
		}
	}

	inv.Expires = time.Now().Add(10 * time.Minute).Unix()
	if e = writeJSON(filepath.Join(dir, "remote-invites", digest(code)+".json"), inv); e != nil {
		return "", e
	}
	return base + "#" + code, nil
}
func decodeRemote(w http.ResponseWriter, r *http.Request, v any) error {
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		return errors.New("JSON required")
	}
	r.Body = http.MaxBytesReader(w, r.Body, 2048)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if e := d.Decode(v); e != nil {
		return e
	}
	if e := d.Decode(new(any)); e != io.EOF {
		return errors.New("trailing data")
	}
	return nil
}
func remoteError(w http.ResponseWriter, status int, msg string) {
	jsonReply(w, status, M{"ok": false, "error": msg})
}
func (a *agent) remoteDevice(r *http.Request) (deviceRecord, error) {
	c, e := r.Cookie(remoteCookie)
	if e != nil || !hex64.MatchString(c.Value) {
		return deviceRecord{}, errors.New("pairing required")
	}
	return readDevice(a.dir, digest(c.Value))
}
func (a *agent) redeem(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Code string `json:"code"`
		Name string `json:"name"`
	}
	if decodeRemote(w, r, &body) != nil || !hex64.MatchString(body.Code) || len(body.Name) > 80 {
		remoteError(w, 400, "Invalid pairing request")
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	p := filepath.Join(a.dir, "remote-invites", digest(body.Code)+".json")
	var inv remoteInvite
	if readJSON(p, &inv) != nil || inv.Expires <= time.Now().Unix() {
		remoteError(w, 403, "Pairing link expired or already used")
		return
	}
	// Consume first: an invite can authorize at most one device, even across a crash.
	if e := os.Remove(p); e != nil {
		remoteError(w, 403, "Pairing link unavailable")
		return
	}
	token, e := randomHex(32)
	if e != nil {
		remoteError(w, 500, "Pairing failed")
		return
	}
	id := digest(token)
	name := strings.TrimSpace(body.Name)
	if name == "" {
		name = "Phone"
	}
	d := deviceRecord{ID: id, Name: name, Expires: time.Now().Add(remoteLifetime).Unix(), Advanced: inv.Advanced}

	if e = writeJSON(devicePath(a.dir, id), d); e != nil {
		remoteError(w, 500, "Pairing failed; create a new link")
		return
	}
	http.SetCookie(w, &http.Cookie{Name: remoteCookie, Value: token, Path: "/remote/", HttpOnly: true, SameSite: http.SameSiteStrictMode, Secure: r.TLS != nil, MaxAge: int(remoteLifetime.Seconds())})
	jsonReply(w, 200, M{"ok": true})
}
func (a *agent) remoteHandler(w http.ResponseWriter, r *http.Request, ep Endpoint) {
	path := r.URL.Path
	if ep.Mode == "pair-only" {
		remoteError(w, 404, "Unavailable on pairing-only interface")
		return
	}
	// The launcher contains only this endpoint's URL, never authorization.
	// The Shortcuts importer is a separate app and does not inherit Safari cookies.
	if path == "/remote/shortcut" && r.Method == "GET" {
		b, personal, e := launcherFile(a.dir, ep.URL(a.config.Port)+"/remote/")
		if e != nil {
			remoteError(w, 503, "Shortcut unavailable")
			return
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Disposition", "attachment; filename=DozeDesk.shortcut")
		if personal {
			w.Header().Set("X-DozeDesk-Preconfigured", "1")
		}
		_, _ = w.Write(b)
		return
	}
	if r.Method == "GET" {
		files := map[string]struct{ file, kind string }{
			"/remote/":         {"remote.html", "text/html; charset=utf-8"},
			"/remote/app.css":  {"remote.css", "text/css; charset=utf-8"},
			"/remote/app.js":   {"remote.js", "application/javascript; charset=utf-8"},
			"/remote/icon.svg": {"icon.svg", "image/svg+xml"},
		}
		if f, ok := files[path]; ok {
			embeddedAsset(w, r, f.file, f.kind)
			return
		}
	}
	// No permissive CORS; all browser mutations require an exact origin and custom header.
	if r.Method == "POST" && (r.Header.Get("Origin") != "http://"+r.Host || r.Header.Get("X-DozeDesk") != "1") {
		remoteError(w, 403, "Origin rejected")
		return
	}
	if path == "/remote/api/pair" && r.Method == "POST" {
		a.redeem(w, r)
		return
	}
	d, e := a.remoteDevice(r)
	if e != nil {
		remoteError(w, 401, "Pair this phone first")
		return
	}

	ops := a.remote
	if ops == nil {
		ops = nativeRemoteOps()
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	// Re-read authorization inside the action lock so a local revocation takes effect.
	d, e = readDevice(a.dir, d.ID)
	if e != nil {
		remoteError(w, 401, "Device revoked")
		return
	}
	prefs := loadPreferences(a.dir, d.ID)
	if path == "/remote/api/preferences" && r.Method == "POST" {
		var proposed remotePreferences
		if decodeRemote(w, r, &proposed) != nil {
			remoteError(w, 400, "Invalid preferences")
			return
		}
		if e = proposed.validate(); e != nil {
			remoteError(w, 400, e.Error())
			return
		}
		if proposed.BrightnessMethod != prefs.BrightnessMethod && proposed.BrightnessMethod != "auto" {
			caps := ops.capabilities()
			if v, _ := caps.selectMethod(proposed.BrightnessMethod); v == nil {
				remoteError(w, 409, "Requested brightness method unavailable")
				return
			}
		}
		if time.Since(a.remoteLast) < 120*time.Millisecond {
			remoteError(w, 429, "Please retry")
			return
		}
		a.remoteLast = time.Now()
		if e = writeJSON(preferencesPath(a.dir, d.ID), proposed); e != nil {
			remoteError(w, 500, "Could not save preferences")
			return
		}
		jsonReply(w, 200, M{"ok": true, "preferences": proposed})
		return
	}
	if path == "/remote/api/state" && r.Method == "GET" {
		audio, ae := ops.audio()
		caps := ops.capabilities()
		brightness, kind := caps.selectMethod(prefs.BrightnessMethod)

		var av any
		if ae == nil {
			av = audio
		}
		var player *PlayerInfo
		media := false
		if d.Advanced {
			if ops.mediaDetails != nil {
				player = ops.mediaDetails()
				media = player != nil
			} else {
				media = ops.mediaAvailable()
			}
		}
		host, _ := os.Hostname()
		jsonReply(w, 200, M{"ok": true, "host": host, "version": version, "mode": ep.Mode, "audio": av, "brightness": brightness, "brightness_mode": kind, "brightness_capabilities": caps, "preferences": prefs, "media": media, "player": player, "advanced": d.Advanced, "icloud_share_url": readShareLink(a.dir), "shortcut_preconfigured": launcherReady(a.dir, ep.URL(a.config.Port)+"/remote/"), "volume_writable": volumeWritable(), "timer": a.timerStatus(d.ID)})
		return
	}
	if path != "/remote/api/action" || r.Method != "POST" {
		remoteError(w, 404, "Unknown operation")
		return
	}
	var input struct {
		Action  string `json:"action"`
		Value   *int   `json:"value,omitempty"`
		Enabled *bool  `json:"enabled,omitempty"`
		Method  string `json:"method,omitempty"`
		Player  string `json:"player,omitempty"`
	}
	if decodeRemote(w, r, &input) != nil {
		remoteError(w, 400, "Invalid action")
		return
	}
	if time.Since(a.remoteLast) < 120*time.Millisecond {
		remoteError(w, 429, "Please retry")
		return
	}
	a.remoteLast = time.Now()
	var err error
	switch input.Action {
	case "display.off":
		err = a.requestDisplaySleep("browser.display.off", r.RemoteAddr, d.ID)
	case "audio.volume":
		if input.Value == nil || *input.Value < 0 || *input.Value > 100 {
			remoteError(w, 400, "Volume must be 0–100")
			return
		}
		err = ops.volume(*input.Value)
	case "audio.mute":
		if input.Enabled == nil {
			remoteError(w, 400, "Mute requires a boolean")
			return
		}
		err = ops.mute(*input.Enabled)
	case "display.brightness":
		if input.Value == nil || *input.Value < 5 || *input.Value > 100 {
			remoteError(w, 400, "Brightness must be 5–100")
			return
		}
		caps := ops.capabilities()
		value, kind := caps.selectMethod(prefs.BrightnessMethod)
		if value == nil {
			remoteError(w, 409, "Brightness unavailable; select an available method")
			return
		}
		if input.Method != "" && input.Method != kind {
			remoteError(w, 409, "Brightness method changed; refresh and try again")
			return
		}
		if kind == "software" && *input.Value < 15 {
			remoteError(w, 400, "Software dimming must be 15–100")
			return
		}
		err = ops.applyBrightness(kind, *input.Value)
	case "display.release":
		if ops.releaseBrightness == nil {
			remoteError(w, 409, "Software dimming unavailable")
			return
		}
		err = ops.releaseBrightness()

	case "media.toggle", "media.next", "media.previous", "media.pause", "media.seekback", "media.seekforward", "media.subtitle", "media.audio":
		if !d.Advanced {
			remoteError(w, 403, "Media control not enabled or unavailable")
			return
		}
		if ops.mediaFor != nil {
			err = ops.mediaFor(input.Player, input.Action)
		} else if ops.mediaAvailable() && input.Player == "" && (input.Action == "media.toggle" || input.Action == "media.next" || input.Action == "media.previous" || input.Action == "media.pause") {
			err = ops.media(input.Action)
		} else {
			remoteError(w, 403, "Media control not enabled or unavailable")
			return
		}
	case "scene.normal", "scene.movie", "scene.nightmovie":
		result := a.viewingScene(ops, input.Action, prefs, input.Method)
		status := 200
		if result["ok"] != true {
			status = 502
		}
		jsonReply(w, status, result)
		return
	case "scene.goodnight":
		result := a.goodnight(ops, d.Advanced, "browser.goodnight", r.RemoteAddr, d.ID)
		status := 200
		if result["ok"] != true {
			status = 502
		}
		jsonReply(w, status, result)
		return
	case "timer.set":
		if input.Value == nil || *input.Value < 1 || *input.Value > 180 {
			remoteError(w, 400, "Timer must be 1–180 minutes")
			return
		}
		err = a.setTimer(d, *input.Value)
	case "timer.cancel":
		err = a.cancelTimer(d.ID)
	default:
		remoteError(w, 400, "Unknown action")
		return
	}
	if err != nil {
		remoteError(w, 502, "Operation unavailable or rejected by the computer")
		return
	}
	jsonReply(w, 200, M{"ok": true, "action": input.Action})
}
func (a *agent) goodnight(ops *remoteOps, advanced bool, source, peer, device string) M {
	// No whole-system sleep, no arbitrary app launch. Always report individual outcomes.
	pause := "not requested"
	if advanced && ops.mediaAvailable() && explicitPauseAvailable() {
		if ops.media("media.pause") == nil {
			pause = "requested"
		} else {
			pause = "failed"
		}
	}
	mute := ops.mute(true) == nil
	off := a.requestDisplaySleep(source, peer, device) == nil
	return M{"ok": mute && off && pause != "failed", "action": "scene.goodnight", "muted": mute, "display_sleep_requested": off, "media_pause": pause}
}
func remoteCommand(dir string, c Config, args []string) error {
	if len(args) == 2 && args[0] == "pair" && (args[1] == "--help" || args[1] == "-h") {
		printCLIHelp()
		return nil
	}
	if len(args) == 0 || args[0] == "pair" {
		advanced, personal := false, false
		for _, arg := range args[min(1, len(args)):] {
			switch arg {
			case "--advanced":
				advanced = true
			case "--personalized":
				personal = true
			default:
				return errors.New("usage: dozedesk remote pair [--advanced] [--personalized]")
			}
		}
		url, e := remotePair(dir, c, advanced, personal)
		if e != nil {
			return e
		}
		fmt.Println("DozeDesk · " + cliText("Scan once to pair (10 minutes, single use):") + "\n" + url)
		printQR(url)
		return nil
	}
	switch args[0] {
	case "share-link":
		return setShareLink(dir, args[1:])
	case "launcher":
		if len(args) != 1 {
			return errors.New("usage: dozedesk remote launcher")
		}
		for _, ep := range c.Endpoints {
			if ep.Mode != "pair-only" {
				base := ep.URL(c.Port) + "/remote/"
				if e := prepareLauncher(dir, base); e != nil {
					return e
				}
				fmt.Println(cliText("Signed launcher ready:"), base)
			}
		}
		return nil
	case "devices":
		if len(args) != 1 {
			return errors.New("Unexpected positional argument")
		}
		files, e := os.ReadDir(filepath.Join(dir, "remote-devices"))
		if os.IsNotExist(e) {
			return nil
		}
		if e != nil {
			return e
		}
		for _, f := range files {
			if d, e := readDevice(dir, strings.TrimSuffix(f.Name(), ".json")); e == nil {
				fmt.Printf("%s  %q  advanced=%t  expires=%s\n", d.ID, d.Name, d.Advanced, time.Unix(d.Expires, 0).Format(time.RFC3339))
			}
		}
		return nil
	case "revoke", "enable-media", "disable-media":
		if len(args) != 2 || !hex64.MatchString(args[1]) {
			return errors.New("specify full device ID from remote devices")
		}
		id := args[1]
		if args[0] == "revoke" {
			if e := os.Remove(devicePath(dir, id)); e != nil {
				return e
			}
			_ = os.Remove(filepath.Join(dir, "remote-devices", id+".shortcut"))
			_ = os.Remove(filepath.Join(dir, "remote-devices", id+".media.json"))
			_ = os.Remove(preferencesPath(dir, id))
			return nil
		}
		d, e := readDevice(dir, id)
		if e != nil {
			return e
		}
		_ = d
		return writeJSON(filepath.Join(dir, "remote-devices", id+".media.json"), M{"advanced": args[0] == "enable-media"})
	default:
		return errors.New("remote pair [--advanced] | launcher | share-link URL-or-clear | devices | revoke ID | enable-media ID | disable-media ID")
	}
}
