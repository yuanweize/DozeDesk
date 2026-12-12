package dozedesk

import (
	"net/http"
	"strings"
)

func serveLocale(w http.ResponseWriter, r *http.Request) bool {
	if r.URL.Path == "/i18n.js" {
		embeddedAsset(w, r, "i18n.js", "application/javascript; charset=utf-8")
		return true
	}
	if !strings.HasPrefix(r.URL.Path, "/locales/") {
		return false
	}
	code := strings.TrimPrefix(r.URL.Path, "/locales/")
	switch code {
	case "en.json", "zh-Hans.json", "zh-Hant.json", "cs.json", "de.json", "es.json", "fr.json", "pt.json", "it.json", "ru.json", "ja.json", "ko.json", "ar.json", "hi.json", "pl.json", "tr.json":
		embeddedAsset(w, r, "locales/"+code, "application/json; charset=utf-8")
	default:
		http.NotFound(w, r)
	}
	return true
}
