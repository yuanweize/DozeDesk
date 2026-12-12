//go:build darwin || linux

package dozedesk

import (
	"bufio"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestMPVPrivateSocketAndAllowlist(t *testing.T) {
	dir, e := os.MkdirTemp("/tmp", "dozedesk-mpv-test-")
	if e != nil {
		t.Fatal(e)
	}
	defer os.RemoveAll(dir)
	p, e := mpvSocket(dir)
	if e != nil {
		t.Fatal(e)
	}
	if e = os.Chmod(dir, 0755); e != nil {
		t.Fatal(e)
	}
	if _, e = mpvSocket(dir); e == nil {
		t.Fatal("public directory accepted")
	}
	if e = os.Chmod(dir, 0700); e != nil {
		t.Fatal(e)
	}
	if e = os.Symlink("/tmp/no-media-socket", p); e != nil {
		t.Fatal(e)
	}
	if _, e = connectMPV(dir); e == nil {
		t.Fatal("symlink accepted")
	}
	if e = os.Remove(p); e != nil {
		t.Fatal(e)
	}
	l, e := net.Listen("unix", p)
	if e != nil {
		t.Fatal(e)
	}
	defer l.Close()
	commands := make(chan []any, 8)
	go func() {
		c, e := l.Accept()
		if e != nil {
			return
		}
		defer c.Close()
		s := bufio.NewScanner(c)
		for s.Scan() {
			var v struct {
				Command []any `json:"command"`
				ID      int   `json:"request_id"`
			}
			if json.Unmarshal(s.Bytes(), &v) != nil {
				return
			}
			commands <- v.Command
			_ = json.NewEncoder(c).Encode(M{"event": "property-change", "request_id": 999})
			_ = json.NewEncoder(c).Encode(M{"request_id": v.ID, "error": "success"})
		}
	}()
	if e = mpvAction(dir, "run"); e == nil {
		t.Fatal("arbitrary command accepted")
	}
	if e = mpvAction(dir, "media.seekforward"); e != nil {
		t.Fatal(e)
	}
	select {
	case v := <-commands:
		if len(v) != 3 || v[0] != "seek" || v[1] != float64(10) || v[2] != "relative" {
			t.Fatal(v)
		}
	case <-time.After(time.Second):
		t.Fatal("no command")
	}
}
func TestMPVNativeIPC(t *testing.T) {
	dir := os.Getenv("DOZEDESK_MPV_TEST_DIR")
	if dir == "" {
		t.Skip("requires disposable native mpv session")
	}
	if filepath.Base(dir) == "" {
		t.Fatal("invalid fixture")
	}
	var p *PlayerInfo
	for i := 0; i < 30; i++ {
		p = mpvState(dir)
		if p != nil && p.Duration != nil && p.Position != nil {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if p == nil || p.Paused == nil || !*p.Paused || p.Duration == nil || p.Position == nil || !p.Seekable || p.AudioTracks != 2 || p.SubtitleTracks != 1 {
		t.Fatalf("fixture not loaded: %+v", p)
	}
	if e := mpvAction(dir, "media.seekforward"); e != nil {
		t.Fatal(e)
	}
	time.Sleep(250 * time.Millisecond)
	p = mpvState(dir)
	if p == nil || p.Position == nil || *p.Position < 8 {
		t.Fatalf("seek failed: %+v", p)
	}
	if e := mpvAction(dir, "media.toggle"); e != nil {
		t.Fatal(e)
	}
	p = mpvState(dir)
	if p == nil || p.Paused == nil || *p.Paused {
		t.Fatal("play failed")
	}
	if e := mpvAction(dir, "media.pause"); e != nil {
		t.Fatal(e)
	}
	p = mpvState(dir)
	if p == nil || p.Paused == nil || !*p.Paused {
		t.Fatal("pause failed")
	}
	c, e := connectMPV(dir)
	if e != nil {
		t.Fatal(e)
	}
	var before int
	if e = c.command(&before, "get_property", "aid"); e != nil {
		t.Fatal(e)
	}
	c.Close()
	if e = mpvAction(dir, "media.audio"); e != nil {
		t.Fatal(e)
	}
	c, e = connectMPV(dir)
	if e != nil {
		t.Fatal(e)
	}
	var after int
	if e = c.command(&after, "get_property", "aid"); e != nil {
		t.Fatal(e)
	}
	c.Close()
	if before == after {
		t.Fatal("audio track did not change")
	}
	if e = mpvAction(dir, "media.subtitle"); e != nil {
		t.Fatal(e)
	}
	t.Log("PASS: actual isolated mpv IPC: pause/play, seek, audio track readback, subtitle command; synthetic clip, null audio/video output")
}
