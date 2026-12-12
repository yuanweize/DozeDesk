package dozedesk

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func auditEvents(t *testing.T, dir string) []displayAuditEvent {
	t.Helper()
	b, e := os.ReadFile(filepath.Join(dir, displayAuditName))
	if e != nil {
		t.Fatal(e)
	}
	var events []displayAuditEvent
	for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		var event displayAuditEvent
		if e = json.Unmarshal([]byte(line), &event); e != nil {
			t.Fatal(e)
		}
		events = append(events, event)
	}
	return events
}
func TestDisplayAuditSourcesAndReadOnly(t *testing.T) {
	a, h, calls, _, _ := remoteFixture(t)
	origin := a.config.Endpoints[0].URL(a.config.Port)
	key := "Bearer " + a.config.Token
	cookie, _ := pairFixture(t, a, h, false)
	for _, p := range []string{"/status", "/remote/api/state", "/remote/"} {
		if w := remoteReq(a, h, "GET", p, "", cookie, "", "", key); w.Code != 200 {
			t.Fatal(p, w.Code)
		}
	}
	if w := remoteReq(a, h, "POST", "/sleep", "{}", "", "", "", ""); w.Code != 401 {
		t.Fatal(w.Code)
	}
	if _, e := os.Stat(filepath.Join(a.dir, displayAuditName)); !os.IsNotExist(e) {
		t.Fatal("read or denied request logged as action")
	}
	if w := remoteReq(a, h, "POST", "/sleep", "{}", "", "", "", key); w.Code != 200 {
		t.Fatal(w.Code)
	}
	a.remoteLast = time.Time{}
	if w := remoteReq(a, h, "POST", "/remote/api/action", `{"action":"display.off"}`, cookie, origin, "1", ""); w.Code != 200 {
		t.Fatal(w.Code)
	}
	a.remoteLast = time.Time{}
	if w := remoteReq(a, h, "POST", "/remote/api/action", `{"action":"scene.goodnight"}`, cookie, origin, "1", ""); w.Code != 200 {
		t.Fatal(w.Code)
	}
	id := digest(cookie)
	if e := writeJSON(timerPath(a.dir), remoteTimer{id, time.Now().Add(-time.Second).Unix()}); e != nil {
		t.Fatal(e)
	}
	a.fireTimer(time.Now())
	a.fireTimer(time.Now())
	events := auditEvents(t, a.dir)
	if *calls != 4 || len(events) != 8 {
		t.Fatal(*calls, len(events))
	}
	for i, source := range []string{"legacy", "browser.display.off", "browser.goodnight", "timer.goodnight"} {
		x, y := events[2*i], events[2*i+1]
		if x.Source != source || y.Source != source || x.Phase != "requested" || y.Phase != "native-request-accepted" {
			t.Fatal(x, y)
		}
		if i == 0 && x.Device != "" || i > 0 && x.Device != id[:12] {
			t.Fatal("device attribution", x)
		}
		if i == 3 && x.Peer != "" || i < 3 && x.Peer != "192.168.10.31" {
			t.Fatal("peer attribution", x)
		}
	}
	b, _ := os.ReadFile(filepath.Join(a.dir, displayAuditName))
	if strings.Contains(string(b), cookie) || strings.Contains(string(b), a.config.Token) || strings.Contains(string(b), id) {
		t.Fatal("credential or full device ID leaked")
	}
}
func TestDisplayAuditFailureAndRotation(t *testing.T) {
	a, _, _, _, _ := remoteFixture(t)
	p := filepath.Join(a.dir, displayAuditName)
	if e := os.WriteFile(p, make([]byte, displayAuditLimit), 0600); e != nil {
		t.Fatal(e)
	}
	a.sleep = func() error { return errors.New("native failure") }
	if e := a.requestDisplaySleep("legacy", "invalid", ""); e == nil {
		t.Fatal("lost native error")
	}
	events := auditEvents(t, a.dir)
	if len(events) != 2 || events[1].Phase != "failed" || events[0].Peer != "" {
		t.Fatal(events)
	}
	if s, e := os.Stat(p + ".previous"); e != nil || s.Size() != displayAuditLimit {
		t.Fatal("rotation", e)
	}
	if s, e := os.Stat(p); e != nil || s.Size() > displayAuditLimit {
		t.Fatal("log bound", e)
	}
}
