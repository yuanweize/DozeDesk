package screenoff

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/skip2/go-qrcode"
	"howett.net/plist"
)

func testConfig() Config {
	return Config{Version: 1, Token: strings.Repeat("a", 64), Port: 18745, Endpoints: []Endpoint{{"lan", "192.168.10.20", "192.168.10.0/24"}}, PairIP: "192.168.10.20"}
}
func TestConfigValidation(t *testing.T) {
	if e := testConfig().Validate(); e != nil {
		t.Fatal(e)
	}
	for _, tc := range []struct {
		name   string
		change func(*Config)
	}{
		{"public address", func(c *Config) {
			c.Endpoints[0].IP = "8.8.8.8"
			c.Endpoints[0].CIDR = "8.8.8.0/24"
			c.PairIP = "8.8.8.8"
		}},
		{"bad token", func(c *Config) { c.Token = "x" }},
		{"invalid port", func(c *Config) { c.Port = 80 }},
		{"bad pair IP", func(c *Config) { c.PairIP = "192.168.10.100" }},
		{"invalid subnet", func(c *Config) { c.Endpoints[0].CIDR = "192.168.20.0/24" }},
		{"duplicate endpoint", func(c *Config) { c.Endpoints = append(c.Endpoints, c.Endpoints[0]) }},
		{"pair-only without API", func(c *Config) { c.Endpoints[0].Mode = "pair-only" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := testConfig()
			tc.change(&c)
			if c.Validate() == nil {
				t.Fatal("expected invalid config")
			}
		})
	}
}
func req(t *testing.T, h http.Handler, method, path, auth, host, remote, origin string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(method, "http://"+host+path, nil)
	r.Host = host
	r.RemoteAddr = remote
	if auth != "" {
		r.Header.Set("Authorization", auth)
	}
	if origin != "" {
		r.Header.Set("Origin", origin)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}
func TestAPIAccess(t *testing.T) {
	c := testConfig()
	calls := 0
	a := &agent{dir: t.TempDir(), config: c, sleep: func() error { calls++; return nil }}
	h := a.handler(c.Endpoints[0])
	auth := "Bearer " + c.Token
	host := "192.168.10.20:18745"
	peer := "192.168.10.31:40000"
	for _, tc := range []struct {
		name, method, path, auth, host, remote, origin string
		want                                           int
	}{
		{"no auth", "GET", "/status", "", host, peer, "", 401},
		{"bad auth", "POST", "/sleep", "Bearer wrong", host, peer, "", 401},
		{"status", "GET", "/status", auth, host, peer, "", 200},
		{"get not side effect", "GET", "/sleep", auth, host, peer, "", 405},
		{"unknown path", "POST", "/shell", auth, host, peer, "", 404},
		{"cross origin", "POST", "/sleep", auth, host, peer, "https://evil.example", 403},
		{"DNS rebinding", "POST", "/sleep", auth, "evil.example", peer, "", 403},
		{"outside subnet", "POST", "/sleep", auth, host, "192.168.11.3:40000", "", 403},
		{"valid sleep", "POST", "/sleep", auth, host, peer, "", 200},
		{"rate limited", "POST", "/sleep", auth, host, peer, "", 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := req(t, h, tc.method, tc.path, tc.auth, tc.host, tc.remote, tc.origin)
			if w.Code != tc.want {
				t.Fatalf("status %d want %d: %s", w.Code, tc.want, w.Body.String())
			}
			if w.Header().Get("Cache-Control") != "no-store" {
				t.Fatal("missing cache control")
			}
		})
	}
	if calls != 1 {
		t.Fatalf("expected exactly 1 display call, got %d", calls)
	}
}
func TestPairing(t *testing.T) {
	c := testConfig()
	dir := t.TempDir()
	a := &agent{dir: dir, config: c, sleep: func() error { t.Fatal("pairing triggered sleep"); return nil }}
	h := a.handler(c.Endpoints[0])
	host := "192.168.10.20:18745"
	peer := "192.168.10.31:40000"
	code := strings.Repeat("b", 48)
	p := PairState{Code: code, Expires: time.Now().Add(time.Minute).Unix(), Personalized: map[string]bool{"lan": false}}
	if e := writeJSON(filepath.Join(dir, "pair.json"), p); e != nil {
		t.Fatal(e)
	}
	for _, tc := range []struct {
		path string
		want int
	}{
		{"/p/" + code, 200}, {"/p/" + code + "/icon.svg", 200}, {"/p/" + code + "/icon.png", 404}, {"/p/" + code + "/pair.js", 200}, {"/p/" + code + "/pair.css", 200}, {"/p/" + code + "/download/lan", 200}, {"/p/" + code + "/download/tailscale", 404}, {"/p/wrong", 404}, {"/p/" + code + "/download/../config.json", 404},
	} {
		t.Run(tc.path, func(t *testing.T) {
			w := req(t, h, "GET", tc.path, "", host, peer, "")
			if w.Code != tc.want {
				t.Fatalf("status %d want %d", w.Code, tc.want)
			}
			if tc.path == "/p/"+code && !strings.Contains(w.Body.String(), "ScreenOff") {
				t.Fatal("page not rendered")
			}
			if tc.path == "/p/"+code+"/icon.svg" && w.Header().Get("Content-Type") != "image/svg+xml" {
				t.Fatal("wrong SVG content type")
			}
			if tc.path == "/p/"+code+"/pair.css" && !strings.HasPrefix(w.Header().Get("Content-Type"), "text/css") {
				t.Fatal("wrong CSS content type")
			}
			if tc.path == "/p/"+code+"/download/lan" && len(w.Body.Bytes()) < 1000 {
				t.Fatal("shortcut too short")
			}
		})
	}
	p.Expires = time.Now().Add(-time.Second).Unix()
	if e := writeJSON(filepath.Join(dir, "pair.json"), p); e != nil {
		t.Fatal(e)
	}
	if w := req(t, h, "GET", "/p/"+code, "", host, peer, ""); w.Code != 404 {
		t.Fatal("expired pairing accessible")
	}
}
func TestPairOnly(t *testing.T) {
	c := testConfig()
	c.Endpoints[0].Mode = "pair-only"
	a := &agent{config: c, sleep: func() error { t.Fatal("pair-only triggered sleep"); return nil }}
	w := req(t, a.handler(c.Endpoints[0]), "POST", "/sleep", "Bearer "+c.Token, "192.168.10.20:18745", "192.168.10.31:1234", "")
	if w.Code != 404 {
		t.Fatal(w.Code)
	}
}
func TestShortcutStructure(t *testing.T) {
	for _, mode := range []string{"lan", "tailscale"} {
		for _, generic := range []bool{false, true} {
			w := workflow(mode, "http://192.168.10.20:18745/sleep", strings.Repeat("a", 64), generic)
			b, e := plist.Marshal(w, plist.BinaryFormat)
			if e != nil {
				t.Fatal(e)
			}
			var decoded M
			if _, e = plist.Unmarshal(b, &decoded); e != nil {
				t.Fatal(e)
			}
			if generic && strings.Contains(string(b), strings.Repeat("a", 64)) {
				t.Fatal("generic template includes credential")
			}
			actions := w["WFWorkflowActions"].([]M)
			if !generic && mode == "lan" && len(actions) != 2 {
				t.Fatal("LAN should have 2 actions")
			}
			for _, a := range actions {
				if a["WFWorkflowActionIdentifier"] == "is.workflow.actions.wait" {
					t.Fatal("invalid Wait identifier")
				}
			}
		}
	}
}
func TestTemplatesAndQR(t *testing.T) {
	for _, mode := range []string{"lan", "tailscale"} {
		b, e := assets.ReadFile("assets/templates/" + mode + ".shortcut")
		if e != nil || len(b) < 1000 {
			t.Fatal(mode, e)
		}
	}
	q, e := qrcode.New("http://192.168.10.20:18745/p/"+strings.Repeat("a", 48), qrcode.Medium)
	if e != nil || len(q.ToSmallString(false)) < 50 {
		t.Fatal("QR failed", e)
	}
}
func TestConfigRoundTrip(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "config.json")
	if e := writeJSON(p, testConfig()); e != nil {
		t.Fatal(e)
	}
	c, e := loadConfig(dir)
	if e != nil || c.Token != testConfig().Token {
		t.Fatal(e)
	}
	if b, e := os.ReadFile(p); e != nil || !json.Valid(b) {
		t.Fatal(e)
	}
}
