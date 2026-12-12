package dozedesk

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLocaleAssets(t *testing.T) {
	a, _, calls, _, _ := remoteFixture(t)
	ep := a.config.Endpoints[0]
	var base map[string]string
	for _, lang := range []string{"en", "zh-Hans", "zh-Hant", "cs", "de", "es", "fr", "pt", "it", "ru", "ja", "ko", "ar", "hi", "pl", "tr"} {
		p := "/locales/" + lang + ".json"
		req := httptest.NewRequest(http.MethodGet, ep.URL(a.config.Port)+p, nil)
		req.RemoteAddr = "192.168.10.31:4000"
		w := httptest.NewRecorder()
		a.handler(ep).ServeHTTP(w, req)
		if w.Code != 200 || !strings.Contains(w.Header().Get("Content-Type"), "application/json") {
			t.Fatal(lang, w.Code)
		}
		var catalog map[string]string
		if e := json.Unmarshal(w.Body.Bytes(), &catalog); e != nil {
			t.Fatal(lang, e)
		}
		if lang == "en" {
			base = catalog
		}
		if len(catalog) != len(base) || len(catalog) < 130 {
			t.Fatal(lang, "key count")
		}
		for key := range base {
			if strings.TrimSpace(catalog[key]) == "" {
				t.Fatal(lang, key)
			}
		}
		if lang != "en" && catalog["Settings"] == "Settings" {
			t.Fatal(lang, "untranslated settings")
		}
	}
	for _, p := range []string{"/locales/unknown.json", "/locales/../config.json", "/locales/en.json/extra"} {
		req := httptest.NewRequest(http.MethodGet, ep.URL(a.config.Port)+p, nil)
		req.RemoteAddr = "192.168.10.31:4000"
		w := httptest.NewRecorder()
		a.handler(ep).ServeHTTP(w, req)
		if w.Code != 404 {
			t.Fatal(p, w.Code)
		}
	}
	if *calls != 0 {
		t.Fatal("locale assets triggered native effect")
	}
}

func TestLocaleAssetsOnPairOnlyInterface(t *testing.T) {
	a, _, calls, _, _ := remoteFixture(t)
	ep := a.config.Endpoints[0]
	ep.Mode = "pair-only"
	for _, path := range []string{"/i18n.js", "/locales/cs.json", "/locales/ar.json"} {
		req := httptest.NewRequest(http.MethodGet, ep.URL(a.config.Port)+path, nil)
		req.RemoteAddr = "192.168.10.31:4000"
		w := httptest.NewRecorder()
		a.handler(ep).ServeHTTP(w, req)
		if w.Code != 200 || w.Body.Len() == 0 {
			t.Fatal(path, w.Code)
		}
	}
	req := httptest.NewRequest(http.MethodGet, ep.URL(a.config.Port)+"/remote/api/state", nil)
	req.RemoteAddr = "192.168.10.31:4000"
	w := httptest.NewRecorder()
	a.handler(ep).ServeHTTP(w, req)
	if w.Code != 404 || *calls != 0 {
		t.Fatal("pair-only control boundary", w.Code)
	}
}
