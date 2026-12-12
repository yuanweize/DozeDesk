package screenoff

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
	_, e := runFixed("/usr/bin/osascript", "-e", fmt.Sprintf("set volume output volume %d", v))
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
func ddcValue(path, cmd string) (int, error) {
	s, e := runFixed(path, cmd, "luminance")
	if e != nil {
		return 0, e
	}
	return strconv.Atoi(s)
}
func readBrightness() (int, error) {
	p := ddcPath()
	if p == "" {
		return 0, errors.New("optional DDC adapter unavailable")
	}
	max, e := ddcValue(p, "max")
	if e != nil || max <= 0 || max > 65535 {
		return 0, errors.New("invalid DDC range")
	}
	v, e := ddcValue(p, "get")
	if e != nil || v < 0 || v > max {
		return 0, errors.New("invalid DDC brightness")
	}
	return (v*100 + max/2) / max, nil
}
func setBrightness(v int) error {
	p := ddcPath()
	if p == "" {
		return errors.New("DDC unavailable")
	}
	max, e := ddcValue(p, "max")
	if e != nil || max <= 0 || max > 65535 {
		return errors.New("invalid DDC range")
	}
	_, e = runFixed(p, "set", "luminance", strconv.Itoa((max*v+50)/100))
	return e
}
func mediaPlayer() string {
	// pgrep does not launch a player or trigger automation permissions.
	for _, p := range []string{"Spotify", "Music"} {
		if _, e := runFixed("/usr/bin/pgrep", "-x", p); e == nil {
			return p
		}
	}
	return ""
}
func mediaAvailable() bool { return mediaPlayer() != "" }
func mediaAction(a string) error {
	p := mediaPlayer()
	if p == "" {
		return errors.New("no supported player")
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
