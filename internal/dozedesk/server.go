package dozedesk

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

type ModeView struct {
	Mode, Name, URL string
	Personalized    bool
}
type PageView struct {
	Base, Authorization string
	RemoteURL           string
	Modes               []ModeView
}
type agent struct {
	dir        string
	config     Config
	sleep      func() error
	mu         sync.Mutex
	last       time.Time
	remoteLast time.Time
	timerBusy  atomic.Bool
	timerWake  chan struct{}
	remote     *remoteOps
}

func eq(a, b string) bool { return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1 }
func jsonReply(w http.ResponseWriter, status int, v M) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func securityHeaders(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; img-src 'self'; style-src 'self'; script-src 'self'; connect-src 'self'; base-uri 'none'; frame-ancestors 'none'; form-action 'none'")
}
func (a *agent) handler(ep Endpoint) http.Handler {
	_, cidr, _ := net.ParseCIDR(ep.CIDR)
	host := net.JoinHostPort(ep.IP, fmt.Sprint(a.config.Port))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		securityHeaders(w)
		h, _, e := net.SplitHostPort(r.RemoteAddr)
		ip := net.ParseIP(h)
		if e != nil || cidr == nil || !cidr.Contains(ip) || r.Host != host {
			jsonReply(w, 403, M{"ok": false})
			return
		}
		if o := r.Header.Get("Origin"); o != "" && o != "http://"+host {
			jsonReply(w, 403, M{"ok": false})
			return
		}
		if r.Method == "GET" && serveLocale(w, r) {
			return
		}
		if strings.HasPrefix(r.URL.Path, "/remote/") {
			a.remoteHandler(w, r, ep)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/p/") {
			a.pairHandler(w, r)
			return
		}
		if ep.Mode == "pair-only" {
			jsonReply(w, 404, M{"ok": false})
			return
		}
		if !eq(r.Header.Get("Authorization"), "Bearer "+a.config.Token) {
			jsonReply(w, 401, M{"ok": false})
			return
		}
		if r.URL.Path == "/status" && r.Method == "GET" {
			jsonReply(w, 200, M{"ok": true, "service": "screenoff", "product": "DozeDesk", "version": version, "mode": ep.Mode})
			return
		}
		if r.URL.Path != "/sleep" {
			jsonReply(w, 404, M{"ok": false})
			return
		}
		if r.Method != "POST" {
			w.Header().Set("Allow", "POST")
			jsonReply(w, 405, M{"ok": false})
			return
		}
		if r.ContentLength > 4096 {
			jsonReply(w, 413, M{"ok": false})
			return
		}
		// Serialize actions and avoid bursts; no arbitrary commands or arguments.
		a.mu.Lock()
		defer a.mu.Unlock()
		if time.Since(a.last) < time.Second {
			jsonReply(w, 200, M{"ok": true, "action": "already-requested"})
			return
		}
		if e := a.requestDisplaySleep("legacy", r.RemoteAddr, ""); e != nil {
			log.Print("display sleep request failed")
			jsonReply(w, 500, M{"ok": false, "error": "display sleep request failed"})
			return
		}
		a.last = time.Now()
		jsonReply(w, 200, M{"ok": true, "action": "display-sleep-requested"})
	})
}
func (a *agent) pairHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		w.Header().Set("Allow", "GET")
		jsonReply(w, 405, M{"ok": false})
		return
	}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 2 || len(parts) > 4 {
		http.NotFound(w, r)
		return
	}
	var p PairState
	if e := readJSON(filepath.Join(a.dir, "pair.json"), &p); e != nil || !eq(parts[1], p.Code) || len(p.Code) != 48 || time.Now().Unix() >= p.Expires {
		http.NotFound(w, r)
		return
	}
	base := "/p/" + p.Code
	if len(parts) == 2 {
		raw, e := assets.ReadFile("assets/pair.html")
		if e != nil {
			http.Error(w, "Pair page missing", 500)
			return
		}
		t, e := template.New("pair").Parse(string(raw))
		if e != nil {
			http.Error(w, "Pair page invalid", 500)
			return
		}
		v := PageView{Base: base, Authorization: "Bearer " + a.config.Token, RemoteURL: p.RemoteURL}
		for _, ep := range a.config.Endpoints {
			if ep.Mode == "pair-only" {
				continue
			}
			name := "Local Wi-Fi"
			if ep.Mode == "tailscale" {
				name = "Tailscale"
			}
			v.Modes = append(v.Modes, ModeView{ep.Mode, name, ep.URL(a.config.Port) + "/sleep", p.Personalized[ep.Mode]})
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = t.Execute(w, v)
		return
	}
	if len(parts) == 3 && parts[2] == "icon.svg" {
		b, e := assets.ReadFile("assets/icon.svg")
		if e != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "image/svg+xml")
		_, _ = w.Write(b)
		return
	}
	if len(parts) == 3 && parts[2] == "pair.css" {
		b, e := assets.ReadFile("assets/pair.css")
		if e != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		_, _ = w.Write(b)
		return
	}
	if len(parts) == 3 && parts[2] == "pair.js" {
		b, e := assets.ReadFile("assets/pair.js")
		if e != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
		_, _ = w.Write(b)
		return
	}
	if len(parts) != 4 || parts[2] != "download" {
		http.NotFound(w, r)
		return
	}
	mode := parts[3]
	if mode != "lan" && mode != "tailscale" {
		http.NotFound(w, r)
		return
	}
	personal, exists := p.Personalized[mode]
	if !exists {
		http.NotFound(w, r)
		return
	}
	var data []byte
	var e error
	if personal {
		data, e = os.ReadFile(filepath.Join(a.dir, "pair", p.Code+"-"+mode+".shortcut"))
	} else {
		data, e = assets.ReadFile("assets/templates/" + mode + ".shortcut")
	}
	if e != nil {
		http.Error(w, "Shortcut unavailable; run dozedesk pair again", 503)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", "attachment; filename=\"Screen Off ("+mode+").shortcut\"")
	_, _ = w.Write(data)
}
func serve(dir string, c Config) error {
	if f, err := os.OpenFile(filepath.Join(dir, "runtime.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600); err == nil {
		defer f.Close()
		log.SetOutput(f)
	}
	a := &agent{dir: dir, config: c, sleep: sleepDisplay}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	a.timerWake = make(chan struct{}, 1)
	go a.timerLoop(ctx)
	var wg sync.WaitGroup
	for _, ep := range c.Endpoints {
		ep := ep
		wg.Add(1)
		go func() {
			defer wg.Done()
			address := net.JoinHostPort(ep.IP, fmt.Sprint(c.Port))
			failed := false
			for ctx.Err() == nil {
				ln, e := net.Listen("tcp4", address)
				if e != nil {
					if !failed {
						log.Printf("Waiting for %s address: %v", ep.Mode, e)
						failed = true
					}
					select {
					case <-ctx.Done():
						return
					case <-time.After(5 * time.Second):
					}
					continue
				}
				failed = false
				s := &http.Server{Handler: a.handler(ep), ReadHeaderTimeout: 4 * time.Second, ReadTimeout: 8 * time.Second, WriteTimeout: 12 * time.Second, IdleTimeout: 15 * time.Second, MaxHeaderBytes: 8192}
				done := make(chan struct{})
				go func() {
					select {
					case <-ctx.Done():
						d, cancel := context.WithTimeout(context.Background(), 3*time.Second)
						defer cancel()
						_ = s.Shutdown(d)
					case <-done:
					}
				}()
				log.Printf("Listening on %s (%s)", address, ep.Mode)
				e = s.Serve(ln)
				close(done)
				if ctx.Err() == nil {
					log.Print("Listener stopped; retrying")
					select {
					case <-ctx.Done():
						return
					case <-time.After(2 * time.Second):
					}
				}
			}
		}()
	}
	<-ctx.Done()
	wg.Wait()
	return nil
}

func embeddedAsset(w http.ResponseWriter, r *http.Request, name, kind string) {
	f, e := assets.Open("assets/" + name)
	if e != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	w.Header().Set("Content-Type", kind)
	_, _ = io.Copy(w, f)
}
