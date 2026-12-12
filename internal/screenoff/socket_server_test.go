package screenoff

import (
	"context"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestIdleTracker(t *testing.T) {
	tracker := newIdleTracker()
	a, b := net.Pipe()
	defer a.Close()
	defer b.Close()
	tracker.state(a, http.StateNew)
	if tracker.expired(time.Now().Add(time.Hour), time.Second) {
		t.Fatal("new connection must inhibit idle exit")
	}
	tracker.state(a, http.StateActive)
	if tracker.expired(time.Now().Add(time.Hour), time.Second) {
		t.Fatal("active connection must inhibit idle exit")
	}
	tracker.state(a, http.StateClosed)
	if tracker.expired(time.Now(), time.Second) {
		t.Fatal("idle grace starts after closing")
	}
	if !tracker.expired(time.Now().Add(2*time.Second), time.Second) {
		t.Fatal("idle tracker did not expire")
	}
}
func TestInheritedListenerServesAndExits(t *testing.T) {
	ln, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	defer ln.Close()
	c := testConfig()
	c.Port = ln.Addr().(*net.TCPAddr).Port
	c.Endpoints = []Endpoint{{"lan", "127.0.0.1", "127.0.0.0/8"}}
	c.PairIP = "127.0.0.1"
	calls := 0
	a := &agent{dir: t.TempDir(), config: c, sleep: func() error { calls++; return nil }}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- serveInherited(ctx, a, []inheritedListener{{c.Endpoints[0], ln}}, 400*time.Millisecond)
	}()
	req, _ := http.NewRequestWithContext(ctx, "POST", c.Endpoints[0].URL(c.Port)+"/sleep", strings.NewReader("{}"))
	req.Header.Set("Authorization", "Bearer "+c.Token)
	client := http.Client{Timeout: 2 * time.Second}
	r, e := client.Do(req)
	if e != nil {
		t.Fatal(e)
	}
	_, _ = io.Copy(io.Discard, r.Body)
	r.Body.Close()
	if r.StatusCode != 200 {
		t.Fatalf("status %d", r.StatusCode)
	}
	select {
	case e := <-done:
		if e != nil {
			t.Fatal(e)
		}
	case <-ctx.Done():
		t.Fatal("did not exit on idle")
	}
	if calls != 1 {
		t.Fatalf("sleep mock calls %d", calls)
	}
}
