package dozedesk

import (
	"encoding/json"
	"log"
	"net"
	"os"
	"path/filepath"
	"time"
)

// All display requests pass through this wrapper under the existing action lock.
// A request record precedes the native effect; an outcome is not physical proof.
const displayAuditLimit int64 = 128 * 1024
const displayAuditName = "display-actions.jsonl"

type displayAuditEvent struct {
	Time   string `json:"time"`
	Source string `json:"source"`
	Peer   string `json:"peer,omitempty"`
	Device string `json:"device,omitempty"`
	Phase  string `json:"phase"`
}

func appendDisplayAudit(dir string, event displayAuditEvent) error {
	data, e := json.Marshal(event)
	if e != nil {
		return e
	}
	data = append(data, '\n')
	p := filepath.Join(dir, displayAuditName)
	if info, e := os.Stat(p); e == nil {
		if info.Size()+int64(len(data)) > displayAuditLimit {
			if e = os.Remove(p + ".previous"); e != nil && !os.IsNotExist(e) {
				return e
			}
			if e = os.Rename(p, p+".previous"); e != nil {
				return e
			}
		}
	} else if !os.IsNotExist(e) {
		return e
	}
	f, e := os.OpenFile(p, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	_, e = f.Write(data)
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e != nil {
		return e
	}
	return ce
}

func (a *agent) requestDisplaySleep(source, remoteAddr, deviceID string) error {
	peer, _, _ := net.SplitHostPort(remoteAddr)
	ip := net.ParseIP(peer)
	if ip != nil {
		peer = ip.String()
	} else {
		peer = ""
	}
	device := ""
	if hex64.MatchString(deviceID) {
		device = deviceID[:12]
	}
	record := func(phase string) {
		event := displayAuditEvent{time.Now().UTC().Format(time.RFC3339Nano), source, peer, device, phase}
		if e := appendDisplayAudit(a.dir, event); e != nil {
			log.Print("display audit write failed")
		}
	}
	record("requested")
	e := a.sleep()
	if e != nil {
		record("failed")
	} else {
		record("native-request-accepted")
	}
	return e
}
