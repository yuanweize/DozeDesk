package dozedesk

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"time"
)

type remoteTimer struct {
	Owner string `json:"owner"`
	Due   int64  `json:"due"`
}

func timerPath(dir string) string { return filepath.Join(dir, "timer.pending") }
func (a *agent) timerStatus(owner string) any {
	var t remoteTimer
	if readJSON(timerPath(a.dir), &t) != nil {
		return nil
	}
	return M{"due": t.Due, "owned": t.Owner == owner}
}
func (a *agent) setTimer(d deviceRecord, minutes int) error {
	var old remoteTimer
	e := readJSON(timerPath(a.dir), &old)
	if e == nil && old.Owner != d.ID {
		return errors.New("another device owns timer")
	}
	if e != nil && !os.IsNotExist(e) {
		return e
	}
	return writeJSON(timerPath(a.dir), remoteTimer{d.ID, time.Now().Add(time.Duration(minutes) * time.Minute).Unix()})
}
func (a *agent) cancelTimer(owner string) error {
	var old remoteTimer
	if e := readJSON(timerPath(a.dir), &old); e != nil {
		if os.IsNotExist(e) {
			return nil
		}
		return e
	}
	if old.Owner != owner {
		return errors.New("another device owns timer")
	}
	return os.Remove(timerPath(a.dir))
}
func (a *agent) timerPending() bool {
	if a.timerBusy.Load() {
		return true
	}
	_, e := os.Stat(timerPath(a.dir))
	return e == nil
}
func (a *agent) fireTimer(now time.Time) {
	a.mu.Lock()
	defer a.mu.Unlock()
	var t remoteTimer
	e := readJSON(timerPath(a.dir), &t)
	if os.IsNotExist(e) {
		return
	}
	if e != nil || !hex64.MatchString(t.Owner) || t.Due <= 0 {
		_ = os.Remove(timerPath(a.dir))
		return
	}
	d, e := readDevice(a.dir, t.Owner)
	if e != nil {
		_ = os.Remove(timerPath(a.dir))
		return
	}
	if now.Unix() < t.Due {
		return
	}
	// At most once: claim before effects. A crash during actions is not retried.
	a.timerBusy.Store(true)
	defer a.timerBusy.Store(false)
	if e = os.Remove(timerPath(a.dir)); e != nil {
		return
	}
	if now.Unix()-t.Due > 300 {
		return
	}
	ops := a.remote
	if ops == nil {
		ops = nativeRemoteOps()
	}
	result := a.goodnight(ops, d.Advanced, "timer.goodnight", "", d.ID)
	_ = writeJSON(filepath.Join(a.dir, "timer-result.json"), M{"due": t.Due, "completed": time.Now().Unix(), "result": result})
}
func (a *agent) timerLoop(ctx context.Context) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			if a.timerPending() {
				a.fireTimer(now)
			}
		}
	}
}
