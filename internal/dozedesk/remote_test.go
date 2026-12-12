package dozedesk

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func remoteFixture(t *testing.T) (*agent, http.Handler, *int, *int, *bool) {
	t.Helper()
	c := testConfig()
	calls, volume, muted := 0, 40, false
	a := &agent{dir: t.TempDir(), config: c, sleep: func() error { calls++; return nil }, remote: &remoteOps{
		audio:  func() (AudioState, error) { return AudioState{volume, muted}, nil },
		volume: func(v int) error { volume = v; return nil }, mute: func(b bool) error { muted = b; return nil },
		brightness: func() (int, error) { return 60, nil }, setBrightness: func(int) error { return nil },
		media: func(string) error { return nil }, mediaAvailable: func() bool { return true },
	}}
	return a, a.handler(c.Endpoints[0]), &calls, &volume, &muted
}
func remoteReq(a *agent, h http.Handler, method, path, body, cookie, origin, header, bearer string) *httptest.ResponseRecorder {
	ep := a.config.Endpoints[0]
	host := fmt.Sprintf("%s:%d", ep.IP, a.config.Port)
	r := httptest.NewRequest(method, "http://"+host+path, strings.NewReader(body))
	r.Host = host
	r.RemoteAddr = "192.168.10.31:40000"
	if cookie != "" {
		r.AddCookie(&http.Cookie{Name: remoteCookie, Value: cookie})
	}
	if origin != "" {
		r.Header.Set("Origin", origin)
	}
	if header != "" {
		r.Header.Set("X-DozeDesk", header)
	}
	if bearer != "" {
		r.Header.Set("Authorization", bearer)
	}
	if body != "" {
		r.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}
func pairFixture(t *testing.T, a *agent, h http.Handler, advanced bool) (string, string) {
	t.Helper()
	url, e := remotePair(a.dir, a.config, advanced, false)
	if e != nil {
		t.Fatal(e)
	}
	parts := strings.Split(url, "#")
	code := parts[1]
	origin := a.config.Endpoints[0].URL(a.config.Port)
	w := remoteReq(a, h, "POST", "/remote/api/pair", fmt.Sprintf(`{"code":"%s","name":"Test phone"}`, code), "", origin, "1", "")
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	cookies := w.Result().Cookies()
	if len(cookies) != 1 || !cookies[0].HttpOnly || cookies[0].Path != "/remote/" || cookies[0].SameSite != http.SameSiteStrictMode {
		t.Fatal("insecure cookie", cookies)
	}
	return cookies[0].Value, code
}
func TestRemotePairAndScopedAuth(t *testing.T) {
	a, h, calls, volume, muted := remoteFixture(t)
	origin := a.config.Endpoints[0].URL(a.config.Port)
	if w := remoteReq(a, h, "GET", "/remote/api/state", "", "", "", "", "Bearer "+a.config.Token); w.Code != 401 {
		t.Fatal("legacy key escalated", w.Code)
	}
	cookie, code := pairFixture(t, a, h, false)
	if w := remoteReq(a, h, "POST", "/remote/api/pair", fmt.Sprintf(`{"code":"%s"}`, code), "", origin, "1", ""); w.Code != 403 {
		t.Fatal("invite replay", w.Code)
	}
	if b, e := os.ReadFile(devicePath(a.dir, digest(cookie))); e != nil || strings.Contains(string(b), cookie) {
		t.Fatal("raw credential persisted", e)
	}
	if w := remoteReq(a, h, "GET", "/remote/api/state", "", cookie, "", "", ""); w.Code != 200 {
		t.Fatal(w.Code)
	}
	for _, tc := range []struct {
		name, body, origin, header string
		want                       int
	}{
		{"CSRF", `{"action":"display.off"}`, "https://evil.example", "1", 403},
		{"missing origin", `{"action":"display.off"}`, "", "1", 403},
		{"missing header", `{"action":"display.off"}`, origin, "", 403},
		{"unknown action", `{"action":"shell"}`, origin, "1", 400},
		{"extra fields", `{"action":"display.off","command":"anything"}`, origin, "1", 400},
		{"range check", `{"action":"audio.volume","value":101}`, origin, "1", 400},
		{"brightness range", `{"action":"display.brightness","value":0}`, origin, "1", 400},
		{"advanced denied", `{"action":"media.toggle"}`, origin, "1", 403},
		{"volume", `{"action":"audio.volume","value":72}`, origin, "1", 200},
		{"mute", `{"action":"audio.mute","enabled":true}`, origin, "1", 200},
		{"off", `{"action":"display.off"}`, origin, "1", 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a.remoteLast = time.Time{}
			w := remoteReq(a, h, "POST", "/remote/api/action", tc.body, cookie, tc.origin, tc.header, "")
			if w.Code != tc.want {
				t.Fatal(w.Code, w.Body.String())
			}
		})
	}
	if *calls != 1 || *volume != 72 || !*muted {
		t.Fatal("unexpected effects", *calls, *volume, *muted)
	}
	// Recreate the worker from disk: browser authorization persists.
	b := &agent{dir: a.dir, config: a.config, sleep: a.sleep, remote: a.remote}
	if w := remoteReq(b, b.handler(b.config.Endpoints[0]), "GET", "/remote/api/state", "", cookie, "", "", ""); w.Code != 200 {
		t.Fatal("restart lost session", w.Code)
	}
	if e := os.Remove(devicePath(a.dir, digest(cookie))); e != nil {
		t.Fatal(e)
	}
	if w := remoteReq(a, h, "GET", "/remote/api/state", "", cookie, "", "", ""); w.Code != 401 {
		t.Fatal("revocation failed", w.Code)
	}
	if w := remoteReq(a, h, "POST", "/sleep", "{}", cookie, "", "", ""); w.Code != 401 {
		t.Fatal("new cookie leaked into legacy API")
	}
}
func TestRemoteTimerOwnershipAndAtMostOnce(t *testing.T) {
	a, h, calls, _, muted := remoteFixture(t)
	owner, _ := pairFixture(t, a, h, false)
	other, _ := pairFixture(t, a, h, false)
	id := digest(owner)
	otherID := digest(other)
	d, e := readDevice(a.dir, id)
	if e != nil {
		t.Fatal(e)
	}
	if e = a.setTimer(d, 1); e != nil {
		t.Fatal(e)
	}
	if !a.timerPending() {
		t.Fatal("not pending")
	}
	if e = a.cancelTimer(otherID); e == nil {
		t.Fatal("other device cancelled timer")
	}
	if e = writeJSON(timerPath(a.dir), remoteTimer{id, time.Now().Add(-time.Second).Unix()}); e != nil {
		t.Fatal(e)
	}
	a.fireTimer(time.Now())
	a.fireTimer(time.Now())
	if *calls != 1 || !*muted || a.timerPending() {
		t.Fatal("incorrect timer execution")
	}
	var result map[string]any
	if e = readJSON(filepath.Join(a.dir, "timer-result.json"), &result); e != nil {
		t.Fatal(e)
	}
	if e = writeJSON(timerPath(a.dir), remoteTimer{id, time.Now().Add(-10 * time.Minute).Unix()}); e != nil {
		t.Fatal(e)
	}
	a.fireTimer(time.Now())
	if *calls != 1 {
		t.Fatal("expired timer executed")
	}
	if e = a.setTimer(d, 1); e != nil {
		t.Fatal(e)
	}
	if e = os.Remove(devicePath(a.dir, id)); e != nil {
		t.Fatal(e)
	}
	a.fireTimer(time.Now())
	if a.timerPending() {
		t.Fatal("revoked timer remains")
	}
	if *calls != 1 {
		t.Fatal("revoked timer executed")
	}
}
func TestRemoteAssetsAndSignedLauncher(t *testing.T) {
	a, h, _, _, _ := remoteFixture(t)
	for _, p := range []string{"/remote/", "/remote/app.css", "/remote/app.js", "/remote/icon.svg"} {
		w := remoteReq(a, h, "GET", p, "", "", "", "", "")
		if w.Code != 200 || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal(p, w.Code)
		}
	}
	cookie, _ := pairFixture(t, a, h, true)
	w := remoteReq(a, h, "GET", "/remote/shortcut", "", cookie, "", "", "")
	if w.Code != 200 || w.Body.Len() < 1000 {
		t.Fatal("missing signed template")
	}
	raw, e := json.Marshal(openWorkflow("http://192.168.10.20:18745/remote/", false))
	if e != nil {
		t.Fatal(e)
	}
	if strings.Contains(string(raw), "Authorization") || strings.Contains(string(raw), a.config.Token) {
		t.Fatal("launcher contains authorization")
	}
}
func TestRemoteExpiredInvite(t *testing.T) {
	a, h, _, _, _ := remoteFixture(t)
	code := strings.Repeat("a", 64)
	if e := writeJSON(filepath.Join(a.dir, "remote-invites", digest(code)+".json"), remoteInvite{Expires: time.Now().Add(-time.Second).Unix()}); e != nil {
		t.Fatal(e)
	}
	w := remoteReq(a, h, "POST", "/remote/api/pair", fmt.Sprintf(`{"code":"%s"}`, code), "", a.config.Endpoints[0].URL(a.config.Port), "1", "")
	if w.Code != 403 {
		t.Fatal(w.Code)
	}
}

func TestMediaPermissionDoesNotResurrectRevokedDevice(t *testing.T) {
	a, h, _, _, _ := remoteFixture(t)
	cookie, _ := pairFixture(t, a, h, false)
	id := digest(cookie)
	if e := remoteCommand(a.dir, a.config, []string{"enable-media", id}); e != nil {
		t.Fatal(e)
	}
	d, e := readDevice(a.dir, id)
	if e != nil || !d.Advanced {
		t.Fatal("permission grant failed", e)
	}
	if e = os.Remove(devicePath(a.dir, id)); e != nil {
		t.Fatal(e)
	}
	if e = writeJSON(filepath.Join(a.dir, "remote-devices", id+".media.json"), M{"advanced": true}); e != nil {
		t.Fatal(e)
	}
	if _, e = readDevice(a.dir, id); e == nil {
		t.Fatal("orphan override resurrected revoked device")
	}
}

func TestLauncherCorrectURLFieldAndCookieFreeDelivery(t *testing.T) {
	a, h, _, _, _ := remoteFixture(t)
	base := a.config.Endpoints[0].URL(a.config.Port) + "/remote/"
	for _, generic := range []bool{false, true} {
		w := openWorkflow(base, generic)
		actions := w["WFWorkflowActions"].([]M)
		params := actions[0]["WFWorkflowActionParameters"].(M)
		if _, ok := params["WFURL"]; ok {
			t.Fatal("incorrect URL action key")
		}
		if params["WFURLActionURL"] == nil {
			t.Fatal("missing URL action parameter")
		}
		if generic {
			q := w["WFWorkflowImportQuestions"].([]M)
			if q[0]["ParameterKey"] != "WFURLActionURL" {
				t.Fatal("import question targets wrong parameter")
			}
		}
		raw, _ := json.Marshal(w)
		if !strings.Contains(string(raw), base) {
			t.Fatal("missing endpoint")
		}
	}
	// Simulate signed bytes, not a physical Apple import.
	b := []byte(strings.Repeat("x", 2048))
	if e := writeAtomic(launcherPath(a.dir, base), b, 0600); e != nil {
		t.Fatal(e)
	}
	w := remoteReq(a, h, "GET", "/remote/shortcut", "", "", "", "", "")
	if w.Code != 200 || w.Body.String() != string(b) || w.Header().Get("X-DozeDesk-Preconfigured") != "1" {
		t.Fatal("cookie-free launcher unavailable", w.Code)
	}
	if w := remoteReq(a, h, "GET", "/remote/api/state", "", "", "", "", ""); w.Code != 401 {
		t.Fatal("control authorization bypassed")
	}
}

func TestRemoteSettingsNoUnsupportedImportScheme(t *testing.T) {
	html, err := assets.ReadFile("assets/remote.html")
	if err != nil {
		t.Fatal(err)
	}
	js, err := assets.ReadFile("assets/remote.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, marker := range []string{`<dialog id="settings"`, `id="close-settings"`, `href="/remote/shortcut" download="DozeDesk.shortcut"`} {
		if !strings.Contains(string(html), marker) {
			t.Fatalf("missing UI contract: %s", marker)
		}
	}
	if strings.Contains(string(html), "shortcuts://import-shortcut") || strings.Contains(string(js), "shortcuts://import-shortcut") {
		t.Fatal("unsupported import scheme reintroduced")
	}
}

func TestViewingScenesNeverSleepOrUnmute(t *testing.T) {
	a, h, calls, volume, muted := remoteFixture(t)
	cookie, _ := pairFixture(t, a, h, false)
	origin := a.config.Endpoints[0].URL(a.config.Port)
	var brightness int
	a.remote.setBrightness = func(v int) error { brightness = v; return nil }
	a.remote.media = func(string) error { t.Fatal("viewing scene issued media command"); return nil }
	*muted = true
	*volume = 74
	for _, tc := range []struct {
		action             string
		brightness, volume int
	}{{"scene.normal", 100, 74}, {"scene.movie", 45, 74}, {"scene.nightmovie", 20, 25}} {
		a.remoteLast = time.Time{}
		w := remoteReq(a, h, "POST", "/remote/api/action", fmt.Sprintf(`{"action":"%s"}`, tc.action), cookie, origin, "1", "")
		if w.Code != 200 || brightness != tc.brightness || *volume != tc.volume || !*muted || *calls != 0 {
			t.Fatal(w.Code, w.Body.String(), brightness, *volume, *muted, *calls)
		}
	}
	*volume = 12
	a.remoteLast = time.Time{}
	if w := remoteReq(a, h, "POST", "/remote/api/action", `{"action":"scene.nightmovie"}`, cookie, origin, "1", ""); w.Code != 200 || *volume != 12 {
		t.Fatal("night movie raised volume", w.Code, *volume)
	}
}
func TestSoftwareBrightnessRange(t *testing.T) {
	a, h, _, _, _ := remoteFixture(t)
	cookie, _ := pairFixture(t, a, h, false)
	a.remote.brightnessInfo = func() (int, string, error) { return 100, "software", nil }
	a.remote.setBrightness = func(int) error { t.Fatal("unsafe software value passed to adapter"); return nil }
	if w := remoteReq(a, h, "POST", "/remote/api/action", `{"action":"display.brightness","value":5}`, cookie, a.config.Endpoints[0].URL(a.config.Port), "1", ""); w.Code != 400 {
		t.Fatal(w.Code)
	}
}

func TestAppleShareLinkIsLocalOptIn(t *testing.T) {
	a, h, _, _, _ := remoteFixture(t)
	if readShareLink(a.dir) != "" {
		t.Fatal("unexpected default cloud link")
	}
	for _, bad := range []string{"http://www.icloud.com/shortcuts/abcd", "https://www.icloud.com.evil.example/shortcuts/0123456789abcdef0123456789abcdef", "https://www.icloud.com/shortcuts/0123456789abcdef0123456789abcdef?token=x", "shortcuts://import-shortcut"} {
		if setShareLink(a.dir, []string{bad}) == nil {
			t.Fatal("accepted invalid link", bad)
		}
	}
	url := "https://www.icloud.com/shortcuts/0123456789abcdef0123456789abcdef"
	if e := setShareLink(a.dir, []string{url}); e != nil {
		t.Fatal(e)
	}
	if w := remoteReq(a, h, "GET", "/remote/api/state", "", "", "", "", ""); w.Code != 401 || strings.Contains(w.Body.String(), url) {
		t.Fatal("unauthorized link")
	}
	cookie, _ := pairFixture(t, a, h, false)
	if w := remoteReq(a, h, "GET", "/remote/api/state", "", cookie, "", "", ""); w.Code != 200 || !strings.Contains(w.Body.String(), url) {
		t.Fatal("registered link not returned")
	}
	if e := setShareLink(a.dir, []string{"clear"}); e != nil || readShareLink(a.dir) != "" {
		t.Fatal(e)
	}
}

func TestPreferencesPerDeviceAndNoNativeEffects(t *testing.T) {
	a, h, calls, volume, muted := remoteFixture(t)
	a.remote.brightnessCaps = func() brightnessCapabilities {
		return brightnessCapabilities{Hardware: intPtr(80), Software: intPtr(100), SoftwareActive: true}
	}
	writes := 0
	a.remote.setBrightnessMethod = func(kind string, n int) error {
		writes++
		if kind != "software" || n != 37 {
			t.Fatalf("unexpected %s %d", kind, n)
		}
		return nil
	}
	origin := a.config.Endpoints[0].URL(a.config.Port)
	c1, _ := pairFixture(t, a, h, false)
	c2, _ := pairFixture(t, a, h, false)
	p := defaultPreferences()
	p.BrightnessMethod = "software"
	p.Movie = scenePreset{37, "set", 18}
	raw, _ := json.Marshal(p)
	if w := remoteReq(a, h, "POST", "/remote/api/preferences", string(raw), c1, "", "1", ""); w.Code != 403 {
		t.Fatal(w.Code)
	}
	if w := remoteReq(a, h, "POST", "/remote/api/preferences", string(raw), "", origin, "1", ""); w.Code != 401 {
		t.Fatal(w.Code)
	}
	if w := remoteReq(a, h, "POST", "/remote/api/preferences", string(raw), c1, origin, "1", ""); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	if writes != 0 || *calls != 0 || *volume != 40 || *muted {
		t.Fatal("preference save changed native state")
	}
	read := func(cookie string) M {
		t.Helper()
		w := remoteReq(a, h, "GET", "/remote/api/state", "", cookie, "", "", "")
		var v M
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &v) != nil {
			t.Fatal(w.Code, w.Body.String())
		}
		return v
	}
	s1, s2 := read(c1), read(c2)
	if s1["brightness_mode"] != "software" || s2["brightness_mode"] != "hardware" {
		t.Fatal(s1["brightness_mode"], s2["brightness_mode"])
	}
	if loadPreferences(a.dir, digest(c1)) != p || loadPreferences(a.dir, digest(c2)) != defaultPreferences() {
		t.Fatal("preferences not isolated")
	}
	a.remoteLast = time.Time{}
	if w := remoteReq(a, h, "POST", "/remote/api/action", `{"action":"scene.movie","method":"hardware"}`, c1, origin, "1", ""); w.Code != 502 || writes != 0 {
		t.Fatal("stale scene method applied", w.Code)
	}
	a.remoteLast = time.Time{}
	if w := remoteReq(a, h, "POST", "/remote/api/action", `{"action":"display.brightness","value":37,"method":"hardware"}`, c1, origin, "1", ""); w.Code != 409 || writes != 0 {
		t.Fatal("stale slider method applied", w.Code)
	}
	a.remoteLast = time.Time{}
	if w := remoteReq(a, h, "POST", "/remote/api/action", `{"action":"scene.movie","method":"software"}`, c1, origin, "1", ""); w.Code != 200 || writes != 1 || *volume != 18 || *calls != 0 || *muted {
		t.Fatal(w.Code, w.Body.String(), writes, *volume)
	}
	a.remoteLast = time.Time{}
	p.Movie.Brightness = 1
	raw, _ = json.Marshal(p)
	if w := remoteReq(a, h, "POST", "/remote/api/preferences", string(raw), c1, origin, "1", ""); w.Code != 400 {
		t.Fatal(w.Code)
	}
	if loadPreferences(a.dir, digest(c1)).Movie.Brightness != 37 {
		t.Fatal("invalid configuration saved")
	}
	a.remote.brightnessCaps = func() brightnessCapabilities { return brightnessCapabilities{Software: intPtr(100), Conflict: true} }
	if v, k := a.remote.capabilities().selectMethod("auto"); v == nil || k != "software" {
		t.Fatal("external edit blocked subsequent control")
	}
	if v, _ := a.remote.capabilities().selectMethod("hardware"); v != nil {
		t.Fatal("unsupported hardware silently substituted")
	}
}

func TestMediaPlayerScopeAndFixedActions(t *testing.T) {
	a, h, calls, _, _ := remoteFixture(t)
	seen := ""
	a.remote.mediaDetails = func() *PlayerInfo { return &PlayerInfo{Kind: "mpv", Seekable: true, AudioTracks: 2, SubtitleTracks: 1} }
	a.remote.mediaFor = func(player, action string) error { seen = player + ":" + action; return nil }
	origin := a.config.Endpoints[0].URL(a.config.Port)
	basic, _ := pairFixture(t, a, h, false)
	advanced, _ := pairFixture(t, a, h, true)
	if w := remoteReq(a, h, "GET", "/remote/api/state", "", basic, "", "", ""); w.Code != 200 || strings.Contains(w.Body.String(), `"kind":"mpv"`) {
		t.Fatal("basic media disclosure", w.Code)
	}
	if w := remoteReq(a, h, "GET", "/remote/api/state", "", advanced, "", "", ""); w.Code != 200 || !strings.Contains(w.Body.String(), `"kind":"mpv"`) {
		t.Fatal("advanced player missing", w.Code)
	}
	a.remoteLast = time.Time{}
	if w := remoteReq(a, h, "POST", "/remote/api/action", `{"action":"media.seekforward","player":"mpv"}`, basic, origin, "1", ""); w.Code != 403 || seen != "" {
		t.Fatal("permission bypass", w.Code)
	}
	a.remoteLast = time.Time{}
	if w := remoteReq(a, h, "POST", "/remote/api/action", `{"action":"media.seekforward","player":"mpv"}`, advanced, origin, "1", ""); w.Code != 200 || seen != "mpv:media.seekforward" {
		t.Fatal(w.Code, seen)
	}
	a.remoteLast = time.Time{}
	if w := remoteReq(a, h, "POST", "/remote/api/action", `{"action":"media.run","player":"mpv"}`, advanced, origin, "1", ""); w.Code != 400 {
		t.Fatal("arbitrary action", w.Code)
	}
	if *calls != 0 {
		t.Fatal("unexpected display effect")
	}
}
