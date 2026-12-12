package dozedesk

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"runtime/debug"
	"sync"
	"time"
)

// idleTracker counts live connections rather than polling wall time since last request.
// A slow request cannot trigger idle exit while it is still running.
type idleTracker struct {
	mu   sync.Mutex
	live map[net.Conn]bool
	last time.Time
}

func newIdleTracker() *idleTracker {
	return &idleTracker{live: make(map[net.Conn]bool), last: time.Now()}
}
func (t *idleTracker) state(c net.Conn, s http.ConnState) {
	t.mu.Lock()
	defer t.mu.Unlock()
	switch s {
	case http.StateNew, http.StateActive, http.StateIdle:
		t.live[c] = true
	case http.StateClosed, http.StateHijacked:
		delete(t.live, c)
	}
	t.last = time.Now()
}
func (t *idleTracker) expired(now time.Time, d time.Duration) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return len(t.live) == 0 && now.Sub(t.last) >= d
}

type inheritedListener struct {
	ep       Endpoint
	listener net.Listener
}

const activationIdle = 20 * time.Second

// launchd owns the original listening socket; closing our duplicate does not close
// launchd's copy. Without pending timer or software dimming lease, the next
// connection starts a fresh worker.
func serveInherited(ctx context.Context, a *agent, listeners []inheritedListener, idle time.Duration) error {
	if len(listeners) == 0 || idle <= 0 {
		return errors.New("invalid socket activation configuration")
	}
	tracker := newIdleTracker()
	timerCtx, cancelTimer := context.WithCancel(ctx)
	defer cancelTimer()
	a.timerWake = make(chan struct{}, 1)
	go a.timerLoop(timerCtx)
	servers := make([]*http.Server, 0, len(listeners))
	errs := make(chan error, len(listeners))
	for _, entry := range listeners {
		s := &http.Server{Handler: a.handler(entry.ep), ReadHeaderTimeout: 4 * time.Second, ReadTimeout: 8 * time.Second, WriteTimeout: 12 * time.Second, IdleTimeout: 5 * time.Second, MaxHeaderBytes: 8192, ConnState: tracker.state}
		s.SetKeepAlivesEnabled(false)
		servers = append(servers, s)
		go func(s *http.Server, l net.Listener) { errs <- s.Serve(l) }(s, entry.listener)
	}
	tick := time.NewTicker(min(idle/4, 500*time.Millisecond))
	defer tick.Stop()
	idleTick := tick.C
	var result error
loop:
	for {
		select {
		case <-ctx.Done():
			break loop
		case e := <-errs:
			if !errors.Is(e, http.ErrServerClosed) {
				result = fmt.Errorf("activated listener: %w", e)
			}
			break loop
		case now := <-idleTick:
			// The gamma session is sticky until shutdown. No further idle checks needed.
			if tracker.expired(now, idle) && a.displayLeasePending(now) && !a.timerPending() {
				// One idle compaction for a sticky session, not a periodic GC loop.
				debug.FreeOSMemory()
				tick.Stop()
				idleTick = nil
				continue
			}
			if tracker.expired(now, idle) && !a.timerPending() && !a.displayLeasePending(now) {
				break loop
			}
		}
	}
	// Gracefully drain requests that were accepted during the idle transition.
	deadline, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	var wg sync.WaitGroup
	for _, s := range servers {
		wg.Add(1)
		go func(s *http.Server) {
			defer wg.Done()
			if e := s.Shutdown(deadline); e != nil {
				_ = s.Close()
				log.Printf("Activated worker shutdown: %v", e)
			}
		}(s)
	}
	wg.Wait()
	return result
}
