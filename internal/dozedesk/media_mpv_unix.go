//go:build darwin || linux

package dozedesk

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
)

// mpv's IPC is privileged and unauthenticated by design. Only use a fixed
// socket inside the current owner's private state directory. No browser
// supplied path, command, filename, property, or unbounded response.
func mpvSocket(dir string) (string, error) {
	info, e := os.Lstat(dir)
	if e != nil {
		return "", e
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok || !info.IsDir() || info.Mode().Perm()&0077 != 0 || st.Uid != uint32(os.Getuid()) {
		return "", errors.New("media socket directory must be private")
	}
	p := filepath.Join(dir, "mpv.sock")
	if len(p) >= 104 {
		return "", errors.New("media socket path too long")
	}
	return p, nil
}

type mpvConnection struct {
	net.Conn
	scanner *bufio.Scanner
	seq     int
}

func connectMPV(dir string) (*mpvConnection, error) {
	p, e := mpvSocket(dir)
	if e != nil {
		return nil, e
	}
	info, e := os.Lstat(p)
	if e != nil {
		return nil, e
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok || info.Mode()&os.ModeSocket == 0 || st.Uid != uint32(os.Getuid()) {
		return nil, errors.New("invalid local media socket")
	}
	c, e := net.DialTimeout("unix", p, 250*time.Millisecond)
	if e != nil {
		return nil, e
	}
	_ = c.SetDeadline(time.Now().Add(900 * time.Millisecond))
	s := bufio.NewScanner(io.LimitReader(c, 512*1024))
	s.Buffer(make([]byte, 4096), 128*1024)
	return &mpvConnection{Conn: c, scanner: s}, nil
}
func (c *mpvConnection) command(out any, args ...any) error {
	c.seq++
	if e := json.NewEncoder(c).Encode(M{"command": args, "request_id": c.seq}); e != nil {
		return e
	}
	for i := 0; i < 64 && c.scanner.Scan(); i++ {
		var r struct {
			ID    int             `json:"request_id"`
			Error string          `json:"error"`
			Data  json.RawMessage `json:"data"`
		}
		if json.Unmarshal(c.scanner.Bytes(), &r) != nil {
			continue
		}
		if r.ID != c.seq {
			continue
		}
		if r.Error != "success" {
			return errors.New("media command rejected")
		}
		if out != nil {
			return json.Unmarshal(r.Data, out)
		}
		return nil
	}
	return errors.New("media response missing or exceeded limit")
}
func mpvState(dir string) *PlayerInfo {
	c, e := connectMPV(dir)
	if e != nil {
		return nil
	}
	defer c.Close()
	var idle bool
	if c.command(&idle, "get_property", "idle-active") != nil || idle {
		return nil
	}
	var paused bool
	if c.command(&paused, "get_property", "pause") != nil {
		return nil
	}
	p := &PlayerInfo{Kind: "mpv", Paused: &paused}
	var n float64
	if c.command(&n, "get_property", "time-pos") == nil && n >= 0 && !math.IsNaN(n) && !math.IsInf(n, 0) {
		p.Position = &n
	}
	var duration float64
	if c.command(&duration, "get_property", "duration") == nil && duration > 0 && !math.IsNaN(duration) && !math.IsInf(duration, 0) {
		p.Duration = &duration
	}
	var seekable bool
	if c.command(&seekable, "get_property", "seekable") == nil {
		p.Seekable = seekable
	}
	var tracks []struct {
		Type string `json:"type"`
	}
	if c.command(&tracks, "get_property", "track-list") == nil {
		for _, t := range tracks {
			switch t.Type {
			case "audio":
				p.AudioTracks++
			case "sub":
				p.SubtitleTracks++
			}
		}
	}
	return p
}
func mpvAction(dir, action string) error {
	// Select before dialing; arbitrary mpv commands are never forwarded.
	commands := map[string][]any{
		"media.toggle": {"cycle", "pause"}, "media.pause": {"set_property", "pause", true},
		"media.next": {"playlist-next", "weak"}, "media.previous": {"playlist-prev", "weak"},
		"media.seekback": {"seek", -10, "relative"}, "media.seekforward": {"seek", 10, "relative"},
		"media.subtitle": {"cycle", "sid"}, "media.audio": {"cycle", "aid"},
	}
	args, ok := commands[action]
	if !ok {
		return errors.New("unsupported local media command")
	}
	c, e := connectMPV(dir)
	if e != nil {
		return e
	}
	defer c.Close()
	return c.command(nil, args...)
}
func mediaSocketCommand(dir string, args []string) error {
	if runtime.GOOS != "darwin" {
		return errors.New("private mpv socket integration currently supports macOS")
	}
	if len(args) != 1 || args[0] != "socket" {
		return errors.New("usage: dozedesk media socket")
	}
	if e := os.MkdirAll(dir, 0700); e != nil {
		return e
	}
	p, e := mpvSocket(dir)
	if e != nil {
		return e
	}
	fmt.Println(p)
	return nil
}
