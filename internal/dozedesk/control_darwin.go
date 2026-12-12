package dozedesk

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
)

func runFixed(path string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2500*time.Millisecond)
	defer cancel()
	b, e := exec.CommandContext(ctx, path, args...).Output()
	if e != nil {
		return "", e
	}
	return strings.TrimSpace(string(b)), nil
}

var audioPattern = regexp.MustCompile(`output volume:([0-9]+).*output muted:(true|false)`)

func readAudio() (AudioState, error) {
	s, e := runFixed("/usr/bin/osascript", "-e", "get volume settings")
	if e != nil {
		return AudioState{}, e
	}
	m := audioPattern.FindStringSubmatch(s)
	if len(m) != 3 {
		return AudioState{}, errors.New("no adjustable system volume")
	}
	v, e := strconv.Atoi(m[1])
	if e != nil || v < 0 || v > 100 {
		return AudioState{}, errors.New("invalid volume")
	}
	return AudioState{v, m[2] == "true"}, nil
}
func setAudioVolume(v int) error {
	_, e := runFixed("/usr/bin/osascript", "-e", fmt.Sprintf("set wasMuted to output muted of (get volume settings)\nset volume output volume %d output muted wasMuted", v))
	return e
}
func setAudioMute(v bool) error {
	_, e := runFixed("/usr/bin/osascript", "-e", fmt.Sprintf("set volume output muted %t", v))
	return e
}
func ddcPath() string {
	for _, p := range []string{"/opt/homebrew/bin/m1ddc", "/usr/local/bin/m1ddc"} {
		if f, e := os.Stat(p); e == nil && f.Mode().IsRegular() && f.Mode()&0111 != 0 {
			return p
		}
	}
	return ""
}

var ddcFailedUntil time.Time
var ddcFailedKey string
var ddcProbe struct {
	key        string
	value, max int
	at         time.Time
}

func ddcValue(path string, id uint32, cmd string) (int, error) {
	s, e := runFixed(path, "display", fmt.Sprintf("id=%d", id), cmd, "luminance")
	if e != nil {
		return 0, e
	}
	return strconv.Atoi(s)
}
func hardwareBrightness() (int, int, uint32, error) {
	p := ddcPath()
	if p == "" {
		return 0, 0, 0, errors.New("DDC adapter unavailable")
	}
	if e := loadGamma(); e != nil {
		return 0, 0, 0, e
	}
	id := gamma.main()
	if id == 0 || gamma.active(id) == 0 || gamma.asleep(id) != 0 || gamma.mirrored(id) != 0 {
		return 0, 0, 0, errors.New("display unavailable")
	}
	key, e := gammaIdentity(id)
	if e != nil {
		return 0, 0, 0, e
	}
	if key == ddcFailedKey && time.Now().Before(ddcFailedUntil) {
		return 0, 0, 0, errors.New("DDC temporarily unavailable")
	}
	fail := func(e error) (int, int, uint32, error) {
		ddcFailedKey = key
		ddcFailedUntil = time.Now().Add(60 * time.Second)
		return 0, 0, 0, e
	}

	v, e := ddcValue(p, id, "get")
	if e != nil {
		return fail(e)
	}
	max := ddcProbe.max
	if ddcProbe.key != key || time.Since(ddcProbe.at) > 30*time.Second {
		max, e = ddcValue(p, id, "max")
		ddcProbe.at = time.Now()
	}
	if e != nil || max <= 0 || max > 65535 || v < 0 || v > max {
		return fail(errors.New("invalid DDC range"))
	}
	ddcProbe.key = key
	ddcProbe.value = v
	ddcProbe.max = max
	return v, max, id, nil
}

var monitorControlCache struct {
	until   time.Time
	running bool
}

func monitorControlRunning() bool {
	if time.Now().Before(monitorControlCache.until) {
		return monitorControlCache.running
	}
	_, e := runFixed("/usr/bin/pgrep", "-x", "MonitorControl")
	monitorControlCache.running = e == nil
	monitorControlCache.until = time.Now().Add(20 * time.Second)
	return monitorControlCache.running
}
func nativeBrightnessCapabilities() brightnessCapabilities {
	c := brightnessCapabilities{MonitorControl: monitorControlRunning(), SoftwareSession: gammaSessionLease.Load()}
	if sw, active, conflict, e := inspectSoftwareBrightness(); e == nil {
		c.Software = intPtr(sw)
		c.SoftwareActive = active
		c.Conflict = conflict
	}
	if v, max, _, e := hardwareBrightness(); e == nil {
		c.Hardware = intPtr((v*100 + max/2) / max)
	}
	return c
}
func readBrightnessInfo() (int, string, error) {
	v, k := nativeBrightnessCapabilities().selectMethod("auto")
	if v == nil {
		return 0, "", errors.New("brightness unavailable")
	}
	return *v, k, nil
}
func readBrightness() (int, error) { v, _, e := readBrightnessInfo(); return v, e }
func setBrightness(v int) error {
	_, kind, e := readBrightnessInfo()
	if e != nil {
		return e
	}
	return setNativeBrightness(kind, v)
}
func setNativeBrightness(kind string, v int) error {
	if kind == "software" {
		return setSoftwareBrightness(v)
	}
	if kind != "hardware" || v < 5 || v > 100 {
		return errors.New("invalid hardware brightness")
	}
	_, max, id, e := hardwareBrightness()
	if e != nil {
		return e
	}
	key, e := gammaIdentity(id)
	if e != nil {
		return e
	}
	ddcProbe.at = time.Time{}
	nowKey, e := gammaIdentity(gamma.main())
	if e != nil || nowKey != key || gamma.main() != id || gamma.active(id) == 0 || gamma.asleep(id) != 0 || gamma.mirrored(id) != 0 {
		return errors.New("display changed before DDC write")
	}
	_, e = runFixed(ddcPath(), "display", fmt.Sprintf("id=%d", id), "set", "luminance", strconv.Itoa((max*v+50)/100))
	if e != nil {
		return e
	}
	actual, e := ddcValue(ddcPath(), id, "get")
	if e != nil || actual != (max*v+50)/100 {
		return errors.New("DDC brightness readback mismatch")
	}
	// Hardware and software are independent. Changing hardware brightness
	// must never silently restore or overwrite an existing gamma adjustment.

	return nil
}
func releaseNativeBrightness() error { return setSoftwareBrightness(100) }
func mediaPlayer() string {
	// pgrep does not launch a player or trigger automation permissions.
	for _, p := range []string{"Spotify", "Music"} {
		if _, e := runFixed("/usr/bin/pgrep", "-x", p); e == nil {
			return p
		}
	}
	return ""
}
func nativeMediaInfo() *PlayerInfo {
	if dir, e := stateDir(); e == nil {
		if p := mpvState(dir); p != nil {
			return p
		}
	}
	switch mediaPlayer() {
	case "Spotify":
		return &PlayerInfo{Kind: "spotify"}
	case "Music":
		return &PlayerInfo{Kind: "music"}
	}
	return nil
}
func mediaAvailable() bool       { return nativeMediaInfo() != nil }
func mediaAction(a string) error { return nativeMediaActionFor("", a) }
func nativeMediaActionFor(expected, a string) error {
	if expected == "" {
		p := nativeMediaInfo()
		if p == nil {
			return errors.New("no supported player")
		}
		expected = p.Kind
	}
	if expected == "mpv" {
		dir, e := stateDir()
		if e != nil {
			return e
		}
		return mpvAction(dir, a)
	}
	p := mediaPlayer()
	if p == "" || (expected == "spotify" && p != "Spotify") || (expected == "music" && p != "Music") || (expected != "spotify" && expected != "music") {
		return errors.New("media player changed")
	}
	commands := map[string]string{"media.toggle": "playpause", "media.pause": "pause", "media.next": "next track", "media.previous": "previous track"}
	s, ok := commands[a]
	if !ok {
		return errors.New("unsupported media action")
	}
	_, e := runFixed("/usr/bin/osascript", "-e", fmt.Sprintf("if application %q is running then tell application %q to %s", p, p, s))
	return e
}

func volumeWritable() bool         { return true }
func explicitPauseAvailable() bool { return true }
